package hub

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const hubFileChunkSize int64 = 2 << 20 // 2 MiB per RPC / 206 window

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

func (s *Server) serveNodeFilePath(w http.ResponseWriter, r *http.Request, nodeName, filePath string, download bool) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or HEAD required"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	// HEAD request: metadata only
	if r.Method == http.MethodHead {
		meta, err := s.fetchFileChunk(ctx, nodeName, proto.FileReadReq{Path: filePath, MetaOnly: true})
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
		var start, wantLen int64
		if pr.isSuffix {
			meta, err := s.fetchFileChunk(ctx, nodeName, proto.FileReadReq{Path: filePath, MetaOnly: true})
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
			wantLen = meta.Size - start
		} else {
			start = pr.start
			if pr.end >= 0 {
				wantLen = pr.end - pr.start + 1
			} else {
				wantLen = hubFileChunkSize
			}
		}
		if wantLen > hubFileChunkSize {
			wantLen = hubFileChunkSize
		}

		chunk, err := s.fetchFileChunk(ctx, nodeName, proto.FileReadReq{
			Path:   filePath,
			Offset: start,
			Length: wantLen,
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
		end := start + int64(len(data)) - 1
		setSafeFileHeaders(w, chunk, download)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, chunk.Size))
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(data)
		return
	}

	// Non-range GET: fetch first chunk (covers <= 2 MiB images/docs in 1 single RPC), stream rest if larger
	first, err := s.fetchFileChunk(ctx, nodeName, proto.FileReadReq{
		Path:   filePath,
		Offset: 0,
		Length: hubFileChunkSize,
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
	offset := int64(len(firstData))
	for offset < first.Size {
		if ctx.Err() != nil {
			return
		}
		nextChunk, err := s.fetchFileChunk(ctx, nodeName, proto.FileReadReq{
			Path:   filePath,
			Offset: offset,
			Length: hubFileChunkSize,
		})
		if err != nil {
			return
		}
		data, err := base64.StdEncoding.DecodeString(nextChunk.DataB64)
		if err != nil || len(data) == 0 {
			return
		}
		if _, err := w.Write(data); err != nil {
			return
		}
		offset += int64(len(data))
	}
}
