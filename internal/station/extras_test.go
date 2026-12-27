package station

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
	"github.com/gorilla/websocket"
)

func TestBuildWoLMagicPacket(t *testing.T) {
	pkt, err := buildWoLMagicPacket("AA-BB-CC-DD-EE-FF")
	if err != nil {
		t.Fatal(err)
	}
	if len(pkt) != 102 {
		t.Fatalf("expected 102 bytes, got %d", len(pkt))
	}
	for i := 0; i < 6; i++ {
		if pkt[i] != 0xFF {
			t.Fatalf("byte %d = %x want FF", i, pkt[i])
		}
	}
	wantMAC := []byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF}
	for i := 0; i < 16; i++ {
		if !bytes.Equal(pkt[6+i*6:6+(i+1)*6], wantMAC) {
			t.Fatalf("repetition %d mismatch", i)
		}
	}
	if _, err := buildWoLMagicPacket("not-a-mac"); err == nil {
		t.Fatalf("expected error on invalid MAC")
	}
}

func TestSaveIncomingFileSanitizesPath(t *testing.T) {
	tmp := t.TempDir()
	resp, err := saveIncomingFile(proto.FileSaveReq{
		Filename: "../../evil/report.txt",
		DestDir:  tmp,
		DataB64:  base64.StdEncoding.EncodeToString([]byte("hello world")),
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Filename != "report.txt" || filepath.Dir(resp.Path) != tmp {
		t.Fatalf("path traversal not sanitized: %+v", resp)
	}
	data, err := os.ReadFile(resp.Path)
	if err != nil || string(data) != "hello world" {
		t.Fatalf("unexpected saved content: %q err=%v", string(data), err)
	}
}

func TestWSProxySessionEcho(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			mt, msg, err := c.ReadMessage()
			if err != nil {
				return
			}
			_ = c.WriteMessage(mt, append([]byte("echo:"), msg...))
		}
	}))
	defer ts.Close()

	u, _ := url.Parse(ts.URL)
	port, _ := strconv.Atoi(u.Port())

	d := &Daemon{wsProxySessions: make(map[string]*wsProxySession)}
	outCh := make(chan proto.WSMessage, 8)
	go d.openWSProxySession(proto.WSProxyOpen{
		SessionID: "ws-1",
		Port:      port,
		Path:      "/",
	}, func(m proto.WSMessage) error {
		outCh <- m
		return nil
	})

	// Wait for session registration
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		d.wsProxyMu.Lock()
		_, ok := d.wsProxySessions["ws-1"]
		d.wsProxyMu.Unlock()
		if ok {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}

	d.writeWSProxySession(proto.WSProxyFrame{
		SessionID:   "ws-1",
		MessageType: websocket.TextMessage,
		DataB64:     base64.StdEncoding.EncodeToString([]byte("ping")),
	})

	select {
	case msg := <-outCh:
		if msg.Type != "ws_out" {
			t.Fatalf("expected ws_out, got %s", msg.Type)
		}
		var f proto.WSProxyFrame
		_ = json.Unmarshal(msg.Payload, &f)
		decoded, _ := base64.StdEncoding.DecodeString(f.DataB64)
		if string(decoded) != "echo:ping" {
			t.Fatalf("expected echo:ping, got %q", string(decoded))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for ws_out")
	}
	d.closeWSProxySession("ws-1")
}
