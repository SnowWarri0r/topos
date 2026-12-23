package hub

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestAlerterEdgeTriggerAndCooldown(t *testing.T) {
	var mu sync.Mutex
	var titles []string
	var authHeaders []string

	mockNtfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		titles = append(titles, r.Header.Get("Title"))
		authHeaders = append(authHeaders, r.Header.Get("Authorization"))
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer mockNtfy.Close()

	alerter := NewAlerter(AlertConfig{
		NtfyURL:         mockNtfy.URL,
		NtfyToken:       "ntfy-secret",
		MinDiskFreeGB:   15,
		MaxGPUTempC:     85,
		CooldownMinutes: 30,
	})

	prev := []proto.AgentInfo{{PaneID: "p1", Agent: "claude", Status: "working", Title: "build"}}
	snap := proto.StationSnapshot{
		NodeName: "gpu-rig",
		Metrics: proto.HardwareMetrics{
			Disk: proto.DiskInfo{Mount: "C:", TotalGB: 1000, FreeGB: 9.5, UsedPercent: 99},
			GPUs: []proto.GPUInfo{{Name: "RTX 4090", TempC: 88, UtilPercent: 99, MemUsedMB: 20000, MemTotalMB: 24576, PowerW: 350}},
		},
		Agents: []proto.AgentInfo{{PaneID: "p1", Agent: "claude", Status: "blocked", Title: "build"}},
	}

	// First snapshot triggers disk + gpu + blocked (3 alerts)
	alerter.CheckSnapshot("gpu-rig", prev, snap)
	// Second snapshot with identical state must trigger 0 additional alerts (cooldown + edge trigger)
	alerter.CheckSnapshot("gpu-rig", snap.Agents, snap)

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(titles)
		mu.Unlock()
		if n >= 3 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Brief wait to ensure no duplicate alerts arrive
	time.Sleep(100 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()
	if len(titles) != 3 {
		t.Fatalf("expected exactly 3 alerts (disk, gpu, blocked), got %d: %v", len(titles), titles)
	}
	for _, ah := range authHeaders {
		if ah != "Bearer ntfy-secret" {
			t.Errorf("expected Bearer auth header, got %q", ah)
		}
	}
}
