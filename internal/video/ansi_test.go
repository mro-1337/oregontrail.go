package video

import (
	"strings"
	"testing"
)

func say(x, y int, s string) (out []Text) {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' {
			out = append(out, Text{X: x + 8*i, Y: y, W: 6, H: 8, Ch: s[i]})
		}
	}
	return out
}

func rowsOf(text []Text) string {
	scr := Render(make([]uint8, AppleW*AppleH), text, Mode{})
	var b strings.Builder
	for y := range scr {
		l := make([]byte, Cols)
		for x := range l {
			l[x] = scr[y][x].Ch
		}
		b.WriteString(strings.TrimRight(string(l), " ") + "\n")
	}
	return strings.Trim(b.String(), "\n")
}

// Lines 9 to 11 pixels apart are neighbours; 18 to 22 is one blank line.
func TestNoRowsSkipped(t *testing.T) {
	for pitch := 8; pitch <= 11; pitch++ {
		for top := 0; top < 20; top++ {
			var text []Text
			want := ""
			for i := 0; i < 12 && top+i*pitch < 180; i++ {
				text = append(text, say(0, top+i*pitch, string(rune('a'+i))+" line")...)
				want += string(rune('a'+i)) + " line\n"
			}
			if got := rowsOf(text) + "\n"; got != want {
				t.Fatalf("pitch %d top %d:\n%s", pitch, top, got)
			}
		}
	}
	got := rowsOf(append(say(0, 20, "one"), say(0, 38, "two")...))
	if got != "one\n\ntwo" {
		t.Fatalf("blank line: %q", got)
	}
}

func TestColumns(t *testing.T) {
	var text []Text
	for i, l := range []string{"1. Oxen          30.00 per ox", "3. Ammunition     3.00 per box", "6. Wagon tongues 15.00 per tongue"} {
		text = append(text, say(10, 40+9*i, l)...)
	}
	text = append(text, say(0, 80, "You have $610.60 to spend.  Which number?")...)
	got := strings.Split(rowsOf(text), "\n")
	a, b, c := strings.Index(got[0], "30.00"), strings.Index(got[1], "3.00"), strings.Index(got[2], "15.00")
	if a < 0 || b != a+1 || c != a {
		t.Fatalf("columns at %d %d %d:\n%s", a, b, c, strings.Join(got, "\n"))
	}
	if last := got[len(got)-1]; last != "You have $610.60 to spend.  Which number?" {
		t.Fatalf("sentence broken: %q", last)
	}
}
