package station

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/shirou/gopsutil/v4/process"
)

const maxProxyResponseBytes = 16 << 20 // 16 MiB per proxied HTTP response

var ignoredPortProcs = map[string]bool{
	"topos":        true,
	"toposd":       true,
	"easytier-cor": true,
	"easytier-core": true,
	"rustdesk":     true,
	"controlcente": true,
	"rapportd":     true,
	"airplayxpche": true,
	"sharingd":     true,
	"systemd-reso": true,
	"sshd":         true,
	"svchost":      true,
	"system":       true,
	"lsass":        true,
	"services":     true,
	"wininit":      true,
	"spoolsv":      true,
	"postgres":     true,
	"mysqld":       true,
	"redis-server": true,
}

func isDevFriendlyPort(port int, proc string) bool {
	if port < 1024 || port > 65535 {
		return false
	}
	if port == 9400 || port == 5000 && strings.EqualFold(proc, "ControlCenter") {
		return false
	}
	low := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(proc), ".exe"))
	if ignoredPortProcs[low] {
		return false
	}
	return true
}

func discoverListeningPorts(ctx context.Context) proto.PortListResp {
	tctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var list []proto.ListeningPort
	if runtime.GOOS == "windows" {
		if out, err := exec.CommandContext(tctx, "netstat", "-ano", "-p", "tcp").Output(); err == nil {
			list = parseNetstatPorts(string(out))
			// Enrich process names via gopsutil
			for i := range list {
				if list[i].PID > 0 {
					if p, err := process.NewProcessWithContext(tctx, list[i].PID); err == nil {
						if name, err := p.NameWithContext(tctx); err == nil {
							list[i].Process = name
						}
					}
				}
			}
		}
	} else {
		if out, err := exec.CommandContext(tctx, "lsof", "-nP", "-iTCP", "-sTCP:LISTEN").Output(); err == nil {
			list = parseLsofPorts(string(out))
		} else if out, err := exec.CommandContext(tctx, "ss", "-tlnp").Output(); err == nil {
			list = parseSSPorts(string(out))
		}
	}

	// Filter & deduplicate by port, preferring well-known dev ports first
	byPort := make(map[int]proto.ListeningPort)
	for _, p := range list {
		if !isDevFriendlyPort(p.Port, p.Process) {
			continue
		}
		if existing, ok := byPort[p.Port]; !ok || (existing.Process == "" && p.Process != "") {
			byPort[p.Port] = p
		}
	}

	res := make([]proto.ListeningPort, 0, len(byPort))
	for _, p := range byPort {
		res = append(res, p)
	}
	sort.Slice(res, func(i, j int) bool {
		ri, rj := devPortRank(res[i].Port, res[i].Process), devPortRank(res[j].Port, res[j].Process)
		if ri != rj {
			return ri < rj
		}
		return res[i].Port < res[j].Port
	})
	return proto.PortListResp{Ports: res}
}

func devPortRank(port int, proc string) int {
	switch port {
	case 3000, 3001, 4173, 4321, 5173, 5174, 5175, 8000, 8080, 8081, 8888, 9000:
		return 0
	}
	low := strings.ToLower(proc)
	for _, kw := range []string{"node", "vite", "next", "bun", "deno", "python", "uvicorn", "flask", "go", "cargo", "ruby", "php", "nginx", "caddy"} {
		if strings.Contains(low, kw) {
			return 1
		}
	}
	return 2
}

func parseLsofPorts(raw string) []proto.ListeningPort {
	var out []proto.ListeningPort
	for idx, line := range strings.Split(raw, "\n") {
		if idx == 0 {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		procName := fields[0]
		pid, _ := strconv.Atoi(fields[1])
		// Find address token like 127.0.0.1:5173 or *:3000 or [::1]:8080
		addrTok := ""
		for i := len(fields) - 1; i >= 7; i-- {
			if strings.Contains(fields[i], ":") {
				addrTok = fields[i]
				break
			}
		}
		if addrTok == "" {
			continue
		}
		colon := strings.LastIndexByte(addrTok, ':')
		if colon < 0 {
			continue
		}
		port, err := strconv.Atoi(addrTok[colon+1:])
		if err != nil || port <= 0 {
			continue
		}
		out = append(out, proto.ListeningPort{
			Port:    port,
			PID:     int32(pid),
			Process: procName,
			Addr:    addrTok[:colon],
		})
	}
	return out
}

func parseSSPorts(raw string) []proto.ListeningPort {
	var out []proto.ListeningPort
	for idx, line := range strings.Split(raw, "\n") {
		if idx == 0 {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		addrTok := fields[3]
		colon := strings.LastIndexByte(addrTok, ':')
		if colon < 0 {
			continue
		}
		port, err := strconv.Atoi(addrTok[colon+1:])
		if err != nil || port <= 0 {
			continue
		}
		procName := ""
		if i := strings.Index(line, `users:(("`); i >= 0 {
			rest := line[i+9:]
			if j := strings.IndexByte(rest, '"'); j > 0 {
				procName = rest[:j]
			}
		}
		out = append(out, proto.ListeningPort{
			Port:    port,
			Process: procName,
			Addr:    addrTok[:colon],
		})
	}
	return out
}

func parseNetstatPorts(raw string) []proto.ListeningPort {
	var out []proto.ListeningPort
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		if !strings.EqualFold(fields[0], "TCP") || !strings.EqualFold(fields[3], "LISTENING") {
			continue
		}
		addrTok := fields[1]
		colon := strings.LastIndexByte(addrTok, ':')
		if colon < 0 {
			continue
		}
		port, err := strconv.Atoi(addrTok[colon+1:])
		if err != nil || port <= 0 {
			continue
		}
		pid, _ := strconv.Atoi(fields[4])
		out = append(out, proto.ListeningPort{
			Port: port,
			PID:  int32(pid),
			Addr: addrTok[:colon],
		})
	}
	return out
}

func proxyLocalHTTP(ctx context.Context, req proto.HTTPProxyReq) (proto.HTTPProxyResp, error) {
	if req.Port < 1 || req.Port > 65535 {
		return proto.HTTPProxyResp{}, fmt.Errorf("invalid port: %d", req.Port)
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	p := req.Path
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	targetURL := fmt.Sprintf("http://127.0.0.1:%d%s", req.Port, p)
	if req.Query != "" {
		targetURL += "?" + req.Query
	}

	var bodyReader io.Reader
	if req.BodyB64 != "" {
		rawBody, err := base64.StdEncoding.DecodeString(req.BodyB64)
		if err != nil {
			return proto.HTTPProxyResp{}, fmt.Errorf("invalid body_b64: %w", err)
		}
		bodyReader = bytes.NewReader(rawBody)
	}

	tctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(tctx, method, targetURL, bodyReader)
	if err != nil {
		return proto.HTTPProxyResp{}, err
	}
	for k, v := range req.Headers {
		lk := strings.ToLower(k)
		if lk == "host" || lk == "accept-encoding" || lk == "connection" || lk == "cookie" || lk == "authorization" {
			continue
		}
		httpReq.Header.Set(k, v)
	}
	// Request uncompressed body so Hub can safely rewrite root-relative HTML/JS paths
	httpReq.Header.Set("Accept-Encoding", "identity")
	httpReq.Host = fmt.Sprintf("localhost:%d", req.Port)

	client := &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return proto.HTTPProxyResp{}, fmt.Errorf("local port %d unreachable: %w", req.Port, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxProxyResponseBytes+1))
	if err != nil {
		return proto.HTTPProxyResp{}, err
	}
	if len(body) > maxProxyResponseBytes {
		return proto.HTTPProxyResp{}, fmt.Errorf("response from port %d exceeds 16 MB proxy limit", req.Port)
	}

	outHeaders := make(map[string]string)
	for k, vals := range resp.Header {
		if len(vals) == 0 {
			continue
		}
		lk := strings.ToLower(k)
		if lk == "connection" || lk == "transfer-encoding" || lk == "content-length" || lk == "content-encoding" || lk == "set-cookie" || lk == "content-security-policy" {
			continue
		}
		outHeaders[k] = vals[0]
	}

	return proto.HTTPProxyResp{
		Status:  resp.StatusCode,
		Headers: outHeaders,
		BodyB64: base64.StdEncoding.EncodeToString(body),
	}, nil
}
