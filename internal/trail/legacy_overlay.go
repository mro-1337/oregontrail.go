// Ported from OpenTrail src/legacy/overlay.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The quit dialog (Esc in legacy mode). Not the original's: the 1985 game had
// no way out but the power switch. It is drawn as COMMON.LIB:41000 draws a
// message box, with the original's font, on a scratch copy of the machine so
// the game's memory, windows and clock are untouched.

package trail

var sM Mach

// 41000-41005: a box with a triple border and window 7 inside it.
func overlayBox(m *Mach, x1 int, y1 int, x2 int, y2 int) {
	hcolor(m, 3)
	x1 = x1 / 7 * 7 // FN X
	x2 = x2/7*7 + 6
	ampBox(m, x1, y1, x2, y2, -2147483647-1)
	for l := 1; l <= 3; l++ {
		hplot(m, x1+l, y1+4-l)
		hplotTo(m, x2-l, y1+4-l)
		hplotTo(m, x2-l, y2-4+l)
		hplotTo(m, x1+l, y2-4+l)
		hplotTo(m, x1+l, y1+4-l)
	}
	ampDfw(m, 7, x1+8, y1+6, x2-11-x1, y2-6-y1)
	ampWind(m, 7)
}
