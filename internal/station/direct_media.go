package station

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const maxDirectFileSize int64 = 2 << 30 // 2 GiB direct mesh streaming limit

// DirectMediaServer binds strictly to the station's private mesh IP (never 0.0.0.0)
// and serves HMAC-signed GET/HEAD file streams natively via http.ServeContent so
// large videos and artifacts stream peer-to-peer over EasyTier/Tailscale/WireGuard
// without Base64 overhead or Hub/VPS relay bottlenecks.
type DirectMediaServer struct {
	bindIP string
	token  string
	ln     net.Listener
	srv    *http.Server
	url    string
}

func StartDirectMediaServer(bindIP, token string) (*DirectMediaServer, error) {
	ip := net.ParseIP(strings.TrimSpace(bindIP))
	if ip == nil || ip.IsUnspecified() || ip.IsLoopback() {
		return nil, fmt.Errorf("invalid private mesh bind IP %q", bindIP)
	}
	if strings.TrimSpace(token) == "" {
		return nil, fmt.Errorf("direct media server requires shared auth token")
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(ip.String(), "0"))
	if err != nil {
		return nil, err
	}
	tcpAddr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		_ = ln.Close()
		return nil, fmt.Errorf("unexpected listener addr %T", ln.Addr())
	}

	s := &DirectMediaServer{
		bindIP: ip.String(),
		token:  token,
		ln:     ln,
		url:    fmt.Sprintf("http://%s", net.JoinHostPort(ip.String(), strconv.Itoa(tcpAddr.Port))),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/direct/ping", s.handlePing)
	mux.HandleFunc("/direct/file", s.handleFile)

	s.srv = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		if err := s.srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Printf("[toposd] direct media server stopped: %v", err)
		}
	}()
	return s, nil
}

func (s *DirectMediaServer) URL() string {
	if s == nil {
		return ""
	}
	return s.url
}

func (s *DirectMediaServer) BindIP() string {
	if s == nil {
		return ""
	}
	return s.bindIP
}

func (s *DirectMediaServer) Close() {
	if s == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = s.srv.Shutdown(ctx)
}

func setDirectCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Range")
	w.Header().Set("Access-Control-Expose-Headers", "Content-Range, Content-Length, Accept-Ranges")
}

func (s *DirectMediaServer) handlePing(w http.ResponseWriter, r *http.Request) {
	setDirectCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true}`))
}

func (s *DirectMediaServer) handleFile(w http.ResponseWriter, r *http.Request) {
	setDirectCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "GET or HEAD required", http.StatusMethodNotAllowed)
		return
	}
	rawPath := strings.TrimSpace(r.URL.Query().Get("path"))
	expStr := strings.TrimSpace(r.URL.Query().Get("exp"))
	sig := strings.TrimSpace(r.URL.Query().Get("sig"))
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || !proto.VerifyDirectFile(s.token, rawPath, expUnix, sig, time.Now()) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	fullPath, _ := expandUserPath(rawPath)
	fi, err := os.Stat(fullPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if !fi.Mode().IsRegular() {
		http.Error(w, "not a regular file", http.StatusBadRequest)
		return
	}
	if fi.Size() > maxDirectFileSize {
		http.Error(w, "file exceeds 2 GiB direct streaming limit", http.StatusRequestEntityTooLarge)
		return
	}

	f, err := os.Open(fullPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()

	name := filepath.Base(fullPath)
	_, mimeType := classifyFile(name)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=30")
	w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, fi.Size(), fi.ModTime().Unix()))

	safeName := strings.ReplaceAll(name, `"`, "")
	download := r.URL.Query().Get("download") == "1" || r.URL.Query().Get("download") == "true"
	if download {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	} else {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, safeName))
	}
	lowMime := strings.ToLower(mimeType)
	switch {
	case strings.HasPrefix(lowMime, "text/html"):
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
	case strings.HasPrefix(lowMime, "image/svg+xml"):
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}

	http.ServeContent(w, r, name, fi.ModTime(), f)
}
