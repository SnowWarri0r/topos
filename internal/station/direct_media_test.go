package station

import (
	"bytes"
	"context"
	"encoding/json"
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

func TestDirectUploadAndCrossNodePull(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	secret := "test-upload-secret"
	srv := &DirectMediaServer{bindIP: "127.0.0.1", token: secret}
	mux := http.NewServeMux()
	mux.HandleFunc("/direct/file", srv.handleFile)
	mux.HandleFunc("/direct/upload", srv.handleUpload)
	ts := httptest.NewServer(mux)
	defer ts.Close()

	payload := bytes.Repeat([]byte("TOPOS-P2P-STREAM-0123456789\n"), 4096) // ~112 KiB
	exp := time.Now().Add(10 * time.Minute).Unix()

	// 1. File-read signature must NOT be accepted for upload (domain separation)
	readSig := proto.SignDirectFile(secret, "demo.bin", exp)
	replayReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/direct/upload?filename=demo.bin&exp="+strconv.FormatInt(exp, 10)+"&sig="+readSig, bytes.NewReader(payload))
	replayResp, err := http.DefaultClient.Do(replayReq)
	if err != nil {
		t.Fatal(err)
	}
	_ = replayResp.Body.Close()
	if replayResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for replayed file-read sig on upload, got %d", replayResp.StatusCode)
	}

	// 2. Valid signed direct binary upload streams straight to ~/.topos/uploads/
	upSig := proto.SignDirectUpload(secret, "build-artifact.tar.gz", exp)
	upURL := ts.URL + "/direct/upload?filename=" + url.QueryEscape("build-artifact.tar.gz") + "&exp=" + strconv.FormatInt(exp, 10) + "&sig=" + upSig
	upReq, _ := http.NewRequest(http.MethodPost, upURL, bytes.NewReader(payload))
	upResp, err := http.DefaultClient.Do(upReq)
	if err != nil {
		t.Fatal(err)
	}
	defer upResp.Body.Close()
	if upResp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(upResp.Body)
		t.Fatalf("expected 200 on direct upload, got %d: %s", upResp.StatusCode, string(body))
	}
	var uploaded proto.AgentUploadResp
	if err := json.NewDecoder(upResp.Body).Decode(&uploaded); err != nil {
		t.Fatal(err)
	}
	if uploaded.Size != int64(len(payload)) {
		t.Fatalf("uploaded size = %d, want %d", uploaded.Size, len(payload))
	}
	gotDisk, err := os.ReadFile(uploaded.Path)
	if err != nil || !bytes.Equal(gotDisk, payload) {
		t.Fatalf("uploaded file mismatch: err=%v len=%d", err, len(gotDisk))
	}

	// 3. Cross-node P2P pull streams directly from /direct/file to destDir
	inbox := t.TempDir()
	fileSig := proto.SignDirectFile(secret, uploaded.Path, exp)
	pullURL := ts.URL + "/direct/file?path=" + url.QueryEscape(uploaded.Path) + "&exp=" + strconv.FormatInt(exp, 10) + "&sig=" + fileSig
	pulled, err := pullIncomingFile(context.Background(), proto.FilePullReq{
		URL:      pullURL,
		Filename: "../../escape/received.tar.gz",
		DestDir:  inbox,
	})
	if err != nil {
		t.Fatalf("pullIncomingFile failed: %v", err)
	}
	if pulled.Filename != "received.tar.gz" || filepath.Dir(pulled.Path) != inbox || pulled.Size != int64(len(payload)) {
		t.Fatalf("unexpected pull result: %+v", pulled)
	}
	gotPulled, err := os.ReadFile(pulled.Path)
	if err != nil || !bytes.Equal(gotPulled, payload) {
		t.Fatalf("pulled file mismatch: err=%v len=%d", err, len(gotPulled))
	}

	// 4. Reject SSRF targeting public IP
	if _, err := pullIncomingFile(context.Background(), proto.FilePullReq{
		URL:      "http://8.8.8.8:9408/direct/file?path=/etc/passwd&exp=9999999999&sig=abc",
		Filename: "evil.txt",
		DestDir:  inbox,
	}); err == nil {
		t.Fatalf("expected error rejecting public IP pull URL")
	}
}
