// Package term talks to the caller's terminal: it finds out what the terminal
// can draw, reads keys, and paces pictures to the speed of the line.
package term

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Special keys, as the Apple II sent them.
const (
	Left  = 0x08
	Down  = 0x0A
	Up    = 0x0B
	Right = 0x15
	Enter = 0x0D
	Esc   = 0x1B
)

// Caps is what the terminal answered.
type Caps struct {
	CTerm      int // SyncTERM's engine: its revision (1.329 is 1329), 0 if not
	JXL        bool
	Sixel      bool
	UTF8       bool
	Rows, Cols int
	CellW      int // pixels, 0 if unknown
	CellH      int
	Mode80     bool // DEC mode 80 was already set
	Replies    bool // it answers cursor position requests
}

// Term is one caller's terminal.
type Term struct {
	Caps
	w     io.Writer
	in    chan []byte
	err   error // the line is gone
	buf   []byte
	keys  []byte
	escAt time.Time
	cr    bool

	cpr     [][2]int // cursor position reports not looked at yet
	pending int      // pictures the terminal has not answered for
	sent    time.Time
}

// New starts reading r.
func New(r io.Reader, w io.Writer) *Term {
	t := &Term{w: w, in: make(chan []byte, 64)}
	go func() {
		defer close(t.in)
		for {
			b := make([]byte, 512)
			n, err := r.Read(b)
			if n > 0 {
				t.in <- b[:n]
			}
			if err != nil {
				return
			}
		}
	}()
	return t
}

// Gone reports whether the caller hung up.
func (t *Term) Gone() bool { return t.err != nil }

func (t *Term) Write(b []byte) {
	if t.err != nil || len(b) == 0 {
		return
	}
	if _, err := t.w.Write(b); err != nil {
		t.err = err
	}
}

func (t *Term) Print(format string, a ...any) { t.Write(fmt.Appendf(nil, format, a...)) }

// Poll takes in whatever has arrived, without waiting.
func (t *Term) Poll() {
	for {
		select {
		case b, ok := <-t.in:
			if !ok {
				if t.err == nil {
					t.err = io.EOF
				}
				t.parse()
				return
			}
			t.buf = append(t.buf, b...)
		default:
			t.parse()
			return
		}
	}
}

// Key is the next key typed, or -1.
func (t *Term) Key() int {
	if len(t.keys) == 0 {
		return -1
	}
	k := t.keys[0]
	t.keys = t.keys[1:]
	return int(k)
}

// WaitKey waits for a key, at most d; -1 if none came.
func (t *Term) WaitKey(d time.Duration) int {
	end := time.Now().Add(d)
	for {
		t.Poll()
		if k := t.Key(); k >= 0 {
			return k
		}
		if t.Gone() || time.Now().After(end) {
			return -1
		}
		time.Sleep(10 * time.Millisecond)
	}
}

const escWait = 120 * time.Millisecond

// parse splits the input into keys and the terminal's answers.
func (t *Term) parse() {
	for len(t.buf) > 0 {
		c := t.buf[0]
		if c != 0x1B {
			t.buf = t.buf[1:]
			wasCR := t.cr
			t.cr = c == '\r'
			switch {
			case wasCR && (c == '\n' || c == 0): // CR LF, telnet's CR NUL
			case c == '\n':
				t.key(Enter)
			case c == 0x7F || c == 0x08:
				t.key(Left)
			case c == 0 || c >= 0x80:
			default:
				t.key(c)
			}
			continue
		}
		if len(t.buf) == 1 {
			// Esc itself, or the start of something still on its way?
			if t.escAt.IsZero() {
				t.escAt = time.Now()
			}
			if time.Since(t.escAt) < escWait {
				return
			}
			t.escAt = time.Time{}
			t.buf = t.buf[1:]
			t.key(Esc)
			continue
		}
		n := t.escape()
		if n == 0 { // incomplete
			if t.escAt.IsZero() {
				t.escAt = time.Now()
			}
			if time.Since(t.escAt) < 5*escWait && len(t.buf) < 4096 {
				return
			}
			n = 1
			t.key(Esc)
		}
		t.escAt = time.Time{}
		t.buf = t.buf[n:]
	}
}

func (t *Term) key(k byte) {
	if len(t.keys) < 64 {
		t.keys = append(t.keys, k)
	}
}

// escape reads one sequence at the start of buf and returns its length, 0 if
// the rest has not come.
func (t *Term) escape() int {
	b := t.buf
	switch b[1] {
	case '[':
		for i := 2; i < len(b); i++ {
			if b[i] >= 0x40 && b[i] <= 0x7E {
				t.csi(string(b[2:i]), b[i])
				return i + 1
			}
		}
		return 0
	case 'O':
		if len(b) < 3 {
			return 0
		}
		t.csi("", b[2])
		return 3
	case 'P', '_', ']', '^', 'X': // a string: skip to ST
		for i := 2; i < len(b); i++ {
			if b[i] == 7 && b[1] == ']' {
				return i + 1
			}
			if b[i] == 0x1B && i+1 < len(b) && b[i+1] == '\\' {
				return i + 2
			}
		}
		return 0
	case 0x1B:
		t.key(Esc)
		return 1
	}
	t.key(Esc) // Esc, then a key typed quickly
	return 1
}

func nums(s string) []int {
	var out []int
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r < '0' || r > '9' }) {
		n, _ := strconv.Atoi(f)
		out = append(out, n)
	}
	return out
}

func (t *Term) csi(p string, final byte) {
	n := nums(p)
	has := func(v int, l []int) bool {
		for _, x := range l {
			if x == v {
				return true
			}
		}
		return false
	}
	switch final {
	case 'A':
		t.key(Up)
	case 'B':
		t.key(Down)
	case 'C':
		t.key(Right)
	case 'D':
		t.key(Left)
	case 'R':
		if len(n) == 2 {
			t.cpr = append(t.cpr, [2]int{n[0], n[1]})
			t.pending = max(0, t.pending-1)
		}
	case 'c':
		switch {
		case strings.HasPrefix(p, "="): // CTerm: 67;84;101;114;109;1;NNN
			if len(n) >= 7 && n[0] == 67 && n[1] == 84 {
				t.CTerm = n[5]*1000 + n[6]
			}
		case strings.HasPrefix(p, "<"):
			t.Sixel = t.Sixel || len(n) > 0 && has(4, n[1:])
		case strings.HasPrefix(p, "?"):
			t.Sixel = t.Sixel || len(n) > 0 && has(4, n[1:])
		}
	case 'n':
		if strings.HasPrefix(p, "=1;1") {
			t.JXL = true
		}
	case 't':
		if len(n) == 3 && n[0] == 6 {
			t.CellH, t.CellW = n[1], n[2]
		}
	case 'y':
		if strings.HasPrefix(p, "?80;") && len(n) == 2 {
			t.Mode80 = n[1] == 1 || n[1] == 3
		}
	}
}

// Detect asks the terminal what it is. It leaves the screen cleared.
func (t *Term) Detect() {
	t.Rows, t.Cols = 24, 80
	ask := func(q string, answers int, d time.Duration) bool {
		t.cpr = nil
		t.Print("%s", q)
		for end := time.Now().Add(d); time.Now().Before(end) && !t.Gone(); time.Sleep(10 * time.Millisecond) {
			t.Poll()
			if len(t.cpr) >= answers {
				return true
			}
		}
		return false
	}
	// How far does a three-byte UTF-8 character move the cursor? Then, how far
	// away is the bottom right corner?
	t.Replies = ask("\x1b[0m\x1b[2J\x1b[H\xe2\x96\x80\x1b[6n\r\x1b[K\x1b[999;999H\x1b[6n\x1b[H", 2, 4*time.Second)
	if len(t.cpr) > 0 {
		t.UTF8 = t.cpr[0][1] == 2
	}
	if t.Replies {
		t.Rows, t.Cols = t.cpr[1][0], t.cpr[1][1]
		ask("\x1b[c\x1b[<c\x1b[16t\x1b[6n", 1, 3*time.Second)
		if t.CTerm != 0 {
			ask("\x1b_SyncTERM:Q;JXL\x1b\\\x1b[6n", 1, 3*time.Second)
		}
		if t.Sixel {
			ask("\x1b[?80$p\x1b[6n", 1, 2*time.Second)
		}
	}
	if t.CellW < 4 || t.CellH < 6 {
		t.CellW, t.CellH = 0, 0
	}
	t.pending = 0
	t.keys = nil
	t.Print("\x1b[0m\x1b[2J\x1b[H")
}

// Ready reports whether the terminal has caught up with what it was sent, so
// that another picture will not pile up on a slow line.
func (t *Term) Ready() bool {
	if !t.Replies {
		return true
	}
	if t.pending > 1 && time.Since(t.sent) > 4*time.Second {
		t.pending = 0 // an answer went astray
	}
	return t.pending < 2
}

// Mark asks for an answer once everything sent so far has been drawn.
func (t *Term) Mark() {
	if t.Replies {
		t.Print("\x1b[6n")
		t.pending++
		t.sent = time.Now()
	}
}

var pipe = regexp.MustCompile(`\|[0-9]{2}`)

// Colour turns pipe colour codes (|00-|23) into ANSI.
func Colour(s string) string {
	return pipe.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.Atoi(m[1:])
		dos := [8]int{0, 4, 2, 6, 1, 5, 3, 7}
		switch {
		case n < 8:
			return fmt.Sprintf("\x1b[0;3%dm", dos[n])
		case n < 16:
			return fmt.Sprintf("\x1b[0;1;3%dm", dos[n-8])
		case n < 24:
			return fmt.Sprintf("\x1b[4%dm", dos[n-16])
		}
		return m
	})
}
