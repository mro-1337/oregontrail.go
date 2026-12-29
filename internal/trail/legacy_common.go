// Ported from OpenTrail src/legacy/common.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// COMMON.LIB: the helpers every program appends (side 1 and side 2 copies).

package trail

// 30000: & SPACE : & QFH
func shSpace(sh *Shell) {
	ampSpace(sh.m, -2147483647-1)
}

// 30100-30199: & GCP,ZX,ZY: PRINT ... & CO,ZX,ZY: & CEL: & INP,3,"YESNOyesno",1,Z$
// until the first letter is Y or N (either case). Side 2's copy has no PRINT.
func shYesno(sh *Shell) int {
	var zx int
	var zy int
	ampGcp(sh.m, &zx, &zy)
	if sh.common == 0 {
		shPrint(sh, "\r")
	}
	for {
		var z string
		ampCo(sh.m, zx, zy)
		ampCel(sh.m)
		shInp(sh, 3, "YESNOyesno", 1, &z, 8)
		c := int(at(z, 0))
		if c > 96 {
			c -= 32
		}
		if c == 'Y' || c == 'N' {
			return c
		}
	}
}

// 41000-41005: a box with a triple border, its background saved to PA, and
// window 7 inside it. Side 2's copy neither selects the full window nor sets
// NORMAL first, and makes the window 5 pixels narrower.
func shBox(sh *Shell, x1 int, y1 int, x2 int, y2 int) {
	m := sh.m
	if sh.common == 0 {
		ampWind(m, -2147483647-1)
		m.invflg = 0xFF // NORMAL
	}
	hcolor(m, 3)
	x1 = x1 / 7 * 7 // FN X
	x2 = x2/7*7 + 6
	sh.x1 = x1
	sh.y1 = y1
	sh.x2 = x2
	sh.y2 = y2
	ampTake(m, x1, y1, x2, y2, sh.pa)
	m.sess.boxed(m, x1, y1, x2, y2, func() {
		ampBox(m, x1, y1, x2, y2, -2147483647-1)
		for l := 1; l <= 3; l++ {
			hplot(m, x1+l, y1+4-l)
			hplotTo(m, x2-l, y1+4-l)
			hplotTo(m, x2-l, y2-4+l)
			hplotTo(m, x1+l, y2-4+l)
			hplotTo(m, x1+l, y1+4-l)
		}
	})
	narrow := iif(sh.common != 0, 16, 11)
	ampDfw(m, 7, x1+8, y1+6, x2-narrow-x1, y2-6-y1)
	ampWind(m, 7)
}

// 41100: & WIND: & BOX,0,182,279,191: GOSUB 30000
func shBoxDone(sh *Shell) {
	ampWind(sh.m, -2147483647-1)
	ampBox(sh.m, 0, 182, 279, 191, -2147483647-1)
	shSpace(sh)
}

func shRestore(sh *Shell) {
	ampPut(sh.m, sh.x1, sh.y1, sh.pa)
}

// OREGON TRAIL / WIN 950: "Press SPACE BAR to continue" with the tune playing
// over and over; Ctrl-S toggles the sound. OREGON TRAIL's has & CO,,182,
// WIN's & CO,0,182 and no & BOX first.
func shSpaceTune(sh *Shell) {
	m := sh.m
	ampWind(m, -2147483647-1)
	if sh.common == 0 {
		ampBox(m, 0, 180, 279, 191, -2147483647-1) // WIN's 950 has no box
	}
	ampCo(m, iif(sh.common != 0, 0, -2147483647-1), 182)
	shPrint(sh, "Press SPACE BAR to continue\x03\r")
	usr(m, 1)
	for {
		m.waiting = 1 // blocked on a key (the harness's wait)
		if m.sound != 0 {
			ampPt(m, 1, 1) // 955
		}
		z := usr(m, 2) // 956
		m.waiting = 0
		if z < 128 {
			continue
		}
		if z == 147 {
			m.sound = b2i(m.sound == 0) // 957: Ctrl-S
			usr(m, 1)
			continue
		}
		break
	}
	ampBox(m, 0, 180, 279, 191, -2147483647-1) // 958
}

// A message the original showed while it loaded from disk ("Going back to
// 1848...", "One moment please..."): loading is instant here, so the message
// stays up long enough to read.
func shLoading(sh *Shell) {
	machAdvance(sh.m, 1530726)
}

func shInp(sh *Shell, len_ int, ranges string, flag int, out *string, outlen int) int {
	return ampInp(sh.m, len_, ranges, flag, out, outlen)
}

// Power-on: the machine with the extension loaded and initialised.
func shPowerOn(m *Mach) {
	machInit(m)
	gfxInit(m)
	textInit(m)
}
