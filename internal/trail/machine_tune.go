// Ported from OpenTrail src/machine/tune.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// & PT and & PN: the extension's tune player ($8AF2, $8B3A) and its tone
// generator ($7F2B), timed to the cycle so the music plays at its original
// pitch and tempo (spec §29.6, REQ-279..279g).

package trail

// $7FC8: two half-period counts (t0, t1) per pitch, pitch 0 = rest.
var HALF = [51][2]uint8{
	{0, 0}, {246, 246}, {232, 232}, {219, 219}, {207, 207}, {195, 195}, {184, 184}, {174, 174},
	{164, 164}, {155, 155}, {146, 146}, {138, 138}, {130, 130}, {123, 123}, {116, 116}, {108, 110},
	{103, 104}, {97, 98}, {92, 92}, {87, 87}, {82, 82}, {77, 78}, {73, 73}, {69, 69}, {65, 65}, {61, 62},
	{58, 58}, {54, 55}, {51, 52}, {48, 49}, {46, 46}, {43, 44}, {41, 41}, {38, 39}, {36, 37}, {34, 35},
	{32, 33}, {30, 31}, {29, 29}, {27, 28}, {26, 26}, {24, 25}, {23, 23}, {21, 22}, {20, 21}, {19, 20},
	{18, 18}, {17, 17}, {16, 16}, {15, 16}, {14, 15},
}

// cycles per pass of every loop in $7F2B
// Measured against the original: $8B89 + $7F2B entry cost
// per note, and the & dispatcher's name search plus argument parsing per command.
// $7F2B: one note. The pass counter runs 256 x duration passes (65536 for a
// duration of 0); each carry of its low byte costs 2 more cycles, and each
// half period ends 2 cycles late, when the speaker is toggled again.
func tuneNote(m *Mach, pitch int, dur int) {
	machAdvance(m, 258)
	passes := func() int {
		if dur != 0 {
			return 256 * dur
		}
		return 65536
	}()
	t0 := func() int {
		if pitch < 51 {
			return int(HALF[pitch][0])
		}
		return 0
	}()
	t1 := func() int {
		if pitch < 51 {
			return int(HALF[pitch][1])
		}
		return 0
	}()
	if s := m.sess; s != nil && s.onNote != nil && m.sound != 0 {
		s.onNote(iif(t0 == 0, 0, pitch), float64(passes)*23*1000/A2_HZ)
	}
	skew := t0 >> 5
	h1 := t0 - skew
	h2 := t1 + skew // $3D, $3C
	done := 0       // passes counted so far
	if h1 == 0 {    // rest ($7FA7)
		machAdvance(m, uint64(passes*23+2*(passes/256)))
		return
	}
	for half := 0; ; half ^= 1 {
		machClick(m) // LDA $C030
		n := iif(half != 0, h2, h1)
		if n == 0 {
			n = 256 // DEY from 0 wraps
		}
		run := iif(n < passes-done, n, passes-done)
		carries := (done+run)/256 - done/256
		machAdvance(m, uint64(run*23+2*carries+2))
		done += run
		if done >= passes {
			return
		}
	}
}

// $8B58: the address of tune n in the buffer, or 0 for an illegal tune number.
func tuneStart(m *Mach, buf uint16, n int) int {
	if n <= 0 || n > int(m.ram[buf]) {
		return -1
	}
	return int(uint16(int(buf) + (int(m.ram[uint16(int(buf)+2*n)]) | int(m.ram[uint16(int(buf)+2*n+1)])<<8)))
}

func st(m *Mach) *TuneState {
	return &m.tune
}

// $8B89: play the note at the pointer; at the end marker, rewind to the tune's
// start and report the end (carry set).
func playNext(m *Mach) int {
	t := st(m)
	pitch := m.ram[t.ptr]
	if int(pitch)&0x80 != 0 {
		s := tuneStart(m, gfxSetAddr(m, 15), t.tune)
		if s >= 0 {
			t.ptr = uint16(s)
		}
		return 1
	}
	tuneNote(m, int(pitch), int(m.ram[uint16(int(t.ptr)+1)]))
	t.ptr = uint16(int(t.ptr) + 2)
	return 0
}

func selectTune(m *Mach, n int) int {
	s := tuneStart(m, gfxSetAddr(m, 15), n)
	if s < 0 {
		return 0 // ?ILLEGAL QUANTITY in the original
	}
	m.tune.tune = n
	m.tune.ptr = uint16(s)
	return 1
}

// & PT [n [,abort]]: play (the rest of) the tune; with abort non-zero, a key
// press stops it after the current note (the key stays in the latch).
func ampPt(m *Mach, n int, abortOnKey int) {
	machAdvance(m, 47560)
	if n != -2147483647-1 && selectTune(m, n) == 0 {
		return
	}
	abort := b2i(abortOnKey != -2147483647-1 && abortOnKey != 0)
	for {
		if playNext(m) != 0 {
			return
		}
		if abort != 0 && machKeyPeek(m)&0x80 != 0 {
			return
		}
	}
}

// & PN [n]: play one note (selecting tune n first if given).
func ampPn(m *Mach, n int) {
	machAdvance(m, 47560)
	if n != -2147483647-1 && selectTune(m, n) == 0 {
		return
	}
	playNext(m)
}
