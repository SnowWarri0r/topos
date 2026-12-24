package station

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestListNodeFilesRecentAndBrowse(t *testing.T) {
	tmp := t.TempDir()
	// Create nested artifacts & noise dirs
	mustWrite := func(rel string, data []byte, mtime time.Time) {
		t.Helper()
		full := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, data, 0o644); err != nil {
			t.Fatal(err)
		}
		_ = os.Chtimes(full, mtime, mtime)
	}

	now := time.Now()
	mustWrite("renders/demo.mp4", []byte("fake-mp4-bytes"), now.Add(-1*time.Minute))
	mustWrite("docs/shot.png", []byte("fake-png"), now.Add(-2*time.Minute))
	mustWrite("report.md", []byte("# Hello"), now.Add(-3*time.Minute))
	mustWrite("src/main.go", []byte("package main"), now.Add(-30*time.Second))
	mustWrite("node_modules/pkg/ignored.png", []byte("ignore"), now)
	mustWrite(".git/ignored.md", []byte("ignore"), now)

	// Recent + media filter should only return demo.mp4 then shot.png
	resp, err := listNodeFiles(context.Background(), proto.FileListReq{
		Dir:    tmp,
		Mode:   "recent",
		Filter: "media",
	})
	if err != nil {
		t.Fatalf("listNodeFiles recent media: %v", err)
	}
	if len(resp.Entries) != 2 {
		t.Fatalf("expected 2 media files, got %d: %+v", len(resp.Entries), resp.Entries)
	}
	if resp.Entries[0].Name != "demo.mp4" || resp.Entries[0].Kind != "video" {
		t.Fatalf("expected newest video first, got %+v", resp.Entries[0])
	}
	if resp.Entries[1].Name != "shot.png" || resp.Entries[1].Kind != "image" {
		t.Fatalf("expected shot.png second, got %+v", resp.Entries[1])
	}

	// Recent + artifacts filter includes markdown too, still excludes .go and node_modules
	resp2, err := listNodeFiles(context.Background(), proto.FileListReq{
		Dir:    tmp,
		Mode:   "recent",
		Filter: "artifacts",
	})
	if err != nil {
		t.Fatalf("listNodeFiles recent artifacts: %v", err)
	}
	if len(resp2.Entries) != 3 {
		t.Fatalf("expected 3 artifacts, got %d: %+v", len(resp2.Entries), resp2.Entries)
	}

	// Browse mode returns directories first then root files
	resp3, err := listNodeFiles(context.Background(), proto.FileListReq{
		Dir:  tmp,
		Mode: "browse",
	})
	if err != nil {
		t.Fatalf("listNodeFiles browse: %v", err)
	}
	if len(resp3.Entries) == 0 || !resp3.Entries[0].IsDir {
		t.Fatalf("expected dirs first in browse mode, got %+v", resp3.Entries)
	}
	if resp3.ParentDir == "" {
		t.Fatalf("expected non-empty ParentDir for temp dir")
	}
}

func TestReadNodeFileChunkRange(t *testing.T) {
	tmp := t.TempDir()
	p := filepath.Join(tmp, "clip.mp4")
	payload := []byte("0123456789abcdefghijklmnopqrstuvwxyz")
	if err := os.WriteFile(p, payload, 0o644); err != nil {
		t.Fatal(err)
	}

	// MetaOnly
	meta, err := readNodeFileChunk(proto.FileReadReq{Path: p, MetaOnly: true})
	if err != nil {
		t.Fatalf("MetaOnly failed: %v", err)
	}
	if meta.Size != int64(len(payload)) || meta.Mime != "video/mp4" || meta.DataB64 != "" {
		t.Fatalf("unexpected meta: %+v", meta)
	}

	// Range slice
	chunk, err := readNodeFileChunk(proto.FileReadReq{Path: p, Offset: 10, Length: 6})
	if err != nil {
		t.Fatalf("range read failed: %v", err)
	}
	got, err := base64.StdEncoding.DecodeString(chunk.DataB64)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abcdef" {
		t.Fatalf("expected 'abcdef', got %q", string(got))
	}

	// Reject directory
	if _, err := readNodeFileChunk(proto.FileReadReq{Path: tmp}); err == nil {
		t.Fatalf("expected error when reading a directory")
	}
}
