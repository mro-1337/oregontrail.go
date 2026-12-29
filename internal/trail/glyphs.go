package trail

import "sort"

// The game draws its text as pixels. For a terminal without graphics the
// letters are wanted back as letters, so every glyph drawn is noted here with
// the pixels it left. Whatever draws over it changes the pixels and
// hides it; a message box that puts its background back brings it back.

// Glyph is one character on the screen, in Apple pixels (280 x 192).
type Glyph struct {
	X, Y, W, H int // the cell
	Ch         byte
	Inverse    bool // black on white
	Centred    bool // part of a centred line
	Cursor     bool
	Layer      int // 0, or which message box it is in

	page uint8
	pix  [maxGlyphH]uint16
	word int // letters drawn together, without a space
}

const maxGlyphH = 16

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
	if g.X+g.W > 280 || g.Y+g.H > 192 || g.W == 0 || g.W > 16 || g.H > maxGlyphH {
		return
	}
	if s.asking {
		g.Layer = quitLayer
	}
	for i := 0; i < g.H; i++ {
		g.pix[i] = g.row(m.ram[int(page)<<8:], i)
	}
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

// row is the pixels of one row of the cell on a page now, the leftmost highest.
func (g *Glyph) row(page []byte, i int) uint16 {
	r := int(hiresRow(g.Y + i))
	var v uint16
	for x := g.X; x < g.X+g.W; x++ {
		v = v<<1 | uint16(page[r+x/7]>>(x%7)&1)
	}
	return v
}

// intact reports whether the letter is on the page as it was drawn.
func (g *Glyph) intact(page []byte) bool {
	for i := 0; i < g.H; i++ {
		if g.row(page, i) != g.pix[i] {
			return false
		}
	}
	return true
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

// Text is the shown page for a terminal that has no pixels: the characters on
// it, and the picture without what is left of things that a message box half
// covers (the original leaves them there, but on so few pixels they are only
// specks). Letters that should come off the picture but are no longer text,
// because the rest of their word is covered, come as spaces.
func (s *Session) Text() (page []byte, out []Glyph) {
	page = append(page, s.Page()...)
	id := uint8(0x20)
	if m := &s.m; s.overlay != nil {
		id = s.overlay.hpag
	} else if m.page2 != 0 {
		id = 0x40
	}
	live := s.shown(id)
	hidden := s.trim(page, id, live)
	for i := range s.headings {
		out = append(out, s.headings[i].spell(page, id)...)
	}
	title := len(out)
	cut := map[int]bool{}
	var taken [192][280]bool
	for i := len(s.glyphs) - 1; i >= 0; i-- { // newest first
		g := &s.glyphs[i]
		if g.page != id || hidden[i] {
			continue
		}
		if taken[g.Y][g.X] || taken[g.Y+g.H-1][g.X+g.W-1] || taken[g.Y+g.H/2][g.X+g.W/2] || !g.intact(page) {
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
		for k, b := range live { // text in a box is laid out by itself
			if o := &out[len(out)-1]; g.Layer == 0 && b.over(g) == covered && !g.intact(b.under[:]) {
				o.Layer = len(live) - k
				break
			}
		}
	}
	for i := title; i < len(out); i++ {
		if cut[out[i].word] {
			out[i].Ch, out[i].Cursor = ' ', false
		}
	}
	return page, out
}

const quitLayer = 100

// heading is a picture of words. Its letters are too thin to be read without
// pixels.
type heading struct {
	words   string
	page    uint8
	y, h    int // its first line, and how many
	c1, c2  int // from this byte of the line up to that one
	inverse bool
	drawn   [][40]byte
}

// headed notes that the heading just drawn at the top of the page says words.
func (s *Session) headed(m *Mach, words string) {
	s.note(m, heading{words: words, h: 16, c2: 40})
}

func (s *Session) note(m *Mach, hs ...heading) {
	if s == nil {
		return
	}
	s.headings = hs
	for i := range hs {
		hs[i].read(m)
	}
}

func (h *heading) read(m *Mach) {
	if h.page == 0 {
		h.page = m.hpag
	}
	h.drawn = make([][40]byte, h.h)
	for i := range h.drawn {
		copy(h.drawn[i][:], m.ram[int(h.page)<<8+int(hiresRow(h.y+i)):])
	}
}

// spell puts letters in place of the heading, if it is there.
func (h *heading) spell(page []byte, id uint8) (out []Glyph) {
	if h.page != id {
		return nil
	}
	for i := range h.drawn {
		if r := int(hiresRow(h.y + i)); string(page[r+h.c1:r+h.c2]) != string(h.drawn[i][h.c1:h.c2]) {
			return nil
		}
	}
	for i := range h.drawn {
		r := int(hiresRow(h.y + i))
		for c := h.c1; c < h.c2; c++ {
			page[r+c] = iif[byte](h.inverse, 0x7F, 0)
		}
	}
	mid, step := (h.c1+h.c2)*7/2, 8
	if len(h.words) > 34 {
		step = 6
	}
	for i := range h.words {
		if h.words[i] != ' ' {
			out = append(out, Glyph{X: mid - step*len(h.words)/2 + step*i, Y: h.y + (h.h-6)/4, W: 6, H: min(8, h.h), Ch: h.words[i], Centred: true, Inverse: h.inverse})
		}
	}
	return out
}

// How a box covers a letter.
const (
	uncovered = iota
	part
	covered
)

func (b *box) over(g *Glyph) int {
	n := 0
	for _, x := range []int{g.X, g.X + g.W - 1} {
		for _, y := range []int{g.Y, g.Y + g.H - 1} {
			if x >= b.x1 && x <= b.x2 && y >= b.y1 && y <= b.y2 {
				n++
			}
		}
	}
	return min(n, 1) + n/4
}

// shown lists the message boxes that are on the page, the top one first. Those
// below may be partly covered.
func (s *Session) shown(id uint8) []*box {
	var live []*box
	cur := s.m.ram[int(id)<<8:][:8192]
	for i := len(s.boxes) - 1; i >= 0; i-- {
		if b := s.boxes[i]; b.page == id && b.edge(cur) {
			live = append(live, b)
			cur = b.under[:]
		}
	}
	return live
}

// trim takes away the message boxes whose words a newer one covers, the
// letters that the edge of a box cuts, and scraps of up to four letters left of
// a line that goes on behind it. It returns which of s.glyphs those are.
func (s *Session) trim(page []byte, id uint8, live []*box) map[int]bool {
	hidden := map[int]bool{}
	game := s.m.ram[int(id)<<8:][:8192]
	gone := map[*box]bool{}
	for k, b := range live {
		if gone[b] {
			continue
		}
		// What was there before this box, without what it spoilt.
		under := append([]byte(nil), b.under[:]...)
		for _, a := range live[k+1:] {
			if !gone[a] && !s.spoilt(a, b) {
				continue
			}
			gone[a] = true
			for y := a.y1; y <= a.y2; y++ {
				r := int(hiresRow(y))
				for c := a.x1 / 7; c <= a.x2/7; c++ {
					if !b.has(c, y) && game[r+c] == b.under[r+c] && page[r+c] == game[r+c] {
						page[r+c] = a.under[r+c]
					}
					under[r+c] = a.under[r+c]
				}
			}
		}
		s.trimBox(page, under, b, hidden)
	}
	if s.overlay != nil {
		b := quitBox
		b.page = id
		s.trimBox(page, append([]byte(nil), game...), &b, hidden)
	}
	return hidden
}

// spoilt reports whether box b, over a, hides any of its words.
func (s *Session) spoilt(a, b *box) bool {
	if a.x1 > b.x2 || a.x2 < b.x1 || a.y1 > b.y2 || a.y2 < b.y1 {
		return false
	}
	for i := range s.glyphs {
		if g := &s.glyphs[i]; g.page == a.page && b.over(g) != uncovered && a.over(g) == covered && g.intact(b.under[:]) {
			return true
		}
	}
	return false
}

func (s *Session) trimBox(page, under []byte, b *box, hidden map[int]bool) {
	lines := map[int][]int{}
	for i := range s.glyphs {
		g := &s.glyphs[i]
		if g.page == b.page && g.Layer == 0 && g.Y <= b.y2 && g.Y+g.H > b.y1 && g.intact(under) {
			lines[g.Y] = append(lines[g.Y], i)
		}
	}
	drop := func(i int) {
		g := &s.glyphs[i]
		hidden[i] = true
		for pass := 0; pass < 2; pass++ {
			for k := 0; k < g.H; k++ {
				r := int(hiresRow(g.Y + k))
				for x := g.X; x < g.X+g.W; x++ {
					bit := byte(1) << (x % 7)
					switch {
					case b.has(x/7, g.Y+k):
					case pass == 0 && page[r+x/7]&bit != under[r+x/7]&bit:
						return // something else is there now
					case pass == 1:
						if page[r+x/7] &^= bit; g.Inverse {
							page[r+x/7] |= bit
						}
					}
				}
			}
		}
	}
	for _, l := range lines {
		sort.Slice(l, func(i, j int) bool { return s.glyphs[l[i]].X < s.glyphs[l[j]].X })
		cut := map[int]bool{} // words
		for _, i := range l {
			if g := &s.glyphs[i]; b.over(g) != uncovered {
				cut[g.word] = true
			}
		}
		if len(cut) == 0 {
			continue
		}
		for i := 0; i < len(l); { // a phrase is l[i:j]
			j, any := i, false
			for ; j < len(l); j++ {
				g := &s.glyphs[l[j]]
				if j > i {
					if p := &s.glyphs[l[j-1]]; g.X-(p.X+p.W) > 20 || g.Inverse != p.Inverse {
						break
					}
				}
				any = any || cut[g.word]
			}
			for k := i; any && k < j; {
				n := k
				for n < j && !cut[s.glyphs[l[n]].word] {
					n++
				}
				if n-k <= 4 {
					for _, i := range l[k:n] {
						drop(i)
					}
				}
				for ; n < j && cut[s.glyphs[l[n]].word]; n++ {
					drop(l[n])
				}
				k = n
			}
			i = j
		}
	}
}

// Glyphs lists the characters that are on the shown page now.
func (s *Session) Glyphs() []Glyph {
	_, g := s.Text()
	return g
}

// box is a message box as it was drawn, and what was there before.
type box struct {
	x1, y1, x2, y2 int // x1 and x2 are on whole bytes
	page           uint8
	under, drawn   [8192]byte
}

// edge reports whether the box's border is still on the page.
func (b *box) edge(page []byte) bool {
	for y := b.y1; y <= b.y2; y++ {
		r := int(hiresRow(y))
		for c := b.x1 / 7; c <= b.x2/7; c++ {
			if y > b.y1+1 && y < b.y2-1 && c > b.x1/7 && c < b.x2/7 {
				continue
			}
			if page[r+c] != b.drawn[r+c] {
				return false
			}
		}
	}
	return true
}

func (b *box) has(c, y int) bool { return y >= b.y1 && y <= b.y2 && c >= b.x1/7 && c <= b.x2/7 }

// boxed notes a message box. draw draws it.
func (s *Session) boxed(m *Mach, x1, y1, x2, y2 int, draw func()) {
	if s == nil || m.hpag != 0x20 && m.hpag != 0x40 {
		draw()
		return
	}
	keep := s.shown(m.hpag)
	if len(keep) > 3 {
		keep = keep[:3]
	}
	s.boxes = s.boxes[:0]
	for i := len(keep) - 1; i >= 0; i-- {
		s.boxes = append(s.boxes, keep[i])
	}
	b := &box{x1: x1, y1: max(y1, 0), x2: x2, y2: min(y2, 191), page: m.hpag}
	s.boxes = append(s.boxes, b)
	page := m.ram[int(m.hpag)<<8:][:8192]
	copy(b.under[:], page)
	s.boxing = true
	defer func() { s.boxing = false }()
	draw()
	copy(b.drawn[:], page)
}

// Drawing reports whether a message box is only half drawn.
func (s *Session) Drawing() bool { return s.boxing }

// quitBox is where AskQuit's dialog is.
var quitBox = box{x1: 56, y1: 76, x2: 223, y2: 104}

// InGame reports whether a journey is under way (not the menus).
func (s *Session) InGame() bool { return s.inGame }

// Place is where the party is: the last landmark and the miles travelled.
func (s *Session) Place() (landmark string, miles int) {
	return LM_NAME[s.g.lm], int(s.g.m)
}
