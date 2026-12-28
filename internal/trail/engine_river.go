// Ported from OpenTrail src/engine/river.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// RIVER.LIB: the crossing decision and its outcome. Line numbers are RIVER.LIB's.
// The caller (OREGON TRAIL:3500-3505) shows CROSS.LIB's animation and the
// outcome box from g->ci, g->amsg and the loss list g->t / g->nt.

package trail

import (
	"math"
)

// 50150
func riverConditions(g *Game) {
	rc := RIVER[g.rc][:]
	// in Applesoft's arithmetic, as AR is (see trail.c 3240)
	// RD = INT((RC(RC,0) + AR * 2) * 10 + .5) / 10
	t := a2Add(rc[0], a2Mul(g.ar, a2Fac(2)))
	t = a2Add(a2Round(a2Mul(a2Round(t), a2Fac(10))), a2Fac(0.5))
	g.rd = a2Round(a2Div(a2Int(t), a2Fac(10)))
	g.rw = a2Int(a2Add(rc[1], a2Mul(15, a2Fac(g.ar)))) // RW = INT(RC(RC,1) + 15 * AR)
	g.rs = a2Round(a2Add(rc[2], a2Fac(g.ar)))          // RS = RC(RC,2) + AR
	g.rb = int(rc[3])
}

func setA(g *Game, s string) {
	g.amsg = csprintf(128, "%s", s)
}

// 50060: muddy bottom
func muddy(g *Game, ix float64) {
	setA(g, "It was a muddy crossing, but you did not get stuck.")
	if otRnd(g) < 0.4/ix {
		setA(g, "You become stuck in the mud.  Lose 1 day.")
		g.sd = 1
		g.sr = 0
		rest500(g)
		g.nt = 0
	}
}

// 50035-50075: ford. Returns F (1 = back to the choices).
func ford(g *Game, ix float64) int {
	g.nt = 0
	g.ci = 2
	setA(g, "You made the crossing successfully.")
	if g.rd < 2.5 {
		if g.rb == 1 {
			muddy(g, ix)
		} else if g.rb == 2 { // 50070-50075
			var a string
			a = csprintf(128, "It was a rough crossing, but you did not overturn.")
			if otRnd(g) < 0.16/ix {
				v := 0.1 + otRnd(g)*0.3
				lossItems(g, v)
				a = csprintf(128, "The wagon tipped over%s", iif(g.nt != 0, ".  You lose:", " but you did not lose anything."))
			}
			setA(g, a)
		}
		return 0
	}
	if g.rd < 3 { // 50037
		setA(g, "Your supplies got wet.  Lose 1 day.")
		g.sd = 1
		rest500(g)
		g.nt = 0
		return 0
	}
	lossItems(g, g.rd/10/ix) // 50040
	lossOxen(g, (g.rd-1)/10/ix)
	lossDrown(g, (g.rd-2.5)/10/ix)
	if g.nt != 0 {
		setA(g, "The river is too deep to ford.  You lose:")
	}
	return 0
}

// 50080-50095: caulk and float.
func caulk(g *Game, ix float64) int {
	g.nt = 0
	g.ci = 3
	if g.rd < 1.5 {
		otAsk(g, &Req{kind: REQ_RIVER_MSG, a: RIVER_MSG_FLOAT_SHALLOW})
		return 1
	}
	g.sd = 1 // 50085
	rest500(g)
	g.nt = 0
	setA(g, "You had no trouble floating the wagon across.")
	v := float64(b2i(g.rd > 2.5)) * (g.rs / 20) / ix
	if otRnd(g) < v {
		lossItems(g, (0.4+g.rs/25)/ix)
		lossDrown(g, (g.rs-3)/15/ix)
	}
	if g.nt != 0 {
		setA(g, "The wagon tipped over while floating.  You lose:")
	}
	return 0
}

// 50100-50125: ferry.
func ferry(g *Game) int {
	g.nt = 0
	if g.rd < 2.5 {
		otAsk(g, &Req{kind: REQ_RIVER_MSG, a: RIVER_MSG_FERRY_SHALLOW})
		return 1
	}
	x := int(math.Floor(otRnd(g)*5 + 2)) // 50101
	v := 500
	yes := otAsk(g, &Req{kind: REQ_FERRY_OFFER, a: x, x: 5})
	if yes != 0 && g.myCents < v { // 50105
		otAsk(g, &Req{kind: REQ_RIVER_MSG, a: RIVER_MSG_FERRY_NO_MONEY})
		return 1
	}
	if yes == 0 {
		return 1 // 50110
	}
	g.sr = 0 // 50115
	g.ci = 1
	g.myCents -= v
	g.sd = x
	g.x5 = 18
	rest4505(g)
	g.nt = 0
	setA(g, "The ferry got your party and wagon safely across.")
	p := 0.05*float64(b2i(g.rs > 5)) + 0.1*float64(b2i(g.rs > 10))
	if otRnd(g) < p { // 50120
		setA(g, "The ferry broke loose from moorings. You lose:")
		lossItems(g, 0.8)
		lossDrown(g, 0.2)
		lossOxen(g, 0.5)
		if g.nt == 0 {
			setA(g, "Some trouble in crossing but nothing was lost.")
		}
	}
	return 0
}

// 50130-50145: the Shoshoni guide (Snake River).
func guide(g *Game) int {
	x := int(math.Floor(otRnd(g)*2 + 2))
	has := b2i(!(g.inv[INV_CLOTHES] < float64(x)))
	if otAsk(g, &Req{kind: REQ_GUIDE_OFFER, a: x, b: has}) == 0 || has == 0 {
		return 1
	}
	g.inv[INV_CLOTHES] -= float64(x) // 50140
	v := iif(g.rd > 2.4, 2, 1)
	otAsk(g, &Req{kind: REQ_GUIDE_GO, a: v})
	g.nt = 0
	return func() int {
		if v == 1 {
			return ford(g, 5)
		}
		return caulk(g, 5)
	}()
}

func riverRun(g *Game) {
	g.sr = 0 // 50000
	g.rc = b2i(g.lm == 2) + 2*b2i(g.lm == 9) + 3*b2i(g.lm == 12)
	riverConditions(g)
	otAsk(g, &Req{kind: REQ_RIVER_INTRO}) // 50001-50005
	for {
		riverConditions(g) // 50010
		extra := int(RIVER[g.rc][5])
		f := iif(extra != 0, 1, 0)
		v := otAsk(g, &Req{kind: REQ_RIVER_MENU, a: extra}) // 50015
		if v == 4+f {
			otAsk(g, &Req{kind: REQ_RIVER_INFO}) // 50020
			continue
		}
		if v == 3+f { // 50025
			otAsk(g, &Req{kind: REQ_RIVER_CAMP})
			g.sr = 0
			g.sd = 1
			rest500(g)
			otAsk(g, &Req{kind: REQ_RIVER_CAMP_DATE})
			continue
		}
		v = v + b2i(v == 3)*b2i(extra == 2) // 50030
		g.nt = 0
		switch v {
		case 1:
			f = ford(g, 1)
		case 2:
			f = caulk(g, 1)
		case 3:
			f = guide(g)
		case 4:
			f = ferry(g)
		}
		if f == 0 {
			return
		}
	}
}
