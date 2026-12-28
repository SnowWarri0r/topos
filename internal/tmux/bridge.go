package tmux

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

const TargetPrefix = "tmux:"

type Bridge struct {
	nodeName string
	binPath  string
}

func IsTarget(target string) bool {
	return strings.HasPrefix(target, TargetPrefix)
}

func StripTarget(target string) string {
	return strings.TrimPrefix(target, TargetPrefix)
}

func NewBridge(nodeName, explicitPath string) *Bridge {
	bin := explicitPath
	if bin == "" {
		bin = findTmux()
	}
	return &Bridge{nodeName: nodeName, binPath: bin}
}

func findTmux() string {
	if p, err := exec.LookPath("tmux"); err == nil {
		return p
	}
	candidates := []string{
		"/opt/homebrew/bin/tmux",
		"/usr/local/bin/tmux",
		"/usr/bin/tmux",
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

func (b *Bridge) Available() bool { return b.binPath != "" }
func (b *Bridge) BinPath() string { return b.binPath }

const listFormat = "#{pane_id}\t#{session_name}\t#{window_index}\t#{window_name}\t#{pane_current_command}\t#{pane_current_path}\t#{pane_title}\t#{pane_active}"

func (b *Bridge) ListAgents(ctx context.Context) ([]proto.AgentInfo, error) {
	if !b.Available() {
		return nil, nil
	}
	tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, "list-panes", "-a", "-F", listFormat).CombinedOutput()
	if err != nil {
		// No running tmux server is completely normal — treat as 0 panes
		msg := strings.ToLower(string(out))
		if strings.Contains(msg, "no server running") || strings.Contains(msg, "no current client") || strings.Contains(msg, "error connecting") {
			return nil, nil
		}
		return nil, fmt.Errorf("tmux list-panes failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return parsePanesOutput(b.nodeName, string(out)), nil
}

func parsePanesOutput(nodeName, raw string) []proto.AgentInfo {
	var res []proto.AgentInfo
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) < 8 {
			continue
		}
		paneID := strings.TrimSpace(cols[0])
		session := strings.TrimSpace(cols[1])
		winIdx, _ := strconv.Atoi(strings.TrimSpace(cols[2]))
		winName := strings.TrimSpace(cols[3])
		cmd := strings.TrimSpace(cols[4])
		cwd := strings.TrimSpace(cols[5])
		title := strings.TrimSpace(cols[6])
		active := strings.TrimSpace(cols[7]) == "1"

		if paneID == "" {
			continue
		}
		agentKind, status := classifyPane(cmd, title)
		if title == "" {
			title = winName
		}
		res = append(res, proto.AgentInfo{
			NodeName:       nodeName,
			Agent:          agentKind,
			Status:         status,
			PaneID:         TargetPrefix + paneID,
			WorkspaceID:    "tmux:" + session,
			WorkspaceLabel: session,
			WorkspaceNum:   winIdx,
			TabID:          fmt.Sprintf("tmux:%s:%d", session, winIdx),
			TabLabel:       winName,
			Cwd:            cwd,
			Title:          title,
			Focused:        active,
		})
	}
	return res
}

func classifyPane(cmd, title string) (agent string, status string) {
	lcCmd := strings.ToLower(strings.TrimSpace(cmd))
	lcTitle := strings.ToLower(strings.TrimSpace(title))
	combined := lcCmd + " " + lcTitle

	known := []struct {
		needle string
		label  string
	}{
		{"claude", "claude"},
		{"codex", "codex"},
		{"opencode", "opencode"},
		{"aider", "aider"},
		{"gemini", "gemini"},
		{"goose", "goose"},
		{"copilot", "copilot"},
		{"agy", "agy"},
	}
	for _, k := range known {
		if strings.Contains(combined, k.needle) {
			return k.label, "working"
		}
	}

	switch lcCmd {
	case "zsh", "bash", "fish", "sh", "dash", "nu", "tcsh", "pwsh":
		return "tmux", "idle"
	case "":
		return "tmux", "idle"
	default:
		return "tmux", "working"
	}
}

func buildCaptureArgs(target string, lines int, source, format string) []string {
	pane := StripTarget(target)
	if lines <= 0 || lines > 1000 {
		lines = 200
	}
	args := []string{"capture-pane", "-p", "-t", pane}
	if format == "" || format == "ansi" {
		args = append(args, "-e")
	}
	if source == "recent-unwrapped" {
		args = append(args, "-J")
	}
	if source != "visible" {
		args = append(args, "-S", "-"+strconv.Itoa(lines))
	}
	return args
}

func (b *Bridge) ReadAgent(ctx context.Context, target string, lines int, source, format string) (string, error) {
	if !b.Available() {
		return "", fmt.Errorf("tmux not available on %s", b.nodeName)
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := buildCaptureArgs(target, lines, source, format)
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("tmux capture-pane failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func (b *Bridge) SendText(ctx context.Context, target, text string, submit bool) error {
	if !b.Available() {
		return fmt.Errorf("tmux not available on %s", b.nodeName)
	}
	pane := StripTarget(target)
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(tctx, b.binPath, "send-keys", "-t", pane, "-l", "--", text).CombinedOutput(); err != nil {
		return fmt.Errorf("tmux send-keys text failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if submit {
		delay := 80 * time.Millisecond
		if strings.Contains(text, "\n") || len(text) > 32 || strings.Contains(text, ".topos") {
			delay = 240 * time.Millisecond
		}
		time.Sleep(delay)
		if out, err := exec.CommandContext(tctx, b.binPath, "send-keys", "-t", pane, "Enter").CombinedOutput(); err != nil {
			return fmt.Errorf("tmux send-keys Enter failed: %w (%s)", err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func (b *Bridge) PromptAgent(ctx context.Context, target, text string, wait bool, timeoutSec int) (string, error) {
	if err := b.SendText(ctx, target, text, true); err != nil {
		return "", err
	}
	if !wait {
		return "sent to tmux pane", nil
	}
	waitDur := 2 * time.Second
	if timeoutSec > 0 && timeoutSec < 2 {
		waitDur = time.Duration(timeoutSec) * time.Second
	}
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	case <-time.After(waitDur):
	}
	snap, err := b.ReadAgent(ctx, target, 200, "recent-unwrapped", "text")
	if err != nil {
		return "", err
	}
	return extractAfterPrompt(snap, text), nil
}

func extractAfterPrompt(snapshot, prompt string) string {
	snap := strings.ReplaceAll(snapshot, "\r\n", "\n")
	lines := strings.Split(snap, "\n")
	var anchor string
	for _, raw := range strings.Split(strings.ReplaceAll(prompt, "\r\n", "\n"), "\n") {
		if s := strings.TrimSpace(raw); s != "" {
			rs := []rune(s)
			if len(rs) > 28 {
				s = string(rs[:28])
			}
			anchor = s
		}
	}
	if anchor != "" {
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.Contains(lines[i], anchor) && i+1 < len(lines) {
				lines = lines[i+1:]
				break
			}
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func mapTmuxKey(key string) string {
	k := strings.ToLower(strings.TrimSpace(key))
	switch k {
	case "enter", "return":
		return "Enter"
	case "ctrl+enter", "c-enter":
		return "C-Enter"
	case "shift+enter", "s-enter":
		return "S-Enter"
	case "up":
		return "Up"
	case "down":
		return "Down"
	case "left":
		return "Left"
	case "right":
		return "Right"
	case "shift+left", "s-left":
		return "S-Left"
	case "shift+right", "s-right":
		return "S-Right"
	case "tab":
		return "Tab"
	case "shift+tab", "s-tab", "btab":
		return "BTab"
	case "esc", "escape":
		return "Escape"
	case "ctrl+c", "c-c":
		return "C-c"
	case "ctrl+d", "c-d":
		return "C-d"
	case "ctrl+l", "c-l":
		return "C-l"
	case "alt+m", "m-m":
		return "M-m"
	case "space":
		return "Space"
	case "backspace", "bspace":
		return "BSpace"
	default:
		if strings.HasPrefix(k, "alt+") && len(k) == 5 {
			return "M-" + k[4:]
		}
		if strings.HasPrefix(k, "ctrl+") && len(k) == 6 {
			return "C-" + k[5:]
		}
		return key
	}
}

func (b *Bridge) SendKeys(ctx context.Context, target string, keys []string) error {
	if !b.Available() {
		return fmt.Errorf("tmux not available on %s", b.nodeName)
	}
	if len(keys) == 0 {
		return fmt.Errorf("no keys provided")
	}
	pane := StripTarget(target)
	args := []string{"send-keys", "-t", pane}
	for _, k := range keys {
		args = append(args, mapTmuxKey(k))
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("tmux send-keys failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// PrepareAttach selects the requested tmux window/pane and returns its session name
// so `tmux attach-session -t <session>` lands directly on the chosen pane.
func (b *Bridge) PrepareAttach(ctx context.Context, target string) (string, error) {
	if !b.Available() {
		return "", fmt.Errorf("tmux not available on %s", b.nodeName)
	}
	pane := StripTarget(target)
	tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, "display-message", "-p", "-t", pane, "#{session_name}").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("tmux pane %q not found: %w (%s)", pane, err, strings.TrimSpace(string(out)))
	}
	session := strings.TrimSpace(string(out))
	if session == "" {
		return "", fmt.Errorf("empty tmux session for pane %q", pane)
	}
	_ = exec.CommandContext(tctx, b.binPath, "select-window", "-t", pane).Run()
	_ = exec.CommandContext(tctx, b.binPath, "select-pane", "-t", pane).Run()
	return session, nil
}

func (b *Bridge) CreateSession(ctx context.Context, req proto.AgentCreateReq) (proto.AgentCreateResp, error) {
	if !b.Available() {
		return proto.AgentCreateResp{}, fmt.Errorf("tmux not available on %s", b.nodeName)
	}
	args := []string{"new-session", "-d", "-P", "-F", "#{pane_id}\t#{session_name}"}
	if lbl := strings.TrimSpace(req.Label); lbl != "" {
		safe := strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				return r
			}
			return '-'
		}, lbl)
		if safe != "" {
			args = append(args, "-s", safe)
		}
	}
	if cwd := strings.TrimSpace(req.Cwd); cwd != "" {
		args = append(args, "-c", cwd)
	}
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return proto.AgentCreateResp{}, fmt.Errorf("tmux new-session failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	parts := strings.Split(strings.TrimSpace(string(out)), "\t")
	paneID := strings.TrimSpace(parts[0])
	sess := ""
	if len(parts) > 1 {
		sess = strings.TrimSpace(parts[1])
	}
	if paneID == "" {
		return proto.AgentCreateResp{}, fmt.Errorf("tmux created session without pane_id")
	}
	fullTarget := TargetPrefix + paneID
	switch strings.ToLower(strings.TrimSpace(req.Agent)) {
	case "claude", "codex", "agy", "gemini", "opencode", "aider", "goose":
		time.Sleep(250 * time.Millisecond)
		_ = b.SendText(ctx, fullTarget, strings.ToLower(strings.TrimSpace(req.Agent)), true)
	}
	return proto.AgentCreateResp{
		PaneID:      fullTarget,
		WorkspaceID: "tmux:" + sess,
		Backend:     "tmux",
	}, nil
}
