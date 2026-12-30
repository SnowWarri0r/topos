package station

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

// detectPrimaryLANMAC finds the hardware MAC address of the primary non-virtual LAN interface
// so the Hub can automatically offer Wake-on-LAN when this station goes offline.
func detectPrimaryLANMAC() string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	fallback := ""
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if len(iface.HardwareAddr) != 6 {
			continue
		}
		low := strings.ToLower(iface.Name)
		if strings.Contains(low, "utun") || strings.Contains(low, "tun") || strings.Contains(low, "tap") ||
			strings.Contains(low, "bridge") || strings.Contains(low, "docker") || strings.Contains(low, "veth") ||
			strings.Contains(low, "awdl") || strings.Contains(low, "llw") || strings.Contains(low, "wintun") ||
			strings.Contains(low, "tailscale") || strings.Contains(low, "easytier") || strings.Contains(low, "virtual") ||
			strings.Contains(low, "wsl") || strings.Contains(low, "hyper-v") {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		hasPrivateV4 := false
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			v4 := ipNet.IP.To4()
			if v4 == nil || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
				continue
			}
			// Prefer standard home/office RFC1918 LAN addresses (192.168.x.x, 172.16-31.x.x, 10.x.x.x excluding common mesh 10.126.x.x)
			if v4[0] == 192 && v4[1] == 168 {
				return strings.ToUpper(iface.HardwareAddr.String())
			}
			if (v4[0] == 172 && v4[1] >= 16 && v4[1] <= 31) || (v4[0] == 10 && v4[1] != 126) {
				hasPrivateV4 = true
			}
		}
		if hasPrivateV4 && fallback == "" {
			fallback = strings.ToUpper(iface.HardwareAddr.String())
		}
	}
	return fallback
}

func buildWoLMagicPacket(macStr string) ([]byte, error) {
	macStr = strings.TrimSpace(macStr)
	macStr = strings.ReplaceAll(macStr, "-", ":")
	hw, err := net.ParseMAC(macStr)
	if err != nil || len(hw) != 6 {
		return nil, fmt.Errorf("invalid MAC address %q", macStr)
	}
	pkt := make([]byte, 102)
	for i := 0; i < 6; i++ {
		pkt[i] = 0xFF
	}
	for i := 0; i < 16; i++ {
		copy(pkt[6+i*6:], hw)
	}
	return pkt, nil
}

func sendWakeOnLAN(req proto.WoLReq) error {
	pkt, err := buildWoLMagicPacket(req.MAC)
	if err != nil {
		return err
	}
	targets := []string{}
	if b := strings.TrimSpace(req.Broadcast); b != "" {
		if !strings.Contains(b, ":") {
			b += ":9"
		}
		targets = append(targets, b)
	}
	targets = append(targets, "255.255.255.255:9")

	// Also broadcast to every active IPv4 subnet broadcast address on this LAN host
	if ifaces, err := net.Interfaces(); err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addrs, _ := iface.Addrs()
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				v4 := ipNet.IP.To4()
				if v4 == nil || len(ipNet.Mask) != 4 {
					continue
				}
				bcast := make(net.IP, 4)
				for i := 0; i < 4; i++ {
					bcast[i] = v4[i] | ^ipNet.Mask[i]
				}
				targets = append(targets, fmt.Sprintf("%s:9", bcast.String()))
			}
		}
	}

	sentAny := false
	seen := make(map[string]bool)
	var lastErr error
	for _, addr := range targets {
		if seen[addr] {
			continue
		}
		seen[addr] = true
		conn, err := net.DialTimeout("udp4", addr, 2*time.Second)
		if err != nil {
			lastErr = err
			continue
		}
		_, err = conn.Write(pkt)
		_ = conn.Close()
		if err != nil {
			lastErr = err
			continue
		}
		sentAny = true
	}
	if !sentAny && lastErr != nil {
		return lastErr
	}
	return nil
}

func writeSystemClipboard(ctx context.Context, text string) error {
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(tctx, "pbcopy")
		cmd.Stdin = strings.NewReader(text)
	case "windows":
		// Use PowerShell UTF-8 stdin -> Set-Clipboard so CJK & emojis never garble
		ps := `[Console]::InputEncoding = [System.Text.Encoding]::UTF8; $t = [Console]::In.ReadToEnd(); Set-Clipboard -Value $t`
		cmd = exec.CommandContext(tctx, "powershell", "-NoProfile", "-Command", ps)
		cmd.Stdin = strings.NewReader(text)
	default:
		if p, err := exec.LookPath("wl-copy"); err == nil {
			cmd = exec.CommandContext(tctx, p)
		} else if p, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.CommandContext(tctx, p, "-selection", "clipboard")
		} else if p, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.CommandContext(tctx, p, "--clipboard", "--input")
		} else {
			return fmt.Errorf("no clipboard utility (wl-copy/xclip/xsel) found on %s", runtime.GOOS)
		}
		cmd.Stdin = strings.NewReader(text)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("clipboard write failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func readSystemClipboard(ctx context.Context) (string, error) {
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.CommandContext(tctx, "pbpaste")
	case "windows":
		ps := `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8; Get-Clipboard -Raw`
		cmd = exec.CommandContext(tctx, "powershell", "-NoProfile", "-Command", ps)
	default:
		if p, err := exec.LookPath("wl-paste"); err == nil {
			cmd = exec.CommandContext(tctx, p, "--no-newline")
		} else if p, err := exec.LookPath("xclip"); err == nil {
			cmd = exec.CommandContext(tctx, p, "-selection", "clipboard", "-o")
		} else if p, err := exec.LookPath("xsel"); err == nil {
			cmd = exec.CommandContext(tctx, p, "--clipboard", "--output")
		} else {
			return "", fmt.Errorf("no clipboard utility (wl-paste/xclip/xsel) found on %s", runtime.GOOS)
		}
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("clipboard read failed: %w (%s)", err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func saveIncomingFile(req proto.FileSaveReq) (proto.FileSaveResp, error) {
	b64 := strings.TrimSpace(req.DataB64)
	if idx := strings.Index(b64, ","); idx >= 0 && strings.HasPrefix(b64[:idx], "data:") {
		b64 = b64[idx+1:]
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return proto.FileSaveResp{}, fmt.Errorf("invalid base64 payload: %w", err)
	}
	const maxTransferSize = 32 << 20
	if len(data) > maxTransferSize {
		return proto.FileSaveResp{}, fmt.Errorf("file exceeds 32 MB transfer limit")
	}

	destDir := strings.TrimSpace(req.DestDir)
	if destDir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			home = os.TempDir()
		}
		destDir = filepath.Join(home, ".topos", "inbox")
	} else {
		destDir, _ = expandUserPath(destDir)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return proto.FileSaveResp{}, err
	}

	// Sanitize filename to prevent directory traversal
	base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(req.Filename), `\`, "/"))
	if base == "" || base == "." || base == ".." || base == "/" {
		base = fmt.Sprintf("file-%s.bin", time.Now().Format("20060102-150405"))
	}
	fullPath := filepath.Join(destDir, base)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return proto.FileSaveResp{}, err
	}
	return proto.FileSaveResp{
		Path:     fullPath,
		Filename: base,
		Size:     int64(len(data)),
	}, nil
}

func isPrivateMeshIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return true
	}
	// CGNAT 100.64.0.0/10 (Tailscale / EasyTier / carrier-grade private mesh)
	if v4 := ip.To4(); v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127 {
		return true
	}
	return false
}

// pullIncomingFile streams a file peer-to-peer from another station's HMAC-signed
// /direct/file endpoint directly to disk without Base64 overhead or Hub relay traffic.
func pullIncomingFile(ctx context.Context, req proto.FilePullReq) (proto.FileSaveResp, error) {
	rawURL := strings.TrimSpace(req.URL)
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "http" || u.Path != "/direct/file" {
		return proto.FileSaveResp{}, fmt.Errorf("invalid direct pull URL")
	}
	ip := net.ParseIP(u.Hostname())
	if !isPrivateMeshIP(ip) {
		return proto.FileSaveResp{}, fmt.Errorf("direct pull target %q is not a private mesh IP", u.Hostname())
	}

	maxBytes := req.MaxBytes
	if maxBytes <= 0 || maxBytes > maxDirectFileSize {
		maxBytes = maxDirectFileSize
	}

	client := &http.Client{
		Transport: &http.Transport{
			DialContext: (&net.Dialer{
				Timeout:   4 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ResponseHeaderTimeout: 10 * time.Second,
			DisableCompression:    true,
		},
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return proto.FileSaveResp{}, err
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		return proto.FileSaveResp{}, fmt.Errorf("direct pull connect failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return proto.FileSaveResp{}, fmt.Errorf("source HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(errBody)))
	}
	if resp.ContentLength > maxBytes {
		return proto.FileSaveResp{}, fmt.Errorf("file exceeds %d byte direct transfer limit", maxBytes)
	}

	destDir := strings.TrimSpace(req.DestDir)
	if destDir == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			home = os.TempDir()
		}
		destDir = filepath.Join(home, ".topos", "inbox")
	} else {
		destDir, _ = expandUserPath(destDir)
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return proto.FileSaveResp{}, err
	}

	base := filepath.Base(strings.ReplaceAll(strings.TrimSpace(req.Filename), `\`, "/"))
	if base == "" || base == "." || base == ".." || base == "/" {
		base = fmt.Sprintf("file-%s.bin", time.Now().Format("20060102-150405"))
	}

	tmp, err := os.CreateTemp(destDir, ".pull-*.tmp")
	if err != nil {
		return proto.FileSaveResp{}, err
	}
	tmpPath := tmp.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	buf := make([]byte, 256<<10)
	written, err := io.CopyBuffer(tmp, io.LimitReader(resp.Body, maxBytes+1), buf)
	closeErr := tmp.Close()
	if err != nil {
		return proto.FileSaveResp{}, fmt.Errorf("direct pull stream failed: %w", err)
	}
	if closeErr != nil {
		return proto.FileSaveResp{}, closeErr
	}
	if written > maxBytes {
		return proto.FileSaveResp{}, fmt.Errorf("file exceeds %d byte direct transfer limit", maxBytes)
	}
	_ = os.Chmod(tmpPath, 0o644)

	fullPath := filepath.Join(destDir, base)
	if err := os.Rename(tmpPath, fullPath); err != nil {
		return proto.FileSaveResp{}, err
	}
	cleanupTmp = false

	return proto.FileSaveResp{
		Path:     fullPath,
		Filename: base,
		Size:     written,
	}, nil
}
