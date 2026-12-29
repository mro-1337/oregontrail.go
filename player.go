package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math"
	"strings"
	"time"

	"oregontrail/internal/door"
	"oregontrail/internal/term"
	"oregontrail/internal/trail"
	"oregontrail/internal/video"
)

// Graphics modes.
const (
	gfxJXL = iota + 1
	gfxSixel
	gfxANSI24
	gfxANSI
)

type leave struct{ why string } // unwinds the game: quit, hung up, out of time

type player struct {
	t     *term.Term
	c     config
	who   *door.Caller
	clock door.Clock
	s     *trail.Session

	gfx     int
	mode    video.Mode
	page    []byte // the page last sent
	stale   bool   // send everything again
	status  string
	statRow int // row of the status line, 0 for none

	// pictures
	scale      int // 1 = 280 x 192, 2 = 560 x 384 ...
	cellW      int
	cellH      int
	left       int  // the picture's first column
	fromTop    bool // sixels are placed from the top of the page (DEC mode 80)
	shown      *video.Image
	screen     *video.Screen
	lastDraw   time.Time
	next       time.Time
	quitAsked  bool
	storedJXLs int
}

func play(t *term.Term, who *door.Caller, c config) {
	p := &player{t: t, c: c, who: who}
	p.clock = door.Clock{Idle: c.idle, Last: time.Now()}
	if who.Minutes > 0 {
		p.clock.End = time.Now().Add(time.Duration(who.Minutes) * time.Minute)
	}
	defer func() {
		r := recover()
		if l, ok := r.(leave); ok {
			p.goodbye(l.why)
			return
		}
		if r != nil {
			p.reset()
			panic(r)
		}
	}()
	t.Detect()
	if t.Gone() {
		return
	}
	switch c.charset {
	case "utf8":
		t.UTF8 = true
	case "cp437":
		t.UTF8 = false
	}
	p.choose()
	p.setup()
	music := c.music == "on" || c.music == "auto" && t.CTerm != 0
	o := trail.Options{
		DataDir: c.data,
		Sysop:   c.sysopLevel > 0 && who.Security >= c.sysopLevel,
		Sound:   music,
		Idle:    p.idle,
	}
	if music {
		o.Note = p.note
	}
	p.s = trail.NewSession(o)
	p.s.Seed(uint64(time.Now().UnixNano()))
	p.next = time.Now()
	p.s.Run()
}

// ---------------------------------------------------------------------------
// Before and after the game
// ---------------------------------------------------------------------------

// auto is the best graphics the terminal says it has.
func (p *player) auto() int {
	switch {
	case p.t.JXL:
		return gfxJXL
	case p.t.Sixel:
		return gfxSixel
	}
	return gfxANSI
}

func (p *player) choose() {
	best := p.auto()
	switch p.c.gfx {
	case "auto":
		p.gfx = best
		return
	case "jxl":
		p.gfx = gfxJXL
		return
	case "sixel":
		p.gfx = gfxSixel
		return
	case "ansi":
		p.gfx = gfxANSI
		return
	case "ansi24":
		p.gfx = gfxANSI24
		return
	}
	rule := func(c byte) string {
		var b []byte
		for i := 0; i < 68; i++ {
			b = video.AppendCP437(b, c, p.t.UTF8)
		}
		return string(b)
	}
	var b strings.Builder
	line := func(s string) { b.WriteString("      " + term.Colour(s) + "\r\n") }
	b.WriteString("\x1b[0m\x1b[2J\x1b[H\r\n")
	line("|11" + rule(0xCD))
	line("|15                     T H E   O R E G O N   T R A I L")
	line("|11" + rule(0xCD))
	b.WriteString("\r\n")
	line("|07The Oregon Trail was made by |15MECC|07 for the Apple II in 1985.")
	b.WriteString("\r\n")
	line("|11" + rule(0xC4))
	line("|15How would you like your graphics?")
	b.WriteString("\r\n")
	yes := map[bool]string{true: "|10your terminal has it", false: "|08not detected"}
	line("|11  1|07. JPEG XL                 " + yes[p.t.JXL])
	line("|11  2|07. Sixel                   " + yes[p.t.Sixel])
	line("|11  3|07. ANSI, 24-bit colour     |08for modern terminals")
	line("|11  4|07. ANSI, 16 colours        |08for any terminal")
	b.WriteString("\r\n")
	line(fmt.Sprintf("|15What is your choice? |07(Return for %d) ", best))
	s := strings.TrimSuffix(b.String(), "\r\n")
	p.t.Print("%s", s)
	for end := time.Now().Add(2 * time.Minute); ; {
		k := p.t.WaitKey(time.Second)
		switch {
		case p.t.Gone():
			panic(leave{"gone"})
		case time.Now().After(end), k == term.Esc, k == 'q', k == 'Q':
			panic(leave{"quit"})
		case k >= '1' && k <= '4':
			p.gfx = k - '0'
			return
		case k == term.Enter, k == ' ':
			p.gfx = best
			return
		}
	}
}

func (p *player) setup() {
	t := p.t
	p.clock.Last = time.Now()
	p.mode = video.Mode{TrueColour: p.gfx == gfxANSI24, BrightBg: t.CTerm != 0 || t.UTF8, UTF8: t.UTF8}
	t.Print("\x1b[0m\x1b[2J\x1b[H\x1b[?25l")
	if t.CTerm != 0 {
		t.Print("\x1b[?33h") // blink is a bright background
	}
	p.stale = true
	if p.gfx == gfxANSI || p.gfx == gfxANSI24 {
		if t.Rows > video.Rows {
			p.statRow = video.Rows + 1
		}
		return
	}
	p.cellW, p.cellH = t.CellW, t.CellH
	if p.cellW == 0 {
		p.cellW, p.cellH = 8, 16
		if t.CTerm == 0 {
			p.cellW, p.cellH = 10, 20
		}
	}
	p.scale = max(1, min(4, t.Cols*p.cellW/280, t.Rows*p.cellH/192))
	rows := (192*p.scale + p.cellH - 1) / p.cellH
	p.left = max(0, (t.Cols-(280*p.scale+p.cellW-1)/p.cellW)/2)
	if rows < t.Rows {
		p.statRow = min(rows+1, t.Rows)
	}
	if p.gfx == gfxSixel && rows+2 > t.Rows {
		// Sixels come in bands of six pixels, so a strip can end a little past
		// its text row, and on the last row that scrolls the screen: place
		// every one from the top of the page instead.
		p.fromTop = true
		t.Print("\x1b[?80%c", map[bool]byte{false: 'h', true: 'l'}[t.Mode80])
	}
}

// reset puts the terminal back as it was.
func (p *player) reset() {
	if p.fromTop {
		p.t.Print("\x1b[?80%c", map[bool]byte{false: 'l', true: 'h'}[p.t.Mode80])
	}
	if p.t.CTerm != 0 {
		p.t.Print("\x1b[?33l")
	}
	p.t.Print("\x1b[0m\x1b[2J\x1b[H\x1b[?25h")
}

func (p *player) goodbye(why string) {
	p.reset()
	switch why {
	case "gone":
		return
	case "time":
		p.t.Print("%s", term.Colour("\r\n|12Your time on the BBS is up.\r\n"))
	case "idle":
		p.t.Print("%s", term.Colour("\r\n|12Are you still there? The wagon has moved on without you.\r\n"))
	}
	p.t.Print("%s", term.Colour("\r\n|15Thank you for traveling The Oregon Trail.|07 (MECC, 1985)\r\n\r\n"+
		"|14Many thanks to Dan Heskett for OpenTrail|07, which this door is ported from.\r\n"+
		"|10https://github.com/dannyheskett/opentrail|07\r\n\r\n"))
	time.Sleep(700 * time.Millisecond) // let the last of it out before the BBS takes over
}

// ---------------------------------------------------------------------------
// The game's 60 Hz tick
// ---------------------------------------------------------------------------

const tick = time.Second / 60

func (p *player) idle() {
	p.next = p.next.Add(tick)
	d := time.Until(p.next)
	if d > 0 {
		time.Sleep(d)
	} else if d < -250*time.Millisecond {
		p.next = time.Now() // the line held us up: do not rush to catch up
	}
	p.input()
	for p.quitAsked { // the game waits
		p.draw()
		time.Sleep(tick)
		p.input()
		p.next = time.Now()
	}
	p.draw()
}

func (p *player) input() {
	t := p.t
	t.Poll()
	if t.Gone() {
		panic(leave{"gone"})
	}
	now := time.Now()
	if left, limited := p.clock.Left(); limited && left <= 0 {
		panic(leave{"time"})
	}
	if p.clock.Idle > 0 && now.Sub(p.clock.Last) > p.clock.Idle {
		panic(leave{"idle"})
	}
	for {
		k := t.Key()
		if k < 0 {
			return
		}
		p.clock.Last = now
		switch {
		case k == 0x0C: // Ctrl-L: draw it all again
			p.stale = true
		case p.quitAsked:
			switch k {
			case 'y', 'Y':
				panic(leave{"quit"})
			case term.Esc: // Esc Esc is the original's way back to the main menu
				p.ask(false)
				if p.s.InGame() {
					p.s.Key(term.Esc)
					p.s.Key(term.Esc)
				}
				return
			case 'n', 'N', term.Enter:
				p.ask(false)
				return
			}
		case k == term.Esc:
			p.ask(true)
			return
		default:
			p.s.Key(byte(k))
		}
	}
}

func (p *player) ask(on bool) {
	p.quitAsked = on
	p.s.AskQuit(on)
}

// ---------------------------------------------------------------------------
// Drawing
// ---------------------------------------------------------------------------

func (p *player) draw() {
	now := time.Now()
	if now.Sub(p.lastDraw) < 50*time.Millisecond || !p.t.Ready() ||
		p.gfx >= gfxANSI24 && !p.quitAsked && p.s.Drawing() {
		return
	}
	page := p.s.Page()
	st := p.statusText()
	if !p.stale && bytes.Equal(page, p.page) && st == p.status {
		return
	}
	var b []byte
	if p.stale {
		b = append(b, "\x1b[0m\x1b[2J"...)
		p.shown, p.screen, p.status = nil, nil, ""
	}
	if p.stale || !bytes.Equal(page, p.page) {
		if p.gfx >= gfxANSI24 {
			b = p.drawANSI(b)
		} else {
			pix := make([]uint8, video.AppleW*video.AppleH)
			video.Decode(page, trail.RowOffset, pix)
			b = p.drawPicture(b, pix)
		}
		p.page = append(p.page[:0], page...)
	}
	if p.statRow > 0 && st != p.status {
		b = fmt.Appendf(b, "\x1b[%d;1H%s\x1b[K", p.statRow, term.Colour("|08"+st))
		p.status = st
	}
	p.stale = false
	if len(b) > 0 {
		p.t.Write(b)
		p.t.Mark()
		p.lastDraw = now
	}
}

func (p *player) statusText() string {
	if p.statRow == 0 {
		return ""
	}
	s := " Esc quit"
	switch {
	case p.quitAsked:
		s = " Y quit   N go on"
		if p.s.InGame() {
			s += "   Esc back to the main menu"
		}
	case p.s.Hunting():
		s = " Arrows aim   Return walk or stop   Space fire"
	case p.c.music != "off" && p.t.CTerm != 0:
		s += "   Ctrl-S sound"
	}
	if left, limited := p.clock.Left(); limited {
		s += fmt.Sprintf("   %d min left", int(math.Ceil(left.Minutes())))
	}
	return s
}

func (p *player) drawANSI(b []byte) []byte {
	scr := ansiScreen(p.s, p.mode)
	b = video.Diff(b, p.screen, scr, p.mode)
	p.screen = scr
	return b
}

func ansiScreen(s *trail.Session, mode video.Mode) *video.Screen {
	page, glyphs := s.Text()
	pix := make([]uint8, video.AppleW*video.AppleH)
	video.Decode(page, trail.RowOffset, pix)
	var text []video.Text
	for _, g := range glyphs {
		text = append(text, video.Text{X: g.X, Y: g.Y, W: g.W, H: g.H, Ch: g.Ch,
			Inverse: g.Inverse, Centred: g.Centred, Cursor: g.Cursor, Layer: g.Layer})
	}
	return video.Render(pix, text, mode)
}

// drawPicture sends the parts of the picture that changed, in whole text
// cells, so that nothing is ever half drawn over.
func (p *player) drawPicture(b []byte, pix []uint8) []byte {
	m := &video.Image{W: 280 * p.scale, H: 192 * p.scale}
	m.Pix = make([]uint8, m.W*m.H)
	for y := 0; y < m.H; y++ {
		row, src := m.Pix[y*m.W:(y+1)*m.W], pix[y/p.scale*video.AppleW:]
		if y%p.scale > 0 {
			copy(row, m.Pix[(y-1)*m.W:y*m.W])
			continue
		}
		for x := range row {
			row[x] = src[x*2/p.scale]
		}
	}
	for _, r := range changes(p.shown, m, p.cellW, p.cellH) {
		if p.gfx == gfxJXL {
			b = p.jxl(b, m, r)
		} else {
			b = p.sixel(b, m, r)
		}
	}
	p.shown = m
	return b
}

type rect struct{ x, y, w, h int }

// changes lists rectangles, on text cell boundaries, that cover every pixel
// that differs. Neighbouring rows share one when that wastes little.
func changes(old, m *video.Image, cw, ch int) []rect {
	if old == nil {
		return []rect{{0, 0, m.W, m.H}}
	}
	var out []rect
	waste := 0
	for y := 0; y < m.H; y += ch {
		h := min(ch, m.H-y)
		lo, hi := m.W, 0
		for j := y; j < y+h; j++ {
			a, c := old.Pix[j*m.W:(j+1)*m.W], m.Pix[j*m.W:(j+1)*m.W]
			if bytes.Equal(a, c) {
				continue
			}
			for x := 0; x < lo; x++ {
				if a[x] != c[x] {
					lo = x
				}
			}
			for x := m.W - 1; x >= hi; x-- {
				if a[x] != c[x] {
					hi = x + 1
				}
			}
		}
		if hi <= lo {
			continue
		}
		lo = lo / cw * cw
		hi = min((hi+cw-1)/cw*cw, m.W)
		r := rect{lo, y, hi - lo, h}
		if n := len(out); n > 0 {
			q := &out[n-1]
			if q.y+q.h == r.y {
				x0, x1 := min(q.x, r.x), max(q.x+q.w, r.x+r.w)
				more := (x1-x0)*(q.h+r.h) - q.w*q.h - r.w*r.h
				if waste+more < 120*ch {
					waste += more
					*q = rect{x0, q.y, x1 - x0, q.h + r.h}
					continue
				}
			}
		}
		waste = 0
		out = append(out, r)
	}
	return out
}

func (p *player) sixel(b []byte, m *video.Image, r rect) []byte {
	if p.fromTop {
		y := r.y / 6 * 6
		return video.Sixel(b, m.Sub(r.x, y, r.w, r.y+r.h-y), p.left*p.cellW+r.x, y)
	}
	b = fmt.Appendf(b, "\x1b[%d;%dH", r.y/p.cellH+1, p.left+r.x/p.cellW+1)
	return video.Sixel(b, m.Sub(r.x, r.y, r.w, r.h), 0, 0)
}

// jxl sends a picture as SyncTERM takes it: inline since CTerm 1.329, through
// the terminal's file cache before that.
func (p *player) jxl(b []byte, m *video.Image, r rect) []byte {
	data := base64.StdEncoding.EncodeToString(video.JXL(m.Sub(r.x, r.y, r.w, r.h)))
	at := fmt.Sprintf("DX=%d;DY=%d", p.left*p.cellW+r.x, r.y)
	if p.t.CTerm >= 1329 {
		return fmt.Appendf(b, "\x1b_SyncTERM:C;DrawJXLBlob;%s;%s\x1b\\", at, data)
	}
	p.storedJXLs++
	name := fmt.Sprintf("oregon%d.jxl", p.storedJXLs%4) // a few names, used over and over
	return fmt.Appendf(b, "\x1b_SyncTERM:C;S;%s;%s\x1b\\\x1b_SyncTERM:C;DrawJXL;%s;%s\x1b\\", name, data, at, name)
}

// note plays one note as ANSI music, as long as it lasts in the game, so that
// a key still stops the tune at once.
func (p *player) note(pitch int, ms float64) {
	// Notes are quarters of T a minute: find a length that puts T in 32..255.
	for l := 1; l <= 64; l *= 2 {
		if t := 240000 / (float64(l) * ms); t >= 32 && t < 255.5 {
			s := fmt.Sprintf("P%d", l)
			if pitch > 0 {
				s = fmt.Sprintf("L%dN%d", l, pitch+5) // pitch 1 is F sharp, 90 Hz
			}
			p.t.Print("\x1b[|MBMLT%d%s\x0e", int(t+.5), s)
			return
		}
	}
}
