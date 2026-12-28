// Ported from OpenTrail src/engine/finish.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The end of the trail: END.LIB (The Dalles and the handoff), FLOAT (the raft
// game) and WIN (points and the Top Ten). FLOAT and WIN are separate programs
// in the original, so they start from the memory handoff area alone.

package trail

import (
	"math"
)

// ---------------------------------------------------------------------------
// END.LIB
// ---------------------------------------------------------------------------
// 50000-50040 at The Dalles (from OREGON TRAIL:2100).
func endLib(g *Game) {
	for first := 1; ; first = 0 {
		if otAsk(g, &Req{kind: REQ_DALLES, a: first}) == 1 {
			endHandoff(g) // 50010
			return
		}
		// 50015-50020: the toll, $5 plus 50 cents per ox (rounded).
		v := 500 + int(math.Floor(g.inv[INV_OXEN]+0.5))*50
		yes := otAsk(g, &Req{kind: REQ_BARLOW_ASK, x: float64(v) / 100.0})
		if yes != 0 && g.myCents > v {
			g.myCents -= v
			otAsk(g, &Req{kind: REQ_BARLOW_PAID})
			return
		}
		if yes != 0 && g.myCents < v {
			otAsk(g, &Req{kind: REQ_BARLOW_NO_CASH}) // 50030
		}
		// 50040: back to the choice (exact change lands here too)
	}
}

// 50050-50080: state into the handoff area, then FLOAT or WIN.
func endHandoff(g *Game) {
	L := 50050
	poke(g, 900, float64(g.np), L)
	poke(g, 901, float64(g.ay-1800), L)
	poke(g, 902, float64(g.am), L)
	poke(g, 903, float64(g.ad), L)
	poke(g, 909, g.inv[INV_OXEN]+0.5, L)
	f := g.inv[INV_FOOD]
	poke(g, 906, f-math.Floor(f/256)*256, L)
	poke(g, 907, math.Floor(f/256), L)
	poke(g, 908, g.inv[INV_CLOTHES], L)
	f = g.inv[INV_BULLETS]
	poke(g, 904, f-math.Floor(f/256)*256, L)
	poke(g, 905, math.Floor(f/256), L)
	poke(g, 916, math.Floor(g.h/35), L)
	z := 1920 // 50060
	for l := 0; l <= g.np-1; l++ {
		for c := g.name[l]; at(c, 0) != 0; c = c[1:] {
			poke(g, postInc(&z), float64(at(c, 0)), 50060)
		}
		poke(g, postInc(&z), 0, 50060)
	}
	for l := 5; l <= 7; l++ {
		poke(g, 905+l, g.inv[l], 50070)
	}
	dollars := g.myCents / 100
	poke(g, 913, float64(dollars%256), 50070)
	poke(g, 914, float64(dollars/256), 50070)
	poke(g, 917, float64(g.myCents%100)+0.5, 50070)
	if g.lm == 16 {
		floatRun(g)
	}
	winRun(g)
}

// ---------------------------------------------------------------------------
// FLOAT
// ---------------------------------------------------------------------------
func raftBox(r *Raft) { // 1110 / 1170
	r.x = 84 + 8*r.hp
	r.y = 5*r.hp - 6
	r.x1 = r.x + 6
	r.y1 = r.y + 18
	r.x2 = r.x + 26
	r.y2 = r.y + 25
}

// 200: box test; ROCK keeps the rock index on a hit, -1 on a miss.
func rockTest(r *Raft, z int) {
	r.x3 = int(r.rx[z]) + 11
	r.y3 = int(r.ry[z]) + 1
	r.x4 = r.x3 + 20
	r.y4 = r.y3 + 6
	r.rock = z
	r.col = 1
	if r.x2 < r.x3 || r.x1 > r.x4 || r.y1 > r.y4 || r.y2 < r.y3 {
		r.col = 0
		r.rock = -1
	}
}

// 300: a rock enters from the bottom (13%) or the left edge.
func rockSpawn(g *Game, z int) {
	r := &g.raft
	r.fl[z] = 1
	n := int(math.Floor(100*otRnd(g) + 1))
	if n < 14 {
		r.ry[z] = 175
		r.rx[z] = math.Floor(10 * otRnd(g))
		return
	}
	r.rx[z] = 0
	r.ry[z] = 50 + math.Floor(120*otRnd(g)+1)
}

func raftStart(g *Game) { // 1030-1060
	r := &g.raft
	*r = Raft{}
	r.dir = -1
	r.hp = 16
	r.tc = 0
	r.lp = r.hp
	r.rock = -1
	r.col = 0
	r.x = 84 + 8*r.hp
	r.y = 5*r.hp - 6
	r.x1 = r.x
	r.y1 = r.y
	r.x2 = r.x + 35
	r.y2 = r.y + 25
	r.nr = -1
}

// 1070-1170, one pass. key is USR(3): 136/139 left/up, 149/138 right/down.
func raftTick(g *Game, key int) int {
	r := &g.raft
	r.tc += 1 // 1070
	// IF NOT FL(0) AND INT(100*RND(1)+1) <= RF: Applesoft draws RND either way
	n0 := int(math.Floor(100*otRnd(g) + 1))
	if r.fl[0] == 0 && n0 <= 15 {
		rockSpawn(g, 0)
	}
	n1 := int(math.Floor(100*otRnd(g) + 1)) // 1075
	if r.fl[1] == 0 && n1 <= 15 {
		rockSpawn(g, 1)
	}
	for z := 0; z < 2; z++ { // 1080-1085
		if r.fl[z] != 0 {
			r.rx[z] += 8
			r.ry[z] -= 4
		}
	}
	if r.hp > 0 && (key == 136 || key == 139) {
		r.dir -= 1
		if r.dir < -1 {
			r.dir = -1
		}
	}
	if r.hp < 17 && (key == 149 || key == 138) {
		r.dir += 1
		if r.dir > 1 {
			r.dir = 1
		}
	}
	if r.dir != 0 { // 1110 + 400
		r.hp += r.dir
		r.col = 0
		if r.hp < 1 || r.hp > 16 {
			r.col = 1
			r.dir = -r.dir
		}
		raftBox(r)
	}
	if r.tc > 205 && r.hp == 17 {
		return RAFT_LANDED // 1115
	}
	if r.tc > 225 {
		return RAFT_MISSED // 1116
	}
	if r.col == 0 && r.fl[0] != 0 {
		rockTest(r, 0) // 1120
	}
	if r.col == 0 && r.fl[1] != 0 {
		rockTest(r, 1) // 1130
	}
	if r.hp != r.lp {
		r.lp = r.hp // 1140
	}
	if r.tc == 97 || r.tc == 157 {
		r.fl[2] = 0 // 1144
	}
	if r.tc == 60 || r.tc == 120 || r.tc == 170 {
		r.fl[2] = 1
		r.sx = 62
		r.sy = 189
	}
	if r.tc == 175 {
		r.fl[3] = 1
		r.tx = -8
		r.ty = 218
	}
	if r.fl[2] != 0 {
		r.sx += 6 // 1148 (drawn before the move)
		r.sy -= 3
	}
	if r.fl[3] != 0 {
		r.tx += 6
		r.ty -= 3
	}
	for z := 1; z >= 0; z-- { // 1160-1165: 600
		if r.fl[z] != 0 && !(r.rx[z] < 240 && r.ry[z] > 10) {
			r.fl[z] = 0
		}
	}
	return iif(r.col != 0, RAFT_HIT, RAFT_GO) // 1170
}

// 700-770: the collision; returns with the survivors, or ends the game.
func raftHit(g *Game) {
	r := &g.raft
	var a string
	g.nt = 0
	if r.rock == -1 {
		a = csprintf(96, "The raft has hit the shore.")
		lossDrown(g, 0.15)
		lossOxen(g, 0.3)
		lossItems(g, 0.5)
	} else {
		a = csprintf(96, "The raft has hit a rock.")
		r.fl[r.rock] = 0
		lossDrown(g, 0.6)
		lossOxen(g, 0.6)
		lossItems(g, 0.7)
	}
	z := iif(g.nt != 0, "  You have lost:", "") // 720
	if g.nt > 9 {                               // 730
		a = csprintf(96, "The raft is destroyed, everything has been lost.")
		g.np = 0
		z = ""
		g.nt = 0
	}
	a += z // 750
	otAsk(g, &Req{kind: REQ_RAFT_HIT, text: a, lines: g.t[:], nlines: g.nt})
	top := g.np - 1
	for l := 0; ; l++ { // FOR L = 0 TO NP - 1
		if g.h1[l] == -2 {
			g.h1[l] = -1
			g.np -= 1
			g.name[l] = g.name[iif(g.np < 0, 0, g.np)]
		}
		if l+1 > top {
			break
		}
	}
	if g.np == 0 { // 760
		g.nt = 0
		otAsk(g, &Req{kind: REQ_RAFT_HIT, text: "Everyone in the party has died."})
		gameOver(g, OUTCOME_DIED)
	}
}

func finishFloatLand(g *Game) { // 900-910
	otAsk(g, &Req{kind: REQ_RAFT_LAND})
	poke(g, 900, float64(g.np), 910)
	poke(g, 909, g.inv[INV_OXEN], 910)
	f := g.inv[INV_FOOD]
	poke(g, 906, f-math.Floor(f/256)*256, 910)
	poke(g, 907, math.Floor(f/256), 910)
	poke(g, 908, g.inv[INV_CLOTHES], 910)
	f = g.inv[INV_BULLETS]
	poke(g, 904, f-math.Floor(f/256)*256, 910)
	poke(g, 905, math.Floor(f/256), 910)
	for l := 5; l <= 7; l++ {
		poke(g, 905+l, g.inv[l], 910)
	}
}

func floatRun(g *Game) {
	// 110-150: a new program; only the handoff area survives.
	g.np = peek(g, 900)
	g.am = peek(g, 902)
	g.ad = peek(g, 903)
	g.ay = peek(g, 901)
	for l := 0; l < 5; l++ {
		g.h1[l] = 0
		g.h2[l] = 0
		g.name[l] = ""
	}
	for l := 3; l <= 7; l++ {
		g.inv[l] = float64(peek(g, 905+l))
	}
	g.inv[INV_FOOD] = float64(peek(g, 906) + 256*peek(g, 907))
	g.inv[INV_OXEN] = float64(peek(g, 909))
	g.inv[INV_BULLETS] = float64(peek(g, 904) + 256*peek(g, 905))
	z := 1920
	for l := 0; l <= g.np-1; l++ {
		k := 0
		for a := z; a <= 2047; a++ {
			if peek(g, a) == 0 {
				z = a + 1
				break
			}
			if k < 16-1 {
				setAt(&g.name[l], postInc(&k), uint8(peek(g, a)))
			}
		}
		setAt(&g.name[l], k, 0)
	}
	otAsk(g, &Req{kind: REQ_RAFT_INTRO}) // 1010-1020
	raftStart(g)
	for {
		key := otAsk(g, &Req{kind: REQ_RAFT_FRAME})
		st := raftTick(g, key)
		if st == RAFT_LANDED {
			break
		}
		if st == RAFT_MISSED { // 950-960
			g.nt = 0
			lossItems(g, 0.5)
			if g.nt != 0 {
				otAsk(g, &Req{kind: REQ_RAFT_HIT, text: "The raft has missed the landing.  You have lost:", lines: g.t[:], nlines: g.nt})
			}
			g.raft.hp = 17
			break
		}
		if st == RAFT_HIT { // 1170
			raftHit(g)
			g.raft.col = 0
			raftBox(&g.raft)
		}
	}
	finishFloatLand(g)
}

// ---------------------------------------------------------------------------
// WIN
// ---------------------------------------------------------------------------
func scoreCompute(g *Game) {
	s := &g.score
	*s = Score{}
	s.band = peek(g, 916)
	s.occupation = peek(g, 915)
	s.n[0] = peek(g, 900) // 130
	s.pts[0] = s.n[0] * (500 - 100*s.band)
	s.n[1] = 1
	s.pts[1] = 50
	s.n[2] = peek(g, 909)
	s.pts[2] = s.n[2] * 4
	s.n[3] = peek(g, 910) + peek(g, 911) + peek(g, 912)
	s.pts[3] = s.n[3] * 2
	s.n[4] = peek(g, 908) // 140
	s.pts[4] = s.n[4] * 2
	s.n[5] = peek(g, 904) + peek(g, 905)*256
	s.n[6] = peek(g, 906) + peek(g, 907)*256
	s.cash = float64(peek(g, 913)+peek(g, 914)*256) + float64(peek(g, 917))/100.0
	s.pts[6] = s.n[6] / 25
	s.pts[7] = int(math.Floor(s.cash / 5))
	s.pts[5] = s.n[5] / 50
	for l := 0; l <= 7; l++ {
		s.base += s.pts[l] // 305
	}
	s.total = s.base * iif(s.occupation > 1, s.occupation, 1) // 625
	s.rating = b2i(s.total < 6000) + b2i(s.total < 3000)      // 630
	s.row = -1
}

func winRun(g *Game) {
	scoreCompute(g)
	otAsk(g, &Req{kind: REQ_ARRIVE}) // 600-630
	var hi TopTen
	toptenRead(g.persist, hi[:]) // 205
	s := &g.score
	f := b2i(a2Val(hi[9][1]) < float64(s.total)) // 405
	otAsk(g, &Req{kind: REQ_TOPTEN_SHOW, a: f})  // 2000-2020
	if f != 0 {                                  // 500-540
		row := 0
		for l := 9; l >= 1; l-- {
			if float64(s.total) > a2Val(hi[l][1]) {
				copy(hi[l][:], hi[l-1][:])
			}
			if float64(s.total) <= a2Val(hi[l][1]) {
				row = l
				break
			}
		}
		name := ""
		hi[row][2] = ""
		setAt(&hi[row][1], 0, at(hi[row][2], 0))
		setAt(&hi[row][0], 0, at(hi[row][1], 0)) // 520
		a2Str(float64(s.total), &hi[row][1])
		hi[row][2] = csprintf(16, "%s", RATING[s.rating])
		otAsk(g, &Req{kind: REQ_TOPTEN_NAME, a: row, out: &name, outlen: 15, data: &hi})
		hi[row][0] = csprintf(16, "%s", name)
		a2Str(float64(s.total), &hi[row][1])
		hi[row][2] = csprintf(16, "%s", RATING[s.rating])
		toptenWrite(g.persist, hi[:])
		s.row = row
		otAsk(g, &Req{kind: REQ_SAVE, a: 1})
	}
	gameOver(g, OUTCOME_ARRIVED) // 1030
}
