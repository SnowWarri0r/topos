package metrics

import (
	"context"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/shirou/gopsutil/v4/process"
)

// CollectTopProcs gathers on-demand Top N processes by CPU, RAM, and NVIDIA GPU VRAM.
func CollectTopProcs(ctx context.Context, limit int) proto.TopProcsResp {
	if limit <= 0 || limit > 15 {
		limit = 5
	}
	tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	var all []proto.ProcessInfo
	if procs, err := process.ProcessesWithContext(tctx); err == nil {
		for _, p := range procs {
			name, err := p.NameWithContext(tctx)
			if err != nil || strings.TrimSpace(name) == "" {
				continue
			}
			cpuPct, _ := p.CPUPercentWithContext(tctx)
			memMB := 0.0
			if mi, err := p.MemoryInfoWithContext(tctx); err == nil && mi != nil {
				memMB = round1(float64(mi.RSS) / (1024 * 1024))
			}
			all = append(all, proto.ProcessInfo{
				PID:        p.Pid,
				Name:       name,
				CPUPercent: round1(cpuPct),
				MemMB:      memMB,
			})
		}
	}

	byCPU := append([]proto.ProcessInfo(nil), all...)
	sort.Slice(byCPU, func(i, j int) bool {
		if byCPU[i].CPUPercent != byCPU[j].CPUPercent {
			return byCPU[i].CPUPercent > byCPU[j].CPUPercent
		}
		return byCPU[i].MemMB > byCPU[j].MemMB
	})
	if len(byCPU) > limit {
		byCPU = byCPU[:limit]
	}

	byMem := append([]proto.ProcessInfo(nil), all...)
	sort.Slice(byMem, func(i, j int) bool {
		return byMem[i].MemMB > byMem[j].MemMB
	})
	if len(byMem) > limit {
		byMem = byMem[:limit]
	}

	byGPU := collectNvidiaGPUProcs(tctx, limit)
	return proto.TopProcsResp{
		TopCPU: byCPU,
		TopMem: byMem,
		TopGPU: byGPU,
	}
}

var nvTableLineRe = regexp.MustCompile(`^\|\s*\d+\s+\S+\s+\S+\s+(\d+)\s+\S+\s+(.+?)\s+(\d+)MiB\s*\|$`)

func collectNvidiaGPUProcs(ctx context.Context, limit int) []proto.ProcessInfo {
	bin, err := exec.LookPath("nvidia-smi")
	if err != nil {
		return nil
	}

	// 1. Try structured CSV first (Linux / TCC)
	if out, err := exec.CommandContext(ctx, bin,
		"--query-compute-apps=pid,process_name,used_memory",
		"--format=csv,noheader,nounits",
	).Output(); err == nil {
		list := parseNvidiaComputeCSV(string(out))
		if len(list) > 0 {
			if len(list) > limit {
				list = list[:limit]
			}
			return list
		}
	}

	// 2. Fallback to standard `nvidia-smi` table (reports exact MiB even on Windows WDDM)
	if out, err := exec.CommandContext(ctx, bin).Output(); err == nil {
		list := parseNvidiaSMITable(string(out))
		if len(list) > limit {
			list = list[:limit]
		}
		return list
	}
	return nil
}

func parseNvidiaComputeCSV(raw string) []proto.ProcessInfo {
	var res []proto.ProcessInfo
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		parts := strings.Split(line, ",")
		if len(parts) < 3 {
			continue
		}
		mem, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
		if err != nil || mem <= 0 {
			continue
		}
		pid, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		name := filepath.Base(strings.ReplaceAll(strings.TrimSpace(parts[1]), `\`, `/`))
		res = append(res, proto.ProcessInfo{
			PID:      int32(pid),
			Name:     name,
			GPUMemMB: round1(mem),
		})
	}
	sort.Slice(res, func(i, j int) bool { return res[i].GPUMemMB > res[j].GPUMemMB })
	return res
}

func parseNvidiaSMITable(raw string) []proto.ProcessInfo {
	var res []proto.ProcessInfo
	for _, line := range strings.Split(raw, "\n") {
		m := nvTableLineRe.FindStringSubmatch(strings.TrimSpace(line))
		if len(m) != 4 {
			continue
		}
		pid, _ := strconv.Atoi(m[1])
		mem, _ := strconv.ParseFloat(m[3], 64)
		if mem <= 0 {
			continue
		}
		name := filepath.Base(strings.ReplaceAll(strings.TrimSpace(m[2]), `\`, `/`))
		res = append(res, proto.ProcessInfo{
			PID:      int32(pid),
			Name:     name,
			GPUMemMB: round1(mem),
		})
	}
	sort.Slice(res, func(i, j int) bool { return res[i].GPUMemMB > res[j].GPUMemMB })
	return res
}
