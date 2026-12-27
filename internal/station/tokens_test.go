package station

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTokenTrackerDedupAndIncremental(t *testing.T) {
	home := t.TempDir()
	mustWrite := func(rel, content string) string {
		t.Helper()
		full := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		return full
	}

	// Claude log with 3 identical streaming lines sharing the same message.id (must count ONCE!)
	claudeFile := mustWrite(".claude/projects/demo/s1.jsonl",
		`{"timestamp":"2026-12-27T04:00:00Z","message":{"id":"msg_1","model":"claude-opus-5-6","usage":{"input_tokens":10,"cache_read_input_tokens":5000,"cache_creation_input_tokens":200,"output_tokens":300}}}`+"\n"+
			`{"timestamp":"2026-12-27T04:00:00Z","message":{"id":"msg_1","model":"claude-opus-5-6","usage":{"input_tokens":10,"cache_read_input_tokens":5000,"cache_creation_input_tokens":200,"output_tokens":300}}}`+"\n"+
			`{"timestamp":"2026-12-27T04:00:01Z","message":{"id":"msg_1","model":"claude-opus-5-6","usage":{"input_tokens":10,"cache_read_input_tokens":5000,"cache_creation_input_tokens":200,"output_tokens":350}}}`+"\n")

	// Codex log: input_tokens (1000) includes cached_input_tokens (800) => uncached=200, cache_read=800
	mustWrite(".codex/sessions/2026/12/27/rollout-1.jsonl",
		`{"timestamp":"2026-12-27T04:05:00Z","type":"token_usage_record","payload":{"response_id":"resp_1","model":"gpt-6.3-astra","usage":{"input_tokens":1000,"cached_input_tokens":800,"cache_write_input_tokens":0,"output_tokens":120}}}`+"\n"+
			`{"timestamp":"2026-12-27T04:05:00Z","type":"token_usage_record","payload":{"response_id":"resp_1","model":"gpt-6.3-astra","usage":{"input_tokens":1000,"cached_input_tokens":800,"cache_write_input_tokens":0,"output_tokens":120}}}`+"\n")

	// Agy transcript log
	mustWrite(".gemini/antigravity-cli/brain/sess-1/.system_generated/logs/transcript.jsonl",
		`{"step_index":10,"created_at":"2026-12-27T04:10:00Z","model":"gemini-4-neon-high","input_tokens":400,"cache_read_tokens":20000,"output_tokens":150}`+"\n")

	tt := NewTokenTracker("mini", home)
	rep := tt.Collect(true)
	if len(rep.Buckets) != 3 {
		t.Fatalf("expected 3 buckets (claude/codex/agy), got %d: %+v", len(rep.Buckets), rep.Buckets)
	}

	byAgent := map[string]int64{}
	for _, b := range rep.Buckets {
		switch b.Agent {
		case "claude":
			if b.InputTokens != 10 || b.CacheRead != 5000 || b.CacheWrite != 200 || b.OutputTokens != 350 || b.Requests != 1 {
				t.Fatalf("unexpected claude bucket: %+v", b)
			}
		case "codex":
			if b.InputTokens != 200 || b.CacheRead != 800 || b.OutputTokens != 120 || b.Requests != 1 {
				t.Fatalf("unexpected codex bucket: %+v", b)
			}
		case "agy":
			if b.InputTokens != 400 || b.CacheRead != 20000 || b.OutputTokens != 150 || b.Requests != 1 {
				t.Fatalf("unexpected agy bucket: %+v", b)
			}
		}
		byAgent[b.Agent] = b.OutputTokens
	}

	// Append a new message to Claude log & reload tracker from disk cache: must scan ONLY new bytes!
	f, err := os.OpenFile(claudeFile, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.WriteString(`{"timestamp":"2026-12-27T04:20:00Z","message":{"id":"msg_2","model":"claude-opus-5-6","usage":{"input_tokens":5,"cache_read_input_tokens":1000,"cache_creation_input_tokens":0,"output_tokens":50}}}` + "\n")
	f.Close()

	tt2 := NewTokenTracker("mini", home)
	rep2 := tt2.Collect(true)
	for _, b := range rep2.Buckets {
		if b.Agent == "claude" {
			if b.OutputTokens != 400 || b.CacheRead != 6000 || b.Requests != 2 {
				t.Fatalf("incremental append failed: %+v", b)
			}
		}
	}
}
