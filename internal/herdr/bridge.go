package herdr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type Bridge struct {
	binPath  string
	nodeName string
}

func NewBridge(nodeName, explicitPath string) *Bridge {
	return &Bridge{
		binPath:  findHerdrBin(explicitPath),
		nodeName: nodeName,
	}
}

func (b *Bridge) Available() bool {
	return b.binPath != ""
}

func (b *Bridge) BinPath() string {
	return b.binPath
}

func findHerdrBin(explicit string) string {
	if explicit != "" {
		if st, err := os.Stat(explicit); err == nil && !st.IsDir() {
			return explicit
		}
	}
	if p, err := exec.LookPath("herdr"); err == nil {
		return p
	}
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(home, ".local", "bin", "herdr"),
		"/opt/homebrew/bin/herdr",
		"/usr/local/bin/herdr",
	}
	if runtime.GOOS == "windows" {
		// Check standalone releases dir used by herdr on Windows
		pattern := filepath.Join(home, ".herdr", "packages", "standalone", "releases", "*", "herdr.exe")
		if matches, err := filepath.Glob(pattern); err == nil && len(matches) > 0 {
			candidates = append([]string{matches[len(matches)-1]}, candidates...)
		}
		candidates = append(candidates, filepath.Join(home, ".local", "bin", "herdr.exe"))
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	return ""
}

type listEnvelope struct {
	Result struct {
		Agents []struct {
			Agent          string `json:"agent"`
			AgentStatus    string `json:"agent_status"`
			PaneID         string `json:"pane_id"`
			WorkspaceID    string `json:"workspace_id"`
			TabID          string `json:"tab_id"`
			Cwd            string `json:"cwd"`
			ForegroundCwd  string `json:"foreground_cwd"`
			TitleStripped  string `json:"terminal_title_stripped"`
			Title          string `json:"terminal_title"`
			Focused        bool   `json:"focused"`
			StateChangeSeq int64  `json:"state_change_seq"`
			AgentSession   *struct {
				Value string `json:"value"`
			} `json:"agent_session"`
		} `json:"agents"`
	} `json:"result"`
}

type wsListEnvelope struct {
	Result struct {
		Workspaces []struct {
			WorkspaceID string `json:"workspace_id"`
			Label       string `json:"label"`
			Number      int    `json:"number"`
		} `json:"workspaces"`
	} `json:"result"`
}

type tabListEnvelope struct {
	Result struct {
		Tabs []struct {
			TabID string `json:"tab_id"`
			Label string `json:"label"`
		} `json:"tabs"`
	} `json:"result"`
}

func (b *Bridge) ListAgents(ctx context.Context) ([]proto.AgentInfo, error) {
	if !b.Available() {
		return nil, nil
	}
	tctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()

	// Fetch workspace labels & numbers so Topos matches user's exact Herdr sidebar naming
	wsLabel := make(map[string]string)
	wsNum := make(map[string]int)
	if wout, err := exec.CommandContext(tctx, b.binPath, "workspace", "list").Output(); err == nil {
		var wenv wsListEnvelope
		if json.Unmarshal(wout, &wenv) == nil {
			for _, w := range wenv.Result.Workspaces {
				wsLabel[w.WorkspaceID] = w.Label
				wsNum[w.WorkspaceID] = w.Number
			}
		}
	}

	tabLabel := make(map[string]string)
	if tout, err := exec.CommandContext(tctx, b.binPath, "tab", "list").Output(); err == nil {
		var tenv tabListEnvelope
		if json.Unmarshal(tout, &tenv) == nil {
			for _, t := range tenv.Result.Tabs {
				tabLabel[t.TabID] = t.Label
			}
		}
	}

	out, err := exec.CommandContext(tctx, b.binPath, "agent", "list").Output()
	if err != nil {
		return nil, err
	}
	var env listEnvelope
	if err := json.Unmarshal(out, &env); err != nil {
		return nil, err
	}
	res := make([]proto.AgentInfo, 0, len(env.Result.Agents))
	for _, a := range env.Result.Agents {
		title := a.TitleStripped
		if title == "" {
			title = a.Title
		}
		cwd := a.ForegroundCwd
		if cwd == "" {
			cwd = a.Cwd
		}
		sid := ""
		if a.AgentSession != nil {
			sid = a.AgentSession.Value
		}
		res = append(res, proto.AgentInfo{
			NodeName:       b.nodeName,
			Agent:          a.Agent,
			Status:         a.AgentStatus,
			PaneID:         a.PaneID,
			WorkspaceID:    a.WorkspaceID,
			WorkspaceLabel: wsLabel[a.WorkspaceID],
			WorkspaceNum:   wsNum[a.WorkspaceID],
			TabID:          a.TabID,
			TabLabel:       tabLabel[a.TabID],
			Cwd:            cwd,
			Title:          title,
			SessionID:      sid,
			Focused:        a.Focused,
			StateChangeSeq: a.StateChangeSeq,
		})
	}
	return res, nil
}

func (b *Bridge) ReadAgent(ctx context.Context, target string, lines int, source, format string) (string, error) {
	if !b.Available() {
		return "", fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	if lines <= 0 || lines > 500 {
		lines = 120
	}
	if source == "" {
		source = "visible"
	}
	if format == "" {
		format = "ansi"
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"agent", "read", target, "--source", source, "--format", format}
	if source != "visible" {
		args = append(args, "--lines", strconv.Itoa(lines))
	}
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("herdr agent read failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func (b *Bridge) SendText(ctx context.Context, target, text string, submit bool) error {
	if !b.Available() {
		return fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	tctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(tctx, b.binPath, "pane", "send-text", target, text).CombinedOutput(); err != nil {
		return fmt.Errorf("herdr send-text failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if submit {
		time.Sleep(60 * time.Millisecond)
		if out, err := exec.CommandContext(tctx, b.binPath, "pane", "send-keys", target, "enter").CombinedOutput(); err != nil {
			return fmt.Errorf("herdr send-keys enter failed: %w (%s)", err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func (b *Bridge) PromptAgent(ctx context.Context, target, text string, wait bool, timeoutSec int) (string, error) {
	if !b.Available() {
		return "", fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	if timeoutSec <= 0 {
		timeoutSec = 90
	}
	args := []string{"agent", "prompt", target, text}
	t := 15 * time.Second
	if wait {
		args = append(args, "--wait", "--until", "idle", "--until", "blocked", "--until", "done")
		t = time.Duration(timeoutSec) * time.Second
	}
	tctx, cancel := context.WithTimeout(ctx, t)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("herdr agent prompt failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if wait {
		snap, rerr := b.ReadAgent(ctx, target, 100, "recent-unwrapped", "text")
		if rerr == nil {
			return snap, nil
		}
	}
	return strings.TrimSpace(string(out)), nil
}

func (b *Bridge) SendKeys(ctx context.Context, target string, keys []string) error {
	if !b.Available() {
		return fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	if len(keys) == 0 {
		return fmt.Errorf("no keys provided")
	}
	args := append([]string{"agent", "send-keys", target}, keys...)
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("herdr send-keys failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
