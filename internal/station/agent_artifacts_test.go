package station

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestCollectAgentArtifactsIsolationAcrossSessions(t *testing.T) {
	home := t.TempDir()
	mustWrite := func(rel string, data string) string {
		t.Helper()
		full := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return full
	}

	// Session A (agy): owns brain/sess-a artifacts + scratch image
	mustWrite(".gemini/antigravity-cli/brain/sess-a/report.md", "# Session A Report")
	mustWrite(".gemini/antigravity-cli/brain/sess-a/report.md.metadata.json", `{"ignore":true}`)
	mustWrite(".gemini/antigravity-cli/brain/sess-a/scratch/preview.png", "png-data")
	mustWrite(".gemini/antigravity-cli/brain/sess-a/.tempmediaStorage/dup.png", "dup-ignore")
	extA := mustWrite("proj-a/demo.mp4", "mp4-data")
	mustWrite(".gemini/antigravity-cli/brain/sess-a/.system_generated/logs/transcript.jsonl",
		`{"msg":"Rendered video at `+filepath.ToSlash(extA)+` and checked `+filepath.ToSlash(filepath.Join(home, ".claude/CLAUDE.md"))+`"}`)

	// Session B (agy): different session in the SAME cwd=$HOME — must NOT leak into Session A!
	mustWrite(".gemini/antigravity-cli/brain/sess-b/secret-b.png", "png-b")
	mustWrite("unrelated-in-home.png", "should-not-appear")

	// Noise files that should never show up
	mustWrite(".claude/CLAUDE.md", "system instructions")

	respA, err := collectAgentArtifactsWithHome(context.Background(), home, proto.AgentArtifactsReq{
		PaneID:    "w1:p1",
		Agent:     "agy",
		SessionID: "sess-a",
		Cwd:       home,
		Filter:    "artifacts",
	}, nil)
	if err != nil {
		t.Fatalf("collectAgentArtifacts agy: %v", err)
	}
	if respA.SessionDir == "" {
		t.Fatalf("expected SessionDir for agy sess-a")
	}

	names := map[string]string{}
	for _, e := range respA.Entries {
		names[e.Name] = e.Source
	}
	if names["report.md"] != "brain" {
		t.Fatalf("expected report.md from brain, got %+v", names)
	}
	if names["preview.png"] != "scratch" {
		t.Fatalf("expected preview.png from scratch, got %+v", names)
	}
	if names["demo.mp4"] != "session" {
		t.Fatalf("expected demo.mp4 from session log, got %+v", names)
	}
	if _, leaked := names["secret-b.png"]; leaked {
		t.Fatalf("session B artifact leaked into session A: %+v", names)
	}
	if _, leaked := names["unrelated-in-home.png"]; leaked {
		t.Fatalf("unrelated home file leaked into session A: %+v", names)
	}
	if _, leaked := names["dup.png"]; leaked {
		t.Fatalf(".tempmediaStorage duplicate leaked: %+v", names)
	}
	if _, leaked := names["CLAUDE.md"]; leaked {
		t.Fatalf("CLAUDE.md noise leaked: %+v", names)
	}
}

func TestCollectClaudeAndCodexSessionArtifacts(t *testing.T) {
	home := t.TempDir()
	mustWrite := func(rel string, data string) string {
		t.Helper()
		full := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
		return full
	}

	// Claude session log pointing to a specific project image (plus Claude memory noise to filter out)
	claudeImg := mustWrite("video-proj/frame01.png", "png-bytes")
	claudeMem := mustWrite(".claude/projects/demo/memory/MEMORY.md", "private memory")
	mustWrite(".claude/projects/demo/cl-sess-1.jsonl",
		`{"text":"Saved `+filepath.ToSlash(claudeImg)+` and read `+filepath.ToSlash(claudeMem)+`"}`)

	respC, err := collectAgentArtifactsWithHome(context.Background(), home, proto.AgentArtifactsReq{
		PaneID:    "w2:p1",
		Agent:     "claude",
		SessionID: "cl-sess-1",
		Cwd:       home,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(respC.Entries) != 1 || respC.Entries[0].Name != "frame01.png" {
		t.Fatalf("expected only frame01.png for claude session, got %+v", respC.Entries)
	}

	// Codex session log
	codexHtml := mustWrite("game-proj/preview.html", "<h1>ok</h1>")
	mustWrite(".codex/sessions/2026/12/24/rollout-2026-12-24-cdx-999.jsonl",
		`{"output":"wrote `+filepath.ToSlash(codexHtml)+`"}`)

	respX, err := collectAgentArtifactsWithHome(context.Background(), home, proto.AgentArtifactsReq{
		PaneID:    "w3:p1",
		Agent:     "codex",
		SessionID: "cdx-999",
		Cwd:       home,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(respX.Entries) != 1 || respX.Entries[0].Name != "preview.html" {
		t.Fatalf("expected only preview.html for codex session, got %+v", respX.Entries)
	}
}
