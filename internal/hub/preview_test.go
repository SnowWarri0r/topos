package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestPreviewPathRewritingAndProxy(t *testing.T) {
	prefix := "/preview/studio-mac/5173"

	html := `<html><head><link rel="stylesheet" href="/assets/app.css"></head><body><script type="module" src="/src/main.ts"></script><img src="//cdn.example.com/a.png"></body></html>`
	gotHTML := rewritePreviewHTML(html, prefix)
	if !strings.Contains(gotHTML, `<base href="/preview/studio-mac/5173/">`) {
		t.Fatalf("missing injected base tag: %s", gotHTML)
	}
	if !strings.Contains(gotHTML, `href="/preview/studio-mac/5173/assets/app.css"`) {
		t.Fatalf("css href not rewritten: %s", gotHTML)
	}
	if !strings.Contains(gotHTML, `src="/preview/studio-mac/5173/src/main.ts"`) {
		t.Fatalf("script src not rewritten: %s", gotHTML)
	}
	if !strings.Contains(gotHTML, `src="//cdn.example.com/a.png"`) {
		t.Fatalf("protocol-relative URL should remain untouched: %s", gotHTML)
	}

	js := `import "/@vite/client"; import { x } from "/src/app.js";`
	gotJS := rewritePreviewJS(js, prefix)
	if !strings.Contains(gotJS, `import "/preview/studio-mac/5173/@vite/client"`) || !strings.Contains(gotJS, `from "/preview/studio-mac/5173/src/app.js"`) {
		t.Fatalf("JS imports not rewritten: %s", gotJS)
	}

	css := `body{background:url("/img/bg.png");}`
	gotCSS := rewritePreviewCSS(css, prefix)
	if !strings.Contains(gotCSS, `url("/preview/studio-mac/5173/img/bg.png")`) {
		t.Fatalf("CSS url not rewritten: %s", gotCSS)
	}

	// End-to-end demo server test for /api/nodes/{node}/ports and /preview/{node}/{port}/
	srv := newTestDemoServer(t, "tok", nil)
	h := srv.Routes()

	reqPorts := httptest.NewRequest(http.MethodGet, "/api/nodes/studio-mac/ports", nil)
	reqPorts.Header.Set("Authorization", "Bearer tok")
	recPorts := httptest.NewRecorder()
	h.ServeHTTP(recPorts, reqPorts)
	if recPorts.Code != http.StatusOK {
		t.Fatalf("ports status=%d body=%s", recPorts.Code, recPorts.Body.String())
	}
	var ports proto.PortListResp
	if err := json.Unmarshal(recPorts.Body.Bytes(), &ports); err != nil || len(ports.Ports) < 2 {
		t.Fatalf("unexpected demo ports: %+v err=%v", ports, err)
	}

	// Missing trailing slash redirects to /preview/studio-mac/5173/
	reqRedir := httptest.NewRequest(http.MethodGet, "/preview/studio-mac/5173", nil)
	reqRedir.Header.Set("Authorization", "Bearer tok")
	recRedir := httptest.NewRecorder()
	h.ServeHTTP(recRedir, reqRedir)
	if recRedir.Code != http.StatusFound || recRedir.Header().Get("Location") != "/preview/studio-mac/5173/" {
		t.Fatalf("expected 302 redirect, got %d loc=%q", recRedir.Code, recRedir.Header().Get("Location"))
	}

	// Proxied JS rewrites module imports
	reqJS := httptest.NewRequest(http.MethodGet, "/preview/studio-mac/5173/hello.js", nil)
	reqJS.Header.Set("Authorization", "Bearer tok")
	recJS := httptest.NewRecorder()
	h.ServeHTTP(recJS, reqJS)
	if recJS.Code != http.StatusOK || !strings.Contains(recJS.Body.String(), "/preview/studio-mac/5173/src/mod.js") {
		t.Fatalf("unexpected proxied JS: code=%d body=%s", recJS.Code, recJS.Body.String())
	}
}

func TestTalkApprovalNtfyActions(t *testing.T) {
	a := NewAlerter(AlertConfig{UIURL: "http://10.100.0.1:9400"})
	actions := a.TalkApprovalActions("abc123")
	if !strings.Contains(actions, "http, Approve, http://10.100.0.1:9400/api/talk/abc123/approve, method=POST, clear=true") {
		t.Fatalf("unexpected approve action: %q", actions)
	}
	if !strings.Contains(actions, "http, Deny, http://10.100.0.1:9400/api/talk/abc123/deny, method=POST, clear=true") {
		t.Fatalf("unexpected deny action: %q", actions)
	}
}
