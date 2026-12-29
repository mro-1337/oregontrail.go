// Ported from OpenTrail src/legacy/trailscr.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// OREGON TRAIL's display code and the overlays' screens (PACE, RATION, MAP,
// TALK, BUY, TRADE, HUNT, PART, TOMB, LF). Line numbers are OREGON TRAIL's
// unless a file is named.

package trail

import (
	"math"
)

// 22000: DATA for 400 and the status labels.
var STATUS_LABEL = [6]string{
	"Date", "Weather", "Health", "Food",
	"Next landmark", "Miles traveled",
}

// ---------------------------------------------------------------------------
// Small helpers
// ---------------------------------------------------------------------------
func inverse(sh *Shell) {
	sh.m.invflg = 0x3F
}

func normal(sh *Shell) {
	sh.m.invflg = 0xFF
}

func cst(sh *Shell) {
	ampCst(sh.m, 14848) // 190: & CST,14848
}

// 250: TD$
func trailscrTd(sh *Shell) string {
	g := sh.g
	sh.td = csprintf(24, "%s %d, %d", MONTH[g.am-1], g.ad, g.ay)
	return sh.td
}

// 260: the landmark name without a leading "the "
func trailscrLmName(g *Game) string {
	n := LM_NAME[g.lm]
	return func() string {
		if strncmp(n, "the ", 4) != 0 {
			return n
		}
		return n[4:]
	}()
}

func groundColour(g *Game) int { // 310: CC
	return 3*b2i(g.as >= 1) + b2i(g.as < 1)*(5*b2i(g.ar <= 0.2)+b2i(g.ar > 0.2))
}

// 200: K$
func kmoney(cents int, buf *string) string {
	return a2Money(cents, buf)
}

// Right-justify s in n characters (RIGHT$("   " + s, n)).
func rjust(s string, n int, buf *string) string {
	var t string
	t = csprintf(64, "%*s%s", n, "", s)
	*buf = csprintf(64, "%s", t[len(t)-n:])
	return *buf
}

// ---------------------------------------------------------------------------
// 300-400: the travel and landmark screens
// ---------------------------------------------------------------------------
var sArtI = 1 // I: 8 after events that redraw the whole strip (310)
func hint400(sh *Shell) {
	m := sh.m
	g := sh.g
	ampWind(m, -2147483647-1)
	if g.lm != g.nm {
		ampBox(m, 0, 111, 279, 111+9, -2147483647-1)
		ampHsp(m, 1, -2147483647-1)
		ampCo(m, -2147483647-1, 111+1)
		shPrint(sh, "Press RETURN to size up the situation\x03\r")
		ampHsp(m, -2147483647-1, -2147483647-1)
	}
}

func scene300(sh *Shell) {
	m := sh.m
	g := sh.g
	var buf string
	g.f9 = 0
	ampWind(m, -2147483647-1)
	trailscrTd(sh) // GOSUB 250
	sh.x1 = 0
	sh.x2 = 278
	sh.y2 = 180
	if g.ll == 0 { // 300-305: the landmark picture
		if g.lm != 0 {
			var v string
			v = csprintf(16, "L%d.PCK", g.lm)
			ampDun(m, v, sh.pa, 16)
			cst(sh)
		}
		ampBox(m, sh.x1, 160, sh.x2, 180, 3)
		inverse(sh)
		ampCo(m, -2147483647-1, 162)
		shPrintf(sh, "%s\x03\r", trailscrLmName(g))
		shPrintf(sh, "%s\x03\r", sh.td)
		normal(sh)
		return
	}
	// 310: the travel strip
	sr := g.sr
	ampBox(m, 0, sr*31, 279-sr*b2i(sArtI != 8)*94, 191-sr*132, 4)
	g.sr = 1
	cc := groundColour(g)
	sh.cc = cc
	sh.y1 = 111
	ampDft(m, 7, 49152)
	ampImage(m, 4, 0, 13)
	ampBox(m, 0, 60, 278, 111-1, cc)
	sArtI = 1
	// 312: the leg's landmark icon and the three wagon frames, unpacked
	ni := sh.ni
	var z int // NI, set at leg start (3000)
	sh.ia[0] = sh.sa
	ampUim(m, ni, sh.ia[0], &z)
	sh.ia[1] = sh.ia[0] + z
	for l := 1; l <= 3; l++ {
		ampUim(m, l, sh.ia[l], &z)
		sh.ia[l+1] = sh.ia[l] + z
	}
	cst(sh)
	sh.wg = 1
	ampImage(m, sh.wg, 186, 32)
	ampDpc(m, 278, 170, &z)
	if z == 0 {
		ampBox(m, sh.x1, sh.y1, sh.x2, sh.y2, 3)
	}
	hint400(sh) // 315
	inverse(sh)
	var t [6]string
	t[0] = csprintf(80, "%s", sh.td) // TD$ from 300's GOSUB 250
	t[1] = csprintf(80, "%s", WEATHER[g.w])
	t[2] = csprintf(80, "%s", HEALTH[int(g.h/35)])
	a2Str(g.pf, &buf)
	t[3] = csprintf(80, "%s pounds", buf)
	a2Str(math.Floor(g.d), &buf)
	t[4] = csprintf(80, "%s miles", buf)
	a2Str(math.Floor(g.m), &buf)
	t[5] = csprintf(80, "%s miles", buf)
	ampCo(m, -2147483647-1, 125) // 320
	for l := 0; l <= 5; l++ {
		ampCo(m, STATUS_COL[l], -2147483647-1)
		shPrintf(sh, "%s:\r", STATUS_LABEL[l])
	}
	ampWind(m, 5)
	for l := 0; l <= 5; l++ {
		shPrintf(sh, "\x05%s\r", t[l])
	}
}

// 3000: the leg's strip geometry (FX, IX) before the scene is drawn.
func legGeometry(sh *Shell) {
	g := sh.g
	sh.fx = 180 - SCENERY[g.nm-1][1]
	sh.ix = int(float64(sh.fx) - g.d*2)
	sh.ni = SCENERY[g.nm-1][0]
}

func trailGosub(sh *Shell, line int) {
	m := sh.m
	switch line {
	case 300:
		scene300(sh)
	// 350: every caller has just done & WIND (1000, 3170, 400 before 570); CC is
	// the ground colour 310 last computed, not today's
	case 350:
		ampWind(m, -2147483647-1)
		ampBox(m, 0, 60, 278, 80, sh.cc)
	case 355:
		ampWind(m, -2147483647-1)
		ampBox(m, 0, 111, 278, 111+9, 3)
	case 400:
		hint400(sh)
	case 950:
		shSpaceTune(sh)
	case 500, 3181, 3235:
		inverse(sh)
	case 3180:
		ampWind(m, -2147483647-1)
		normal(sh)
		ampDft(m, 7, 52200)
	case 3190:
		cst(sh)
		ampDft(m, 7, 49152)
		ampWind(m, -2147483647-1)
	case 3499:
		normal(sh)
	case 3000:
		usr(m, 1) // X = USR(1): clear the strobe
	}
}

// The pace of the days. Drawing is instant, so it is set here: a travel day
// about as long as the original's (some 2 s, of which each wagon step was the
// 0.1 s its picture took to draw), a day of rest shorter.
// 3246-3265: the wagon moves on, the status panel updates.
func trailDayEnd(sh *Shell, travel int) {
	m := sh.m
	g := sh.g
	var buf string
	machAdvance(m, uint64(func() int {
		if travel != 0 {
			return 1020484 * 11 / 10
		}
		return 1020484 * 3 / 10
	}()))
	if travel != 0 { // 3246
		vp := int(math.Floor((float64(sh.fx)-g.d*2-float64(sh.ix))/4.0 + 0.5))
		for l4 := 1; l4 <= vp; l4++ {
			sh.wg = sh.wg*b2i(sh.wg < 3) + 1
			sh.ix += 4
			ampDft(m, 7, sh.ia[0])
			ampImage(m, 1, sh.ix, 31)
			ampDft(m, 7, sh.ia[sh.wg])
			ampImage(m, 1, 186, 32)
			machAdvance(m, 102048)
		}
	}
	if g.sr != 0 { // 3260
		ampWind(m, 5)
		shPrintf(sh, "\x05%s %d, %d\r", MONTH[g.am-1], g.ad, g.ay)
		shPrintf(sh, "\x05%s\r", WEATHER[g.w])
		shPrintf(sh, "\x05%s\r", HEALTH[int(g.h/35)])
		shPrintf(sh, "\x05%s pounds\r", a2Str(g.pf, &buf))
	}
	if travel != 0 { // 3265
		shPrintf(sh, "\x05%s miles\r", a2Str(math.Floor(g.d+0.5), &buf))
		shPrintf(sh, "\x05%s miles\r", a2Str(math.Floor(g.m+0.5), &buf))
	}
}

// ---------------------------------------------------------------------------
// Arrival, splits, legs
// ---------------------------------------------------------------------------
// 1005-1006
func trailLookAround(sh *Shell) int {
	m := sh.m
	g := sh.g
	var v string
	ampWind(m, -2147483647-1) // 1000
	g.f9 = 0
	v = csprintf(16, "MS%d.BIN", g.lm)
	ampRfl(m, v, 51944)
	trailGosub(sh, 350)
	trailGosub(sh, 355)
	shBox(sh, 21, 60, 252, 98)
	shPrintf(sh, "You are now at %s.  Would you like to look around? ", LM_NAME[g.lm])
	yes := b2i(shYesno(sh) == 'Y')
	shRestore(sh)
	return yes
}

// 2110-2120
func trailSplit(sh *Shell) int {
	m := sh.m
	g := sh.g
	shBox(sh, 0, 60, 279, 154)
	shPrint(sh, "The trail divides here.  You may:\r\r")
	ampIn(m, 10)
	l := 1
	for ; l <= 2; l++ {
		leg := func() int {
			if l == 1 {
				return LM_LEG[g.lm]
			}
			return LM_ALT[g.lm]
		}()
		shPrintf(sh, "%d. head for %s\r", l, LM_NAME[LEG_DEST[leg]])
	}
	shPrintf(sh, "%d. see the map\r\r", l)
	ampIn(m, -2147483647-1)
	shPrint(sh, "\rWhat is your choice? ")
	var z string
	shInp(sh, 1, "-13", 1, &z, 4)
	shRestore(sh)
	return atoi(z)
}

// 2200 (after the engine chose the leg)
func trailLeg(sh *Shell) {
	m := sh.m
	g := sh.g
	var buf string
	inverse(sh)
	ampWind(m, 5)
	ampCo(m, -2147483647-1, 36)
	shPrintf(sh, "\x05%s miles\r", a2Str(g.d, &buf))
	shBox(sh, 28, 60, 250, 97+9*b2i(g.lm == 1))
	shPrintf(sh, "From %s it is %s miles to %s.\r", LM_NAME[g.lm], buf, LM_NAME[g.nm])
	shSpaceTune(sh)
	legGeometry(sh) // 3000 follows at once
}

// ---------------------------------------------------------------------------
// Event messages (550, 700, 710, 900)
// ---------------------------------------------------------------------------
func artDraw(sh *Shell, art int) {
	m := sh.m
	switch art {
	case ART_SNOW:
		ampImage(m, 8, 130, 47) // 10000
	case ART_STORM:
		ampImage(m, 1, 105, 0) // 10605
	case ART_BLIZZARD:
		ampImage(m, 3, 105, 0)
	case ART_HAIL:
		ampImage(m, 2, 118, 0) // 10705
	case ART_FIRE:
		ampImage(m, 5, 184, 32) // 11210
	case ART_FRUIT:
		ampImage(m, 6, 150, 32) // 11100
	case ART_THIEF:
		ampImage(m, 7, 263, 35) // 11330
	}
}

func artClear(sh *Shell, art int) {
	m := sh.m
	switch art {
	case ART_STORM, ART_BLIZZARD:
		ampBox(m, 105, 0, 165, 15, -2147483647-1)
	case ART_HAIL:
		ampWind(m, -2147483647-1)
		ampBox(m, 118, 0, 165, 15, -2147483647-1)
	case ART_THIEF:
		ampBox(m, 263, 35, 279, 59, -2147483647-1)
	case ART_FIRE:
		sArtI = 8 // 11210: I = 8, then GOSUB 300
	}
}

// 700: a box sized to the message.
func trailscrBox700(sh *Shell, v string) {
	y1 := 60 + sh.goff
	y2 := y1 + 20
	x := 6 + int(math.Floor(float64(len(v))/2.0*8))
	x1 := (139 - x) * b2i(x < 140)
	x2 := (139+x)*b2i(x < 140) + 279*b2i(x >= 140)
	shBox(sh, x1, y1, x2, y2)
	shPrintf(sh, "%s\x03\r", v)
}

// 900: text and the loss lines.
func box900(sh *Shell, a string, lines []string, n int) {
	shBox(sh, 28, 60, 238, 90+9*n)
	shPrintf(sh, "%s\r", a)
	for l := 0; l < n; l++ {
		shPrintf(sh, "   %s\r", lines[l])
	}
}

var sEventArt int

func trailEventShow(sh *Shell, r *Req) {
	m := sh.m
	_ = m
	sEventArt = r.b
	artDraw(sh, r.b) // (3180 selected EVENTS.IMA)
	switch r.a {
	case EV_BOX:
		sh.goff = r.c
		trailscrBox700(sh, r.text)
	case EV_TOAST:
		trailscrBox700(sh, r.text)
	case EV_LOSE_DAYS:
		trailscrBox700(sh, r.text) // 550
	case EV_LIST:
		box900(sh, r.text, r.lines, r.nlines)
	}
}

func trailEventEnd(sh *Shell, r *Req) int {
	m := sh.m
	switch r.a {
	case EV_BOX: // 710
		shBoxDone(sh)
		sh.goff = 0
		shRestore(sh)
	case EV_LOSE_DAYS: // 570: GOSUB 400 came first
		shSpace(sh)
	case EV_LIST: // 900
		shBoxDone(sh)
		shRestore(sh)
	}
	ret := b2i(int(m.kbd)&0x7F == 13) // PEEK(-16384) = 13
	artClear(sh, sEventArt)
	sEventArt = ART_NONE
	return ret
}

// ---------------------------------------------------------------------------
// The action menu and its choices (4000-4900)
// ---------------------------------------------------------------------------
func trailMenu(sh *Shell, first int) int {
	m := sh.m
	g := sh.g
	if first != 0 { // 4000
		ampRfl(m, "OREGON.IMA", sh.sa)
		ampDft(m, 7, sh.sa)
		normal(sh)
	}
	ampWind(m, -2147483647-1) // 4005
	shPrint(sh, "\f\r")
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrintf(sh, "%s\x03\r", func() string {
		if g.ll != 0 {
			return ""
		}
		return trailscrLmName(g)
	}()) // 4010
	shPrintf(sh, "%s\x03\r", trailscrTd(sh))
	inverse(sh)
	ampWind(m, 2)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, 5)
	ampIn(m, 10)
	h := iif[float64](g.h > 139, 139, g.h)
	shPrintf(sh, "Weather: %s\r", WEATHER[g.w]) // 4020
	shPrintf(sh, "Health: %s\r", HEALTH[int(h/35)])
	shPrintf(sh, "Pace: %s\r", PACE[g.p-1])
	shPrintf(sh, "Rations: %s\r", RATION[g.r-1])
	normal(sh)
	ampIn(m, -2147483647-1)
	ampWind(m, 1) // 4030
	shPrint(sh, "\x06You may:\r")
	shPrint(sh, "\r") // 4040
	ampIn(m, 30)
	l := 0
	for ; l <= 6; l++ {
		shPrintf(sh, "%d. %s\r", l+1, ACTION[l])
	}
	l = l + 1
	if g.ll == 0 {
		shPrintf(sh, "%d. %s\r", l, ACTION[7])
		l++
		if LM_TYPE[g.lm] == 1 {
			shPrintf(sh, "%d. %s\r", l, ACTION[8])
			l++
		}
	}
	if g.ll != 0 {
		shPrintf(sh, "%d. %s\r", l, ACTION[9]) // 4050
		l++
	}
	var range_ string
	var z string
	range_ = csprintf(16, "-1%d", l-1) // 4060
	ampIn(m, -2147483647-1)
	ampCo(m, -2147483647-1, 110)
	shPrint(sh, "What is your choice? ")
	shInp(sh, 1, range_, 1, &z, 4)
	return atoi(z)
}

// 4070
func trailMustTrade(sh *Shell, b int) {
	m := sh.m
	ampWind(m, -2147483647-1)
	ampBox(m, 0, 73, 279, 191, -2147483647-1)
	ampWind(m, 3)
	shPrintf(sh, "You must trade for %s%s to be able to continue.\r", iif(b == 2, "an ", "a "), STORE_UNIT[b-2])
	shBoxDone(sh)
}

// 4100-4110
func trailSupplies(sh *Shell) {
	m := sh.m
	g := sh.g
	var k string
	var buf string
	var num string
	ampWind(m, -2147483647-1)
	shPrint(sh, "\f\r  Your Supplies\x03\r")
	kmoney(g.myCents, &k)
	ampImage(m, 2, 0, 30)
	ampImage(m, 3, 20, 80)
	ampImage(m, 8, 10, 140)
	ampImage(m, 5, 82, 120)
	ampImage(m, 6, 169, 130)
	ampWind(m, 4)
	var zy int
	for l := 2; l <= 8; l++ {
		shPrint(sh, ITEM[l])
		ampGcp(m, nil, &zy)
		shPrint(sh, "\r")
		ampCo(m, 130, zy)
		shPrintf(sh, "%s\r", rjust(a2Str(math.Floor(g.inv[l]+0.51), &num), 4, &buf))
	}
	ampGcp(m, nil, &zy)
	shPrint(sh, "money left\r")
	ampCo(m, 120, zy)
	num = csprintf(32, "$%s", k)
	shPrintf(sh, "%s\r", rjust(num, 8, &buf))
	shBoxDone(sh)
}

// 4200 + MAP.LIB
func trailMap(sh *Shell) {
	m := sh.m
	g := sh.g
	ampDun(m, "M0.PCK", sh.pa, 16)
	hcolor(m, 4)
	if g.q1-1 != 0 {
		for l := 0; l <= g.q1-2; l++ {
			hplot(m, MAP_XY[g.q[l]][0], MAP_XY[g.q[l]][1])
			hplotTo(m, MAP_XY[g.q[l+1]][0], MAP_XY[g.q[l+1]][1])
		}
	}
	if g.lm != g.nm { // 50010
		x1 := float64(MAP_XY[g.nm][0])
		x2 := float64(MAP_XY[g.lm][0])
		y1 := float64(MAP_XY[g.nm][1])
		y2 := float64(MAP_XY[g.lm][1])
		sl := (y2 - y1) / (x2 - x1)
		z := g.d * (x2 - x1) / g.dd
		x := z + x1
		y := y2 - sl*(x2-x)
		hplot(m, int(x2), int(y2))
		hplotTo(m, int(x), int(y))
	}
	shBoxDone(sh) // 50015
	shPrint(sh, "\f\r")
	cst(sh)
}

// PACE.LIB
func underline(sh *Shell, z int) { // 50100
	var zx int
	var zy int
	ampGcp(sh.m, &zx, &zy)
	zy += 8
	hcolor(sh.m, 6)
	hplot(sh.m, z, zy)
	hplotTo(sh.m, zx-3, zy)
}

func trailPace(sh *Shell) int {
	m := sh.m
	g := sh.g
	for {
		ampWind(m, -2147483647-1) // 50000
		shPrint(sh, "\f\r")
		ampImage(m, 10, 10, 10)
		ampImage(m, 10, 10, 170)
		ampCo(m, 0, 35)
		shPrint(sh, "Change pace\x03\r")
		shPrintf(sh, "(currently \"%s\")\x03\r\r", PACE[g.p-1])
		ampIn(m, 25)
		shPrint(sh, "The pace at which you travel\rcan change.  Your choices are:\r") // 50005
		var zx int
		var zy int
		var x int
		var y int
		ampGcp(m, nil, &zy)
		ampDfw(m, 7, 40, zy, 239, 191-zy)
		ampWind(m, 7)
		shPrint(sh, "\r") // 50010
		ampIn(m, -20)
		for l := 1; l <= 3; l++ {
			shPrintf(sh, "%d. a %s pace\r", l, PACE[l-1])
		}
		shPrint(sh, "4. find out what these different paces mean\r\r")
		ampGcp(m, nil, &y)
		ampWind(m, -2147483647-1) // 50020
		ampCo(m, -2147483647-1, zy+y)
		ampIn(m, 25)
		shPrint(sh, "What is your choice? ")
		ampIn(m, -2147483647-1)
		ampGcp(m, &x, &y)
		var a string
		shInp(sh, 1, "-14", 0, &a, 4)
		if strcmp(a, "4") == 0 { // 50040-50070
			ampHsp(m, 1, -2147483647-1)
			ampWind(m, 0)
			shPrint(sh, "\f\r")
			shPrint(sh, PACE[0])
			underline(sh, 0)
			shPrint(sh, " - You travel about 8 hours a day, taking frequent rests.  You take care not to get too tired.\r\r")
			shPrint(sh, PACE[1])
			underline(sh, 0)
			shPrint(sh, " - You travel about 12 hours a day, starting just after sunrise and stopping shortly before sunset.  You stop to rest only when necessary.  You finish each day feeling very tired.\r\r")
			shPrint(sh, PACE[2])
			underline(sh, 0)
			shPrint(sh, " - You travel about 16 hours a day, starting before sunrise and continuing until dark.  You almost never stop to rest.  You do not get enough sleep at night.  ")
			shPrint(sh, "You finish each day feeling absolutely exhausted, and your health suffers.\r")
			ampHsp(m, -2147483647-1, -2147483647-1)
			shSpace(sh)
			continue
		}
		_ = zx
		p := func() int {
			if int(at(a, 0)) != 0 {
				return atoi(a)
			}
			return g.p
		}() // 50030
		ampCo(m, x, y)
		shPrintf(sh, "%d\r", p)
		return iif(int(at(a, 0)) != 0, p, 0)
	}
}

// RATION.LIB
func trailRations(sh *Shell) int {
	m := sh.m
	g := sh.g
	ampWind(m, -2147483647-1)
	shPrint(sh, "\f\r")
	ampImage(m, 10, 10, 0)
	ampImage(m, 10, 10, 180)
	ampCo(m, -2147483647-1, 20)
	shPrint(sh, "Change food rations\x03\r")
	shPrintf(sh, "(currently \"%s\")\x03\r\r", RATION[g.r-1])
	var zx int
	var zy int
	var y int
	ampGcp(m, &zx, &zy)
	ampDfw(m, 7, 10, zy, 269, 191-zy) // 50005
	ampWind(m, 7)
	shPrint(sh, "The amount of food the people in your party eat each day can change.  These amounts are:\r")
	ampGcp(m, nil, &y)
	zy += y // 50010
	ampDfw(m, 6, 30, zy, 249, 191-zy)
	ampWind(m, 6)
	shPrint(sh, "\r")
	ampIn(m, -20)
	shPrintf(sh, "1. %s - meals are large and generous.\r", RATION[0])
	shPrintf(sh, "\r2. %s - meals are small, but adequate.\r\r", RATION[1])
	shPrintf(sh, "3. %s - meals are very small; everyone stays hungry.\r", RATION[2])
	ampWind(m, 7)
	ampIn(m, -2147483647-1)
	ampCo(m, -2147483647-1, 164)
	shPrint(sh, "What is your choice? ") // 50040
	var x int
	ampGcp(m, &x, &y)
	var z string
	shInp(sh, 1, "-13", 0, &z, 4)
	r := func() int {
		if int(at(z, 0)) != 0 {
			return atoi(z)
		}
		return g.r
	}()
	ampCo(m, x, y)
	shPrintf(sh, "%d\r", r)
	return iif(int(at(z, 0)) != 0, r, 0)
}

// 4500
func trailRestAsk(sh *Shell) int {
	shBox(sh, 40, 60, 240, 88)
	shPrint(sh, "How many days would you like to rest? ")
	var z string
	shInp(sh, 1, "-09", 1, &z, 4)
	return atoi(z)
}

// 4505 (and the ferry wait, X5 = 18)
func trailRestDate(sh *Shell, row int) {
	ampWind(sh.m, -2147483647-1)
	ampCo(sh.m, -2147483647-1, row)
	shPrintf(sh, "\x05%s\x03\r", trailscrTd(sh))
}

// TALK.LIB: the speaker's record in OREGON{1,2}.SEQ.
func trailTalk(sh *Shell, speaker int) {
	m := sh.m
	g := sh.g
	var seq [32768]uint8
	var name string
	a := ""
	z := ""
	v := ""
	name = csprintf(24, "OREGON%d.SEQ", g.s+1)
	n := func() int {
		if m.load != nil {
			return m.load(m.loadCtx, name, seq[:], 32768)
		}
		return -1
	}()
	if n > 0 {
		pos := (g.lm-g.s*5)*768 + speaker*256
		seqRead(seq[:], n, &pos, &a, 256)
		found := seqRead(seq[:], n, &pos, &z, 256)
		if found == 0 {
			seqRead(seq[:], n, &pos, &v, 256)
		}
	}
	shPrint(sh, "\f\r")
	ampImage(m, 10, 10, 10)
	ampImage(m, 10, 10, 160)
	ampDfw(m, 7, 20, 40, 230, 151)
	ampWind(m, 7)
	shPrintf(sh, "%s tells you:\r\r\"%s%s\"\r", a, z, v)
	shBoxDone(sh)
	cst(sh)
}

// ---------------------------------------------------------------------------
// BUY.LIB: fort stores
// ---------------------------------------------------------------------------
var sStoreZy int
var sStoreX int
var sStoreY int

func trailStoreMenu(sh *Shell, first int) int {
	m := sh.m
	g := sh.g
	var k string
	if first != 0 { // 50000-50005
		ampWind(m, -2147483647-1)
		shPrint(sh, "\f\r")
		z := len(LM_NAME[g.lm])
		x := len(sh.td) // TD$ from 4010
		z = z*b2i(z >= x) + x*b2i(z < x)
		ampBox(m, 130-int(math.Floor(float64(z)/2.0+0.5))*8, 1, 148+int(math.Floor(float64(z)/2.0+0.5))*8, 22, 3)
		inverse(sh)
		ampCo(m, -2147483647-1, 4)
		shPrintf(sh, "%s\x03\r%s\x03\r", LM_NAME[g.lm], sh.td)
		normal(sh)
		var y int
		ampGcp(m, nil, &y) // 50003
		ampCo(m, -2147483647-1, y+4)
		shPrint(sh, "\rYou may buy:\r\r")
		ampGcp(m, &sStoreX, &sStoreY)
		for l := 0; l <= 6; l++ {
			shPrintf(sh, "  %d. %s\r", l+1, STORE_NAME[l])
		}
		shPrint(sh, "  8. Leave store\r\r")
		var zx int
		ampGcp(m, &zx, &sStoreZy)
		ampDfw(m, 7, sStoreX+150, sStoreY, 279-(sStoreX+150), 191-sStoreY)
		ampWind(m, 7)
		for l := 0; l <= 6; l++ {
			var p string
			p = csprintf(24, " %s", kmoney(storePriceCents(l+1, g.lm), &k))
			shPrintf(sh, "%s per %s\r", a2Right(p, 5), STORE_UNIT[l]) // RIGHT$(" " + K$, 5)
		}
	}
	ampDfw(m, 7, 0, sStoreZy, 279, 191-sStoreZy) // 50010
	ampWind(m, 7)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	shPrintf(sh, "You have $%s to spend.\rWhich number? ", kmoney(g.myCents, &k))
	var z string
	shInp(sh, 1, "-18", 1, &z, 4)
	l := atoi(z)
	if l == 8 {
		cst(sh) // 4800: GOSUB 190
	}
	return l
}

func trailStoreQty(sh *Shell, l int) int {
	shPrintf(sh, "How many %s%s? ", STORE_UNIT[l-1], STORE_PLURAL[l-1])
	var z string
	shInp(sh, 3+b2i(l == 7), "-09", 1, &z, 8)
	return atoi(z)
}

func trailStoreMsg(sh *Shell, msg int, l int) {
	m := sh.m
	switch msg {
	case STORE_MSG_AFFORD:
		shPrint(sh, "You cannot afford that.\r")
	case STORE_MSG_AFFORD_MANY:
		shPrint(sh, "You cannot afford that many.\r")
	case STORE_MSG_OXEN_CAP:
		ampCo(m, 0, 18)
		shPrint(sh, "\x06You may only take 20 oxen.\r")
	case STORE_MSG_FOOD_CAP:
		ampCo(m, 0, 18)
		shPrint(sh, "\x06Your wagon may only carry 2000 pounds of food.\r")
	case STORE_MSG_PART_CAP:
		ampCo(m, 0, 18)
		shPrintf(sh, "\x06Your wagon may only carry 3 %s.\r", ITEM[l+1])
	}
	shSpace(sh)
}

// ---------------------------------------------------------------------------
// TRADE.LIB
// ---------------------------------------------------------------------------
func tradeSupplies(sh *Shell) { // 50050
	m := sh.m
	var buf string
	var num string
	ampWind(m, 4)
	for l := 2; l <= 8; l++ {
		shPrint(sh, ITEM[l])
		ampCo(m, 130, -2147483647-1)
		shPrintf(sh, "\x05%s\r", rjust(a2Str(math.Floor(sh.g.inv[l]+0.5), &num), 4, &buf))
	}
}

func trailTradeShow(sh *Shell, refresh int) {
	m := sh.m
	if refresh == 0 { // 50000
		ampWind(m, -2147483647-1)
		shPrint(sh, "\f\rYour Supplies\x03\r")
		ampImage(m, 2, 0, 30)
		ampImage(m, 3, 20, 80)
		ampImage(m, 8, 71, 110)
		ampImage(m, 6, 169, 100)
	}
	tradeSupplies(sh)
	if refresh == 0 {
		ampDfw(m, 7, 0, 150, 279, 41) // 50025
		ampWind(m, 7)
	}
}

func trailTradeNobody(sh *Shell) {
	shPrint(sh, "No one wants to\x03\rtrade with you today.\x03\r")
	shSpace(sh)
	cst(sh)
}

func trailTradeLack(sh *Shell, want string) {
	shPrintf(sh, "You meet another emigrant who wants %s.  You don't have this.\r", want)
	shSpace(sh)
	cst(sh)
}

func trailTradeOffer(sh *Shell, want string, offer string, she int) int {
	m := sh.m
	shPrintf(sh, "You meet another emigrant who wants %s.  ", want)
	shPrintf(sh, "%s will trade you %s.\r", iif(she != 0, "She", "He"), offer)
	ampCo(m, -2147483647-1, 32)
	shPrint(sh, "Are you willing to trade? ")
	yes := b2i(shYesno(sh) == 'Y')
	cst(sh) // 4900: GOSUB 190
	return yes
}

// ---------------------------------------------------------------------------
// HUNT.LIB
// ---------------------------------------------------------------------------
func trailHuntIntro(sh *Shell) {
	m := sh.m
	ampWind(m, -2147483647-1)
	shPrint(sh, "\f\rHunting Instructions\x03\r")
	ampHsp(m, 1, -2147483647-1)
	ampDfw(m, 7, 20, 30, 120, 151)
	ampWind(m, 7)
	shPrint(sh, "Return Key\r\r\rArrow Keys\r\r\r\r\r\r\r\rSpace Bar\r")
	ampDfw(m, 7, 110, 30, 169, 151) // 50005
	ampWind(m, 7)
	shPrint(sh, "To start or stop walking\r\r\r")
	shPrint(sh, "To point the rifle\r(novice hunters)\r\r\rTo point the rifle\r(expert hunters)\r\r\rTo fire the rifle\r")
	ampDft(m, 7, sh.sa)
	ampImage(m, 6, 1, 145)
	ampHsp(m, 2, -2147483647-1) // 50010
	ampImage(m, 1, 30, 78)
	shSpace(sh)
}

func trailHuntResult(sh *Shell, flags int, l int, shot int) {
	m := sh.m
	g := sh.g
	ampDfw(m, 7, 20, 40, 220, 151) // 50011
	shPrint(sh, "\f\r")
	ampWind(m, 7)
	_ = g
	if flags&HUNT_GOT != 0 {
		shPrintf(sh, "From the animals you shot, you got %d pound%s of meat.  ", shot, iif(shot == 1, "", "s"))
	}
	if flags&HUNT_FULL != 0 {
		shPrint(sh, "However, your wagon is full.\r")
	}
	if flags&HUNT_ROOM != 0 {
		shPrintf(sh, "However, your wagon will only hold another %d pounds of food.\r", l)
	}
	if flags&HUNT_CARRY100 != 0 {
		shPrint(sh, "However, you were only able to carry 100 pounds back to the wagon.\r")
	}
	if flags&HUNT_NONE != 0 {
		shPrint(sh, "You were unable to shoot any food.\r")
	}
	shPrint(sh, "\r") // 50020
	ampImage(m, 6, 1, 145)
	shSpace(sh)
	cst(sh)
}

// ---------------------------------------------------------------------------
// Gravesites, broken parts, deaths
// ---------------------------------------------------------------------------
func trailGraveAsk(sh *Shell) int { // 10400
	shBox(sh, 0, 60, 279, 90)
	shPrint(sh, "You pass a gravesite.  Would you like to look closer? ")
	yes := b2i(shYesno(sh) == 'Y')
	shRestore(sh)
	return yes
}

func trailGraveShow(sh *Shell, name string, epitaph string) { // TOMB.LIB:50100
	m := sh.m
	ampDun(m, "TS.PCK", -2147483647-1, -2147483647-1)
	ampDfw(m, 7, 56, 62, 150, 45)
	inverse(sh)
	ampWind(m, 7)
	shPrintf(sh, "Here lies\x03\r%s\x03\r\r%s\r", name, epitaph)
	normal(sh)
	shBoxDone(sh)
	cst(sh)
}

func trailPartAsk(sh *Shell, part int) int { // PART.LIB:42000
	m := sh.m
	sArtI = 8                 // 10800: I = 8
	ampWind(m, -2147483647-1) // PART.LIB:42000
	ampImage(m, 4, 185, 29)
	ampBox(m, 0, 111, 278, 111+9, 3)
	m.sess.boxed(m, 7, 66, 272, 97, func() { ampBox(m, 7, 66, 272, 97, -2147483647-1) })
	ampDfw(m, 7, 15, 68, 250, 27)
	ampWind(m, 7)
	shPrintf(sh, "Broken wagon %s.  Would you like to try to repair it? ", STORE_UNIT[part-2])
	yes := b2i(shYesno(sh) == 'Y')
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	return yes
}

func trailPartMsg(sh *Shell, kind int, text string) int {
	m := sh.m
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "\x06")
	shPrintf(sh, "%s\r", text)
	if kind == PART_MSG_NO_SPARE || kind == PART_MSG_TRADE {
		shSpace(sh)
		return 0
	}
	hint400(sh) // 42100
	shSpace(sh)
	return b2i(int(m.kbd)&0x7F == 13)
}

func trailNoOxen(sh *Shell) { // 21000
	shBox(sh, 21, 70, 245, 110)
	shPrint(sh, "You are unable to continue your journey.  You have no oxen to pull the wagon.\r")
	shBoxDone(sh)
	shRestore(sh)
}

// TOMB.LIB:50010-50030: the last of the party.
func trailTombFinal(sh *Shell, leader string, epitaph *string, max_ int) {
	m := sh.m
	ampDun(m, "TS.PCK", -2147483647-1, -2147483647-1)
	ampRfl(m, "TS.BIN", 51944)
	ampDfw(m, 6, 56, 62, 150, 45)
	ampWind(m, 6)
	inverse(sh)
	shPrintf(sh, "Here lies\x03\r%s\x03\r\r", leader)
	var x int
	var y int
	ampGcp(m, &x, &y)
	normal(sh)
	shSpaceTune(sh)
	ampDfw(m, 7, 0, 163, 279, 28)
	ampWind(m, 7)
	shPrint(sh, "\x06Would you like to write\ran epitaph? ")
	*epitaph = ""
	if shYesno(sh) == 'N' {
		return
	}
	for {
		ampWind(m, 7) // 50020
		shPrint(sh, "\x06What would you like on the tombstone? \r")
		shInp(sh, 29, "-09-AZ-az ,.'-", 0, epitaph, max_)
		if at(*epitaph, 0) == 0 {
			return
		}
		inverse(sh) // 50030
		ampWind(m, 6)
		ampCo(m, -2147483647-1, y)
		shPrintf(sh, "\x06%s\r", *epitaph)
		normal(sh)
		ampWind(m, 7)
		shPrint(sh, "\x06Would you like to make\rchanges? ")
		if shYesno(sh) != 'Y' {
			return
		}
	}
}

func trailAllDead(sh *Shell) { // 50040
	ampWind(sh.m, 7)
	shPrint(sh, "\x06All of the people\x03\rin your party have died.\x03\r")
	shSpaceTune(sh)
}

func trailFlip(sh *Shell) { // FLIP.LIB:50030
	ampRfl(sh.m, "MOUNTAINS.IMA", 49152)
}
