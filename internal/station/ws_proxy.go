package station

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/gorilla/websocket"
)

type wsProxySession struct {
	id      string
	conn    *websocket.Conn
	writeMu sync.Mutex
}

func (d *Daemon) openWSProxySession(req proto.WSProxyOpen, send func(proto.WSMessage) error) {
	sendClosed := func(reason string) {
		raw, _ := json.Marshal(proto.WSProxyClose{SessionID: req.SessionID, Reason: reason})
		_ = send(proto.WSMessage{Type: "ws_closed", Payload: raw})
	}
	if req.Port < 1 || req.Port > 65535 {
		sendClosed("invalid port")
		return
	}
	p := req.Path
	if p == "" {
		p = "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	wsURL := fmt.Sprintf("ws://127.0.0.1:%d%s", req.Port, p)
	if req.Query != "" {
		wsURL += "?" + req.Query
	}

	hdr := http.Header{}
	hdr.Set("Origin", fmt.Sprintf("http://localhost:%d", req.Port))
	for k, v := range req.Headers {
		lk := strings.ToLower(k)
		if lk == "sec-websocket-protocol" && v != "" {
			hdr.Set("Sec-WebSocket-Protocol", v)
		}
	}

	dialer := websocket.Dialer{HandshakeTimeout: 8 * time.Second}
	conn, _, err := dialer.Dial(wsURL, hdr)
	if err != nil {
		sendClosed(fmt.Sprintf("local ws port %d unreachable: %v", req.Port, err))
		return
	}

	sess := &wsProxySession{id: req.SessionID, conn: conn}
	d.wsProxyMu.Lock()
	if d.wsProxySessions == nil {
		d.wsProxySessions = make(map[string]*wsProxySession)
	}
	d.wsProxySessions[req.SessionID] = sess
	d.wsProxyMu.Unlock()

	defer func() {
		d.closeWSProxySession(req.SessionID)
	}()

	for {
		mt, data, err := conn.ReadMessage()
		if err != nil {
			sendClosed(err.Error())
			return
		}
		if mt != websocket.TextMessage && mt != websocket.BinaryMessage {
			continue
		}
		raw, _ := json.Marshal(proto.WSProxyFrame{
			SessionID:   req.SessionID,
			MessageType: mt,
			DataB64:     base64.StdEncoding.EncodeToString(data),
		})
		if err := send(proto.WSMessage{Type: "ws_out", Payload: raw}); err != nil {
			return
		}
	}
}

func (d *Daemon) writeWSProxySession(f proto.WSProxyFrame) {
	d.wsProxyMu.Lock()
	sess := d.wsProxySessions[f.SessionID]
	d.wsProxyMu.Unlock()
	if sess == nil {
		return
	}
	data, err := base64.StdEncoding.DecodeString(f.DataB64)
	if err != nil {
		return
	}
	mt := f.MessageType
	if mt != websocket.BinaryMessage {
		mt = websocket.TextMessage
	}
	sess.writeMu.Lock()
	defer sess.writeMu.Unlock()
	_ = sess.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_ = sess.conn.WriteMessage(mt, data)
}

func (d *Daemon) closeWSProxySession(sid string) {
	d.wsProxyMu.Lock()
	sess := d.wsProxySessions[sid]
	delete(d.wsProxySessions, sid)
	d.wsProxyMu.Unlock()
	if sess != nil {
		_ = sess.conn.Close()
	}
}

func (d *Daemon) closeAllWSProxySessions() {
	d.wsProxyMu.Lock()
	sessions := d.wsProxySessions
	d.wsProxySessions = make(map[string]*wsProxySession)
	d.wsProxyMu.Unlock()
	for _, s := range sessions {
		_ = s.conn.Close()
	}
}
