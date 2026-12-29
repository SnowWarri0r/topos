package hub

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const defaultWatchSettle = 6 * time.Second

type watchRuntime struct {
	NodeName     string
	PaneID       string
	CreatedAt    time.Time
	SawWorking   bool
	IdleSince    time.Time
	LastStatus   string
	MissingSince time.Time
}

func watchKey(node, pane string) string {
	return node + "\x00" + pane
}

func (s *Server) loadWatchesFromDB() {
	if s.db == nil {
		return
	}
	list, err := s.db.ListAgentWatches()
	if err != nil {
		return
	}
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	for _, w := range list {
		k := watchKey(w.NodeName, w.PaneID)
		s.watches[k] = &watchRuntime{
			NodeName:  w.NodeName,
			PaneID:    w.PaneID,
			CreatedAt: w.CreatedAt,
		}
	}
}

func (s *Server) listWatches() []proto.AgentWatch {
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	out := make([]proto.AgentWatch, 0, len(s.watches))
	for _, w := range s.watches {
		out = append(out, proto.AgentWatch{
			NodeName:  w.NodeName,
			PaneID:    w.PaneID,
			CreatedAt: w.CreatedAt,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		if out[i].NodeName != out[j].NodeName {
			return out[i].NodeName < out[j].NodeName
		}
		return out[i].PaneID < out[j].PaneID
	})
	return out
}

func (s *Server) watchedPanesForNode(node string) map[string]bool {
	s.watchMu.Lock()
	defer s.watchMu.Unlock()
	out := make(map[string]bool)
	for _, w := range s.watches {
		if w.NodeName == node {
			out[w.PaneID] = true
		}
	}
	return out
}

func (s *Server) currentAgentStatus(node, pane string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.nodes[node]
	if !ok {
		return ""
	}
	for _, ag := range st.Agents {
		if ag.PaneID == pane {
			return ag.Status
		}
	}
	return ""
}

func (s *Server) setWatch(node, pane string, enabled bool) bool {
	node = strings.TrimSpace(node)
	pane = strings.TrimSpace(pane)
	if node == "" || pane == "" {
		return false
	}
	k := watchKey(node, pane)
	curStatus := s.currentAgentStatus(node, pane)

	s.watchMu.Lock()
	if enabled {
		now := time.Now().UTC()
		if existing, ok := s.watches[k]; ok {
			if curStatus == "working" {
				existing.SawWorking = true
				existing.IdleSince = time.Time{}
			}
			existing.LastStatus = curStatus
		} else {
			s.watches[k] = &watchRuntime{
				NodeName:   node,
				PaneID:     pane,
				CreatedAt:  now,
				SawWorking: curStatus == "working",
				LastStatus: curStatus,
			}
		}
		s.watchMu.Unlock()
		if s.db != nil {
			_ = s.db.SetAgentWatch(node, pane, now)
		}
		s.broadcastSSE("fleet")
		return true
	}

	delete(s.watches, k)
	s.watchMu.Unlock()
	if s.db != nil {
		_ = s.db.DeleteAgentWatch(node, pane)
	}
	s.broadcastSSE("fleet")
	return false
}

func (s *Server) toggleWatch(node, pane string) bool {
	k := watchKey(strings.TrimSpace(node), strings.TrimSpace(pane))
	s.watchMu.Lock()
	_, exists := s.watches[k]
	s.watchMu.Unlock()
	return s.setWatch(node, pane, !exists)
}

func (s *Server) handleWatches(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"watches": s.listWatches()})
	case http.MethodPost:
		var body struct {
			Node    string `json:"node"`
			Pane    string `json:"pane"`
			Enabled *bool  `json:"enabled,omitempty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		body.Node = strings.TrimSpace(body.Node)
		body.Pane = strings.TrimSpace(body.Pane)
		if body.Node == "" || body.Pane == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "node and pane required"})
			return
		}
		var watched bool
		if body.Enabled != nil {
			watched = s.setWatch(body.Node, body.Pane, *body.Enabled)
		} else {
			watched = s.toggleWatch(body.Node, body.Pane)
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":      true,
			"node":    body.Node,
			"pane":    body.Pane,
			"watched": watched,
			"watches": s.listWatches(),
		})
	case http.MethodDelete:
		node := strings.TrimSpace(r.URL.Query().Get("node"))
		pane := strings.TrimSpace(r.URL.Query().Get("pane"))
		if node == "" || pane == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "node and pane required"})
			return
		}
		s.setWatch(node, pane, false)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "watched": false, "watches": s.listWatches()})
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET, POST or DELETE required"})
	}
}

type watchEvent struct {
	node string
	ag   proto.AgentInfo
	kind string // "done" | "blocked"
}

func (s *Server) evaluateWatches(node string, agents []proto.AgentInfo, now time.Time) {
	settle := s.watchSettle
	if settle <= 0 {
		settle = defaultWatchSettle
	}
	byPane := make(map[string]proto.AgentInfo, len(agents))
	for _, ag := range agents {
		byPane[ag.PaneID] = ag
	}

	var events []watchEvent
	var stale []proto.AgentWatch
	var alertEvents []proto.AgentInfo

	s.watchMu.Lock()
	if s.agentAlerts == nil {
		s.agentAlerts = make(map[string]string)
	}
	// 1. Edge-triggered proactive alerts for ANY agent hitting auth_required / quota / error
	for _, ag := range agents {
		k := watchKey(node, ag.PaneID)
		prevKind := s.agentAlerts[k]
		if ag.AlertKind != "" {
			if prevKind != ag.AlertKind {
				s.agentAlerts[k] = ag.AlertKind
				alertEvents = append(alertEvents, ag)
			}
		} else if prevKind != "" {
			delete(s.agentAlerts, k)
		}
	}
	// Prune vanished panes on this node from agentAlerts
	nodePrefix := node + "|"
	for k := range s.agentAlerts {
		if strings.HasPrefix(k, nodePrefix) {
			pane := strings.TrimPrefix(k, nodePrefix)
			if _, ok := byPane[pane]; !ok {
				delete(s.agentAlerts, k)
			}
		}
	}

	// 2. Armed Watch-bell transitions (working -> idle / blocked)
	for k, w := range s.watches {
		if w.NodeName != node {
			continue
		}
		ag, ok := byPane[w.PaneID]
		if !ok {
			if w.MissingSince.IsZero() {
				w.MissingSince = now
			} else if now.Sub(w.MissingSince) > 2*time.Minute {
				stale = append(stale, proto.AgentWatch{NodeName: w.NodeName, PaneID: w.PaneID})
				delete(s.watches, k)
			}
			continue
		}
		w.MissingSince = time.Time{}

		switch ag.Status {
		case "working":
			w.SawWorking = true
			w.IdleSince = time.Time{}
			w.LastStatus = "working"
		case "blocked":
			w.IdleSince = time.Time{}
			if w.LastStatus != "blocked" {
				w.LastStatus = "blocked"
				events = append(events, watchEvent{node: node, ag: ag, kind: "blocked"})
			}
		default:
			if w.SawWorking {
				if w.IdleSince.IsZero() {
					w.IdleSince = now
				}
				if now.Sub(w.IdleSince) >= settle {
					w.SawWorking = false
					w.IdleSince = time.Time{}
					w.LastStatus = ag.Status
					events = append(events, watchEvent{node: node, ag: ag, kind: "done"})
				}
			} else {
				w.LastStatus = ag.Status
			}
		}
	}
	s.watchMu.Unlock()

	if len(stale) > 0 && s.db != nil {
		for _, sw := range stale {
			_ = s.db.DeleteAgentWatch(sw.NodeName, sw.PaneID)
		}
		s.broadcastSSE("fleet")
	}

	for _, ev := range events {
		go s.dispatchWatchNotification(ev)
	}
	for _, ag := range alertEvents {
		go s.dispatchAgentAlert(node, ag)
	}
}

var hubANSIStripRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)

func cleanTerminalSnippet(raw string) string {
	s := hubANSIStripRe.ReplaceAllString(raw, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip decorative box/rule-only lines
		trimmedRule := strings.Trim(line, "─━═─-_=|~·•❯>$ ")
		if trimmedRule == "" {
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) > 4 {
		kept = kept[len(kept)-4:]
	}
	out := strings.Join(kept, "\n")
	if len(out) > 280 {
		out = out[len(out)-280:]
	}
	return strings.TrimSpace(out)
}

func agentLabelForAlert(ag proto.AgentInfo) string {
	if lbl := strings.TrimSpace(ag.WorkspaceLabel); lbl != "" {
		if t := strings.TrimSpace(ag.TabLabel); t != "" && t != "1" && t != lbl {
			return lbl + "/" + t
		}
		return lbl
	}
	if t := strings.TrimSpace(ag.Title); t != "" {
		return t
	}
	return ag.PaneID
}

func (s *Server) dispatchWatchNotification(ev watchEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	snippet := ""
	if raw, err := s.callStation(ctx, ev.node, "agent.read", proto.AgentReadReq{
		Target: ev.ag.PaneID,
		Lines:  30,
		Source: "visible",
		Format: "text",
	}); err == nil {
		var resp proto.AgentReadResp
		if json.Unmarshal(raw, &resp) == nil {
			snippet = cleanTerminalSnippet(resp.Output)
		}
	}

	label := agentLabelForAlert(ev.ag)
	var title, body, priority, tags string
	if ev.kind == "blocked" {
		title = fmt.Sprintf("[Topos] Needs Input · %s (%s/%s)", label, ev.node, ev.ag.Agent)
		priority = "high"
		tags = "bell,warning"
		if snippet != "" {
			body = snippet
		} else {
			body = fmt.Sprintf("Session %s (%s) is waiting for your confirmation.", label, ev.ag.PaneID)
		}
	} else {
		title = fmt.Sprintf("[Topos] Done · %s (%s/%s)", label, ev.node, ev.ag.Agent)
		priority = "default"
		tags = "white_check_mark"
		if snippet != "" {
			body = snippet
		} else {
			body = fmt.Sprintf("Session %s (%s) finished running and is now idle.", label, ev.ag.PaneID)
		}
	}

	s.alerter.SendRich(
		"watch:"+ev.kind+":"+ev.node+":"+ev.ag.PaneID,
		title,
		body,
		priority,
		tags,
		s.alerter.AgentDeepLink(ev.node, ev.ag.PaneID, ""),
		s.alerter.AgentActions(ev.node, ev.ag.PaneID),
		true,
	)

	// Broadcast in-app toast notification via SSE
	payload, _ := json.Marshal(map[string]string{
		"kind":    ev.kind,
		"node":    ev.node,
		"pane":    ev.ag.PaneID,
		"label":   label,
		"agent":   ev.ag.Agent,
		"snippet": snippet,
	})
	s.broadcastSSE("notify:" + string(payload))
}

func (s *Server) dispatchAgentAlert(node string, ag proto.AgentInfo) {
	label := agentLabelForAlert(ag)
	title := fmt.Sprintf("[Topos] Agent Error · %s (%s/%s)", label, node, ag.Agent)
	tags := "warning,rotating_light"
	switch ag.AlertKind {
	case "auth_required":
		title = fmt.Sprintf("[Topos] Login Required · %s (%s/%s)", label, node, ag.Agent)
		tags = "key,warning"
	case "quota":
		title = fmt.Sprintf("[Topos] Quota / Rate Limit · %s (%s/%s)", label, node, ag.Agent)
		tags = "hourglass,warning"
	}
	body := strings.TrimSpace(ag.AlertMessage)
	if body == "" {
		body = fmt.Sprintf("Session %s (%s) reported %s.", label, ag.PaneID, ag.AlertKind)
	}

	s.alerter.SendRich(
		"agent-alert:"+ag.AlertKind+":"+node+":"+ag.PaneID,
		title,
		body,
		"high",
		tags,
		s.alerter.AgentDeepLink(node, ag.PaneID, ""),
		s.alerter.AgentActions(node, ag.PaneID),
		true,
	)

	payload, _ := json.Marshal(map[string]string{
		"kind":    ag.AlertKind,
		"node":    node,
		"pane":    ag.PaneID,
		"label":   label,
		"agent":   ag.Agent,
		"snippet": body,
	})
	s.broadcastSSE("notify:" + string(payload))
}

func (s *Server) dispatchTalkFailureAlert(msg proto.TalkMessage) {
	snippet := strings.TrimSpace(msg.Reply)
	if len(snippet) > 220 {
		snippet = snippet[:217] + "..."
	}
	kind := "talk_failed"
	title := fmt.Sprintf("[Topos] Delivery Failed · %s/%s", msg.ToNode, msg.ToAgent)
	tags := "x,warning"
	if strings.Contains(snippet, "[auth_required]") {
		kind = "auth_required"
		title = fmt.Sprintf("[Topos] Delivery Blocked (Login Required) · %s/%s", msg.ToNode, msg.ToAgent)
		tags = "key,warning"
	} else if strings.Contains(snippet, "[quota]") {
		kind = "quota"
		title = fmt.Sprintf("[Topos] Delivery Blocked (Quota) · %s/%s", msg.ToNode, msg.ToAgent)
		tags = "hourglass,warning"
	}
	body := fmt.Sprintf("From %s/%s -> %s/%s\n%s", msg.FromNode, msg.FromAgent, msg.ToNode, msg.ToAgent, snippet)

	s.alerter.SendRich(
		"talk-fail:"+msg.ID,
		title,
		body,
		"high",
		tags,
		s.alerter.AgentDeepLink(msg.ToNode, msg.ToAgent, ""),
		s.alerter.AgentActions(msg.ToNode, msg.ToAgent),
		true,
	)

	payload, _ := json.Marshal(map[string]string{
		"kind":    kind,
		"node":    msg.ToNode,
		"pane":    msg.ToAgent,
		"label":   fmt.Sprintf("%s/%s", msg.ToNode, msg.ToAgent),
		"agent":   "talk",
		"snippet": snippet,
	})
	s.broadcastSSE("notify:" + string(payload))
}
