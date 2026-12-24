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

func TestParseNvidiaGPUProcs(t *testing.T) {
	csv := "1234, /usr/bin/python3, 4096\n5678, C:\\Windows\\dwm.exe, [N/A]\n9999, /usr/bin/blender, 8192\n"
	got := parseNvidiaComputeCSV(csv)
	if len(got) != 2 || got[0].Name != "blender" || got[0].GPUMemMB != 8192 {
		t.Fatalf("unexpected CSV GPU procs: %+v", got)
	}

	table := "|    0   N/A  N/A    12345      C+G   C:\\Program Files\\Blender\\blender.exe       11420MiB |\n|    0   N/A  N/A     6789      C     /usr/bin/python3                             2048MiB |\n"
	got2 := parseNvidiaSMITable(table)
	if len(got2) != 2 || got2[0].Name != "blender.exe" || got2[0].GPUMemMB != 11420 {
		t.Fatalf("unexpected table GPU procs: %+v", got2)
	}
}
