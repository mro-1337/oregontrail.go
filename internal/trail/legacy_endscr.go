// Ported from OpenTrail src/legacy/endscr.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// RIVER.LIB / CROSS.LIB, END.LIB, FLOAT and WIN: the display side.

package trail

import (
	"math"
)

var RIVER_OPT = [6]string{
	"attempt to ford the river", "caulk wagon and float it across",
	"wait to see if conditions improve", "get more information",
	"hire an Indian to help", "take a ferry across",
}

// OREGON TRAIL:250, TD$
func endscrTd(sh *Shell) {
	g := sh.g
	sh.td = csprintf(24, "%s %d, %d", MONTH[g.am-1], g.ad, g.ay)
}

func endscrLmName(g *Game) string {
	n := LM_NAME[g.lm]
	return func() string {
		if strncmp(n, "the ", 4) != 0 {
			return n
		}
		return n[4:]
	}()
}

// BASIC's empty FOR loops, timed on the original (about 1.2 ms a pass).
func basicDelay(sh *Shell, passes int) {
	machAdvance(sh.m, uint64(passes)*1225)
}

// ---------------------------------------------------------------------------
// RIVER.LIB
// ---------------------------------------------------------------------------
// OREGON TRAIL:3500 and RIVER.LIB:50000-50005
func riverIntro(sh *Shell) {
	m := sh.m
	g := sh.g
	var rw string
	var rd string
	ampRfl(m, "OREGON.IMA", sh.sa)
	ampDft(m, 7, sh.sa)
	shPrint(sh, "\f\r")
	ampImage(m, 10, 10, 160)
	ampImage(m, 10, 10, 30)
	endscrTd(sh)              // 50000: GOSUB 250
	ampWind(m, -2147483647-1) // 50001
	shPrintf(sh, "\r%s\x03\r%s\x03\r", endscrLmName(g), sh.td)
	ampDfw(m, 7, 20, 60, 220, 119)
	ampDfw(m, 6, 30, 70, 230, 89)
	ampWind(m, 7)
	shPrintf(sh, "\rYou must cross the river in order to continue.  The river at this point is currently %s feet across, and %s feet deep in the middle.\r", a2Str(g.rw, &rw), a2Str(g.rd, &rd))
	shSpace(sh)
}

// 50010-50015
func riverMenu(sh *Shell, extra int) int {
	m := sh.m
	g := sh.g
	var a string
	var b string
	ampDfw(m, 7, 0, 48, 279, 111)
	ampWind(m, 7)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrintf(sh, "Weather: %s\rRiver width: %s feet\rRiver depth: %s feet\r", WEATHER[g.w], a2Str(g.rw, &a), a2Str(g.rd, &b))
	var y int
	ampGcp(m, nil, &y) // 50011
	ampCo(m, -2147483647-1, y+4)
	shPrint(sh, "You may:\r")
	ampGcp(m, nil, &y)
	ampCo(m, -2147483647-1, y+4)
	z := 0
	for l := 0; l <= 1; l++ {
		shPrintf(sh, "%d. %s\r", preInc(&z), RIVER_OPT[l])
	}
	if extra != 0 {
		shPrintf(sh, "%d. %s\r", preInc(&z), RIVER_OPT[extra+3])
	}
	for l := 2; l <= 3; l++ {
		shPrintf(sh, "%d. %s\r", preInc(&z), RIVER_OPT[l]) // 50015
	}
	shPrint(sh, "\rWhat is your choice? ")
	var range_ string
	var c string
	range_ = csprintf(8, "-1%d", z)
	shInp(sh, 1, range_, 1, &c, 4)
	return atoi(c)
}

// 50020 / 50160-50170
func riverInfo(sh *Shell) {
	m := sh.m
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampWind(m, 6)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "To ford a river means to pull your wagon across a shallow part of the river, with the oxen still attached.\r")
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "To caulk the wagon means to seal it so that no water can get in.  The wagon can then be floated across like a boat.\r")
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "To use a ferry means to put your wagon on top of a flat boat that belongs to someone else.  The owner of the ferry will take your wagon across the river.\r")
	shSpace(sh)
}

func riverCamp(sh *Shell) { // 50025
	m := sh.m
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, 50)
	shPrint(sh, "You camp near the river for a day.\x03\r")
	shSpace(sh)
}

func riverCampDate(sh *Shell) {
	endscrTd(sh) // 50025: GOSUB 250
	ampWind(sh.m, -2147483647-1)
	ampCo(sh.m, -2147483647-1, 18)
	ampCel(sh.m)
	shPrintf(sh, "%s\x03\r", sh.td)
}

func riverMsg(sh *Shell, msg int) {
	m := sh.m
	switch msg {
	case RIVER_MSG_FLOAT_SHALLOW: // 50080
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		ampCo(m, 0, 50)
		shPrint(sh, "The river is too shallow\x03\rto float across.\x03\r")
	case RIVER_MSG_FERRY_SHALLOW: // 50100
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		ampCo(m, 0, 50)
		shPrint(sh, "The ferry is not operating today because the river is to shallow.\r")
	case RIVER_MSG_FERRY_NO_MONEY: // 50105
		ampCo(m, -2147483647-1, -2147483647-1)
		ampCew(m)
		shPrint(sh, "You do not have enough money to pay for the ferry.\r")
	}
	shSpace(sh)
}

func riverFerryOffer(sh *Shell, days int) int { // 50101
	m := sh.m
	var d string
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampWind(m, 6)
	shPrintf(sh, "The ferry operator says that he will charge you $5.00 and that you will have to wait %s days.  Are you willing to do this? ", a2Str(float64(days), &d))
	return b2i(shYesno(sh) == 'Y')
}

func riverGuideOffer(sh *Shell, sets int, has int) int { // 50130-50136
	m := sh.m
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampWind(m, 6)
	shPrintf(sh, "A Shoshoni guide says that he will take your wagon across the river in exchange for %d sets of clothing.\r\r", sets)
	if has == 0 {
		shPrintf(sh, "You don't have %d sets of clothing.\r", sets)
		shSpace(sh)
		return 0
	}
	shPrint(sh, "Will you accept this \roffer? ")
	return b2i(shYesno(sh) == 'Y')
}

func riverGuideGo(sh *Shell, how int) { // 50140-50145
	m := sh.m
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampWind(m, 6)
	shPrintf(sh, "The Shoshoni guide will help you %s\r", iif(how == 1, "ford the river.", "float your wagon across."))
	shSpace(sh)
}

// CROSS.LIB: the crossing drawn over the river bank (after 190: & CST).
func riverCross(sh *Shell, method int, losses int) {
	m := sh.m
	g := sh.g
	ampCst(m, 14848)
	ampWind(m, -2147483647-1) // 50000
	ampRfl(m, "RIVER.IMA", sh.sa)
	shPrintf(sh, "\x06%s\x03\r%s\x03\r", endscrLmName(g), sh.td) // TD$ as last built: a day lost
	// floating (GOSUB 500) is not shown yet
	x1 := 54
	x2 := 222
	y1 := 20
	y2 := 140
	hcolor(m, 7) // 50110
	ampBox(m, x1, y1, x2, y2, 0)
	for l1 := 1; l1 <= 3; l1++ {
		hplot(m, x1+l1, y1+4-l1)
		hplotTo(m, x2-l1, y1+4-l1)
		hplotTo(m, x2-l1, y2-4+l1)
		hplotTo(m, x1+l1, y2-4+l1)
		hplotTo(m, x1+l1, y1+4-l1)
	}
	ampImage(m, 5, 58, 24)
	ampImage(m, method, 102, 63)
	basicDelay(sh, 301)
	for l := 0; l <= 52; l++ { // 50010: the water
		hcolor(m, 6)
		hplot(m, 114+2*l, 136)
		hplotTo(m, 218, 77+l)
	}
	if losses == 0 { // 50030
		for l := 0; l <= 60; l++ {
			hcolor(m, 4)
			hplot(m, 58, 24+l)
			hplotTo(m, 58+2*l, 24)
		}
	} else if method == 2 { // 50060: the ford goes wrong
		for l := 0; l <= 21; l++ {
			hcolor(m, 6)
			hplot(m, 80+2*l, 71)
			hplotTo(m, 180, 100-l)
		}
	} else {
		ampImage(m, 4, 102, 63) // 50050: tipped over
	}
	ampCst(m, 14848) // 3504: GOSUB 190
}

// ---------------------------------------------------------------------------
// END.LIB
// ---------------------------------------------------------------------------
func endDalles(sh *Shell, first int) int {
	m := sh.m
	if first != 0 { // 50000
		ampRfl(m, "OREGON.IMA", sh.sa)
		ampDft(m, 7, sh.sa)
		shPrint(sh, "\f\r")
		ampImage(m, 10, 10, 20)
		ampImage(m, 10, 10, 160)
		ampDfw(m, 7, 10, 50, 269, 100)
	} else {
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1) // 50040
	}
	ampWind(m, 7) // 50010
	shPrint(sh, "The trail divides here.\rYou may:\r\r\r1. float down the Columbia River\r\r2. take the Barlow Toll Road\r\r\rWhat is your choice? ")
	var z string
	shInp(sh, 1, "-12", 1, &z, 4)
	return atoi(z)
}

func endBarlowAsk(sh *Shell, toll float64) int { // 50020
	m := sh.m
	var k string
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrintf(sh, "\r\rYou must pay $%s to travel the Barlow road.  Are you willing to do this? ", a2Money(int(math.Floor(toll*100+0.5)), &k))
	return b2i(shYesno(sh) == 'Y')
}

func endBarlowNoCash(sh *Shell) { // 50030
	shPrint(sh, "\rYou do not have enough cash.\r")
	shSpace(sh)
}

// ---------------------------------------------------------------------------
// FLOAT, with the sprites of DALLESUTIL.OBJ (dalles.c)
// ---------------------------------------------------------------------------
// The engine asks REQ_RAFT_FRAME before each pass of FLOAT:1070-1180 and runs
// the pass's rules in raft_tick(); floatdraw.c draws what the pass drew
// (1140-1165) when the engine next asks for anything.
var flDrawn FloatDrawn

// One pass of the BASIC outside the & commands, as measured on the original:
// 266,000 cycles a pass with no rocks, and 94,000 more for each rock on the
// river (1075-1085, 1120/1130, 1160/1165, and 300 when it spawns). With the
// sprites, a pass takes about a quarter to half a second: the raft's speed.
func floatDelay(ctx any, passes int) {
	basicDelay(ctx.(*Shell), passes)
}

func floatIntro(sh *Shell) {
	m := sh.m
	sh.common = 1
	sh.pa = 7710
	sh.sa = 52760
	ampDun(m, "L16.PCK", 7710, 16) // 1000
	ampHsp(m, 2, -2147483647-1)    // 1010
	ampRfl(m, "ORSPRITE.IMA", 49152)
	dallesInstall(m) // & RNH,"DALLESUTIL.OBJ"
	ampWind(m, -2147483647-1)
	shBox(sh, 7, 62, 252, 109)
	shPrint(sh, "Use the arrow keys to guide your raft through the rushing waters of the Columbia River.\r")
	shSpace(sh)
	ampWind(m, -2147483647-1) // 1015
	shBox(sh, 7, 62, 252, 109)
	shPrint(sh, "After passing the third direction sign, land your raft at the trail to the Willamette Valley.\r")
	shSpace(sh)
	ampDun(m, "RIVER.PCK", sh.pa, 16) // 1020
	ampDft(m, 7, 49152)
	dallesCst(m, 50800)
	ampDpb(m, 0, 50200)
	ampDpb(m, 1, 50400)
	ampDpb(m, 2, 50600)
	floatDrawStart(&flDrawn) // 1030
	// 110-115: the collision chirp, a one-tune buffer at 1153 (set 15): pitches
	// 21 down to 1, one unit each
	t := m.ram[1153:]
	t[0] = 1
	t[1] = 0
	t[2] = 4
	t[3] = 0
	a := 4
	for l := 21; l >= 1; l-- {
		t[postInc(&a)] = uint8(l)
		t[postInc(&a)] = 1
	}
	t[a] = 128
	ampDft(m, 15, 1153)
	sh.raftLanded = 0
}

func floatFrame(sh *Shell) int {
	floatDrawPass(sh.m, &sh.g.raft, &flDrawn)
	r := &sh.g.raft
	machAdvance(sh.m, uint64(266000+94000*uint32(r.fl[0]+r.fl[1])))
	return usr(sh.m, 3) // 1090
}

func floatHit(sh *Shell, r *Req) { // 800-810
	m := sh.m
	g := sh.g
	floatDrawPass(m, &g.raft, &flDrawn) // the pass drew before 1170
	// 740: a collision chirps four times (not the landing or "everyone died" boxes)
	if m.sound != 0 && (strncmp(r.text, "The raft has hit", 16) == 0 || strncmp(r.text, "The raft is destroyed", 21) == 0) {
		for s1 := 0; s1 <= 3; s1++ {
			ampPt(m, 1, -2147483647-1)
		}
	}
	ampWind(m, -2147483647-1)
	shBox(sh, 28, 40, 28+203, 40+30+9*r.nlines)
	shPrintf(sh, "%s\r", r.text)
	for l := 0; l < r.nlines; l++ {
		shPrintf(sh, "   %s\r", r.lines[l])
	}
	if r.nlines != 0 {
		ampTake(m, 0, 180, 279, 191, sh.sa)
	}
	shBoxDone(sh)
	ampPut(m, 0, 180, sh.sa)
	shRestore(sh)
	// 770: a rock that was hit is parked off the river, if anyone survived (760)
	if strncmp(r.text, "The raft has hit a rock.", 24) == 0 && g.raft.rock >= 0 {
		alive := 0
		for l := 0; l < g.np; l++ {
			alive += b2i(g.h1[l] != -2)
		}
		if alive != 0 {
			floatDrawHitRock(m, &g.raft)
		}
	}
}

func floatLand(sh *Shell) {
	m := sh.m
	floatDrawPass(m, &sh.g.raft, &flDrawn)
	floatDrawLanding(m, &sh.g.raft, floatDelay, sh) // 960, 900
	m.hpag = 0x40                                   // & & : POKE 230,64
	ampHook(m)
	shPrint(sh, "\r")
	ampDun(m, "L17.PCK", 12200, 16)
	ampWind(m, -2147483647-1)
	ampCo(m, 0, 170)
	shPrint(sh, "One moment please...\x03\r")
	shLoading(sh)
	ampRfl(m, "MS16.BIN", 1153)
	sh.raftLanded = 1
}

// ---------------------------------------------------------------------------
// WIN
// ---------------------------------------------------------------------------
var PL = [4]string{"", "s", "s", "en"} // PL$
var OCC = [2][2]string{{"carpenter", "doubled"}, {"farmer", "tripled"}}

func pad(out *string, v int, n int) {
	var t string
	var s string
	a2Str(float64(v), &s)
	t = csprintf(32, "%*s%s", n, "", s)
	*out = t[len(t)-n:]
}

// 610-622: the points table from row ZZ; pts are the displayed points.
func winTable(sh *Shell, s *Score, pts []int, zz int) {
	m := sh.m
	var a string
	var b string
	var k string
	ampCo(m, -2147483647-1, zz) // 610
	shPrintf(sh, "   %s%s in %s health", a2Str(float64(s.n[0]), &a), iif(s.n[0] > 1, " people", " person"), HEALTH[s.band])
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[0], 4)
	shPrintf(sh, "%s\r", b)
	shPrint(sh, "   1 wagon")
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[1], 4)
	shPrintf(sh, "%s\r", b)
	pad(&a, s.n[2], 4) // 615
	shPrintf(sh, "%s ox%s", a, PL[b2i(s.n[2] != 1)*3])
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[2], 4)
	shPrintf(sh, "%s\r", b)
	shPrintf(sh, "   %s spare wagon part%s", a2Str(float64(s.n[3]), &a), PL[b2i(s.n[3] != 1)]) // 616
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[3], 4)
	shPrintf(sh, "%s\r", b)
	pad(&a, s.n[4], 4)
	shPrintf(sh, "%s set%s of clothing", a, PL[b2i(s.n[4] != 1)])
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[4], 4)
	shPrintf(sh, "%s\r", b)
	pad(&a, s.n[5], 4) // 620
	shPrintf(sh, "%s bullet%s", a, PL[2*b2i(s.n[5] != 1)])
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[5], 4)
	shPrintf(sh, "%s\r", b)
	pad(&a, s.n[6], 4) // 621
	shPrintf(sh, "%s pounds of food", a)
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[6], 4)
	shPrintf(sh, "%s\r", b)
	shPrintf(sh, "     $%s cash", a2Money(int(math.Floor(s.cash*100+0.5)), &k))
	ampCo(m, 245, -2147483647-1)
	pad(&b, pts[7], 4)
	shPrintf(sh, "%s\r", b)
	sc := 0
	for l := 0; l <= 7; l++ {
		sc += pts[l]
	}
	shPrint(sh, "\r") // 622
	ampCo(m, 185, -2147483647-1)
	shPrint(sh, "Total:")
	ampCo(m, 237, -2147483647-1)
	pad(&b, sc, 5)
	shPrintf(sh, "%s\r\r\r", b)
}

func winArrive(sh *Shell) {
	m := sh.m
	g := sh.g
	s := &g.score
	// END.LIB:50080 unpacks the arrival picture when WIN doesn't follow FLOAT
	if sh.raftLanded == 0 {
		ampDun(m, "L17.PCK", 49152, 16)
	}
	sh.raftLanded = 0
	sh.common = 1
	sh.pa = 12200
	sh.sa = 15900
	ampDft(m, 15, 51944) // 100
	ampRfl(m, "MS17.BIN", 51944)
	ampBox(m, 0, 170, 279, 191, -2147483647-1) // 1005
	ampWind(m, -2147483647-1)                  // 601
	ampBox(m, 0, 160, 279, 180, 3)
	m.invflg = 0x3F
	ampCo(m, -2147483647-1, 162)
	shPrint(sh, "The Willamette Valley, Oregon\x03\r")
	shPrintf(sh, "%s %d, 18%d\x03\r", MONTH[int(g.mem[902])-1], int(g.mem[903]), int(g.mem[901]))
	m.invflg = 0xFF
	shSpaceTune(sh)
	ampWind(m, -2147483647-1) // 605
	shBox(sh, 14, 60, 253, 108)
	shPrint(sh, "Congratulations!  You have made it to Oregon!  Let's see how many points you have received.\r")
	shSpace(sh)
	shPrint(sh, "\f\r") // 606
	ampWind(m, -2147483647-1)
	z := "Points for arriving in Oregon"
	zw := int((float64(len(z))/2.0 + 0.5) * 8)
	ampBox(m, 139-zw, 0, 139+zw, 11, 3)
	m.invflg = 0x3F
	ampCo(m, -2147483647-1, 2)
	shPrintf(sh, "%s\x03\r", z)
	m.invflg = 0xFF
	shPrint(sh, "\r\r")
	var zz int
	var zy int
	ampGcp(m, nil, &zz)
	winTable(sh, s, s.pts[:], zz)
	ampGcp(m, nil, &zy) // 625
	ampDfw(m, 7, 20, zy, 259, 191-zy)
	ampWind(m, 7)
	if s.occupation > 1 {
		shPrintf(sh, "For going as a %s, your points are %s.\r", OCC[s.occupation-2][0], OCC[s.occupation-2][1])
		shSpace(sh)
		var pts [8]int
		for l := 0; l <= 7; l++ {
			pts[l] = s.pts[l] * s.occupation
		}
		ampWind(m, -2147483647-1)
		winTable(sh, s, pts[:], zz)
		ampGcp(m, nil, &zy)
		ampDfw(m, 7, 20, zy, 259, 191-zy)
		ampWind(m, 7)
	}
	shSpace(sh) // 630
}

// 200 + 2000-2020
func winToptenShow(sh *Shell, qualified int) {
	m := sh.m
	var hi TopTen
	shPrint(sh, "\f\r")
	ampWind(m, -2147483647-1)
	ampCo(m, 0, 89)
	shPrint(sh, "One moment please...\r")
	shLoading(sh)
	ampRfl(m, "FIRST.IMA", 8192)
	ampDft(m, 7, 8192)
	ampCst(m, 14848)
	toptenRead(sh.persist, hi[:])
	shPrint(sh, "\f\r") // 2000
	ampWind(m, -2147483647-1)
	ampImage(m, 5, 55, 0)
	m.sess.headed(m, "The Oregon Top Ten")
	ampCo(m, 10, 20)
	shPrint(sh, "Name\r")
	ampCo(m, 130, 20)
	shPrint(sh, "Points\r")
	ampCo(m, 210, 20)
	shPrint(sh, "Rating\r")
	shPrint(sh, "\r")
	ampGcp(m, nil, &sh.y5)         // ZZ
	ampDfw(m, 7, 20, 140, 230, 51) // 2015
	if qualified == 0 {
		var sc string
		ampCo(m, -2147483647-1, sh.y5) // 700
		for l := 0; l <= 9; l++ {
			var zx int
			var zy int
			ampGcp(m, &zx, &zy)
			for l1 := 0; l1 <= 2; l1++ {
				var z string
				if l1 == 1 {
					var t string
					t = csprintf(20, "  %s", hi[l][1])
					z = csprintf(24, "%s", a2Right(t, 4))
				} else {
					z = csprintf(24, "%.*s", 16, hi[l][l1])
				}
				ampCo(m, 139*b2i(l1 == 1)+189*b2i(l1 == 2), zy)
				shPrintf(sh, "%s\r", z)
			}
		}
		ampWind(m, 7)
		shPrintf(sh, "You have accumulated %s points.  This is not enough to qualify for the Oregon Top Ten.\r", a2Str(float64(sh.g.score.total), &sc))
		shSpace(sh)
		return
	}
	ampWind(m, 7) // 2020
	shPrint(sh, "Congratulations!  Type your name as you would like to see it on the Oregon Top Ten list.\r")
}

// 520-530
func winToptenName(sh *Shell, gRow int, hip *TopTen, out *string, max_ int) {
	m := sh.m
	hi := (*hip)[:]
	zz := sh.y5
	ampWind(m, -2147483647-1)
	ampCo(m, -2147483647-1, zz) // 700 with the new row blank
	for l := 0; l <= 9; l++ {
		var zx int
		var zy int
		ampGcp(m, &zx, &zy)
		for l1 := 0; l1 <= 2; l1++ {
			var z string
			v := func() string {
				if l == gRow {
					return ""
				}
				return hi[l][l1]
			}()
			if l1 == 1 {
				var t string
				t = csprintf(20, "  %s", v)
				z = csprintf(24, "%s", a2Right(t, 4))
			} else {
				z = csprintf(24, "%s", v)
			}
			ampCo(m, 139*b2i(l1 == 1)+189*b2i(l1 == 2), zy)
			shPrintf(sh, "%s\r", z)
		}
	}
	for { // 530
		ampWind(m, -2147483647-1)
		ampCo(m, -2147483647-1, zz+gRow*9)
		ampCel(m)
		shInp(sh, 15, "-AZ-az .'-", 1, out, max_)
		var t string
		ampCo(m, 139, zz+gRow*9)
		t = csprintf(20, " %s", hi[gRow][1])
		shPrint(sh, a2Right(t, 4))
		ampCo(m, 189, -2147483647-1)
		shPrintf(sh, "%s\r", hi[gRow][2])
		ampWind(m, 7)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		shPrint(sh, "Would you like to make any changes? ")
		if shYesno(sh) != 'Y' {
			return
		}
		*out = ""
	}
}
