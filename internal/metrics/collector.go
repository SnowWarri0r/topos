package metrics

import (
	"context"
	"encoding/json"
	"math"
	stdnet "net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

type Collector struct {
	mu           sync.Mutex
	prevNetRx    uint64
	prevNetTx    uint64
	prevNetTime  time.Time
	hasNvidiaSMI *bool
	etCLIPath    string
	etChecked    bool
}

func NewCollector() *Collector {
	return &Collector{}
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func (c *Collector) Collect(ctx context.Context) proto.HardwareMetrics {
	now := time.Now()
	m := proto.HardwareMetrics{
		Timestamp: now.Unix(),
		CPUCores:  runtime.NumCPU(),
	}

	if pcts, err := cpu.PercentWithContext(ctx, 200*time.Millisecond, false); err == nil && len(pcts) > 0 {
		m.CPUPercent = round1(pcts[0])
	}

	if avg, err := load.AvgWithContext(ctx); err == nil && avg != nil {
		m.Load1 = round2(avg.Load1)
	}

	if vm, err := mem.VirtualMemoryWithContext(ctx); err == nil && vm != nil {
		m.MemTotalGB = round2(float64(vm.Total) / (1024 * 1024 * 1024))
		m.MemUsedGB = round2(float64(vm.Used) / (1024 * 1024 * 1024))
		m.MemPercent = round1(vm.UsedPercent)
	}

	if sw, err := mem.SwapMemoryWithContext(ctx); err == nil && sw != nil && sw.Total > 0 {
		m.SwapPercent = round1(sw.UsedPercent)
	}

	m.Disk, m.Disks = collectDisks(ctx)

	if ioStats, err := net.IOCountersWithContext(ctx, false); err == nil && len(ioStats) > 0 {
		rx := ioStats[0].BytesRecv
		tx := ioStats[0].BytesSent
		c.mu.Lock()
		if !c.prevNetTime.IsZero() {
			dt := now.Sub(c.prevNetTime).Seconds()
			if dt > 0.2 && rx >= c.prevNetRx && tx >= c.prevNetTx {
				m.NetRxKBps = round1(float64(rx-c.prevNetRx) / 1024.0 / dt)
				m.NetTxKBps = round1(float64(tx-c.prevNetTx) / 1024.0 / dt)
			}
		}
		c.prevNetRx = rx
		c.prevNetTx = tx
		c.prevNetTime = now
		c.mu.Unlock()
	}

	if up, err := host.UptimeWithContext(ctx); err == nil {
		m.UptimeSec = up
	}

	if gpus := c.collectNvidiaGPU(ctx); len(gpus) > 0 {
		m.GPUs = gpus
	}

	m.Battery, m.ThermalState = collectPlatformExtras(ctx)
	m.EasyTierPeers = c.collectEasyTierPeers(ctx)

	return m
}

func collectDisks(ctx context.Context) (proto.DiskInfo, []proto.DiskInfo) {
	primaryMount := "/"
	if runtime.GOOS == "windows" {
		primaryMount = "C:\\"
	} else if runtime.GOOS == "darwin" {
		if _, err := os.Stat("/System/Volumes/Data"); err == nil {
			primaryMount = "/System/Volumes/Data"
		}
	}

	var primary proto.DiskInfo
	if du, err := disk.UsageWithContext(ctx, primaryMount); err == nil && du != nil && du.Total > 0 {
		primary = proto.DiskInfo{
			Mount:       cleanMountLabel(primaryMount, runtime.GOOS),
			TotalGB:     round1(float64(du.Total) / (1024 * 1024 * 1024)),
			FreeGB:      round1(float64(du.Free) / (1024 * 1024 * 1024)),
			UsedPercent: round1(du.UsedPercent),
		}
	}

	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil || len(parts) == 0 {
		if primary.TotalGB > 0 {
			return primary, []proto.DiskInfo{primary}
		}
		return primary, nil
	}

	seen := make(map[string]bool)
	var list []proto.DiskInfo
	for _, p := range parts {
		mp := strings.TrimSpace(p.Mountpoint)
		if mp == "" || shouldSkipPartition(mp, p.Fstype, runtime.GOOS) {
			continue
		}
		label := cleanMountLabel(mp, runtime.GOOS)
		if seen[label] {
			continue
		}
		du, err := disk.UsageWithContext(ctx, mp)
		if err != nil || du == nil || du.Total == 0 {
			continue
		}
		seen[label] = true
		info := proto.DiskInfo{
			Mount:       label,
			TotalGB:     round1(float64(du.Total) / (1024 * 1024 * 1024)),
			FreeGB:      round1(float64(du.Free) / (1024 * 1024 * 1024)),
			UsedPercent: round1(du.UsedPercent),
		}
		list = append(list, info)
	}

	sort.Slice(list, func(i, j int) bool {
		return list[i].Mount < list[j].Mount
	})
	if primary.TotalGB == 0 && len(list) > 0 {
		primary = list[0]
	}
	return primary, list
}

func cleanMountLabel(mp, goos string) string {
	if goos == "windows" {
		return strings.TrimRight(mp, `\/`)
	}
	if goos == "darwin" && mp == "/System/Volumes/Data" {
		return "/"
	}
	return mp
}

func shouldSkipPartition(mp, fstype, goos string) bool {
	if goos == "windows" {
		return false
	}
	fs := strings.ToLower(fstype)
	switch fs {
	case "tmpfs", "devtmpfs", "devfs", "squashfs", "overlay", "autofs", "proc", "sysfs", "cgroup", "cgroup2", "efivarfs":
		return true
	}
	if goos == "darwin" {
		if mp == "/System/Volumes/Data" {
			return false
		}
		if strings.HasPrefix(mp, "/System/Volumes/") || strings.HasPrefix(mp, "/dev") {
			return true
		}
		// Avoid duplicating root when /System/Volumes/Data represents the main APFS data volume
		if mp == "/" {
			if _, err := os.Stat("/System/Volumes/Data"); err == nil {
				return true
			}
		}
		return false
	}
	for _, pref := range []string{"/proc", "/sys", "/dev", "/run", "/snap", "/boot"} {
		if mp == pref || strings.HasPrefix(mp, pref+"/") {
			return true
		}
	}
	return false
}

func (c *Collector) collectNvidiaGPU(ctx context.Context) []proto.GPUInfo {
	c.mu.Lock()
	if c.hasNvidiaSMI != nil && !*c.hasNvidiaSMI {
		c.mu.Unlock()
		return nil
	}
	c.mu.Unlock()

	bin, err := exec.LookPath("nvidia-smi")
	if err != nil {
		f := false
		c.mu.Lock()
		c.hasNvidiaSMI = &f
		c.mu.Unlock()
		return nil
	}

	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(tctx, bin,
		"--query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu,power.draw",
		"--format=csv,noheader,nounits",
	)
	out, err := cmd.Output()
	if err != nil {
		return nil
	}

	var res []proto.GPUInfo
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 6 {
			continue
		}
		parseF := func(s string) float64 {
			v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
			return round1(v)
		}
		res = append(res, proto.GPUInfo{
			Name:        strings.TrimSpace(parts[0]),
			UtilPercent: parseF(parts[1]),
			MemUsedMB:   parseF(parts[2]),
			MemTotalMB:  parseF(parts[3]),
			TempC:       parseF(parts[4]),
			PowerW:      parseF(parts[5]),
		})
	}
	return res
}

func (c *Collector) findEasyTierCLI() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.etChecked {
		return c.etCLIPath
	}
	c.etChecked = true
	if p, err := exec.LookPath("easytier-cli"); err == nil {
		c.etCLIPath = p
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".local", "bin", "easytier-cli"),
		"/opt/homebrew/bin/easytier-cli",
		"/usr/local/bin/easytier-cli",
		`C:\Program Files\EasyTier\easytier-cli.exe`,
		filepath.Join(home, "easytier", "easytier-cli.exe"),
	}
	for _, cand := range candidates {
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			c.etCLIPath = cand
			return cand
		}
	}
	return ""
}

func (c *Collector) collectEasyTierPeers(ctx context.Context) []proto.EasyTierPeer {
	bin := c.findEasyTierCLI()
	if bin == "" {
		return nil
	}
	tctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, bin, "-o", "json", "peer").Output()
	if err != nil {
		return nil
	}
	var raw []struct {
		IPv4        string `json:"ipv4"`
		Hostname    string `json:"hostname"`
		Cost        string `json:"cost"`
		LatMS       string `json:"lat_ms"`
		LossRate    string `json:"loss_rate"`
		TunnelProto string `json:"tunnel_proto"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return nil
	}
	var peers []proto.EasyTierPeer
	for _, r := range raw {
		if r.Cost == "Local" {
			continue
		}
		lat, _ := strconv.ParseFloat(strings.TrimSpace(r.LatMS), 64)
		peers = append(peers, proto.EasyTierPeer{
			Hostname: r.Hostname,
			IPv4:     r.IPv4,
			Cost:     r.Cost,
			LatMS:    round1(lat),
			LossRate: r.LossRate,
			Tunnel:   r.TunnelProto,
		})
	}
	return peers
}

func DetectEasyTierIP() string {
	return DetectMeshIP("")
}

// DetectMeshIP finds the local IPv4 address belonging to the private mesh.
// Priority: TOPOS_MESH_PREFIX env var -> interface matching Hub's /24 or /16 -> tunnel interface fallback.
func DetectMeshIP(hubWSURL string) string {
	prefix := strings.TrimSpace(os.Getenv("TOPOS_MESH_PREFIX"))
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	if prefix != "" {
		for _, iface := range ifaces {
			for _, addr := range iface.Addrs {
				ip := strings.Split(addr.Addr, "/")[0]
				if strings.HasPrefix(ip, prefix) {
					return ip
				}
			}
		}
	}
	// Match against Hub's IPv4 subnet (/24 first, then /16) so multi-utun macOS and Windows Wintun resolve accurately
	if hubWSURL != "" {
		if u, err := url.Parse(hubWSURL); err == nil {
			host := u.Hostname()
			if hubIP := stdnet.ParseIP(host).To4(); hubIP != nil && !hubIP.IsLoopback() {
				p24 := strings.Join(strings.Split(hubIP.String(), ".")[:3], ".") + "."
				p16 := strings.Join(strings.Split(hubIP.String(), ".")[:2], ".") + "."
				var match16 string
				for _, iface := range ifaces {
					for _, addr := range iface.Addrs {
						ip := strings.Split(addr.Addr, "/")[0]
						if strings.HasPrefix(ip, p24) {
							return ip
						}
						if match16 == "" && strings.HasPrefix(ip, p16) {
							match16 = ip
						}
					}
				}
				if match16 != "" {
					return match16
				}
			}
		}
	}
	// Fallback: detect IPv4 on common virtual mesh tunnel interfaces (utun / tun / wg / tailscale / easytier)
	for _, iface := range ifaces {
		name := strings.ToLower(iface.Name)
		if !(strings.HasPrefix(name, "utun") || strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "wg") || strings.Contains(name, "easytier") || strings.Contains(name, "tailscale")) {
			continue
		}
		for _, addr := range iface.Addrs {
			ip := strings.Split(addr.Addr, "/")[0]
			if strings.Contains(ip, ".") && !strings.HasPrefix(ip, "127.") && !strings.HasPrefix(ip, "198.18.") && !strings.HasPrefix(ip, "169.254.") {
				return ip
			}
		}
	}
	return ""
}
