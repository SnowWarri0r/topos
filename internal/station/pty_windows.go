//go:build windows

package station

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"unsafe"

	"github.com/SnowWarri0r/topos/internal/proto"
	"golang.org/x/sys/windows"
)

var (
	modKernel32                   = windows.NewLazySystemDLL("kernel32.dll")
	procUpdateProcThreadAttribute = modKernel32.NewProc("UpdateProcThreadAttribute")
)

type ptySession struct {
	id         string
	target     string
	hPC        windows.Handle
	inWrite    *os.File
	outRead    *os.File
	procHandle windows.Handle
	closeO     sync.Once
}

func (ps *ptySession) Close() {
	ps.closeO.Do(func() {
		if ps.procHandle != 0 {
			_ = windows.TerminateProcess(ps.procHandle, 0)
			_ = windows.CloseHandle(ps.procHandle)
			ps.procHandle = 0
		}
		if ps.hPC != 0 {
			windows.ClosePseudoConsole(ps.hPC)
			ps.hPC = 0
		}
		if ps.inWrite != nil {
			_ = ps.inWrite.Close()
		}
		if ps.outRead != nil {
			_ = ps.outRead.Close()
		}
	})
}

func quoteWinArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"") {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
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

	cols, rows := int16(req.Cols), int16(req.Rows)
	if cols < 20 {
		cols = 100
	}
	if rows < 8 {
		rows = 30
	}

	var args []string
	if termID := d.herdr.TerminalID(req.Target); termID != "" {
		args = []string{d.herdr.BinPath(), "terminal", "attach", termID, "--takeover"}
	} else {
		args = []string{d.herdr.BinPath(), "agent", "attach", req.Target, "--takeover"}
	}
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = quoteWinArg(a)
	}
	cmdLine := strings.Join(quoted, " ")

	// Clean up any stale local PTY session targeting the same pane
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

	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		sendClosed(fmt.Sprintf("conpty pipe failed: %v", err))
		return
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		sendClosed(fmt.Sprintf("conpty pipe failed: %v", err))
		return
	}

	var hPC windows.Handle
	coord := windows.Coord{X: cols, Y: rows}
	if err := windows.CreatePseudoConsole(coord, inRead, outWrite, 0, &hPC); err != nil {
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		_ = windows.CloseHandle(outWrite)
		sendClosed(fmt.Sprintf("CreatePseudoConsole unsupported: %v", err))
		return
	}

	attrList, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		windows.ClosePseudoConsole(hPC)
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		_ = windows.CloseHandle(outWrite)
		sendClosed(fmt.Sprintf("conpty attr list failed: %v", err))
		return
	}
	defer attrList.Delete()

	r1, _, callErr := procUpdateProcThreadAttribute.Call(
		uintptr(unsafe.Pointer(attrList.List())),
		0,
		windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE,
		uintptr(hPC),
		unsafe.Sizeof(hPC),
		0,
		0,
	)
	if r1 == 0 {
		windows.ClosePseudoConsole(hPC)
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		_ = windows.CloseHandle(outWrite)
		sendClosed(fmt.Sprintf("conpty bind attr failed: %v", callErr))
		return
	}

	var si windows.StartupInfoEx
	si.StartupInfo.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrList.List()

	cmdLinePtr, err := windows.UTF16PtrFromString(cmdLine)
	if err != nil {
		windows.ClosePseudoConsole(hPC)
		_ = windows.CloseHandle(inRead)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		_ = windows.CloseHandle(outWrite)
		sendClosed(fmt.Sprintf("conpty cmdline error: %v", err))
		return
	}

	var pi windows.ProcessInformation
	err = windows.CreateProcess(
		nil,
		cmdLinePtr,
		nil,
		nil,
		false,
		windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT,
		nil,
		nil,
		&si.StartupInfo,
		&pi,
	)
	// Close child-side pipe endpoints now that ConPTY owns them
	_ = windows.CloseHandle(inRead)
	_ = windows.CloseHandle(outWrite)
	if err != nil {
		windows.ClosePseudoConsole(hPC)
		_ = windows.CloseHandle(inWrite)
		_ = windows.CloseHandle(outRead)
		sendClosed(fmt.Sprintf("conpty spawn failed: %v", err))
		return
	}
	_ = windows.CloseHandle(pi.Thread)

	sess := &ptySession{
		id:         req.SessionID,
		target:     req.Target,
		hPC:        hPC,
		inWrite:    os.NewFile(uintptr(inWrite), "conpty-in"),
		outRead:    os.NewFile(uintptr(outRead), "conpty-out"),
		procHandle: pi.Process,
	}

	d.ptyMu.Lock()
	if old, ok := d.ptySessions[req.SessionID]; ok {
		old.Close()
	}
	d.ptySessions[req.SessionID] = sess
	d.ptyMu.Unlock()

	// Monitor child exit so ClosePseudoConsole flushes remaining output and signals EOF to reader
	go func() {
		_, _ = windows.WaitForSingleObject(pi.Process, windows.INFINITE)
		if sess.hPC != 0 {
			windows.ClosePseudoConsole(sess.hPC)
		}
	}()

	go func() {
		var tailText strings.Builder
		defer func() {
			sess.Close()
			d.ptyMu.Lock()
			if cur, ok := d.ptySessions[req.SessionID]; ok && cur == sess {
				delete(d.ptySessions, req.SessionID)
			}
			d.ptyMu.Unlock()
			reason := "detached"
			if strings.Contains(strings.ToLower(tailText.String()), "not supported") {
				reason = "unsupported: herdr direct terminal attach is not supported on Windows yet"
			}
			sendClosed(reason)
		}()
		buf := make([]byte, 8192)
		for {
			n, rerr := sess.outRead.Read(buf)
			if n > 0 {
				if tailText.Len() < 1024 {
					tailText.Write(buf[:n])
				}
				raw, _ := json.Marshal(proto.TermData{
					SessionID: req.SessionID,
					DataB64:   base64.StdEncoding.EncodeToString(buf[:n]),
				})
				if serr := send(proto.WSMessage{Type: "term_out", Payload: raw}); serr != nil {
					return
				}
			}
			if rerr != nil {
				if rerr != io.EOF {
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
	if sess == nil || sess.inWrite == nil {
		return
	}
	data, err := base64.StdEncoding.DecodeString(td.DataB64)
	if err != nil || len(data) == 0 {
		return
	}
	_, _ = sess.inWrite.Write(data)
}

func (d *Daemon) resizePTYSession(tr proto.TermResize) {
	d.ptyMu.Lock()
	sess := d.ptySessions[tr.SessionID]
	d.ptyMu.Unlock()
	if sess == nil || sess.hPC == 0 {
		return
	}
	if tr.Cols >= 10 && tr.Rows >= 4 {
		_ = windows.ResizePseudoConsole(sess.hPC, windows.Coord{X: int16(tr.Cols), Y: int16(tr.Rows)})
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
