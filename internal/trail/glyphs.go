package trail

import "hash/maphash"

// The game draws its text as pixels. For a terminal without graphics the
// letters are wanted back as letters, so every glyph drawn is noted here with
// a hash of the pixels it left. Whatever draws over it changes the pixels and
// hides it; a message box that puts its background back brings it back.

// Glyph is one character on the screen, in Apple pixels (280 x 192).
type Glyph struct {
	X, Y, W, H int // the cell
	Ch         byte
	Inverse    bool // black on white
	Centred    bool // part of a centred line
	Cursor     bool
	Layer      int // 1 in the quit dialog

	page uint8
	hash uint64
	word int // letters drawn together, without a space
}

var glyphSeed = maphash.MakeSeed()

const maxGlyphs = 3000

func drawGlyph(m *Mach, ch int, pal int) {
	blitGlyph(m, ch, pal)
	s, t := m.sess, &m.text
	page := t.wtab[t.win&7][7]
	if s == nil || page != 0x20 && page != 0x40 || t.g[2] == 0 {
		return
	}
	c := byte(ch & 0x7F)
	if c == ' ' {
		s.word++
		return
	}
	x, y, ok := where(t)
	if !ok {
		return
	}
	g := Glyph{
		X: x, Y: y,
		W: int(t.g[0]), H: int(t.met[1]),
		Ch: c, Inverse: ch&0x80 != 0, Centred: m.centred, Cursor: c == t.met[5], page: page,
	}
	if g.X+g.W > 280 || g.Y+g.H > 192 || g.W == 0 {
		return
	}
	if s.asking {
		g.Layer = 1
	}
	g.hash = glyphHash(m.ram[int(page)<<8:], &g)
	if p := s.last; g.Cursor || p.Y != g.Y || g.X < p.X || g.X > p.X+p.W+5 {
		s.word++
	}
	word := s.word
	if g.Cursor {
		s.word++ // it is not part of the word it follows
	} else {
		s.last = g
	}
	// Forget the same letter drawn here before, and in a word being typed the
	// letter that was rubbed out here.
	for i := len(s.glyphs) - 1; i >= 0; i-- {
		o := &s.glyphs[i]
		if o.X != g.X || o.Y != g.Y {
			continue
		}
		if g.word = o.word; *o == g || o.word == word {
			s.glyphs = append(s.glyphs[:i], s.glyphs[i+1:]...)
		}
	}
	g.word = word
	if len(s.glyphs) >= maxGlyphs {
		s.glyphs = append(s.glyphs[:0], s.glyphs[maxGlyphs/2:]...)
	}
	s.glyphs = append(s.glyphs, g)
}

// where is the cursor's place on the screen. It comes from the address of the
// row, not from the window: PRINT below a window's last line (as RATION.LIB's
// question is) lands on whatever row the table still holds from before.
func where(t *TextState) (x, y int, ok bool) {
	r := int(t.cy) + int(t.met[4])
	if r >= len(t.row) {
		return 0, 0, false
	}
	a := int(t.row[r]) & 0x1FFF
	low := a & 0x7F // three screen rows share each 128 bytes
	third := low / 40
	if third > 2 {
		return 0, 0, false
	}
	return low%40*7 + int(t.cx) + int(t.wbit), third*64 + (a>>7&7)*8 + a>>10, true
}

// glyphHash covers the pixels of the cell, whole bytes masked to it.
func glyphHash(page []byte, g *Glyph) uint64 {
	var buf [64]byte
	n := 0
	for y := g.Y; y < g.Y+g.H; y++ {
		row := int(hiresRow(y))
		var v uint32
		for x := g.X; x < g.X+g.W; x++ {
			v = v<<1 | uint32(page[row+x/7]>>(x%7)&1)
		}
		buf[n], buf[n+1] = byte(v), byte(v>>8)
		n += 2
	}
	return maphash.Bytes(glyphSeed, buf[:n])
}

// blank reports whether the cell is all one colour now.
func blank(page []byte, g *Glyph) bool {
	at := func(x, y int) byte { return page[int(hiresRow(y))+x/7] >> (x % 7) & 1 }
	first := at(g.X, g.Y)
	for y := g.Y; y < g.Y+g.H; y++ {
		for x := g.X; x < g.X+g.W; x++ {
			if at(x, y) != first {
				return false
			}
		}
	}
	return true
}

// Glyphs lists the characters that are on the shown page now. The letters left
// of a word that something else half covers come as spaces: the caller should
// take them off the picture, but they are no longer text.
func (s *Session) Glyphs() []Glyph {
	page := s.Page()
	id := uint8(0x20)
	if m := &s.m; s.overlay != nil {
		id = s.overlay.hpag
	} else if m.page2 != 0 {
		id = 0x40
	}
	var out []Glyph
	cut := map[int]bool{}
	var taken [192][280]bool
	for i := len(s.glyphs) - 1; i >= 0; i-- { // newest first
		g := &s.glyphs[i]
		if g.page != id {
			continue
		}
		if taken[g.Y][g.X] || taken[g.Y+g.H-1][g.X+g.W-1] || taken[g.Y+g.H/2][g.X+g.W/2] ||
			glyphHash(page, g) != g.hash {
			if !blank(page, g) { // covered, not rubbed out
				cut[g.word] = true
			}
			continue
		}
		for y := g.Y; y < g.Y+g.H; y++ {
			for x := g.X; x < g.X+g.W; x++ {
				taken[y][x] = true
			}
		}
		out = append(out, *g)
	}
	for i := range out {
		if cut[out[i].word] {
			out[i].Ch, out[i].Cursor = ' ', false
		}
	}
	return out
}

// InGame reports whether a journey is under way (not the menus).
func (s *Session) InGame() bool { return s.inGame }

// Place is where the party is: the last landmark and the miles travelled.
func (s *Session) Place() (landmark string, miles int) {
	return LM_NAME[s.g.lm], int(s.g.m)
}
