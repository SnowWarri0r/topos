//go:build !windows

package station

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/SnowWarri0r/topos/internal/tmux"
	"github.com/creack/pty"
)

type ptySession struct {
	id     string
	target string
	cmd    *exec.Cmd
	ptmx   *os.File
	closeO sync.Once
}

func (ps *ptySession) Close() {
	ps.closeO.Do(func() {
		if ps.ptmx != nil {
			_ = ps.ptmx.Close()
		}
		if ps.cmd != nil && ps.cmd.Process != nil {
			// Kill only the `herdr agent attach` frontend client; underlying Herdr pane stays alive!
			_ = ps.cmd.Process.Kill()
			_ = ps.cmd.Wait()
		}
	})
}

func (d *Daemon) openPTYSession(req proto.TermOpen, send func(proto.WSMessage) error) {
	sendClosed := func(reason string) {
		raw, _ := json.Marshal(proto.TermClose{SessionID: req.SessionID, Reason: reason})
		_ = send(proto.WSMessage{Type: "term_closed", Payload: raw})
	}
	cols, rows := req.Cols, req.Rows
	if cols < 20 {
		cols = 100
	}
	if rows < 8 {
		rows = 30
	}

	var cmd *exec.Cmd
	if tmux.IsTarget(req.Target) {
		if !d.useTmux {
			sendClosed("tmux binary not available on this node")
			return
		}
		session, err := d.tmux.PrepareAttach(context.Background(), req.Target)
		if err != nil {
			sendClosed(err.Error())
			return
		}
		cmd = exec.Command(d.tmux.BinPath(), "attach-session", "-t", session)
	} else {
		if !d.useHerdr {
			sendClosed("herdr binary not available on this node")
			return
		}
		if termID := d.herdr.TerminalID(req.Target); termID != "" {
			cmd = exec.Command(d.herdr.BinPath(), "terminal", "attach", termID, "--takeover")
		} else {
			cmd = exec.Command(d.herdr.BinPath(), "agent", "attach", req.Target, "--takeover")
		}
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

	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	ptmx, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: rows, Cols: cols})
	if err != nil {
		sendClosed(fmt.Sprintf("pty start failed: %v", err))
		return
	}

	sess := &ptySession{id: req.SessionID, target: req.Target, cmd: cmd, ptmx: ptmx}
	d.ptyMu.Lock()
	if old, ok := d.ptySessions[req.SessionID]; ok {
		old.Close()
	}
	d.ptySessions[req.SessionID] = sess
	d.ptyMu.Unlock()

	go func() {
		defer func() {
			sess.Close()
			d.ptyMu.Lock()
			if cur, ok := d.ptySessions[req.SessionID]; ok && cur == sess {
				delete(d.ptySessions, req.SessionID)
			}
			d.ptyMu.Unlock()
			sendClosed("detached")
		}()
		buf := make([]byte, 8192)
		for {
			n, err := ptmx.Read(buf)
			if n > 0 {
				raw, _ := json.Marshal(proto.TermData{
					SessionID: req.SessionID,
					DataB64:   base64.StdEncoding.EncodeToString(buf[:n]),
				})
				if serr := send(proto.WSMessage{Type: "term_out", Payload: raw}); serr != nil {
					return
				}
			}
			if err != nil {
				if err != io.EOF {
					return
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
	if sess == nil || sess.ptmx == nil {
		return
	}
	data, err := base64.StdEncoding.DecodeString(td.DataB64)
	if err != nil || len(data) == 0 {
		return
	}
	_, _ = sess.ptmx.Write(data)
}

func (d *Daemon) resizePTYSession(tr proto.TermResize) {
	d.ptyMu.Lock()
	sess := d.ptySessions[tr.SessionID]
	d.ptyMu.Unlock()
	if sess == nil || sess.ptmx == nil {
		return
	}
	if tr.Cols >= 24 && tr.Rows >= 12 {
		_ = pty.Setsize(sess.ptmx, &pty.Winsize{Rows: tr.Rows, Cols: tr.Cols})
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
