package herdr

import (
	"strings"
	"testing"
)

func TestExtractReplyAfterPrompt(t *testing.T) {
	snapshot := strings.Join([]string{
		"Old unrelated chat line 1",
		"> Old question about ssh",
		"Old answer line",
		"",
		"> [Topos message from studio-mac/claude (hop 1/6)]:",
		"Check Blender and Node availability on this machine.",
		"",
		"Blender 4.3 found at C:\\Program Files\\Blender",
		"Node v22.14.0 available in PATH.",
		"",
	}, "\n")

	prompt := "[Topos message from studio-mac/claude (hop 1/6)]:\nCheck Blender and Node availability on this machine."
	got := ExtractReplyAfterPrompt(snapshot, prompt)

	if strings.Contains(got, "Old unrelated") || strings.Contains(got, "Old question") {
		t.Fatalf("pre-prompt history leaked into reply: %q", got)
	}
	if !strings.Contains(got, "Blender 4.3") || !strings.Contains(got, "Node v22.14.0") {
		t.Fatalf("expected actual reply preserved, got: %q", got)
	}
}

func TestFormatPromptAck(t *testing.T) {
	raw := `{"id":"cli:agent:prompt","result":{"agent":{"agent":"claude","pane_id":"w4:p1","agent_status":"idle"}}}`
	got := formatPromptAck(raw, "w4:p1")
	if got != "Delivered to w4:p1 (claude · idle)" {
		t.Fatalf("unexpected prompt ack: %q", got)
	}
	if plain := formatPromptAck("ok", "w1:p1"); plain != "ok" {
		t.Fatalf("expected plain text passthrough, got %q", plain)
	}
}
