package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestMCPProtocolInitializePingAndAnnotations(t *testing.T) {
	srv, err := NewServer("http://127.0.0.1:0", "studio-mac", "", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	// Negotiate newer protocol version
	initResp := srv.handle(rpcReq{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`1`),
		Method:  "initialize",
		Params:  json.RawMessage(`{"protocolVersion":"2025-03-26"}`),
	})
	if initResp.Error != nil {
		t.Fatalf("initialize error: %+v", initResp.Error)
	}
	resMap := initResp.Result.(map[string]any)
	if resMap["protocolVersion"] != "2025-03-26" {
		t.Fatalf("expected negotiated 2025-03-26, got %v", resMap["protocolVersion"])
	}

	// Ping returns empty object without error
	pingResp := srv.handle(rpcReq{
		JSONRPC: "2.0",
		ID:      json.RawMessage(`2`),
		Method:  "ping",
	})
	if pingResp.Error != nil {
		t.Fatalf("ping failed: %+v", pingResp.Error)
	}

	// Verify all 7 tools exist and read-only tools carry readOnlyHint=true
	listResp := srv.handle(rpcReq{JSONRPC: "2.0", ID: json.RawMessage(`3`), Method: "tools/list"})
	tools := listResp.Result.(map[string]any)["tools"].([]map[string]any)
	if len(tools) != 7 {
		t.Fatalf("expected 7 MCP tools, got %d", len(tools))
	}
	roTools := map[string]bool{
		"topos_fleet_status":  false,
		"topos_agent_read":    false,
		"topos_talk_history":  false,
		"topos_memory_search": false,
	}
	for _, tl := range tools {
		name := tl["name"].(string)
		if _, ok := roTools[name]; ok {
			ann := tl["annotations"].(map[string]any)
			if ann["readOnlyHint"] != true {
				t.Errorf("tool %s expected readOnlyHint=true", name)
			}
			roTools[name] = true
		}
	}
	for name, seen := range roTools {
		if !seen {
			t.Errorf("missing expected read-only tool %s", name)
		}
	}
}

func TestMCPToolsWithMockHub(t *testing.T) {
	var lastReadReq proto.AgentReadReq
	var lastMemQuery string
	var lastDeletedID string

	mockHub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/fleet":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"approval_nodes": []string{"work-laptop"},
				"nodes": []proto.NodeStatusView{
					{
						Hello:  proto.StationHello{NodeName: "gpu-rig", OS: "windows", Arch: "amd64", EasyTierIP: "10.100.0.12"},
						Online: true,
						Metrics: &proto.HardwareMetrics{
							CPUPercent: 42,
							MemUsedGB:  32, MemTotalGB: 64, MemPercent: 50,
							Disks: []proto.DiskInfo{{Mount: "C:", FreeGB: 100, TotalGB: 400}},
							GPUs:  []proto.GPUInfo{{Name: "RTX 4090", UtilPercent: 75, MemUsedMB: 12288, MemTotalMB: 24576, TempC: 65}},
						},
						Agents: []proto.AgentInfo{
							{NodeName: "gpu-rig", PaneID: "w1:p1", WorkspaceLabel: "render", Agent: "codex", Status: "idle"},
							{NodeName: "gpu-rig", PaneID: "w1:p2", WorkspaceLabel: "render", Agent: "shell", Status: "idle"},
						},
					},
				},
			})

		case r.Method == http.MethodPost && r.URL.Path == "/api/agents/gpu-rig/read":
			_ = json.NewDecoder(r.Body).Decode(&lastReadReq)
			_ = json.NewEncoder(w).Encode(proto.AgentReadResp{
				Output: "\x1b[38;2;52;211;153mAll tests passed!\x1b[0m\n",
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/talk":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"messages": []proto.TalkMessage{
					{ID: "t1", Room: "render", FromNode: "studio-mac", ToNode: "gpu-rig", Status: "done", Reply: "ok"},
					{ID: "t2", Room: "ops", FromNode: "studio-mac", ToNode: "work-laptop", Status: "pending_approval"},
				},
			})

		case r.Method == http.MethodGet && r.URL.Path == "/api/memories":
			lastMemQuery = r.URL.RawQuery
			_ = json.NewEncoder(w).Encode(map[string]any{
				"docs": []proto.MemoryDoc{{ID: "note-1", Scope: "project", Project: "shader-lab", Title: "OptiX", Revision: 2}},
			})

		case r.Method == http.MethodDelete && r.URL.Path == "/api/memories":
			lastDeletedID = r.URL.Query().Get("id")
			_, _ = w.Write([]byte(`{"ok":true}`))

		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mockHub.Close()

	srv, err := NewServer(mockHub.URL, "studio-mac", "tok", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	// 1. Compact fleet status excludes plain shell tabs by default & reports shell_count
	fleetOut, isErr := srv.callTool("topos_fleet_status", json.RawMessage(`{"node":"gpu-rig"}`))
	if isErr || !strings.Contains(fleetOut, `"shell_count": 1`) || !strings.Contains(fleetOut, `"pane_id": "w1:p1"`) || strings.Contains(fleetOut, `"pane_id": "w1:p2"`) {
		t.Fatalf("unexpected compact fleet output (isErr=%v): %s", isErr, fleetOut)
	}

	// 2. agent_read requests plain-text recent-unwrapped and strips ANSI codes
	readOut, isErr := srv.callTool("topos_agent_read", json.RawMessage(`{"node":"gpu-rig","target":"w1:p1","lines":120}`))
	if isErr || lastReadReq.Format != "text" || lastReadReq.Source != "recent-unwrapped" || lastReadReq.Lines != 120 {
		t.Fatalf("agent_read request mismatch: req=%+v err=%v", lastReadReq, isErr)
	}
	if readOut != "All tests passed!" {
		t.Fatalf("expected stripped plain text, got %q", readOut)
	}

	// 3. talk_history filters by room
	talkOut, isErr := srv.callTool("topos_talk_history", json.RawMessage(`{"room":"ops"}`))
	if isErr || !strings.Contains(talkOut, `"t2"`) || strings.Contains(talkOut, `"t1"`) {
		t.Fatalf("unexpected talk_history output: %s", talkOut)
	}

	// 4. memory_search forwards project filter
	memOut, isErr := srv.callTool("topos_memory_search", json.RawMessage(`{"scope":"project","project":"shader-lab","query":"optix"}`))
	if isErr || !strings.Contains(lastMemQuery, "project=shader-lab") || !strings.Contains(memOut, `"revision": 2`) {
		t.Fatalf("memory_search failed: query=%q out=%s err=%v", lastMemQuery, memOut, isErr)
	}

	// 5. memory_delete hits Hub DELETE
	delOut, isErr := srv.callTool("topos_memory_delete", json.RawMessage(`{"scope":"project","project":"shader-lab","id":"note-1"}`))
	if isErr || lastDeletedID != "note-1" || !strings.Contains(delOut, "ok") {
		t.Fatalf("memory_delete failed: id=%q out=%s err=%v", lastDeletedID, delOut, isErr)
	}
}
