// Ported from OpenTrail src/legacy/hunt.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The hunting game, rebuilt from the machine code in language-card RAM bank 2
// (spec §21). The port is literal: the original keeps its state in its own
// variables at $EDE9-$EEDF (and in a few bytes inside its code) and passes
// boxes and pointers through zero page, so this file does the same with two
// byte arrays, Z() for the zero page it uses and V() for $E000-$FFFF. The
// 8-bit arithmetic, and so the original's quirks, come out unchanged.
// Comments cite the original addresses.
//
// Coordinates are 16-bit: x 0..279 and y 0..191 on the field, negative or past
// the edge while an animal enters or leaves. Every object is a box
// (x1, y1, x2, y2), inclusive.

package trail

var H huntState

const (
	SET_ANIMALS = 0
	SET_SCENERY = 1
	SET_HUNTER  = 2
) // $D000, $D430, $F780
var SET_FILE = [3]string{"HUNT_ANIMALS.IMA", "HUNT_SCENERY.IMA", "HUNT_HUNTER.IMA"}

// ---------------------------------------------------------------------------
// Tables from the language card
// ---------------------------------------------------------------------------
// $E006-$E097: per direction (0 = east, counter-clockwise) the step dx/dy
// (lo, hi), the muzzle offset x (lo, hi) and y, the hunter's pose (bit 7 =
// mirrored), the walk frames, the scenery per zone, and the six animals.
var TAB_E006 = [146]uint8{
	0x02, 0x02, 0x00, 0xFE, 0xFE, 0xFE, 0x00, 0x02, // $E006 dx lo
	0x00, 0x00, 0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x00, // $E00E dx hi
	0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x01, 0x01, 0x01, // $E016 dy lo
	0x00, 0xFF, 0xFF, 0xFF, 0x00, 0x00, 0x00, 0x00, // $E01E dy hi
	0x15, 0x13, 0x0D, 0x00, 0xFE, 0xFE, 0x07, 0x15, // $E026 muzzle x lo
	0x00, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0x00, // $E02E muzzle x hi
	0x0A, 0x00, 0x00, 0x00, 0x0A, 0x0F, 0x13, 0x0F, // $E036 muzzle y
	0x87, 0x84, 0x01, 0x04, 0x07, 0x0A, 0x0D, 0x8A, // $E03E hunter pose
	0x00, 0x01, 0x00, 0x02, // $E046 walk frames
	0x00, 0x01, 0x02, 0x06, 0x07, 0x08, // $E04A zone 0
	0x06, 0x07, 0x08, 0x06, 0x07, 0x08, //        zone 1
	0x03, 0x04, 0x05, 0x0C, 0x0D, 0x0E, //        zone 2
	0x09, 0x0A, 0x0B, 0x0C, 0x0D, 0x0E, //        zone 3
	0x03, 0x04, 0x05, 0x03, 0x04, 0x05, //        zone 4
	0x03, 0x04, 0x64, 0x00, 0x28, 0x00, 0x00, 0x00, // 0 deer (buck)
	0x03, 0x08, 0xC8, 0x00, 0xC8, 0x00, 0x00, 0x00, // 1 bear
	0x0B, 0x04, 0xA4, 0x06, 0x2C, 0x01, 0x00, 0x00, // 2 buffalo
	0x03, 0x04, 0x78, 0x00, 0x1E, 0x00, 0x00, 0x00, // 3 deer
	0x03, 0x04, 0x02, 0x00, 0x08, 0x00, 0x00, 0x00, // 4 rabbit
	0x03, 0x04, 0x03, 0x00, 0x04, 0x00, 0x00, 0x00, // 5 squirrel
}
var BULLET_L = [7]uint8{0x03, 0x06, 0x0C, 0x18, 0x30, 0x60, 0x40} // $E4AD
var BULLET_R = [7]uint8{0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x01} // $E4B4
var PIXELS = [10]uint8{0, 7, 14, 21, 28, 35, 42, 49, 56, 63}      // $E52D
var SEVENS = [6]uint8{0x07, 0x0E, 0x1C, 0x38, 0x70, 0xE0}         // $EF46
var KEEP_L = [7]uint8{0x00, 0x81, 0x83, 0x87, 0x8F, 0x9F, 0xBF}   // $EFEA
var KEEP_R = [7]uint8{0xFE, 0xFC, 0xF8, 0xF0, 0xE0, 0xC0, 0x00}   // $EFF1
var EXPERT = [8]uint8{59, 'P', 'O', 'I', 'K', 44, 46, 47}         // $ED1E
var LOWBITS = [7]uint8{0x00, 0x01, 0x03, 0x07, 0x0F, 0x1F, 0x3F}  // $F381
var COLOUR = [4]uint8{0, 2, 1, 3}                                 // $F63B
// ---------------------------------------------------------------------------
// Machine plumbing
// ---------------------------------------------------------------------------
func cost(n int) {
	H.cyc += uint64(n)
}

func pace() { // spend the cycles counted so far
	if H.hook != nil {
		H.hook(H.hookCtx)
	}
	machAdvance(H.m, H.cyc)
	H.cyc = 0
}

// $F388/$F448: the address of hi-res row y on page $E6.
func rowAt(y uint8) uint16 {
	return uint16(int(H.m.hpag)<<8 + int(hiresRow(int(y))))
}

func ram(a uint16) []uint8 {
	return H.m.ram[a:]
}

func inc4e() { // INC $4E : BNE : INC $4F
	if int(preInc(&H.m.ram[0x4E])) == 0 {
		H.m.ram[0x4F]++
	}
}

func loadSets(m *Mach) int {
	for s := 0; s < 3; s++ {
		n := func() int {
			if m.load != nil {
				return m.load(m.loadCtx, SET_FILE[s], H.set[s][:], 4096)
			}
			return -1
		}()
		if n <= 0 {
			return 0
		}
	}
	copy(H.lc[0xE006-0xE000:], TAB_E006[:146])
	H.lc[0xEE09-0xE000] = 0x01 // as the boot leaves them
	H.lc[0xEE32-0xE000] = 3    // types always allowed
	H.lc[0xEE33-0xE000] = 4
	H.lc[0xEE34-0xE000] = 5
	H.ready = 1
	return 1
}

// ---------------------------------------------------------------------------
// Arithmetic helpers
// ---------------------------------------------------------------------------
// $EF1A: divide the 9-bit value (hi, lo) by 7 -> quotient, remainder.
func huntDiv7(lo uint8, hi uint8, rem *uint8) uint8 {
	a := lo
	base := uint8(0)
	if hi != 0 {
		a = uint8(int(a) - 0xE0)
		base = 0x20
	}
	q := uint8(0)
	for x := 5; x >= 0; x-- {
		c := b2i(int(a) >= int(SEVENS[x]))
		if c != 0 {
			a = uint8(int(a) - int(SEVENS[x]))
		}
		q = uint8(int(q)<<1 | c)
	}
	*rem = a
	cost(144) // measured on the original
	return uint8(int(base) + int(q))
}

// $F5DC: signed x -> byte column and pixel shift (floor division by 7).
func xToCol(lo uint8, hi uint8, col *uint8, shift *uint8) {
	var r uint8
	if int(hi)&0x80 == 0 {
		*col = huntDiv7(lo, hi, &r)
		*shift = r
		return
	}
	y := uint8(^int(lo))
	x := uint8(^int(hi))
	if int(preInc(&y)) == 0 {
		x++
	}
	q := huntDiv7(y, x, &r)
	y = uint8(^int(q))
	a := uint8(int(r) ^ 7)
	if int(a) >= 7 {
		a = 0
		y++
	}
	*shift = a
	*col = y
}

// $EEE1: 8 x 8 -> 16-bit product (lo, hi).
func mul8(a uint8, b uint8) uint16 {
	cost(150)
	return uint16(int(a) * int(b))
}

// ---------------------------------------------------------------------------
// The random generator ($F508-$F5DA): a 48-bit linear congruential
// generator, S = S * (2^27 + 3) + 1, big-endian at $F5CF-$F5D4.
// ---------------------------------------------------------------------------
func rol48(s []uint8) {
	c := 0
	for x := 5; x >= 0; x-- {
		n := int(s[x]) >> 7
		s[x] = uint8(int(s[x])<<1 | c)
		c = n
	}
}

func rngStep() { // $F56E
	s := H.lc[0xF5CF-0xE000:]
	t := H.lc[0xF5D5-0xE000:]
	if H.lc[0xF5DB-0xE000] == 0 {
		for x := 5; x >= 0; x-- {
			s[x] = H.m.ram[0xC9+x]
		}
		s[0] |= 1
		H.lc[0xF5DB-0xE000] = 1
	}
	copy(t, s[:6])
	for y := 0x19; y >= 0; y-- {
		rol48(s) // x 2^26
	}
	c := 0 // $F5AA: + S
	for x := 5; x >= 0; x-- {
		v := int(s[x]) + int(t[x]) + c
		s[x] = uint8(v)
		c = v >> 8
	}
	rol48(s)
	c = 0
	for x := 5; x >= 0; x-- {
		v := int(s[x]) + int(t[x]) + c
		s[x] = uint8(v)
		c = v >> 8
	}
	for x := 5; x >= 0; x-- {
		if preInc(&s[x]) != 0 {
			break // $F5BA: + 1
		}
	}
	cost(2842)
}

// $F50A: a random number 0..n-1 (0 when n is 0), from the generator's top
// two bytes taken low byte first.
func rnd16(n uint16) uint16 {
	if n == 0 {
		cost(30)
		return 0
	}
	rngStep()
	v := uint16(int(H.lc[0xF5CF-0xE000]) | int(H.lc[0xF5D0-0xE000])<<8)
	cost(789) // the 16-bit division
	return uint16(int(v) % int(n))
}

func rnd8(n uint8) uint8 {
	return uint8(rnd16(uint16(n))) // $F508
}

// ---------------------------------------------------------------------------
// Sprite sets and drawing
// ---------------------------------------------------------------------------
// $E537: pick the set for image id V($EEC5) and make it the set's own number.
func selectSet() {
	id := H.lc[0xEEC5-0xE000]
	H.cur = SET_HUNTER
	if int(id) < 0x10 {
		return
	}
	if int(id) < 0x22 {
		H.lc[0xEEC5-0xE000] = uint8(int(id) - 0x0F)
		H.cur = SET_ANIMALS
		return
	}
	H.lc[0xEEC5-0xE000] = uint8(int(id) - 0x21)
	H.cur = SET_SCENERY
}

// $F1FC: image n of the current set -> width (bytes), height, data.
func image(n uint8, w *uint8, h *uint8) []uint8 {
	s := H.set[H.cur][:]
	y := uint8(int(s[1]) + 2*int(n) + 1)
	hi := s[y]
	lo := s[uint8(int(y)-1)]
	rec := s[int(lo)+int(hi)&0x3F<<8:]
	*w = rec[0]
	*h = rec[1]
	cost(136)
	return rec[2:]
}

// $E51C: the pixel width and height of image id a (V($EEC5) left as its
// number within its set).
func huntSize(a uint8, h *uint8) uint8 {
	H.lc[0xEEC5-0xE000] = a
	selectSet()
	var w uint8
	image(H.lc[0xEEC5-0xE000], &w, h)
	return PIXELS[w]
}

// $F07D: mirror an image left to right in place, reversing each byte's seven
// pixels and keeping bit 7 with its byte.
func rev7(a uint8) uint8 { // $F139
	r := uint8(0)
	for i := 0; i < 7; i++ {
		if int(a)&(int(1)<<i) != 0 {
			r |= uint8(int(uint8(int(1) << (6 - i))))
		}
	}
	return uint8(int(r) | int(a)&0x80)
}

func mirror(n uint8) { // $F052 with A = 1
	var w uint8
	var h uint8
	p := image(n, &w, &h)
	half := uint8((int(w) - 1) >> 1)
	for row := 0; row < int(h); row, p = row+1, p[int(w):] {
		y := uint8(int(w) - 1)
		for x := uint8(0); ; x, y = x+1, y-1 {
			a := p[x]
			b := p[y]
			p[x] = rev7(b)
			p[y] = rev7(a)
			if int(x) >= int(half) {
				break
			}
		}
		cost(45 + (int(half)+1)*210)
	}
}

// $E4FB: flip image id y's stored orientation (its flag at $EE9D + id).
func flip(id uint8) {
	H.lc[0xEEC5-0xE000] = id
	H.lc[0xE51B-0xE000] = id
	H.lc[0xEE9D+int(id)-0xE000] ^= 0x80
	selectSet()
	mirror(H.lc[0xEEC5-0xE000])
	H.lc[0xEEC5-0xE000] = H.lc[0xE51B-0xE000]
}

// $F2B1: draw w x h bytes of data at byte column Z($EC), pixel shift Z($ED),
// row Z($EE), through the shift tables at $3A00. Opaque; bit 7 of each source
// byte picks the colour group of the screen byte it lands in.
func blit(data []uint8, w uint8, h uint8) {
	end := uint8(int(H.zp[0xEE&0xFF]) + int(h))
	s := H.zp[0xED&0xFF]
	if s == 0 { // $F260: byte-aligned
		for {
			x := H.zp[0xEE&0xFF]
			if int(x) < 0xC0 {
				row := rowAt(x)
				y := H.zp[0xEC&0xFF]
				for i := uint8(0); int(i) != int(w); i, y = i+1, y+1 {
					if int(y) < 0x28 {
						ram(uint16(int(row) + int(y)))[0] = data[i]
					}
				}
			}
			H.zp[0xEE&0xFF]++
			data = data[int(w):]
			cost(55 + int(w)*23)
			if !(int(H.zp[0xEE&0xFF]) != int(end)) {
				break
			}
		}
		return
	}
	lo := uint16((int(s) - 1 + 0x3A) & 0xFF << 8) // $F63F: table for this shift
	hi := uint16(int(lo) + 0x80)                  // $F64C
	mask := LOWBITS[s]
	edge := uint8(int(mask) | 0x80)
	for {
		x := H.zp[0xEE&0xFF]
		if int(x) < 0xC0 {
			row := rowAt(x)
			y := H.zp[0xEC&0xFF]
			carry := uint8(int(ram(uint16(int(row) + int(y)))[0]) & int(mask)) // $5E
			top := 0
			for i := uint8(0); int(i) != int(w); i, y = i+1, y+1 {
				v := data[i]
				top = int(v) & 0x80
				v &= 0x7F
				if int(y) < 0x28 {
					ram(uint16(int(row) + int(y)))[0] = uint8(int(ram(uint16(int(lo) + int(v)))[0]) | int(carry) | top)
				}
				carry = ram(uint16(int(hi) + int(v)))[0]
			}
			if int(y) < 0x28 { // $F341: the last partial byte
				p := ram(uint16(int(row) + int(y)))
				a := uint8(int(carry) | top)
				p[0] = uint8(int(a)&int(edge) | int(p[0]) & ^int(edge))
			}
			cost(100 + int(w)*50)
		} else {
			cost(35)
		}
		H.zp[0xEE&0xFF]++
		data = data[int(w):]
		if !(int(H.zp[0xEE&0xFF]) != int(end)) {
			break
		}
	}
}

// $EF4C: draw the image described at $EEC5: number, x (16), y (16).
func drawBlock() {
	for y := 1; y <= 4; y++ {
		H.zp[(0xEB+y)&0xFF] = H.lc[0xEEC5+y-0xE000]
	}
	var w uint8
	var h uint8
	cost(250)
	data := image(H.lc[0xEEC5-0xE000], &w, &h)
	var col uint8
	var shift uint8
	xToCol(H.zp[0xEC&0xFF], H.zp[0xED&0xFF], &col, &shift)
	H.zp[0xEC&0xFF] = col
	H.zp[0xED&0xFF] = shift
	blit(data, w, h)
}

// $E45F: the bullet, two pixels by two rows, exclusive-ored.
func bulletXor(xlo uint8, xhi uint8, row uint8) {
	var rem uint8
	col := huntDiv7(xlo, xhi, &rem)
	y := col
	for n := 0; n < 2; n, row = n+1, row+1 {
		if int(row) < 0xC0 {
			H.zp[0x93&0xFF] = uint8(rowAt(row))
			H.zp[0x94&0xFF] = uint8(int(rowAt(row)) >> 8)
			y = col
			if int(y) < 0x28 {
				ram(uint16(int(uint16(int(H.zp[0x93&0xFF])|int(H.zp[0x94&0xFF])<<8)) + int(y)))[0] ^= uint8(int(BULLET_L[rem]))
			}
		}
		y++ // $E494
		if int(y) < 0x28 {
			ram(uint16(int(H.zp[0x93&0xFF]) | int(H.zp[0x94&0xFF])<<8 + int(y)))[0] ^= uint8(int(BULLET_R[rem]))
		}
	}
	cost(150)
}

// $E295: while a shot is in flight, toggle it (off before drawing, on after).
func bulletToggle() {
	if int(H.lc[0xEDF7-0xE000])&0x80 != 0 {
		bulletXor(H.lc[0xEE38-0xE000], H.lc[0xEE39-0xE000], H.lc[0xEE3A-0xE000])
	}
}

// $EDA6: draw the image block at $EEC5 with the shot kept on top.
func draw() {
	inc4e()
	selectSet()
	bulletToggle()
	drawBlock()
	bulletToggle()
}

// $EFF8: clip the box at $86-$8D to the field; 0 when nothing is left.
func s16(lo uint8, hi uint8) int {
	return int(int16(uint16(int(lo) | int(hi)<<8)))
}

func clip() int {
	if int(H.zp[0x8B&0xFF])&0x80 != 0 || int(H.zp[0x8D&0xFF])&0x80 != 0 {
		return 0
	}
	if 0xBF-s16(H.zp[0x88&0xFF], H.zp[0x89&0xFF]) < 0 {
		return 0
	}
	if 0x117-s16(H.zp[0x86&0xFF], H.zp[0x87&0xFF]) < 0 {
		return 0
	}
	if int(H.zp[0x87&0xFF])&0x80 != 0 {
		H.zp[0x86&0xFF] = 0
		H.zp[0x87&0xFF] = 0
	}
	if int(H.zp[0x89&0xFF])&0x80 != 0 {
		H.zp[0x88&0xFF] = 0
	}
	if int(H.zp[0x8A&0xFF])|int(H.zp[0x8B&0xFF])<<8 >= 0x118 {
		H.zp[0x8A&0xFF] = 0x17
		H.zp[0x8B&0xFF] = 0x01
	}
	if int(H.zp[0x8C&0xFF])|int(H.zp[0x8D&0xFF])<<8 >= 0xC0 {
		H.zp[0x8C&0xFF] = 0xBF
	}
	return 1
}

// $EF82: clear the box at $86-$8D to black (pixels outside it in the edge
// bytes are kept).
func erase() {
	cost(120)
	if clip() == 0 {
		return
	}
	var r uint8
	H.zp[0x86&0xFF] = huntDiv7(H.zp[0x86&0xFF], H.zp[0x87&0xFF], &r)
	H.zp[0x87&0xFF] = KEEP_L[r]
	H.zp[0x8A&0xFF] = huntDiv7(H.zp[0x8A&0xFF], H.zp[0x8B&0xFF], &r)
	H.zp[0x8B&0xFF] = KEEP_R[r]
	H.zp[0x89&0xFF] = uint8(int(H.zp[0x8C&0xFF]) - int(H.zp[0x88&0xFF]) + 1)
	for {
		if int(H.zp[0x88&0xFF]) < 0xC0 { // rows past 191 index past the original's tables
			row := rowAt(H.zp[0x88&0xFF])
			y := H.zp[0x86&0xFF]
			p := ram(uint16(int(row) + int(y)))
			a := uint8(int(p[0]) & int(H.zp[0x87&0xFF]))
			if int(y) == int(H.zp[0x8A&0xFF]) {
				p[0] = uint8(int(p[0])&int(H.zp[0x8B&0xFF]) | int(a))
			} else {
				p[0] = a
				for y++; int(y) < int(H.zp[0x8A&0xFF]); y++ {
					ram(uint16(int(row) + int(y)))[0] = 0
				}
				p = ram(uint16(int(row) + int(y)))
				p[0] &= uint8(int(H.zp[0x8B&0xFF]))
			}
		}
		cost(61 + int(uint8(int(H.zp[0x8A&0xFF])-int(H.zp[0x86&0xFF])))*14)
		H.zp[0x88&0xFF]++
		if !(preDec(&H.zp[0x89&0xFF]) != 0) {
			break
		}
	}
}

// $E26D: 1 (carry set) unless the box at $86-$8D lies inside the field.
func outside() int {
	if int(H.zp[0x89&0xFF]) != 0 || int(H.zp[0x8D&0xFF]) != 0 {
		return 1
	}
	if int(H.zp[0x88&0xFF]) >= 0xC0 || int(H.zp[0x8C&0xFF]) >= 0xC0 {
		return 1
	}
	if int(H.zp[0x86&0xFF])|int(H.zp[0x87&0xFF])<<8 >= 0x118 && int(H.zp[0x87&0xFF])&0x80 == 0 {
		return 1
	}
	if int(H.zp[0x87&0xFF])&0x80 != 0 {
		return 1
	}
	return b2i(int(H.zp[0x8A&0xFF])|int(H.zp[0x8B&0xFF])<<8 >= 0x118 || int(H.zp[0x8B&0xFF])&0x80 != 0)
}

// $EDC8: 1 when the box at $93-$9A has left the field entirely.
func gone() int {
	if int(H.zp[0x98&0xFF])&0x80 != 0 {
		return 1
	}
	if int(H.zp[0x9A&0xFF])&0x80 != 0 {
		return 1
	}
	if int(H.zp[0x96&0xFF])&0x80 == 0 && int(H.zp[0x95&0xFF]) >= 0xC0 {
		return 1
	}
	if int(H.zp[0x94&0xFF])&0x80 != 0 {
		return 0
	}
	return b2i(int(H.zp[0x93&0xFF])|int(H.zp[0x94&0xFF])<<8 >= 0x118)
}

// $E4BB: do the boxes at $86-$8D and $93-$9A overlap?
func overlap() int {
	cost(51)
	if s16(H.zp[0x97&0xFF], H.zp[0x98&0xFF]) < s16(H.zp[0x86&0xFF], H.zp[0x87&0xFF]) {
		return 0
	}
	if s16(H.zp[0x99&0xFF], H.zp[0x9A&0xFF]) < s16(H.zp[0x88&0xFF], H.zp[0x89&0xFF]) {
		return 0
	}
	if s16(H.zp[0x8A&0xFF], H.zp[0x8B&0xFF]) < s16(H.zp[0x93&0xFF], H.zp[0x94&0xFF]) {
		return 0
	}
	if s16(H.zp[0x8C&0xFF], H.zp[0x8D&0xFF]) < s16(H.zp[0x95&0xFF], H.zp[0x96&0xFF]) {
		return 0
	}
	return 1
}

// $E740: animal x's box -> $93-$9A.
func animalBox(x uint8) {
	H.zp[0x93&0xFF] = H.lc[0xEE0F+int(x)-0xE000]
	H.zp[0x94&0xFF] = H.lc[0xEE11+int(x)-0xE000]
	H.zp[0x95&0xFF] = H.lc[0xEE13+int(x)-0xE000]
	H.zp[0x96&0xFF] = H.lc[0xEE15+int(x)-0xE000]
	H.zp[0x97&0xFF] = H.lc[0xEE17+int(x)-0xE000]
	H.zp[0x98&0xFF] = H.lc[0xEE19+int(x)-0xE000]
	H.zp[0x99&0xFF] = H.lc[0xEE1B+int(x)-0xE000]
	H.zp[0x9A&0xFF] = H.lc[0xEE1D+int(x)-0xE000]
}

// $E3AF: the box at $86-$8D against scenery, live animals and carcasses.
// Returns 1 on a hit with *x = $81 (scenery), the animal, or $82 (carcass);
// on a miss *x is whatever the loops left, as in the original.
func hitsOthers(x *uint8) int {
	H.lc[0xE45E-0xE000] = 0
	H.zp[0x96&0xFF] = 0
	H.zp[0x9A&0xFF] = 0
	for ; int(H.lc[0xE45E-0xE000]) < int(H.lc[0xEDF9-0xE000]); H.lc[0xE45E-0xE000]++ { // scenery
		*x = H.lc[0xE45E-0xE000]
		H.zp[0x93&0xFF] = H.lc[0xEE6E+int(*x)-0xE000]
		H.zp[0x94&0xFF] = H.lc[0xEE76+int(*x)-0xE000]
		H.zp[0x95&0xFF] = H.lc[0xEE7E+int(*x)-0xE000]
		H.zp[0x97&0xFF] = H.lc[0xEE86+int(*x)-0xE000]
		H.zp[0x98&0xFF] = H.lc[0xEE8E+int(*x)-0xE000]
		H.zp[0x99&0xFF] = H.lc[0xEE96+int(*x)-0xE000]
		if overlap() != 0 {
			*x = 0x81
			return 1
		}
	}
	H.lc[0xE45E-0xE000] = 0
	for ; int(H.lc[0xE45E-0xE000]) < 2; H.lc[0xE45E-0xE000]++ { // live animals
		*x = H.lc[0xE45E-0xE000]
		if int(H.lc[0xEE0D+int(*x)-0xE000])&0x80 != 0 {
			continue
		}
		animalBox(*x)
		if overlap() != 0 {
			*x = H.lc[0xE45E-0xE000]
			return 1
		}
	}
	H.lc[0xE45E-0xE000] = 0
	if H.lc[0xEDFA-0xE000] == 0 {
		return 0
	}
	for ; int(H.lc[0xE45E-0xE000]) < int(H.lc[0xEDFA-0xE000]); H.lc[0xE45E-0xE000]++ { // carcasses
		*x = H.lc[0xE45E-0xE000]
		H.zp[0x93&0xFF] = H.lc[0xEE3D+int(*x)-0xE000]
		H.zp[0x94&0xFF] = H.lc[0xEE43+int(*x)-0xE000]
		H.zp[0x95&0xFF] = H.lc[0xEE49+int(*x)-0xE000]
		H.zp[0x96&0xFF] = H.lc[0xEE4F+int(*x)-0xE000]
		H.zp[0x97&0xFF] = H.lc[0xEE55+int(*x)-0xE000]
		H.zp[0x98&0xFF] = H.lc[0xEE5B+int(*x)-0xE000]
		H.zp[0x99&0xFF] = H.lc[0xEE61+int(*x)-0xE000]
		H.zp[0x9A&0xFF] = H.lc[0xEE67+int(*x)-0xE000]
		if overlap() != 0 {
			*x = 0x82
			return 1
		}
	}
	return 0
}

// $E39D: the box at $86-$8D against the hunter, then everything else.
func hits(x *uint8) int {
	for i := 7; i >= 0; i-- {
		H.zp[(0x93+i)&0xFF] = H.lc[0xEDFD+i-0xE000]
	}
	*x = 0xFF
	if overlap() != 0 {
		*x = 0x80
		return 1
	}
	return hitsOthers(x)
}

// $E382: as $E39D, with animal x itself left out.
func hitsBut(x uint8, who *uint8) int {
	H.lc[0xE39C-0xE000] = x
	H.lc[0xEE0D+int(x)-0xE000] |= 0x80
	c := hits(who)
	H.lc[0xEE0D+int(H.lc[0xE39C-0xE000])-0xE000] &= 0x7F
	return c
}

// $ED26: a sprite moved from the old box ($EC-$EF, $FA-$FD) to the new one
// ($93-$9A) by (dx, dy) = ($3C, $3E): clear the strips it uncovered.
func eraseTrail() {
	H.zp[0xFE&0xFF] = H.zp[0x93&0xFF]
	H.zp[0xFF&0xFF] = H.zp[0x94&0xFF]
	bulletToggle()
	H.zp[0x93&0xFF] = H.zp[0xFE&0xFF]
	H.zp[0x94&0xFF] = H.zp[0xFF&0xFF]
	for H.lc[0xEDA5-0xE000] = 2; ; {
		for x := 3; x >= 0; x-- {
			H.zp[(0x86+x)&0xFF] = H.zp[(0xEC+x)&0xFF]
		}
		for x := 3; x >= 0; x-- {
			H.zp[(0x8A+x)&0xFF] = H.zp[(0xFA+x)&0xFF]
		}
		x := H.lc[0xEDA5-0xE000]
		d := H.zp[(0x3C+int(x))&0xFF]
		if d != 0 {
			if int(d)&0x80 == 0 {
				H.zp[(0x8A+int(x))&0xFF] = H.zp[(0x93+int(x))&0xFF]
				H.zp[(0x8B+int(x))&0xFF] = H.zp[(0x94+int(x))&0xFF]
			} else {
				H.zp[(0x86+int(x))&0xFF] = H.zp[(0x97+int(x))&0xFF]
				H.zp[(0x87+int(x))&0xFF] = H.zp[(0x98+int(x))&0xFF]
			}
			// $ED6C: nothing below the field; the bottom clamped to row 191
			if 0xBF-s16(H.zp[0x88&0xFF], H.zp[0x89&0xFF]) >= 0 {
				if s16(H.zp[0x8C&0xFF], H.zp[0x8D&0xFF])-0xBF >= 0 {
					H.zp[0x8C&0xFF] = 0xBF
				}
				erase()
			}
		}
		H.lc[0xEDA5-0xE000] -= 2
		if int(H.lc[0xEDA5-0xE000]) != 0 {
			break
		}
	}
	bulletToggle()
	H.zp[0x93&0xFF] = H.zp[0xFE&0xFF]
	H.zp[0x94&0xFF] = H.zp[0xFF&0xFF]
}

// ---------------------------------------------------------------------------
// The hunter
// ---------------------------------------------------------------------------
// $EB31: draw the hunter in his pose for the current direction and step.
func drawHunter() {
	pose := H.lc[0xE03E+int(H.lc[0xEE05-0xE000])-0xE000]
	id := uint8(int(pose)&0x7F + int(H.lc[0xE046+int(H.lc[0xEE0C-0xE000])-0xE000]))
	H.lc[0xEEC5-0xE000] = id
	if (int(pose)^int(H.lc[0xEE9D+int(id)-0xE000]))&0x80 != 0 {
		flip(id)
	}
	for x := 3; x >= 0; x-- {
		H.lc[0xEEC6+x-0xE000] = H.lc[0xEDFD+x-0xE000]
	}
	draw()
}

// $EC0E: stop walking.
func stopWalking() {
	H.lc[0xEE0C-0xE000] = 0
	H.lc[0xEE08-0xE000] = 0
	H.lc[0xEE09-0xE000] = 8
	H.lc[0xEE0B-0xE000] = 8
	drawHunter()
}

// $EB7C: every EE09 ticks, a step if he is walking.
func walk() {
	H.lc[0xEE0B-0xE000] = H.lc[0xEE09-0xE000]
	if int(H.lc[0xEE08-0xE000])&0x80 == 0 {
		stopWalking()
		return
	}
	H.lc[0xEE0C-0xE000] = uint8((int(H.lc[0xEE0C-0xE000]) + 1) & 3)
	d := H.lc[0xEE05-0xE000]
	for x := 4; ; x -= 4 { // $EB99: x1 and x2
		v := int(H.lc[0xEDFD+x-0xE000]) + int(H.lc[0xE006+int(d)-0xE000])
		H.zp[(0x86+x)&0xFF] = uint8(v)
		H.zp[(0x87+x)&0xFF] = uint8(int(H.lc[0xEDFE+x-0xE000]) + int(H.lc[0xE00E+int(d)-0xE000]) + v>>8)
		if x == 0 {
			break
		}
	}
	for x := 4; ; x -= 4 { // $EBB5: y1 and y2
		v := int(H.lc[0xEDFF+x-0xE000]) + int(H.lc[0xE016+int(d)-0xE000])
		H.zp[(0x88+x)&0xFF] = uint8(v)
		H.zp[(0x89+x)&0xFF] = uint8(int(H.lc[0xEE00+x-0xE000]) + int(H.lc[0xE01E+int(d)-0xE000]) + v>>8)
		if x == 0 {
			break
		}
	}
	var who uint8
	if outside() != 0 || hitsOthers(&who) != 0 {
		stopWalking()
		return
	}
	for x := 3; x >= 0; x-- { // $EBD8
		H.zp[(0xEC+x)&0xFF] = H.lc[0xEDFD+x-0xE000]
		H.zp[(0x93+x)&0xFF] = H.zp[(0x86+x)&0xFF]
		H.lc[0xEDFD+x-0xE000] = H.zp[(0x86+x)&0xFF]
	}
	for x := 3; x >= 0; x-- {
		H.zp[(0xFA+x)&0xFF] = H.lc[0xEE01+x-0xE000]
		H.zp[(0x97+x)&0xFF] = H.zp[(0x8A+x)&0xFF]
		H.lc[0xEE01+x-0xE000] = H.zp[(0x8A+x)&0xFF]
	}
	H.zp[0x3C&0xFF] = H.lc[0xE006+int(d)-0xE000]
	H.zp[0x3E&0xFF] = H.lc[0xE016+int(d)-0xE000]
	eraseTrail()
	drawHunter()
}

// $E6F3: fire.
func huntFire() {
	b := uint16(int(H.lc[0xEDF1-0xE000]) | int(H.lc[0xEDF2-0xE000])<<8)
	b--
	H.lc[0xEDF1-0xE000] = uint8(b)
	H.lc[0xEDF2-0xE000] = uint8(int(b) >> 8)
	d := H.lc[0xEE05-0xE000]
	H.lc[0xEE3C-0xE000] = d
	H.lc[0xEDF7-0xE000] = uint8(0x80 | int(H.lc[0xEDF7-0xE000])>>1)
	v := int(H.lc[0xEDFD-0xE000]) + int(H.lc[0xE026+int(d)-0xE000])
	H.lc[0xEE38-0xE000] = uint8(v)
	H.lc[0xEE39-0xE000] = uint8(int(H.lc[0xEDFE-0xE000]) + int(H.lc[0xE02E+int(d)-0xE000]) + v>>8)
	v = int(H.lc[0xEDFF-0xE000]) + int(H.lc[0xE036+int(d)-0xE000])
	H.lc[0xEE3A-0xE000] = uint8(v)
	H.lc[0xEE3B-0xE000] = uint8(int(H.lc[0xEE00-0xE000]) + v>>8)
	for x := 0; x < 2; x++ { // $E72F: startled (unused)
		if int(H.lc[0xEE0D+x-0xE000])&0x80 == 0 {
			H.lc[0xEE2F+x-0xE000] = uint8(0x80 | int(H.lc[0xEE2F+x-0xE000])>>1)
		}
	}
	bulletToggle()
}

// $EC21: the keyboard, every third tick. Returns -1 on Esc Esc.
func keys() int {
	for {
		cost(30)
		k := machKeyPeek(H.m)
		if k&0x80 == 0 {
			return 0
		}
		machKeyClear(H.m)
		a := uint8(k & 0x7F)
		if int(a) >= 0x61 && int(a) < 0x7B {
			a -= 0x20
		}
		if int(a) == 0x1B { // $EC35: Esc, twice running
			H.lc[0xEDF8-0xE000] = uint8(0x80 | int(H.lc[0xEDF8-0xE000])>>1)
			if int(H.lc[0xEDF8-0xE000])&0x40 != 0 {
				return -1
			}
			return 0
		}
		H.lc[0xEDF8-0xE000] >>= 1 // $EC68
		if int(a) == ' ' {
			if int(H.lc[0xEDF7-0xE000])&0x80 != 0 {
				return 0
			}
			if int(H.lc[0xEDF1-0xE000])|int(H.lc[0xEDF2-0xE000]) == 0 {
				return 0
			}
			huntFire()
			return 0
		}
		if int(a) == 0x0D { // Return: walk / stop
			H.lc[0xEE08-0xE000] ^= 0x80
			if int(H.lc[0xEE08-0xE000])&0x80 != 0 {
				return 0
			}
			H.lc[0xEE0C-0xE000] = 0
			H.lc[0xEE09-0xE000] = 8
			return 0
		}
		if int(a) == 0x08 || int(a) == 0x0B {
			H.lc[0xEE06-0xE000] = 1 // left, up
			H.lc[0xEE07-0xE000] = 1
			return 0
		}
		if int(a) == 0x15 || int(a) == 0x0A {
			H.lc[0xEE06-0xE000] = 1 // right, down
			H.lc[0xEE07-0xE000] = 0xFF
			return 0
		}
		if int(a) == 0x10 { // Ctrl-P: pause for a key
			for { // $ECC0
				if machKeyPeek(H.m)&0x80 != 0 {
					break
				}
				cost(20)
				pace()
				if H.m.idle == nil {
					return 0 // nothing will ever come
				}
			}
			continue
		}
		x := 7
		for ; x >= 0; x-- {
			if int(EXPERT[x]) == int(a) {
				break
			}
		}
		if x < 0 {
			return 0
		}
		diff := int(uint8(x - int(H.lc[0xEE05-0xE000]))) // $ECD3
		if diff == 0 {
			H.lc[0xEE06-0xE000] = 0
			H.lc[0xEE07-0xE000] = 0
			if int(H.lc[0xEE08-0xE000])&0x80 != 0 { // faster, down to 4 ticks a step
				H.lc[0xEE09-0xE000] -= 2
				if !(4 < int(H.lc[0xEE09-0xE000])) {
					H.lc[0xEE09-0xE000] = 4
				}
			}
			return 0
		}
		dir := uint8(1)
		if diff&0x80 != 0 {
			diff = int(uint8(-diff))
			dir = 0xFF
		}
		H.lc[0xEE06-0xE000] = uint8(diff)
		H.lc[0xEE07-0xE000] = dir
		if diff >= 5 {
			H.lc[0xEE06-0xE000] = uint8(8 - diff)
			H.lc[0xEE07-0xE000] = uint8(-int(dir))
		}
		return 0
	}
}

// $EB5C
func aim() int {
	if keys() < 0 {
		return -1
	}
	if H.lc[0xEE06-0xE000] != 0 {
		H.lc[0xEE05-0xE000] = uint8((int(H.lc[0xEE05-0xE000]) + int(H.lc[0xEE07-0xE000])) & 7)
		drawHunter()
		H.lc[0xEE06-0xE000]--
	}
	H.lc[0xEE0A-0xE000] = 3
	return 0
}

// ---------------------------------------------------------------------------
// Animals
// ---------------------------------------------------------------------------
// $E769: draw animal x in its current frame, facing its way.
func drawAnimal(x uint8) {
	id := uint8(int(H.lc[0xEE0D+int(x)-0xE000])*3 + 0x10 + int(H.lc[0xEE29+int(x)-0xE000]))
	H.lc[0xEEC5-0xE000] = id
	H.lc[0xEEC6-0xE000] = H.lc[0xEE0F+int(x)-0xE000]
	H.lc[0xEEC7-0xE000] = H.lc[0xEE11+int(x)-0xE000]
	H.lc[0xEEC8-0xE000] = H.lc[0xEE13+int(x)-0xE000]
	H.lc[0xEEC9-0xE000] = H.lc[0xEE15+int(x)-0xE000]
	if (int(H.lc[0xEE9D+int(id)-0xE000])^int(H.lc[0xEE2B+int(x)-0xE000]))&0x80 != 0 {
		flip(id)
	}
	draw()
}

// $E859: a new vertical drift, -2..2.
func newDy(x uint8) {
	d := int(rnd8(5)) - 2
	H.lc[0xEE23+int(x)-0xE000] = uint8(d)
	H.lc[0xEE25+int(x)-0xE000] = uint8(iif(d < 0, 0xFF, 0))
}

// $E150: an empty slot's timer ran out: maybe a new animal.
func spawn(x uint8) {
	H.lc[0xE26C-0xE000] = x
	if int(H.lc[0xEDFA-0xE000]) < 4 {
		r := rnd16(1000)
		// $E163: the high bytes' compare always leaves carry set, so only
		// the low byte is tested against the threshold
		c := b2i(int(r)>>8 >= int(H.lc[0xEDFC-0xE000]))
		lo := int(r)&0xFF - int(H.lc[0xEDFB-0xE000]) - b2i(c == 0)
		if lo < 0 {
			goto appear
		}
	}
	H.lc[0xEE2D+int(H.lc[0xE26C-0xE000])-0xE000] = uint8(int(rnd8(7)) | 1) // $E16C
	return
appear:
	type_ := H.lc[0xEE32+int(rnd8(H.lc[0xEE31-0xE000]))-0xE000] // $E17A
	x = H.lc[0xE26C-0xE000]
	H.lc[0xEE0D+int(x)-0xE000] = type_
	rec := uint16(0xE068 + 8*int(type_))
	H.lc[0xEE27+int(x)-0xE000] = H.lc[int(rec)-0xE000]
	H.lc[0xEE27+int(x)-0xE000] = uint8(int(H.lc[int(rec)-0xE000]) + int(rnd8(uint8(int(H.lc[int(rec)+1-0xE000])+1))))
	for { // $E1BD: side, drift, row
		r := rnd8(100)
		x = H.lc[0xE26C-0xE000]
		if int(r)&1 != 0 { // from the left
			w := uint8(-int(H.lc[int(rec)+6-0xE000]))
			H.lc[0xEE0F+int(x)-0xE000] = w
			H.zp[0x86&0xFF] = w
			H.lc[0xEE11+int(x)-0xE000] = 0xFF
			H.zp[0x87&0xFF] = 0xFF
			H.lc[0xEE1F+int(x)-0xE000] = 4
			H.lc[0xEE21+int(x)-0xE000] = 0
			H.lc[0xEE2B+int(x)-0xE000] = 0
		} else {
			// from the right
			H.lc[0xEE0F+int(x)-0xE000] = 0x18
			H.zp[0x86&0xFF] = 0x18
			H.lc[0xEE11+int(x)-0xE000] = 0x01
			H.zp[0x87&0xFF] = 0x01
			H.lc[0xEE1F+int(x)-0xE000] = 0xFC
			H.lc[0xEE21+int(x)-0xE000] = 0xFF
			H.lc[0xEE2B+int(x)-0xE000] = 0x80
		}
		v := int(H.lc[int(rec)+6-0xE000]) - 1 + int(H.lc[0xEE0F+int(x)-0xE000]) // $E20A
		H.lc[0xEE17+int(x)-0xE000] = uint8(v)
		H.zp[0x8A&0xFF] = uint8(v)
		H.lc[0xEE19+int(x)-0xE000] = uint8(int(H.lc[0xEE11+int(x)-0xE000]) + v>>8)
		H.zp[0x8B&0xFF] = H.lc[0xEE19+int(x)-0xE000]
		newDy(x)
		// $E239: LDA #$C0 : INY : SBC ($EC),Y meant the height (byte 7), but Y
		// is 0 after a drift of 0 or more and $FF after a negative one, so the
		// row range subtracts the pace range (byte 1) or the pace base (byte 0).
		yi := uint8(iif(int(H.lc[0xEE25+int(x)-0xE000]) == 0xFF, 0, 1))
		y := rnd8(uint8(0xC0 - int(H.lc[int(rec)+int(yi)-0xE000])))
		x = H.lc[0xE26C-0xE000]
		H.lc[0xEE13+int(x)-0xE000] = y
		H.zp[0x88&0xFF] = y
		v = int(y) - 1 + int(H.lc[int(rec)+7-0xE000])
		H.lc[0xEE1B+int(x)-0xE000] = uint8(v)
		H.zp[0x8C&0xFF] = uint8(v)
		H.lc[0xEE15+int(x)-0xE000] = 0
		H.lc[0xEE1D+int(x)-0xE000] = 0
		H.zp[0x89&0xFF] = 0
		H.zp[0x8D&0xFF] = 0
		var who uint8
		if hitsBut(x, &who) == 0 {
			return
		}
	}
}

// $E7A0: an animal's timer ran out: it takes a step.
func move(x uint8) {
	H.lc[0xE9B6-0xE000] = x
	H.lc[0xEE2D+int(x)-0xE000] = H.lc[0xEE27+int(x)-0xE000]
	H.lc[0xE9B7-0xE000] = 3
	H.lc[0xE9B8-0xE000] = H.lc[0xEE1F+int(x)-0xE000]
	H.lc[0xE9B9-0xE000] = H.lc[0xEE21+int(x)-0xE000]
	if int(preInc(&H.lc[0xEE29+int(x)-0xE000])) == 3 {
		H.lc[0xEE29+int(x)-0xE000] = 0
	}
	for {
		x = H.lc[0xE9B6-0xE000] // $E7CC: the new box
		var v int
		v = int(H.lc[0xEE0F+int(x)-0xE000]) + int(H.lc[0xEE1F+int(x)-0xE000])
		H.zp[0x86&0xFF] = uint8(v)
		H.zp[0x87&0xFF] = uint8(int(H.lc[0xEE11+int(x)-0xE000]) + int(H.lc[0xEE21+int(x)-0xE000]) + v>>8)
		v = int(H.lc[0xEE13+int(x)-0xE000]) + int(H.lc[0xEE23+int(x)-0xE000])
		H.zp[0x88&0xFF] = uint8(v)
		H.zp[0x89&0xFF] = uint8(int(H.lc[0xEE15+int(x)-0xE000]) + int(H.lc[0xEE25+int(x)-0xE000]) + v>>8)
		v = int(H.lc[0xEE17+int(x)-0xE000]) + int(H.lc[0xEE1F+int(x)-0xE000])
		H.zp[0x8A&0xFF] = uint8(v)
		H.zp[0x8B&0xFF] = uint8(int(H.lc[0xEE19+int(x)-0xE000]) + int(H.lc[0xEE21+int(x)-0xE000]) + v>>8)
		v = int(H.lc[0xEE1B+int(x)-0xE000]) + int(H.lc[0xEE23+int(x)-0xE000])
		H.zp[0x8C&0xFF] = uint8(v)
		H.zp[0x8D&0xFF] = uint8(int(H.lc[0xEE1D+int(x)-0xE000]) + int(H.lc[0xEE25+int(x)-0xE000]) + v>>8)
		var who uint8
		if hitsBut(x, &who) == 0 {
			break
		}
		if int(preDec(&H.lc[0xE9B7-0xE000])) == 0 { // $E81D: third try, turn back
			x = H.lc[0xE9B6-0xE000]
			H.lc[0xEE2B+int(x)-0xE000] ^= 0x80
			H.lc[0xEE1F+int(x)-0xE000] = uint8(^int(H.lc[0xE9B8-0xE000]) + 1) // the carry is lost
			H.lc[0xEE21+int(x)-0xE000] = uint8(^int(H.lc[0xE9B9-0xE000]))
			H.lc[0xEE2B+int(x)-0xE000] = H.lc[0xEE21+int(x)-0xE000]
			if int(H.lc[0xEE21+int(x)-0xE000])|int(H.lc[0xEE1F+int(x)-0xE000]) == 0 {
				if int(H.lc[0xEE2B+int(x)-0xE000])&0x80 != 0 {
					H.lc[0xEE1F+int(x)-0xE000] = 0xFC
					H.lc[0xEE21+int(x)-0xE000] = 0xFF
				} else {
					H.lc[0xEE1F+int(x)-0xE000] = 4
				}
			}
			newDy(H.lc[0xE9B6-0xE000])
			drawAnimal(H.lc[0xE9B6-0xE000])
			return
		}
		// $E873: steer by the smaller overlap with the obstacle ($93-$9A)
		var a uint8
		a = uint8(int(H.zp[0x93&0xFF]) - int(H.zp[0x8A&0xFF]))
		H.zp[0x93&0xFF] = a
		H.zp[0x94&0xFF] = uint8(func() int {
			if int(a)&0x80 != 0 {
				return int(uint8(-int(a)))
			}
			return int(a)
		}())
		a = uint8(int(H.zp[0x95&0xFF]) - int(H.zp[0x8C&0xFF]))
		H.zp[0x95&0xFF] = a
		H.zp[0x96&0xFF] = uint8(func() int {
			if int(a)&0x80 != 0 {
				return int(uint8(-int(a)))
			}
			return int(a)
		}())
		a = uint8(int(H.zp[0x97&0xFF]) - int(H.zp[0x86&0xFF]))
		H.zp[0x97&0xFF] = a
		H.zp[0x98&0xFF] = uint8(func() int {
			if int(a)&0x80 != 0 {
				return int(uint8(-int(a)))
			}
			return int(a)
		}())
		a = uint8(int(H.zp[0x99&0xFF]) - int(H.zp[0x88&0xFF]))
		H.zp[0x99&0xFF] = a
		H.zp[0x9A&0xFF] = uint8(func() int {
			if int(a)&0x80 != 0 {
				return int(uint8(-int(a)))
			}
			return int(a)
		}())
		if int(H.zp[0x94&0xFF]) >= int(H.zp[0x98&0xFF]) {
			H.zp[0x93&0xFF] = H.zp[0x97&0xFF]
		}
		if int(H.zp[0x96&0xFF]) >= int(H.zp[0x9A&0xFF]) {
			H.zp[0x95&0xFF] = H.zp[0x99&0xFF]
		}
		x = H.lc[0xE9B6-0xE000]
		ext := uint8(iif(int(H.zp[0x93&0xFF])&0x80 != 0, 0xFF, 0)) // $E8C7: dx
		sum := int(H.zp[0x93&0xFF]) + int(H.lc[0xEE1F+int(x)-0xE000])
		if (int(uint8(sum))^int(H.lc[0xEE1F+int(x)-0xE000]))&0x80 != 0 {
			H.lc[0xEE2B+int(x)-0xE000] ^= 0x80
		}
		H.lc[0xEE1F+int(x)-0xE000] = uint8(sum)
		H.lc[0xEE21+int(x)-0xE000] = uint8(int(ext) + int(H.lc[0xEE21+int(x)-0xE000]) + sum>>8)
		d := H.lc[0xEE1F+int(x)-0xE000]
		if int(d)&0x80 == 0 {
			if int(d) >= 5 {
				H.lc[0xEE1F+int(x)-0xE000] = 4
			}
		} else if !(0xFC < int(d)) {
			H.lc[0xEE1F+int(x)-0xE000] = 0xFC
		}
		ext = uint8(iif(int(H.zp[0x95&0xFF])&0x80 != 0, 0xFF, 0)) // $E908: dy
		sum = int(H.zp[0x95&0xFF]) + int(H.lc[0xEE23+int(x)-0xE000])
		H.lc[0xEE23+int(x)-0xE000] = uint8(sum)
		H.lc[0xEE25+int(x)-0xE000] = uint8(int(ext) + int(H.lc[0xEE25+int(x)-0xE000]) + sum>>8)
		if int(H.lc[0xEE25+int(x)-0xE000])&0x80 == 0 {
			if int(H.lc[0xEE23+int(x)-0xE000]) >= 8 {
				H.lc[0xEE23+int(x)-0xE000] = 7
			}
		} else if !(0xF9 >= int(H.lc[0xEE23+int(x)-0xE000])) {
			H.lc[0xEE23+int(x)-0xE000] = 0xF9 // inverted, as shipped
		}
	}
	// $E93A: commit the move
	for i := 7; i >= 0; i-- {
		H.zp[(0x93+i)&0xFF] = H.zp[(0x86+i)&0xFF]
	}
	x2 := H.lc[0xE9B6-0xE000]
	H.zp[0xEC&0xFF] = H.lc[0xEE0F+int(x2)-0xE000]
	H.zp[0xED&0xFF] = H.lc[0xEE11+int(x2)-0xE000]
	H.zp[0xEE&0xFF] = H.lc[0xEE13+int(x2)-0xE000]
	H.zp[0xEF&0xFF] = H.lc[0xEE15+int(x2)-0xE000]
	H.zp[0xFA&0xFF] = H.lc[0xEE17+int(x2)-0xE000]
	H.zp[0xFB&0xFF] = H.lc[0xEE19+int(x2)-0xE000]
	H.zp[0xFC&0xFF] = H.lc[0xEE1B+int(x2)-0xE000]
	H.zp[0xFD&0xFF] = H.lc[0xEE1D+int(x2)-0xE000]
	H.zp[0x3C&0xFF] = H.lc[0xEE1F+int(x2)-0xE000]
	H.zp[0x3E&0xFF] = H.lc[0xEE23+int(x2)-0xE000]
	eraseTrail()
	if gone() != 0 { // left the field
		H.lc[0xEE0D+int(H.lc[0xE9B6-0xE000])-0xE000] = uint8(0x80 | int(H.lc[0xEE0D+int(H.lc[0xE9B6-0xE000])-0xE000])>>1)
		return
	}
	x2 = H.lc[0xE9B6-0xE000]
	H.lc[0xEE0F+int(x2)-0xE000] = H.zp[0x93&0xFF]
	H.lc[0xEE11+int(x2)-0xE000] = H.zp[0x94&0xFF]
	H.lc[0xEE13+int(x2)-0xE000] = H.zp[0x95&0xFF]
	H.lc[0xEE15+int(x2)-0xE000] = H.zp[0x96&0xFF]
	H.lc[0xEE17+int(x2)-0xE000] = H.zp[0x97&0xFF]
	H.lc[0xEE19+int(x2)-0xE000] = H.zp[0x98&0xFF]
	H.lc[0xEE1B+int(x2)-0xE000] = H.zp[0x99&0xFF]
	H.lc[0xEE1D+int(x2)-0xE000] = H.zp[0x9A&0xFF]
	drawAnimal(x2)
}

// $EA73: animal x is shot: a carcass, and its meat.
func kill(x uint8) {
	H.lc[0xEB30-0xE000] = x
	y := H.lc[0xEDFA-0xE000]
	H.lc[0xEE3D+int(y)-0xE000] = H.lc[0xEE0F+int(x)-0xE000]
	H.lc[0xEEC6-0xE000] = H.lc[0xEE0F+int(x)-0xE000]
	H.lc[0xEE43+int(y)-0xE000] = H.lc[0xEE11+int(x)-0xE000]
	H.lc[0xEEC7-0xE000] = H.lc[0xEE11+int(x)-0xE000]
	H.lc[0xEE49+int(y)-0xE000] = H.lc[0xEE13+int(x)-0xE000]
	H.lc[0xEEC8-0xE000] = H.lc[0xEE13+int(x)-0xE000]
	H.lc[0xEE4F+int(y)-0xE000] = H.lc[0xEE15+int(x)-0xE000]
	H.lc[0xEEC9-0xE000] = H.lc[0xEE15+int(x)-0xE000]
	H.lc[0xEE55+int(y)-0xE000] = H.lc[0xEE17+int(x)-0xE000]
	H.lc[0xEE5B+int(y)-0xE000] = H.lc[0xEE19+int(x)-0xE000]
	H.lc[0xEE61+int(y)-0xE000] = H.lc[0xEE1B+int(x)-0xE000]
	H.lc[0xEE67+int(y)-0xE000] = H.lc[0xEE1D+int(x)-0xE000]
	type_ := H.lc[0xEE0D+int(x)-0xE000]
	rec := uint16(0xE068 + 8*int(type_))
	if int(type_) < 6 { // a shot that met no box picks an empty slot; see REQ-192f
		range_ := uint16(int(H.lc[int(rec)+4-0xE000]) | int(H.lc[int(rec)+5-0xE000])<<8 + 1)
		lb := uint16(int(rnd16(range_)) + (int(H.lc[int(rec)+2-0xE000]) | int(H.lc[int(rec)+3-0xE000])<<8))
		tot := uint16(int(H.lc[0xEDF5-0xE000]) | int(H.lc[0xEDF6-0xE000])<<8 + int(lb))
		H.lc[0xEDF5-0xE000] = uint8(tot)
		H.lc[0xEDF6-0xE000] = uint8(int(tot) >> 8)
	}
	x = H.lc[0xEB30-0xE000]
	if int(y) < 6 {
		H.deadType[y] = H.lc[0xEE0D+int(x)-0xE000]
		H.deadFlip[y] = uint8(int(H.lc[0xEE2B+int(x)-0xE000]) & 0x80)
	}
	id := uint8(int(H.lc[0xEE0D+int(x)-0xE000]) + 0x22)
	H.lc[0xEEC5-0xE000] = id
	if (int(H.lc[0xEE9D+int(id)-0xE000])^int(H.lc[0xEE2B+int(x)-0xE000]))&0x80 != 0 {
		flip(id)
	}
	draw()
	H.lc[0xEE2D+int(H.lc[0xEB30-0xE000])-0xE000] = uint8(int(rnd8(4)) | 1)
	x = H.lc[0xEB30-0xE000]
	H.lc[0xEE0D+int(x)-0xE000] = uint8(0x80 | int(H.lc[0xEE0D+int(x)-0xE000])>>1)
	H.lc[0xEDFA-0xE000]++
}

// ---------------------------------------------------------------------------
// The shot
// ---------------------------------------------------------------------------
// $F605: the two pixels at (x, y) and (x+1, y): 0 when both are dark.
func pixels(xlo uint8, xhi uint8, y uint8) uint8 {
	row := rowAt(y)
	H.zp[0x93&0xFF] = uint8(row)
	H.zp[0x94&0xFF] = uint8(int(row) >> 8)
	H.zp[0x95&0xFF] = xlo
	H.zp[0x96&0xFF] = xhi
	var rem uint8
	col := huntDiv7(xlo, xhi, &rem)
	a := ram(uint16(int(row) + int(col)))[0]
	if int(rem) == 6 {
		// pixel 6, and pixel 0 of the next byte
		a = uint8(int(a)>>6&1 | int(ram(uint16(int(row) + int(uint8(int(col)+1))))[0])&1<<1)
	} else {
		a >>= int(rem)
	}
	cost(80)
	return COLOUR[int(a)&3]
}

// $E9BA: every tick while a shot is in flight.
func shot() {
	bulletToggle()
	a := pixels(H.lc[0xEE38-0xE000], H.lc[0xEE39-0xE000], H.lc[0xEE3A-0xE000])
	a |= uint8(int(pixels(H.lc[0xEE38-0xE000], H.lc[0xEE39-0xE000], uint8(int(H.lc[0xEE3A-0xE000])+1))))
	H.lc[0xEA72-0xE000] = a
	if a == 0 { // move on, twice a step
		d := H.lc[0xEE3C-0xE000]
		v := int(uint8(int(H.lc[0xE006+int(d)-0xE000])<<1)) + int(H.lc[0xEE38-0xE000])
		H.lc[0xEE38-0xE000] = uint8(v)
		H.zp[0x86&0xFF] = uint8(v)
		H.lc[0xEE39-0xE000] = uint8(int(H.lc[0xEE39-0xE000]) + int(H.lc[0xE00E+int(d)-0xE000]) + v>>8)
		H.zp[0x87&0xFF] = H.lc[0xEE39-0xE000]
		v = int(uint8(int(H.lc[0xE016+int(d)-0xE000])<<1)) + int(H.lc[0xEE3A-0xE000])
		H.lc[0xEE3A-0xE000] = uint8(v)
		H.zp[0x88&0xFF] = uint8(v)
		H.lc[0xEE3B-0xE000] = uint8(int(H.lc[0xEE3B-0xE000]) + int(H.lc[0xE01E+int(d)-0xE000]) + v>>8)
		H.zp[0x89&0xFF] = H.lc[0xEE3B-0xE000]
		xl := uint8(int(H.zp[0x86&0xFF]) + 1)
		xh := uint8(int(H.zp[0x87&0xFF]) + b2i(int(xl) == 0))
		H.zp[0x8A&0xFF] = xl
		H.zp[0x8B&0xFF] = xh
		H.zp[0x8C&0xFF] = uint8(int(H.zp[0x88&0xFF]) + 1)
		H.zp[0x8D&0xFF] = H.zp[0x89&0xFF]
		if outside() != 0 {
			H.lc[0xEDF7-0xE000] >>= 1 // off the field
			return
		}
		H.lc[0xEE38-0xE000] = H.zp[0x86&0xFF]
		H.lc[0xEE39-0xE000] = H.zp[0x87&0xFF]
		H.lc[0xEE3A-0xE000] = H.zp[0x88&0xFF]
		bulletXor(H.zp[0x86&0xFF], H.zp[0x87&0xFF], H.zp[0x88&0xFF])
		return
	}
	H.lc[0xEDF7-0xE000] >>= 1 // $EA44: it hit something
	H.zp[0x86&0xFF] = H.lc[0xEE38-0xE000]
	H.zp[0x87&0xFF] = H.lc[0xEE39-0xE000]
	xl := uint8(int(H.zp[0x86&0xFF]) + 1)
	H.zp[0x8A&0xFF] = xl
	H.zp[0x8B&0xFF] = uint8(int(H.zp[0x87&0xFF]) + b2i(int(xl) == 0))
	H.zp[0x88&0xFF] = H.lc[0xEE3A-0xE000]
	H.zp[0x89&0xFF] = H.lc[0xEE3B-0xE000]
	H.zp[0x8C&0xFF] = uint8(int(H.zp[0x88&0xFF]) + 1)
	H.zp[0x8D&0xFF] = H.zp[0x89&0xFF]
	var who uint8
	hits(&who)
	// A shot that met no box leaves whatever index the loops last held
	// (REQ-192f): a live animal is still killed, as in the original, but a
	// dead or empty slot, or a carcass's index past the two animal slots,
	// which drew garbage in the original, is skipped.
	if int(who) < 2 && int(H.lc[0xEE0D+int(who)-0xE000])&0x80 == 0 {
		kill(who)
	}
}

// ---------------------------------------------------------------------------
// Setting up
// ---------------------------------------------------------------------------
// $F15A: shift tables for shifts 1-6 at base..base+$5FF: for each 7-bit
// value v, v << s (low seven bits) at +0 and what spills over at +$80.
func shiftTables(base uint16) {
	for s := 1; s <= 6; s++ {
		for v := 0; v < 128; v++ {
			H.m.ram[uint16(int(base)+(s-1)*256+v)] = uint8(v << s & 0x7F)
			H.m.ram[uint16(int(base)+(s-1)*256+0x80+v)] = uint8(v >> (7 - s))
		}
	}
	cost(359694) // measured
}

// $E2A7: 4-7 pieces of the zone's scenery, placed clear of everything.
func scenery() {
	zone := H.lc[0xEE6D-0xE000]
	H.lc[0xE381-0xE000] = uint8(int(zone) * 6)
	H.lc[0xE37C-0xE000] = uint8(int(rnd8(4)) + 4)
	H.lc[0xEDF9-0xE000] = 0
	H.zp[0x89&0xFF] = 0
	H.zp[0x8D&0xFF] = 0
	H.lc[0xEEC9-0xE000] = 0
	for {
		id := uint8(int(H.lc[0xE04A+int(uint8(int(rnd8(6))+int(H.lc[0xE381-0xE000])))-0xE000]) + 0x28)
		var h uint8
		H.lc[0xE37F-0xE000] = huntSize(id, &h)
		H.lc[0xE380-0xE000] = h
		H.lc[0xEEC5-0xE000] = id
		var r uint8
		H.lc[0xE37D-0xE000] = uint8(int(huntDiv7(uint8(int(uint8(0x18-int(H.lc[0xE37F-0xE000])))>>1), 0, &r)) + 1)
		H.lc[0xE37E-0xE000] = uint8(0xC0 - int(H.lc[0xE380-0xE000]))
		var who uint8
		for {
			// $E30C
			p := mul8(rnd8(H.lc[0xE37D-0xE000]), 0x0E)
			H.zp[0x86&0xFF] = uint8(p) // $EEE1 leaves X = 0
			H.zp[0x87&0xFF] = 0
			v := int(H.zp[0x86&0xFF]) + int(H.lc[0xE37F-0xE000])
			H.zp[0x8A&0xFF] = uint8(v)
			H.zp[0x8B&0xFF] = uint8(v >> 8)
			if int(H.zp[0x8A&0xFF]) == 0 {
				H.zp[0x8B&0xFF]--
			}
			H.zp[0x8A&0xFF]--
			H.zp[0x88&0xFF] = rnd8(H.lc[0xE37E-0xE000])
			H.zp[0x8C&0xFF] = uint8(int(H.zp[0x88&0xFF]) + int(H.lc[0xE380-0xE000]) - 1)
			if !(hits(&who) != 0) {
				break
			}
		}
		x := H.lc[0xEDF9-0xE000]
		if int(x) < 8 {
			H.scenId[x] = id
		}
		H.lc[0xEE6E+int(x)-0xE000] = H.zp[0x86&0xFF]
		H.lc[0xEEC6-0xE000] = H.zp[0x86&0xFF]
		H.lc[0xEE76+int(x)-0xE000] = H.zp[0x87&0xFF]
		H.lc[0xEEC7-0xE000] = H.zp[0x87&0xFF]
		H.lc[0xEE7E+int(x)-0xE000] = H.zp[0x88&0xFF]
		H.lc[0xEEC8-0xE000] = H.zp[0x88&0xFF]
		H.lc[0xEE86+int(x)-0xE000] = H.zp[0x8A&0xFF]
		H.lc[0xEE8E+int(x)-0xE000] = H.zp[0x8B&0xFF]
		H.lc[0xEE96+int(x)-0xE000] = H.zp[0x8C&0xFF]
		draw()
		H.lc[0xEDF9-0xE000]++
		if !(preDec(&H.lc[0xE37C-0xE000]) != 0) {
			break
		}
	}
}

// $E56C: the whole start of a hunt.
func setup(bullets int, flags []uint8, zone int) {
	m := H.m
	H.lc[0xEDF1-0xE000] = uint8(bullets)
	H.lc[0xEDF2-0xE000] = uint8(bullets >> 8)
	H.lc[0xEDFB-0xE000] = 4
	H.lc[0xEDFC-0xE000] = 0
	if flags[3] != 0 {
		H.lc[0xEDFB-0xE000] = 2 // LSR $EDFC : ROR $EDFB
	}
	x := uint8(0)
	for H.lc[0xE6F2-0xE000] = 0; int(H.lc[0xE6F2-0xE000]) < 3; H.lc[0xE6F2-0xE000]++ { // the regions' animals
		if flags[H.lc[0xE6F2-0xE000]] != 0 {
			H.lc[0xEE35+int(postInc(&x))-0xE000] = H.lc[0xE6F2-0xE000]
		}
	}
	H.lc[0xEE31-0xE000] = uint8(int(x) + 3)
	H.lc[0xEE6D-0xE000] = uint8(zone)
	// $E5BB: seed the generator from the keyboard wait counter and Applesoft's RND seed
	var seed [6]uint8
	seed[0] = uint8(int(m.ram[0x4E]) ^ int(m.ram[0x4F]) | 1)
	for i := 4; i >= 0; i-- {
		seed[1+i] = uint8(int(m.ram[0xC9+i]) ^ int(m.ram[0x4E]))
	}
	copy(H.lc[0xF5CF-0xE000:], seed[:6]) // $F552
	H.lc[0xF5CF-0xE000] |= 1
	H.lc[0xF5DB-0xE000] = 1
	H.lc[0xEDF9-0xE000] = 0
	H.lc[0xEDFA-0xE000] = 0
	H.lc[0xEDF7-0xE000] = 0
	H.lc[0xEE08-0xE000] = 0
	H.lc[0xEE0C-0xE000] = 0
	H.lc[0xEDF5-0xE000] = 0
	H.lc[0xEDF6-0xE000] = 0
	H.lc[0xEE00-0xE000] = 0
	H.lc[0xEE04-0xE000] = 0
	H.lc[0xEDF8-0xE000] = 0
	m.ram[0x32A] = 0x00 // & DFT slot 13: shift tables
	m.ram[0x32B] = 0x3A
	shiftTables(0x3A00)
	H.zp[0x86&0xFF] = 0 // clear the field
	H.zp[0x88&0xFF] = 0
	H.zp[0x87&0xFF] = 0
	H.zp[0x89&0xFF] = 0
	H.zp[0x8A&0xFF] = 0x17
	H.zp[0x8B&0xFF] = 0x01
	H.zp[0x8C&0xFF] = 0xBF
	H.zp[0x8D&0xFF] = 0
	erase()
	H.lc[0xEE05-0xE000] = rnd8(8) // the hunter, somewhere
	var h uint8
	H.lc[0xEE01-0xE000] = huntSize(1, &h)
	H.lc[0xEE03-0xE000] = h
	range_ := uint16(0x118 - int(H.lc[0xEE01-0xE000]))
	hx := rnd16(range_)
	H.lc[0xEDFD-0xE000] = uint8(hx)
	H.lc[0xEDFE-0xE000] = uint8(int(hx) >> 8)
	x2 := uint16(int(hx) + int(H.lc[0xEE01-0xE000]) - 1)
	H.lc[0xEE01-0xE000] = uint8(x2)
	H.lc[0xEE02-0xE000] = uint8(int(x2) >> 8)
	H.lc[0xEDFF-0xE000] = rnd8(uint8(0xC0 - int(H.lc[0xEE03-0xE000])))
	H.lc[0xEE03-0xE000] = uint8(int(H.lc[0xEDFF-0xE000]) + int(H.lc[0xEE03-0xE000]) - 1)
	for H.lc[0xE6F2-0xE000] = 0; int(H.lc[0xE6F2-0xE000]) < 6; H.lc[0xE6F2-0xE000]++ { // $E68A: the animals' sizes
		rec := uint16(0xE06E + 8*int(H.lc[0xE6F2-0xE000]))
		H.lc[int(rec)-0xE000] = huntSize(uint8(int(H.lc[0xE6F2-0xE000])*3+0x10), &h)
		H.lc[int(rec)+1-0xE000] = h
	}
	scenery()
	drawHunter()
	for x = 0; int(x) < 2; x++ { // both slots empty, timed
		H.lc[0xEE2D+int(x)-0xE000] = uint8(int(rnd8(7)) | 1)
		H.lc[0xEE0D+int(x)-0xE000] = 0x80
	}
	H.lc[0xEE0A-0xE000] = 3
	H.lc[0xEE0B-0xE000] = 8
	H.lc[0xEDF3-0xE000] = 0xC4 // 2500 ticks
	H.lc[0xEDF4-0xE000] = 0x09
	machKeyClear(m)
}

func huntPlay(m *Mach, bullets int, b1 int, b2 int, b3 int, b4 int, zone int, pounds *int, bulletsLeft *int) int {
	H.m = m
	H.cyc = 0
	if H.ready == 0 && loadSets(m) == 0 { // no sprites: nothing to hunt
		*pounds = 0
		*bulletsLeft = bullets
		return 0
	}
	flags := [4]uint8{uint8(b1), uint8(b2), uint8(b3), uint8(b4)}
	setup(bullets, flags[:], zone)
	H.running = 1
	pace()
	for { // $E0B3
		inc4e()
		cost(62)
		if int(preDec(&H.lc[0xEE0A-0xE000])) == 0 && aim() < 0 {
			pace()
			H.running = 0
			return -1
		}
		if int(preDec(&H.lc[0xEE0B-0xE000])) == 0 {
			walk()
		}
		if int(H.lc[0xEDF7-0xE000])&0x80 != 0 {
			shot()
		}
		for H.lc[0xE14E-0xE000] = 0; int(H.lc[0xE14E-0xE000]) < 2; H.lc[0xE14E-0xE000]++ {
			x := H.lc[0xE14E-0xE000]
			cost(28)
			if preDec(&H.lc[0xEE2D+int(x)-0xE000]) != 0 {
				cost(3852) // $E0EF: the idle delay
				continue
			}
			if int(H.lc[0xEE0D+int(x)-0xE000])&0x80 != 0 {
				spawn(x)
			} else {
				move(x)
			}
		}
		pace()
		t := uint16(int(H.lc[0xEDF3-0xE000]) | int(H.lc[0xEDF4-0xE000])<<8 - 1)
		H.lc[0xEDF3-0xE000] = uint8(t)
		H.lc[0xEDF4-0xE000] = uint8(int(t) >> 8)
		if t == 0 {
			break
		}
	}
	bulletToggle() // $E116
	*bulletsLeft = int(H.lc[0xEDF1-0xE000]) | int(H.lc[0xEDF2-0xE000])<<8
	*pounds = int(H.lc[0xEDF5-0xE000]) | int(H.lc[0xEDF6-0xE000])<<8
	pace()
	H.running = 0
	return 0
}
