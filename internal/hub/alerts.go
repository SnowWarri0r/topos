package hub

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type AlertConfig struct {
	NtfyURL         string
	NtfyToken       string
	UIURL           string
	MinDiskFreeGB   float64
	MaxGPUTempC     float64
	CooldownMinutes int
}

type Alerter struct {
	cfg      AlertConfig
	mu       sync.Mutex
	policy   proto.AlertPolicy
	lastSent map[string]time.Time
	client   *http.Client
}

func NewAlerter(cfg AlertConfig) *Alerter {
	if cfg.MinDiskFreeGB <= 0 {
		cfg.MinDiskFreeGB = 15
	}
	if cfg.MaxGPUTempC <= 0 {
		cfg.MaxGPUTempC = 85
	}
	if cfg.CooldownMinutes <= 0 {
		cfg.CooldownMinutes = 30
	}
	cfg.UIURL = strings.TrimRight(strings.TrimSpace(cfg.UIURL), "/")
	return &Alerter{
		cfg: cfg,
		policy: proto.AlertPolicy{
			MinDiskFreeGB: cfg.MinDiskFreeGB,
			MaxGPUTempC:   cfg.MaxGPUTempC,
			QuietStart:    "23:00",
			QuietEnd:      "08:00",
			NodeOverrides: map[string]proto.NodeAlertOverride{},
			WoLTargets:    map[string]proto.WoLTarget{},
		},
		lastSent: make(map[string]time.Time),
		client:   &http.Client{Timeout: 5 * time.Second},
	}
}

func (a *Alerter) GetPolicy() proto.AlertPolicy {
	a.mu.Lock()
	defer a.mu.Unlock()
	p := a.policy
	p.NodeOverrides = make(map[string]proto.NodeAlertOverride, len(a.policy.NodeOverrides))
	for k, v := range a.policy.NodeOverrides {
		p.NodeOverrides[k] = v
	}
	p.WoLTargets = make(map[string]proto.WoLTarget, len(a.policy.WoLTargets))
	for k, v := range a.policy.WoLTargets {
		p.WoLTargets[k] = v
	}
	return p
}

func (a *Alerter) SetPolicy(p proto.AlertPolicy) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if p.MinDiskFreeGB <= 0 {
		p.MinDiskFreeGB = a.cfg.MinDiskFreeGB
	}
	if p.MaxGPUTempC <= 0 {
		p.MaxGPUTempC = a.cfg.MaxGPUTempC
	}
	if p.QuietStart == "" {
		p.QuietStart = "23:00"
	}
	if p.QuietEnd == "" {
		p.QuietEnd = "08:00"
	}
	if p.NodeOverrides == nil {
		p.NodeOverrides = map[string]proto.NodeAlertOverride{}
	}
	if p.WoLTargets == nil {
		p.WoLTargets = map[string]proto.WoLTarget{}
	}
	a.policy = p
}

func parseHHMM(s string) (int, bool) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, false
	}
	var h, m int
	if _, err := fmt.Sscanf(parts[0], "%d", &h); err != nil || h < 0 || h > 23 {
		return 0, false
	}
	if _, err := fmt.Sscanf(parts[1], "%d", &m); err != nil || m < 0 || m > 59 {
		return 0, false
	}
	return h*60 + m, true
}

func isWithinQuietHours(p proto.AlertPolicy, now time.Time) bool {
	if !p.QuietEnabled {
		return false
	}
	start, ok1 := parseHHMM(p.QuietStart)
	end, ok2 := parseHHMM(p.QuietEnd)
	if !ok1 || !ok2 || start == end {
		return false
	}
	cur := now.Hour()*60 + now.Minute()
	if start < end {
		return cur >= start && cur < end
	}
	// Overnight window (e.g., 23:00 -> 08:00)
	return cur >= start || cur < end
}

func (a *Alerter) AgentDeepLink(node, pane, view string) string {
	if a.cfg.UIURL == "" || node == "" || pane == "" {
		return ""
	}
	q := url.Values{}
	q.Set("open", node+"/"+pane)
	if view != "" {
		q.Set("view", view)
	}
	return a.cfg.UIURL + "/agents?" + q.Encode()
}

func (a *Alerter) AgentActions(node, pane string) string {
	termURL := a.AgentDeepLink(node, pane, "")
	if termURL == "" {
		return ""
	}
	artURL := a.AgentDeepLink(node, pane, "art")
	return fmt.Sprintf("view, Terminal, %s; view, Artifacts, %s", termURL, artURL)
}

func (a *Alerter) TalkDeepLink() string {
	if a.cfg.UIURL == "" {
		return ""
	}
	return a.cfg.UIURL + "/talk"
}

func (a *Alerter) TalkApprovalActions(talkID string) string {
	if a.cfg.UIURL == "" || talkID == "" {
		return ""
	}
	approveURL := fmt.Sprintf("%s/api/talk/%s/approve", a.cfg.UIURL, url.PathEscape(talkID))
	denyURL := fmt.Sprintf("%s/api/talk/%s/deny", a.cfg.UIURL, url.PathEscape(talkID))
	return fmt.Sprintf("http, Approve, %s, method=POST, clear=true; http, Deny, %s, method=POST, clear=true", approveURL, denyURL)
}

func (a *Alerter) Send(key, title, body, priority, tags string) {
	a.SendRich(key, title, body, priority, tags, "", "", false)
}

func (a *Alerter) SendRich(key, title, body, priority, tags, clickURL, actions string, bypassCooldown bool) {
	if a.cfg.NtfyURL == "" {
		return
	}
	if !bypassCooldown {
		a.mu.Lock()
		if prev, ok := a.lastSent[key]; ok && time.Since(prev) < time.Duration(a.cfg.CooldownMinutes)*time.Minute {
			a.mu.Unlock()
			return
		}
		a.lastSent[key] = time.Now()
		a.mu.Unlock()
	}

	go func() {
		req, err := http.NewRequest(http.MethodPost, a.cfg.NtfyURL, strings.NewReader(body))
		if err != nil {
			return
		}
		if a.cfg.NtfyToken != "" {
			req.Header.Set("Authorization", "Bearer "+a.cfg.NtfyToken)
		}
		req.Header.Set("Title", title)
		if priority != "" {
			req.Header.Set("Priority", priority)
		}
		if tags != "" {
			req.Header.Set("Tags", tags)
		}
		if clickURL != "" {
			req.Header.Set("Click", clickURL)
		}
		if actions != "" {
			req.Header.Set("Actions", actions)
		}
		resp, err := a.client.Do(req)
		if err != nil {
			log.Printf("[alert] ntfy send failed (%s): %v", key, err)
			return
		}
		resp.Body.Close()
	}()
}

func (a *Alerter) CheckSnapshot(node string, prevAgents []proto.AgentInfo, snap proto.StationSnapshot, watchedPanes ...map[string]bool) {
	var watched map[string]bool
	if len(watchedPanes) > 0 {
		watched = watchedPanes[0]
	}
	p := a.GetPolicy()
	if isWithinQuietHours(p, time.Now()) {
		return
	}
	minDisk := p.MinDiskFreeGB
	maxGPU := p.MaxGPUTempC
	if ov, ok := p.NodeOverrides[node]; ok {
		if ov.MinDiskFreeGB > 0 {
			minDisk = ov.MinDiskFreeGB
		}
		if ov.MaxGPUTempC > 0 {
			maxGPU = ov.MaxGPUTempC
		}
	}
	if snap.Metrics.Disk.TotalGB > 0 && snap.Metrics.Disk.FreeGB < minDisk {
		a.Send(
			"disk:"+node,
			fmt.Sprintf("[Topos] Low disk on %s (%.1f GB free)", node, snap.Metrics.Disk.FreeGB),
			fmt.Sprintf("Node %s (%s) has %.1f GB free / %.1f GB total (%.1f%% used)", node, snap.Metrics.Disk.Mount, snap.Metrics.Disk.FreeGB, snap.Metrics.Disk.TotalGB, snap.Metrics.Disk.UsedPercent),
			"high", "floppy_disk,warning",
		)
	}
	for _, g := range snap.Metrics.GPUs {
		if g.TempC >= maxGPU {
			a.Send(
				"gpu_temp:"+node,
				fmt.Sprintf("[Topos] High GPU temp on %s (%.0f°C)", node, g.TempC),
				fmt.Sprintf("%s: %.0f°C | Util %.0f%% | VRAM %.0f/%.0f MB | %.0fW", g.Name, g.TempC, g.UtilPercent, g.MemUsedMB, g.MemTotalMB, g.PowerW),
				"high", "fire",
			)
		}
	}

	// Notify when any unwatched agent newly transitions to blocked (watched panes get rich snippet alerts in watch.go)
	prevStatus := make(map[string]string, len(prevAgents))
	for _, pa := range prevAgents {
		prevStatus[pa.PaneID] = pa.Status
	}
	for _, ag := range snap.Agents {
		if watched != nil && watched[ag.PaneID] {
			continue
		}
		if ag.Status == "blocked" && prevStatus[ag.PaneID] != "blocked" {
			a.SendRich(
				"blocked:"+node+":"+ag.PaneID,
				fmt.Sprintf("[Topos] %s/%s waiting for input", node, ag.Agent),
				fmt.Sprintf("Session %s (%s) entered blocked state. Open Topos to respond.", ag.Title, ag.PaneID),
				"default", "bell",
				a.AgentDeepLink(node, ag.PaneID, ""),
				a.AgentActions(node, ag.PaneID),
				false,
			)
		}
	}
}
