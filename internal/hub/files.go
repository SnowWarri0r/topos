package hub

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const (
	hubFileChunkSize   int64 = 2 << 20   // 2 MiB chunk size for cross-node file transfer
	hubFirstChunkSize  int64 = 256 << 10 // 256 KiB fast-start first chunk for instant TTFB
	hubStreamChunkSize int64 = 512 << 10 // 512 KiB pipelined streaming chunks over relay
)

func (s *Server) handleNodeFiles(w http.ResponseWriter, r *http.Request, nodeName string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	req := proto.FileListReq{
		Dir:    r.URL.Query().Get("dir"),
		Mode:   r.URL.Query().Get("mode"),
		Filter: r.URL.Query().Get("filter"),
		Limit:  limit,
	}
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	raw, err := s.callStation(ctx, nodeName, "fs.list", req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

func (s *Server) handleAgentArtifacts(w http.ResponseWriter, r *http.Request, nodeName string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	pane := strings.TrimSpace(r.URL.Query().Get("pane"))
	req := proto.AgentArtifactsReq{
		PaneID:    pane,
		Agent:     strings.TrimSpace(r.URL.Query().Get("agent")),
		SessionID: strings.TrimSpace(r.URL.Query().Get("session_id")),
		Cwd:       strings.TrimSpace(r.URL.Query().Get("cwd")),
		Filter:    strings.TrimSpace(r.URL.Query().Get("filter")),
	}
	if lim, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && lim > 0 {
		req.Limit = lim
	}

	// Hydrate authoritative agent/session_id/cwd from live Hub snapshot when available
	if pane != "" {
		s.mu.RLock()
		if st, ok := s.nodes[nodeName]; ok {
			for _, ag := range st.Agents {
				if ag.PaneID == pane {
					if ag.Agent != "" {
						req.Agent = ag.Agent
					}
					if ag.SessionID != "" {
						req.SessionID = ag.SessionID
					}
					if ag.Cwd != "" {
						req.Cwd = ag.Cwd
					}
					break
				}
			}
		}
		s.mu.RUnlock()
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	raw, err := s.callStation(ctx, nodeName, "fs.agent_artifacts", req)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

func (s *Server) fetchFileChunk(ctx context.Context, nodeName string, req proto.FileReadReq) (proto.FileReadResp, error) {
	raw, err := s.callStation(ctx, nodeName, "fs.read", req)
	if err != nil {
		return proto.FileReadResp{}, err
	}
	var resp proto.FileReadResp
	if err := json.Unmarshal(raw, &resp); err != nil {
		return proto.FileReadResp{}, err
	}
	return resp, nil
}

type parsedRange struct {
	start    int64
	end      int64 // -1 means open-ended
	isSuffix bool
	suffix   int64
}

func parseRangeHeader(hdr string) (parsedRange, bool) {
	hdr = strings.TrimSpace(hdr)
	if !strings.HasPrefix(hdr, "bytes=") {
		return parsedRange{}, false
	}
	spec := strings.TrimSpace(strings.TrimPrefix(hdr, "bytes="))
	// Only handle the first byte range spec
	if idx := strings.IndexByte(spec, ','); idx >= 0 {
		spec = strings.TrimSpace(spec[:idx])
	}
	dash := strings.IndexByte(spec, '-')
	if dash < 0 {
		return parsedRange{}, false
	}
	left := strings.TrimSpace(spec[:dash])
	right := strings.TrimSpace(spec[dash+1:])
	if left == "" {
		if right == "" {
			return parsedRange{}, false
		}
		n, err := strconv.ParseInt(right, 10, 64)
		if err != nil || n <= 0 {
			return parsedRange{}, false
		}
		return parsedRange{isSuffix: true, suffix: n}, true
	}
	start, err := strconv.ParseInt(left, 10, 64)
	if err != nil || start < 0 {
		return parsedRange{}, false
	}
	if right == "" {
		return parsedRange{start: start, end: -1}, true
	}
	end, err := strconv.ParseInt(right, 10, 64)
	if err != nil || end < start {
		return parsedRange{}, false
	}
	return parsedRange{start: start, end: end}, true
}

func setSafeFileHeaders(w http.ResponseWriter, meta proto.FileReadResp, download bool) {
	mimeType := meta.Mime
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Accept-Ranges", "bytes")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, max-age=15")
	if meta.ModTime > 0 {
		w.Header().Set("ETag", fmt.Sprintf(`"%x-%x"`, meta.Size, meta.ModTime))
	}
	safeName := filepath.Base(meta.Name)
	safeName = strings.ReplaceAll(safeName, `"`, "")
	if download {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, safeName))
	} else {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, safeName))
	}
	// Isolate executable document types so workspace artifacts can never access Hub cookies/origin
	lowMime := strings.ToLower(mimeType)
	switch {
	case strings.HasPrefix(lowMime, "text/html"):
		w.Header().Set("Content-Security-Policy", "sandbox allow-scripts")
	case strings.HasPrefix(lowMime, "image/svg+xml"):
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	}
}

// handleFSPath serves /api/fs/{node}/{remotePath...} using real URL path segments so
// HTML artifacts (e.g. gallery index.html) can resolve relative <img>, <link>, <script>,
// and <a> assets cleanly inside the preview iframe.
func (s *Server) handleFSPath(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/fs/")
	slash := strings.IndexByte(rest, '/')
	if slash <= 0 || slash >= len(rest)-1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /api/fs/{node}/{path}"})
		return
	}
	nodeName := rest[:slash]
	rawPath := rest[slash+1:]
	if nodeName == "" || rawPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "node and path required"})
		return
	}
	// Preserve Windows drive paths (e.g. C:/Users/...) while prefixing Unix paths with "/"
	filePath := rawPath
	if !(len(rawPath) >= 2 && ((rawPath[0] >= 'A' && rawPath[0] <= 'Z') || (rawPath[0] >= 'a' && rawPath[0] <= 'z')) && rawPath[1] == ':') {
		filePath = "/" + rawPath
	}
	download := r.URL.Query().Get("download") == "1" || r.URL.Query().Get("download") == "true"
	s.serveNodeFilePath(w, r, nodeName, filePath, download)
}

func (s *Server) handleNodeFileServe(w http.ResponseWriter, r *http.Request, nodeName string) {
	filePath := strings.TrimSpace(r.URL.Query().Get("path"))
	if filePath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path query param required"})
		return
	}
	download := r.URL.Query().Get("download") == "1" || r.URL.Query().Get("download") == "true"
	s.serveNodeFilePath(w, r, nodeName, filePath, download)
}

// handleNodeDirectURL returns an HMAC-signed direct-mesh URL for a station file
// (zero station RPC needed) plus the Hub relay fallback URL.
func (s *Server) handleNodeDirectURL(w http.ResponseWriter, r *http.Request, nodeName string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	filePath := strings.TrimSpace(r.URL.Query().Get("path"))
	if filePath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "path query param required"})
		return
	}

	q := url.Values{"path": {filePath}}
	fallbackURL := fmt.Sprintf("/api/nodes/%s/file?%s", url.PathEscape(nodeName), q.Encode())
	qDl := url.Values{"path": {filePath}, "download": {"1"}}
	downloadFallbackURL := fmt.Sprintf("/api/nodes/%s/file?%s", url.PathEscape(nodeName), qDl.Encode())

	var baseDirect string
	s.mu.RLock()
	if st, ok := s.nodes[nodeName]; ok && st.Online {
		baseDirect = strings.TrimRight(st.Hello.DirectURL, "/")
	}
	s.mu.RUnlock()

	directURL := ""
	streamURL := ""
	probeURL := ""
	downloadURL := ""
	if baseDirect != "" && s.cfg.Token != "" {
		exp := time.Now().Add(2 * time.Hour).Unix()
		sig := proto.SignDirectFile(s.cfg.Token, filePath, exp)
		dq := url.Values{
			"path": {filePath},
			"exp":  {strconv.FormatInt(exp, 10)},
			"sig":  {sig},
		}
		directURL = baseDirect + "/direct/file?" + dq.Encode()
		streamURL = baseDirect + "/direct/stream?" + dq.Encode()
		probeURL = baseDirect + "/direct/probe?" + dq.Encode()
		dq.Set("download", "1")
		downloadURL = baseDirect + "/direct/file?" + dq.Encode()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"direct_url":            directURL,
		"stream_url":            streamURL,
		"probe_url":             probeURL,
		"download_url":          downloadURL,
		"fallback_url":          fallbackURL,
		"download_fallback_url": downloadFallbackURL,
	})
}

// handleNodeDirectUploadURL returns an HMAC-signed direct-mesh POST URL for streaming
// raw binary uploads straight to a station's :9408 DirectMediaServer (up to 2 GiB).
func (s *Server) handleNodeDirectUploadURL(w http.ResponseWriter, r *http.Request, nodeName string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	filename := strings.TrimSpace(r.URL.Query().Get("filename"))
	if filename == "" {
		filename = "upload.bin"
	}

	var baseDirect string
	s.mu.RLock()
	if st, ok := s.nodes[nodeName]; ok && st.Online {
		baseDirect = strings.TrimRight(st.Hello.DirectURL, "/")
	}
	s.mu.RUnlock()

	directUploadURL := ""
	if baseDirect != "" && s.cfg.Token != "" {
		exp := time.Now().Add(15 * time.Minute).Unix()
		sig := proto.SignDirectUpload(s.cfg.Token, filename, exp)
		dq := url.Values{
			"filename": {filename},
			"exp":      {strconv.FormatInt(exp, 10)},
			"sig":      {sig},
		}
		directUploadURL = baseDirect + "/direct/upload?" + dq.Encode()
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"direct_upload_url": directUploadURL,
		"fallback_url":      fmt.Sprintf("/api/agents/%s/upload", url.PathEscape(nodeName)),
		"max_direct_bytes":  int64(2 << 30),
		"max_relay_bytes":   int64(50 << 20),
	})
}

func (s *Server) fetchFileChunkTimed(parent context.Context, nodeName string, req proto.FileReadReq) (proto.FileReadResp, error) {
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	return s.fetchFileChunk(ctx, nodeName, req)
}

func (s *Server) streamRemainingChunks(w http.ResponseWriter, r *http.Request, nodeName, filePath string, offset, endInclusive int64) {
	flusher, _ := w.(http.Flusher)
	if flusher != nil {
		flusher.Flush()
	}
	if offset > endInclusive {
		return
	}

	// 1-chunk-ahead pipelined prefetch so station->hub and hub->browser overlap cleanly
	type prefResult struct {
		data []byte
		err  error
	}
	prefCtx, prefCancel := context.WithCancel(r.Context())
	defer prefCancel()

	startFetch := func(off int64) chan prefResult {
		ch := make(chan prefResult, 1)
		want := endInclusive - off + 1
		if want > hubStreamChunkSize {
			want = hubStreamChunkSize
		}
		go func() {
			chunk, err := s.fetchFileChunkTimed(prefCtx, nodeName, proto.FileReadReq{
				Path:   filePath,
				Offset: off,
				Length: want,
			})
			if err != nil {
				ch <- prefResult{err: err}
				return
			}
			data, err := base64.StdEncoding.DecodeString(chunk.DataB64)
			ch <- prefResult{data: data, err: err}
		}()
		return ch
	}

	curCh := startFetch(offset)
	for offset <= endInclusive {
		var res prefResult
		select {
		case <-r.Context().Done():
			return
		case res = <-curCh:
		}
		if res.err != nil || len(res.data) == 0 {
			return
		}
		nextOff := offset + int64(len(res.data))
		var nextCh chan prefResult
		if nextOff <= endInclusive {
			nextCh = startFetch(nextOff)
		}
		if _, err := w.Write(res.data); err != nil {
			return
		}
		if flusher != nil {
			flusher.Flush()
		}
		offset = nextOff
		curCh = nextCh
	}
}

func (s *Server) serveNodeFilePath(w http.ResponseWriter, r *http.Request, nodeName, filePath string, download bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or HEAD required"})
		return
	}

	// HEAD request: metadata only
	if r.Method == http.MethodHead {
		meta, err := s.fetchFileChunkTimed(r.Context(), nodeName, proto.FileReadReq{Path: filePath, MetaOnly: true})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		setSafeFileHeaders(w, meta, download)
		w.Header().Set("Content-Length", strconv.FormatInt(meta.Size, 10))
		w.WriteHeader(http.StatusOK)
		return
	}

	// Range request (used by <video>, <audio>, PDF viewers, resumable downloads)
	if rngHdr := r.Header.Get("Range"); rngHdr != "" {
		pr, ok := parseRangeHeader(rngHdr)
		if !ok {
			http.Error(w, "invalid range header", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		var start, reqEnd int64
		if pr.isSuffix {
			meta, err := s.fetchFileChunkTimed(r.Context(), nodeName, proto.FileReadReq{Path: filePath, MetaOnly: true})
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			if meta.Size <= 0 {
				w.Header().Set("Content-Range", "bytes */0")
				http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
				return
			}
			start = meta.Size - pr.suffix
			if start < 0 {
				start = 0
			}
			reqEnd = meta.Size - 1
		} else {
			start = pr.start
			reqEnd = pr.end // -1 means open-ended to EOF
		}

		// Fast-start first chunk (256 KiB max) so TTFB is ~0.15s instead of waiting for 2 MiB
		firstLen := hubFirstChunkSize
		if reqEnd >= 0 {
			want := reqEnd - start + 1
			if want < firstLen {
				firstLen = want
			}
		}

		chunk, err := s.fetchFileChunkTimed(r.Context(), nodeName, proto.FileReadReq{
			Path:   filePath,
			Offset: start,
			Length: firstLen,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		if chunk.Size <= 0 || start >= chunk.Size {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", chunk.Size))
			http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
			return
		}
		data, err := base64.StdEncoding.DecodeString(chunk.DataB64)
		if err != nil {
			http.Error(w, "invalid file chunk encoding", http.StatusBadGateway)
			return
		}

		end := reqEnd
		if end < 0 || end >= chunk.Size {
			end = chunk.Size - 1
		}
		if start+int64(len(data))-1 > end {
			data = data[:end-start+1]
		}
		totalRangeLen := end - start + 1
		setSafeFileHeaders(w, chunk, download)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, chunk.Size))
		w.Header().Set("Content-Length", strconv.FormatInt(totalRangeLen, 10))
		w.WriteHeader(http.StatusPartialContent)
		if len(data) > 0 {
			if _, err := w.Write(data); err != nil {
				return
			}
		}
		s.streamRemainingChunks(w, r, nodeName, filePath, start+int64(len(data)), end)
		return
	}

	// Non-range GET: fast-start 256 KiB first chunk, then stream remaining with 1-chunk prefetch
	first, err := s.fetchFileChunkTimed(r.Context(), nodeName, proto.FileReadReq{
		Path:   filePath,
		Offset: 0,
		Length: hubFirstChunkSize,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	firstData, err := base64.StdEncoding.DecodeString(first.DataB64)
	if err != nil {
		http.Error(w, "invalid file chunk encoding", http.StatusBadGateway)
		return
	}
	setSafeFileHeaders(w, first, download)
	w.Header().Set("Content-Length", strconv.FormatInt(first.Size, 10))
	w.WriteHeader(http.StatusOK)
	if len(firstData) > 0 {
		if _, err := w.Write(firstData); err != nil {
			return
		}
	}
	if first.Size > int64(len(firstData)) {
		s.streamRemainingChunks(w, r, nodeName, filePath, int64(len(firstData)), first.Size-1)
	}
}
