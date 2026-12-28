// Ported from OpenTrail src/legacy/dalles.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// DALLESUTIL.OBJ rebuilt. See dalles.h. Addresses in comments are the
// original's ($3000-$3BF4).

package trail

// $39EA: sprite records
// $3AB5: col1, y1, col2, y2
// $3AC1: taken off / put back
// $333D: overlap results
// Cycle costs, calibrated on the original: each
// command's statement including Applesoft's argument parsing, plus its work.
// DPB, KILP, RMOVP
func dallesInstall(m *Mach) {
	for a := 0x3A85; a <= 0x3AC3; a++ {
		m.ram[uint16(a)] = 0
	}
	for a := 0x333D; a <= 0x3345; a++ {
		m.ram[uint16(a)] = 0
	}
	machAdvance(m, 60000) // the & RNH load, roughly
}

// $3783: x -> byte column and shift, rounding down for negative x
func dXsplit(x int, col *uint8, shift *int) {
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

// $349E: image n of the set in slot 7 (the index is assumed at offset 0)
func dLookup(m *Mach, n int, w *int, h *int) uint16 {
	set := m.gfx.set[7]
	y := n*2&0xFF + 1
	hi := m.ram[uint16(int(set)+y&0xFF)]
	lo := m.ram[uint16(int(set)+(y-1)&0xFF)]
	p := uint16(int(set) + (int(lo) | int(hi)&0x3F<<8))
	*w = int(m.ram[p])
	*h = int(m.ram[uint16(int(p)+1)])
	return uint16(int(p) + 2)
}

// shift tables: shift s at base + 256 s, lo[v] = v << s (7 bits), hi[v] = v >> (7 - s)
func dLo(m *Mach, s int, v int) uint8 {
	return m.ram[uint16(int(m.gfx.shiftBase)+s*256+v)]
}

func dHi(m *Mach, s int, v int) uint8 {
	return m.ram[uint16(int(m.gfx.shiftBase)+s*256+128+v)]
}

func dRow(m *Mach, y int) uint16 {
	return uint16(int(m.hpag)*256 + int(hiresRow(y))) // $34FB/$35BB
}

func dallesCst(m *Mach, addr int) { // $3AD8, $33F9
	base := uint16(addr)
	m.gfx.shiftBase = base
	for s := 0; s <= 6; s++ {
		for v := 0; v < 128; v++ {
			m.ram[uint16(int(base)+s*256+v)] = uint8(v << s & 0x7F)
			m.ram[uint16(int(base)+s*256+128+v)] = uint8(v >> (7 - s))
		}
	}
	machAdvance(m, 77000)
}

// $3AEF, $36CC: a raw image; every screen byte it covers takes its pixels and
// (except the spill byte past the right edge) the image byte's high bit.
func dallesImage(m *Mach, n int, x int, y int) {
	var w int
	var h int
	var s int
	var col uint8
	src := dLookup(m, n&0xFF, &w, &h)
	dXsplit(x, &col, &s)
	row := uint8(y)
	MASK := [7]uint8{0x00, 0x01, 0x03, 0x07, 0x0F, 0x1F, 0x3F} // $377C
	bytes := 0
	rows := uint8(h)
	for {
		// $3702, DEC $94
		if int(row) < 192 {
			a := dRow(m, int(row))
			yy := col
			cnt := uint8(w)
			if s == 0 { // $367B
				i := 0
				for {
					if int(yy) < 40 {
						m.ram[uint16(int(a)+int(yy))] = m.ram[uint16(int(src)+i)]
					}
					i++
					yy++
					bytes++
					if !(preDec(&cnt) != 0) {
						break
					}
				}
			} else {
				carry := uint8(int(m.ram[uint16(int(a)+int(yy))]) & int(MASK[s])) // $371D
				v := 0
				i := 0
				for {
					d := m.ram[uint16(int(src)+i)]
					v = int(d) >> 7
					if int(yy) < 40 {
						m.ram[uint16(int(a)+int(yy))] = uint8(int(dLo(m, s, int(d)&0x7F)) | int(carry) | iif(v != 0, 0x80, 0))
					}
					carry = dHi(m, s, int(d)&0x7F)
					i++
					yy++
					bytes++
					if !(preDec(&cnt) != 0) {
						break
					}
				}
				if int(yy) < 40 { // $3752: the spill keeps its high bit
					c := uint8(int(carry) | iif(v != 0, 0x80, 0))
					m.ram[uint16(int(a)+int(yy))] = uint8((int(c)^int(m.ram[uint16(int(a)+int(yy))]))&int(MASK[s]) ^ int(m.ram[uint16(int(a)+int(yy))]))
				}
			}
		}
		row++
		src = uint16(int(src) + w)
		if !(preDec(&rows) != 0) {
			break
		}
	}
	machAdvance(m, 27500+uint64(bytes)*uint64(iif(s != 0, 63, 25)))
}

// ---------------------------------------------------------------------------
// Sprites
// ---------------------------------------------------------------------------
// $30CB: draw sprite k at its position, saving the bytes it covers.
func dDraw(m *Mach, k int) {
	r := uint16(0x3A85 + 16*k)
	m.ram[r] = 0x80 // $3A19
	s := int(m.ram[uint16(int(r)+1)])
	col := m.ram[uint16(int(r)+2)]
	w := m.ram[uint16(int(r)+3)]
	y := m.ram[uint16(int(r)+4)]
	h := m.ram[uint16(int(r)+5)]
	mask := uint16(int(m.ram[uint16(int(r)+6)]) | int(m.ram[uint16(int(r)+7)])<<8)
	pic := uint16(int(m.ram[uint16(int(r)+8)]) | int(m.ram[uint16(int(r)+9)])<<8)
	save := uint16(int(m.ram[uint16(int(r)+14)]) | int(m.ram[uint16(int(r)+15)])<<8)
	first := dHi(m, s, 0x7F) // $30E9: pixels left of x kept
	beyond := uint8(int(first) ^ 0x7F)
	x := uint8(0) // the X register
	bytes := 0
	rows := h
	for {
		if int(y) >= 192 { // $3100
			save++
			x += uint8(int(w))
		} else {
			a := dRow(m, int(y))
			yy := col
			mc := first
			pc := uint8(0)
			andv := uint8(0)
			eorv := uint8(0)
			hb := uint8(0)
			left := int(w)
			for {
				if left > 0 { // $3134
					mv := uint8(int(m.ram[uint16(int(mask)+int(x))]) & 0x7F)
					andv = uint8(int(dLo(m, s, int(mv))) | int(mc))
					mc = dHi(m, s, int(mv))
					p := m.ram[uint16(int(pic)+int(x))]
					hb = uint8(int(p) & 0x80)
					eorv = uint8(int(dLo(m, s, int(p)&0x7F)) | int(hb) | int(pc))
					pc = dHi(m, s, int(p)&0x7F)
				} else if left == 0 { // $317D: the spill byte
					save++
					x--
					if int(yy) < 40 {
						andv = uint8(int(mc) | int(beyond))
						eorv = uint8(int(pc) | int(hb))
					}
				}
				if int(yy) < 40 { // $3162
					v := m.ram[uint16(int(a)+int(yy))]
					m.ram[uint16(int(save)+int(x))] = v
					m.ram[uint16(int(a)+int(yy))] = uint8(int(v)&int(andv) ^ int(eorv))
					bytes++
				}
				x++
				yy++
				if preDec(&left) < 0 {
					break
				}
			}
		}
		y++
		if !(preDec(&rows) != 0) {
			break
		}
	}
	machAdvance(m, 400+uint64(bytes)*65)
}

// $31AD: put back what sprite k's last drawing covered.
func dRestore(m *Mach, k int) {
	r := uint16(0x3A85 + 16*k)
	if int(m.ram[r])&0x80 == 0 {
		return // $3A62
	}
	col := m.ram[uint16(int(r)+10)]
	w := m.ram[uint16(int(r)+11)]
	y := m.ram[uint16(int(r)+12)]
	h := m.ram[uint16(int(r)+13)]
	save := uint16(int(m.ram[uint16(int(r)+14)]) | int(m.ram[uint16(int(r)+15)])<<8)
	end := uint8(int(col) + int(w))
	yend := uint8(int(y) + int(h))
	x := uint8(0)
	bytes := 0
	for row := y; ; {
		if int(row) >= 192 {
			x += uint8(int(w))
		} else {
			a := dRow(m, int(row))
			yy := col
			for {
				if int(yy) < 40 {
					m.ram[uint16(int(a)+int(yy))] = m.ram[uint16(int(save)+int(x))]
					bytes++
				}
				x++
				yy++
				if !(int(yy) != int(end)) {
					break
				}
			}
		}
		row++
		if int(row) == int(yend) {
			break
		}
	}
	machAdvance(m, 300+uint64(bytes)*20)
}

// $32F6: inclusive interval test on values offset by imm and saturated at 255
func dOverlap(a1 int, a2 int, b1 int, b2 int, imm int) int {
	A1 := iif(a1+imm > 255, 255, a1+imm)
	A2 := iif(a2+imm > 255, 255, a2+imm)
	B1 := iif(b1+imm > 255, 255, b1+imm)
	B2 := iif(b2+imm > 255, 255, b2+imm)
	if A1 == B2 {
		return 1
	}
	if A1 > B2 {
		return 0
	}
	if A1 >= B1 {
		return 1
	}
	if A2 >= B2 {
		return 1
	}
	return b2i(A2 >= B1)
}

// $328A + $39C9: test rect k against rects 0..k-1, mark the overlapping ones;
// returns 1 if any of 0..k-1 is now marked (already marked ones count).
func dTest(m *Mach, k int) int {
	t := uint16(0x3AB5 + 4*k)
	any_ := 0
	for i := 0; i < k; i++ {
		u := uint16(0x3AB5 + 4*i)
		xo := dOverlap(int(m.ram[t]), int(m.ram[uint16(int(t)+2)]), int(m.ram[u]), int(m.ram[uint16(int(u)+2)]), 0xD7)
		yo := dOverlap(int(m.ram[uint16(int(t)+1)]), int(m.ram[uint16(int(t)+3)]), int(m.ram[uint16(int(u)+1)]), int(m.ram[uint16(int(u)+3)]), 0x3F)
		m.ram[uint16(0x333D+i)] = uint8(iif(xo != 0 && yo != 0, 0x80, 0))
	}
	for i := k - 1; i >= 0; i-- {
		m.ram[uint16(0x3AC1+i)] |= uint8(int(m.ram[uint16(0x333D+i)]) & 0x80)
		if int(m.ram[uint16(0x3AC1+i)])&0x80 != 0 {
			any_ = 1
		}
	}
	machAdvance(m, 700+250*uint64(uint32(k)))
	return any_
}

// $38BA: which sprites must come off and go back on around slot's change.
func dClosure(m *Mach, slot int) {
	for k := slot; k >= 0; k-- {
		m.ram[uint16(0x3AC1+k)] = 0
	}
	m.ram[uint16(0x3AC1+slot)] = 0x80
	if slot == 0 {
		return
	}
	for k := slot; k >= 0; k-- { // $3969: last positions
		r := uint16(0x3A85 + 16*k)
		t := uint16(0x3AB5 + 4*k)
		m.ram[t] = m.ram[uint16(int(r)+10)]
		m.ram[uint16(int(t)+2)] = uint8(int(m.ram[uint16(int(r)+10)]) + int(m.ram[uint16(int(r)+11)]) - 1)
		m.ram[uint16(int(t)+1)] = m.ram[uint16(int(r)+12)]
		m.ram[uint16(int(t)+3)] = uint8(int(m.ram[uint16(int(r)+12)]) + int(m.ram[uint16(int(r)+13)]) - 1)
	}
	dTest(m, slot)
	r := uint16(0x3A85 + 16*slot)
	t := uint16(0x3AB5 + 4*slot) // $38E5: the new position
	m.ram[t] = m.ram[uint16(int(r)+2)]
	m.ram[uint16(int(t)+2)] = uint8(int(m.ram[uint16(int(r)+2)]) + int(m.ram[uint16(int(r)+3)]))
	m.ram[uint16(int(t)+1)] = m.ram[uint16(int(r)+4)]
	m.ram[uint16(int(t)+3)] = uint8(int(m.ram[uint16(int(r)+4)]) + int(m.ram[uint16(int(r)+5)]) - 1)
	s := slot
	for { // $390E
		if dTest(m, s) == 0 {
			return
		}
		if preDec(&s) == 0 {
			return
		}
		x := s
		for x >= 0 && int(m.ram[uint16(0x3AC1+x)])&0x80 == 0 {
			x-- // $3925
		}
		if x < 0 {
			return
		}
	}
}

func dRestoreUpto(m *Mach, slot int) { // $394B
	for k := 0; k <= slot; k++ {
		if int(m.ram[uint16(0x3AC1+k)])&0x80 != 0 {
			dRestore(m, k)
		}
	}
}

func dDrawFrom(m *Mach, slot int) { // $3932
	for k := slot; k >= 0; k-- {
		if int(m.ram[uint16(0x3AC1+k)])&0x80 != 0 && int(m.ram[uint16(0x3A85+16*k)])&0x80 != 0 {
			dDraw(m, k)
		}
	}
}

func dClear(m *Mach, n int) {
	for i := 0; i < 16; i++ {
		m.ram[uint16(int(uint16(0x3A85+16*n))+i)] = 0 // $39FF
	}
}

func ampDpb(m *Mach, n int, addr int) { // $3B55, $37AC
	dClear(m, n)
	m.ram[uint16(int(uint16(0x3A85+16*n))+14)] = uint8(addr)
	m.ram[uint16(int(uint16(0x3A85+16*n))+15)] = uint8(addr >> 8)
	machAdvance(m, 14000)
}

func ampKilp(m *Mach, n int) { // $3B72, $37C6
	for i := 15; i >= 0; i-- {
		m.ram[uint16(0x3A85+16*2+i)] = m.ram[uint16(int(uint16(0x3A85+16*n))+i)]
	}
	dClosure(m, 2)
	dRestoreUpto(m, 1)
	dClear(m, n)
	dDrawFrom(m, 2)
	machAdvance(m, 14000)
}

func ampPutp(m *Mach, slot int, image int, x int, y int) { // $3B7F, $37FA
	r := uint16(0x3A85 + 16*slot)
	var w int
	var h int
	var w2 int
	var h2 int
	mp := dLookup(m, image&0xFF, &w, &h)
	m.ram[uint16(int(r)+3)] = uint8(w)
	m.ram[uint16(int(r)+5)] = uint8(h)
	m.ram[uint16(int(r)+6)] = uint8(mp)
	m.ram[uint16(int(r)+7)] = uint8(int(mp) >> 8)
	pp := dLookup(m, (image+1)&0xFF, &w2, &h2)
	m.ram[uint16(int(r)+8)] = uint8(pp)
	m.ram[uint16(int(r)+9)] = uint8(int(pp) >> 8)
	var col uint8
	var s int
	dXsplit(x, &col, &s)
	m.ram[uint16(int(r)+2)] = col
	m.ram[uint16(int(r)+1)] = uint8(s)
	m.ram[uint16(int(r)+4)] = uint8(y)
	dClosure(m, slot)
	dRestoreUpto(m, slot)
	m.ram[r] = 0x80
	dDrawFrom(m, slot)
	for i := 0; i < 4; i++ {
		m.ram[uint16(int(r)+10+i)] = m.ram[uint16(int(r)+2+i)] // $3871: remember the position
	}
	m.ram[uint16(int(r)+11)]++ // one byte wider: the spill
	machAdvance(m, 39000)
}

func ampRmovp(m *Mach, n int) { // $3BBC, $3894
	dClosure(m, n)
	dRestoreUpto(m, n)
	m.ram[uint16(0x3AC1+n)] = 0
	dDrawFrom(m, n)
	dClear(m, n)
	machAdvance(m, 14000)
}
