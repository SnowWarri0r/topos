package hub

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type AlertConfig struct {
	NtfyURL         string
	NtfyToken       string
	MinDiskFreeGB   float64
	MaxGPUTempC     float64
	CooldownMinutes int
}

type Alerter struct {
	cfg      AlertConfig
	mu       sync.Mutex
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
	return &Alerter{
		cfg:      cfg,
		lastSent: make(map[string]time.Time),
		client:   &http.Client{Timeout: 5 * time.Second},
	}
}

func (a *Alerter) Send(key, title, body, priority, tags string) {
	if a.cfg.NtfyURL == "" {
		return
	}
	a.mu.Lock()
	if prev, ok := a.lastSent[key]; ok && time.Since(prev) < time.Duration(a.cfg.CooldownMinutes)*time.Minute {
		a.mu.Unlock()
		return
	}
	a.lastSent[key] = time.Now()
	a.mu.Unlock()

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
		resp, err := a.client.Do(req)
		if err != nil {
			log.Printf("[alert] ntfy send failed (%s): %v", key, err)
			return
		}
		resp.Body.Close()
	}()
}

func (a *Alerter) CheckSnapshot(node string, prevAgents []proto.AgentInfo, snap proto.StationSnapshot) {
	if snap.Metrics.Disk.TotalGB > 0 && snap.Metrics.Disk.FreeGB < a.cfg.MinDiskFreeGB {
		a.Send(
			"disk:"+node,
			fmt.Sprintf("[Topos] Low disk on %s (%.1f GB free)", node, snap.Metrics.Disk.FreeGB),
			fmt.Sprintf("Node %s (%s) has %.1f GB free / %.1f GB total (%.1f%% used)", node, snap.Metrics.Disk.Mount, snap.Metrics.Disk.FreeGB, snap.Metrics.Disk.TotalGB, snap.Metrics.Disk.UsedPercent),
			"high", "floppy_disk,warning",
		)
	}
	for _, g := range snap.Metrics.GPUs {
		if g.TempC >= a.cfg.MaxGPUTempC {
			a.Send(
				"gpu_temp:"+node,
				fmt.Sprintf("[Topos] High GPU temp on %s (%.0f°C)", node, g.TempC),
				fmt.Sprintf("%s: %.0f°C | Util %.0f%% | VRAM %.0f/%.0f MB | %.0fW", g.Name, g.TempC, g.UtilPercent, g.MemUsedMB, g.MemTotalMB, g.PowerW),
				"high", "fire",
			)
		}
	}

	// Notify when any agent newly transitions to blocked
	prevStatus := make(map[string]string, len(prevAgents))
	for _, pa := range prevAgents {
		prevStatus[pa.PaneID] = pa.Status
	}
	for _, ag := range snap.Agents {
		if ag.Status == "blocked" && prevStatus[ag.PaneID] != "blocked" {
			a.Send(
				"blocked:"+node+":"+ag.PaneID,
				fmt.Sprintf("[Topos] %s/%s waiting for input", node, ag.Agent),
				fmt.Sprintf("Session %s (%s) entered blocked state. Open Topos to respond.", ag.Title, ag.PaneID),
				"default", "bell",
			)
		}
	}
}
