package hub

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func openTestDB(t *testing.T) *DB {
	t.Helper()
	db, err := OpenDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("OpenDB failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestDBRejectsLocalMemory(t *testing.T) {
	db := openTestDB(t)
	_, err := db.UpsertMemory(proto.MemoryDoc{
		ID:      "secret",
		Scope:   "local",
		Title:   "Device Secret",
		Content: "must never enter Hub SQLite",
	})
	if err == nil {
		t.Fatal("expected Hub DB to reject scope=local memory")
	}
}

func TestDBProjectACLIsolation(t *testing.T) {
	db := openTestDB(t)

	if err := db.SetProjectACL(proto.ProjectACL{
		Project:      "home-only",
		AllowedNodes: []string{"studio-mac", "gpu-rig"},
	}); err != nil {
		t.Fatalf("SetProjectACL: %v", err)
	}

	if _, err := db.UpsertMemory(proto.MemoryDoc{
		ID:         "gpu-notes",
		Scope:      "project",
		Project:    "home-only",
		Title:      "GPU Pipeline",
		Content:    "Private to home mesh",
		OriginNode: "studio-mac",
	}); err != nil {
		t.Fatalf("UpsertMemory project: %v", err)
	}
	if _, err := db.UpsertMemory(proto.MemoryDoc{
		ID:         "global-note",
		Scope:      "shared",
		Title:      "Global Note",
		Content:    "Visible to all",
		OriginNode: "studio-mac",
	}); err != nil {
		t.Fatalf("UpsertMemory shared: %v", err)
	}

	// Whitelisted nodes receive both project + shared docs
	for _, node := range []string{"studio-mac", "gpu-rig"} {
		docs, err := db.ListMemories("project", "home-only", "", node)
		if err != nil {
			t.Fatalf("ListMemories(%s): %v", node, err)
		}
		if len(docs) != 1 || docs[0].ID != "gpu-notes" {
			t.Errorf("node %s expected 1 project doc, got %+v", node, docs)
		}
	}

	// Non-whitelisted node MUST be strictly isolated (0 project docs)
	blocked, err := db.ListMemories("project", "home-only", "", "work-laptop")
	if err != nil {
		t.Fatalf("ListMemories(work-laptop): %v", err)
	}
	if len(blocked) != 0 {
		t.Fatalf("ACL LEAK: work-laptop received %d restricted docs: %+v", len(blocked), blocked)
	}

	// Shared scope remains accessible to work-laptop
	sharedDocs, err := db.ListMemories("shared", "", "", "work-laptop")
	if err != nil || len(sharedDocs) != 1 || sharedDocs[0].ID != "global-note" {
		t.Fatalf("work-laptop should still see shared docs, got %+v (err=%v)", sharedDocs, err)
	}
}

func TestDBMetricsHistoryDownsampling(t *testing.T) {
	db := openTestDB(t)
	now := time.Now().UTC()
	for i := 180; i >= 0; i-- {
		m := proto.HardwareMetrics{
			Timestamp:  now.Add(-time.Duration(i) * time.Minute).Unix(),
			CPUPercent: float64(i % 100),
			MemPercent: 55,
			Disk:       proto.DiskInfo{FreeGB: 120},
			GPUs:       []proto.GPUInfo{{UtilPercent: 80, TempC: 66}},
		}
		if err := db.InsertMetric("gpu-rig", m); err != nil {
			t.Fatalf("InsertMetric: %v", err)
		}
	}

	pts, err := db.QueryHistory("gpu-rig", 6, 40)
	if err != nil {
		t.Fatalf("QueryHistory: %v", err)
	}
	if len(pts) != 40 {
		t.Fatalf("expected 40 downsampled points, got %d", len(pts))
	}
	for i := 1; i < len(pts); i++ {
		if pts[i].TS < pts[i-1].TS {
			t.Fatalf("history timestamps out of order at %d: %d < %d", i, pts[i].TS, pts[i-1].TS)
		}
	}
	if pts[0].GPUUtil != 80 || pts[0].GPUTempC != 66 {
		t.Errorf("expected GPU metrics preserved, got util=%.1f temp=%.1f", pts[0].GPUUtil, pts[0].GPUTempC)
	}
}

func TestDBTalkMessagesCRUD(t *testing.T) {
	db := openTestDB(t)
	now := time.Now().UTC()
	msg := proto.TalkMessage{
		ID:        "msg-1",
		Room:      "ops",
		FromNode:  "studio-mac",
		FromAgent: "claude",
		ToNode:    "work-laptop",
		ToAgent:   "pane-301",
		Content:   "Check latency",
		Status:    "pending_approval",
		Hops:      1,
		MaxHops:   6,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.UpsertTalkMessage(msg); err != nil {
		t.Fatalf("UpsertTalkMessage: %v", err)
	}
	got, err := db.GetTalkMessage("msg-1")
	if err != nil || got.Status != "pending_approval" {
		t.Fatalf("GetTalkMessage: got=%+v err=%v", got, err)
	}

	msg.Status = "done"
	msg.Reply = "p99 is 14ms"
	msg.UpdatedAt = now.Add(time.Second)
	if err := db.UpsertTalkMessage(msg); err != nil {
		t.Fatalf("UpsertTalkMessage update: %v", err)
	}
	got2, err := db.GetTalkMessage("msg-1")
	if err != nil || got2.Status != "done" || got2.Reply != "p99 is 14ms" {
		t.Fatalf("updated talk mismatch: %+v err=%v", got2, err)
	}
}

func TestDBFTS5SearchAndCJKFallback(t *testing.T) {
	db := openTestDB(t)
	_, _ = db.UpsertMemory(proto.MemoryDoc{
		ID:      "optix-guide",
		Scope:   "shared",
		Title:   "OptiX Raytracing Pipeline",
		Content: "OptiX CUDA kernel settings and RTX 4090 benchmark notes.",
	})
	_, _ = db.UpsertMemory(proto.MemoryDoc{
		ID:      "cn-notes",
		Scope:   "shared",
		Title:   "双机显卡协作笔记",
		Content: "家用双机通过白名单共享渲染配置，隔离工作电脑。",
	})

	// FTS5 prefix query with punctuation resilience
	hits, err := db.ListMemories("shared", "", `opti "ray*"`, "")
	if err != nil || len(hits) != 1 || hits[0].ID != "optix-guide" {
		t.Fatalf("FTS5 prefix query failed: got=%+v err=%v", hits, err)
	}

	// CJK substring fallback
	cjkHits, err := db.ListMemories("shared", "", "显卡协作", "")
	if err != nil || len(cjkHits) != 1 || cjkHits[0].ID != "cn-notes" {
		t.Fatalf("CJK search failed: got=%+v err=%v", cjkHits, err)
	}
}

func TestDBMemoryOptimisticLockConflictPreservation(t *testing.T) {
	db := openTestDB(t)

	v1, err := db.UpsertMemory(proto.MemoryDoc{
		ID:         "deploy-plan",
		Scope:      "shared",
		Title:      "Deploy Plan",
		Content:    "Step 1",
		OriginNode: "studio-mac",
	})
	if err != nil || v1.Revision != 1 {
		t.Fatalf("v1 unexpected: %+v err=%v", v1, err)
	}

	// Valid optimistic update (base_revision=1 -> rev 2)
	v2, err := db.UpsertMemory(proto.MemoryDoc{
		ID:           "deploy-plan",
		Scope:        "shared",
		Title:        "Deploy Plan",
		Content:      "Step 1 + Step 2 from studio-mac",
		BaseRevision: 1,
		OriginNode:   "studio-mac",
	})
	if err != nil || v2.Revision != 2 {
		t.Fatalf("v2 unexpected: %+v err=%v", v2, err)
	}

	// Stale concurrent update from gpu-rig (base_revision=1 != current rev 2)
	_, err = db.UpsertMemory(proto.MemoryDoc{
		ID:           "deploy-plan",
		Scope:        "shared",
		Title:        "Deploy Plan",
		Content:      "Conflicting edit from gpu-rig",
		BaseRevision: 1,
		OriginNode:   "gpu-rig",
	})
	var ce *MemoryConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("expected MemoryConflictError, got %v", err)
	}
	if ce.Current.Revision != 2 || !strings.Contains(ce.Current.Content, "Step 2") {
		t.Fatalf("winning doc was corrupted: %+v", ce.Current)
	}
	if !strings.HasPrefix(ce.ConflictCopy.ID, "deploy-plan-conflict-gpu-rig-") {
		t.Fatalf("unexpected conflict copy ID: %q", ce.ConflictCopy.ID)
	}

	// Both winning doc AND conflict copy exist in DB (zero data loss)
	docs, _ := db.ListMemories("shared", "", "", "")
	if len(docs) != 2 {
		t.Fatalf("expected 2 docs (winning + conflict copy), got %d", len(docs))
	}
}
