package station

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestDirectMediaHMACAndRangeStreaming(t *testing.T) {
	dir := t.TempDir()
	sample := bytes.Repeat([]byte("0123456789abcdef"), 4096) // 64 KiB
	p := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(p, sample, 0o644); err != nil {
		t.Fatal(err)
	}

	secret := "test-mesh-secret"
	srv := &DirectMediaServer{bindIP: "10.0.0.2", token: secret}
	mux := http.NewServeMux()
	mux.HandleFunc("/direct/ping", srv.handlePing)
	mux.HandleFunc("/direct/file", srv.handleFile)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	// 1. Ping works
	resp, err := http.Get(ts.URL + "/direct/ping")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("ping failed: %v %v", resp, err)
	}
	_ = resp.Body.Close()

	// 2. Reject missing/tampered/expired signatures
	badResp, _ := http.Get(ts.URL + "/direct/file?path=" + url.QueryEscape(p) + "&exp=9999999999&sig=deadbeef")
	if badResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for bad sig, got %d", badResp.StatusCode)
	}
	_ = badResp.Body.Close()

	expPast := time.Now().Add(-1 * time.Minute).Unix()
	pastSig := proto.SignDirectFile(secret, p, expPast)
	pastResp, _ := http.Get(ts.URL + "/direct/file?path=" + url.QueryEscape(p) + "&exp=" + strconv.FormatInt(expPast, 10) + "&sig=" + pastSig)
	if pastResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for expired sig, got %d", pastResp.StatusCode)
	}
	_ = pastResp.Body.Close()

	// 3. Valid signed Range request returns exact 206 Partial Content
	exp := time.Now().Add(1 * time.Hour).Unix()
	sig := proto.SignDirectFile(secret, p, exp)
	u := ts.URL + "/direct/file?path=" + url.QueryEscape(p) + "&exp=" + strconv.FormatInt(exp, 10) + "&sig=" + sig
	req, _ := http.NewRequest("GET", u, nil)
	req.Header.Set("Range", "bytes=100-199")
	okResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer okResp.Body.Close()
	if okResp.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206, got %d", okResp.StatusCode)
	}
	got, _ := io.ReadAll(okResp.Body)
	if !bytes.Equal(got, sample[100:200]) {
		t.Fatalf("range bytes mismatch: len=%d", len(got))
	}
	if okResp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("expected CORS header, got %q", okResp.Header.Get("Access-Control-Allow-Origin"))
	}
}
