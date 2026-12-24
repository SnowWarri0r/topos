package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestParseRangeHeader(t *testing.T) {
	cases := []struct {
		hdr      string
		ok       bool
		start    int64
		end      int64
		isSuffix bool
		suffix   int64
	}{
		{"bytes=0-1", true, 0, 1, false, 0},
		{"bytes=0-", true, 0, -1, false, 0},
		{"bytes=1024-2047", true, 1024, 2047, false, 0},
		{"bytes=-500", true, 0, 0, true, 500},
		{"bytes=500-100", false, 0, 0, false, 0},
		{"items=0-10", false, 0, 0, false, 0},
		{"bytes=-", false, 0, 0, false, 0},
	}
	for _, tc := range cases {
		got, ok := parseRangeHeader(tc.hdr)
		if ok != tc.ok {
			t.Fatalf("parseRangeHeader(%q): ok=%v want %v", tc.hdr, ok, tc.ok)
		}
		if !ok {
			continue
		}
		if got.start != tc.start || got.end != tc.end || got.isSuffix != tc.isSuffix || got.suffix != tc.suffix {
			t.Fatalf("parseRangeHeader(%q) = %+v, want start=%d end=%d suffix=%v/%d",
				tc.hdr, got, tc.start, tc.end, tc.isSuffix, tc.suffix)
		}
	}
}

func TestDemoFilesAndRangeStreaming(t *testing.T) {
	srv, err := NewServer(Config{
		ListenAddr: ":0",
		Token:      "test-tok",
		Demo:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	h := srv.Routes()

	// 1. List artifacts
	req := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/files?mode=recent", nil)
	req.Header.Set("Authorization", "Bearer test-tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("files list status=%d body=%s", rec.Code, rec.Body.String())
	}
	var list proto.FileListResp
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Entries) < 3 {
		t.Fatalf("expected >= 3 demo artifacts, got %d", len(list.Entries))
	}

	// 2. Full SVG fetch should have safe CSP
	svgPath := url.QueryEscape(list.Entries[0].Path)
	req2 := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/file?path="+svgPath, nil)
	req2.Header.Set("Authorization", "Bearer test-tok")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("svg fetch status=%d", rec2.Code)
	}
	if !strings.Contains(rec2.Header().Get("Content-Type"), "image/svg+xml") {
		t.Fatalf("unexpected mime: %s", rec2.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec2.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Fatalf("expected safe SVG CSP, got %q", rec2.Header().Get("Content-Security-Policy"))
	}

	// 3. Range 206 streaming (for video/audio seeking)
	mdPath := url.QueryEscape(list.Entries[1].Path)
	req3 := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/file?path="+mdPath, nil)
	req3.Header.Set("Authorization", "Bearer test-tok")
	req3.Header.Set("Range", "bytes=0-15")
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusPartialContent {
		t.Fatalf("range status=%d want 206, body=%s", rec3.Code, rec3.Body.String())
	}
	if rec3.Body.Len() != 16 {
		t.Fatalf("range len=%d want 16", rec3.Body.Len())
	}
	if !strings.HasPrefix(rec3.Header().Get("Content-Range"), "bytes 0-15/") {
		t.Fatalf("unexpected Content-Range: %s", rec3.Header().Get("Content-Range"))
	}

	// 4. HTML preview should be sandboxed
	htmlPath := url.QueryEscape(list.Entries[2].Path)
	req4 := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/file?path="+htmlPath, nil)
	req4.Header.Set("Authorization", "Bearer test-tok")
	rec4 := httptest.NewRecorder()
	h.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("html fetch status=%d", rec4.Code)
	}
	if !strings.Contains(rec4.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("expected sandbox CSP for HTML, got %q", rec4.Header().Get("Content-Security-Policy"))
	}

	// 5. Out-of-bounds range returns 416
	req5 := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/file?path="+mdPath, nil)
	req5.Header.Set("Authorization", "Bearer test-tok")
	req5.Header.Set("Range", "bytes=999999-")
	rec5 := httptest.NewRecorder()
	h.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("out-of-range status=%d want 416", rec5.Code)
	}

	// 6. Session-isolated agent artifacts endpoint
	req6 := httptest.NewRequest(http.MethodGet, "/api/agents/studio-mac/artifacts?pane=pane-101&filter=artifacts", nil)
	req6.Header.Set("Authorization", "Bearer test-tok")
	rec6 := httptest.NewRecorder()
	h.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusOK {
		t.Fatalf("agent artifacts status=%d body=%s", rec6.Code, rec6.Body.String())
	}
	var artResp proto.AgentArtifactsResp
	if err := json.Unmarshal(rec6.Body.Bytes(), &artResp); err != nil {
		t.Fatal(err)
	}
	if len(artResp.Entries) < 3 || artResp.SessionDir == "" {
		t.Fatalf("unexpected agent artifacts response: %+v", artResp)
	}
}
