package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/memory"
	"github.com/SnowWarri0r/topos/internal/proto"
)

// Server implements a minimal JSON-RPC 2.0 MCP server over stdio
// so Claude Code, Codex, and Antigravity can query Fleet hardware,
// search/write scoped memories, and talk to agents on other machines.
type Server struct {
	HubHTTPURL string
	NodeName   string
	Token      string
	MemStore   *memory.Store
	HTTP       *http.Client
}

type rpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcErr         `json:"error,omitempty"`
}

type rpcErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func NewServer(hubHTTPURL, nodeName, token, memRoot string) (*Server, error) {
	ms, err := memory.NewStore(memRoot, nodeName)
	if err != nil {
		return nil, err
	}
	return &Server{
		HubHTTPURL: strings.TrimRight(hubHTTPURL, "/"),
		NodeName:   nodeName,
		Token:      token,
		MemStore:   ms,
		HTTP:       &http.Client{Timeout: 100 * time.Second},
	}, nil
}

func (s *Server) ServeStdio() error {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(os.Stdout)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcReq
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			// notification, no response required
			continue
		}
		resp := s.handle(req)
		_ = enc.Encode(resp)
	}
	return scanner.Err()
}

func (s *Server) handle(req rpcReq) rpcResp {
	switch req.Method {
	case "initialize":
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "topos", "version": "0.1.0"},
			},
		}
	case "tools/list":
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{"tools": toolDefinitions()},
		}
	case "tools/call":
		var p struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcResp{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32602, Message: err.Error()}}
		}
		text, isErr := s.callTool(p.Name, p.Arguments)
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": isErr,
			},
		}
	default:
		return rpcResp{JSONRPC: "2.0", ID: req.ID, Error: &rpcErr{Code: -32601, Message: "method not found"}}
	}
}

func toolDefinitions() []map[string]any {
	return []map[string]any{
		{
			"name":        "topos_fleet_status",
			"description": "List all devices in the Topos mesh with live hardware telemetry (CPU, RAM, disk, GPU, EasyTier latency) and active Herdr agent sessions.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			"name":        "topos_agent_read",
			"description": "Read recent terminal output from a Herdr agent pane on any online device.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"node", "target"},
				"properties": map[string]any{
					"node":   map[string]any{"type": "string", "description": "Target device name (e.g. home-mac, gpu-pc, work-laptop)"},
					"target": map[string]any{"type": "string", "description": "Herdr pane_id (e.g. w8:p1)"},
					"lines":  map[string]any{"type": "integer", "description": "Number of recent lines (default 80)"},
				},
			},
		},
		{
			"name":        "topos_ask_agent",
			"description": "Send a message or task to an agent on another device via Topos Hub. Protected devices (e.g. work-laptop) require user approval on mobile before execution.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"to_node", "to_agent", "content"},
				"properties": map[string]any{
					"to_node":    map[string]any{"type": "string", "description": "Target device name"},
					"to_agent":   map[string]any{"type": "string", "description": "Target pane_id (e.g. w5:p1), workspace label (e.g. game), agent type (e.g. agy, claude, codex), or 'auto'"},
					"content":    map[string]any{"type": "string", "description": "Message or task prompt"},
					"from_agent": map[string]any{"type": "string", "description": "Your agent label (optional)"},
					"room":       map[string]any{"type": "string", "description": "Conversation room name (optional)"},
					"wait":       map[string]any{"type": "boolean", "description": "Wait up to ~85s for a quick reply (default true). Set false for long coding/handoff tasks so delivery returns immediately."},
					"hops":       map[string]any{"type": "integer", "description": "Current hop count to prevent infinite loops (default 1)"},
				},
			},
		},
		{
			"name":        "topos_memory_search",
			"description": "Full-text search (SQLite FTS5 + CJK substring) across explicit Topos memories. 'local' stays strictly on this device; 'project' respects device whitelists; 'shared' is visible across all devices.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"scope": map[string]any{"type": "string", "enum": []string{"local", "project", "shared", "all"}},
					"query": map[string]any{"type": "string", "description": "Full-text or keyword search query"},
				},
			},
		},
		{
			"name":        "topos_memory_write",
			"description": "Write a memory note to local (strictly isolated on this device), project (whitelisted devices), or shared (all devices) scope. Pass base_revision from a prior search for optimistic-locking conflict protection.",
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"scope", "title", "content"},
				"properties": map[string]any{
					"scope":         map[string]any{"type": "string", "enum": []string{"local", "project", "shared"}},
					"project":       map[string]any{"type": "string", "description": "Required when scope=project"},
					"id":            map[string]any{"type": "string", "description": "Optional stable slug ID"},
					"title":         map[string]any{"type": "string"},
					"content":       map[string]any{"type": "string"},
					"base_revision": map[string]any{"type": "integer", "description": "Optional expected current revision; returns 409 and preserves a conflict copy if stale"},
				},
			},
		},
	}
}

func (s *Server) hubRequest(method, path string, body any) ([]byte, error) {
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.HubHTTPURL+path, rdr)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if s.Token != "" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hub HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return raw, nil
}

func (s *Server) callTool(name string, rawArgs json.RawMessage) (string, bool) {
	switch name {
	case "topos_fleet_status":
		raw, err := s.hubRequest("GET", "/api/fleet", nil)
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	case "topos_agent_read":
		var a struct {
			Node   string `json:"node"`
			Target string `json:"target"`
			Lines  int    `json:"lines"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Lines <= 0 {
			a.Lines = 80
		}
		raw, err := s.hubRequest("POST", "/api/agents/"+url.PathEscape(a.Node)+"/read", proto.AgentReadReq{
			Target: a.Target,
			Lines:  a.Lines,
		})
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	case "topos_ask_agent":
		var a struct {
			ToNode    string `json:"to_node"`
			ToAgent   string `json:"to_agent"`
			Content   string `json:"content"`
			FromAgent string `json:"from_agent"`
			Room      string `json:"room"`
			Wait      *bool  `json:"wait"`
			Hops      int    `json:"hops"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		wait := true
		if a.Wait != nil {
			wait = *a.Wait
		}
		if a.FromAgent == "" {
			a.FromAgent = "mcp"
		}
		raw, err := s.hubRequest("POST", "/api/talk/send", map[string]any{
			"room":       a.Room,
			"from_node":  s.NodeName,
			"from_agent": a.FromAgent,
			"to_node":    a.ToNode,
			"to_agent":   a.ToAgent,
			"content":    a.Content,
			"wait":       wait,
			"hops":       a.Hops,
		})
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	case "topos_memory_search":
		var a struct {
			Scope string `json:"scope"`
			Query string `json:"query"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Scope == "" {
			a.Scope = "all"
		}
		var out []proto.MemoryDoc
		if a.Scope == "local" || a.Scope == "all" {
			localDocs, _ := s.MemStore.List("local", a.Query)
			out = append(out, localDocs...)
		}
		if a.Scope != "local" {
			q := url.Values{}
			if a.Scope != "all" {
				q.Set("scope", a.Scope)
			}
			q.Set("q", a.Query)
			q.Set("requester", s.NodeName)
			raw, err := s.hubRequest("GET", "/api/memories?"+q.Encode(), nil)
			if err == nil {
				var resp struct {
					Docs []proto.MemoryDoc `json:"docs"`
				}
				if json.Unmarshal(raw, &resp) == nil {
					out = append(out, resp.Docs...)
				}
			}
		}
		b, _ := json.MarshalIndent(out, "", "  ")
		return string(b), false

	case "topos_memory_write":
		var a proto.MemoryDoc
		_ = json.Unmarshal(rawArgs, &a)
		a.OriginNode = s.NodeName
		if a.Scope == "local" {
			saved, err := s.MemStore.Write(a)
			if err != nil {
				return err.Error(), true
			}
			b, _ := json.MarshalIndent(saved, "", "  ")
			return string(b), false
		}
		raw, err := s.hubRequest("PUT", "/api/memories", a)
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	default:
		return "unknown tool: " + name, true
	}
}
