package station

import (
	"bytes"
	"context"
	"encoding/json"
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
	ln, err := net.Listen("tcp", net.JoinHostPort(ip.String(), "9408"))
	if err != nil {
		ln, err = net.Listen("tcp", net.JoinHostPort(ip.String(), "0"))
		if err != nil {
			return nil, err
		}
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
	mux.HandleFunc("/direct/probe", s.handleProbe)
	mux.HandleFunc("/direct/stream", s.handleStream)
	mux.HandleFunc("/direct/upload", s.handleUpload)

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
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, POST, PUT, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Range, Content-Type")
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

// handleUpload streams raw binary request bodies directly into ~/.topos/uploads/
// without Base64 overhead or Hub relay, authorized by an HMAC-signed upload token.
func (s *DirectMediaServer) handleUpload(w http.ResponseWriter, r *http.Request) {
	setDirectCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost && r.Method != http.MethodPut {
		http.Error(w, "POST or PUT required", http.StatusMethodNotAllowed)
		return
	}
	rawName := strings.TrimSpace(r.URL.Query().Get("filename"))
	expStr := strings.TrimSpace(r.URL.Query().Get("exp"))
	sig := strings.TrimSpace(r.URL.Query().Get("sig"))
	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || !proto.VerifyDirectUpload(s.token, rawName, expUnix, sig, time.Now()) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.ContentLength > maxDirectFileSize {
		http.Error(w, "file exceeds 2 GiB direct upload limit", http.StatusRequestEntityTooLarge)
		return
	}

	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.TempDir()
	}
	dir := filepath.Join(home, ".topos", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	tmp, err := os.CreateTemp(dir, ".upload-*.tmp")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	buf := make([]byte, 256<<10)
	written, err := io.CopyBuffer(tmp, io.LimitReader(r.Body, maxDirectFileSize+1), buf)
	closeErr := tmp.Close()
	if err != nil {
		http.Error(w, fmt.Sprintf("upload stream failed: %v", err), http.StatusBadRequest)
		return
	}
	if closeErr != nil {
		http.Error(w, closeErr.Error(), http.StatusInternalServerError)
		return
	}
	if written == 0 {
		http.Error(w, "empty file payload", http.StatusBadRequest)
		return
	}
	if written > maxDirectFileSize {
		http.Error(w, "file exceeds 2 GiB direct upload limit", http.StatusRequestEntityTooLarge)
		return
	}
	_ = os.Chmod(tmpPath, 0o644)

	fname := fmt.Sprintf("%s-%s", time.Now().Format("20060102-150405"), sanitizeUploadFilename(rawName))
	fullPath := filepath.Join(dir, fname)
	if err := os.Rename(tmpPath, fullPath); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	cleanupTmp = false

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(proto.AgentUploadResp{
		Path:     fullPath,
		Filename: fname,
		Size:     written,
	})
}

func findMediaToolBinary(name string) string {
	if p, err := exec.LookPath(name); err == nil && p != "" {
		return p
	}
	candidates := []string{
		"/opt/homebrew/bin/" + name,
		"/usr/local/bin/" + name,
		"/usr/bin/" + name,
	}
	if runtime.GOOS == "windows" {
		candidates = []string{
			`C:\ffmpeg\bin\` + name + `.exe`,
			`C:\ProgramData\chocolatey\bin\` + name + `.exe`,
		}
	}
	for _, c := range candidates {
		if fi, err := os.Stat(c); err == nil && !fi.IsDir() {
			return c
		}
	}
	return ""
}

func findFFmpegBinary() string {
	return findMediaToolBinary("ffmpeg")
}

// handleProbe returns lightweight ffprobe metadata (duration, resolution, bitrate, size)
// so the custom player can render an accurate timeline and pick the best quality preset.
func (s *DirectMediaServer) handleProbe(w http.ResponseWriter, r *http.Request) {
	setDirectCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET required", http.StatusMethodNotAllowed)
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
	if err != nil || !fi.Mode().IsRegular() {
		http.Error(w, "file not found", http.StatusNotFound)
		return
	}

	resp := map[string]any{
		"size":       fi.Size(),
		"name":       filepath.Base(fullPath),
		"has_ffmpeg": findFFmpegBinary() != "",
	}
	if ffprobe := findMediaToolBinary("ffprobe"); ffprobe != "" {
		pctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		out, perr := exec.CommandContext(pctx, ffprobe,
			"-v", "error",
			"-print_format", "json",
			"-show_entries", "format=duration,bit_rate:stream=codec_type,codec_name,width,height,sample_rate,channels",
			fullPath,
		).Output()
		cancel()
		if perr == nil {
			var parsed struct {
				Format struct {
					Duration string `json:"duration"`
					BitRate  string `json:"bit_rate"`
				} `json:"format"`
				Streams []struct {
					CodecType  string `json:"codec_type"`
					CodecName  string `json:"codec_name"`
					Width      int    `json:"width"`
					Height     int    `json:"height"`
					SampleRate string `json:"sample_rate"`
					Channels   int    `json:"channels"`
				} `json:"streams"`
			}
			if json.Unmarshal(out, &parsed) == nil {
				if dur, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil && dur > 0 {
					resp["duration"] = dur
				}
				if br, err := strconv.ParseInt(parsed.Format.BitRate, 10, 64); err == nil && br > 0 {
					resp["bitrate"] = br
				}
				hasAudio := false
				for _, st := range parsed.Streams {
					if st.CodecType == "video" && st.Width > 0 {
						resp["width"] = st.Width
						resp["height"] = st.Height
						resp["codec"] = st.CodecName
					} else if st.CodecType == "audio" {
						hasAudio = true
						if _, ok := resp["audio_codec"]; !ok {
							resp["audio_codec"] = st.CodecName
							if sr, err := strconv.Atoi(st.SampleRate); err == nil && sr > 0 {
								resp["sample_rate"] = sr
							}
							if st.Channels > 0 {
								resp["channels"] = st.Channels
							}
						}
					}
				}
				resp["has_audio"] = hasAudio
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "private, max-age=60")
	_ = json.NewEncoder(w).Encode(resp)
}

func buildFFmpegStreamArgs(fullPath, quality string, seekSec float64, hwDecodeDarwin bool) []string {
	maxW := 1280
	vBitrate := "1400k"
	vMaxrate := "1800k"
	vBuf := "3000k"
	aBitrate := "96k"
	if quality == "540p" {
		maxW = 960
		vBitrate = "850k"
		vMaxrate = "1100k"
		vBuf = "2000k"
		aBitrate = "64k"
	}

	args := []string{"-hide_banner", "-loglevel", "error"}
	if seekSec > 0 && seekSec < 86400 {
		args = append(args, "-ss", strconv.FormatFloat(seekSec, 'f', 2, 64))
	}
	if runtime.GOOS == "darwin" && hwDecodeDarwin {
		// Full Apple Silicon Media Engine pipeline (GPU decode + scale_vt + h264_videotoolbox):
		// 1-second GOP (-g 30) for instant <0.4s first playable fragment & zero-CPU audio copy.
		args = append(args,
			"-hwaccel", "videotoolbox",
			"-hwaccel_output_format", "videotoolbox_vld",
			"-i", fullPath,
			"-map", "0:v:0",
			"-map", "0:a:0?",
			"-dn",
			"-vf", fmt.Sprintf("scale_vt=w=%d:h=-2", maxW),
			"-c:v", "h264_videotoolbox",
			"-b:v", vBitrate,
			"-g", "30",
			"-c:a", "copy",
			"-f", "mp4",
			"-movflags", "frag_keyframe+empty_moov+default_base_moof",
			"pipe:1",
		)
		return args
	}
	args = append(args,
		"-i", fullPath,
		"-map", "0:v:0",
		"-map", "0:a:0?",
		"-dn",
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", maxW),
	)
	if runtime.GOOS == "darwin" {
		args = append(args,
			"-c:v", "h264_videotoolbox",
			"-pix_fmt", "yuv420p",
			"-b:v", vBitrate,
			"-g", "60",
		)
	} else {
		args = append(args,
			"-c:v", "libx264",
			"-preset", "ultrafast",
			"-tune", "zerolatency",
			"-pix_fmt", "yuv420p",
			"-crf", "26",
			"-maxrate", vMaxrate,
			"-bufsize", vBuf,
			"-g", "60",
		)
	}
	args = append(args,
		"-c:a", "aac",
		"-b:a", aBitrate,
		"-f", "mp4",
		"-movflags", "frag_keyframe+empty_moov+default_base_moof",
		"pipe:1",
	)
	return args
}

// handleStream live-transcodes high-bitrate videos to 540p/720p fragmented MP4
// directly to HTTP stdout (zero disk writes, full GPU VideoToolbox on macOS) with
// fast -ss seeking so 10-30 Mbps recordings play smoothly over mobile P2P links.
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

	quality := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("q")))
	if quality != "540p" {
		quality = "720p"
	}
	var seekSec float64
	if ss := strings.TrimSpace(r.URL.Query().Get("ss")); ss != "" {
		if sec, serr := strconv.ParseFloat(ss, 64); serr == nil && sec > 0 && sec < 86400 {
			seekSec = sec
		}
	}

	runStream := func(hwDecode bool) (wroteAny bool, err error) {
		args := buildFFmpegStreamArgs(fullPath, quality, seekSec, hwDecode)
		cmd := exec.CommandContext(r.Context(), ffmpeg, args...)
		stdout, err := cmd.StdoutPipe()
		if err != nil {
			return false, err
		}
		var stderrBuf bytes.Buffer
		cmd.Stderr = &stderrBuf
		if err := cmd.Start(); err != nil {
			return false, err
		}
		defer func() {
			_ = cmd.Wait()
		}()

		flusher, _ := w.(http.Flusher)
		buf := make([]byte, 64<<10)
		for {
			n, rerr := stdout.Read(buf)
			if n > 0 {
				if !wroteAny {
					w.Header().Set("Content-Type", "video/mp4")
					w.Header().Set("Cache-Control", "no-store")
					w.Header().Set("X-Content-Type-Options", "nosniff")
					w.WriteHeader(http.StatusOK)
					wroteAny = true
				}
				if _, werr := w.Write(buf[:n]); werr != nil {
					return true, nil
				}
				if flusher != nil {
					flusher.Flush()
				}
			}
			if rerr != nil {
				if rerr != io.EOF {
					return wroteAny, rerr
				}
				break
			}
		}
		if !wroteAny {
			return false, fmt.Errorf("ffmpeg produced no output: %s", strings.TrimSpace(stderrBuf.String()))
		}
		return true, nil
	}

	wrote, err := runStream(runtime.GOOS == "darwin")
	if !wrote && err != nil && runtime.GOOS == "darwin" && r.Context().Err() == nil {
		// Graceful fallback to CPU decode + VideoToolbox encode for exotic codecs (e.g. AV1/VP9)
		wrote, err = runStream(false)
	}
	if !wrote && err != nil && r.Context().Err() == nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
}
