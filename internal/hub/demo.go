package hub

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type demoEngine struct {
	mu          sync.Mutex
	panes       map[string]string
	localDocs   map[string][]proto.MemoryDoc
	stopCh      chan struct{}
	step        int
	tempDBPath  string
}

func newDemoEngine(tempDBPath string) *demoEngine {
	now := time.Now().UTC()
	return &demoEngine{
		tempDBPath: tempDBPath,
		stopCh:     make(chan struct{}),
		panes: map[string]string{
			"studio-mac:pane-101": "\x1b[38;2;96;165;250m╭─ \x1b[1mClaude Code\x1b[0m\x1b[38;2;96;165;250m · studio-mac · ~/src/topos ───────────────────────────────╮\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m \x1b[1mRead\x1b[0m internal/hub/server.go, internal/hub/db.go\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m \x1b[1mMCP\x1b[0m  topos_fleet_status() → 3 nodes online · gpu-rig RTX 4090 @ 68°C\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m \x1b[1mEdit\x1b[0m internal/hub/demo.go (+214 lines)\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m \x1b[1mBash\x1b[0m go vet ./... && make build-all\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   \x1b[38;2;52;211;153mPASS\x1b[0m darwin/arm64 · linux/amd64 · windows/amd64 (CGO_ENABLED=0)\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;251;191;36m●\x1b[0m Dispatching release benchmark to \x1b[38;2;167;139;250mgpu-rig\x1b[0m via \x1b[36mtopos_ask_agent\x1b[0m...\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   \x1b[38;2;148;163;184mhop 1/6 · latency 11.4 ms (direct P2P UDP)\x1b[0m\r\n" +
				"\x1b[38;2;96;165;250m╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n" +
				"\x1b[38;2;52;211;153m❯\x1b[0m \x1b[2mReady for input (type below or use mobile quick keys)...\x1b[0m\r\n",

			"studio-mac:pane-102": "\x1b[38;2;167;139;250m╭─ \x1b[1mCodex\x1b[0m\x1b[38;2;167;139;250m · studio-mac · ~/src/shader-lab ────────────────────────────╮\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m Updated WGSL volumetric fog pass (144fps @ 1440p)\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;251;191;36m⚠ Waiting for confirmation:\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   Sync updated shader weights to \x1b[1mgpu-rig\x1b[0m and run 4K bake?\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   \x1b[38;2;52;211;153m[1] Yes, run on gpu-rig\x1b[0m   \x1b[38;2;148;163;184m[2] Local preview only\x1b[0m\r\n" +
				"\x1b[38;2;167;139;250m╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n" +
				"\x1b[38;2;251;191;36m❯\x1b[0m ",

			"gpu-rig:pane-201": "\x1b[38;2;52;211;153m╭─ \x1b[1mCodex\x1b[0m\x1b[38;2;52;211;153m · gpu-rig · C:\\dev\\blender-render (RTX 4090 24GB) ───────────╮\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[36m[Topos message from studio-mac/claude (hop 1/6)]\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   Run release benchmark on RTX 4090 and summarize frame times.\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m Frame 001..240 rendered via OptiX CUDA\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   Avg frame time: \x1b[1;38;2;52;211;153m11.2 ms\x1b[0m · Peak VRAM: \x1b[1m14.2 / 24.0 GB\x1b[0m · Temp: \x1b[38;2;251;191;36m68°C\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m Written summary to \x1b[36mproject/shader-lab\x1b[0m (ACL: studio-mac, gpu-rig)\r\n" +
				"\x1b[38;2;52;211;153m╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n" +
				"\x1b[38;2;52;211;153m❯\x1b[0m ",

			"gpu-rig:pane-202": "\x1b[38;2;96;165;250m╭─ \x1b[1mClaude Code\x1b[0m\x1b[38;2;96;165;250m · gpu-rig · C:\\dev\\train-eval ─────────────────────────╮\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m Eval checkpoint epoch 18: val_loss=0.142 (-0.019)\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m   Idle · GPU ready for next batch.\r\n" +
				"\x1b[38;2;96;165;250m╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n" +
				"\x1b[38;2;52;211;153m❯\x1b[0m ",

			"work-laptop:pane-301": "\x1b[38;2;96;165;250m╭─ \x1b[1mClaude Code\x1b[0m\x1b[38;2;96;165;250m · work-laptop · ~/work/api-gateway (Protected) ───────╮\x1b[0m\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;52;211;153m✓\x1b[0m All 48 integration tests passing (p99 latency 14.3 ms)\r\n" +
				"\x1b[38;2;148;163;184m│\x1b[0m \x1b[38;2;251;191;36m🔒\x1b[0m Protected node: incoming cross-machine agent calls require approval.\r\n" +
				"\x1b[38;2;96;165;250m╰────────────────────────────────────────────────────────────────────────╯\x1b[0m\r\n" +
				"\x1b[38;2;52;211;153m❯\x1b[0m ",
		},
		localDocs: map[string][]proto.MemoryDoc{
			"studio-mac": {
				{
					ID:        "local-audio-routing",
					Scope:     "local",
					NodeName:  "studio-mac",
					Title:     "Local Audio Interface & Thunderbolt Dock Notes",
					Content:   "Strictly local to studio-mac (never uploaded to Hub).\n- CoreAudio sample rate locked to 48kHz\n- Thunderbolt 4 dock maps 2.5GbE as en7",
					UpdatedAt: now.Add(-2 * time.Hour),
				},
			},
			"gpu-rig": {
				{
					ID:        "cuda-fan-curve",
					Scope:     "local",
					NodeName:  "gpu-rig",
					Title:     "RTX 4090 Power Limit & Fan Curve",
					Content:   "Strictly local to gpu-rig.\n- Power cap set to 350W (-100W with <2% fps loss)\n- Keeps sustained render temps under 70C",
					UpdatedAt: now.Add(-5 * time.Hour),
				},
			},
			"work-laptop": {
				{
					ID:        "work-vpn-notes",
					Scope:     "local",
					NodeName:  "work-laptop",
					Title:     "Work Laptop Local Environment",
					Content:   "Strictly isolated on work-laptop.\n- Corporate SSO & build cache paths stay strictly on this device.",
					UpdatedAt: now.Add(-9 * time.Hour),
				},
			},
		},
	}
}

func (s *Server) initDemo(tempDBPath string) {
	s.demo = newDemoEngine(tempDBPath)
	now := time.Now().UTC()

	nodes := []struct {
		hello  proto.StationHello
		base   proto.HardwareMetrics
		agents []proto.AgentInfo
	}{
		{
			hello: proto.StationHello{
				NodeName:     "studio-mac",
				OS:           "darwin",
				Arch:         "arm64",
				EasyTierIP:   "10.100.0.10",
				Hostname:     "studio-mac.local",
				HasHerdr:     true,
				Capabilities: []string{"pty", "herdr", "mcp"},
				Version:      "demo",
			},
			base: proto.HardwareMetrics{
				Timestamp:    now.Unix(),
				CPUPercent:   24.6,
				CPUCores:     16,
				Load1:        2.45,
				MemUsedGB:    36.8,
				MemTotalGB:   64.0,
				MemPercent:   57.5,
				SwapPercent:  4.2,
				Disk:         proto.DiskInfo{Mount: "/", TotalGB: 1000, FreeGB: 412.6, UsedPercent: 58.7},
				NetRxKBps:    1420,
				NetTxKBps:    680,
				UptimeSec:    14*86400 + 6*3600,
				ThermalState: "normal",
				Battery:      &proto.BatteryInfo{Percent: 94, Charging: false, Plugged: true},
				EasyTierPeers: []proto.EasyTierPeer{
					{Hostname: "gpu-rig", IPv4: "10.100.0.12", Cost: "p2p", LatMS: 11.4, LossRate: "0.0%", Tunnel: "udp"},
					{Hostname: "work-laptop", IPv4: "10.100.0.15", Cost: "p2p", LatMS: 22.8, LossRate: "0.0%", Tunnel: "udp"},
				},
			},
			agents: []proto.AgentInfo{
				{NodeName: "studio-mac", Agent: "claude", Status: "working", PaneID: "pane-101", WorkspaceLabel: "topos", WorkspaceNum: 1, Cwd: "~/src/topos", Title: "Demo mode & release polish"},
				{NodeName: "studio-mac", Agent: "codex", Status: "blocked", PaneID: "pane-102", WorkspaceLabel: "shader-lab", WorkspaceNum: 2, Cwd: "~/src/shader-lab", Title: "Waiting for 4K bake confirmation"},
			},
		},
		{
			hello: proto.StationHello{
				NodeName:     "gpu-rig",
				OS:           "windows",
				Arch:         "amd64",
				EasyTierIP:   "10.100.0.12",
				Hostname:     "GPU-RIG",
				HasHerdr:     true,
				Capabilities: []string{"herdr", "gpu", "mcp"},
				Version:      "demo",
			},
			base: proto.HardwareMetrics{
				Timestamp:   now.Unix(),
				CPUPercent:  46.2,
				CPUCores:    16,
				MemUsedGB:   41.4,
				MemTotalGB:  64.0,
				MemPercent:  64.7,
				Disk:        proto.DiskInfo{Mount: "C:", TotalGB: 2000, FreeGB: 628.4, UsedPercent: 68.6},
				NetRxKBps:   3840,
				NetTxKBps:   1290,
				UptimeSec:   6*86400 + 11*3600,
				GPUs: []proto.GPUInfo{
					{Name: "NVIDIA GeForce RTX 4090", UtilPercent: 84, MemUsedMB: 14540, MemTotalMB: 24576, TempC: 68, PowerW: 312},
				},
				EasyTierPeers: []proto.EasyTierPeer{
					{Hostname: "studio-mac", IPv4: "10.100.0.10", Cost: "p2p", LatMS: 11.4, LossRate: "0.0%", Tunnel: "udp"},
					{Hostname: "work-laptop", IPv4: "10.100.0.15", Cost: "p2p", LatMS: 28.1, LossRate: "0.0%", Tunnel: "quic"},
				},
			},
			agents: []proto.AgentInfo{
				{NodeName: "gpu-rig", Agent: "codex", Status: "working", PaneID: "pane-201", WorkspaceLabel: "blender-render", WorkspaceNum: 1, Cwd: "C:\\dev\\blender-render", Title: "OptiX 4K benchmark"},
				{NodeName: "gpu-rig", Agent: "claude", Status: "idle", PaneID: "pane-202", WorkspaceLabel: "train-eval", WorkspaceNum: 2, Cwd: "C:\\dev\\train-eval", Title: "Checkpoint eval"},
			},
		},
		{
			hello: proto.StationHello{
				NodeName:     "work-laptop",
				OS:           "darwin",
				Arch:         "arm64",
				EasyTierIP:   "10.100.0.15",
				Hostname:     "work-laptop.local",
				HasHerdr:     true,
				Capabilities: []string{"pty", "herdr", "mcp"},
				Version:      "demo",
			},
			base: proto.HardwareMetrics{
				Timestamp:    now.Unix(),
				CPUPercent:   15.8,
				CPUCores:     12,
				Load1:        1.62,
				MemUsedGB:    19.2,
				MemTotalGB:   32.0,
				MemPercent:   60.0,
				SwapPercent:  12.0,
				Disk:         proto.DiskInfo{Mount: "/", TotalGB: 512, FreeGB: 12.4, UsedPercent: 97.6},
				NetRxKBps:    210,
				NetTxKBps:    95,
				UptimeSec:    9*86400 + 3*3600,
				ThermalState: "normal",
				Battery:      &proto.BatteryInfo{Percent: 74, Charging: false, Plugged: false},
				EasyTierPeers: []proto.EasyTierPeer{
					{Hostname: "studio-mac", IPv4: "10.100.0.10", Cost: "p2p", LatMS: 22.8, LossRate: "0.0%", Tunnel: "udp"},
				},
			},
			agents: []proto.AgentInfo{
				{NodeName: "work-laptop", Agent: "claude", Status: "idle", PaneID: "pane-301", WorkspaceLabel: "api-gateway", WorkspaceNum: 1, Cwd: "~/work/api-gateway", Title: "Protected work repo"},
			},
		},
	}

	s.mu.Lock()
	for _, n := range nodes {
		m := n.base
		s.nodes[n.hello.NodeName] = &nodeState{
			Hello:     n.hello,
			Online:    true,
			LastSeen:  now,
			LastSaved: now,
			Metrics:   &m,
			Agents:    n.agents,
		}
		_ = s.db.UpsertNode(n.hello, now)
	}
	s.mu.Unlock()

	// Seed 6 hours of smooth metric history (every 3 minutes -> 120 samples per node)
	for i := 120; i >= 0; i-- {
		ts := now.Add(-time.Duration(i*3) * time.Minute).Unix()
		phase := float64(120-i) / 14.0
		for _, n := range nodes {
			m := n.base
			m.Timestamp = ts
			m.CPUPercent = clampDemo(n.base.CPUPercent+12*math.Sin(phase)+4*math.Cos(phase*2.3), 4, 96)
			m.MemPercent = clampDemo(n.base.MemPercent+4.5*math.Sin(phase*0.6), 15, 94)
			if len(m.GPUs) > 0 {
				g := m.GPUs[0]
				g.UtilPercent = clampDemo(72+20*math.Sin(phase*0.85)+6*math.Cos(phase*1.9), 12, 99)
				g.TempC = clampDemo(58+12*math.Sin(phase*0.85)+2*math.Cos(phase*1.5), 42, 82)
				m.GPUs = []proto.GPUInfo{g}
			}
			_ = s.db.InsertMetric(n.hello.NodeName, m)
		}
	}

	// Seed Project ACLs (demonstrating home/GPU sharing while strictly isolating work-laptop)
	_ = s.db.SetProjectACL(proto.ProjectACL{Project: "shader-lab", AllowedNodes: []string{"studio-mac", "gpu-rig"}})
	_ = s.db.SetProjectACL(proto.ProjectACL{Project: "topos", AllowedNodes: []string{"studio-mac", "gpu-rig"}})

	// Seed Scoped Memories
	_, _ = s.db.UpsertMemory(proto.MemoryDoc{
		ID:         "mesh-conventions",
		Scope:      "shared",
		Title:      "Private Mesh Conventions & Alert Policy",
		Content:    "- Private mesh CIDR: 10.100.0.0/24 (zero public ports)\n- Protected nodes requiring manual approval: work-laptop\n- Disk alert threshold: < 15 GB free · GPU temp threshold: > 85°C",
		OriginNode: "studio-mac",
		UpdatedAt:  now.Add(-45 * time.Minute),
	})
	_, _ = s.db.UpsertMemory(proto.MemoryDoc{
		ID:         "gpu-pipeline-notes",
		Scope:      "project",
		Project:    "shader-lab",
		Title:      "RTX 4090 OptiX Benchmark & Asset Sync",
		Content:    "Synced strictly between studio-mac ↔ gpu-rig (work-laptop cannot read or sync this).\n- Latest 4K bake: 11.2 ms avg frame time, 14.2 GB peak VRAM, 68°C\n- Use studio-mac for WGSL editing and dispatch heavy OptiX passes to gpu-rig.",
		OriginNode: "gpu-rig",
		UpdatedAt:  now.Add(-12 * time.Minute),
	})
	_, _ = s.db.UpsertMemory(proto.MemoryDoc{
		ID:         "release-checklist",
		Scope:      "project",
		Project:    "topos",
		Title:      "Topos Open-Source Release Checklist",
		Content:    "1. Run go vet ./... and make build-all (CGO_ENABLED=0)\n2. Verify EN/中文 switcher and offline Nerd Font glyph rendering\n3. Verify --demo mode boots cleanly with zero external dependencies",
		OriginNode: "studio-mac",
		UpdatedAt:  now.Add(-25 * time.Minute),
	})

	// Seed Cross-Machine Agent Talk (1 completed + 1 pending_approval on protected work-laptop)
	_ = s.db.UpsertTalkMessage(proto.TalkMessage{
		ID:        "demo-talk-01",
		Room:      "shader-lab",
		FromNode:  "studio-mac",
		FromAgent: "claude",
		ToNode:    "gpu-rig",
		ToAgent:   "pane-201",
		Content:   "Run release benchmark on RTX 4090 and summarize frame times into project memory.",
		Reply:     "Completed 240 frames via OptiX CUDA: 11.2 ms avg frame time, 14.2/24 GB peak VRAM, 68°C. Summary saved to project/shader-lab.",
		Status:    "done",
		Hops:      1,
		MaxHops:   6,
		CreatedAt: now.Add(-14 * time.Minute),
		UpdatedAt: now.Add(-12 * time.Minute),
	})
	_ = s.db.UpsertTalkMessage(proto.TalkMessage{
		ID:        "demo-talk-02",
		Room:      "ops",
		FromNode:  "studio-mac",
		FromAgent: "claude",
		ToNode:    "work-laptop",
		ToAgent:   "pane-301",
		Content:   "Read latest api-gateway p99 latency summary before cutting v1.4 release.",
		Status:    "pending_approval",
		Hops:      1,
		MaxHops:   6,
		CreatedAt: now.Add(-2 * time.Minute),
		UpdatedAt: now.Add(-2 * time.Minute),
	})

	// Seed 7 days of simulated multi-node LLM token usage for demo mode
	var macBuckets, gpuBuckets []proto.TokenBucket
	for d := 6; d >= 0; d-- {
		day := now.AddDate(0, 0, -d).Format("2006-01-02")
		scale := int64(7 - d)
		macBuckets = append(macBuckets,
			proto.TokenBucket{Date: day, Agent: "claude", Model: "claude-opus-4", InputTokens: 42000 * scale, CacheRead: 1850000 * scale, CacheWrite: 95000 * scale, OutputTokens: 28000 * scale, Requests: 34 * scale},
			proto.TokenBucket{Date: day, Agent: "agy", Model: "gemini-2.5-pro", InputTokens: 31000 * scale, CacheRead: 1200000 * scale, CacheWrite: 0, OutputTokens: 19500 * scale, Requests: 22 * scale},
		)
		gpuBuckets = append(gpuBuckets,
			proto.TokenBucket{Date: day, Agent: "codex", Model: "gpt-5-codex", InputTokens: 54000 * scale, CacheRead: 980000 * scale, CacheWrite: 0, OutputTokens: 31000 * scale, Requests: 26 * scale},
		)
	}
	_ = s.db.ReplaceNodeTokenUsage("studio-mac", macBuckets)
	_ = s.db.ReplaceNodeTokenUsage("gpu-rig", gpuBuckets)

	go s.demoTickerLoop()
}

func (s *Server) demoTickerLoop() {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.demo.stopCh:
			return
		case <-ticker.C:
			s.demo.mu.Lock()
			s.demo.step++
			t := float64(s.demo.step) * 0.45
			s.demo.mu.Unlock()

			now := time.Now().UTC()
			s.mu.Lock()
			for name, st := range s.nodes {
				if st.Metrics == nil {
					continue
				}
				m := *st.Metrics
				m.Timestamp = now.Unix()
				m.UptimeSec += 3
				switch name {
				case "studio-mac":
					m.CPUPercent = clampDemo(24+7*math.Sin(t), 8, 65)
					m.NetRxKBps = clampDemo(1350+420*math.Sin(t*1.3), 120, 4800)
					m.NetTxKBps = clampDemo(640+190*math.Cos(t*1.1), 80, 2200)
				case "gpu-rig":
					m.CPUPercent = clampDemo(46+9*math.Cos(t*0.9), 18, 85)
					m.NetRxKBps = clampDemo(3600+950*math.Sin(t*0.8), 400, 9500)
					if len(m.GPUs) > 0 {
						g := m.GPUs[0]
						g.UtilPercent = clampDemo(84+9*math.Sin(t*0.7), 55, 98)
						g.TempC = clampDemo(68+3*math.Sin(t*0.5), 61, 76)
						g.PowerW = clampDemo(310+22*math.Sin(t*0.7), 240, 360)
						m.GPUs = []proto.GPUInfo{g}
					}
				case "work-laptop":
					m.CPUPercent = clampDemo(15+5*math.Sin(t*1.2), 5, 42)
					m.NetRxKBps = clampDemo(210+80*math.Cos(t), 40, 900)
				}
				st.Metrics = &m
				st.LastSeen = now
			}
			s.mu.Unlock()
			s.broadcastSSE("fleet")
		}
	}
}

func (s *Server) handleDemoRPC(nodeName, method string, payload any) (json.RawMessage, error) {
	rawIn, _ := json.Marshal(payload)
	s.demo.mu.Lock()
	defer s.demo.mu.Unlock()

	switch method {
	case "agent.read":
		var req proto.AgentReadReq
		_ = json.Unmarshal(rawIn, &req)
		key := nodeName + ":" + req.Target
		out, ok := s.demo.panes[key]
		if !ok {
			out = fmt.Sprintf("\x1b[36m[demo]\x1b[0m Connected to %s/%s\r\n❯ ", nodeName, req.Target)
		}
		b, _ := json.Marshal(proto.AgentReadResp{Output: out})
		return b, nil

	case "agent.prompt":
		var req proto.AgentPromptReq
		_ = json.Unmarshal(rawIn, &req)
		key := nodeName + ":" + req.Target
		reply := fmt.Sprintf("Demo reply from %s/%s: acknowledged %q", nodeName, req.Target, strings.TrimSpace(req.Text))
		s.demo.panes[key] = s.demo.panes[key] +
			fmt.Sprintf("\r\n\x1b[38;2;96;165;250m❯ %s\x1b[0m\r\n\x1b[38;2;52;211;153m✓\x1b[0m %s\r\n\x1b[38;2;52;211;153m❯\x1b[0m ", strings.TrimSpace(req.Text), reply)
		b, _ := json.Marshal(proto.AgentPromptResp{OK: true, Output: reply})
		return b, nil

	case "agent.send_keys":
		b, _ := json.Marshal(map[string]bool{"ok": true})
		return b, nil

	case "agent.upload_image":
		var req proto.AgentUploadReq
		_ = json.Unmarshal(rawIn, &req)
		rawBytes, _ := base64.StdEncoding.DecodeString(req.DataB64)
		fname := strings.TrimSpace(req.Filename)
		if fname == "" {
			fname = "image.png"
		}
		b, _ := json.Marshal(proto.AgentUploadResp{
			Path:     fmt.Sprintf("/tmp/topos-demo-uploads/%s-%s", nodeName, fname),
			Filename: fname,
			Size:     int64(len(rawBytes)),
		})
		return b, nil

	case "agent.create":
		var req proto.AgentCreateReq
		_ = json.Unmarshal(rawIn, &req)
		lbl := strings.TrimSpace(req.Label)
		if lbl == "" {
			lbl = "workspace"
		}
		agKind := strings.TrimSpace(req.Agent)
		if agKind == "" {
			agKind = "shell"
		}
		paneID := fmt.Sprintf("pane-%d", 400+len(s.demo.panes))
		s.demo.panes[nodeName+":"+paneID] = fmt.Sprintf("\x1b[38;2;52;211;153m✓\x1b[0m Started demo %s session %q in %s\r\n\x1b[38;2;52;211;153m❯\x1b[0m ", agKind, lbl, req.Cwd)
		s.mu.Lock()
		if st, ok := s.nodes[nodeName]; ok {
			st.Agents = append(st.Agents, proto.AgentInfo{
				NodeName:       nodeName,
				Agent:          agKind,
				Status:         "idle",
				PaneID:         paneID,
				WorkspaceID:    "ws-" + paneID,
				WorkspaceLabel: lbl,
				WorkspaceNum:   len(st.Agents) + 1,
				Cwd:            req.Cwd,
				Title:          "New " + agKind + " session",
			})
		}
		s.mu.Unlock()
		s.broadcastSSE("fleet")
		b, _ := json.Marshal(proto.AgentCreateResp{PaneID: paneID, WorkspaceID: "ws-" + paneID, Backend: "herdr"})
		return b, nil

	case "node.top_procs":
		resp := proto.TopProcsResp{
			TopCPU: []proto.ProcessInfo{
				{PID: 4120, Name: "claude", CPUPercent: 18.4, MemMB: 842},
				{PID: 2890, Name: "gopls", CPUPercent: 11.2, MemMB: 1240},
				{PID: 1904, Name: "node", CPUPercent: 7.5, MemMB: 620},
			},
			TopMem: []proto.ProcessInfo{
				{PID: 2890, Name: "gopls", CPUPercent: 11.2, MemMB: 1240},
				{PID: 4120, Name: "claude", CPUPercent: 18.4, MemMB: 842},
				{PID: 1904, Name: "node", CPUPercent: 7.5, MemMB: 620},
			},
		}
		if nodeName == "gpu-rig" {
			resp.TopGPU = []proto.ProcessInfo{
				{PID: 8821, Name: "blender.exe", GPUMemMB: 11420},
				{PID: 9104, Name: "python.exe", GPUMemMB: 2840},
			}
		}
		b, _ := json.Marshal(resp)
		return b, nil

	case "node.token_usage":
		rows, _ := s.db.QueryTokenUsage("")
		var mine []proto.TokenBucket
		for _, r := range rows {
			if r.NodeName == nodeName {
				mine = append(mine, r)
			}
		}
		b, _ := json.Marshal(proto.TokenUsageReport{
			NodeName:  nodeName,
			UpdatedAt: time.Now().Unix(),
			Buckets:   mine,
		})
		return b, nil

	case "net.ports":
		b, _ := json.Marshal(proto.PortListResp{
			Ports: []proto.ListeningPort{
				{Port: 5173, PID: 4120, Process: "vite", Addr: "127.0.0.1"},
				{Port: 3000, PID: 5210, Process: "node", Addr: "127.0.0.1"},
			},
		})
		return b, nil

	case "net.wol":
		b, _ := json.Marshal(map[string]bool{"ok": true})
		return b, nil

	case "clip.read":
		b, _ := json.Marshal(proto.ClipboardResp{Text: "demo clipboard from " + nodeName})
		return b, nil

	case "clip.write":
		b, _ := json.Marshal(map[string]bool{"ok": true})
		return b, nil

	case "fs.save_file":
		var req proto.FileSaveReq
		_ = json.Unmarshal(rawIn, &req)
		data, _ := base64.StdEncoding.DecodeString(req.DataB64)
		b, _ := json.Marshal(proto.FileSaveResp{
			Path:     "/workspace/.topos/inbox/" + req.Filename,
			Filename: req.Filename,
			Size:     int64(len(data)),
		})
		return b, nil

	case "net.http_proxy":
		var req proto.HTTPProxyReq
		_ = json.Unmarshal(rawIn, &req)
		html := demoArtifactHTML
		if req.Path == "/hello.js" {
			b, _ := json.Marshal(proto.HTTPProxyResp{
				Status:  200,
				Headers: map[string]string{"Content-Type": "application/javascript"},
				BodyB64: base64.StdEncoding.EncodeToString([]byte(`import "/src/mod.js"; console.log("ok");`)),
			})
			return b, nil
		}
		b, _ := json.Marshal(proto.HTTPProxyResp{
			Status:  200,
			Headers: map[string]string{"Content-Type": "text/html; charset=utf-8"},
			BodyB64: base64.StdEncoding.EncodeToString([]byte(html)),
		})
		return b, nil

	case "fs.agent_artifacts":
		var req proto.AgentArtifactsReq
		_ = json.Unmarshal(rawIn, &req)
		now := time.Now().Unix()
		baseDir := "/workspace/demo-artifacts/" + req.PaneID
		entries := []proto.FileEntry{
			{Name: "render-preview.svg", Path: baseDir + "/render-preview.svg", RelPath: "scratch/render-preview.svg", Size: int64(len(demoArtifactSVG)), ModTime: now - 45, Kind: "image", Mime: "image/svg+xml", Source: "scratch"},
			{Name: "benchmark-report.md", Path: baseDir + "/benchmark-report.md", RelPath: "benchmark-report.md", Size: int64(len(demoArtifactMD)), ModTime: now - 180, Kind: "markdown", Mime: "text/markdown; charset=utf-8", Source: "brain"},
			{Name: "interactive-card.html", Path: baseDir + "/interactive-card.html", RelPath: "interactive-card.html", Size: int64(len(demoArtifactHTML)), ModTime: now - 420, Kind: "html", Mime: "text/html; charset=utf-8", Source: "session"},
		}
		if req.Filter == "media" {
			entries = entries[:1]
		}
		b, _ := json.Marshal(proto.AgentArtifactsResp{
			Agent:        req.Agent,
			SessionID:    req.SessionID,
			SessionDir:   baseDir,
			HomeDir:      "/workspace",
			UploadsDir:   "/workspace/.topos/uploads",
			DetectedDirs: []string{"/workspace/shader-lab"},
			Entries:      entries,
		})
		return b, nil

	case "fs.list":
		var req proto.FileListReq
		_ = json.Unmarshal(rawIn, &req)
		now := time.Now().Unix()
		baseDir := "/workspace/demo-artifacts"
		if req.Dir != "" {
			baseDir = req.Dir
		}
		entries := []proto.FileEntry{
			{Name: "render-preview.svg", Path: baseDir + "/render-preview.svg", RelPath: "render-preview.svg", Size: int64(len(demoArtifactSVG)), ModTime: now - 45, Kind: "image", Mime: "image/svg+xml"},
			{Name: "benchmark-report.md", Path: baseDir + "/benchmark-report.md", RelPath: "benchmark-report.md", Size: int64(len(demoArtifactMD)), ModTime: now - 180, Kind: "markdown", Mime: "text/markdown; charset=utf-8"},
			{Name: "interactive-card.html", Path: baseDir + "/interactive-card.html", RelPath: "interactive-card.html", Size: int64(len(demoArtifactHTML)), ModTime: now - 420, Kind: "html", Mime: "text/html; charset=utf-8"},
		}
		if req.Filter == "media" {
			entries = entries[:1]
		}
		b, _ := json.Marshal(proto.FileListResp{
			Dir:        baseDir,
			HomeDir:    "/workspace",
			UploadsDir: "/workspace/.topos/uploads",
			Mode:       "recent",
			Entries:    entries,
		})
		return b, nil

	case "fs.read":
		var req proto.FileReadReq
		_ = json.Unmarshal(rawIn, &req)
		var content []byte
		var mimeType, kind, name string
		switch {
		case strings.HasSuffix(req.Path, ".svg"):
			content, mimeType, kind, name = []byte(demoArtifactSVG), "image/svg+xml", "image", "render-preview.svg"
		case strings.HasSuffix(req.Path, ".md"):
			content, mimeType, kind, name = []byte(demoArtifactMD), "text/markdown; charset=utf-8", "markdown", "benchmark-report.md"
		case strings.HasSuffix(req.Path, ".html"):
			content, mimeType, kind, name = []byte(demoArtifactHTML), "text/html; charset=utf-8", "html", "interactive-card.html"
		default:
			return nil, fmt.Errorf("demo artifact not found: %s", req.Path)
		}
		size := int64(len(content))
		resp := proto.FileReadResp{
			Path:    req.Path,
			Name:    name,
			Size:    size,
			ModTime: time.Now().Unix() - 60,
			Mime:    mimeType,
			Kind:    kind,
			Offset:  req.Offset,
		}
		if !req.MetaOnly && req.Offset < size {
			end := size
			if req.Length > 0 && req.Offset+req.Length < end {
				end = req.Offset + req.Length
			}
			resp.DataB64 = base64.StdEncoding.EncodeToString(content[req.Offset:end])
		}
		b, _ := json.Marshal(resp)
		return b, nil

	case "memory.list_local":
		var req struct {
			Q string `json:"q"`
		}
		_ = json.Unmarshal(rawIn, &req)
		q := strings.ToLower(strings.TrimSpace(req.Q))
		var out []proto.MemoryDoc
		for _, doc := range s.demo.localDocs[nodeName] {
			if q == "" || strings.Contains(strings.ToLower(doc.Title+"\n"+doc.Content), q) {
				out = append(out, doc)
			}
		}
		b, _ := json.Marshal(map[string]any{"docs": out})
		return b, nil

	case "memory.write_local":
		var doc proto.MemoryDoc
		_ = json.Unmarshal(rawIn, &doc)
		doc.Scope = "local"
		doc.NodeName = nodeName
		doc.UpdatedAt = time.Now().UTC()
		list := s.demo.localDocs[nodeName]
		updated := false
		for i := range list {
			if list[i].ID == doc.ID {
				list[i] = doc
				updated = true
				break
			}
		}
		if !updated {
			list = append([]proto.MemoryDoc{doc}, list...)
		}
		s.demo.localDocs[nodeName] = list
		b, _ := json.Marshal(map[string]any{"ok": true, "doc": doc})
		return b, nil

	case "memory.delete_local":
		var req struct {
			ID string `json:"id"`
		}
		_ = json.Unmarshal(rawIn, &req)
		list := s.demo.localDocs[nodeName]
		var kept []proto.MemoryDoc
		for _, doc := range list {
			if doc.ID != req.ID {
				kept = append(kept, doc)
			}
		}
		s.demo.localDocs[nodeName] = kept
		b, _ := json.Marshal(map[string]bool{"ok": true})
		return b, nil
	}

	return nil, fmt.Errorf("demo: unsupported rpc method %q", method)
}

func (s *Server) handleDemoTermWS(w http.ResponseWriter, r *http.Request, nodeName, target string) {
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer ws.Close()

	key := nodeName + ":" + target
	s.demo.mu.Lock()
	initial, ok := s.demo.panes[key]
	s.demo.mu.Unlock()
	if !ok {
		initial = fmt.Sprintf("\x1b[36m[demo PTY]\x1b[0m Attached to %s / %s\r\n❯ ", nodeName, target)
	}
	_ = ws.WriteJSON(map[string]string{
		"type": "out",
		"data": base64.StdEncoding.EncodeToString([]byte(initial)),
	})

	var lineBuf strings.Builder
	for {
		var in struct {
			Type string `json:"type"`
			Data string `json:"data"`
		}
		if err := ws.ReadJSON(&in); err != nil {
			return
		}
		if in.Type != "in" || in.Data == "" {
			continue
		}
		var out string
		for _, ch := range in.Data {
			switch ch {
			case '\r', '\n':
				cmd := strings.TrimSpace(lineBuf.String())
				lineBuf.Reset()
				if cmd == "" {
					out += "\r\n\x1b[38;2;52;211;153m❯\x1b[0m "
				} else {
					out += fmt.Sprintf("\r\n\x1b[38;2;52;211;153m✓\x1b[0m [demo] executed %q on %s/%s\r\n\x1b[38;2;52;211;153m❯\x1b[0m ", cmd, nodeName, target)
				}
			case 0x7f, '\b':
				if lineBuf.Len() > 0 {
					cur := lineBuf.String()
					lineBuf.Reset()
					lineBuf.WriteString(cur[:len(cur)-1])
					out += "\b \b"
				}
			case 0x03:
				lineBuf.Reset()
				out += "^C\r\n\x1b[38;2;52;211;153m❯\x1b[0m "
			default:
				if ch >= 32 {
					lineBuf.WriteRune(ch)
					out += string(ch)
				}
			}
		}
		if out != "" {
			_ = ws.WriteJSON(map[string]string{
				"type": "out",
				"data": base64.StdEncoding.EncodeToString([]byte(out)),
			})
		}
	}
}

func clampDemo(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return math.Round(v*10) / 10
}

const demoArtifactSVG = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 640 360">
  <defs>
    <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
      <stop offset="0%" stop-color="#0f172a"/>
      <stop offset="100%" stop-color="#1e1b4b"/>
    </linearGradient>
    <linearGradient id="glow" x1="0" y1="0" x2="1" y2="0">
      <stop offset="0%" stop-color="#60a5fa"/>
      <stop offset="100%" stop-color="#34d399"/>
    </linearGradient>
  </defs>
  <rect width="640" height="360" rx="20" fill="url(#bg)"/>
  <circle cx="520" cy="90" r="110" fill="#60a5fa" opacity="0.12"/>
  <circle cx="140" cy="280" r="130" fill="#34d399" opacity="0.10"/>
  <text x="48" y="88" fill="#e2e8f0" font-family="system-ui,sans-serif" font-size="28" font-weight="700">Topos Render Output</text>
  <text x="48" y="122" fill="#94a3b8" font-family="monospace" font-size="15">OptiX 4K Pass · 11.2 ms avg · 68°C · 14.2 GB VRAM</text>
  <rect x="48" y="162" width="544" height="14" rx="7" fill="#1e293b"/>
  <rect x="48" y="162" width="468" height="14" rx="7" fill="url(#glow)"/>
  <rect x="48" y="210" width="166" height="96" rx="14" fill="#111827" stroke="#334155"/>
  <text x="68" y="246" fill="#60a5fa" font-family="monospace" font-size="24" font-weight="700">89 FPS</text>
  <text x="68" y="276" fill="#94a3b8" font-family="system-ui,sans-serif" font-size="13">Realtime viewport</text>
  <rect x="236" y="210" width="166" height="96" rx="14" fill="#111827" stroke="#334155"/>
  <text x="256" y="246" fill="#34d399" font-family="monospace" font-size="24" font-weight="700">0 Drops</text>
  <text x="256" y="276" fill="#94a3b8" font-family="system-ui,sans-serif" font-size="13">240 frames baked</text>
  <rect x="424" y="210" width="168" height="96" rx="14" fill="#111827" stroke="#334155"/>
  <text x="444" y="246" fill="#fbbf24" font-family="monospace" font-size="24" font-weight="700">14.2 GB</text>
  <text x="444" y="276" fill="#94a3b8" font-family="system-ui,sans-serif" font-size="13">Peak GPU memory</text>
</svg>`

const demoArtifactMD = `# GPU Render Benchmark Report

Generated automatically on **gpu-rig** after the latest WGSL shader pass.

## Summary
- **Frames Rendered:** 240 (3840x2160)
- **Average Frame Time:** ` + "`11.2 ms`" + ` (89.3 FPS)
- **Peak VRAM:** ` + "`14.2 GB / 24.0 GB`" + `
- **Thermal Peak:** ` + "`68°C`" + `

## Next Steps
1. Verify specular roughness on mobile viewport.
2. Merge ` + "`feat/optix-bake`" + ` after visual sign-off.
`

const demoArtifactHTML = `<!doctype html>
<html><head><meta charset="utf-8"><style>
body{margin:0;min-height:100vh;display:flex;align-items:center;justify-content:center;background:#0b1020;color:#e5eefc;font-family:system-ui,sans-serif}
.card{padding:28px 32px;border-radius:18px;background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);text-align:center}
button{margin-top:14px;padding:8px 16px;border-radius:10px;border:0;background:#60a5fa;color:#08101c;font-weight:700;cursor:pointer}
</style></head><body><div class="card"><h2>Interactive HTML Artifact</h2><p id="c">Clicks: 0</p><button onclick="document.getElementById('c').textContent='Clicks: '+(++window._n)">Tap me</button></div><script>window._n=0;</script></body></html>`
