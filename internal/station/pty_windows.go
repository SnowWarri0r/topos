//go:build windows

package station

import (
	"encoding/json"

	"github.com/SnowWarri0r/topos/internal/proto"
)

type ptySession struct{}

func (d *Daemon) openPTYSession(req proto.TermOpen, send func(proto.WSMessage) error) {
	raw, _ := json.Marshal(proto.TermClose{
		SessionID: req.SessionID,
		Reason:    "Interactive PTY attach is macOS/Linux only; switched to live ANSI snapshot + direct text mode",
	})
	_ = send(proto.WSMessage{Type: "term_closed", Payload: raw})
}

func (d *Daemon) writePTYSession(td proto.TermData)   {}
func (d *Daemon) resizePTYSession(tr proto.TermResize) {}
func (d *Daemon) closePTYSession(id string)          {}
func (d *Daemon) closeAllPTYSessions()               {}
