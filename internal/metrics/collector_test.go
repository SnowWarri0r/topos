package metrics

import "testing"

func TestCleanMountLabel(t *testing.T) {
	if got := cleanMountLabel(`C:\`, "windows"); got != "C:" {
		t.Errorf("windows mount = %q, want C:", got)
	}
	if got := cleanMountLabel("/System/Volumes/Data", "darwin"); got != "/" {
		t.Errorf("darwin data volume = %q, want /", got)
	}
	if got := cleanMountLabel("/mnt/data", "linux"); got != "/mnt/data" {
		t.Errorf("linux mount = %q, want /mnt/data", got)
	}
}

func TestShouldSkipPartition(t *testing.T) {
	if shouldSkipPartition(`D:\`, "NTFS", "windows") {
		t.Error("should not skip Windows NTFS fixed drive D:")
	}
	if !shouldSkipPartition("/System/Volumes/VM", "apfs", "darwin") {
		t.Error("should skip macOS VM volume")
	}
	if !shouldSkipPartition("/snap/core/123", "squashfs", "linux") {
		t.Error("should skip linux squashfs snap mount")
	}
	if shouldSkipPartition("/mnt/storage", "ext4", "linux") {
		t.Error("should keep real linux ext4 mount")
	}
}
