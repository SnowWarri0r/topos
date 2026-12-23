package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestSanitizeID(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Hello World!", "hello-world"},
		{"../../etc/passwd", "etc-passwd"},
		{"my_proj-01", "my_proj-01"},
		{"  ---Trim Me---  ", "trim-me"},
	}
	for _, tc := range cases {
		if got := SanitizeID(tc.in); got != tc.want {
			t.Errorf("SanitizeID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := SanitizeID("   "); !strings.HasPrefix(got, "note-") {
		t.Errorf("SanitizeID(blank) = %q, want note-* fallback", got)
	}
}

func TestStoreScopesAndRoundTrip(t *testing.T) {
	root := t.TempDir()
	st, err := NewStore(root, "studio-mac")
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}

	ts := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	docs := []proto.MemoryDoc{
		{ID: "local-note", Scope: "local", Title: "Local Only", Content: "Secret on studio-mac", UpdatedAt: ts},
		{ID: "shared-note", Scope: "shared", Title: "Shared Rule", Content: "Shared everywhere", UpdatedAt: ts.Add(time.Minute)},
		{ID: "proj-note", Scope: "project", Project: "shader-lab", Title: "Shader Pipeline", Content: "OptiX config", UpdatedAt: ts.Add(2 * time.Minute)},
	}
	for _, d := range docs {
		if _, err := st.Write(d); err != nil {
			t.Fatalf("Write(%s) failed: %v", d.ID, err)
		}
	}

	// Verify physical directory layout
	for _, rel := range []string{
		"local/local-note.md",
		"shared/shared-note.md",
		"projects/shader-lab/proj-note.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("expected file %s to exist: %v", rel, err)
		}
	}

	// Verify list & frontmatter round-trip
	all, err := st.List("all", "")
	if err != nil || len(all) != 3 {
		t.Fatalf("List(all) got %d docs (err=%v), want 3", len(all), err)
	}
	// Sorted newest first
	if all[0].ID != "proj-note" || all[0].Project != "shader-lab" || all[0].Title != "Shader Pipeline" || all[0].Revision != 1 {
		t.Errorf("unexpected first doc: %+v", all[0])
	}
	if !strings.Contains(all[0].Content, "OptiX config") {
		t.Errorf("unexpected content: %q", all[0].Content)
	}

	// Updating an existing doc increments its revision in frontmatter
	updated, err := st.Write(proto.MemoryDoc{ID: "proj-note", Scope: "project", Project: "shader-lab", Title: "Shader Pipeline", Content: "Updated OptiX config", UpdatedAt: ts.Add(3 * time.Minute)})
	if err != nil || updated.Revision != 2 {
		t.Fatalf("expected revision=2 on rewrite, got %+v err=%v", updated, err)
	}

	// Query filter
	filtered, err := st.List("local", "secret")
	if err != nil || len(filtered) != 1 || filtered[0].NodeName != "studio-mac" {
		t.Fatalf("List(local, secret) unexpected: %+v, err=%v", filtered, err)
	}

	// Delete & idempotent re-delete
	if err := st.Delete("project", "shader-lab", "proj-note"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if err := st.Delete("project", "shader-lab", "proj-note"); err != nil {
		t.Fatalf("idempotent Delete failed: %v", err)
	}
	after, _ := st.List("project", "")
	if len(after) != 0 {
		t.Errorf("expected 0 project docs after delete, got %d", len(after))
	}
}

func TestStoreValidation(t *testing.T) {
	st, err := NewStore(t.TempDir(), "node-a")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Write(proto.MemoryDoc{Scope: "invalid", Title: "x", Content: "y"}); err == nil {
		t.Error("expected error for invalid scope")
	}
	if _, err := st.Write(proto.MemoryDoc{Scope: "project", Project: "  ", Title: "x", Content: "y"}); err == nil {
		t.Error("expected error for missing project name")
	}
}
