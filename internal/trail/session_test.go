package trail

import (
	"os"
	"sort"
	"strings"
	"testing"
)

func TestTopTenMerge(t *testing.T) {
	dir := t.TempDir()
	add := func(name, pts string) {
		s := NewSession(Options{DataDir: dir})
		s.inGame = true
		var hi TopTen
		toptenRead(&s.p, hi[:])
		copy(hi[1:], hi[:9])
		hi[0] = [3]string{name, pts, "Trail guide"}
		// another node finishes while this player types a name
		if name == "Ann" {
			o := NewSession(Options{DataDir: dir})
			o.inGame = true
			var h2 TopTen
			toptenRead(&o.p, h2[:])
			copy(h2[1:], h2[:9])
			h2[0] = [3]string{"Bob", "9000", "Trail guide"}
			toptenWrite(&o.p, h2[:])
			o.save(1)
		}
		toptenWrite(&s.p, hi[:])
		s.save(1)
	}
	add("Ann", "8000")
	s := NewSession(Options{DataDir: dir})
	var hi TopTen
	toptenRead(&s.p, hi[:])
	if hi[0][0] != "Bob" || hi[1][0] != "Ann" || hi[2][0] != "Stephen Meek" {
		t.Fatalf("got %v", hi)
	}
	if l, _ := os.ReadDir(dir); len(l) != 1 {
		t.Fatalf("files left behind: %v", l)
	}
}

func TestGlyphsReadBack(t *testing.T) {
	s := NewSession(Options{})
	s.m.load(nil, "FONT", s.m.ram[0x6BEB:], 0x7024-0x6BEB)
	ampHook(&s.m)
	ampHsp(&s.m, 2, 0)
	shPrint(&s.sh, "What is your choice? \r")
	read := func() string {
		var b [280]byte
		for _, g := range s.Glyphs() {
			if g.Y < 8 {
				b[g.X] = g.Ch
			}
		}
		return strings.ReplaceAll(string(b[:]), "\x00", "")
	}
	if got := read(); got != "Whatisyourchoice?" {
		t.Fatalf("read %q", got)
	}
	ampTake(&s.m, 0, 0, 100, 20, 12288)
	ampBox(&s.m, 0, 0, 100, 20, 3)
	if got := read(); strings.Contains(got, "What") {
		t.Fatalf("covered text is still read: %q", got)
	}
	ampPut(&s.m, 0, 0, 12288)
	if got := read(); got != "Whatisyourchoice?" {
		t.Fatalf("restored text is not read: %q", got)
	}
}

// Without the sysop's level, Ctrl-A must not reach the main menu.
func TestManagementIsForSysops(t *testing.T) {
	s := NewSession(Options{})
	if s.Key(1); s.KeyPending() {
		t.Fatal("Ctrl-A got through")
	}
}

// Typing, rubbing out and retyping must not lose the letters before.
func TestGlyphsWhileTyping(t *testing.T) {
	var s *Session
	keys := []byte("65\x087\r")
	s = NewSession(Options{Idle: func() {
		if len(keys) > 0 && !s.KeyPending() {
			s.Key(keys[0])
			keys = keys[1:]
		}
		var b []byte
		for _, g := range s.Glyphs() {
			if !g.Cursor && g.Ch != ' ' {
				b = append(b, g.Ch)
			}
		}
		if n := len("Howmany?"); len(b) < n {
			t.Fatalf("letters lost: %q", b)
		}
	}})
	s.m.load(nil, "FONT", s.m.ram[0x6BEB:], 0x7024-0x6BEB)
	ampHook(&s.m)
	ampHsp(&s.m, 2, 0)
	shPrint(&s.sh, "How many? ")
	var out string
	shInp(&s.sh, 3, "-09", 1, &out, 8)
	n := 0
	for _, g := range s.Glyphs() {
		if g.Ch == '6' || g.Ch == '7' {
			n++
		}
	}
	if out != "67" || n != 2 {
		t.Fatalf("typed %q, %d digits seen", out, n)
	}
}

// lines reads the text of the page back, a line for each row of letters.
func lines(s *Session) string {
	_, glyphs := s.Text()
	sort.Slice(glyphs, func(i, j int) bool {
		a, b := glyphs[i], glyphs[j]
		return a.Y < b.Y || a.Y == b.Y && a.X < b.X
	})
	var b strings.Builder
	for i, g := range glyphs {
		if i > 0 && g.Y != glyphs[i-1].Y {
			b.WriteByte('\n')
		}
		b.WriteByte(g.Ch)
	}
	return b.String()
}

// A message over the "How many days" box takes that box's place, and leaves no
// pieces of it or of the words round it.
func TestBoxOverBox(t *testing.T) {
	s := NewSession(Options{})
	m, sh := &s.m, &s.sh
	m.load(nil, "FONT", m.ram[0x6BEB:], 0x7024-0x6BEB)
	ampHook(m)
	ampHsp(m, 2, 0)
	ampCo(m, 0, 66)
	shPrint(sh, "You may:\r")
	ampCo(m, 30, 100)
	shPrint(sh, "3. Look at map\r")
	clean := append([]byte(nil), s.Page()...)
	shBox(sh, 40, 60, 240, 88)
	shPrint(sh, "How many days would you like to rest? \r")
	if got := lines(s); strings.Contains(got, "You") || !strings.Contains(got, "Howmany") {
		t.Fatalf("under a box:\n%s", got)
	}
	for _, name := range []string{"Zeke", "Christopher"} {
		sh.goff = 10
		trailscrBox700(sh, name+" has a fever.")
		got := lines(s)
		if !strings.Contains(got, name+"hasafever.") || strings.Contains(got, "many") || !strings.Contains(got, "Lookatmap") {
			t.Fatalf("over the box:\n%s", got)
		}
		page, _ := s.Text()
		b := s.boxes[len(s.boxes)-1]
		for y := 0; y < 192; y++ {
			for c := 0; c < 40; c++ {
				// only words of the clean page may be missing, nothing may be added
				if v := page[int(hiresRow(y))+c]; !b.has(c, y) && v&^clean[int(hiresRow(y))+c]&0x7F != 0 {
					t.Fatalf("something is left at column %d, row %d", c, y)
				}
			}
		}
		shRestore(sh)
	}
}
