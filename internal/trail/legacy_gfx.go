// Ported from OpenTrail src/legacy/gfx.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The extension's graphics commands and the BASIC's HPLOT. See gfx.h.
// Addresses in comments are the extension's ($6000-$92FF).

package trail

func gfxInit(m *Mach) {
	g := &m.gfx
	g.set[0] = 0x6BEB // & HOOK: the built-in font ($60CD)
	g.win = GfxWindow{x: 0, w: 280, y: 0, h: 192, page: int(m.hpag)}
	g.attr = 0
}

func gfxSetAddr(m *Mach, n int) uint16 {
	return m.gfx.set[n&15]
}

func gfxFlush(m *Mach) {
	if m.gfx.textFlush != nil {
		m.gfx.textFlush(m)
	}
}

// ---------------------------------------------------------------------------
// & BOX ($697A, fill at $76A9): a rectangle in one of 8 colours, coordinates
// relative to the current window. Each row is merged with a 40-byte pattern
// that starts at the window's left byte ($70CE, built at $0400): the pattern
// bit of absolute pixel p is bit ((p + 1) & 1) of the colour, the high bit is the
// colour's. The partial bytes at either end also take the pattern's high bit.
// ---------------------------------------------------------------------------
// Row i of the current window: the row table at $6540/$6600 that selecting a
// window builds ($7024). Selecting writes only the window's own rows, so a
// box reaching below the window draws on rows left from an earlier, taller
// window (WIN:1005 clears the bottom of the screen from the 57-row status
// window this way). Without the text driver, the rows as $7024 builds them.
func gfxWinRow(m *Mach, w *GfxWindow, i int) uint16 {
	if m.text.inited != 0 && i < 192 {
		return m.text.row[i]
	}
	if w.page == 0x20 || w.page == 0x40 {
		// $7030
		return uint16(w.page*256 + int(hiresRow((w.y+i)&0xFF)) + w.x/7)
	}
	return uint16(w.page*256 + i*(w.w/7)) // $7072: a buffer window
}

var GFX_LMASK = [7]uint8{0xFF, 0xFE, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0} // $775B
var GFX_RMASK = [7]uint8{0x81, 0x83, 0x87, 0x8F, 0x9F, 0xBF, 0xFF} // $7763
func ampBox(m *Mach, x1 int, y1 int, x2 int, y2 int, colour int) {
	g := &m.gfx
	if x1 == -2147483647-1 { // & BOX alone: COUT $82
		if g.textCout != nil {
			g.textCout(m, 0x82)
		}
		return
	}
	// defaults from the window ($688D): its far corner and the text attribute
	c := int(g.attr) | iif(int(m.invflg)&0x80 != 0, 0, 3)
	if x2 == -2147483647-1 {
		x2 = g.win.w - 1
		y2 = g.win.h - 1
	}
	if colour != -2147483647-1 {
		c = colour&3 | iif(colour >= 4, 0x80, 0) // $69B9
	}
	gfxFlush(m)        // $710A -> $6365
	off := g.win.x % 7 // $0309
	left := g.win.x / 7
	bits := c & 3
	hi := c & 0x80
	var pat [40]uint8 // $70CE -> $0400
	for b := 0; b < 40; b++ {
		v := 0
		for k := 0; k < 7; k++ {
			p := (left+b)*7 + k
			v |= bits >> ((p + 1) & 1) & 1 << k
		}
		pat[b] = uint8(v | hi)
		m.ram[uint16(0x400+b)] = pat[b]
	}
	ax := (x1 + off) & 0xFFFF
	bx := (x2 + off) & 0xFFFF
	b1 := ax / 7
	s1 := ax % 7
	b2 := bx / 7
	s2 := bx % 7
	lm := GFX_LMASK[s1]
	rm := GFX_RMASK[s2]
	for yy := y1 & 0xFF; ; yy = (yy + 1) & 0xFF { // $770D-$7747, y1..y2 inclusive
		row := gfxWinRow(m, &g.win, yy)
		y := b1 & 0xFF
		a := uint8((int(m.ram[uint16(int(row)+y&0xFF)]) ^ int(m.ram[uint16(0x400+y&0xFF)])) & int(lm))
		if y >= b2&0xFF {
			a &= uint8(int(rm))
			m.ram[uint16(int(row)+y&0xFF)] = uint8(int(a) ^ int(m.ram[uint16(int(row)+y&0xFF)]))
		} else {
			m.ram[uint16(int(row)+y&0xFF)] = uint8(int(a) ^ int(m.ram[uint16(int(row)+y&0xFF)]))
			y++
			for y != b2&0xFF {
				m.ram[uint16(int(row)+y&0xFF)] = m.ram[uint16(0x400+y&0xFF)]
				y++
			}
			m.ram[uint16(int(row)+y&0xFF)] = uint8((int(m.ram[uint16(0x400+y&0xFF)])^int(m.ram[uint16(int(row)+y&0xFF)]))&int(rm) ^ int(m.ram[uint16(int(row)+y&0xFF)]))
		}
		if yy >= y2&0xFF {
			break
		}
	}
}

// & DFT n,addr ($69CD, control 10 at $6733)
func ampDft(m *Mach, n int, addr int) {
	gfxFlush(m)
	m.gfx.set[n&15] = uint16(addr)
}

// ---------------------------------------------------------------------------
// Image sets ($7B38): byte 1 is the offset of an index of 2-byte entries;
// entry n holds the image's offset in bits 0-13, bit 15 = raw row-order data.
// ---------------------------------------------------------------------------
func gfxLookup(m *Mach, n int, data *uint16, w *int, h *int, raw *int) int {
	set := m.gfx.set[7]
	idx := (int(m.ram[uint16(int(set)+1)]) + 2*n) & 0xFF // Y = set[1] + 2n, 8-bit
	lo := m.ram[uint16(int(set)+idx)]
	hi := m.ram[uint16(int(set)+(idx+1)&0xFF)]
	p := uint16(int(set) + (int(lo) | int(hi)&0x3F<<8))
	*w = int(m.ram[p])
	*h = int(m.ram[uint16(int(p)+1)])
	*data = uint16(int(p) + 2)
	*raw = int(hi) >> 7
	return 1
}

func imageSize(m *Mach, n int, w *int, h *int) int {
	var d uint16
	var raw int
	return gfxLookup(m, n, &d, w, h, &raw)
}

// x -> byte column and shift, rounding down for negative x ($8475)
func gfxXsplit(x int, col *uint8, shift *int) {
	x = int(int16(x))
	q := func() int {
		if x >= 0 {
			return x / 7
		}
		return -((-x + 6) / 7)
	}()
	*col = uint8(q)
	*shift = x - q*7
}

func gfxRow(m *Mach, y int) uint16 { // $826A/$832A | $E6
	return uint16(int(m.hpag)*256 + int(hiresRow(y)))
}

// shift tables built by & CST: lo[v] = v << s (7 bits), hi[v] = v >> (7 - s)
func gfxT1(m *Mach, s int, v int) uint8 {
	return m.ram[uint16(int(m.gfx.shiftBase)+(s-1)*256+v)]
}

func gfxT2(m *Mach, s int, v int) uint8 {
	return m.ram[uint16(int(m.gfx.shiftBase)+(s-1)*256+128+v)]
}

func gfxRlePut(r *GfxRle, v uint8) { // $85D9
	m := r.m
	if r.mem != 0 {
		m.ram[r.dst] = v
		r.dst = uint16(int(r.dst) + r.width)
	} else if int(r.row) < 192 {
		a := gfxRow(m, int(r.row))
		y := r.col
		if r.shift == 0 {
			if int(y) < 40 {
				m.ram[uint16(int(a)+int(y))] = v
			}
		} else {
			// $7E5E
			s := r.shift
			hb := uint8(int(v) & 0x80)
			x := uint8(int(v) & 0x7F)
			M1 := [7]uint8{0, 0xFE, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0}
			M2 := [7]uint8{0, 0x81, 0x83, 0x87, 0x8F, 0x9F, 0xBF}
			if int(y) < 40 {
				p := m.ram[uint16(int(a)+int(y)):]
				p[0] = uint8((int(gfxT1(m, s, int(x)))|int(hb)^int(p[0]))&int(M1[s]) ^ int(p[0]))
			}
			y++
			if int(y) < 40 {
				p := m.ram[uint16(int(a)+int(y)):]
				p[0] = uint8((int(gfxT2(m, s, int(x)))|int(hb)^int(p[0]))&int(M2[s]) ^ int(p[0]))
			}
		}
	}
	r.count++
	r.row++ // $8632
	if int(r.row) == int(r.rowend) {
		if r.mem != 0 {
			r.colstart++
			r.dst = r.colstart
		}
		r.row = r.row0
		r.col++
	}
}

func gfxRleBlit(m *Mach, src uint16, w int, h int, shift int, col uint8, y uint8, mem int, dst uint16, count *int) uint16 {
	r := GfxRle{m: m, shift: shift, mem: mem, col: col, row: y, row0: y, rowend: uint8(int(y) + h), width: w, dst: dst, colstart: dst, count: 0}
	for { // $856D
		c := m.ram[postInc(&src)]
		if int(c) < 0x40 {
			for n := int(c); n >= 0; n-- {
				gfxRlePut(&r, m.ram[postInc(&src)])
			}
		} else if int(c) < 0x80 {
			v := m.ram[postInc(&src)]
			for n := int(c) & 0x3F; n >= 0; n-- {
				gfxRlePut(&r, v)
			}
		} else if int(c) == 0xC0 {
			break
		} else {
			// $80-$BF and $C1-$FF
			a := m.ram[postInc(&src)]
			b := m.ram[postInc(&src)]
			for n := int(c) & 0x3F; n >= 0; n-- {
				gfxRlePut(&r, a)
				gfxRlePut(&r, b)
			}
		}
	}
	if count != nil {
		*count = r.count
	}
	return src
}

// The raw row-order blitter ($80D5 shifted, $8084 unshifted).
func gfxRawBlit(m *Mach, src uint16, w int, h int, shift int, col uint8, y uint8) int {
	end := uint8(int(y) + h)
	n := 0
	MASK := [7]uint8{0x00, 0x01, 0x03, 0x07, 0x0F, 0x1F, 0x3F} // $81A5
	for row := y; int(row) != int(end); row, src = row+1, uint16(int(src)+w) {
		if int(row) >= 192 {
			continue
		}
		a := gfxRow(m, int(row))
		yy := col
		if shift == 0 { // $8084
			for x := 0; x < w; x, yy, n = x+1, yy+1, n+1 {
				if int(yy) < 40 {
					m.ram[uint16(int(a)+int(yy))] = m.ram[uint16(int(src)+x)]
				}
			}
			continue
		}
		carry := uint8(int(m.ram[uint16(int(a)+int(yy))]) & int(MASK[shift])) // $8132: keep the pixels left of x
		last := uint8(0)
		for x := 0; x < w; x, yy, n = x+1, yy+1, n+1 {
			d := m.ram[uint16(int(src)+x)]
			v := uint8(int(d) & 0x7F)
			if int(yy) < 40 {
				m.ram[uint16(int(a)+int(yy))] = uint8(int(gfxT1(m, shift, int(v))) | int(carry) | int(d)&0x80)
			}
			carry = gfxT2(m, shift, int(v))
			last = uint8(int(d) & 0x80)
		}
		if int(yy) < 40 { // $8163: the spill byte
			p := m.ram[uint16(int(a)+int(yy)):]
			mk := uint8(int(MASK[shift]) | 0x80)
			p[0] = uint8((int(carry)|int(last)^int(p[0]))&int(mk) ^ int(p[0]))
		}
	}
	return n
}

// & IMAGE n,x,y ($891E): draw image n of the set in slot 7 at pixel x, row y.
func ampImage(m *Mach, n int, x int, y int) {
	var data uint16
	var w int
	var h int
	var raw int
	var shift int
	var col uint8
	gfxLookup(m, n&0xFF, &data, &w, &h, &raw)
	gfxXsplit(x, &col, &shift)
	var cnt int
	if raw != 0 {
		gfxRawBlit(m, data, w, h, shift, col, uint8(y))
	} else {
		gfxRleBlit(m, data, w, h, shift, col, uint8(y), 0, 0, &cnt)
	}
}

// & UIM n,addr[,var] ($8FB5, $7E93): unpack image n into memory at addr as a
// one-image raw set (header 01 00 06 80 00 00, then width, height, rows).
func ampUim(m *Mach, n int, addr int, len_ *int) {
	HDR := [6]uint8{0x01, 0x00, 0x06, 0x80, 0x00, 0x00} // $7F21
	a := uint16(addr)
	for i := 0; i < 6; i++ {
		m.ram[uint16(int(a)+i)] = HDR[i]
	}
	var data uint16
	var w int
	var h int
	var raw int
	gfxLookup(m, n&0xFF, &data, &w, &h, &raw)
	m.ram[uint16(int(a)+6)] = uint8(w)
	m.ram[uint16(int(a)+7)] = uint8(h)
	var cnt int
	gfxRleBlit(m, data, w, h, 0, 0, 0, 1, uint16(int(a)+8), &cnt)
	if len_ != nil {
		*len_ = (w*h + 2 + 6) & 0xFFFF
	}
}

// & CST addr ($8787, $7A96): build the six shift tables at addr.
func ampCst(m *Mach, addr int) {
	base := uint16(addr)
	m.gfx.shiftBase = base
	for s := 1; s <= 6; s++ {
		for v := 0; v < 128; v++ {
			m.ram[uint16(int(base)+(s-1)*256+v)] = uint8(v << s & 0x7F)
			m.ram[uint16(int(base)+(s-1)*256+128+v)] = uint8(v >> (7 - s))
		}
	}
}

// & RFL "file" AT addr: the file's body (after the DOS address/length header).
func ampRfl(m *Mach, file string, addr int) int {
	var buf [65536]uint8
	n := func() int {
		if m.load != nil {
			return m.load(m.loadCtx, file, buf[:], 65536)
		}
		return -1
	}()
	if n < 0 {
		return 6 // FILE NOT FOUND
	}
	for i := 0; i < n; i++ {
		m.ram[uint16(addr+i)] = buf[i]
	}
	return 0
}

// & DUN "file" [AT addr,pages] ($87D4): unpack a .PCK picture onto the page.
// The file streams through a buffer (default one page of DOS's own); the
// buffer's final contents are not modelled.
func ampDun(m *Mach, file string, addr int, pages int) int {
	_ = addr
	_ = pages
	var buf [16384]uint8
	n := func() int {
		if m.load != nil {
			return m.load(m.loadCtx, file, buf[:], 16384)
		}
		return -1
	}()
	if n < 0 {
		return 6
	}
	p := 0
	row := uint8(0)
	col := uint8(0)
	for p < n { // $8829
		c := buf[postInc(&p)]
		if int(c)&0xC0 == 0 {
			for k := int(c); k >= 0 && p < n; k-- {
				for {
					m.ram[uint16(int(m.hpag)*256+int(hiresRow(int(row)))+int(col))] = buf[postInc(&p)]
					if int(preInc(&row)) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		} else if int(c) >= 0xC0 { // $8879: any $C0-$FF ends
			break
		} else if int(c) < 0x80 {
			v := uint8(func() int {
				if p < n {
					return int(buf[postInc(&p)])
				}
				return 0
			}())
			for k := int(c) & 0x3F; k >= 0; k-- {
				for {
					m.ram[uint16(int(m.hpag)*256+int(hiresRow(int(row)))+int(col))] = v
					if int(preInc(&row)) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		} else {
			a := uint8(func() int {
				if p < n {
					return int(buf[postInc(&p)])
				}
				return 0
			}())
			b := uint8(func() int {
				if p < n {
					return int(buf[postInc(&p)])
				}
				return 0
			}())
			for k := int(c) & 0x3F; k >= 0; k-- {
				for {
					m.ram[uint16(int(m.hpag)*256+int(hiresRow(int(row)))+int(col))] = a
					if int(preInc(&row)) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
				for {
					m.ram[uint16(int(m.hpag)*256+int(hiresRow(int(row)))+int(col))] = b
					if int(preInc(&row)) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		}
	}
	return 0
}

// & TAKE x1,y1,x2,y2,addr ($8E22, $8678): save a byte-aligned rectangle of the
// page: width, height, then the rows.
func ampTake(m *Mach, x1 int, y1 int, x2 int, y2 int, addr int) {
	c1 := uint8(x1 & 0xFFFF / 7)
	c2 := uint8(x2 & 0xFFFF / 7)
	r := uint8(y1)
	h := uint8(y2 - y1 + 1)
	a := uint16(addr)
	m.ram[a] = uint8(int(c2) - int(c1) + 1)
	m.ram[uint16(int(a)+1)] = h
	d := uint16(int(a) + 2)
	for {
		row := uint16(int(m.hpag)*256 + int(hiresRow(int(r)))) // $7954
		y := c1
		for {
			m.ram[postInc(&d)] = m.ram[uint16(int(row)+int(y))]
			y++
			if !(int(y) <= int(c2) && int(y) != 0) {
				break
			}
		}
		r++
		if !(preDec(&h) != 0) {
			break
		}
	}
}

// & PUT x,y,addr ($8BCC, $8200): restore a saved rectangle at byte column
// floor(x/7), row y; rows off the page and columns past 39 are skipped.
func ampPut(m *Mach, x int, y int, addr int) {
	var col uint8
	var shift int
	gfxXsplit(x, &col, &shift)
	a := uint16(addr)
	w := int(m.ram[a])
	h := int(m.ram[uint16(int(a)+1)])
	src := uint16(int(a) + 2)
	yy := y & 0xFFFF
	for {
		hi := yy >> 8
		lo := yy & 0xFF
		if hi&0x80 == 0 && hi != 1 && lo < 192 {
			row := gfxRow(m, lo)
			c := col
			for i := 0; i < w; i, c = i+1, c+1 {
				if int(c) < 40 {
					m.ram[uint16(int(row)+int(c))] = m.ram[uint16(int(src)+i)]
				}
			}
		}
		src = uint16(int(src) + w)
		yy = (yy + 1) & 0xFFFF
		h = (h - 1) & 0xFF
		if !(h != 0) {
			break
		}
	}
}

// & DPC x,y,var ($8988, $84DD): colour 0-3 of the even-aligned pixel pair.
func ampDpc(m *Mach, x int, y int, colour *int) {
	SWAP := [4]uint8{0, 2, 1, 3} // $850D
	xe := x & 0xFFFE
	row := gfxRow(m, y&0xFF)
	b := xe / 7
	s := xe % 7
	v := m.ram[uint16(int(row)+b)]
	var bits int
	if s == 6 {
		bits = int(v)>>6&1 | int(m.ram[uint16(int(row)+b+1)])&1<<1
	} else {
		bits = int(v) >> s & 3
	}
	if colour != nil {
		*colour = int(SWAP[bits])
	}
}

// ---------------------------------------------------------------------------
// HGR2, HCOLOR= and HPLOT: the BASIC's own hi-res drawing. A dot at x sets
// bit x % 7 of byte x / 7 and the byte's colour bit (7) to the colour's. A
// colour is a byte pattern as on an even byte; on an odd byte, a pattern
// whose dots alternate is shifted by one dot.
// ---------------------------------------------------------------------------
func hdot(m *Mach, x int, y int) {
	col := x / 7
	c := m.gfx.hcolor
	if col&1 != 0 && (int(c)>>6^int(c)>>5)&1 != 0 {
		c ^= 0x7F
	}
	mask := uint8(0x80 | int(1)<<(x%7))
	p := m.ram[uint16(int(m.hpag)*256+int(hiresRow(y))+col):]
	p[0] = uint8(int(p[0]) & ^int(mask) | int(c)&int(mask))
}

// HGR2: page 2 cleared to black and shown
func hgr2(m *Mach) {
	m.hpag = 0x40
	m.page2 = 1
	m.textMode = 0
	clear(m.ram[0x4000:])
}

// HCOLOR=
func hcolor(m *Mach, c int) {
	PATTERN := [8]uint8{0x00, 0x2A, 0x55, 0x7F, 0x80, 0xAA, 0xD5, 0xFF}
	m.gfx.hcolor = PATTERN[c&7]
}

// HPLOT x,y. Out-of-range points are ignored (the original stopped with
// ?ILLEGAL QUANTITY, which the game never provokes).
func hplot(m *Mach, x int, y int) {
	if x < 0 || x >= 280 || y < 0 || y >= 192 {
		return
	}
	m.gfx.hx = x
	m.gfx.hy = y
	hdot(m, x, y)
	machAdvance(m, 7700) // calibrated
}

// HPLOT TO x,y, from the last point: a line of dx + dy + 1 dots, each a step
// across or a step up or down from the one before, never both.
func hplotTo(m *Mach, x int, y int) {
	if x < 0 || x >= 280 || y < 0 || y >= 192 {
		return
	}
	px := m.gfx.hx
	py := m.gfx.hy
	dx := abs(x - px)
	dy := abs(y - py)
	sx := iif(x < px, -1, 1)
	sy := iif(y < py, -1, 1)
	err := dx - dy
	for n := dx + dy; ; n-- {
		hdot(m, px, py)
		if n == 0 {
			break
		}
		if err >= 0 {
			px += sx
			err -= dy
		} else {
			py += sy
			err += dx
		}
	}
	m.gfx.hx = x
	m.gfx.hy = y
	// calibrated: 6550 for "TO x,y", then 87 per step
	machAdvance(m, 6550+87*uint64(uint32(dx+dy+1)))
}
