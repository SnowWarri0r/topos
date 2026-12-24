package station

import "testing"

func TestParseSGRWheelSequence(t *testing.T) {
	dir, n, ok := parseSGRWheelSequence([]byte("\x1b[<64;40;12M\x1b[<64;40;12M\x1b[<64;40;12M"))
	if !ok || dir != "up" || n != 3 {
		t.Fatalf("expected up/3, got dir=%q n=%d ok=%v", dir, n, ok)
	}

	dir, n, ok = parseSGRWheelSequence([]byte("\x1b[<65;10;10M"))
	if !ok || dir != "down" || n != 1 {
		t.Fatalf("expected down/1, got dir=%q n=%d ok=%v", dir, n, ok)
	}

	if _, _, ok := parseSGRWheelSequence([]byte("ls -la\r")); ok {
		t.Fatal("plain text must not match SGR wheel sequence")
	}
}
