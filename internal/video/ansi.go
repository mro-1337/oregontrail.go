package video

import (
	"fmt"
	"image/color"
	"sort"
	"strings"
)

// Text is one letter of the game's own text, found on the page.
type Text struct {
	X, Y, W, H               int // its cell, in 280 x 192 pixels
	Ch                       byte
	Inverse, Centred, Cursor bool
	Layer                    int // letters of different layers are never one line
}

// ANSI screens are 80 x 24 characters. Pictures are half blocks (80 x 48
// pixels), and the game's text is real text on top.
const (
	Cols = 80
	Rows = 24
)

// Cell is one character of an ANSI screen. Ch is CP437; Fg and Bg are indices
// of VGA, or 24-bit colours in true colour mode.
type Cell struct {
	Ch     byte
	Fg, Bg uint32
}

// Screen is a whole ANSI screen.
type Screen [Rows][Cols]Cell

// Mode says what the terminal's text attributes can do.
type Mode struct {
	TrueColour bool // 24-bit SGR
	BrightBg   bool // sixteen background colours
	UTF8       bool // else CP437
}

const (
	upper = 0xDF
	lower = 0xDC
	full  = 0xDB
	shade = 0xB1
)

// VGA is the sixteen-colour text palette, in ANSI order (1 is red).
var VGA = [16]color.RGBA{
	{0, 0, 0, 255}, {170, 0, 0, 255}, {0, 170, 0, 255}, {170, 85, 0, 255},
	{0, 0, 170, 255}, {170, 0, 170, 255}, {0, 170, 170, 255}, {170, 170, 170, 255},
	{85, 85, 85, 255}, {255, 85, 85, 255}, {85, 255, 85, 255}, {255, 255, 85, 255},
	{85, 85, 255, 255}, {255, 85, 255, 255}, {85, 255, 255, 255}, {255, 255, 255, 255},
}

type rgb struct{ r, g, b int }

// Render draws a decoded page (AppleW x AppleH) and its text.
func Render(pix []uint8, text []Text, mode Mode) *Screen {
	// take the letters off the picture
	work := make([]uint8, len(pix))
	copy(work, pix)
	for _, t := range text {
		c := uint8(0)
		if t.Inverse {
			c = 1
		}
		for y := max(t.Y-1, 0); y < min(t.Y+t.H+1, AppleH); y++ {
			row := work[y*AppleW:]
			for x := max(2*t.X-1, 0); x < min(2*(t.X+t.W)+3, AppleW); x++ {
				underline := !t.Inverse && y == t.Y+t.H && (y+1 == AppleH || pix[(y+1)*AppleW+x] == 0 || row[x] > 1)
				if y >= t.Y && y < t.Y+t.H || underline {
					row[x] = c
				}
			}
		}
	}
	// The game's panels stop a pixel or two short of the right edge, which would
	// make the last column a ragged one: run them on to the edge.
	for y := 0; y < AppleH; y++ {
		row := work[y*AppleW:][:AppleW]
		for x := AppleW - 6; x < AppleW; x++ {
			if row[x] == 0 && row[x-1] == row[x-3] {
				row[x] = row[x-1]
			}
		}
		for x := 2; x >= 0; x-- { // and the shifted colours start late
			if row[x] == 0 && row[x+1] == row[x+3] {
				row[x] = row[x+1]
			}
		}
	}
	var half [Rows * 2][Cols]rgb
	for y := range half {
		for x := range half[y] {
			var s rgb
			for j := 0; j < 4; j++ {
				for _, p := range work[(y*4+j)*AppleW+x*7:][:7] {
					c := Palette[p]
					s.r += int(c.R)
					s.g += int(c.G)
					s.b += int(c.B)
				}
			}
			// thin lines and dither average out dark: lift them
			lift := func(v int) int { return min(255, v/28*3/2) }
			half[y][x] = rgb{lift(s.r), lift(s.g), lift(s.b)}
		}
	}
	scr := &Screen{}
	white := mode.pick(rgb{255, 255, 255})
	paper := white
	if !mode.TrueColour && !mode.BrightBg {
		paper = 7 // the brightest background there is
	}
	var col [Rows * 2][Cols]uint32
	for y := range half {
		for x := range half[y] {
			col[y][x] = mode.pick(half[y][x])
		}
	}
	// Where the edge of a bar or panel crosses a half row there would be a dim
	// stripe along it. Give that half row to whichever has more of it.
	edge := func(x, y int) int { // lit lines, if the rest are black
		n := 0
		for j := 0; j < 4; j++ {
			lit := 0
			for _, p := range work[(y*4+j)*AppleW+x*7:][:7] {
				if p != 0 {
					lit++
				}
			}
			if lit > 0 && lit < 6 {
				return 0
			}
			n += lit / 6
		}
		if n > 2 {
			return 0 // as good as solid
		}
		return n
	}
	was := col
	for y := range half {
		for x := 0; x < Cols; {
			e, n := edge(x, y), x+1
			for e > 0 && n < Cols && edge(n, y) == e {
				n++
			}
			if e == 2 && n-x >= 5 || e == 1 && n-x >= 12 {
				for ; x < n; x++ {
					for _, v := range []int{y - 1, y + 1} {
						if v < 0 || v >= Rows*2 || was[v][x] == 0 {
							continue
						}
						if e == 1 {
							col[y][x] = 0
						} else if edge(x, v) == 0 {
							col[y][x] = was[v][x]
						}
					}
				}
			}
			x = n
		}
	}
	// The border of a message box is three lines, so there is always a half row
	// with two of them or more: make that one white, whatever the rest is.
	border := func(x, y int) bool {
		n := 0
		for j := 0; j < 4; j++ {
			lit := 0
			for _, p := range work[(y*4+j)*AppleW+x*7:][:7] {
				if p == 1 {
					lit++
				}
			}
			n += lit / 7
		}
		return n >= 2
	}
	for y := range half {
		for x := 0; x < Cols; {
			n := x
			for n < Cols && border(n, y) {
				n++
			}
			if n-x >= 12 {
				for ; x < n; x++ {
					col[y][x] = white
				}
			}
			x = n + 1
		}
	}
	// How badly a line of text would sit in a row: what its cells would cover
	// that is not its own background.
	cost := func(ts []Text, row int) int {
		back := uint32(0)
		if ts[0].Inverse {
			back = white
		}
		lo, hi := Cols, 0
		for _, t := range ts {
			lo, hi = min(lo, t.X*2/7), max(hi, (t.X+t.W)*2/7+1)
		}
		n := 0
		for x := lo; x < min(hi, Cols); x++ {
			for h := 2 * row; h < 2*row+2; h++ {
				if col[h][x] != back {
					n++
				}
			}
		}
		return n
	}
	lines := layout(text, cost)
	if paper != white {
		// White that has text on it takes the shade the text can have behind
		// it, as far as the white reaches; white in pictures stays bright.
		var todo [][2]int
		touch := func(x, y int) {
			if x >= 0 && x < Cols && y >= 0 && y < Rows*2 && col[y][x] == white {
				col[y][x] = paper
				todo = append(todo, [2]int{x, y})
			}
		}
		for _, l := range lines {
			for i := 0; l.inverse && i < len(l.s); i++ {
				touch(l.col+i, 2*l.row)
				touch(l.col+i, 2*l.row+1)
			}
		}
		for len(todo) > 0 {
			c := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			touch(c[0]-1, c[1])
			touch(c[0]+1, c[1])
			touch(c[0], c[1]-1)
			touch(c[0], c[1]+1)
		}
	}
	for y := range scr {
		for x := range scr[y] {
			scr[y][x] = mode.block(col[2*y][x], col[2*y+1][x])
		}
	}
	for _, l := range lines {
		for i := 0; i < len(l.s); i++ {
			if x := l.col + i; x >= 0 && x < Cols && l.row >= 0 && l.row < Rows {
				c := Cell{l.s[i], white, 0}
				if l.inverse {
					c.Fg, c.Bg = 0, paper
				}
				scr[l.row][x] = c
			}
		}
	}
	return scr
}

// pick is the nearest colour the terminal has.
func (m Mode) pick(c rgb) uint32 {
	if m.TrueColour {
		return uint32(c.r)<<16 | uint32(c.g)<<8 | uint32(c.b)
	}
	best, bd := 0, 1<<30
	for i, v := range VGA {
		if i == 11 {
			continue // the Apple has no yellow: it would be orange meeting white
		}
		dr, dg, db := c.r-int(v.R), c.g-int(v.G), c.b-int(v.B)
		if d := 3*dr*dr + 6*dg*dg + db*db*2; d < bd {
			best, bd = i, d
		}
	}
	return uint32(best)
}

// block shows two pixels, a over b, in one character.
func (m Mode) block(a, b uint32) Cell {
	any := m.TrueColour || m.BrightBg
	switch {
	case a == b && (any || a < 8):
		return Cell{' ', 7, a}
	case a == b:
		return Cell{full, a, 0}
	case any || b < 8:
		return Cell{upper, a, b}
	case a < 8:
		return Cell{lower, b, a}
	}
	return Cell{upper, a, b & 7} // two bright colours: the lower one is dimmed
}

type line struct {
	row, col int
	s        []byte
	inverse  bool
}

// layout puts the text, drawn on a 35-character screen, on 80 columns. Each
// run of words starts where it did (centred ones stay centred, labels and
// amounts that were flush right stay so) with its letters closed up.
func layout(text []Text, cost func([]Text, int) int) []line {
	// Each message box is laid out by itself: its lines have nothing to do with
	// those beside it.
	layers := map[int]map[int][]Text{}
	order := []int{}
	for _, t := range text {
		if t.Ch != ' ' {
			if layers[t.Layer] == nil {
				layers[t.Layer] = map[int][]Text{}
				order = append(order, t.Layer)
			}
			layers[t.Layer][t.Y] = append(layers[t.Layer][t.Y], t)
		}
	}
	sort.Ints(order) // the top one's last, over the rest
	var out []line
	for _, l := range order {
		out = append(out, layoutLayer(layers[l], cost)...)
	}
	return out
}

func layoutLayer(rows map[int][]Text, cost func([]Text, int) int) []line {
	at := textRows(rows, cost)
	// Columns: places where words begin on at least two lines after a gap.
	column := map[int]int{}
	for _, ts := range rows {
		sort.Slice(ts, func(i, j int) bool {
			return ts[i].X < ts[j].X
		})
		for i := range ts {
			if i == 0 || ts[i].X-(ts[i-1].X+ts[i-1].W) > 20 {
				column[ts[i].X]++
			}
		}
	}
	// Numbers flush right in a column start a few letters in: count those
	// letters, 8 pixels each, from where the longest number starts.
	number := func(t Text) bool { return t.Ch == '$' || t.Ch >= '0' && t.Ch <= '9' }
	starts := map[int]bool{}
	for _, ts := range rows {
		for i, t := range ts {
			if number(t) && !t.Centred && (i == 0 || t.X-(ts[i-1].X+ts[i-1].W) > 12 || column[t.X] > 0) {
				starts[t.X] = true
			}
		}
	}
	colOf := func(t Text) int {
		x, k := t.X, 0
		if number(t) {
			for d := 1; d <= 5; d++ {
				if starts[t.X-8*d] {
					x, k = t.X-8*d, d
				}
			}
		}
		return (x*2+3)/7 + k
	}
	var out []line
	for y, ts := range rows {
		for i := 0; i < len(ts); {
			s := []byte{glyph(ts[i])}
			j := i + 1
			for ; j < len(ts); j++ {
				gap := ts[j].X - (ts[j-1].X + ts[j-1].W)
				last := s[len(s)-1]
				if ts[j].Inverse != ts[i].Inverse || gap > 20 ||
					gap > 3 && gap < 8 && last == ':' ||
					gap > 12 && !strings.ContainsRune(".!?\"", rune(last)) || // two spaces, not after a sentence
					gap > 5 && column[ts[j].X] > 0 && number(ts[j]) {
					break
				}
				if gap > 12 {
					s = append(s, ' ')
				}
				if gap > 5 {
					s = append(s, ' ')
				}
				s = append(s, glyph(ts[j]))
			}
			x0, x1 := ts[i].X, ts[j-1].X+ts[j-1].W
			n := len(s)
			col := colOf(ts[i])
			switch {
			case ts[i].Centred:
				col = (x0+x1)/7 - n/2
			case j < len(ts) && s[n-1] == ':' && ts[j].X-x1 < 12, amount(s) && x0 > 100:
				col = (x1*2+3)/7 - n
			}
			col = max(0, min(col, Cols-n))
			out = append(out, line{at[y], col, s, ts[i].Inverse})
			i = j
		}
	}
	return out
}

// textRows gives each line of text its row. The game's lines are 9 to 11 pixels
// apart and a row is 8, so rounding each line by itself would skip a row now
// and then in the middle of a list. Lines that belong together are counted
// instead: next line, next row; one blank line, one blank row. Each such block
// goes where its middle was, to stay with the picture round it.
func textRows(lines map[int][]Text, cost func([]Text, int) int) map[int]int {
	ys := make([]int, 0, len(lines))
	for y := range lines {
		ys = append(ys, y)
	}
	sort.Ints(ys)
	at := map[int]int{}
	next := 0 // the first row still free
	for i := 0; i < len(ys); {
		rel := []int{0} // rows from the block's first line
		j := i + 1
		for ; j < len(ys); j++ {
			a, b := lines[ys[j-1]][0], lines[ys[j]][0]
			gap := ys[j] - ys[j-1]
			if gap > 18 || a.Inverse != b.Inverse {
				break
			}
			step := 1
			if gap > 11 {
				step = 2
			}
			if gap < 5 {
				step = 0 // side by side, a little out of line
			}
			rel = append(rel, rel[len(rel)-1]+step)
		}
		last := rel[len(rel)-1]
		first := ((ys[i]+ys[j-1]+8)/2 - 4*last) / 8
		fit := func(f int) int { return max(next, min(f, Rows-1-last)) }
		if cost != nil {
			best := 1 << 30
			middle := first
			for _, d := range []int{0, -1, 1} { // stay clear of borders and rules
				n := d * d
				for k, r := range rel {
					n += 2 * cost(lines[ys[i+k]], min(fit(middle+d)+r, Rows-1))
				}
				if n < best {
					best, first = n, middle+d
				}
			}
		}
		first = fit(first)
		for k, r := range rel {
			at[ys[i+k]] = min(first+r, Rows-1)
		}
		next = first + last + 1
		i = j
	}
	return at
}

// amount: "$320.00", "1700", "x 4"
func amount(s []byte) bool {
	return strings.Trim(string(s), "$0123456789.,") == ""
}

func glyph(t Text) byte {
	if t.Cursor {
		return shade
	}
	return t.Ch
}

// Diff appends what turns the terminal's screen from old into new. A nil old
// draws everything.
func Diff(b []byte, old, new_ *Screen, mode Mode) []byte {
	fg, bg := ^uint32(0), ^uint32(0)
	for y := range new_ {
		at := -1 // the cursor's column, if it is on this row
		for x := 0; x < Cols; x++ {
			c := new_[y][x]
			if old != nil && old[y][x] == c {
				continue
			}
			if at != x {
				b = fmt.Appendf(b, "\x1b[%d;%dH", y+1, x+1)
			}
			if c.Bg != bg || c.Fg != fg && c.Ch != ' ' {
				b = mode.sgr(b, c.Fg, c.Bg)
				fg, bg = c.Fg, c.Bg
			}
			b = AppendCP437(b, c.Ch, mode.UTF8)
			if at = x + 1; at == Cols {
				at = -1 // some terminals have wrapped by now, some have not
			}
		}
	}
	return b
}

func (m Mode) sgr(b []byte, fg, bg uint32) []byte {
	if m.TrueColour {
		return fmt.Appendf(b, "\x1b[0;38;2;%d;%d;%d;48;2;%d;%d;%dm", fg>>16, fg>>8&255, fg&255, bg>>16, bg>>8&255, bg&255)
	}
	b = append(b, "\x1b[0"...)
	if fg >= 8 {
		b = append(b, ";1"...)
	}
	if bg >= 8 && !m.UTF8 {
		b = append(b, ";5"...) // iCE colours: blink is a bright background
	}
	b = fmt.Appendf(b, ";3%d", fg&7)
	if m.UTF8 && fg >= 8 {
		b = fmt.Appendf(b, ";9%d", fg&7)
	}
	if m.UTF8 && bg >= 8 {
		b = fmt.Appendf(b, ";10%d", bg&7)
	} else {
		b = fmt.Appendf(b, ";4%d", bg&7)
	}
	return append(b, 'm')
}

// AppendCP437 writes one of the few line characters used here, or ASCII.
func AppendCP437(b []byte, c byte, utf8 bool) []byte {
	if c < 0x20 || c == 0x7F {
		c = ' '
	}
	if c < 0x80 || !utf8 {
		return append(b, c)
	}
	r, ok := map[byte]string{upper: "▀", lower: "▄", full: "█", shade: "▒", 0xC4: "─", 0xCD: "═", 0xFA: "·"}[c]
	if !ok {
		r = "?"
	}
	return append(b, r...)
}
