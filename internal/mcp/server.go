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
	"regexp"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/memory"
	"github.com/SnowWarri0r/topos/internal/proto"
)

// SelfIdentity identifies the local session/pane that launched `toposd mcp`.
type SelfIdentity struct {
	Node        string `json:"node"`
	PaneID      string `json:"pane_id,omitempty"`
	WorkspaceID string `json:"workspace_id,omitempty"`
	Workspace   string `json:"workspace,omitempty"`
	TabID       string `json:"tab_id,omitempty"`
	Agent       string `json:"agent,omitempty"`
	Backend     string `json:"backend,omitempty"` // herdr | tmux
}

// Server implements a JSON-RPC 2.0 MCP server over stdio
// so Claude Code, Codex, and Antigravity CLI (agy) can inspect Fleet hardware,
// search/write/delete scoped memories, and collaborate across devices.
type Server struct {
	HubHTTPURL string
	NodeName   string
	Token      string
	Self       SelfIdentity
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

var ansiStripRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)

func detectSelfIdentity(nodeName string) SelfIdentity {
	id := SelfIdentity{Node: nodeName}
	if override := strings.TrimSpace(os.Getenv("TOPOS_SELF_PANE")); override != "" {
		id.PaneID = override
		if strings.HasPrefix(override, "tmux:") {
			id.Backend = "tmux"
		} else {
			id.Backend = "herdr"
		}
		return id
	}
	if pane := strings.TrimSpace(os.Getenv("HERDR_PANE_ID")); pane != "" {
		id.PaneID = pane
		id.WorkspaceID = strings.TrimSpace(os.Getenv("HERDR_WORKSPACE_ID"))
		id.TabID = strings.TrimSpace(os.Getenv("HERDR_TAB_ID"))
		id.Backend = "herdr"
		return id
	}
	if tp := strings.TrimSpace(os.Getenv("TMUX_PANE")); tp != "" {
		if !strings.HasPrefix(tp, "tmux:") {
			tp = "tmux:" + tp
		}
		id.PaneID = tp
		id.Backend = "tmux"
		return id
	}
	return id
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
		Self:       detectSelfIdentity(nodeName),
		MemStore:   ms,
		HTTP:       &http.Client{Timeout: 10 * time.Minute},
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
			// notification (e.g. notifications/initialized), no response required
			continue
		}
		resp := s.handle(req)
		_ = enc.Encode(resp)
	}
	return scanner.Err()
}

func negotiateProtocolVersion(rawParams json.RawMessage) string {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(rawParams, &p)
	switch p.ProtocolVersion {
	case "2024-11-05", "2025-03-26", "2025-06-18":
		return p.ProtocolVersion
	default:
		return "2024-11-05"
	}
}

func (s *Server) handle(req rpcReq) rpcResp {
	switch req.Method {
	case "initialize":
		instructions := fmt.Sprintf("You are connected to Topos private mesh on node %q.", s.NodeName)
		if s.Self.PaneID != "" {
			instructions = fmt.Sprintf(
				"You are connected to Topos private mesh on node %q, pane %q (%s). When using topos_ask_agent, your sender identity is automatically set to %s/%s so recipients can reply to you; never dispatch tasks to your own pane.",
				s.NodeName, s.Self.PaneID, s.Self.Backend, s.NodeName, s.Self.PaneID,
			)
		}
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": negotiateProtocolVersion(req.Params),
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "topos", "version": "0.7.0"},
				"instructions":    instructions,
			},
		}
	case "ping":
		return rpcResp{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  map[string]any{},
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
	readOnly := map[string]any{
		"readOnlyHint":    true,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
	writeSafe := map[string]any{
		"readOnlyHint":    false,
		"destructiveHint": false,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}
	actionTool := map[string]any{
		"readOnlyHint":    false,
		"destructiveHint": false,
		"idempotentHint":  false,
		"openWorldHint":   false,
	}
	deleteTool := map[string]any{
		"readOnlyHint":    false,
		"destructiveHint": true,
		"idempotentHint":  true,
		"openWorldHint":   false,
	}

	return []map[string]any{
		{
			"name":        "topos_fleet_status",
			"description": "Compact overview of devices in the Topos private mesh (CPU, RAM, disks, NVIDIA GPU) and active Herdr/tmux coding agent sessions. Optionally filter by node.",
			"annotations": readOnly,
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"node":           map[string]any{"type": "string", "description": "Optional node name filter (e.g. home-mac, gpu-rig)"},
					"include_shells": map[string]any{"type": "boolean", "description": "Include plain shell tabs in addition to AI agents (default false)"},
				},
			},
		},
		{
			"name":        "topos_agent_read",
			"description": "Read clean plain-text terminal history from a Herdr or tmux pane on any online device (ANSI codes stripped automatically).",
			"annotations": readOnly,
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"node", "target"},
				"properties": map[string]any{
					"node":   map[string]any{"type": "string", "description": "Target device name"},
					"target": map[string]any{"type": "string", "description": "pane_id (e.g. w8:p1 or tmux:%1), workspace label, agent type, or 'auto'"},
					"lines":  map[string]any{"type": "integer", "description": "Number of recent lines to read (default 80, max 400)"},
					"source": map[string]any{"type": "string", "enum": []string{"recent-unwrapped", "visible"}, "description": "Snapshot source (default recent-unwrapped)"},
				},
			},
		},
		{
			"name":        "topos_ask_agent",
			"description": "Send a message or task to an agent on another device via Topos Hub. Protected devices (e.g. work-laptop) pause in pending_approval for mobile confirmation. Hub tracks rapid ping-pong loops server-side automatically.",
			"annotations": actionTool,
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"to_node", "to_agent", "content"},
				"properties": map[string]any{
					"to_node":    map[string]any{"type": "string", "description": "Target device name"},
					"to_agent":   map[string]any{"type": "string", "description": "Target pane_id (e.g. w5:p1), workspace label (e.g. game), agent type (e.g. agy, claude, codex), or 'auto'"},
					"content":    map[string]any{"type": "string", "description": "Message or task prompt"},
					"from_agent": map[string]any{"type": "string", "description": "Optional fallback sender label (ignored when your own pane_id is auto-detected)"},
					"room":       map[string]any{"type": "string", "description": "Conversation room name (optional)"},
					"wait":       map[string]any{"type": "boolean", "description": "Wait up to ~85s for a quick reply (default true). Set false for long coding/handoff tasks so delivery returns immediately."},
				},
			},
		},
		{
			"name":        "topos_talk_history",
			"description": "Check recent cross-machine agent talk messages, delivery status, approval state, and replies. Useful after dispatching an async (wait=false) or pending_approval task.",
			"annotations": readOnly,
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"id":    map[string]any{"type": "string", "description": "Optional specific talk message ID to inspect"},
					"room":  map[string]any{"type": "string", "description": "Optional room filter"},
					"limit": map[string]any{"type": "integer", "description": "Maximum messages to return (default 10, max 50)"},
				},
			},
		},
		{
			"name":        "topos_memory_search",
			"description": "Full-text search (SQLite FTS5 + CJK substring) across explicit Topos memories. 'local' stays strictly on this device; 'project' respects device whitelists; 'shared' is visible across all devices.",
			"annotations": readOnly,
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"scope":   map[string]any{"type": "string", "enum": []string{"local", "project", "shared", "all"}},
					"project": map[string]any{"type": "string", "description": "Optional project name filter when scope is 'project' or 'all'"},
					"query":   map[string]any{"type": "string", "description": "Full-text or keyword search query"},
				},
			},
		},
		{
			"name":        "topos_memory_write",
			"description": "Write a memory note to local (strictly isolated on this device), project (whitelisted devices), or shared (all devices) scope. Pass base_revision from a prior search for optimistic-locking conflict protection.",
			"annotations": writeSafe,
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
		{
			"name":        "topos_memory_delete",
			"description": "Delete an outdated memory note or resolved [conflict] copy from local, project, or shared scope.",
			"annotations": deleteTool,
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"scope", "id"},
				"properties": map[string]any{
					"scope":   map[string]any{"type": "string", "enum": []string{"local", "project", "shared"}},
					"project": map[string]any{"type": "string", "description": "Required when scope=project"},
					"id":      map[string]any{"type": "string", "description": "Memory document ID to delete"},
				},
			},
		},
		{
			"name":        "topos_send_file",
			"description": "Transfer a local file (artifact, video, build output, log, up to 2 GB via P2P direct mesh streaming or 24 MB over Hub relay fallback) from this device to another online Topos node. Files land in ~/.topos/inbox/ by default unless dest_dir is specified.",
			"annotations": actionTool,
			"inputSchema": map[string]any{
				"type":     "object",
				"required": []string{"to_node", "source_path"},
				"properties": map[string]any{
					"to_node":     map[string]any{"type": "string", "description": "Target online node name"},
					"source_path": map[string]any{"type": "string", "description": "Absolute or ~/ path of the file on this device"},
					"dest_dir":    map[string]any{"type": "string", "description": "Optional target directory on destination node (defaults to ~/.topos/inbox)"},
					"filename":    map[string]any{"type": "string", "description": "Optional override filename on destination node"},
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
		var a struct {
			Node          string `json:"node"`
			IncludeShells bool   `json:"include_shells"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		raw, err := s.hubRequest("GET", "/api/fleet", nil)
		if err != nil {
			return err.Error(), true
		}
		var fleet struct {
			Nodes         []proto.NodeStatusView `json:"nodes"`
			ApprovalNodes []string               `json:"approval_nodes"`
		}
		if err := json.Unmarshal(raw, &fleet); err != nil {
			return string(raw), false
		}
		type compactAgent struct {
			PaneID    string `json:"pane_id"`
			Workspace string `json:"workspace,omitempty"`
			Tab       string `json:"tab,omitempty"`
			Agent     string `json:"agent"`
			Status    string `json:"status"`
			Cwd       string `json:"cwd,omitempty"`
			IsSelf    bool   `json:"is_self,omitempty"`
		}
		type compactNode struct {
			Node       string         `json:"node"`
			OS         string         `json:"os"`
			MeshIP     string         `json:"mesh_ip,omitempty"`
			Online     bool           `json:"online"`
			CPUPct     float64        `json:"cpu_pct,omitempty"`
			Mem        string         `json:"mem,omitempty"`
			Disks      []string       `json:"disks,omitempty"`
			GPUs       []string       `json:"gpus,omitempty"`
			ShellCount int            `json:"shell_count,omitempty"`
			Agents     []compactAgent `json:"agents,omitempty"`
		}
		selfInfo := s.Self
		filterNode := strings.ToLower(strings.TrimSpace(a.Node))
		out := make([]compactNode, 0, len(fleet.Nodes))
		for _, n := range fleet.Nodes {
			isLocalNode := strings.EqualFold(n.Hello.NodeName, s.NodeName)
			if isLocalNode && s.Self.PaneID != "" {
				for _, ag := range n.Agents {
					if ag.PaneID == s.Self.PaneID {
						selfInfo.Workspace = ag.WorkspaceLabel
						selfInfo.Agent = ag.Agent
						if selfInfo.WorkspaceID == "" {
							selfInfo.WorkspaceID = ag.WorkspaceID
						}
						if selfInfo.TabID == "" {
							selfInfo.TabID = ag.TabID
						}
						break
					}
				}
			}
			if filterNode != "" && strings.ToLower(n.Hello.NodeName) != filterNode {
				continue
			}
			cn := compactNode{
				Node:   n.Hello.NodeName,
				OS:     n.Hello.OS + "/" + n.Hello.Arch,
				MeshIP: n.Hello.EasyTierIP,
				Online: n.Online,
			}
			if n.Metrics != nil {
				cn.CPUPct = n.Metrics.CPUPercent
				cn.Mem = fmt.Sprintf("%.1f/%.0fGB (%.0f%%)", n.Metrics.MemUsedGB, n.Metrics.MemTotalGB, n.Metrics.MemPercent)
				if len(n.Metrics.Disks) > 0 {
					for _, dk := range n.Metrics.Disks {
						cn.Disks = append(cn.Disks, fmt.Sprintf("%s %.1f/%.1fGB free", dk.Mount, dk.FreeGB, dk.TotalGB))
					}
				} else if n.Metrics.Disk.TotalGB > 0 {
					cn.Disks = []string{fmt.Sprintf("%s %.1f/%.1fGB free", n.Metrics.Disk.Mount, n.Metrics.Disk.FreeGB, n.Metrics.Disk.TotalGB)}
				}
				for _, g := range n.Metrics.GPUs {
					cn.GPUs = append(cn.GPUs, fmt.Sprintf("%s util=%.0f%% vram=%.1f/%.1fGB temp=%.0fC", g.Name, g.UtilPercent, g.MemUsedMB/1024, g.MemTotalMB/1024, g.TempC))
				}
			}
			for _, ag := range n.Agents {
				isSelf := isLocalNode && s.Self.PaneID != "" && ag.PaneID == s.Self.PaneID
				if ag.Agent == "shell" && !a.IncludeShells && !isSelf {
					cn.ShellCount++
					continue
				}
				cn.Agents = append(cn.Agents, compactAgent{
					PaneID:    ag.PaneID,
					Workspace: ag.WorkspaceLabel,
					Tab:       ag.TabLabel,
					Agent:     ag.Agent,
					Status:    ag.Status,
					Cwd:       ag.Cwd,
					IsSelf:    isSelf,
				})
			}
			out = append(out, cn)
		}
		b, _ := json.MarshalIndent(map[string]any{
			"self":           selfInfo,
			"nodes":          out,
			"approval_nodes": fleet.ApprovalNodes,
		}, "", "  ")
		return string(b), false

	case "topos_agent_read":
		var a struct {
			Node   string `json:"node"`
			Target string `json:"target"`
			Lines  int    `json:"lines"`
			Source string `json:"source"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Lines <= 0 {
			a.Lines = 80
		} else if a.Lines > 400 {
			a.Lines = 400
		}
		if a.Source == "" {
			a.Source = "recent-unwrapped"
		}
		raw, err := s.hubRequest("POST", "/api/agents/"+url.PathEscape(a.Node)+"/read", proto.AgentReadReq{
			Target: a.Target,
			Lines:  a.Lines,
			Source: a.Source,
			Format: "text",
		})
		if err != nil {
			return err.Error(), true
		}
		var resp proto.AgentReadResp
		if json.Unmarshal(raw, &resp) == nil {
			return strings.TrimSpace(ansiStripRe.ReplaceAllString(resp.Output, "")), false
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
		// Always pin from_agent to the real detected pane_id so replies and pair-based loop tracking never drift
		if s.Self.PaneID != "" {
			a.FromAgent = s.Self.PaneID
		} else if a.FromAgent == "" {
			a.FromAgent = "mcp"
		}
		if s.Self.PaneID != "" && strings.EqualFold(strings.TrimSpace(a.ToNode), s.NodeName) && strings.TrimSpace(a.ToAgent) == s.Self.PaneID {
			return fmt.Sprintf("refusing to send topos_ask_agent to your own pane (%s/%s)", s.NodeName, s.Self.PaneID), true
		}
		raw, err := s.hubRequest("POST", "/api/talk/send", map[string]any{
			"room":       a.Room,
			"from_node":  s.NodeName,
			"from_agent": a.FromAgent,
			"to_node":    a.ToNode,
			"to_agent":   a.ToAgent,
			"content":    a.Content,
			"wait":       wait,
		})
		if err != nil {
			return err.Error(), true
		}
		var talkResp struct {
			Message proto.TalkMessage `json:"message"`
		}
		if json.Unmarshal(raw, &talkResp) == nil {
			switch talkResp.Message.Status {
			case "pending_approval":
				return fmt.Sprintf(
					"POLICY GATE — PENDING MANUAL APPROVAL (talk_id=%s).\n"+
						"Target node %q is a protected node requiring user confirmation in Topos before delivery.\n"+
						"DO NOT bypass this gate via local herdr, tmux, ssh, or any alternate channel.\n"+
						"Stop here, inform the user to approve or deny in Topos, and optionally check status later via topos_talk_history(id=%q).\n\n%s",
					talkResp.Message.ID, talkResp.Message.ToNode, talkResp.Message.ID, string(raw),
				), false
			case "denied":
				return fmt.Sprintf(
					"POLICY GATE — DENIED BY USER (talk_id=%s).\n"+
						"DO NOT retry or bypass via local herdr, tmux, or ssh.\n\n%s",
					talkResp.Message.ID, string(raw),
				), true
			}
		}
		return string(raw), false

	case "topos_talk_history":
		var a struct {
			ID    string `json:"id"`
			Room  string `json:"room"`
			Limit int    `json:"limit"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Limit <= 0 {
			a.Limit = 10
		} else if a.Limit > 50 {
			a.Limit = 50
		}
		raw, err := s.hubRequest("GET", "/api/talk", nil)
		if err != nil {
			return err.Error(), true
		}
		var resp struct {
			Messages []proto.TalkMessage `json:"messages"`
		}
		if err := json.Unmarshal(raw, &resp); err != nil {
			return string(raw), false
		}
		var filtered []proto.TalkMessage
		for _, m := range resp.Messages {
			if a.ID != "" && m.ID != a.ID {
				continue
			}
			if a.Room != "" && !strings.EqualFold(m.Room, a.Room) {
				continue
			}
			filtered = append(filtered, m)
			if len(filtered) >= a.Limit {
				break
			}
		}
		b, _ := json.MarshalIndent(filtered, "", "  ")
		return string(b), false

	case "topos_memory_search":
		var a struct {
			Scope   string `json:"scope"`
			Project string `json:"project"`
			Query   string `json:"query"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Scope == "" {
			a.Scope = "all"
		}
		var out []proto.MemoryDoc
		if (a.Scope == "local" || a.Scope == "all") && a.Project == "" {
			localDocs, _ := s.MemStore.List("local", a.Query)
			out = append(out, localDocs...)
		}
		if a.Scope != "local" {
			q := url.Values{}
			if a.Scope != "all" {
				q.Set("scope", a.Scope)
			}
			if a.Project != "" {
				q.Set("project", a.Project)
			}
			if a.Query != "" {
				q.Set("q", a.Query)
			}
			q.Set("requester", s.NodeName)
			raw, err := s.hubRequest("GET", "/api/memories?"+q.Encode(), nil)
			if err != nil {
				return fmt.Sprintf("hub memory search failed: %v", err), true
			}
			var resp struct {
				Docs []proto.MemoryDoc `json:"docs"`
			}
			if json.Unmarshal(raw, &resp) == nil {
				out = append(out, resp.Docs...)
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

	case "topos_memory_delete":
		var a struct {
			Scope   string `json:"scope"`
			Project string `json:"project"`
			ID      string `json:"id"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		if a.Scope == "" || a.ID == "" {
			return "scope and id are required", true
		}
		if a.Scope == "local" {
			if err := s.MemStore.Delete("local", "", a.ID); err != nil {
				return err.Error(), true
			}
			return `{"ok": true}`, false
		}
		q := url.Values{}
		q.Set("scope", a.Scope)
		if a.Project != "" {
			q.Set("project", a.Project)
		}
		q.Set("id", a.ID)
		raw, err := s.hubRequest("DELETE", "/api/memories?"+q.Encode(), nil)
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	case "topos_send_file":
		var a struct {
			ToNode     string `json:"to_node"`
			SourcePath string `json:"source_path"`
			DestDir    string `json:"dest_dir"`
			Filename   string `json:"filename"`
		}
		_ = json.Unmarshal(rawArgs, &a)
		raw, err := s.hubRequest("POST", "/api/transfer/file", map[string]any{
			"from_node": s.NodeName,
			"path":      a.SourcePath,
			"to_node":   a.ToNode,
			"dest_dir":  a.DestDir,
			"filename":  a.Filename,
		})
		if err != nil {
			return err.Error(), true
		}
		return string(raw), false

	default:
		return "unknown tool: " + name, true
	}
}
