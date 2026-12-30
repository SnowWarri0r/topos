package hub

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/memory"
	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/gorilla/websocket"
)

type Config struct {
	ListenAddr    string
	Token         string
	UITrustCIDRs  []string // CIDRs allowed to access UI/API without typing token (e.g. private mesh 10.100.0.0/24)
	DBPath        string
	ApprovalNodes []string // nodes requiring manual approval for incoming cross-machine agent talk (e.g. ["work-laptop"])
	Alert         AlertConfig
	Demo          bool // run with simulated fleet, history, terminal, and scoped memory
}

type stationConn struct {
	name    string
	conn    *websocket.Conn
	writeMu sync.Mutex
}

func (sc *stationConn) Send(msg proto.WSMessage) error {
	sc.writeMu.Lock()
	defer sc.writeMu.Unlock()
	_ = sc.conn.SetWriteDeadline(time.Now().Add(25 * time.Second))
	return sc.conn.WriteJSON(msg)
}

type nodeState struct {
	Hello     proto.StationHello
	Online    bool
	LastSeen  time.Time
	LastSaved time.Time
	Metrics   *proto.HardwareMetrics
	Agents    []proto.AgentInfo
	Conn      *stationConn
}

type hopChainState struct {
	count  int
	lastAt time.Time
}

type Server struct {
	cfg            Config
	db             *DB
	alerter        *Alerter
	approvalSet    map[string]bool
	trustedNets    []*net.IPNet
	mu             sync.RWMutex
	nodes          map[string]*nodeState
	pendingRPCMu   sync.Mutex
	pendingRPC     map[string]chan proto.WSMessage
	termMu         sync.Mutex
	termSinks      map[string]chan proto.WSMessage
	wsProxyMu      sync.Mutex
	wsProxySinks   map[string]chan proto.WSMessage
	watchMu        sync.Mutex
	watches        map[string]*watchRuntime
	agentAlerts    map[string]string // node|pane -> active AlertKind (edge-triggered)
	watchSettle    time.Duration
	hopMu          sync.Mutex
	hopChains      map[string]hopChainState
	hopResetWindow time.Duration
	sseMu          sync.Mutex
	sseClients     map[chan string]struct{}
	upgrader       websocket.Upgrader
	demo           *demoEngine
}

func NewServer(cfg Config) (*Server, error) {
	db, err := OpenDB(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	appSet := make(map[string]bool)
	for _, n := range cfg.ApprovalNodes {
		n = strings.TrimSpace(n)
		if n != "" {
			appSet[n] = true
		}
	}
	var trusted []*net.IPNet
	for _, c := range cfg.UITrustCIDRs {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if _, ipnet, err := net.ParseCIDR(c); err == nil {
			trusted = append(trusted, ipnet)
		}
	}
	s := &Server{
		cfg:         cfg,
		db:          db,
		alerter:     NewAlerter(cfg.Alert),
		approvalSet: appSet,
		trustedNets: trusted,
		nodes:       make(map[string]*nodeState),
		pendingRPC:     make(map[string]chan proto.WSMessage),
		termSinks:      make(map[string]chan proto.WSMessage),
		wsProxySinks:   make(map[string]chan proto.WSMessage),
		watches:        make(map[string]*watchRuntime),
		agentAlerts:    make(map[string]string),
		watchSettle:    defaultWatchSettle,
		hopChains:      make(map[string]hopChainState),
		hopResetWindow: 90 * time.Second,
		sseClients:     make(map[chan string]struct{}),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
	if cfg.Demo {
		s.initDemo(cfg.DBPath)
	} else {
		if persisted, err := db.LoadNodes(); err == nil {
			for name, info := range persisted {
				s.nodes[name] = &nodeState{
					Hello:    info.Hello,
					Online:   false,
					LastSeen: info.LastSeen,
				}
			}
		}
		s.loadWatchesFromDB()
		s.loadSettingsFromDB()
	}
	go s.maintenanceLoop()
	return s, nil
}

func (s *Server) Close() error {
	if s.demo != nil {
		select {
		case <-s.demo.stopCh:
		default:
			close(s.demo.stopCh)
		}
	}
	err := s.db.Close()
	if s.demo != nil && s.demo.tempDBPath != "" {
		_ = os.Remove(s.demo.tempDBPath)
		_ = os.Remove(s.demo.tempDBPath + "-wal")
		_ = os.Remove(s.demo.tempDBPath + "-shm")
	}
	return err
}

func (s *Server) maintenanceLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		s.db.PruneOldMetrics(7)
	}
}

func (s *Server) isTrustedUI(r *http.Request) bool {
	if len(s.trustedNets) == 0 {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return false
	}
	for _, n := range s.trustedNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func (s *Server) checkAuth(r *http.Request) bool {
	if s.cfg.Token == "" {
		return true
	}
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		if strings.TrimPrefix(auth, "Bearer ") == s.cfg.Token {
			return true
		}
	}
	if q := r.URL.Query().Get("token"); q == s.cfg.Token {
		return true
	}
	if c, err := r.Cookie("topos_token"); err == nil && c.Value == s.cfg.Token {
		return true
	}
	return false
}

func (s *Server) checkUIAuth(r *http.Request) bool {
	if s.isTrustedUI(r) {
		return true
	}
	return s.checkAuth(r)
}

func (s *Server) broadcastSSE(event string) {
	s.sseMu.Lock()
	defer s.sseMu.Unlock()
	for ch := range s.sseClients {
		select {
		case ch <- event:
		default:
		}
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws/station", s.handleStationWS)
	mux.HandleFunc("/ws/term", s.handleTermWS)
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "time": time.Now().UTC()})
	})
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/events", s.withAuth(s.handleSSE))
	mux.HandleFunc("/api/fleet", s.withAuth(s.handleFleet))
	mux.HandleFunc("/api/nodes/", s.withAuth(s.handleNodeSub))
	mux.HandleFunc("/api/fs/", s.withAuth(s.handleFSPath))
	mux.HandleFunc("/api/agents", s.withAuth(s.handleAgentsList))
	mux.HandleFunc("/api/agents/", s.withAuth(s.handleAgentAction))
	mux.HandleFunc("/api/watches", s.withAuth(s.handleWatches))
	mux.HandleFunc("/api/memories", s.withAuth(s.handleMemories))
	mux.HandleFunc("/api/project-acls", s.withAuth(s.handleProjectACLs))
	mux.HandleFunc("/api/talk", s.withAuth(s.handleTalkList))
	mux.HandleFunc("/api/talk/send", s.withAuth(s.handleTalkSend))
	mux.HandleFunc("/api/talk/", s.withAuth(s.handleTalkAction))
	mux.HandleFunc("/api/prefs", s.withAuth(s.handleUIPrefs))
	mux.HandleFunc("/api/settings/alerts", s.withAuth(s.handleAlertSettings))
	mux.HandleFunc("/api/transfer/file", s.withAuth(s.handleFileTransfer))
	mux.HandleFunc("/api/usage", s.withAuth(s.handleTokenUsage))
	mux.HandleFunc("/preview/", s.withAuth(s.handlePortPreview))

	// Embedded Web PWA
	distFS, err := fs.Sub(embeddedUI, "dist")
	if err == nil {
		fileServer := http.FileServer(http.FS(distFS))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			p := strings.TrimPrefix(r.URL.Path, "/")
			if p == "" {
				p = "index.html"
			}
			if _, err := fs.Stat(distFS, p); err != nil {
				// SPA fallback
				w.Header().Set("Cache-Control", "no-cache")
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/"
				fileServer.ServeHTTP(w, r2)
				return
			}
			if strings.HasPrefix(p, "vendor/") {
				w.Header().Set("Cache-Control", "public, max-age=86400")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			fileServer.ServeHTTP(w, r)
		})
	}
	return mux
}

func (s *Server) withAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.checkUIAuth(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	if s.cfg.Token != "" && body.Token != s.cfg.Token {
		writeJSON(w, 401, map[string]string{"error": "invalid token"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "topos_token",
		Value:    body.Token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 30,
	})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", 500)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	ch := make(chan string, 16)
	s.sseMu.Lock()
	s.sseClients[ch] = struct{}{}
	s.sseMu.Unlock()
	defer func() {
		s.sseMu.Lock()
		delete(s.sseClients, ch)
		s.sseMu.Unlock()
	}()

	fmt.Fprintf(w, "event: ping\ndata: ok\n\n")
	flusher.Flush()

	keepalive := time.NewTicker(20 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-ch:
			if strings.HasPrefix(ev, "notify:") {
				fmt.Fprintf(w, "event: notify\ndata: %s\n\n", strings.TrimPrefix(ev, "notify:"))
			} else {
				fmt.Fprintf(w, "event: update\ndata: %s\n\n", ev)
			}
			flusher.Flush()
		case <-keepalive.C:
			fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
		}
	}
}

func (s *Server) handleStationWS(w http.ResponseWriter, r *http.Request) {
	if !s.checkAuth(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[hub] ws upgrade err: %v", err)
		return
	}
	sc := &stationConn{conn: conn}
	defer func() {
		conn.Close()
		if sc.name != "" {
			s.mu.Lock()
			if st, ok := s.nodes[sc.name]; ok && st.Conn == sc {
				st.Online = false
				st.Conn = nil
				log.Printf("[hub] station disconnected: %s", sc.name)
			}
			s.mu.Unlock()
			s.broadcastSSE("fleet")
		}
	}()

	for {
		var msg proto.WSMessage
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		switch msg.Type {
		case "hello":
			var hello proto.StationHello
			if err := json.Unmarshal(msg.Payload, &hello); err != nil || hello.NodeName == "" {
				continue
			}
			sc.name = hello.NodeName
			now := time.Now()
			s.mu.Lock()
			st, ok := s.nodes[hello.NodeName]
			if !ok {
				st = &nodeState{}
				s.nodes[hello.NodeName] = st
			}
			st.Hello = hello
			st.Online = true
			st.LastSeen = now
			st.Conn = sc
			s.mu.Unlock()
			_ = s.db.UpsertNode(hello, now)
			log.Printf("[hub] station connected: %s (%s/%s, herdr=%v)", hello.NodeName, hello.OS, hello.Arch, hello.HasHerdr)
			go s.syncMemoriesToStation(sc)
			s.broadcastSSE("fleet")

		case "snapshot":
			var snap proto.StationSnapshot
			if err := json.Unmarshal(msg.Payload, &snap); err != nil {
				continue
			}
			node := snap.NodeName
			if node == "" {
				node = sc.name
			}
			if node == "" {
				continue
			}
			now := time.Now()
			var prevAgents []proto.AgentInfo
			shouldPersist := false
			s.mu.Lock()
			st, ok := s.nodes[node]
			if !ok {
				st = &nodeState{Hello: proto.StationHello{NodeName: node}}
				s.nodes[node] = st
			}
			prevAgents = st.Agents
			mcopy := snap.Metrics
			st.Metrics = &mcopy
			st.Agents = snap.Agents
			st.Online = true
			st.LastSeen = now
			if now.Sub(st.LastSaved) >= 30*time.Second {
				st.LastSaved = now
				shouldPersist = true
			}
			s.mu.Unlock()

			if shouldPersist {
				_ = s.db.InsertMetric(node, snap.Metrics)
			}
			s.alerter.CheckSnapshot(node, prevAgents, snap, s.watchedPanesForNode(node))
			s.evaluateWatches(node, snap.Agents, now)
			s.broadcastSSE("fleet")

		case "rpc_resp":
			s.pendingRPCMu.Lock()
			ch, ok := s.pendingRPC[msg.ID]
			s.pendingRPCMu.Unlock()
			if ok {
				select {
				case ch <- msg:
				default:
				}
			}

		case "term_out":
			var td proto.TermData
			if json.Unmarshal(msg.Payload, &td) == nil {
				s.routeTermMsg(td.SessionID, msg)
			}

		case "term_closed":
			var tc proto.TermClose
			if json.Unmarshal(msg.Payload, &tc) == nil {
				s.routeTermMsg(tc.SessionID, msg)
			}

		case "ws_out":
			var wf proto.WSProxyFrame
			if json.Unmarshal(msg.Payload, &wf) == nil {
				s.routeWSProxyMsg(wf.SessionID, msg)
			}

		case "ws_closed":
			var wc proto.WSProxyClose
			if json.Unmarshal(msg.Payload, &wc) == nil {
				s.routeWSProxyMsg(wc.SessionID, msg)
			}

		case "token_usage":
			var rep proto.TokenUsageReport
			if json.Unmarshal(msg.Payload, &rep) == nil {
				node := rep.NodeName
				if node == "" {
					node = sc.name
				}
				if node != "" {
					_ = s.db.ReplaceNodeTokenUsage(node, rep.Buckets)
					s.broadcastSSE("usage")
				}
			}

		case "ping":
			_ = sc.Send(proto.WSMessage{Type: "pong"})
		}
	}
}

func (s *Server) routeTermMsg(sid string, msg proto.WSMessage) {
	s.termMu.Lock()
	ch := s.termSinks[sid]
	s.termMu.Unlock()
	if ch != nil {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (s *Server) routeWSProxyMsg(sid string, msg proto.WSMessage) {
	s.wsProxyMu.Lock()
	ch := s.wsProxySinks[sid]
	s.wsProxyMu.Unlock()
	if ch != nil {
		select {
		case ch <- msg:
		default:
		}
	}
}

func (s *Server) handleTermWS(w http.ResponseWriter, r *http.Request) {
	if !s.checkUIAuth(r) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	nodeName := r.URL.Query().Get("node")
	target := r.URL.Query().Get("target")
	cols, _ := strconv.Atoi(r.URL.Query().Get("cols"))
	rows, _ := strconv.Atoi(r.URL.Query().Get("rows"))
	if nodeName == "" || target == "" {
		http.Error(w, "node and target required", http.StatusBadRequest)
		return
	}
	if cols < 20 {
		cols = 100
	}
	if rows < 8 {
		rows = 30
	}

	if s.demo != nil {
		s.handleDemoTermWS(w, r, nodeName, target)
		return
	}

	s.mu.RLock()
	st, ok := s.nodes[nodeName]
	var sc *stationConn
	if ok && st.Online {
		sc = st.Conn
	}
	s.mu.RUnlock()
	if sc == nil {
		http.Error(w, "station offline", http.StatusBadGateway)
		return
	}

	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	termCtx, termCancel := context.WithCancel(r.Context())
	defer termCancel()

	sid := randID()
	sink := make(chan proto.WSMessage, 128)
	s.termMu.Lock()
	s.termSinks[sid] = sink
	s.termMu.Unlock()
	closeStationTerm := sync.OnceFunc(func() {
		raw, _ := json.Marshal(proto.TermClose{SessionID: sid})
		_ = sc.Send(proto.WSMessage{Type: "term_close", Payload: raw})
	})
	defer func() {
		termCancel()
		closeStationTerm()
		s.termMu.Lock()
		delete(s.termSinks, sid)
		s.termMu.Unlock()
	}()

	openRaw, _ := json.Marshal(proto.TermOpen{
		SessionID: sid,
		Target:    target,
		Cols:      uint16(cols),
		Rows:      uint16(rows),
	})
	if err := sc.Send(proto.WSMessage{Type: "term_open", Payload: openRaw}); err != nil {
		return
	}

	var wsWriteMu sync.Mutex
	writeClient := func(v any) error {
		wsWriteMu.Lock()
		defer wsWriteMu.Unlock()
		_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
		return ws.WriteJSON(v)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case msg := <-sink:
				switch msg.Type {
				case "term_out":
					var td proto.TermData
					if json.Unmarshal(msg.Payload, &td) == nil {
						if err := writeClient(map[string]string{"type": "out", "data": td.DataB64}); err != nil {
							return
						}
					}
				case "term_closed":
					var tc proto.TermClose
					_ = json.Unmarshal(msg.Payload, &tc)
					_ = writeClient(map[string]string{"type": "closed", "reason": tc.Reason})
					return
				}
			case <-termCtx.Done():
				return
			}
		}
	}()

	for {
		var in struct {
			Type string `json:"type"`
			Data string `json:"data"`
			Cols uint16 `json:"cols"`
			Rows uint16 `json:"rows"`
		}
		if err := ws.ReadJSON(&in); err != nil {
			break
		}
		switch in.Type {
		case "in":
			if in.Data != "" {
				raw, _ := json.Marshal(proto.TermData{
					SessionID: sid,
					DataB64:   base64.StdEncoding.EncodeToString([]byte(in.Data)),
				})
				if err := sc.Send(proto.WSMessage{Type: "term_in", Payload: raw}); err != nil {
					break
				}
			}
		case "resize":
			raw, _ := json.Marshal(proto.TermResize{SessionID: sid, Cols: in.Cols, Rows: in.Rows})
			_ = sc.Send(proto.WSMessage{Type: "term_resize", Payload: raw})
		}
	}
	termCancel()
	closeStationTerm()
	<-done
}

func (s *Server) callStation(ctx context.Context, nodeName, method string, payload any) (json.RawMessage, error) {
	if s.demo != nil {
		return s.handleDemoRPC(nodeName, method, payload)
	}
	s.mu.RLock()
	st, ok := s.nodes[nodeName]
	var sc *stationConn
	if ok && st.Online {
		sc = st.Conn
	}
	s.mu.RUnlock()
	if sc == nil {
		return nil, fmt.Errorf("station %q is offline", nodeName)
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	reqID := randID()
	ch := make(chan proto.WSMessage, 1)
	s.pendingRPCMu.Lock()
	s.pendingRPC[reqID] = ch
	s.pendingRPCMu.Unlock()
	defer func() {
		s.pendingRPCMu.Lock()
		delete(s.pendingRPC, reqID)
		s.pendingRPCMu.Unlock()
	}()

	if err := sc.Send(proto.WSMessage{
		Type:    "rpc_req",
		ID:      reqID,
		Method:  method,
		Payload: raw,
	}); err != nil {
		return nil, err
	}

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case resp := <-ch:
		if resp.Error != "" {
			return nil, fmt.Errorf("%s", resp.Error)
		}
		return resp.Payload, nil
	}
}

func (s *Server) syncMemoriesToStation(sc *stationConn) {
	docs, err := s.db.ListMemories("all", "", "", sc.name)
	if err != nil {
		return
	}
	raw, _ := json.Marshal(docs)
	_ = sc.Send(proto.WSMessage{
		Type:    "mem_push",
		Payload: raw,
	})
}

func (s *Server) syncMemoriesToAllStations() {
	s.mu.RLock()
	conns := make([]*stationConn, 0, len(s.nodes))
	for _, st := range s.nodes {
		if st.Online && st.Conn != nil {
			conns = append(conns, st.Conn)
		}
	}
	s.mu.RUnlock()
	for _, sc := range conns {
		go s.syncMemoriesToStation(sc)
	}
}

func (s *Server) handleFleet(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	list := make([]proto.NodeStatusView, 0, len(s.nodes))
	for _, st := range s.nodes {
		list = append(list, proto.NodeStatusView{
			Hello:      st.Hello,
			Online:     st.Online,
			LastSeen:   st.LastSeen,
			Metrics:    st.Metrics,
			AgentCount: len(st.Agents),
			Agents:     st.Agents,
		})
	}
	s.mu.RUnlock()
	sort.Slice(list, func(i, j int) bool {
		if list[i].Online != list[j].Online {
			return list[i].Online
		}
		return list[i].Hello.NodeName < list[j].Hello.NodeName
	})
	writeJSON(w, 200, map[string]any{
		"nodes":          list,
		"watches":        s.listWatches(),
		"approval_nodes": s.cfg.ApprovalNodes,
		"demo":           s.demo != nil,
		"server_time":    time.Now().UTC(),
	})
}

func (s *Server) handleNodeSub(w http.ResponseWriter, r *http.Request) {
	// /api/nodes/{name}/history | /api/nodes/{name}/procs
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/nodes/")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 2 && parts[1] == "history" {
		hours, _ := strconv.Atoi(r.URL.Query().Get("hours"))
		pts, err := s.db.QueryHistory(parts[0], hours, 120)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"node": parts[0], "points": pts})
		return
	}
	if len(parts) == 2 && parts[1] == "procs" {
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		defer cancel()
		raw, err := s.callStation(ctx, parts[0], "node.top_procs", map[string]int{"limit": 5})
		if err != nil {
			writeJSON(w, 502, map[string]string{"error": err.Error()})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(raw)
		return
	}
	if len(parts) == 2 && parts[1] == "files" {
		s.handleNodeFiles(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "file" {
		s.handleNodeFileServe(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "direct-url" {
		s.handleNodeDirectURL(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "direct-upload-url" {
		s.handleNodeDirectUploadURL(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "ports" {
		s.handleNodePorts(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "clipboard" {
		s.handleNodeClipboard(w, r, parts[0])
		return
	}
	if len(parts) == 2 && parts[1] == "wol" {
		s.handleNodeWoL(w, r, parts[0])
		return
	}
	writeJSON(w, 404, map[string]string{"error": "not found"})
}

func (s *Server) handleAgentsList(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	var agents []proto.AgentInfo
	for _, st := range s.nodes {
		if st.Online {
			agents = append(agents, st.Agents...)
		}
	}
	s.mu.RUnlock()
	sort.Slice(agents, func(i, j int) bool {
		if agents[i].NodeName != agents[j].NodeName {
			return agents[i].NodeName < agents[j].NodeName
		}
		return agents[i].PaneID < agents[j].PaneID
	})
	writeJSON(w, 200, map[string]any{"agents": agents})
}

func (s *Server) handleAgentAction(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/agents/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 2 {
		writeJSON(w, 404, map[string]string{"error": "invalid path"})
		return
	}
	node, action := parts[0], parts[1]
	if action == "artifacts" {
		s.handleAgentArtifacts(w, r, node)
		return
	}
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "POST required"})
		return
	}
	maxBytes := int64(1 << 20)
	if action == "upload" {
		maxBytes = 72 << 20
	}
	body, _ := io.ReadAll(io.LimitReader(r.Body, maxBytes))

	ctx, cancel := context.WithTimeout(r.Context(), 95*time.Second)
	defer cancel()

	var method string
	var payload any
	switch action {
	case "read":
		var req proto.AgentReadReq
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if resolved, err := s.resolveAgentTarget(node, req.Target); err == nil {
			req.Target = resolved
		}
		method, payload = "agent.read", req
	case "prompt":
		var req proto.AgentPromptReq
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if resolved, err := s.resolveAgentTarget(node, req.Target); err == nil {
			req.Target = resolved
		}
		method, payload = "agent.prompt", req
	case "keys":
		var req proto.AgentSendKeysReq
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if resolved, err := s.resolveAgentTarget(node, req.Target); err == nil {
			req.Target = resolved
		}
		method, payload = "agent.send_keys", req
	case "upload":
		var req proto.AgentUploadReq
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if strings.TrimSpace(req.DataB64) == "" {
			writeJSON(w, 400, map[string]string{"error": "data_b64 is required"})
			return
		}
		method, payload = "agent.upload_image", req
	case "create":
		var req proto.AgentCreateReq
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		method, payload = "agent.create", req
	default:
		writeJSON(w, 404, map[string]string{"error": "unknown action"})
		return
	}

	raw, err := s.callStation(ctx, node, method, payload)
	if err != nil {
		writeJSON(w, 502, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_, _ = w.Write(raw)
}

func (s *Server) handleMemories(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		scope := r.URL.Query().Get("scope")
		project := r.URL.Query().Get("project")
		q := r.URL.Query().Get("q")
		node := r.URL.Query().Get("node")
		requester := r.URL.Query().Get("requester")

		if scope == "local" {
			if node == "" {
				writeJSON(w, 400, map[string]string{"error": "node required for local scope"})
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			raw, err := s.callStation(ctx, node, "memory.list_local", map[string]string{"q": q})
			if err != nil {
				writeJSON(w, 502, map[string]string{"error": err.Error()})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(raw)
			return
		}

		docs, err := s.db.ListMemories(scope, project, q, requester)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"docs": docs})

	case http.MethodPut, http.MethodPost:
		var doc proto.MemoryDoc
		if err := json.NewDecoder(r.Body).Decode(&doc); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if doc.ID == "" {
			doc.ID = memory.SanitizeID(doc.Title)
		} else {
			doc.ID = memory.SanitizeID(doc.ID)
		}
		doc.UpdatedAt = time.Now().UTC()

		if doc.Scope == "local" {
			if doc.NodeName == "" {
				writeJSON(w, 400, map[string]string{"error": "node_name required for local memory"})
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			raw, err := s.callStation(ctx, doc.NodeName, "memory.write_local", doc)
			if err != nil {
				writeJSON(w, 502, map[string]string{"error": err.Error()})
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(raw)
			return
		}

		saved, err := s.db.UpsertMemory(doc)
		if err != nil {
			var ce *MemoryConflictError
			if errors.As(err, &ce) {
				s.syncMemoriesToAllStations()
				s.broadcastSSE("memory")
				writeJSON(w, http.StatusConflict, map[string]any{
					"error":         ce.Error(),
					"current":       ce.Current,
					"conflict_copy": ce.ConflictCopy,
				})
				return
			}
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		s.syncMemoriesToAllStations()
		s.broadcastSSE("memory")
		writeJSON(w, 200, map[string]any{"ok": true, "doc": saved})

	case http.MethodDelete:
		scope := r.URL.Query().Get("scope")
		project := r.URL.Query().Get("project")
		id := r.URL.Query().Get("id")
		node := r.URL.Query().Get("node")
		if scope == "local" {
			ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
			defer cancel()
			_, err := s.callStation(ctx, node, "memory.delete_local", map[string]string{"id": id})
			if err != nil {
				writeJSON(w, 502, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]bool{"ok": true})
			return
		}
		if err := s.db.DeleteMemory(scope, project, id); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		s.syncMemoriesToAllStations()
		s.broadcastSSE("memory")
		writeJSON(w, 200, map[string]bool{"ok": true})

	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleProjectACLs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		acls, err := s.db.ListProjectACLs()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"acls": acls})
	case http.MethodPut, http.MethodPost:
		var acl proto.ProjectACL
		if err := json.NewDecoder(r.Body).Decode(&acl); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		acl.Project = memory.SanitizeID(acl.Project)
		if err := s.db.SetProjectACL(acl); err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		s.syncMemoriesToAllStations()
		writeJSON(w, 200, map[string]any{"ok": true, "acl": acl})
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handleTalkList(w http.ResponseWriter, r *http.Request) {
	msgs, err := s.db.ListTalkMessages(80)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]any{"messages": msgs})
}

func (s *Server) handleTalkSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "POST required"})
		return
	}
	var req struct {
		Room       string `json:"room"`
		FromNode   string `json:"from_node"`
		FromAgent  string `json:"from_agent"`
		ToNode     string `json:"to_node"`
		ToAgent    string `json:"to_agent"`
		Content    string `json:"content"`
		Wait       bool   `json:"wait"`
		AsyncWait  bool   `json:"async_wait"` // return 202 immediately while waiting in background for full reply
		Hops       int    `json:"hops"`
		MaxHops    int    `json:"max_hops"`
		SkipGate   bool   `json:"skip_gate"` // only UI user dispatch can bypass approval gate
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	if req.ToNode == "" || req.ToAgent == "" || strings.TrimSpace(req.Content) == "" {
		writeJSON(w, 400, map[string]string{"error": "to_node, to_agent, and content are required"})
		return
	}
	if req.Room == "" {
		req.Room = "default"
	}
	if req.FromNode == "" {
		req.FromNode = "user"
	}
	if req.FromAgent == "" {
		req.FromAgent = "ui"
	}
	if req.MaxHops <= 0 {
		req.MaxHops = 8
	}

	excludePane := ""
	if strings.EqualFold(req.FromNode, req.ToNode) && req.FromAgent != "" && req.FromAgent != "mcp" && req.FromAgent != "ui" && req.FromAgent != "web" {
		excludePane = req.FromAgent
	}
	resolvedTarget, rerr := s.resolveAgentTarget(req.ToNode, req.ToAgent, excludePane)
	if rerr != nil {
		writeJSON(w, 404, map[string]string{"error": rerr.Error()})
		return
	}
	if excludePane != "" && resolvedTarget == excludePane {
		writeJSON(w, 400, map[string]string{"error": fmt.Sprintf("refusing to send talk message to self (%s/%s)", req.ToNode, resolvedTarget)})
		return
	}
	req.ToAgent = resolvedTarget

	now := time.Now().UTC()
	effectiveHops, allowed := s.evaluateTalkHop(req.FromNode, req.FromAgent, req.ToNode, req.ToAgent, req.MaxHops, now)
	if !allowed {
		writeJSON(w, 429, map[string]string{"error": fmt.Sprintf("max_hops (%d within %s) exceeded — rapid loop circuit breaker tripped", req.MaxHops, s.hopResetWindow)})
		return
	}
	msg := proto.TalkMessage{
		ID:        randID(),
		Room:      req.Room,
		FromNode:  req.FromNode,
		FromAgent: req.FromAgent,
		ToNode:    req.ToNode,
		ToAgent:   req.ToAgent,
		Content:   req.Content,
		Status:    "running",
		Hops:      effectiveHops,
		MaxHops:   req.MaxHops,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Approval gate for protected nodes (e.g. work-laptop) on CROSS-MACHINE agent calls only;
	// same-node calls (from_node == to_node) are exempt since both sessions already share the host.
	if !req.SkipGate && req.FromNode != "user" && !strings.EqualFold(req.FromNode, req.ToNode) && s.approvalSet[req.ToNode] {
		msg.Status = "pending_approval"
		_ = s.db.UpsertTalkMessage(msg)
		s.broadcastSSE("talk")
		s.alerter.SendRich(
			"talk:"+msg.ID,
			fmt.Sprintf("[Topos Approval] %s -> %s", msg.FromNode, msg.ToNode),
			fmt.Sprintf("%s/%s wants to message %s/%s:\n%s", msg.FromNode, msg.FromAgent, msg.ToNode, msg.ToAgent, msg.Content),
			"high", "lock",
			s.alerter.TalkDeepLink(),
			s.alerter.TalkApprovalActions(msg.ID),
			true,
		)
		writeJSON(w, 202, map[string]any{"message": msg})
		return
	}

	_ = s.db.UpsertTalkMessage(msg)
	s.broadcastSSE("talk")

	if req.Wait {
		s.executeTalk(r.Context(), &msg, true)
		writeJSON(w, 200, map[string]any{"message": msg})
		return
	}
	msgCopy := msg
	go s.executeTalk(context.Background(), &msgCopy, req.AsyncWait)
	writeJSON(w, 202, map[string]any{"message": msg})
}

// evaluateTalkHop computes authoritative server-side hop counts for rapid A<->B ping-pong chains.
// Chains reset automatically once adjacent messages are spaced farther apart than hopResetWindow (default 90s)
// or whenever a human dispatches a message from the Web UI (from_node == "user").
func (s *Server) evaluateTalkHop(fromNode, fromAgent, toNode, toAgent string, maxHops int, now time.Time) (int, bool) {
	window := s.hopResetWindow
	if window <= 0 {
		window = 90 * time.Second
	}
	a := strings.ToLower(strings.TrimSpace(fromNode) + "/" + strings.TrimSpace(fromAgent))
	b := strings.ToLower(strings.TrimSpace(toNode) + "/" + strings.TrimSpace(toAgent))

	s.hopMu.Lock()
	defer s.hopMu.Unlock()

	if strings.EqualFold(strings.TrimSpace(fromNode), "user") {
		// Human intervention resets any active chains involving the target agent
		for k := range s.hopChains {
			if strings.Contains(k, b) {
				delete(s.hopChains, k)
			}
		}
		return 1, true
	}

	pairKey := a + "<->" + b
	if b < a {
		pairKey = b + "<->" + a
	}
	prev := s.hopChains[pairKey]
	next := 1
	if !prev.lastAt.IsZero() && now.Sub(prev.lastAt) <= window {
		next = prev.count + 1
	}
	if next > maxHops {
		return next, false
	}
	s.hopChains[pairKey] = hopChainState{count: next, lastAt: now}
	return next, true
}

// resolveAgentTarget resolves a pane_id, workspace label, agent type (e.g. "agy", "claude", "codex"),
// or "auto" into a concrete pane_id on the target node.
// When excludePane is non-empty, fuzzy matches skip the caller's own pane.
func (s *Server) resolveAgentTarget(nodeName, rawTarget string, excludePane ...string) (string, error) {
	target := strings.TrimSpace(rawTarget)
	if target == "" {
		return "", fmt.Errorf("target agent is required")
	}
	skipSelf := ""
	if len(excludePane) > 0 {
		skipSelf = strings.TrimSpace(excludePane[0])
	}
	s.mu.RLock()
	st, ok := s.nodes[nodeName]
	var agents []proto.AgentInfo
	if ok {
		agents = append([]proto.AgentInfo(nil), st.Agents...)
	}
	s.mu.RUnlock()

	if !ok || len(agents) == 0 {
		return target, nil
	}

	// 1. Exact pane_id match
	for _, a := range agents {
		if a.PaneID == target {
			return a.PaneID, nil
		}
	}

	lc := strings.ToLower(target)
	filterCands := func(cands []proto.AgentInfo) []proto.AgentInfo {
		var filtered []proto.AgentInfo
		for _, a := range cands {
			if skipSelf != "" && a.PaneID == skipSelf {
				continue
			}
			filtered = append(filtered, a)
		}
		return filtered
	}
	formatCands := func(cands []proto.AgentInfo) string {
		parts := make([]string, 0, len(cands))
		for _, a := range cands {
			lbl := a.WorkspaceLabel
			if lbl == "" {
				lbl = a.Title
			}
			parts = append(parts, fmt.Sprintf("%s(%s/%s)", a.PaneID, a.Agent, lbl))
		}
		return strings.Join(parts, ", ")
	}
	pickBest := func(cands []proto.AgentInfo) string {
		filtered := filterCands(cands)
		if len(filtered) == 0 {
			return ""
		}
		// Prefer non-shell AI agents (idle first, then active), falling back to shell tabs
		for _, a := range filtered {
			if a.Agent != "shell" && a.Status == "idle" {
				return a.PaneID
			}
		}
		for _, a := range filtered {
			if a.Agent != "shell" {
				return a.PaneID
			}
		}
		return filtered[0].PaneID
	}
	pickUnique := func(cands []proto.AgentInfo, allowSameWorkspace bool) (string, error) {
		filtered := filterCands(cands)
		if len(filtered) == 0 {
			return "", nil
		}
		// Prefer non-shell AI agents when a workspace contains both an AI pane and a shell tab
		var nonShell []proto.AgentInfo
		for _, a := range filtered {
			if a.Agent != "shell" {
				nonShell = append(nonShell, a)
			}
		}
		pool := nonShell
		if len(pool) == 0 {
			pool = filtered
		}
		if len(pool) == 1 {
			return pool[0].PaneID, nil
		}
		if allowSameWorkspace {
			wsID := pool[0].WorkspaceID
			sameWS := wsID != ""
			for _, a := range pool[1:] {
				if a.WorkspaceID != wsID {
					sameWS = false
					break
				}
			}
			if sameWS {
				return pickBest(pool), nil
			}
		}
		return "", fmt.Errorf("ambiguous target %q on %s (matches %d panes: %s) — specify the exact pane_id instead", target, nodeName, len(pool), formatCands(pool))
	}

	// 2. "auto" / "any" -> prefer an idle agent
	if lc == "auto" || lc == "any" {
		if id := pickBest(agents); id != "" {
			return id, nil
		}
	}

	// 2.5. If target is a generic agent type name (e.g. "agy", "claude", "codex") and 2+ panes
	// of that type exist on this node, ALWAYS require disambiguation — even if one workspace
	// happens to be named "agy" (otherwise calls meant for "game agy" silently hit workspace "agy"!).
	var byAgent []proto.AgentInfo
	for _, a := range agents {
		if strings.EqualFold(strings.TrimSpace(a.Agent), target) {
			byAgent = append(byAgent, a)
		}
	}
	if len(filterCands(byAgent)) > 1 {
		if id, err := pickUnique(byAgent, false); err != nil {
			return "", err
		} else if id != "" {
			return id, nil
		}
	}

	// 3. Exact workspace label match (unique workspace only)
	var byWS []proto.AgentInfo
	for _, a := range agents {
		if strings.EqualFold(strings.TrimSpace(a.WorkspaceLabel), target) {
			byWS = append(byWS, a)
		}
	}
	if id, err := pickUnique(byWS, true); err != nil {
		return "", err
	} else if id != "" {
		return id, nil
	}

	// 4. Exact agent type match (when unique)
	if id, err := pickUnique(byAgent, false); err != nil {
		return "", err
	} else if id != "" {
		return id, nil
	}

	// 5. Substring match on workspace label, tab label, or title — ONLY when unambiguous!
	var bySub []proto.AgentInfo
	for _, a := range agents {
		hay := strings.ToLower(a.WorkspaceLabel + " " + a.TabLabel + " " + a.Title + " " + a.Agent)
		if strings.Contains(hay, lc) {
			bySub = append(bySub, a)
		}
	}
	if id, err := pickUnique(bySub, false); err != nil {
		return "", err
	} else if id != "" {
		return id, nil
	}

	return "", fmt.Errorf("agent %q not found on %s; available: %s", target, nodeName, formatCands(agents))
}

func (s *Server) handleTalkAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "POST required"})
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/talk/")
	parts := strings.Split(trimmed, "/")
	if len(parts) != 2 {
		writeJSON(w, 404, map[string]string{"error": "invalid path"})
		return
	}
	id, action := parts[0], parts[1]
	msg, err := s.db.GetTalkMessage(id)
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "talk message not found"})
		return
	}
	if msg.Status != "pending_approval" {
		writeJSON(w, 409, map[string]string{"error": "message is not pending approval"})
		return
	}
	switch action {
	case "deny":
		msg.Status = "denied"
		msg.UpdatedAt = time.Now().UTC()
		_ = s.db.UpsertTalkMessage(*msg)
		s.broadcastSSE("talk")
		writeJSON(w, 200, map[string]any{"message": msg})
	case "approve":
		msg.Status = "running"
		msg.UpdatedAt = time.Now().UTC()
		_ = s.db.UpsertTalkMessage(*msg)
		s.broadcastSSE("talk")
		msgCopy := *msg
		go s.executeTalk(context.Background(), &msgCopy, true)
		writeJSON(w, 200, map[string]any{"message": msg})
	default:
		writeJSON(w, 404, map[string]string{"error": "unknown action"})
	}
}

func (s *Server) executeTalk(ctx context.Context, msg *proto.TalkMessage, wait bool) {
	tctx, cancel := context.WithTimeout(ctx, 95*time.Second)
	defer cancel()

	promptText := fmt.Sprintf("[Topos message from %s/%s (hop %d/%d)]:\n%s", msg.FromNode, msg.FromAgent, msg.Hops, msg.MaxHops, msg.Content)
	raw, err := s.callStation(tctx, msg.ToNode, "agent.prompt", proto.AgentPromptReq{
		Target:     msg.ToAgent,
		Text:       promptText,
		Wait:       wait,
		TimeoutSec: 85,
	})
	msg.UpdatedAt = time.Now().UTC()
	if err != nil {
		msg.Status = "failed"
		msg.Reply = err.Error()
	} else {
		var resp proto.AgentPromptResp
		_ = json.Unmarshal(raw, &resp)
		msg.Status = "done"
		msg.Reply = resp.Output
	}
	_ = s.db.UpsertTalkMessage(*msg)
	s.broadcastSSE("talk")
	if msg.Status == "failed" {
		failedCopy := *msg
		go s.dispatchTalkFailureAlert(failedCopy)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func randID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
