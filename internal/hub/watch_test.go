package hub

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestWatchDebounceAndRichDeepLink(t *testing.T) {
	type captured struct {
		Title   string
		Body    string
		Click   string
		Actions string
		Tags    string
	}
	var mu sync.Mutex
	var sent []captured

	mockNtfy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		sent = append(sent, captured{
			Title:   r.Header.Get("Title"),
			Body:    string(b),
			Click:   r.Header.Get("Click"),
			Actions: r.Header.Get("Actions"),
			Tags:    r.Header.Get("Tags"),
		})
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer mockNtfy.Close()

	srv, err := NewServer(Config{
		ListenAddr: ":0",
		Token:      "tok",
		Demo:       true,
		Alert: AlertConfig{
			NtfyURL: mockNtfy.URL,
			UIURL:   "http://10.100.0.1:9400",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	srv.watchSettle = 5 * time.Second

	// Toggle watch via HTTP API on demo pane-101
	h := srv.Routes()
	req := httptest.NewRequest(http.MethodPost, "/api/watches", bytes.NewBufferString(`{"node":"studio-mac","pane":"pane-101","enabled":true}`))
	req.Header.Set("Authorization", "Bearer tok")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("watch POST status=%d body=%s", rec.Code, rec.Body.String())
	}
	var res map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &res)
	if res["watched"] != true {
		t.Fatalf("expected watched=true, got %+v", res)
	}

	t0 := time.Now()
	working := []proto.AgentInfo{{NodeName: "studio-mac", PaneID: "pane-101", Agent: "claude", WorkspaceLabel: "topos", Status: "working"}}
	idle := []proto.AgentInfo{{NodeName: "studio-mac", PaneID: "pane-101", Agent: "claude", WorkspaceLabel: "topos", Status: "idle"}}
	blocked := []proto.AgentInfo{{NodeName: "studio-mac", PaneID: "pane-101", Agent: "claude", WorkspaceLabel: "topos", Status: "blocked"}}

	// 1. Working -> brief 2s idle flicker -> working again: MUST NOT notify
	srv.evaluateWatches("studio-mac", working, t0)
	srv.evaluateWatches("studio-mac", idle, t0.Add(2*time.Second))
	srv.evaluateWatches("studio-mac", working, t0.Add(4*time.Second))
	time.Sleep(80 * time.Millisecond)
	mu.Lock()
	if len(sent) != 0 {
		t.Fatalf("expected 0 alerts on brief idle flicker, got %d: %+v", len(sent), sent)
	}
	mu.Unlock()

	// 2. Working -> settled idle (>= 5s): MUST notify Done with Click & Artifacts actions
	srv.evaluateWatches("studio-mac", idle, t0.Add(6*time.Second))
	srv.evaluateWatches("studio-mac", idle, t0.Add(12*time.Second))

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(sent)
		mu.Unlock()
		if n >= 1 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	mu.Lock()
	if len(sent) != 1 {
		mu.Unlock()
		t.Fatalf("expected 1 Done alert, got %d", len(sent))
	}
	doneMsg := sent[0]
	mu.Unlock()

	if !strings.Contains(doneMsg.Title, "Done") || !strings.Contains(doneMsg.Title, "topos") {
		t.Fatalf("unexpected Done title: %q", doneMsg.Title)
	}
	if !strings.Contains(doneMsg.Click, "http://10.100.0.1:9400/agents?open=studio-mac%2Fpane-101") {
		t.Fatalf("unexpected Click URL: %q", doneMsg.Click)
	}
	if !strings.Contains(doneMsg.Actions, "view=art") {
		t.Fatalf("expected Artifacts action button, got %q", doneMsg.Actions)
	}

	// 3. Transition to blocked: fires immediately without waiting for settle
	srv.evaluateWatches("studio-mac", blocked, t0.Add(15*time.Second))
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(sent)
		mu.Unlock()
		if n >= 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(sent) != 2 {
		t.Fatalf("expected 2 alerts total (Done + Needs Input), got %d", len(sent))
	}
	if !strings.Contains(sent[1].Title, "Needs Input") {
		t.Fatalf("unexpected blocked title: %q", sent[1].Title)
	}
}
