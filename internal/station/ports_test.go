package station

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestParseLsofAndNetstatPorts(t *testing.T) {
	lsofOut := `COMMAND   PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME
node    12345 snow   21u  IPv4 0x1234      0t0  TCP 127.0.0.1:5173 (LISTEN)
python3 23456 snow    4u  IPv6 0x5678      0t0  TCP [::1]:8000 (LISTEN)
toposd  34567 snow    5u  IPv4 0x9999      0t0  TCP *:9400 (LISTEN)
`
	got := parseLsofPorts(lsofOut)
	if len(got) != 3 {
		t.Fatalf("expected 3 lsof rows, got %d: %+v", len(got), got)
	}
	if got[0].Port != 5173 || got[0].Process != "node" || got[0].PID != 12345 {
		t.Fatalf("unexpected first lsof port: %+v", got[0])
	}
	if got[1].Port != 8000 || got[1].Process != "python3" {
		t.Fatalf("unexpected second lsof port: %+v", got[1])
	}

	netstatOut := `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    127.0.0.1:5173         0.0.0.0:0              LISTENING       8842
  TCP    0.0.0.0:3000           0.0.0.0:0              LISTENING       4410
  TCP    127.0.0.1:5173         127.0.0.1:54112        ESTABLISHED     8842
`
	winGot := parseNetstatPorts(netstatOut)
	if len(winGot) != 2 {
		t.Fatalf("expected 2 LISTENING rows, got %d: %+v", len(winGot), winGot)
	}
	if winGot[0].Port != 5173 || winGot[0].PID != 8842 {
		t.Fatalf("unexpected first netstat port: %+v", winGot[0])
	}
}

func TestProxyLocalHTTP(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<h1>Hello " + r.URL.Path + "?" + r.URL.RawQuery + "</h1>"))
	}))
	defer ts.Close()

	u, _ := url.Parse(ts.URL)
	port, _ := strconv.Atoi(u.Port())

	resp, err := proxyLocalHTTP(context.Background(), proto.HTTPProxyReq{
		Port:   port,
		Method: http.MethodGet,
		Path:   "/app",
		Query:  "x=1",
	})
	if err != nil {
		t.Fatalf("proxyLocalHTTP failed: %v", err)
	}
	if resp.Status != 200 {
		t.Fatalf("expected 200, got %d", resp.Status)
	}
	body, err := base64.StdEncoding.DecodeString(resp.BodyB64)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "<h1>Hello /app?x=1</h1>" {
		t.Fatalf("unexpected proxied body: %q", string(body))
	}
}
