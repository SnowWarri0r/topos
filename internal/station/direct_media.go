package station

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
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
	mux.HandleFunc("/direct/stream", s.handleStream)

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

func findFFmpegBinary() string {
	if p, err := exec.LookPath("ffmpeg"); err == nil && p != "" {
		return p
	}
	candidates := []string{
		"/opt/homebrew/bin/ffmpeg",
		"/usr/local/bin/ffmpeg",
		"/usr/bin/ffmpeg",
	}
	if runtime.GOOS == "windows" {
		candidates = []string{
			`C:\ffmpeg\bin\ffmpeg.exe`,
			`C:\ProgramData\chocolatey\bin\ffmpeg.exe`,
		}
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

// handleStream live-transcodes high-bitrate videos to ~2 Mbps 720p fragmented MP4
// directly to HTTP stdout (zero disk writes, hardware VideoToolbox on macOS) so
// 10-30 Mbps recordings play smoothly over mobile / P2P mesh links.
func (s *DirectMediaServer) handleStream(w http.ResponseWriter, r *http.Request) {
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

	ffmpeg := findFFmpegBinary()
	if ffmpeg == "" {
		http.Error(w, "ffmpeg not available on station", http.StatusNotImplemented)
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
	if r.Method == http.MethodHead {
		w.Header().Set("Content-Type", "video/mp4")
		w.WriteHeader(http.StatusOK)
		return
	}

	args := []string{"-hide_banner", "-loglevel", "error"}
	if ss := strings.TrimSpace(r.URL.Query().Get("ss")); ss != "" {
		if sec, serr := strconv.ParseFloat(ss, 64); serr == nil && sec > 0 && sec < 86400 {
			args = append(args, "-ss", strconv.FormatFloat(sec, 'f', 2, 64))
		}
	}
	args = append(args,
		"-i", fullPath,
		"-map", "0:v:0",
		"-map", "0:a:0?",
		"-vf", "scale='min(1280,iw)':-2",
	)
	if runtime.GOOS == "darwin" {
		args = append(args,
			"-c:v", "h264_videotoolbox",
			"-pix_fmt", "yuv420p",
			"-b:v", "2000k",
			"-maxrate", "2400k",
			"-bufsize", "4000k",
			"-g", "60",
		)
	} else {
		args = append(args,
			"-c:v", "libx264",
			"-preset", "ultrafast",
			"-tune", "zerolatency",
			"-pix_fmt", "yuv420p",
			"-crf", "25",
			"-maxrate", "2200k",
			"-bufsize", "4000k",
			"-g", "60",
		)
	}
	args = append(args,
		"-c:a", "aac",
		"-b:a", "128k",
		"-f", "mp4",
		"-movflags", "frag_keyframe+empty_moov+default_base_moof",
		"pipe:1",
	)

	cmd := exec.CommandContext(r.Context(), ffmpeg, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := cmd.Start(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer func() {
		_ = cmd.Wait()
	}()

	w.Header().Set("Content-Type", "video/mp4")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	flusher, _ := w.(http.Flusher)
	buf := make([]byte, 64<<10)
	for {
		n, rerr := stdout.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			if flusher != nil {
				flusher.Flush()
			}
		}
		if rerr != nil {
			if rerr != io.EOF {
				return
			}
			break
		}
	}
}
