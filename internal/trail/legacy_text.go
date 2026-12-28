// Ported from OpenTrail src/legacy/text.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The extension's hi-res text driver, ported from the machine code at
// $60CD-$6BDE, $7024-$710A, $7157-$72C3 and the glyph / fill blitters at
// $72C4-$7769. See text.h. Addresses in comments are the original routines.

package trail

// Masks: $7602 (first byte of a glyph, then the last-byte masks from $7609),
// $775B / $7763 (the fill's first and last bytes), $776B (colour swap).
var M7602 = [14]uint8{
	0xFF, 0xFE, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0,
	0x81, 0x83, 0x87, 0x8F, 0x9F, 0xBF, 0xFF,
}
var M775B = [8]uint8{0xFF, 0xFE, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0, 0x80}
var M7763 = [7]uint8{0x81, 0x83, 0x87, 0x8F, 0x9F, 0xBF, 0xFF}
var SWAP776B = [4]uint8{0, 2, 1, 3}

func textRd(m *Mach, a uint32) uint8 {
	return m.ram[a&0xFFFF]
}

func textWr(m *Mach, a uint32, v uint8) {
	m.ram[a&0xFFFF] = v
}

// $709C: pixel x (16-bit) to byte column; *rem = x mod 7.
func textDiv7(x uint32, rem *int) int {
	lo := x & 0xFF
	base := uint32(0)
	a := lo
	if x&0xFF00 != 0 {
		a = (lo - 0xE0) & 0xFF
		base = 0x20
	}
	t := [6]uint32{7, 14, 28, 56, 112, 224}
	q := uint32(0)
	for i := 5; i >= 0; i-- {
		q <<= 1
		if a >= t[i] {
			a -= t[i]
			q |= 1
		}
	}
	if rem != nil {
		*rem = int(a)
	}
	return int((base + q) & 0xFF)
}

// ---------------------------------------------------------------------------
// Windows
// ---------------------------------------------------------------------------
func textInit(m *Mach) {
	t := &m.text
	*t = TextState{}
	t.inited = 1
	for n := 0; n < 8; n++ { // as loaded: every window the full page
		w := [8]uint8{0x00, 0x00, 0x18, 0x01, 0x00, 0xC0, 0x00, 0x40}
		copy(t.wtab[n][:], w[:8])
	}
	t.font = 0x6BEB
	m.gfx.textFlush = textFlush // & BOX flushes and prints through here
	m.gfx.textCout = textPutc
}

// $7024: the address of each window row, plus the window's first byte.
func buildRows(m *Mach, b6 uint8, page uint8) {
	t := &m.text
	if int(page) == 0x40 || int(page) == 0x20 {
		col := textDiv7(uint32(t.wx), nil)
		for i := 0; i < int(t.wh) && i < 192; i++ {
			y := (int(t.wy) + i) & 0xFF
			// lo = row lo + column (no carry into the high byte), hi = row hi | page
			r := hiresRow(y & 0xFF)
			lo := uint8(int(r)&0xFF + col)
			hi := uint8(int(r)>>8&0x1F | int(page))
			t.row[i] = uint16(int(lo) | int(hi)<<8)
		}
		return
	}
	// a buffer: rows of (width / 7) bytes from b6 | page << 8
	stride := textDiv7(uint32(t.ww), nil)
	a := uint32(int(b6) | int(page)<<8)
	for i := 0; i < int(t.wh) && i < 192; i++ {
		if i != 0 {
			a = (a + uint32(stride)) & 0xFFFF
		}
		t.row[i] = uint16(a)
	}
}

func syncGfx(m *Mach) {
	t := &m.text
	m.gfx.win.x = int(t.wx)
	m.gfx.win.w = int(t.ww)
	m.gfx.win.y = int(t.wy)
	m.gfx.win.h = int(t.wh)
	m.gfx.win.page = int(t.wtab[int(t.win)&7][7])
	m.gfx.attr = t.pal
}

func home(m *Mach) {
	(&m.text).cy = 0 // $64B8
	(&m.text).cx = 0
}

// $6939: make window n current, home the cursor.
func selectWindow(m *Mach, n int) {
	t := &m.text
	t.win = uint8(n)
	w := t.wtab[n&7][:]
	t.wx = uint16(int(w[0]) | int(w[1])<<8)
	t.ww = uint16(int(w[2]) | int(w[3])<<8)
	t.wy = w[4]
	t.wh = w[5]
	buildRows(m, w[6], w[7])
	var rem int
	textDiv7(uint32(t.wx), &rem)
	t.wbit = uint8(rem)
	home(m)
	syncGfx(m)
}

// ---------------------------------------------------------------------------
// Fonts
// ---------------------------------------------------------------------------
func slot(m *Mach, n int) uint16 {
	return uint16(func() int {
		if n == 0 {
			return func() int {
				if int(m.gfx.set[0]) != 0 {
					return int(m.gfx.set[0])
				}
				return 0x6BEB
			}()
		}
		return int(m.gfx.set[n&15])
	}())
}

// $622F: the current font's header into $66C0-$66C5.
func loadMetrics(m *Mach) {
	t := &m.text
	for i := 0; i < 5; i++ {
		t.met[i] = textRd(m, uint32(t.font)+3+uint32(i))
	}
	t.met[5] = textRd(m, uint32(t.font))
}

// $66DF: character ch's record into $01-$05.
func glyphMetrics(m *Mach, ch int) {
	t := &m.text
	idx := uint32((ch - int(textRd(m, uint32(t.font)+1))) & 0xFF)
	rec := (uint32(t.font) + idx*5 + 8) & 0xFFFF
	for i := 0; i < 5; i++ {
		t.g[i] = textRd(m, rec+uint32(i))
	}
}

// ---------------------------------------------------------------------------
// The blitters
// ---------------------------------------------------------------------------
func rowAddr(m *Mach, r int, a *uint32) int {
	if r < 0 || r >= 192 {
		return 0 // beyond the row tables: not drawn
	}
	*a = uint32(m.text.row[r])
	return 1
}

func putMasked(m *Mach, a uint32, v uint8, mask uint8) {
	d := textRd(m, a)
	textWr(m, a, uint8((int(v)^int(d))&int(mask)^int(d)))
}

// $762A: draw character ch (bit 7 = inverse) at the cursor, pal = $030B.
func blitGlyph(m *Mach, ch int, pal int) {
	t := &m.text
	eor := uint8(iif(ch&0x80 != 0, 0x7F, 0x00)) // $93
	glyphMetrics(m, ch&0x7F)
	w := t.g[0]
	fl := t.g[1]
	h := t.g[2]
	if h == 0 {
		return
	}
	var bit int
	col := textDiv7(uint32(int(t.cx)+int(t.wbit))&0xFFFF, &bit) // $88, $89
	n := int(fl) >> 5                                           // $94: bytes per row - 1
	r0 := uint8(int(fl)&0x1F + int(t.met[4]) + int(t.cy))       // $87
	r1 := uint8(int(r0) + int(h))                               // $86
	src := uint32(int(t.g[3])|int(t.g[4])<<8) + uint32(t.font)  // $95/$96
	s := bit + int(w) - (7*n + 7)
	var spill int
	var last int // $99, $98
	if s >= 0 {
		spill = s & 0xFF
		last = 8
	} else {
		spill = 0
		last = s & 7
	}
	if s < 0 && n == 0 { // $72C4: one byte per row
		mask := uint8(int(M7602[bit]) & int(M7602[5+last]))
		x := uint32(0)
		r := r0
		for {
			var a uint32
			v := uint8(int(textRd(m, src+x)) ^ int(eor))
			if bit != 0 {
				v = uint8(uint32(v) << bit & 0x7F)
			}
			v |= uint8(int(uint8(pal)))
			if rowAddr(m, int(r), &a) != 0 {
				putMasked(m, a+uint32(col), v, mask)
			}
			x++
			r++
			if !(int(r) != int(r1)) {
				break
			}
		}
		return
	}
	lastmask := M7602[5+last]
	if bit == 0 { // $734E: byte-aligned rows
		r := r0
		for {
			var a uint32
			have := rowAddr(m, int(r), &a)
			y := uint32(col)
			for x := n; ; x-- {
				v := uint8(int(textRd(m, src+uint32(x))) ^ int(eor) | pal)
				if x == 0 {
					if have != 0 {
						putMasked(m, a+y, v, lastmask)
					}
					break
				}
				if have != 0 {
					textWr(m, a+y, v)
				}
				y++
			}
			src += uint32(n) + 1
			r++
			if !(int(r) < int(r1)) {
				break
			}
		}
		return
	}
	keep := M7602[6+bit] // $739C: shifted rows
	spillmask := M7602[6+iif(spill > 7, 7, spill)]
	r := r0
	for {
		var a uint32
		have := rowAddr(m, int(r), &a)
		y := uint32(col)
		carry := uint8(func() int {
			if have != 0 {
				return int(textRd(m, a+y)) & int(keep)
			}
			return 0
		}() | pal) // $9A
		var z uint8
		for x := n; ; x-- {
			o := uint8(int(textRd(m, src+uint32(x))) ^ int(eor))
			z = uint8(uint32(o)<<bit&0x7F | uint32(carry))
			carry = uint8(int(o)>>(7-bit) | pal)
			if x == 0 {
				break
			}
			if have != 0 {
				textWr(m, a+y, z)
			}
			y++
		}
		if have != 0 { // $73B7
			putMasked(m, a+y, z, lastmask)
			if spill != 0 {
				putMasked(m, a+y+1, carry, spillmask)
			}
		}
		src += uint32(n) + 1
		r++
		if !(int(r) < int(r1)) {
			break
		}
	}
}

// $76A9: fill window-relative x1..x2 (16-bit), rows y1..y2 with colour c
// (bits 0-1 the colour, bit 7 the palette), through the window's row table.
func textFill(m *Mach, x1 uint32, y1 int, y2 int, x2 uint32, c int) {
	t := &m.text
	ci := c & 3
	hi := uint8(c & 0x80)
	if textDiv7(uint32(t.wx), nil)&1 == 0 {
		ci = int(SWAP776B[ci])
	}
	// $70CE: 40 bytes of the colour's pixel pattern at $0400
	for b := 0; b < 40; b++ {
		v := uint8(0)
		for k := 0; k < 7; k++ {
			s := 7*b + k
			v |= uint8(int(uint8(ci >> (s & 1) & 1 << k)))
		}
		t.low[b] = uint8(int(v) | int(hi))
	}
	var r1 int
	var r2 int
	col1 := textDiv7((x1+uint32(t.wbit))&0xFFFF, &r1)
	col2 := textDiv7((x2+uint32(t.wbit))&0xFFFF, &r2)
	fm := M775B[r1]
	lm := M7763[r2]
	x := uint32(y1) & 0xFF
	for guard := 0; guard < 256; guard++ {
		var a uint32
		if rowAddr(m, int(x), &a) != 0 {
			y := uint32(col1)
			v := uint8((int(textRd(m, a+y)) ^ int(t.low[y&0xFF])) & int(fm))
			if y < uint32(col2) {
				textWr(m, a+y, uint8(int(v)^int(textRd(m, a+y))))
				y = (y + 1) & 0xFF
				for y != uint32(col2) {
					textWr(m, a+y, t.low[y])
					y = (y + 1) & 0xFF
				}
				v = uint8(int(t.low[y]) ^ int(textRd(m, a+y)))
			}
			v &= uint8(int(lm))
			textWr(m, a+y, uint8(int(v)^int(textRd(m, a+y))))
		}
		x = (x + 1) & 0xFF
		if x > uint32(y2&0xFF) {
			break
		}
	}
}

// The background colour for erasing: black, or white in INVERSE ($64F2, $689B).
func background(m *Mach) int {
	return int((&m.text).pal) | iif(int(m.invflg)&0x80 != 0, 0, 3)
}

// $64C6: erase the cell at the cursor (the width of the last glyph looked up).
func eraseCell(m *Mach) {
	t := &m.text
	x1 := uint32(t.cx)
	x2 := (x1 + uint32((int(t.g[0])-1)&0xFF) + uint32(t.met[2])) & 0xFFFF
	y1 := uint8(int(t.cy) + int(t.met[4]))
	y2 := uint8(int(y1) + int(t.met[1]) - 1)
	textFill(m, x1, int(y1), int(y2), x2, background(m))
}

// $688D: the window's right edge.
func rightEdge(m *Mach) uint32 {
	return uint32(int((&m.text).ww)-1) & 0xFFFF
}

// $6852: clear to the end of the line (CE$, & CEL).
func clearEol(m *Mach) {
	t := &m.text
	textFill(m, uint32(t.cx), int(t.cy), int(uint8(int(t.cy)+int(t.met[1])-1)), rightEdge(m), background(m))
}

// $686F: clear to the end of the window (CF$, & CEW).
func clearEow(m *Mach) {
	t := &m.text
	clearEol(m)
	textFill(m, 0, int(uint8(int(t.cy)+int(t.met[1]))), int(uint8(int(t.wh)-1)), rightEdge(m), background(m))
}

// ---------------------------------------------------------------------------
// Cursor movement
// ---------------------------------------------------------------------------
// $6451: line feed. At the bottom the cursor wraps to the top line.
func lineFeed(m *Mach) {
	t := &m.text
	a := uint32(t.met[1]) + uint32(t.met[4])
	a = a&0xFF + uint32(t.met[3]) + a>>8 // the carries run on through the ADCs
	y := a&0xFF + uint32(t.cy) + a>>8
	if y > 255 {
		t.cy = 0
		return
	}
	t.cy = uint8(y)
	end := y + uint32(t.met[1]) + 1
	if end > 255 || end > uint32(t.wh) {
		t.cy = 0
	}
}

// $6500: carriage return and line feed.
func newline(m *Mach) {
	(&m.text).cx = 0
	lineFeed(m)
}

// $6476: reverse line feed.
func lineUp(m *Mach) {
	t := &m.text
	y := int(t.cy) - int(t.met[1])
	if y < 0 {
		t.cy = 0
		return
	}
	y -= int(t.met[3])
	if y < 0 {
		t.cy = 0
		return
	}
	y = (y - int(t.met[4])) & 0xFF // no borrow check here
	if y < int(t.wy) {
		t.cy = 0 // compares with the window top
		return
	}
	t.cy = uint8(y)
}

// $6428: forward one cell; a new line if the next cell would not fit.
func forward(m *Mach) {
	t := &m.text
	t.cx = uint16(int(t.cx) + int(t.met[0]) + int(t.met[2]))
	if uint32(t.cx)+uint32(t.met[0]) >= uint32(t.ww) {
		newline(m)
	}
}

// $63EA: back one cell; from the left edge to the end of the line above.
func backward(m *Mach) {
	t := &m.text
	t.cx = uint16(int(t.cx) - int(t.met[0]) - int(t.met[2]))
	if int(t.cx)&0x8000 != 0 {
		lineUp(m)
		t.cx = uint16(int(t.ww) - int(t.met[0]) - int(t.met[2]))
	}
}

// ---------------------------------------------------------------------------
// The line buffer and PRINT
// ---------------------------------------------------------------------------
func setOffset(m *Mach, a int) { // $652A
	(&m.text).boff = uint8(a)
	(&m.text).bw = uint16(int((&m.text).bw) + a&0xFF)
}

// $6365 (all = 1) / $6367 (all = 0): draw the buffered characters.
func flush(m *Mach, all int) {
	t := &m.text
	if t.bn != 0 {
		t.cx = uint16(int(t.cx) + int(t.boff))
		for i := 0; i < int(t.bn); i++ {
			drawGlyph(m, int(t.low[0x28+i]), int(t.pal))
			t.cx = uint16(int(t.cx) + int(t.g[0]) + int(t.met[2]))
		}
	}
	if all != 0 {
		t.bw = 0
		t.bn = 0
		t.bcont = 0
	}
	t.boff = 0
	t.bspace = 0
	m.centred = false
}

func textFlush(m *Mach) {
	flush(m, 1)
}

// $6251: buffer one character (bit 7 = inverse), wrapping at a space.
func bufferChar(m *Mach, ch int) {
	t := &m.text
	for again := 0; again < 64; again++ {
		glyphMetrics(m, ch&0x7F)
		x := int(t.bn)
		if x == 0 && t.boff == 0 && int(t.indent)&0x80 == int(t.bcont) {
			setOffset(m, int(t.indent)&0x7F)
		}
		if ch&0x7F == 0x20 {
			t.bspace = uint8(x)
			if x == 0 && int(t.bcont)&0x80 != 0 {
				return // no leading space on a wrapped line
			}
		}
		t.low[0x28+x] = uint8(ch)
		t.bn++
		t.bw = uint16(int(t.bw) + int(t.g[0]) + int(t.met[2]))
	check:
		if uint32(t.cx)+uint32(t.bw) < uint32(t.ww) && x < 0x4F {
			return
		}
		if t.bspace == 0 { // $62C1: no space: break the word here
			t.bn--
			ch = int(t.low[0x28+x])
			flush(m, 1)
			newline(m)
			continue
		}
		// $62D2: draw up to the last space, carry the rest to the next line
		count := int(t.bn)
		before := t.cx
		sp := int(t.bspace)
		t.bn = uint8(sp)
		flush(m, 0)
		drawn := uint16(int(t.cx) - int(before))
		t.bw = uint16(int(t.bw) - int(drawn))
		newline(m)
		glyphMetrics(m, 0x20)
		t.bw = uint16(int(t.bw) - (int(t.g[0])+int(t.met[2]))&0xFF)
		from := sp + 1
		t.bn = uint8(count - sp - 1)
		for i := 0; i < int(t.bn); i++ {
			t.low[0x28+i] = t.low[0x28+from+i]
		}
		t.bcont = 0x80
		if int(t.indent)&0x80 == 0 {
			return
		}
		setOffset(m, int(t.indent)&0x7F)
		x = from + int(t.bn) // X as the move loop left it
		goto check           // re-check the fit ($629F)
	}
}

// $6154: control characters.
func control(m *Mach, ch int) {
	t := &m.text
	if ch != 3 {
		flush(m, 1)
	}
	switch ch {
	case 1:
		flush(m, 1) // $6365
	case 2:
		home(m) // $64B2
		clearEow(m)
	case 3: // $63C3: centre the buffered line
		if t.boff == 0 && int(t.bn) != 0 {
			m.centred = true
			setOffset(m, (int(t.ww)-int(t.bw))&0xFFFF>>1)
		}
	case 5:
		clearEol(m) // CE$
	case 6:
		clearEow(m) // CF$
	case 7:
		machClick(m) // $63E2: the bell
	case 8:
		backward(m)
	case 9:
		forward(m)
	case 10:
		lineFeed(m)
	case 11:
		lineUp(m)
	case 12: // $6490: clear the whole page, home
		newline(m)
		for a := uint32(0); a < 0x2000; a++ {
			textWr(m, uint32(iif(int(m.hpag) == 0x40, 0x40, 0x20))<<8|a, 0)
		}
		home(m)
	case 13:
		newline(m)
	default: // 0, 4 and 14-31 do nothing
	}
}

// $6128: one character from PRINT.
func textPutc(m *Mach, ch int) {
	t := &m.text
	ch &= 0x7F
	if ch < 0x20 {
		control(m, ch)
		return
	}
	if int(m.invflg)&0x80 == 0 {
		ch |= 0x80 // INVERSE
	}
	if int(t.noparse)&0x80 != 0 { // & NOPARSE: straight to the screen
		drawGlyph(m, ch, int(t.pal))
		t.cx = uint16(int(t.cx) + int(t.g[0]) + int(t.met[2]))
		return
	}
	bufferChar(m, ch)
}

// ---------------------------------------------------------------------------
// & commands
// ---------------------------------------------------------------------------
// $710A: every driver control first draws the buffered line.
func controlEntry(m *Mach) {
	flush(m, 1)
}

func ampHook(m *Mach) { // $60CD
	t := &m.text
	if t.inited == 0 {
		textInit(m)
	}
	m.gfx.textFlush = textFlush
	m.gfx.textCout = textPutc
	t.font = 0x6BEB
	m.gfx.set[0] = 0x6BEB
	t.fontN = 0
	t.noparse = 0
	t.boff = 0
	t.indent = 0
	t.pal = 0
	if int(m.hpag) != 0x40 {
		m.hpag = 0x20
	}
	t.wtab[0][7] = m.hpag
	selectWindow(m, 0)
	t.hooked = 1
	m.textMode = 0
	m.page2 = b2i(int(m.hpag) == 0x40)
	loadMetrics(m)
}

func ampUnhook(m *Mach) { // $6BC0: a CR through the hook, then COUT1
	textPutc(m, 0x0D)
	(&m.text).hooked = 0
}

func ampDfw(m *Mach, n int, x int, y int, w int, h int) { // $69E7 / $68E7
	t := &m.text
	controlEntry(m)
	r := t.wtab[n&7][:]
	r[0] = uint8(x)
	r[1] = uint8(x >> 8)
	r[2] = uint8(w)
	r[3] = uint8(w >> 8)
	r[4] = uint8(y)
	r[5] = uint8(h)
	r[6] = 0
	r[7] = m.hpag
}

func ampWind(m *Mach, n int) { // $6B33 / $6939
	controlEntry(m)
	selectWindow(m, iif(n == -2147483647-1, 0, n))
}

func ampCo(m *Mach, x int, y int) { // $6ABE / $696B
	t := &m.text
	if x == -2147483647-1 && y == -2147483647-1 { // CHR$(1), then home
		textPutc(m, 1)
		home(m)
		return
	}
	controlEntry(m)
	if x != -2147483647-1 {
		t.cx = uint16(x)
	}
	if y != -2147483647-1 {
		t.cy = uint8(y)
	}
}

func ampGcp(m *Mach, x *int, y *int) { // $6A38 / $6729
	controlEntry(m)
	if x != nil {
		*x = int((&m.text).cx)
	}
	if y != nil {
		*y = int((&m.text).cy)
	}
}

func ampIn(m *Mach, n int) { // $6B0A
	textPutc(m, 1)
	if n == -2147483647-1 {
		(&m.text).indent = 0
		return
	}
	lo := uint8(n)
	if int(lo)&0x80 != 0 {
		lo = uint8(int(lo) ^ 0x7F + 1) // -20 -> $80 | 20
	}
	(&m.text).indent = lo
}

// $6767: write one byte of a font's header, then reload the current metrics.
func fontByte(m *Mach, offset int, n int, font int, dflt int) {
	t := &m.text
	controlEntry(m)
	if n == -2147483647-1 {
		n = dflt
	}
	s := func() int {
		if font == -2147483647-1 {
			return int(t.fontN)
		}
		return font
	}()
	textWr(m, uint32(slot(m, s))+uint32(offset), uint8(n))
	loadMetrics(m)
}

func ampHsp(m *Mach, n int, font int) {
	fontByte(m, 5, n, font, 2)
}

func ampVsp(m *Mach, n int, font int) {
	fontByte(m, 6, n, font, 1)
}

func ampTsp(m *Mach, n int, font int) {
	fontByte(m, 7, n, font, 0)
}

func ampAft(m *Mach, n int) { // $6A22 / $674A
	controlEntry(m)
	if n == -2147483647-1 {
		n = 0
	}
	(&m.text).fontN = uint8(n)
	(&m.text).font = slot(m, n)
	loadMetrics(m)
}

func ampParse(m *Mach) {
	controlEntry(m)
	(&m.text).noparse = 0
}

func ampNoparse(m *Mach) {
	controlEntry(m)
	(&m.text).noparse = 0x80
}

func ampCel(m *Mach) {
	controlEntry(m)
	clearEol(m)
}

func ampCew(m *Mach) {
	controlEntry(m)
	clearEow(m)
}

func ampHt(m *Mach, n int) { // $650F: n cells from the left edge
	controlEntry(m)
	(&m.text).cx = 0
	for i := n & 0xFF; i > 0; i-- {
		forward(m)
	}
}

func ampVt(m *Mach, n int) { // $651D: line n from the top
	controlEntry(m)
	(&m.text).cy = 0xFF
	for i := n & 0xFF; i >= 0; i-- {
		lineFeed(m)
	}
}

func ampChigh(m *Mach) {
	(&m.text).pal = 0x00
	syncGfx(m)
}

func ampShigh(m *Mach) {
	(&m.text).pal = 0x80
	syncGfx(m)
}

func escape(m *Mach) {
	(&m.text).escaped = 1
	if (&m.text).onEscape != nil {
		(&m.text).onEscape(m)
	}
}

// $679A / $6797: "Press SPACE BAR to continue" on the bottom line of window 0
// (or of the current window when n >= 1). Space or Return continues and stays
// in the keyboard latch, so PEEK(-16384) = 13 afterwards means Return. Esc Esc
// goes to the menu.
func ampSpace(m *Mach, n int) {
	t := &m.text
	controlEntry(m)
	stay := b2i(n != -2147483647-1 && n&0xFF >= 1)
	machKeyClear(m)
	win := t.win
	cx := t.cx
	cy := t.cy
	indent := t.indent
	t.wtab[0][7] = m.hpag
	t.wtab[0][6] = 0
	t.indent = 0
	if stay == 0 {
		selectWindow(m, 0)
	}
	t.cy = uint8(int(t.wh) - int(textRd(m, uint32(t.font)+4)))
	clearEol(m)
	ampPrint(m, "Press SPACE BAR to continue\x03\x01")
	x := 1
	for {
		k := machKeyWait(m)
		if k == 0 {
			break // no host: nothing will come
		}
		if k == 0x8D || k == 0xA0 {
			break
		}
		if k != 0x9B {
			x = 1
			continue
		}
		if preDec(&x) != 0 {
			break // the second Esc in a row
		}
	}
	t.cx = 0 // $64BD
	clearEol(m)
	selectWindow(m, int(win))
	t.cx = cx
	t.cy = cy
	t.indent = indent
	if x < 0 {
		escape(m)
	}
}

// $61F9: wait up to `polls` keyboard polls (about 20 cycles each) for a key.
func waitKey(m *Mach, polls int) int {
	for polls > 0 {
		if machKeyPeek(m)&0x80 != 0 {
			m.waiting = 0
			return 1
		}
		if m.idle == nil {
			return 0
		}
		step := iif(polls < 800, polls, 800)
		m.waiting = 1
		machAdvance(m, uint64(step)*20)
		polls -= step
	}
	m.waiting = 0
	return b2i(machKeyPeek(m)&0x80 != 0)
}

// $6187: the input hook. Blinks the font's cursor character at the cursor
// until a key arrives; handles DELETE / left arrow itself by erasing the last
// typed character (*len is the typed length, the caller's X). Returns the key.
func inputHook(m *Mach, len_ *int) int {
	t := &m.text
	flush(m, 1)
	for {
		var got int
		for {
			c := int(t.met[5])
			if int(m.invflg)&0x80 == 0 {
				c |= 0x80
			}
			drawGlyph(m, c, int(t.pal))
			got = waitKey(m, 256*128)
			if got != 0 {
				break
			}
			eraseCell(m)
			got = waitKey(m, 256*64)
			if got != 0 {
				break
			}
			if m.idle == nil && machKeyPeek(m)&0x80 == 0 {
				return 0 // no host: give up
			}
		}
		k := machKeyPeek(m)
		machKeyClear(m)
		eraseCell(m)
		if k != 0xFF && k != 0x88 {
			return k
		}
		// $61C6: delete the last character
		if *len_-1 < 0 {
			return 0x88
		}
		*len_--
		glyphMetrics(m, int(m.ram[0x200+*len_])&0x7F)
		save := t.met[0]
		t.met[0] = t.g[0]
		backward(m)
		eraseCell(m)
		t.met[0] = save
	}
}

// $7260 / $727B: is buffer character x allowed by the ranges? Lower case
// letters are tried again as upper case (and then stored upper case).
func rangeMatch(r []uint8, rlen int, c int) int {
	y := 0
	for {
		if y >= rlen {
			return 0
		}
		a := int(r[postInc(&y)])
		if a == '-' {
			if y >= rlen {
				a = '-'
				goto literal
			}
			lo := int(r[postInc(&y)])
			if c == lo || c > lo { // CMP: c >= lo
				if y >= rlen {
					return 1 // no upper bound: a match
				}
				hi := int(r[postInc(&y)])
				if !(hi < c) {
					return 1 // c <= hi
				}
				continue
			}
			if y >= rlen {
				return 0 // below the range: skip its end
			}
			y++
			continue
		}
	literal:
		if a == c {
			return 1
		}
	}
}

func valid(buf []uint8, x int, r []uint8, rlen int) int {
	if rangeMatch(r, rlen, int(buf[x])) != 0 {
		return 1
	}
	c := int(buf[x])
	if c >= 0x7B || c < 0x61 {
		return 0
	}
	buf[x] = uint8(c - 0x20)
	return rangeMatch(r, rlen, int(buf[x]))
}

func ampInp(m *Mach, len_ int, ranges string, flag int, out *string, outlen int) int {
	return ampInpN(m, len_, ranges, -1, flag, out, outlen)
}

// $86D1: USR(n). Bit 2 waits for a key, bit 0 clears the strobe; USR(0)
// resets the Esc count, USR(1) clears the strobe. Returns the $C000 value
// (bit 7 set if a key was waiting). Esc returns 0; Esc Esc goes to the menu.
func usr(m *Mach, n int) int {
	t := &m.text
	n &= 0xFF
	if n == 0 {
		t.usrEsc = 0
		return 0
	}
	if n == 1 {
		machKeyClear(m)
		return 0
	}
	machAdvance(m, 4500) // the BASIC's call: a polling loop's pace
	for {
		k := machKeyPeek(m)
		if n&4 != 0 && k < 0x80 {
			if m.idle == nil {
				return k
			}
			m.waiting = 1
			machAdvance(m, 20*400)
			continue
		}
		m.waiting = 0
		if k == 0x9B {
			machKeyClear(m)
			prev := int(t.usrEsc) & 0x80
			t.usrEsc = uint8(0x80 | int(t.usrEsc)>>1)
			if prev != 0 {
				escape(m)
				return 0
			}
			if n&4 != 0 {
				continue
			}
			return 0
		}
		if k >= 0x80 {
			t.usrEsc = 0
		}
		if n&1 != 0 {
			machKeyClear(m)
		}
		return k
	}
}
