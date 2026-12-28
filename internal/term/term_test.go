package term

import (
	"io"
	"testing"
	"time"
)

func TestKeysAndReplies(t *testing.T) {
	r, w := io.Pipe()
	tm := New(r, io.Discard)
	for _, s := range []string{"a\r\n\x1b[", "A\x1bOD\x7f", "\x1b[=67;84;101;114;109;1;332c\x1b[<0;2;4;7c", "\x1b[=1;1-n\x1b[6;16;8t\x1b[?80;1$y", "b\x1b"} {
		_, _ = w.Write([]byte(s))
	}
	want := []int{'a', Enter, Up, Left, Left, 'b', Esc}
	for i, k := range want {
		if g := tm.WaitKey(time.Second); g != k {
			t.Fatalf("key %d: %d, want %d", i, g, k)
		}
	}
	if tm.CTerm != 1332 || !tm.Sixel || !tm.JXL || tm.CellW != 8 || tm.CellH != 16 || !tm.Mode80 {
		t.Fatalf("%+v", tm.Caps)
	}
}
