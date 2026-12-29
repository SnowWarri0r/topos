package hub

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func newTestDemoServer(t *testing.T, token string, trustCIDRs []string) *Server {
	t.Helper()
	srv, err := NewServer(Config{
		ListenAddr:    "127.0.0.1:0",
		Token:         token,
		UITrustCIDRs:  trustCIDRs,
		DBPath:        filepath.Join(t.TempDir(), "hub.db"),
		ApprovalNodes: []string{"work-laptop"},
		Demo:          true,
	})
	if err != nil {
		t.Fatalf("NewServer failed: %v", err)
	}
	t.Cleanup(func() { _ = srv.Close() })
	return srv
}

func TestServerAuthCIDRAndToken(t *testing.T) {
	srv := newTestDemoServer(t, "secret-token-123", []string{"10.100.0.0/24"})
	h := srv.Routes()

	// 1. Untrusted IP without token -> 401
	req := httptest.NewRequest(http.MethodGet, "/api/fleet", nil)
	req.RemoteAddr = "203.0.113.5:54321"
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for untrusted IP without token, got %d", rr.Code)
	}

	// 2. Untrusted IP with valid Bearer token -> 200
	req2 := httptest.NewRequest(http.MethodGet, "/api/fleet", nil)
	req2.RemoteAddr = "203.0.113.5:54321"
	req2.Header.Set("Authorization", "Bearer secret-token-123")
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid Bearer token, got %d", rr2.Code)
	}

	// 3. Trusted private mesh CIDR without token -> 200
	req3 := httptest.NewRequest(http.MethodGet, "/api/fleet", nil)
	req3.RemoteAddr = "10.100.0.42:54321"
	rr3 := httptest.NewRecorder()
	h.ServeHTTP(rr3, req3)
	if rr3.Code != http.StatusOK {
		t.Fatalf("expected 200 for trusted CIDR, got %d", rr3.Code)
	}
}

func TestTalkMaxHopsCircuitBreaker(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	srv.hopResetWindow = 500 * time.Millisecond
	h := srv.Routes()

	send := func(fromNode, fromAgent, toNode, toAgent string, maxHops int) (*httptest.ResponseRecorder, proto.TalkMessage) {
		payload := fmt.Sprintf(`{"from_node":%q,"from_agent":%q,"to_node":%q,"to_agent":%q,"content":"ping","max_hops":%d}`,
			fromNode, fromAgent, toNode, toAgent, maxHops)
		req := httptest.NewRequest(http.MethodPost, "/api/talk/send", bytes.NewBufferString(payload))
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, req)
		var resp struct {
			Message proto.TalkMessage `json:"message"`
		}
		_ = json.Unmarshal(rr.Body.Bytes(), &resp)
		return rr, resp.Message
	}

	// 1. Rapid A <-> B ping-pong auto-increments server-side regardless of client hops
	rr1, m1 := send("studio-mac", "pane-101", "gpu-rig", "pane-201", 3)
	if rr1.Code != http.StatusAccepted || m1.Hops != 1 {
		t.Fatalf("hop 1 failed: code=%d hops=%d", rr1.Code, m1.Hops)
	}
	rr2, m2 := send("gpu-rig", "pane-201", "studio-mac", "pane-101", 3)
	if rr2.Code != http.StatusAccepted || m2.Hops != 2 {
		t.Fatalf("hop 2 failed: code=%d hops=%d", rr2.Code, m2.Hops)
	}
	rr3, m3 := send("studio-mac", "pane-101", "gpu-rig", "pane-201", 3)
	if rr3.Code != http.StatusAccepted || m3.Hops != 3 {
		t.Fatalf("hop 3 failed: code=%d hops=%d", rr3.Code, m3.Hops)
	}
	// 4th rapid message trips 429 circuit breaker
	rr4, _ := send("gpu-rig", "pane-201", "studio-mac", "pane-101", 3)
	if rr4.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on 4th rapid ping-pong, got %d (%s)", rr4.Code, rr4.Body.String())
	}

	// 2. After reset window expires, hop count automatically resets to 1
	time.Sleep(550 * time.Millisecond)
	rr5, m5 := send("studio-mac", "pane-101", "gpu-rig", "pane-201", 3)
	if rr5.Code != http.StatusAccepted || m5.Hops != 1 {
		t.Fatalf("expected hop reset to 1 after window, got code=%d hops=%d", rr5.Code, m5.Hops)
	}

	// 3. Human Web UI dispatch resets chain immediately
	_, _ = send("gpu-rig", "pane-201", "studio-mac", "pane-101", 3)
	_, _ = send("user", "web", "gpu-rig", "pane-201", 3)
	rr6, m6 := send("studio-mac", "pane-101", "gpu-rig", "pane-201", 3)
	if rr6.Code != http.StatusAccepted || m6.Hops != 1 {
		t.Fatalf("expected hop reset to 1 after user dispatch, got code=%d hops=%d", rr6.Code, m6.Hops)
	}
}

func TestTalkApprovalGateAndStateTransitions(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	h := srv.Routes()

	// Agent-to-agent call targeting protected work-laptop must pause in pending_approval
	sendBody := `{"from_node":"studio-mac","from_agent":"claude","to_node":"work-laptop","to_agent":"pane-301","content":"inspect metrics","hops":1}`
	req := httptest.NewRequest(http.MethodPost, "/api/talk/send", bytes.NewBufferString(sendBody))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusAccepted {
		t.Fatalf("expected 202 pending_approval, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp struct {
		Message proto.TalkMessage `json:"message"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode send resp: %v", err)
	}
	if resp.Message.Status != "pending_approval" {
		t.Fatalf("expected status=pending_approval, got %q", resp.Message.Status)
	}

	// Deny transitions to denied
	denyReq := httptest.NewRequest(http.MethodPost, "/api/talk/"+resp.Message.ID+"/deny", nil)
	denyRR := httptest.NewRecorder()
	h.ServeHTTP(denyRR, denyReq)
	if denyRR.Code != http.StatusOK {
		t.Fatalf("expected 200 on deny, got %d", denyRR.Code)
	}

	// Second deny on already-resolved message must return 409 Conflict
	denyAgain := httptest.NewRequest(http.MethodPost, "/api/talk/"+resp.Message.ID+"/deny", nil)
	denyAgainRR := httptest.NewRecorder()
	h.ServeHTTP(denyAgainRR, denyAgain)
	if denyAgainRR.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate deny, got %d", denyAgainRR.Code)
	}

	// Send another and approve -> completes asynchronously via demo engine
	req2 := httptest.NewRequest(http.MethodPost, "/api/talk/send", bytes.NewBufferString(sendBody))
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req2)
	var resp2 struct {
		Message proto.TalkMessage `json:"message"`
	}
	_ = json.Unmarshal(rr2.Body.Bytes(), &resp2)

	appReq := httptest.NewRequest(http.MethodPost, "/api/talk/"+resp2.Message.ID+"/approve", nil)
	appRR := httptest.NewRecorder()
	h.ServeHTTP(appRR, appReq)
	if appRR.Code != http.StatusOK {
		t.Fatalf("expected 200 on approve, got %d", appRR.Code)
	}

	// Poll briefly for async demo execution to mark done
	deadline := time.Now().Add(2 * time.Second)
	var approvedDone bool
	for time.Now().Before(deadline) {
		m, err := srv.db.GetTalkMessage(resp2.Message.ID)
		if err == nil && m.Status == "done" && m.Reply != "" {
			approvedDone = true
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	if !approvedDone {
		t.Fatal("approved talk message did not finish in demo mode")
	}

	// Same-node call on protected work-laptop (e.g. work-laptop/pane-other -> work-laptop/pane-301)
	// must NOT pause in pending_approval (approval gate is cross-machine only)
	sameNodeBody := `{"from_node":"work-laptop","from_agent":"pane-302","to_node":"work-laptop","to_agent":"pane-301","content":"local sync","hops":1}`
	sameRR := httptest.NewRecorder()
	h.ServeHTTP(sameRR, httptest.NewRequest(http.MethodPost, "/api/talk/send", bytes.NewBufferString(sameNodeBody)))
	if sameRR.Code != http.StatusAccepted {
		t.Fatalf("same-node talk expected 202, got %d (%s)", sameRR.Code, sameRR.Body.String())
	}
	var sameResp struct {
		Message proto.TalkMessage `json:"message"`
	}
	_ = json.Unmarshal(sameRR.Body.Bytes(), &sameResp)
	if sameResp.Message.Status == "pending_approval" {
		t.Fatalf("same-node call on protected node should not pause for approval, got %+v", sameResp.Message)
	}
}

func TestDemoModeEndpoints(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	h := srv.Routes()

	// Fleet returns 3 simulated online nodes
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/api/fleet", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("/api/fleet status=%d", rr.Code)
	}
	var fleet struct {
		Demo  bool                   `json:"demo"`
		Nodes []proto.NodeStatusView `json:"nodes"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &fleet); err != nil {
		t.Fatal(err)
	}
	if !fleet.Demo || len(fleet.Nodes) != 3 {
		t.Fatalf("expected demo=true and 3 nodes, got demo=%v len=%d", fleet.Demo, len(fleet.Nodes))
	}

	// Agent read returns simulated ANSI output
	readReq := httptest.NewRequest(http.MethodPost, "/api/agents/studio-mac/read", bytes.NewBufferString(`{"target":"pane-101","lines":80,"source":"recent-unwrapped","format":"ansi"}`))
	readRR := httptest.NewRecorder()
	h.ServeHTTP(readRR, readReq)
	if readRR.Code != http.StatusOK {
		t.Fatalf("/api/agents/studio-mac/read status=%d", readRR.Code)
	}
	var readResp proto.AgentReadResp
	if err := json.Unmarshal(readRR.Body.Bytes(), &readResp); err != nil || len(readResp.Output) == 0 {
		t.Fatalf("expected non-empty demo ANSI output, got %+v err=%v", readResp, err)
	}
}

func TestMemoryHTTPConflictReturns409(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	h := srv.Routes()

	// Create rev 1
	rr1 := httptest.NewRecorder()
	h.ServeHTTP(rr1, httptest.NewRequest(http.MethodPut, "/api/memories", bytes.NewBufferString(`{"scope":"shared","id":"sync-doc","title":"Sync Doc","content":"v1","origin_node":"studio-mac"}`)))
	if rr1.Code != http.StatusOK {
		t.Fatalf("create expected 200, got %d (%s)", rr1.Code, rr1.Body.String())
	}

	// Update rev 1 -> rev 2
	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, httptest.NewRequest(http.MethodPut, "/api/memories", bytes.NewBufferString(`{"scope":"shared","id":"sync-doc","title":"Sync Doc","content":"v2","base_revision":1,"origin_node":"studio-mac"}`)))
	if rr2.Code != http.StatusOK {
		t.Fatalf("update expected 200, got %d (%s)", rr2.Code, rr2.Body.String())
	}

	// Stale base_revision=1 -> 409 Conflict with preserved conflict_copy
	rr3 := httptest.NewRecorder()
	h.ServeHTTP(rr3, httptest.NewRequest(http.MethodPut, "/api/memories", bytes.NewBufferString(`{"scope":"shared","id":"sync-doc","title":"Sync Doc","content":"stale v1 edit","base_revision":1,"origin_node":"gpu-rig"}`)))
	if rr3.Code != http.StatusConflict {
		t.Fatalf("stale write expected 409 Conflict, got %d (%s)", rr3.Code, rr3.Body.String())
	}
	var conflictBody struct {
		Current      proto.MemoryDoc `json:"current"`
		ConflictCopy proto.MemoryDoc `json:"conflict_copy"`
	}
	if err := json.Unmarshal(rr3.Body.Bytes(), &conflictBody); err != nil {
		t.Fatalf("decode 409 body: %v", err)
	}
	if conflictBody.Current.Revision != 2 || conflictBody.ConflictCopy.ID == "" {
		t.Fatalf("unexpected 409 payload: %+v", conflictBody)
	}
}

func TestAgentUploadImageEndpoint(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	h := srv.Routes()

	body := `{"filename":"bug.png","data_b64":"aGVsbG8="}`
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/agents/studio-mac/upload", bytes.NewBufferString(body)))
	if rr.Code != http.StatusOK {
		t.Fatalf("upload expected 200, got %d (%s)", rr.Code, rr.Body.String())
	}
	var resp proto.AgentUploadResp
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil || resp.Size != 5 || resp.Path == "" {
		t.Fatalf("unexpected upload resp: %+v err=%v", resp, err)
	}
}

func TestResolveAgentTargetFuzzyMatching(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)

	// Exact pane_id
	if got, err := srv.resolveAgentTarget("gpu-rig", "pane-201"); err != nil || got != "pane-201" {
		t.Fatalf("exact pane_id failed: got=%q err=%v", got, err)
	}
	// Agent type ("claude" on gpu-rig -> pane-202, which is idle)
	if got, err := srv.resolveAgentTarget("gpu-rig", "claude"); err != nil || got != "pane-202" {
		t.Fatalf("agent type resolution failed: got=%q err=%v", got, err)
	}
	// Workspace label ("shader-lab" on studio-mac -> pane-102)
	if got, err := srv.resolveAgentTarget("studio-mac", "shader-lab"); err != nil || got != "pane-102" {
		t.Fatalf("workspace label resolution failed: got=%q err=%v", got, err)
	}
	// "auto" on gpu-rig prefers idle agent pane-202 over working pane-201
	if got, err := srv.resolveAgentTarget("gpu-rig", "auto"); err != nil || got != "pane-202" {
		t.Fatalf("auto resolution failed: got=%q err=%v", got, err)
	}
	// Unknown target returns helpful error listing available panes
	if _, err := srv.resolveAgentTarget("gpu-rig", "nonexistent"); err == nil {
		t.Fatal("expected error for nonexistent target")
	}

	// Self-exclusion: when pane-202 calls "auto" on gpu-rig, it must pick pane-201 instead of itself
	if got, err := srv.resolveAgentTarget("gpu-rig", "auto", "pane-202"); err != nil || got != "pane-201" {
		t.Fatalf("expected auto excluding pane-202 to pick pane-201, got=%q err=%v", got, err)
	}

	// Explicit self-call via /api/talk/send returns 400
	h := srv.Routes()
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, httptest.NewRequest(http.MethodPost, "/api/talk/send", bytes.NewBufferString(`{"from_node":"gpu-rig","from_agent":"pane-201","to_node":"gpu-rig","to_agent":"pane-201","content":"self"}`)))
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for explicit self talk, got %d (%s)", rr.Code, rr.Body.String())
	}

	// Top processes endpoint in demo mode
	prRR := httptest.NewRecorder()
	h.ServeHTTP(prRR, httptest.NewRequest(http.MethodGet, "/api/nodes/gpu-rig/procs", nil))
	if prRR.Code != http.StatusOK {
		t.Fatalf("/api/nodes/gpu-rig/procs status=%d", prRR.Code)
	}
	var procs proto.TopProcsResp
	if err := json.Unmarshal(prRR.Body.Bytes(), &procs); err != nil || len(procs.TopCPU) == 0 || len(procs.TopGPU) == 0 {
		t.Fatalf("unexpected demo top procs: %+v err=%v", procs, err)
	}

	// Create session endpoint in demo mode
	crRR := httptest.NewRecorder()
	h.ServeHTTP(crRR, httptest.NewRequest(http.MethodPost, "/api/agents/studio-mac/create", bytes.NewBufferString(`{"label":"new-lab","agent":"claude","cwd":"~/src"}`)))
	if crRR.Code != http.StatusOK {
		t.Fatalf("/api/agents/studio-mac/create status=%d (%s)", crRR.Code, crRR.Body.String())
	}
	var created proto.AgentCreateResp
	if err := json.Unmarshal(crRR.Body.Bytes(), &created); err != nil || created.PaneID == "" {
		t.Fatalf("unexpected create resp: %+v err=%v", created, err)
	}
}

func TestResolveAgentTargetDisambiguation(t *testing.T) {
	srv := newTestDemoServer(t, "", nil)
	srv.mu.Lock()
	srv.nodes["mini"] = &nodeState{
		Online: true,
		Agents: []proto.AgentInfo{
			{NodeName: "mini", PaneID: "w4:p1", WorkspaceID: "w4", WorkspaceLabel: "game", Agent: "claude", Status: "idle"},
			{NodeName: "mini", PaneID: "w4:p2", WorkspaceID: "w4", WorkspaceLabel: "game", Agent: "shell", Status: "idle"},
			{NodeName: "mini", PaneID: "w8:p1", WorkspaceID: "w8", WorkspaceLabel: "ticket", Agent: "claude", Status: "idle"},
			{NodeName: "mini", PaneID: "wH:pA", WorkspaceID: "wH", WorkspaceLabel: "agy", Agent: "agy", Status: "working"},
			{NodeName: "mini", PaneID: "wM:p1", WorkspaceID: "wM", WorkspaceLabel: "game agy", Agent: "agy", Status: "idle"},
		},
	}
	srv.mu.Unlock()

	// Exact workspace label "game" must uniquely resolve to w4:p1 (ignoring shell tab w4:p2)
	if got, err := srv.resolveAgentTarget("mini", "game"); err != nil || got != "w4:p1" {
		t.Fatalf("expected unique workspace 'game' -> w4:p1, got=%q err=%v", got, err)
	}

	// Ambiguous agent type "claude" (2 panes) must refuse instead of silently misrouting
	if got, err := srv.resolveAgentTarget("mini", "claude"); err == nil {
		t.Fatalf("expected disambiguation error for 'claude', got %q", got)
	}

	// Ambiguous agent type "agy" (2 panes) must refuse when neither is excluded
	if got, err := srv.resolveAgentTarget("mini", "agy"); err == nil {
		t.Fatalf("expected disambiguation error for 'agy', got %q", got)
	}

	// When caller wH:pA excludes itself, "agy" resolves uniquely to wM:p1
	if got, err := srv.resolveAgentTarget("mini", "agy", "wH:pA"); err != nil || got != "wM:p1" {
		t.Fatalf("expected 'agy' excluding wH:pA -> wM:p1, got=%q err=%v", got, err)
	}

	// Ambiguous substring "gam" matches both "game" and "game agy" -> must refuse
	if got, err := srv.resolveAgentTarget("mini", "gam"); err == nil {
		t.Fatalf("expected disambiguation error for substring 'gam', got %q", got)
	}
}
