package station

import (
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/SnowWarri0r/topos/internal/proto"
)

func TestSanitizeUploadFilename(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"../../etc/passwd.sh", "passwd.sh"},
		{"Screenshot 2026-12-23.PNG", "Screenshot-2026-12-23.png"},
		{"photo.webp", "photo.webp"},
		{"需求文档 2026.pdf", "需求文档-2026.pdf"},
		{"archive.tar.gz", "archive.tar.gz"},
		{"C:\\Users\\demo\\report.xlsx", "report.xlsx"},
		{"   ", "upload.bin"},
	}
	for _, tc := range cases {
		if got := sanitizeUploadFilename(tc.in); got != tc.want {
			t.Errorf("sanitizeUploadFilename(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSaveUploadedImage(t *testing.T) {
	// Redirect HOME to TempDir so uploads never pollute user's real ~/.topos/uploads
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)
	t.Setenv("USERPROFILE", tmpHome)

	payload := []byte("fake-png-bytes-12345")
	b64 := "data:image/png;base64," + base64.StdEncoding.EncodeToString(payload)

	resp, err := saveUploadedImage(proto.AgentUploadReq{
		Filename: "error shot.png",
		DataB64:  b64,
	})
	if err != nil {
		t.Fatalf("saveUploadedImage failed: %v", err)
	}
	if resp.Size != int64(len(payload)) || !strings.HasSuffix(resp.Path, "error-shot.png") {
		t.Fatalf("unexpected upload resp: %+v", resp)
	}
	got, err := os.ReadFile(resp.Path)
	if err != nil || string(got) != string(payload) {
		t.Fatalf("saved file mismatch: got=%q err=%v", string(got), err)
	}

	if _, err := saveUploadedImage(proto.AgentUploadReq{Filename: "x.png", DataB64: ""}); err == nil {
		t.Error("expected error on empty base64 payload")
	}
}
