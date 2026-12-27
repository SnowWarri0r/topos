package hub

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/gorilla/websocket"
)

func (s *Server) handleNodePorts(w http.ResponseWriter, r *http.Request, nodeName string) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET required"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	raw, err := s.callStation(ctx, nodeName, "net.ports", map[string]any{})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(raw)
}

var (
	htmlAttrRootRe = regexp.MustCompile(`(?i)(\b(?:src|href|action|poster|data-src)\s*=\s*["'])(/[^/"'][^"']*["'])`)
	jsImportRootRe = regexp.MustCompile(`(\b(?:from|import)\s*\(?\s*["'])(/[^/"'][^"']*["'])`)
	cssUrlRootRe   = regexp.MustCompile(`(?i)(url\(\s*["']?)(/[^/"')][^"')]*["']?\s*\))`)
)

func rewritePreviewHTML(body, prefix string) string {
	// Rewrite root-relative src/href/action & inline ES module imports
	out := htmlAttrRootRe.ReplaceAllStringFunc(body, func(m string) string {
		sub := htmlAttrRootRe.FindStringSubmatch(m)
		if len(sub) != 3 || strings.HasPrefix(sub[2], prefix+"/") {
			return m
		}
		return sub[1] + prefix + sub[2]
	})
	out = jsImportRootRe.ReplaceAllStringFunc(out, func(m string) string {
		sub := jsImportRootRe.FindStringSubmatch(m)
		if len(sub) != 3 || strings.HasPrefix(sub[2], prefix+"/") {
			return m
		}
		return sub[1] + prefix + sub[2]
	})
	// Inject <base href="/preview/node/port/"> if absent so relative assets resolve reliably
	low := strings.ToLower(out)
	if !strings.Contains(low, "<base ") {
		baseTag := fmt.Sprintf(`<base href="%s/">`, prefix)
		if idx := strings.Index(low, "<head>"); idx >= 0 {
			out = out[:idx+6] + baseTag + out[idx+6:]
		} else if idx := strings.Index(low, "<head "); idx >= 0 {
			if closeIdx := strings.IndexByte(low[idx:], '>'); closeIdx >= 0 {
				pos := idx + closeIdx + 1
				out = out[:pos] + baseTag + out[pos:]
			}
		}
	}
	return out
}

func rewritePreviewJS(body, prefix string) string {
	return jsImportRootRe.ReplaceAllStringFunc(body, func(m string) string {
		sub := jsImportRootRe.FindStringSubmatch(m)
		if len(sub) != 3 || strings.HasPrefix(sub[2], prefix+"/") {
			return m
		}
		return sub[1] + prefix + sub[2]
	})
}

func rewritePreviewCSS(body, prefix string) string {
	return cssUrlRootRe.ReplaceAllStringFunc(body, func(m string) string {
		sub := cssUrlRootRe.FindStringSubmatch(m)
		if len(sub) != 3 || strings.HasPrefix(sub[2], prefix+"/") {
			return m
		}
		return sub[1] + prefix + sub[2]
	})
}

func (s *Server) handlePortPreview(w http.ResponseWriter, r *http.Request) {
	// URL shape: /preview/{node}/{port}[/rest...]
	trimmed := strings.TrimPrefix(r.URL.Path, "/preview/")
	parts := strings.SplitN(trimmed, "/", 3)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		http.Error(w, "invalid preview path; expected /preview/{node}/{port}/", http.StatusBadRequest)
		return
	}
	nodeName := parts[0]
	port, err := strconv.Atoi(parts[1])
	if err != nil || port < 1 || port > 65535 {
		http.Error(w, "invalid port", http.StatusBadRequest)
		return
	}
	prefix := fmt.Sprintf("/preview/%s/%d", nodeName, port)

	// Normalize /preview/{node}/{port} -> /preview/{node}/{port}/
	if len(parts) == 2 {
		target := prefix + "/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}

	subPath := "/" + parts[2]
	if websocket.IsWebSocketUpgrade(r) {
		s.handlePortPreviewWS(w, r, nodeName, port, subPath)
		return
	}
	var bodyB64 string
	if r.Body != nil {
		rawBody, _ := io.ReadAll(io.LimitReader(r.Body, 8<<20))
		if len(rawBody) > 0 {
			bodyB64 = base64.StdEncoding.EncodeToString(rawBody)
		}
	}

	hdrs := make(map[string]string)
	for k, vals := range r.Header {
		if len(vals) == 0 {
			continue
		}
		lk := strings.ToLower(k)
		if lk == "cookie" || lk == "authorization" || lk == "host" || lk == "accept-encoding" {
			continue
		}
		hdrs[k] = vals[0]
	}

	ctx, cancel := context.WithTimeout(r.Context(), 25*time.Second)
	defer cancel()

	rawResp, err := s.callStation(ctx, nodeName, "net.http_proxy", proto.HTTPProxyReq{
		Port:    port,
		Method:  r.Method,
		Path:    subPath,
		Query:   r.URL.RawQuery,
		Headers: hdrs,
		BodyB64: bodyB64,
	})
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = fmt.Fprintf(w, `<!doctype html><html><body style="background:#090b10;color:#e5e7eb;font-family:system-ui,sans-serif;padding:32px"><h3>Preview Unavailable (%s:%d)</h3><pre style="color:#f87171;white-space:pre-wrap">%s</pre></body></html>`,
			nodeName, port, err.Error())
		return
	}

	var resp proto.HTTPProxyResp
	if err := json.Unmarshal(rawResp, &resp); err != nil {
		http.Error(w, "malformed proxy response", http.StatusBadGateway)
		return
	}
	bodyBytes, err := base64.StdEncoding.DecodeString(resp.BodyB64)
	if err != nil {
		http.Error(w, "invalid proxy body encoding", http.StatusBadGateway)
		return
	}

	contentType := ""
	for k, v := range resp.Headers {
		if strings.EqualFold(k, "Content-Type") {
			contentType = v
		}
		if strings.EqualFold(k, "Location") && strings.HasPrefix(v, "/") && !strings.HasPrefix(v, "//") && !strings.HasPrefix(v, prefix+"/") {
			v = prefix + v
		}
		w.Header().Set(k, v)
	}
	w.Header().Set("Referrer-Policy", "no-referrer")

	lowCT := strings.ToLower(contentType)
	switch {
	case strings.Contains(lowCT, "text/html"):
		bodyBytes = []byte(rewritePreviewHTML(string(bodyBytes), prefix))
	case strings.Contains(lowCT, "javascript") || strings.Contains(lowCT, "ecmascript"):
		bodyBytes = []byte(rewritePreviewJS(string(bodyBytes), prefix))
	case strings.Contains(lowCT, "text/css"):
		bodyBytes = []byte(rewritePreviewCSS(string(bodyBytes), prefix))
	}

	status := resp.Status
	if status <= 0 {
		status = http.StatusOK
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(bodyBytes)))
	w.WriteHeader(status)
	_, _ = w.Write(bodyBytes)
}

func (s *Server) handlePortPreviewWS(w http.ResponseWriter, r *http.Request, nodeName string, port int, subPath string) {
	s.mu.RLock()
	st, ok := s.nodes[nodeName]
	var sc *stationConn
	if ok && st.Online {
		sc = st.Conn
	}
	s.mu.RUnlock()
	if sc == nil {
		http.Error(w, "station offline", http.StatusBadGateway)
		return
	}

	var respHeader http.Header
	if protoHdr := r.Header.Get("Sec-WebSocket-Protocol"); protoHdr != "" {
		firstProto := strings.TrimSpace(strings.Split(protoHdr, ",")[0])
		if firstProto != "" {
			respHeader = http.Header{"Sec-WebSocket-Protocol": []string{firstProto}}
		}
	}
	ws, err := s.upgrader.Upgrade(w, r, respHeader)
	if err != nil {
		return
	}
	defer ws.Close()

	wsCtx, wsCancel := context.WithCancel(r.Context())
	defer wsCancel()

	sid := randID()
	sink := make(chan proto.WSMessage, 128)
	s.wsProxyMu.Lock()
	s.wsProxySinks[sid] = sink
	s.wsProxyMu.Unlock()

	closeStationWS := sync.OnceFunc(func() {
		raw, _ := json.Marshal(proto.WSProxyClose{SessionID: sid})
		_ = sc.Send(proto.WSMessage{Type: "ws_close", Payload: raw})
	})
	defer func() {
		wsCancel()
		closeStationWS()
		s.wsProxyMu.Lock()
		delete(s.wsProxySinks, sid)
		s.wsProxyMu.Unlock()
	}()

	hdrs := map[string]string{}
	if protoHdr := r.Header.Get("Sec-WebSocket-Protocol"); protoHdr != "" {
		hdrs["Sec-WebSocket-Protocol"] = protoHdr
	}
	openRaw, _ := json.Marshal(proto.WSProxyOpen{
		SessionID: sid,
		Port:      port,
		Path:      subPath,
		Query:     r.URL.RawQuery,
		Headers:   hdrs,
	})
	if err := sc.Send(proto.WSMessage{Type: "ws_open", Payload: openRaw}); err != nil {
		return
	}

	var writeMu sync.Mutex
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case msg := <-sink:
				switch msg.Type {
				case "ws_out":
					var f proto.WSProxyFrame
					if json.Unmarshal(msg.Payload, &f) == nil {
						data, err := base64.StdEncoding.DecodeString(f.DataB64)
						if err != nil {
							continue
						}
						mt := f.MessageType
						if mt != websocket.BinaryMessage {
							mt = websocket.TextMessage
						}
						writeMu.Lock()
						_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second))
						err = ws.WriteMessage(mt, data)
						writeMu.Unlock()
						if err != nil {
							return
						}
					}
				case "ws_closed":
					return
				}
			case <-wsCtx.Done():
				return
			}
		}
	}()

	for {
		mt, data, err := ws.ReadMessage()
		if err != nil {
			break
		}
		if mt != websocket.TextMessage && mt != websocket.BinaryMessage {
			continue
		}
		raw, _ := json.Marshal(proto.WSProxyFrame{
			SessionID:   sid,
			MessageType: mt,
			DataB64:     base64.StdEncoding.EncodeToString(data),
		})
		if err := sc.Send(proto.WSMessage{Type: "ws_in", Payload: raw}); err != nil {
			break
		}
	}
	wsCancel()
	closeStationWS()
	<-done
}
