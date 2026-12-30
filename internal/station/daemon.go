package station

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/herdr"
	"github.com/SnowWarri0r/topos/internal/memory"
	"github.com/SnowWarri0r/topos/internal/metrics"
	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/SnowWarri0r/topos/internal/tmux"
	"github.com/gorilla/websocket"
)

type Config struct {
	HubWSURL   string
	NodeName   string
	Token      string
	HerdrPath  string
	TmuxPath   string
	Backend    string // auto | herdr | tmux | none
	MemoryRoot string
	Interval   time.Duration
	Version    string
}

type paneHealthEntry struct {
	seq       int64
	checkedAt time.Time
	kind      string
	message   string
}

type Daemon struct {
	cfg             Config
	collector       *metrics.Collector
	herdr           *herdr.Bridge
	tmux            *tmux.Bridge
	useHerdr        bool
	useTmux         bool
	memStore        *memory.Store
	tokenTracker    *TokenTracker
	directMu        sync.Mutex
	directSrv       *DirectMediaServer
	healthMu        sync.Mutex
	paneHealth      map[string]paneHealthEntry
	ptyMu           sync.Mutex
	ptySessions     map[string]*ptySession
	wsProxyMu       sync.Mutex
	wsProxySessions map[string]*wsProxySession
}

func NewDaemon(cfg Config) (*Daemon, error) {
	if cfg.NodeName == "" {
		hn, _ := os.Hostname()
		cfg.NodeName = hn
	}
	if cfg.Interval <= 0 {
		cfg.Interval = 3 * time.Second
	}
	if cfg.Version == "" {
		cfg.Version = "0.7.0"
	}
	mode := strings.ToLower(strings.TrimSpace(cfg.Backend))
	if mode == "" {
		mode = "auto"
	}
	ms, err := memory.NewStore(cfg.MemoryRoot, cfg.NodeName)
	if err != nil {
		return nil, err
	}
	hb := herdr.NewBridge(cfg.NodeName, cfg.HerdrPath)
	tb := tmux.NewBridge(cfg.NodeName, cfg.TmuxPath)
	return &Daemon{
		cfg:         cfg,
		collector:   metrics.NewCollector(),
		herdr:       hb,
		tmux:        tb,
		useHerdr:    (mode == "auto" || mode == "herdr") && hb.Available(),
		useTmux:     (mode == "auto" || mode == "tmux") && tb.Available(),
		memStore:        ms,
		tokenTracker:    NewTokenTracker(cfg.NodeName, ""),
		paneHealth:      make(map[string]paneHealthEntry),
		ptySessions:     make(map[string]*ptySession),
		wsProxySessions: make(map[string]*wsProxySession),
	}, nil
}

func (d *Daemon) Run(ctx context.Context) error {
	defer d.closeDirectMedia()
	backoff := 1 * time.Second
	for {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err := d.connectOnce(ctx)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		log.Printf("[toposd] disconnected from hub (%v), retrying in %v...", err, backoff)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
		if backoff < 15*time.Second {
			backoff *= 2
		}
	}
}

func (d *Daemon) ensureDirectMedia(meshIP string) string {
	meshIP = strings.TrimSpace(meshIP)
	if meshIP == "" || d.cfg.Token == "" {
		return ""
	}
	d.directMu.Lock()
	defer d.directMu.Unlock()
	if d.directSrv != nil && d.directSrv.BindIP() == meshIP {
		return d.directSrv.URL()
	}
	if d.directSrv != nil {
		d.directSrv.Close()
		d.directSrv = nil
	}
	srv, err := StartDirectMediaServer(meshIP, d.cfg.Token)
	if err != nil {
		log.Printf("[toposd] direct media server disabled on %s: %v", meshIP, err)
		return ""
	}
	d.directSrv = srv
	log.Printf("[toposd] direct P2P media server listening on %s", srv.URL())
	return srv.URL()
}

func (d *Daemon) enrichAgentHealth(ctx context.Context, agents []proto.AgentInfo) {
	if len(agents) == 0 {
		return
	}
	now := time.Now()
	livePanes := make(map[string]bool, len(agents))

	for i := range agents {
		ag := &agents[i]
		livePanes[ag.PaneID] = true
		if ag.Agent == "" || ag.Agent == "shell" {
			continue
		}
		if ag.Status == "working" {
			d.healthMu.Lock()
			delete(d.paneHealth, ag.PaneID)
			d.healthMu.Unlock()
			continue
		}

		d.healthMu.Lock()
		cached, ok := d.paneHealth[ag.PaneID]
		d.healthMu.Unlock()

		ttl := 20 * time.Second
		if ag.StateChangeSeq > 0 && cached.seq == ag.StateChangeSeq {
			ttl = 45 * time.Second
		}
		needScan := !ok || now.Sub(cached.checkedAt) >= ttl || (ag.StateChangeSeq > 0 && cached.seq != ag.StateChangeSeq)

		kind, msg := cached.kind, cached.message
		if needScan {
			rctx, cancel := context.WithTimeout(ctx, 1500*time.Millisecond)
			var out string
			var err error
			if tmux.IsTarget(ag.PaneID) && d.tmux != nil {
				out, err = d.tmux.ReadAgent(rctx, ag.PaneID, 24, "visible", "text")
			} else if d.herdr != nil {
				out, err = d.herdr.ReadAgent(rctx, ag.PaneID, 24, "visible", "text")
			}
			cancel()
			if err == nil {
				kind, msg = herdr.DetectTerminalError(out)
				d.healthMu.Lock()
				d.paneHealth[ag.PaneID] = paneHealthEntry{
					seq:       ag.StateChangeSeq,
					checkedAt: now,
					kind:      kind,
					message:   msg,
				}
				d.healthMu.Unlock()
			}
		}

		if kind != "" {
			ag.AlertKind = kind
			ag.AlertMessage = msg
			ag.Status = "blocked"
		}
	}

	// Prune closed panes from health cache
	d.healthMu.Lock()
	for pid := range d.paneHealth {
		if !livePanes[pid] {
			delete(d.paneHealth, pid)
		}
	}
	d.healthMu.Unlock()
}

func (d *Daemon) closeDirectMedia() {
	d.directMu.Lock()
	srv := d.directSrv
	d.directSrv = nil
	d.directMu.Unlock()
	if srv != nil {
		srv.Close()
	}
}

func (d *Daemon) connectOnce(ctx context.Context) error {
	hdr := http.Header{}
	if d.cfg.Token != "" {
		hdr.Set("Authorization", "Bearer "+d.cfg.Token)
	}
	dialer := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	conn, _, err := dialer.DialContext(ctx, d.cfg.HubWSURL, hdr)
	if err != nil {
		return err
	}
	defer conn.Close()

	var writeMu sync.Mutex
	sendJSON := func(msg proto.WSMessage) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(25 * time.Second))
		return conn.WriteJSON(msg)
	}

	meshIP := ""
	if ta, ok := conn.LocalAddr().(*net.TCPAddr); ok && ta.IP != nil {
		if ip4 := ta.IP.To4(); ip4 != nil && !ip4.IsLoopback() {
			meshIP = ip4.String()
		}
	}
	if meshIP == "" {
		meshIP = metrics.DetectMeshIP(d.cfg.HubWSURL)
	}
	directURL := d.ensureDirectMedia(meshIP)

	hn, _ := os.Hostname()
	hello := proto.StationHello{
		NodeName:   d.cfg.NodeName,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		EasyTierIP: meshIP,
		DirectURL:  directURL,
		LANMAC:     detectPrimaryLANMAC(),
		Hostname:   hn,
		HasHerdr:   d.useHerdr,
		HasTmux:    d.useTmux,
		Version:    d.cfg.Version,
	}
	helloRaw, _ := json.Marshal(hello)
	if err := sendJSON(proto.WSMessage{Type: "hello", Payload: helloRaw}); err != nil {
		return err
	}
	log.Printf("[toposd] connected to %s as %q (herdr=%v, tmux=%v, ip=%s, direct=%s)", d.cfg.HubWSURL, d.cfg.NodeName, hello.HasHerdr, hello.HasTmux, hello.EasyTierIP, hello.DirectURL)

	// Start periodic snapshot publisher
	sctx, cancel := context.WithCancel(ctx)
	defer func() {
		cancel()
		d.closeAllPTYSessions()
		d.closeAllWSProxySessions()
	}()
	// Ensure ReadJSON unblocks immediately on SIGINT/SIGTERM for instant graceful shutdown
	go func() {
		<-sctx.Done()
		_ = conn.Close()
	}()

	pushSnapshot := func() error {
		m := d.collector.Collect(sctx)
		var agents []proto.AgentInfo
		if d.useHerdr {
			if list, err := d.herdr.ListAgents(sctx); err == nil {
				agents = append(agents, list...)
			}
		}
		if d.useTmux {
			if list, err := d.tmux.ListAgents(sctx); err == nil {
				agents = append(agents, list...)
			}
		}
		d.enrichAgentHealth(sctx, agents)
		snap := proto.StationSnapshot{
			NodeName: d.cfg.NodeName,
			Metrics:  m,
			Agents:   agents,
		}
		raw, _ := json.Marshal(snap)
		return sendJSON(proto.WSMessage{Type: "snapshot", Payload: raw})
	}

	go func() {
		_ = pushSnapshot()
		ticker := time.NewTicker(d.cfg.Interval)
		defer ticker.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-ticker.C:
				if err := pushSnapshot(); err != nil {
					cancel()
					return
				}
			}
		}
	}()

	// Periodically push incremental LLM token usage report (every 60s)
	go func() {
		select {
		case <-sctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
		pushTokens := func() {
			if d.tokenTracker == nil {
				return
			}
			rep := d.tokenTracker.Collect(true)
			raw, _ := json.Marshal(rep)
			_ = sendJSON(proto.WSMessage{Type: "token_usage", Payload: raw})
		}
		pushTokens()
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-sctx.Done():
				return
			case <-ticker.C:
				pushTokens()
			}
		}
	}()

	for {
		var msg proto.WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return err
		}
		switch msg.Type {
		case "rpc_req":
			go d.handleRPC(sctx, msg, sendJSON)
		case "mem_push":
			d.applyMemorySync(msg.Payload)
		case "term_open":
			var req proto.TermOpen
			if json.Unmarshal(msg.Payload, &req) == nil && req.SessionID != "" {
				go d.openPTYSession(req, sendJSON)
			}
		case "term_in":
			var td proto.TermData
			if json.Unmarshal(msg.Payload, &td) == nil {
				d.writePTYSession(td)
			}
		case "term_resize":
			var tr proto.TermResize
			if json.Unmarshal(msg.Payload, &tr) == nil {
				d.resizePTYSession(tr)
			}
		case "term_close":
			var tc proto.TermClose
			if json.Unmarshal(msg.Payload, &tc) == nil {
				d.closePTYSession(tc.SessionID)
			}
		case "ws_open":
			var req proto.WSProxyOpen
			if json.Unmarshal(msg.Payload, &req) == nil && req.SessionID != "" {
				go d.openWSProxySession(req, sendJSON)
			}
		case "ws_in":
			var f proto.WSProxyFrame
			if json.Unmarshal(msg.Payload, &f) == nil {
				d.writeWSProxySession(f)
			}
		case "ws_close":
			var wc proto.WSProxyClose
			if json.Unmarshal(msg.Payload, &wc) == nil {
				d.closeWSProxySession(wc.SessionID)
			}
		case "pong":
		}
	}
}

func (d *Daemon) handleRPC(ctx context.Context, req proto.WSMessage, send func(proto.WSMessage) error) {
	reply := proto.WSMessage{
		Type: "rpc_resp",
		ID:   req.ID,
	}
	var result any
	var err error

	switch req.Method {
	case "agent.read":
		var p proto.AgentReadReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			var out string
			if tmux.IsTarget(p.Target) {
				out, err = d.tmux.ReadAgent(ctx, p.Target, p.Lines, p.Source, p.Format)
			} else {
				out, err = d.herdr.ReadAgent(ctx, p.Target, p.Lines, p.Source, p.Format)
			}
			if err == nil {
				result = proto.AgentReadResp{Output: out}
			}
		}
	case "agent.prompt":
		var p proto.AgentPromptReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			if tmux.IsTarget(p.Target) {
				if p.Raw {
					err = d.tmux.SendText(ctx, p.Target, p.Text, true)
					if err == nil {
						result = proto.AgentPromptResp{OK: true}
					}
				} else {
					var out string
					out, err = d.tmux.PromptAgent(ctx, p.Target, p.Text, p.Wait, p.TimeoutSec)
					if err == nil {
						result = proto.AgentPromptResp{OK: true, Output: out}
					}
				}
			} else if p.Raw {
				err = d.herdr.SendText(ctx, p.Target, p.Text, true)
				if err == nil {
					result = proto.AgentPromptResp{OK: true}
				}
			} else {
				var out string
				out, err = d.herdr.PromptAgent(ctx, p.Target, p.Text, p.Wait, p.TimeoutSec)
				if err == nil {
					result = proto.AgentPromptResp{OK: true, Output: out}
				}
			}
		}
	case "agent.send_keys":
		var p proto.AgentSendKeysReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			if tmux.IsTarget(p.Target) {
				err = d.tmux.SendKeys(ctx, p.Target, p.Keys)
			} else {
				err = d.herdr.SendKeys(ctx, p.Target, p.Keys)
			}
			if err == nil {
				result = map[string]bool{"ok": true}
			}
		}
	case "agent.upload_image":
		var p proto.AgentUploadReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = saveUploadedImage(p)
		}
	case "agent.create":
		var p proto.AgentCreateReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			if d.useHerdr {
				result, err = d.herdr.CreateSession(ctx, p)
			} else if d.useTmux {
				result, err = d.tmux.CreateSession(ctx, p)
			} else {
				err = fmt.Errorf("no terminal backend (herdr/tmux) available on %s", d.cfg.NodeName)
			}
		}
	case "node.top_procs":
		result = metrics.CollectTopProcs(ctx, 5)
	case "node.token_usage":
		if d.tokenTracker != nil {
			result = d.tokenTracker.Collect(true)
		} else {
			result = proto.TokenUsageReport{NodeName: d.cfg.NodeName}
		}
	case "fs.list":
		var p proto.FileListReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = listNodeFiles(ctx, p)
		}
	case "fs.read":
		var p proto.FileReadReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = readNodeFileChunk(p)
		}
	case "fs.agent_artifacts":
		var p proto.AgentArtifactsReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = d.collectAgentArtifacts(ctx, p)
		}
	case "net.ports":
		result = discoverListeningPorts(ctx)
	case "net.http_proxy":
		var p proto.HTTPProxyReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = proxyLocalHTTP(ctx, p)
		}
	case "net.wol":
		var p proto.WoLReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			err = sendWakeOnLAN(p)
			if err == nil {
				result = map[string]bool{"ok": true}
			}
		}
	case "clip.write":
		var p proto.ClipboardReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			err = writeSystemClipboard(ctx, p.Text)
			if err == nil {
				result = map[string]bool{"ok": true}
			}
		}
	case "clip.read":
		var txt string
		txt, err = readSystemClipboard(ctx)
		if err == nil {
			result = proto.ClipboardResp{Text: txt}
		}
	case "fs.save_file":
		var p proto.FileSaveReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = saveIncomingFile(p)
		}
	case "fs.pull_file":
		var p proto.FilePullReq
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			result, err = pullIncomingFile(ctx, p)
		}
	case "memory.list_local":
		var p struct {
			Q string `json:"q"`
		}
		_ = json.Unmarshal(req.Payload, &p)
		var docs []proto.MemoryDoc
		docs, err = d.memStore.List("local", p.Q)
		if err == nil {
			result = map[string]any{"docs": docs}
		}
	case "memory.write_local":
		var doc proto.MemoryDoc
		if err = json.Unmarshal(req.Payload, &doc); err == nil {
			doc.Scope = "local"
			doc.NodeName = d.cfg.NodeName
			var saved proto.MemoryDoc
			saved, err = d.memStore.Write(doc)
			if err == nil {
				result = map[string]any{"ok": true, "doc": saved}
			}
		}
	case "memory.delete_local":
		var p struct {
			ID string `json:"id"`
		}
		if err = json.Unmarshal(req.Payload, &p); err == nil {
			err = d.memStore.Delete("local", "", p.ID)
			if err == nil {
				result = map[string]bool{"ok": true}
			}
		}
	default:
		err = fmt.Errorf("unknown rpc method: %s", req.Method)
	}

	if err != nil {
		reply.Error = err.Error()
	} else {
		raw, _ := json.Marshal(result)
		reply.Payload = raw
	}
	_ = send(reply)
}

func (d *Daemon) applyMemorySync(raw json.RawMessage) {
	var docs []proto.MemoryDoc
	if err := json.Unmarshal(raw, &docs); err != nil {
		return
	}
	// Only materialize shared and whitelisted project memories — NEVER touch local/!
	for _, doc := range docs {
		if doc.Scope != "shared" && doc.Scope != "project" {
			continue
		}
		_, _ = d.memStore.Write(doc)
	}
}

var (
	uploadNameBadRe = regexp.MustCompile(`[^\p{L}\p{N}._-]+`)
	uploadExtSafeRe = regexp.MustCompile(`^\.[a-z0-9]{1,12}$`)
)

func sanitizeUploadFilename(raw string) string {
	norm := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	base := filepath.Base(norm)
	if base == "" || base == "." || base == ".." || base == "/" {
		return "upload.bin"
	}
	lower := strings.ToLower(base)
	ext := ""
	for _, comp := range []string{".tar.gz", ".tar.bz2", ".tar.xz", ".tar.zst"} {
		if strings.HasSuffix(lower, comp) {
			ext = comp
			base = base[:len(base)-len(comp)]
			break
		}
	}
	if ext == "" {
		rawExt := filepath.Ext(base)
		candExt := strings.ToLower(rawExt)
		if uploadExtSafeRe.MatchString(candExt) {
			ext = candExt
			base = strings.TrimSuffix(base, rawExt)
		} else {
			ext = ".bin"
		}
	}
	stem := uploadNameBadRe.ReplaceAllString(base, "-")
	stem = strings.Trim(stem, ".-_")
	if stem == "" {
		stem = "file"
	}
	// Trim by runes so multi-byte CJK names stay valid UTF-8
	runes := []rune(stem)
	if len(runes) > 48 {
		stem = string(runes[:48])
	}
	return stem + ext
}

func saveUploadedImage(req proto.AgentUploadReq) (proto.AgentUploadResp, error) {
	b64 := strings.TrimSpace(req.DataB64)
	if idx := strings.Index(b64, ","); idx >= 0 && strings.HasPrefix(b64[:idx], "data:") {
		b64 = b64[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return proto.AgentUploadResp{}, fmt.Errorf("invalid base64 payload: %w", err)
	}
	if len(data) == 0 {
		return proto.AgentUploadResp{}, fmt.Errorf("empty file payload")
	}
	const maxSize = 50 << 20
	if len(data) > maxSize {
		return proto.AgentUploadResp{}, fmt.Errorf("file exceeds 50 MB limit")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = os.TempDir()
	}
	dir := filepath.Join(home, ".topos", "uploads")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return proto.AgentUploadResp{}, err
	}
	fname := fmt.Sprintf("%s-%s", time.Now().Format("20060102-150405"), sanitizeUploadFilename(req.Filename))
	fullPath := filepath.Join(dir, fname)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return proto.AgentUploadResp{}, err
	}
	return proto.AgentUploadResp{
		Path:     fullPath,
		Filename: fname,
		Size:     int64(len(data)),
	}, nil
}
