//go:build windows

package station

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type ptySession struct {
	id      string
	target  string
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	writeMu sync.Mutex
	closeO  sync.Once
}

func (ps *ptySession) sendCmd(v any) error {
	ps.writeMu.Lock()
	defer ps.writeMu.Unlock()
	if ps.stdin == nil {
		return io.ErrClosedPipe
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = ps.stdin.Write(b)
	return err
}

func (ps *ptySession) Close() {
	ps.closeO.Do(func() {
		_ = ps.sendCmd(map[string]any{"type": "terminal.release"})
		ps.writeMu.Lock()
		if ps.stdin != nil {
			_ = ps.stdin.Close()
			ps.stdin = nil
		}
		ps.writeMu.Unlock()
		if ps.cmd != nil && ps.cmd.Process != nil {
			done := make(chan struct{})
			go func() {
				_ = ps.cmd.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(300 * time.Millisecond):
				_ = ps.cmd.Process.Kill()
				<-done
			}
		}
	})
}

func (d *Daemon) openPTYSession(req proto.TermOpen, send func(proto.WSMessage) error) {
	sendClosed := func(reason string) {
		raw, _ := json.Marshal(proto.TermClose{SessionID: req.SessionID, Reason: reason})
		_ = send(proto.WSMessage{Type: "term_closed", Payload: raw})
	}
	if !d.useHerdr {
		sendClosed("herdr binary not available on this Windows node")
		return
	}

	cols, rows := req.Cols, req.Rows
	if cols < 20 {
		cols = 100
	}
	if rows < 8 {
		rows = 30
	}

	termTarget := d.herdr.TerminalID(req.Target)
	if termTarget == "" {
		// Refresh pane list once in case station just started
		_, _ = d.herdr.ListAgents(context.Background())
		termTarget = d.herdr.TerminalID(req.Target)
	}
	if termTarget == "" {
		termTarget = req.Target
	}

	// Clean up any stale local PTY session targeting the same pane before re-attaching
	d.ptyMu.Lock()
	var stale []*ptySession
	for id, old := range d.ptySessions {
		if old.target == req.Target {
			stale = append(stale, old)
			delete(d.ptySessions, id)
		}
	}
	d.ptyMu.Unlock()
	for _, old := range stale {
		old.Close()
	}

	cmd := exec.Command(
		d.herdr.BinPath(),
		"terminal", "session", "control", termTarget,
		"--takeover",
		"--cols", strconv.Itoa(int(cols)),
		"--rows", strconv.Itoa(int(rows)),
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		sendClosed(fmt.Sprintf("herdr session stdin failed: %v", err))
		return
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		sendClosed(fmt.Sprintf("herdr session stdout failed: %v", err))
		return
	}

	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		sendClosed(fmt.Sprintf("herdr session control start failed: %v", err))
		return
	}

	sess := &ptySession{
		id:     req.SessionID,
		target: req.Target,
		cmd:    cmd,
		stdin:  stdin,
	}
	d.ptyMu.Lock()
	if old, ok := d.ptySessions[req.SessionID]; ok {
		old.Close()
	}
	d.ptySessions[req.SessionID] = sess
	d.ptyMu.Unlock()

	// Enter xterm.js alternate screen so mouse-wheel/swipe scrollback translates cleanly to terminal.scroll
	altInit, _ := json.Marshal(proto.TermData{
		SessionID: req.SessionID,
		DataB64:   base64.StdEncoding.EncodeToString([]byte("\x1b[?1049h\x1b[?25h")),
	})
	_ = send(proto.WSMessage{Type: "term_out", Payload: altInit})

	go func() {
		closeReason := "detached"
		defer func() {
			sess.Close()
			d.ptyMu.Lock()
			if cur, ok := d.ptySessions[req.SessionID]; ok && cur == sess {
				delete(d.ptySessions, req.SessionID)
			}
			d.ptyMu.Unlock()
			sendClosed(closeReason)
		}()

		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" {
				continue
			}
			var ev struct {
				Type   string `json:"type"`
				Bytes  string `json:"bytes"`
				Reason string `json:"reason"`
			}
			if json.Unmarshal([]byte(line), &ev) != nil {
				continue
			}
			if ev.Bytes != "" {
				raw, _ := json.Marshal(proto.TermData{
					SessionID: req.SessionID,
					DataB64:   ev.Bytes,
				})
				if serr := send(proto.WSMessage{Type: "term_out", Payload: raw}); serr != nil {
					return
				}
			}
			if ev.Type == "terminal.closed" {
				if ev.Reason != "" {
					closeReason = ev.Reason
				}
				return
			}
		}
	}()
}

func (d *Daemon) writePTYSession(td proto.TermData) {
	d.ptyMu.Lock()
	sess := d.ptySessions[td.SessionID]
	d.ptyMu.Unlock()
	if sess == nil || td.DataB64 == "" {
		return
	}
	if raw, err := base64.StdEncoding.DecodeString(td.DataB64); err == nil {
		if dir, ticks, ok := parseSGRWheelSequence(raw); ok {
			lines := ticks * 3
			if lines > 200 {
				lines = 200
			}
			_ = sess.sendCmd(map[string]any{
				"type":      "terminal.scroll",
				"direction": dir,
				"lines":     lines,
			})
			return
		}
	}
	_ = sess.sendCmd(map[string]any{
		"type":  "terminal.input",
		"bytes": td.DataB64,
	})
}

func (d *Daemon) resizePTYSession(tr proto.TermResize) {
	d.ptyMu.Lock()
	sess := d.ptySessions[tr.SessionID]
	d.ptyMu.Unlock()
	if sess == nil {
		return
	}
	if tr.Cols >= 24 && tr.Rows >= 12 {
		_ = sess.sendCmd(map[string]any{
			"type": "terminal.resize",
			"cols": tr.Cols,
			"rows": tr.Rows,
		})
	}
}

func (d *Daemon) closePTYSession(id string) {
	d.ptyMu.Lock()
	sess := d.ptySessions[id]
	delete(d.ptySessions, id)
	d.ptyMu.Unlock()
	if sess != nil {
		sess.Close()
	}
}

func (d *Daemon) closeAllPTYSessions() {
	d.ptyMu.Lock()
	all := make([]*ptySession, 0, len(d.ptySessions))
	for id, s := range d.ptySessions {
		all = append(all, s)
		delete(d.ptySessions, id)
	}
	d.ptyMu.Unlock()
	for _, s := range all {
		s.Close()
	}
}
