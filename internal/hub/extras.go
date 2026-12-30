package hub

import (
	"bytes"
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

func (s *Server) loadSettingsFromDB() {
	if s.db == nil {
		return
	}
	if raw, err := s.db.GetSetting("alert_policy"); err == nil && raw != "" {
		var p proto.AlertPolicy
		if json.Unmarshal([]byte(raw), &p) == nil {
			s.alerter.SetPolicy(p)
		}
	}
}

func (s *Server) handleUIPrefs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		prefs := proto.UIPrefs{PinnedAgents: []string{}, CustomSnippets: []string{}}
		if s.db != nil {
			if raw, err := s.db.GetSetting("ui_prefs"); err == nil && raw != "" {
				_ = json.Unmarshal([]byte(raw), &prefs)
			}
		}
		if prefs.PinnedAgents == nil {
			prefs.PinnedAgents = []string{}
		}
		if prefs.CustomSnippets == nil {
			prefs.CustomSnippets = []string{}
		}
		writeJSON(w, http.StatusOK, prefs)
	case http.MethodPut, http.MethodPost:
		var prefs proto.UIPrefs
		if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if prefs.PinnedAgents == nil {
			prefs.PinnedAgents = []string{}
		}
		if prefs.CustomSnippets == nil {
			prefs.CustomSnippets = []string{}
		}
		raw, _ := json.Marshal(prefs)
		if s.db != nil {
			if err := s.db.SetSetting("ui_prefs", string(raw)); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
		s.broadcastSSE("prefs")
		writeJSON(w, http.StatusOK, prefs)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or PUT required"})
	}
}

func (s *Server) handleAlertSettings(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, s.alerter.GetPolicy())
	case http.MethodPut, http.MethodPost:
		var p proto.AlertPolicy
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		// Preserve existing WoL targets if caller omitted them
		if p.WoLTargets == nil {
			p.WoLTargets = s.alerter.GetPolicy().WoLTargets
		}
		s.alerter.SetPolicy(p)
		saved := s.alerter.GetPolicy()
		if s.db != nil {
			raw, _ := json.Marshal(saved)
			_ = s.db.SetSetting("alert_policy", string(raw))
		}
		s.broadcastSSE("fleet")
		writeJSON(w, http.StatusOK, saved)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or PUT required"})
	}
}

func (s *Server) handleNodeClipboard(w http.ResponseWriter, r *http.Request, nodeName string) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	switch r.Method {
	case http.MethodGet:
		raw, err := s.callStation(ctx, nodeName, "clip.read", map[string]any{})
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	case http.MethodPost:
		var req proto.ClipboardReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		raw, err := s.callStation(ctx, nodeName, "clip.write", req)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET or POST required"})
	}
}

func (s *Server) handleNodeWoL(w http.ResponseWriter, r *http.Request, targetNode string) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var body struct {
		MAC        string `json:"mac"`
		SenderNode string `json:"sender_node"`
		Broadcast  string `json:"broadcast"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)

	policy := s.alerter.GetPolicy()
	savedTarget := policy.WoLTargets[targetNode]

	mac := strings.TrimSpace(body.MAC)
	if mac == "" {
		mac = savedTarget.MAC
	}
	if mac == "" {
		s.mu.RLock()
		if st, ok := s.nodes[targetNode]; ok {
			mac = st.Hello.LANMAC
		}
		s.mu.RUnlock()
	}
	if mac == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("no MAC address known for %s; pass mac in request or connect node once", targetNode)})
		return
	}

	sender := strings.TrimSpace(body.SenderNode)
	if sender == "" {
		sender = savedTarget.SenderNode
	}
	if sender == "" {
		// Pick an online LAN peer (preferring darwin/windows home nodes over vps/linux)
		s.mu.RLock()
		fallback := ""
		for name, st := range s.nodes {
			if name == targetNode || !st.Online {
				continue
			}
			if fallback == "" {
				fallback = name
			}
			if st.Hello.OS == "darwin" || st.Hello.OS == "windows" {
				sender = name
				break
			}
		}
		s.mu.RUnlock()
		if sender == "" {
			sender = fallback
		}
	}
	if sender == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "no online peer station available to send Wake-on-LAN packet"})
		return
	}
	bcast := strings.TrimSpace(body.Broadcast)
	if bcast == "" {
		bcast = savedTarget.Broadcast
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if _, err := s.callStation(ctx, sender, "net.wol", proto.WoLReq{
		MAC:       mac,
		Broadcast: bcast,
	}); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}

	// Persist discovered/used WoL target for 1-tap future wakeups
	policy.WoLTargets[targetNode] = proto.WoLTarget{MAC: mac, SenderNode: sender, Broadcast: bcast}
	s.alerter.SetPolicy(policy)
	if s.db != nil {
		raw, _ := json.Marshal(policy)
		_ = s.db.SetSetting("alert_policy", string(raw))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"target_node": targetNode,
		"sender_node": sender,
		"mac":         mac,
	})
}

func (s *Server) handleFileTransfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		FromNode string `json:"from_node"`
		Path     string `json:"path"`
		ToNode   string `json:"to_node"`
		DestDir  string `json:"dest_dir,omitempty"`
		Filename string `json:"filename,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	req.FromNode = strings.TrimSpace(req.FromNode)
	req.ToNode = strings.TrimSpace(req.ToNode)
	req.Path = strings.TrimSpace(req.Path)
	if req.FromNode == "" || req.ToNode == "" || req.Path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "from_node, path, and to_node are required"})
		return
	}
	// Protect approval-gated nodes (e.g. work-laptop) from unsolicited cross-machine file writes
	if req.FromNode != "user" && !strings.EqualFold(req.FromNode, req.ToNode) && s.approvalSet[req.ToNode] {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": fmt.Sprintf("policy gate: direct file transfer to protected node %q is blocked", req.ToNode),
		})
		return
	}

	startAt := time.Now()
	fname := strings.TrimSpace(req.Filename)
	if fname == "" {
		fname = filepath.Base(strings.ReplaceAll(req.Path, `\`, "/"))
	}

	// Fast path: Peer-to-Peer direct HTTP streaming from source station :9408 to target station.
	// Zero Hub bandwidth, zero Base64 bloat, constant ~256 KB RAM, up to 2 GiB.
	var fromDirectBase string
	s.mu.RLock()
	if st, ok := s.nodes[req.FromNode]; ok && st.Online {
		fromDirectBase = strings.TrimRight(st.Hello.DirectURL, "/")
	}
	s.mu.RUnlock()

	if fromDirectBase != "" && s.cfg.Token != "" {
		exp := time.Now().Add(15 * time.Minute).Unix()
		sig := proto.SignDirectFile(s.cfg.Token, req.Path, exp)
		dq := url.Values{
			"path": {req.Path},
			"exp":  {strconv.FormatInt(exp, 10)},
			"sig":  {sig},
		}
		pullURL := fromDirectBase + "/direct/file?" + dq.Encode()

		pctx, pcancel := context.WithTimeout(r.Context(), 10*time.Minute)
		rawPull, perr := s.callStation(pctx, req.ToNode, "fs.pull_file", proto.FilePullReq{
			URL:      pullURL,
			Filename: fname,
			DestDir:  req.DestDir,
			MaxBytes: 2 << 30,
		})
		pcancel()
		if perr == nil {
			var saved proto.FileSaveResp
			_ = json.Unmarshal(rawPull, &saved)
			elapsedMs := time.Since(startAt).Milliseconds()
			mbps := 0.0
			if elapsedMs > 0 {
				mbps = (float64(saved.Size) / (1024 * 1024)) / (float64(elapsedMs) / 1000.0)
			}
			writeJSON(w, http.StatusOK, map[string]any{
				"ok":         true,
				"mode":       "p2p",
				"from_node":  req.FromNode,
				"to_node":    req.ToNode,
				"dest_path":  saved.Path,
				"filename":   saved.Filename,
				"size":       saved.Size,
				"elapsed_ms": elapsedMs,
				"mb_per_s":   float64(int(mbps*10+0.5)) / 10,
			})
			return
		}
		// If the source itself rejected the file (404/403/413), surface immediately instead of retrying via relay.
		errStr := perr.Error()
		if strings.Contains(errStr, "source HTTP 404") || strings.Contains(errStr, "source HTTP 403") || strings.Contains(errStr, "source HTTP 413") {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("read from %s failed: %v", req.FromNode, perr)})
			return
		}
	}

	// Fallback path: Hub-relayed chunked transfer (capped at 24 MiB)
	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	const maxTransfer = 24 << 20
	var buf bytes.Buffer
	var totalSize int64
	var srcName string
	offset := int64(0)
	for {
		chunk, err := s.fetchFileChunk(ctx, req.FromNode, proto.FileReadReq{
			Path:   req.Path,
			Offset: offset,
			Length: hubFileChunkSize,
		})
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("read from %s failed: %v", req.FromNode, err)})
			return
		}
		if offset == 0 {
			totalSize = chunk.Size
			srcName = chunk.Name
			if totalSize > maxTransfer {
				writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "file exceeds 24 MB Hub relay fallback limit (P2P direct pull unreachable)"})
				return
			}
		}
		data, err := base64.StdEncoding.DecodeString(chunk.DataB64)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": "invalid chunk encoding"})
			return
		}
		buf.Write(data)
		offset += int64(len(data))
		if offset >= totalSize || len(data) == 0 {
			break
		}
	}

	if strings.TrimSpace(req.Filename) == "" && srcName != "" {
		fname = srcName
	}

	rawSave, err := s.callStation(ctx, req.ToNode, "fs.save_file", proto.FileSaveReq{
		Filename: fname,
		DestDir:  req.DestDir,
		DataB64:  base64.StdEncoding.EncodeToString(buf.Bytes()),
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": fmt.Sprintf("save to %s failed: %v", req.ToNode, err)})
		return
	}
	var saved proto.FileSaveResp
	_ = json.Unmarshal(rawSave, &saved)
	elapsedMs := time.Since(startAt).Milliseconds()
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":         true,
		"mode":       "relay",
		"from_node":  req.FromNode,
		"to_node":    req.ToNode,
		"dest_path":  saved.Path,
		"filename":   saved.Filename,
		"size":       saved.Size,
		"elapsed_ms": elapsedMs,
	})
}
