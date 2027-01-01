package herdr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type Bridge struct {
	binPath   string
	nodeName  string
	mu        sync.RWMutex
	paneTerms map[string]string
}

func NewBridge(nodeName, explicitPath string) *Bridge {
	return &Bridge{
		binPath:   findHerdrBin(explicitPath),
		nodeName:  nodeName,
		paneTerms: make(map[string]string),
	}
}

func (b *Bridge) TerminalID(paneID string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.paneTerms[paneID]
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

type paneListEnvelope struct {
	Result struct {
		Panes []struct {
			Agent          string `json:"agent"`
			AgentStatus    string `json:"agent_status"`
			PaneID         string `json:"pane_id"`
			TerminalID     string `json:"terminal_id"`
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
		} `json:"panes"`
	} `json:"result"`
}

type listEnvelope struct {
	Result struct {
		Agents []struct {
			Agent          string `json:"agent"`
			AgentStatus    string `json:"agent_status"`
			PaneID         string `json:"pane_id"`
			TerminalID     string `json:"terminal_id"`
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

	// Collect agent metadata (titles, state_change_seq) first so we can enrich all panes
	type agentMeta struct {
		Title          string
		StateChangeSeq int64
		TerminalID     string
	}
	metaByPane := make(map[string]agentMeta)
	var agentFallback listEnvelope
	if aout, aerr := exec.CommandContext(tctx, b.binPath, "agent", "list").Output(); aerr == nil {
		if json.Unmarshal(aout, &agentFallback) == nil {
			for _, a := range agentFallback.Result.Agents {
				title := a.TitleStripped
				if title == "" {
					title = a.Title
				}
				metaByPane[a.PaneID] = agentMeta{
					Title:          title,
					StateChangeSeq: a.StateChangeSeq,
					TerminalID:     a.TerminalID,
				}
			}
		}
	}

	// Prefer `herdr pane list` so multi-tab workspaces expose BOTH AI agents and shell tabs
	newTerms := make(map[string]string)
	var res []proto.AgentInfo
	if pout, perr := exec.CommandContext(tctx, b.binPath, "pane", "list").Output(); perr == nil {
		var penv paneListEnvelope
		if json.Unmarshal(pout, &penv) == nil && len(penv.Result.Panes) > 0 {
			res = make([]proto.AgentInfo, 0, len(penv.Result.Panes))
			for _, p := range penv.Result.Panes {
				meta := metaByPane[p.PaneID]
				termID := p.TerminalID
				if termID == "" {
					termID = meta.TerminalID
				}
				if termID != "" {
					newTerms[p.PaneID] = termID
				}
				agentKind := strings.TrimSpace(p.Agent)
				status := strings.TrimSpace(p.AgentStatus)
				if agentKind == "" {
					agentKind = "shell"
					status = "idle"
				} else if status == "" || status == "unknown" {
					status = "idle"
				}
				title := meta.Title
				if title == "" {
					title = p.TitleStripped
					if title == "" {
						title = p.Title
					}
				}
				cwd := p.ForegroundCwd
				if cwd == "" {
					cwd = p.Cwd
				}
				sid := ""
				if p.AgentSession != nil {
					sid = p.AgentSession.Value
				}
				seq := p.StateChangeSeq
				if seq == 0 {
					seq = meta.StateChangeSeq
				}
				res = append(res, proto.AgentInfo{
					NodeName:       b.nodeName,
					Agent:          agentKind,
					Status:         status,
					PaneID:         p.PaneID,
					WorkspaceID:    p.WorkspaceID,
					WorkspaceLabel: wsLabel[p.WorkspaceID],
					WorkspaceNum:   wsNum[p.WorkspaceID],
					TabID:          p.TabID,
					TabLabel:       tabLabel[p.TabID],
					Cwd:            cwd,
					Title:          title,
					SessionID:      sid,
					Focused:        p.Focused,
					StateChangeSeq: seq,
				})
			}
		}
	}

	// Fallback if `pane list` returned nothing
	if len(res) == 0 && len(agentFallback.Result.Agents) > 0 {
		res = make([]proto.AgentInfo, 0, len(agentFallback.Result.Agents))
		for _, a := range agentFallback.Result.Agents {
			if a.TerminalID != "" {
				newTerms[a.PaneID] = a.TerminalID
			}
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
	}

	b.mu.Lock()
	b.paneTerms = newTerms
	b.mu.Unlock()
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
	args := []string{"pane", "read", target, "--source", source, "--format", format}
	if source != "visible" {
		args = append(args, "--lines", strconv.Itoa(lines))
	}
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("herdr pane read failed: %w (%s)", err, strings.TrimSpace(string(out)))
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
		delay := 280 * time.Millisecond
		if strings.Contains(text, "\n") || len(text) > 32 || strings.Contains(text, ".topos") {
			delay = 380 * time.Millisecond
		}
		time.Sleep(delay)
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
		if wait && errors.Is(tctx.Err(), context.DeadlineExceeded) {
			// Prompt was delivered; target agent is still actively working beyond the sync wait window.
			readCtx, readCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer readCancel()
			if snap, rerr := b.ReadAgent(readCtx, target, 120, "recent-unwrapped", "text"); rerr == nil {
				return fmt.Sprintf("[Delivered — target agent is still running after %ds; check live terminal or call topos_agent_read later]\n\n%s", timeoutSec, ExtractReplyAfterPrompt(snap, text)), nil
			}
			return fmt.Sprintf("[Delivered — target agent is still running after %ds; check live terminal or call topos_agent_read later]", timeoutSec), nil
		}
		return "", fmt.Errorf("herdr agent prompt failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if wait {
		snap, rerr := b.ReadAgent(ctx, target, 200, "recent-unwrapped", "text")
		if rerr == nil {
			if errKind, errMsg := DetectTerminalError(snap); errKind != "" {
				return "", fmt.Errorf("[%s] %s", errKind, errMsg)
			}
			return ExtractReplyAfterPrompt(snap, text), nil
		}
	} else {
		// Even in async (--no-wait) delivery, quickly check if the target pane is already
		// stuck on an auth-expired / fatal error banner so Hub can fail fast & alert.
		rctx, rcancel := context.WithTimeout(ctx, 2*time.Second)
		snap, rerr := b.ReadAgent(rctx, target, 30, "visible", "text")
		rcancel()
		if rerr == nil {
			if errKind, errMsg := DetectTerminalError(snap); errKind == "auth_required" || errKind == "quota" {
				return "", fmt.Errorf("[%s] %s", errKind, errMsg)
			}
		}
	}
	res := formatPromptAck(string(out), target)
	if res == "" {
		return fmt.Sprintf("Delivered to %s", target), nil
	}
	return res, nil
}

// formatPromptAck turns raw herdr CLI JSON envelopes into a concise human-readable acknowledgement.
func formatPromptAck(rawOut, target string) string {
	trimmed := strings.TrimSpace(rawOut)
	if trimmed == "" {
		return ""
	}
	var env struct {
		Result *struct {
			Agent *struct {
				Agent       string `json:"agent"`
				PaneID      string `json:"pane_id"`
				AgentStatus string `json:"agent_status"`
			} `json:"agent"`
		} `json:"result"`
	}
	if strings.HasPrefix(trimmed, "{") && json.Unmarshal([]byte(trimmed), &env) == nil && env.Result != nil && env.Result.Agent != nil {
		a := env.Result.Agent
		pane := a.PaneID
		if pane == "" {
			pane = target
		}
		if a.Agent != "" {
			return fmt.Sprintf("Delivered to %s (%s · %s)", pane, a.Agent, a.AgentStatus)
		}
		return fmt.Sprintf("Delivered to %s", pane)
	}
	return trimmed
}

func (b *Bridge) CreateSession(ctx context.Context, req proto.AgentCreateReq) (proto.AgentCreateResp, error) {
	if !b.Available() {
		return proto.AgentCreateResp{}, fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	args := []string{"workspace", "create", "--no-focus"}
	if lbl := strings.TrimSpace(req.Label); lbl != "" {
		args = append(args, "--label", lbl)
	}
	if cwd := strings.TrimSpace(req.Cwd); cwd != "" {
		if strings.HasPrefix(cwd, "~/") {
			if home, err := os.UserHomeDir(); err == nil && home != "" {
				cwd = filepath.Join(home, cwd[2:])
			}
		}
		args = append(args, "--cwd", cwd)
	}
	tctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return proto.AgentCreateResp{}, fmt.Errorf("herdr workspace create failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	var paneID, wsID string
	var env struct {
		Result struct {
			WorkspaceID string `json:"workspace_id"`
			PaneID      string `json:"pane_id"`
			Workspace   *struct {
				WorkspaceID  string `json:"workspace_id"`
				ActivePaneID string `json:"active_pane_id"`
			} `json:"workspace"`
			Pane *struct {
				PaneID      string `json:"pane_id"`
				WorkspaceID string `json:"workspace_id"`
			} `json:"pane"`
		} `json:"result"`
	}
	if json.Unmarshal(out, &env) == nil {
		wsID = env.Result.WorkspaceID
		paneID = env.Result.PaneID
		if env.Result.Workspace != nil {
			if wsID == "" {
				wsID = env.Result.Workspace.WorkspaceID
			}
			if paneID == "" {
				paneID = env.Result.Workspace.ActivePaneID
			}
		}
		if env.Result.Pane != nil {
			if paneID == "" {
				paneID = env.Result.Pane.PaneID
			}
			if wsID == "" {
				wsID = env.Result.Pane.WorkspaceID
			}
		}
	}

	// Fallback: refresh pane list to resolve newly created workspace's pane_id & terminal_id
	if list, lerr := b.ListAgents(ctx); lerr == nil {
		for _, a := range list {
			if paneID == "" && wsID != "" && a.WorkspaceID == wsID {
				paneID = a.PaneID
				break
			}
		}
		if paneID == "" && len(list) > 0 {
			paneID = list[len(list)-1].PaneID
			wsID = list[len(list)-1].WorkspaceID
		}
	}
	if paneID == "" {
		return proto.AgentCreateResp{}, fmt.Errorf("workspace created but could not determine pane_id")
	}

	agentCmd := sanitizeAgentCmd(req.Agent)
	if agentCmd != "" {
		time.Sleep(350 * time.Millisecond)
		_ = b.SendText(ctx, paneID, agentCmd, true)
	}
	return proto.AgentCreateResp{
		PaneID:      paneID,
		WorkspaceID: wsID,
		Backend:     "herdr",
	}, nil
}

func sanitizeAgentCmd(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "claude", "codex", "agy", "gemini", "opencode", "aider", "goose":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

// ExtractReplyAfterPrompt trims pre-prompt scrollback from a terminal snapshot
// so cross-machine Talk cards show only the target agent's actual reply.
func ExtractReplyAfterPrompt(snapshot, prompt string) string {
	snap := strings.ReplaceAll(snapshot, "\r\n", "\n")
	lines := strings.Split(snap, "\n")

	// Collect candidate anchor snippets from the prompt (prefer the last content line, then header)
	var anchors []string
	for _, raw := range strings.Split(strings.ReplaceAll(prompt, "\r\n", "\n"), "\n") {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		rs := []rune(s)
		if len(rs) > 28 {
			s = string(rs[:28])
		}
		anchors = append(anchors, s)
	}
	// Search from the most specific content line first (last line), then earlier lines
	cutIdx := -1
	for ai := len(anchors) - 1; ai >= 0; ai-- {
		anchor := anchors[ai]
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.Contains(lines[i], anchor) {
				cutIdx = i + 1
				break
			}
		}
		if cutIdx >= 0 {
			break
		}
	}

	if cutIdx >= 0 && cutIdx < len(lines) {
		lines = lines[cutIdx:]
	} else if len(lines) > 60 {
		lines = lines[len(lines)-60:]
	}

	// Trim leading/trailing blank lines
	for len(lines) > 0 && strings.TrimSpace(lines[0]) == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return strings.TrimSpace(snap)
	}
	return strings.Join(lines, "\n")
}

func (b *Bridge) SendKeys(ctx context.Context, target string, keys []string) error {
	if !b.Available() {
		return fmt.Errorf("herdr not available on %s", b.nodeName)
	}
	if len(keys) == 0 {
		return fmt.Errorf("no keys provided")
	}
	args := append([]string{"pane", "send-keys", target}, keys...)
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(tctx, b.binPath, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("herdr pane send-keys failed: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}
