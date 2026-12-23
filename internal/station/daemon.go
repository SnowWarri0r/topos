package station

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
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

type Daemon struct {
	cfg         Config
	collector   *metrics.Collector
	herdr       *herdr.Bridge
	tmux        *tmux.Bridge
	useHerdr    bool
	useTmux     bool
	memStore    *memory.Store
	ptyMu       sync.Mutex
	ptySessions map[string]*ptySession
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
		cfg.Version = "0.1.0"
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
		memStore:    ms,
		ptySessions: make(map[string]*ptySession),
	}, nil
}

func (d *Daemon) Run(ctx context.Context) error {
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
		_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return conn.WriteJSON(msg)
	}

	hn, _ := os.Hostname()
	hello := proto.StationHello{
		NodeName:   d.cfg.NodeName,
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		EasyTierIP: metrics.DetectEasyTierIP(),
		Hostname:   hn,
		HasHerdr:   d.useHerdr,
		HasTmux:    d.useTmux,
		Version:    d.cfg.Version,
	}
	helloRaw, _ := json.Marshal(hello)
	if err := sendJSON(proto.WSMessage{Type: "hello", Payload: helloRaw}); err != nil {
		return err
	}
	log.Printf("[toposd] connected to %s as %q (herdr=%v, tmux=%v, ip=%s)", d.cfg.HubWSURL, d.cfg.NodeName, hello.HasHerdr, hello.HasTmux, hello.EasyTierIP)

	// Start periodic snapshot publisher
	sctx, cancel := context.WithCancel(ctx)
	defer func() {
		cancel()
		d.closeAllPTYSessions()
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
