package tmux

import (
	"reflect"
	"testing"
)

func TestTargetPrefixHelpers(t *testing.T) {
	if !IsTarget("tmux:%12") {
		t.Fatal("expected IsTarget(tmux:%12) = true")
	}
	if IsTarget("w8:p1") {
		t.Fatal("expected IsTarget(w8:p1) = false")
	}
	if got := StripTarget("tmux:%12"); got != "%12" {
		t.Fatalf("StripTarget = %q, want %%12", got)
	}
}

func TestParsePanesOutput(t *testing.T) {
	raw := "" +
		"%1\tdev\t1\tbackend\tnode\t/home/user/api\tClaude Code\t1\n" +
		"%2\tdev\t2\tshader\tcodex\t/home/user/shader\tcodex\t0\n" +
		"%3\tops\t0\tshell\tzsh\t/home/user\tserver\t1\n" +
		"%4\tml\t1\taider\tpython3\t/home/user/ml\taider --model\t0\n"

	agents := parsePanesOutput("linux-box", raw)
	if len(agents) != 4 {
		t.Fatalf("expected 4 panes, got %d", len(agents))
	}

	if agents[0].PaneID != "tmux:%1" || agents[0].Agent != "claude" || agents[0].Status != "working" || agents[0].WorkspaceLabel != "dev" || !agents[0].Focused {
		t.Errorf("unexpected pane 0: %+v", agents[0])
	}
	if agents[1].PaneID != "tmux:%2" || agents[1].Agent != "codex" || agents[1].WorkspaceNum != 2 {
		t.Errorf("unexpected pane 1: %+v", agents[1])
	}
	if agents[2].PaneID != "tmux:%3" || agents[2].Agent != "tmux" || agents[2].Status != "idle" {
		t.Errorf("unexpected pane 2: %+v", agents[2])
	}
	if agents[3].PaneID != "tmux:%4" || agents[3].Agent != "aider" || agents[3].Status != "working" {
		t.Errorf("unexpected pane 3: %+v", agents[3])
	}
}

func TestBuildCaptureArgs(t *testing.T) {
	gotVisible := buildCaptureArgs("tmux:%5", 100, "visible", "ansi")
	wantVisible := []string{"capture-pane", "-p", "-t", "%5", "-e"}
	if !reflect.DeepEqual(gotVisible, wantVisible) {
		t.Errorf("visible args = %v, want %v", gotVisible, wantVisible)
	}

	gotRecent := buildCaptureArgs("tmux:%5", 300, "recent-unwrapped", "ansi")
	wantRecent := []string{"capture-pane", "-p", "-t", "%5", "-e", "-J", "-S", "-300"}
	if !reflect.DeepEqual(gotRecent, wantRecent) {
		t.Errorf("recent-unwrapped args = %v, want %v", gotRecent, wantRecent)
	}

	gotText := buildCaptureArgs("tmux:%5", 80, "recent", "text")
	wantText := []string{"capture-pane", "-p", "-t", "%5", "-S", "-80"}
	if !reflect.DeepEqual(gotText, wantText) {
		t.Errorf("recent text args = %v, want %v", gotText, wantText)
	}
}

func TestMapTmuxKey(t *testing.T) {
	cases := map[string]string{
		"enter":      "Enter",
		"ctrl+enter": "C-Enter",
		"shift+tab":  "BTab",
		"alt+m":      "M-m",
		"up":         "Up",
		"down":       "Down",
		"left":       "Left",
		"right":      "Right",
		"tab":        "Tab",
		"esc":        "Escape",
		"ctrl+c":     "C-c",
		"y":          "y",
	}
	for in, want := range cases {
		if got := mapTmuxKey(in); got != want {
			t.Errorf("mapTmuxKey(%q) = %q, want %q", in, got, want)
		}
	}
}
