package hub

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestQuietHoursWindow(t *testing.T) {
	overnight := proto.AlertPolicy{QuietEnabled: true, QuietStart: "23:00", QuietEnd: "08:00"}
	if !isWithinQuietHours(overnight, time.Date(2026, 12, 27, 23, 30, 0, 0, time.UTC)) {
		t.Fatal("23:30 should be inside 23:00-08:00")
	}
	if !isWithinQuietHours(overnight, time.Date(2026, 12, 27, 7, 59, 0, 0, time.UTC)) {
		t.Fatal("07:59 should be inside 23:00-08:00")
	}
	if isWithinQuietHours(overnight, time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)) {
		t.Fatal("12:00 should be outside 23:00-08:00")
	}

	daytime := proto.AlertPolicy{QuietEnabled: true, QuietStart: "13:00", QuietEnd: "15:00"}
	if !isWithinQuietHours(daytime, time.Date(2026, 12, 27, 14, 0, 0, 0, time.UTC)) {
		t.Fatal("14:00 should be inside 13:00-15:00")
	}
	if isWithinQuietHours(daytime, time.Date(2026, 12, 27, 16, 0, 0, 0, time.UTC)) {
		t.Fatal("16:00 should be outside 13:00-15:00")
	}
}

func TestUIPrefsAlertPolicyClipboardWoLAndTransfer(t *testing.T) {
	srv := newTestDemoServer(t, "tok", nil)
	h := srv.Routes()

	doReq := func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer tok")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// 1. Synced UI prefs round-trip
	rec := doReq(http.MethodPut, "/api/prefs", `{"pinned_agents":["studio-mac|ws-1"],"custom_snippets":["run tests"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT /api/prefs status=%d body=%s", rec.Code, rec.Body.String())
	}
	recGet := doReq(http.MethodGet, "/api/prefs", "")
	var prefs proto.UIPrefs
	if err := json.Unmarshal(recGet.Body.Bytes(), &prefs); err != nil || len(prefs.PinnedAgents) != 1 || len(prefs.CustomSnippets) != 1 {
		t.Fatalf("GET /api/prefs unexpected: %+v", prefs)
	}

	// 2. Alert policy update + readback
	recPol := doReq(http.MethodPut, "/api/settings/alerts", `{"min_disk_gb":12,"max_gpu_temp":82,"quiet_enabled":true,"quiet_start":"23:30","quiet_end":"07:30","node_overrides":{"studio-mac":{"min_disk_gb":8}}}`)
	if recPol.Code != http.StatusOK {
		t.Fatalf("PUT /api/settings/alerts status=%d body=%s", recPol.Code, recPol.Body.String())
	}
	gotPol := srv.alerter.GetPolicy()
	if gotPol.MinDiskFreeGB != 12 || !gotPol.QuietEnabled || gotPol.NodeOverrides["studio-mac"].MinDiskFreeGB != 8 {
		t.Fatalf("policy not applied: %+v", gotPol)
	}

	// 3. Clipboard write & read
	if r := doReq(http.MethodPost, "/api/nodes/studio-mac/clipboard", `{"text":"hello"}`); r.Code != http.StatusOK {
		t.Fatalf("clipboard write status=%d", r.Code)
	}
	if r := doReq(http.MethodGet, "/api/nodes/studio-mac/clipboard", ""); r.Code != http.StatusOK {
		t.Fatalf("clipboard read status=%d", r.Code)
	}

	// 4. Wake-on-LAN via online peer
	if r := doReq(http.MethodPost, "/api/nodes/gpu-rig/wol", `{"mac":"AA:BB:CC:DD:EE:FF"}`); r.Code != http.StatusOK {
		t.Fatalf("wol status=%d body=%s", r.Code, r.Body.String())
	}

	// 5. Cross-node file transfer succeeds between allowed nodes
	rXfer := doReq(http.MethodPost, "/api/transfer/file", `{"from_node":"studio-mac","path":"/workspace/demo-artifacts/render-preview.svg","to_node":"gpu-rig"}`)
	if rXfer.Code != http.StatusOK {
		t.Fatalf("transfer status=%d body=%s", rXfer.Code, rXfer.Body.String())
	}

	// 6. Cross-node file transfer into protected work-laptop is blocked
	rBlocked := doReq(http.MethodPost, "/api/transfer/file", `{"from_node":"studio-mac","path":"/workspace/demo-artifacts/render-preview.svg","to_node":"work-laptop"}`)
	if rBlocked.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for protected node file transfer, got %d (%s)", rBlocked.Code, rBlocked.Body.String())
	}

	// 7. Token usage aggregation endpoint
	rUsage := doReq(http.MethodGet, "/api/usage?days=7", "")
	if rUsage.Code != http.StatusOK {
		t.Fatalf("GET /api/usage status=%d body=%s", rUsage.Code, rUsage.Body.String())
	}
	var uResp struct {
		Totals  usageAgg   `json:"totals"`
		ByNode  []usageAgg `json:"by_node"`
		ByAgent []usageAgg `json:"by_agent"`
		ByModel []usageAgg `json:"by_model"`
	}
	if err := json.Unmarshal(rUsage.Body.Bytes(), &uResp); err != nil {
		t.Fatal(err)
	}
	if uResp.Totals.TotalTokens <= 0 || len(uResp.ByNode) < 2 || len(uResp.ByAgent) < 2 {
		t.Fatalf("unexpected usage summary: %+v", uResp)
	}
}
