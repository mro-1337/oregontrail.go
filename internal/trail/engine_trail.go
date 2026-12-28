// Ported from OpenTrail src/engine/trail.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// OREGON TRAIL (the main program) with the overlays it appends:
// PACE, RATION, TALK, BUY, TRADE, HUNT, PART, LF, TOMB, FLIP.
// Line numbers in comments are OREGON TRAIL's unless another file is named.

package trail

import (
	"math"
)

// ---------------------------------------------------------------------------
// Message boxes
// ---------------------------------------------------------------------------
// 700: a box that stays up (F9 clears it the next day, 3170).
func trailBox700(g *Game, text string, art int) {
	otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_TOAST, b: art, text: text})
}

// 710: box, wait, restore. G (the box's row offset) is passed in c.
func box710(g *Game, text string, art int, goff int) {
	otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_BOX, b: art, c: goff, text: text})
	ret := otAsk(g, &Req{kind: REQ_EVENT_END, a: EV_BOX})
	if g.b == 0 {
		g.b = b2i(ret != 0 && g.sd == 0)
	}
}

// 900: text and the loss lines T$(0..Z-1).
func listBox(g *Game, text string) {
	otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_LIST, text: text, lines: g.t[:], nlines: g.nt})
	g.b = otAsk(g, &Req{kind: REQ_EVENT_END, a: EV_LIST})
}

// 550-570: "A$.  Lose n day(s)." and the lost days run as rest days.
func loseDays(g *Game, a string, z int, art int) {
	var v string
	var num string
	xx := int(math.Floor(otRnd(g)*float64(z) + 1))
	v = csprintf(96, "%s.  Lose %s day%s.", a, a2Str(float64(xx), &num), iif(xx > 1, "s", ""))
	otAsk(g, &Req{kind: REQ_GOSUB, a: 355})
	otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_LOSE_DAYS, b: art, text: v})
	g.sd = xx
	rest500(g)
	otAsk(g, &Req{kind: REQ_GOSUB, a: 400})
	ret := otAsk(g, &Req{kind: REQ_EVENT_END, a: EV_LOSE_DAYS})
	otAsk(g, &Req{kind: REQ_GOSUB, a: 350})
	g.b = ret
}

// ---------------------------------------------------------------------------
// Rest days
// ---------------------------------------------------------------------------
// 500: event penalties. D and P are parked so the days neither move nor tire.
func rest500(g *Game) {
	if g.sd == 0 {
		return
	}
	zx := g.d
	zy := g.m
	di := g.p
	g.d = 0
	g.p = 0
	for k1 := 1; k1 <= g.sd; k1++ {
		otAsk(g, &Req{kind: REQ_GOSUB, a: 500}) // INVERSE: GOSUB 3100
		day3100(g)
	}
	g.sd = 0
	g.d = zx
	g.m = zy
	g.inv[INV_FOOD] = g.pf
	g.p = di
}

// 4505: rest from the menu (X5 = 9) or waiting for the ferry (X5 = 18).
func rest4505(g *Game) {
	if g.sd == 0 {
		return
	}
	g.f9 = 0
	jq := g.p
	zx := g.d
	zy := g.m
	g.p = 0
	g.d = 0
	for k1 := 1; k1 <= g.sd; k1++ {
		day3100(g)
		otAsk(g, &Req{kind: REQ_REST_DATE, a: g.x5})
	}
	g.sd = 0
	g.d = zx
	g.m = zy
	g.p = jq
}

// ---------------------------------------------------------------------------
// Party
// ---------------------------------------------------------------------------
// 11500-11505: pick "someone". The leader only when alone.
func pick(g *Game) int {
	z := int(math.Floor(otRnd(g) * float64(g.np)))
	for guard := 0; guard < 1000; guard++ {
		z = (z + 1) * b2i(z < g.np-1)
		if !(g.h1[z] < 0) {
			break
		}
	}
	return z + b2i(g.np > 1)*b2i(z == 0)
}

// TOMB.LIB:50000-50040, reached through 8000 (which then runs 650).
func death(g *Game, q int) {
	if g.h > 105 {
		g.h = 105
	}
	g.np = g.np - 1
	g.h1[q] = g.h1[g.np]
	g.h1[g.np] = -1
	g.h2[q] = g.h2[g.np]
	var z string
	z = g.name[q]
	g.name[q] = g.name[g.np]
	g.name[g.np] = z
	if g.np != 0 {
		return
	}
	// 50010: the whole party is gone.
	g.np = q
	epitaph := ""
	otAsk(g, &Req{kind: REQ_TOMB_FINAL, text: g.name[q], out: &epitaph, outlen: 30})
	tombWrite(g, epitaph)              // 50035
	otAsk(g, &Req{kind: REQ_ALL_DEAD}) // 50040
	gameOver(g, OUTCOME_DIED)
}

func death8000(g *Game, q int) {
	death(g, q)
	recompute(g)
}

// 21000: no oxen.
func oxenCheck(g *Game) {
	if g.inv[INV_OXEN] == 0 {
		otAsk(g, &Req{kind: REQ_NO_OXEN})
		g.b = 2
	}
}

// ---------------------------------------------------------------------------
// Loss lists (RIVER.LIB / FLOAT 50175-50260, LF.LIB 53000)
// ---------------------------------------------------------------------------
func addLine(g *Game, s string) {
	if g.nt < 12 {
		g.t[g.nt] = csprintf(48, "%.*s", 48-1, s)
	}
	g.nt++
}

func addQty(g *Game, item int, qty float64, tradeRules int) {
	var name string
	var num string
	var line string
	a2ItemName(item, qty, tradeRules, &name, 40)
	line = csprintf(64, "%s %s", a2Str(qty, &num), name)
	addLine(g, line)
}

// 50205: each of clothing .. food held is hit with probability V.
func lossItems(g *Game, v float64) {
	for l := 3; l <= 8; l++ {
		x := g.inv[l]
		hit := b2i(otRnd(g) < v) // both sides of AND are evaluated
		if x != 0 && hit != 0 {
			y := math.Floor(otRnd(g)*x + 1)
			g.inv[l] = x - y
			addQty(g, l, y, 0)
		}
	}
}

// 50185: each ox is lost with probability V.
func lossOxen(g *Game, v float64) {
	x := g.inv[INV_OXEN]
	y := 0
	if x == 0 {
		return
	}
	for l := float64(1); ; l++ { // FOR L = 1 TO X runs at least once
		if otRnd(g) < v {
			y++
		}
		if l+1 > x {
			break
		}
	}
	if y != 0 {
		var line string
		var num string
		line = csprintf(48, "%s oxen", a2Str(float64(y), &num))
		if y == 1 {
			setAt(&line, len(line)-2, 0) // "1 ox"
		}
		addLine(g, line)
		g.inv[INV_OXEN] = x - float64(y)
		if g.inv[INV_OXEN] < 0 {
			g.inv[INV_OXEN] = 0
		}
	}
}

// 50175: members drown with probability V; the leader only when alone.
func lossDrown(g *Game, v float64) {
	for l := b2i(g.np > 1); ; l++ {
		if otRnd(g) < v {
			var line string
			line = csprintf(48, "%s (drowned)", g.name[l])
			addLine(g, line)
			g.h1[l] = -2
			v = v * float64(b2i(g.nt < 11))
		}
		if l+1 > g.np-1 {
			break
		}
	}
}

// ---------------------------------------------------------------------------
// Random events (10000-11420)
// ---------------------------------------------------------------------------
func illness10300(g *Game) {
	if g.sd == 0 {
		otAsk(g, &Req{kind: REQ_GOSUB, a: 355})
	}
	g.hr = 20
	v := int(math.Floor(otRnd(g)*6)) + 3
	z := pick(g)
	var msg string
	if g.h1[z] != 0 {
		msg = csprintf(64, "%s has died.", g.name[z])
		g.h1[z] = -1
		box710(g, msg, ART_NONE, 20)
		death8000(g, z)
		if g.sd == 0 {
			otAsk(g, &Req{kind: REQ_GOSUB, a: 400})
		}
		return
	}
	msg = csprintf(64, "%s has %s.", g.name[z], ILLNESS[v]) // 10310
	box710(g, msg, ART_NONE, 20)
	g.h1[z] = float64(v)
	g.h2[z] = 10
	if g.sd == 0 {
		otAsk(g, &Req{kind: REQ_GOSUB, a: 400})
	}
}

// PART.LIB:42000-42100
func brokenPart(g *Game) {
	part := STORE_UNIT[g.b-2]
	var msg string
	yes := otAsk(g, &Req{kind: REQ_PART_ASK, a: g.b})
	lucky := b2i(otRnd(g) < 0.5)
	if yes != 0 && lucky != 0 {
		msg = csprintf(128, "You were able to repair the wagon %s.", part)
		g.b = otAsk(g, &Req{kind: REQ_PART_MSG, a: PART_MSG_REPAIRED, text: msg})
		return
	}
	a := iif(yes != 0, "were unable to", "did not")
	msg = csprintf(128, "You %s repair the broken wagon %s.  You must replace it with a spare part.", a, part)
	z := g.inv[g.b]
	if z != 0 {
		g.inv[g.b] = z - 1
		g.b = otAsk(g, &Req{kind: REQ_PART_MSG, a: PART_MSG_SPARE, text: msg})
		return
	}
	otAsk(g, &Req{kind: REQ_PART_MSG, a: PART_MSG_NO_SPARE, text: msg})
	msg = csprintf(128, "Since you don't have a spare %s, you must trade for one.", part)
	otAsk(g, &Req{kind: REQ_PART_MSG, a: PART_MSG_TRADE, text: msg})
}

// LF.LIB:50000 fire
func trailFire(g *Game) {
	g.nt = 0
	for y := 3; y <= 7; y++ {
		yy := g.inv[y]
		hit := b2i(otRnd(g) < 0.5)
		if hit != 0 && yy != 0 {
			x := math.Floor(otRnd(g)*yy + 1)
			g.inv[y] = yy - x
			addQty(g, y, x, 0)
		}
	}
	yy := g.pf
	hit := b2i(otRnd(g) < 0.5) // IF YY AND RND(1) < .5: both evaluated
	if yy != 0 && hit != 0 {
		x := math.Floor(otRnd(g)*yy + 1)
		g.pf = yy - x
		g.inv[INV_FOOD] = g.pf
		addQty(g, 8, x, 0)
	}
}

// LF.LIB:51000 abandoned wagon
func abandoned(g *Game, a *string, n int) {
	g.nt = 0
	for y := 3; y <= 7; y++ {
		if otRnd(g) < 0.5 {
			x := math.Floor(otRnd(g)*3 + 1)
			x = x + x*float64(b2i(y == 4))*20
			if y < 5 || g.inv[y]+x < 4 {
				g.inv[y] += x
				addQty(g, y, x, 0)
			}
		}
	}
	*a = csprintf(n, "You find an abandoned wagon%s", iif(g.nt != 0, " with the following:", ", but it is empty."))
}

// LF.LIB:52000 thief
func thief(g *Game, a *string, n int) {
	g.inv[INV_FOOD] = g.pf
	g.nt = 0
	y := int(math.Floor(otRnd(g)*4)) + 2
	y = y + 3*b2i(y == 5)
	yy := g.inv[y]
	if yy != 0 {
		x := float64(100*b2i(yy > 100)) + yy*float64(b2i(yy < 101))
		x = math.Floor(otRnd(g)*x + 1)
		g.inv[y] = yy - x
		g.pf = g.pf - x*float64(b2i(y == 8))
		addQty(g, y, x, 0)
		if g.inv[y] < 0 {
			g.inv[y] = 0
		}
	}
	// 52020: the money branch needs Y = 0, which the draw never produces.
	*a = csprintf(n, "A thief comes during the night and steals %s.", func() string {
		if g.nt != 0 {
			return g.t[0]
		}
		return ""
	}())
	g.t[0] = "" // 52030: T$(0) = "", yet Z stays 1
	recompute(g)
}

func event(g *Game, k int) {
	var msg string
	switch k {
	case 0: // 10000
		loseDays(g, "Snow bound", 10, ART_SNOW)
		otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
	case 1: // 10100
		if g.tm > 2 {
			z := pick(g)
			msg = csprintf(128, "%s has %s.", g.name[z], ILLNESS[2])
			g.h1[z] = 2
			g.h2[z] = 10
			box710(g, msg, ART_NONE, 0)
		}
	case 2: // 10200 does not exist
	case 3:
		illness10300(g)
	case 4: // 10400
		if otAsk(g, &Req{kind: REQ_GRAVE_ASK}) != 0 {
			var name string
			var ep string
			tombRead(g, g.ln, &name, &ep)
			otAsk(g, &Req{kind: REQ_GRAVE_SHOW, text: name, text2: ep})
			g.sr = 0
			otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
		}
		// 10410 / 450: the next tombstone on this leg.
		g.dl = -1
		for l4 := 0; l4 <= 1; l4++ {
			if g.sn == g.snRec[l4] && g.dl < g.ml[l4] && g.ml[l4] < g.d {
				g.ln = l4
				g.dl = g.ml[l4]
			}
		}
	case 5: // 10500
		g.pf += 30
		box710(g, "Indians help find food.", ART_NONE, 0)
	case 6: // 10600-10605
		if g.tm == 2 || g.tm == 3 {
			break
		}
		z := "thunderstorm"
		art := ART_STORM
		g.ar = a2Round(a2Add(g.ar, a2Fac(1)))
		if g.tm < 2 {
			z = "blizzard"
			art = ART_BLIZZARD
			g.ar = a2Round(a2Sub(g.ar, a2Fac(1)))
			g.as = a2Round(a2Add(g.as, a2Fac(8)))
		}
		msg = csprintf(128, "Severe %s", z)
		loseDays(g, msg, 1, art)
	case 7: // 10700-10705
		if g.lm > 11 && g.tm < 5 {
			if otRnd(g) > 0.5 {
				loseDays(g, "Heavy fog", 1, ART_NONE)
			} else {
				box710(g, "Heavy fog", ART_NONE, 0)
			}
		}
		if g.lm <= 11 && g.tm > 4 {
			box710(g, "Hail storm.", ART_HAIL, 0)
		}
	case 8: // 10800-10830
		if otRnd(g) < 0.33 {
			g.b = int(math.Floor(otRnd(g)*3)) + 5
			brokenPart(g)
			g.sd = 1
			rest500(g)
			if g.b == 0 {
				otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
			}
			break
		}
		if otRnd(g) < 0.5 { // 10830
			z := pick(g)
			v := int(math.Floor(otRnd(g) * 2))
			g.h1[z] = float64(v)
			g.h2[z] = 30
			msg = csprintf(128, "%s has %s.", g.name[z], ILLNESS[v])
			box710(g, msg, ART_NONE, 0)
			break
		}
		g.inv[INV_OXEN] -= 0.5 // 10820
		msg = csprintf(128, "One of the oxen %s", iif(g.inv[INV_OXEN] == math.Floor(g.inv[INV_OXEN]), "has died.", "is injured."))
		box710(g, msg, ART_NONE, 0)
		recompute(g)
		oxenCheck(g)
	case 9: // 10900
		loseDays(g, iif(otRnd(g) < 0.5, "Wrong trail", "Lose trail"), 5, ART_NONE)
	case 10: // 11000-11010
		if otRnd(g) < 0.5 {
			box710(g, "Rough trail", ART_NONE, 0)
			g.hr = 10
		} else {
			loseDays(g, "Impassible trail", 10, ART_NONE)
		}
	case 11: // 11100
		g.pf += 20
		box710(g, "Find wild fruit.", ART_FRUIT, 0)
		otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
	case 12: // 11200-11275
		r := int(math.Floor(otRnd(g) * 3))
		if r == 1 {
			z := pick(g)
			msg = csprintf(128, "%s is lost", g.name[z])
			loseDays(g, msg, 5, ART_NONE)
		} else if r == 2 {
			loseDays(g, "Ox wanders off", 3, ART_NONE)
		} else {
			trailFire(g) // 11205-11210
			if g.nt > 0 {
				otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_LIST, b: ART_FIRE, text: "A fire in the wagon results in loss of:", lines: g.t[:], nlines: g.nt})
				g.b = otAsk(g, &Req{kind: REQ_EVENT_END, a: EV_LIST})
				otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
			}
		}
	case 13: // 11300-11370
		var a string
		if otRnd(g) < 0.5 {
			thief(g, &a, 96)
			if g.nt != 0 {
				otAsk(g, &Req{kind: REQ_EVENT_SHOW, a: EV_LIST, b: ART_THIEF, text: a, lines: g.t[:], nlines: g.nt})
				g.b = otAsk(g, &Req{kind: REQ_EVENT_END, a: EV_LIST})
			}
			oxenCheck(g)
		} else {
			abandoned(g, &a, 96)
			listBox(g, a)
		}
	case 14: // 11400-11420
		g.f9 = 1
		if otRnd(g) < 0.2 {
			g.hr = 20
			trailBox700(g, "Bad water", ART_NONE)
			break
		}
		if otRnd(g) < 0.5 {
			g.hr = 10
			trailBox700(g, "Very little water", ART_NONE)
			break
		}
		trailBox700(g, "Inadequate grass", ART_NONE)
	}
}

// ---------------------------------------------------------------------------
// The day (3100-3499)
// ---------------------------------------------------------------------------
// 800: Return during travel opens the menu.
func poll800(g *Game) {
	if g.sd != 0 {
		return
	}
	if otAsk(g, &Req{kind: REQ_POLL}) != 0 {
		g.inv[INV_FOOD] = g.pf
		menu4000(g)
		g.pf = g.inv[INV_FOOD]
		otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
	}
}

func day3100(g *Game) {
	for { // FOR L0 = 1 TO 1
		climate(g, &g.qt, &g.qp) // 3100
		if g.sd == 0 {
			poll800(g)
		}
		if g.h > 139 {
			g.h = 139 // 3150
		}
		g.re[0] = float64(b2i(g.as > 30)) // 3160
		g.re[14] = 0.5 * float64(b2i(g.ar < 0.1))
		g.re[3] = 0.01 + g.h/1500
		g.re[4] = float64(b2i(g.d < g.dl))
		g.re[5] = 0.05 * float64(b2i(g.pf == 0))
		g.re[6] = float64(b2i(g.w > 7)) + 0.15*float64(b2i(g.tm < 2))
		if g.f9 != 0 {
			otAsk(g, &Req{kind: REQ_GOSUB, a: 350}) // 3170
			g.f9 = 0
		}
		g.hr = 0 // 3180
		if g.sd == 0 {
			for l8 := 0; l8 <= 14; l8++ {
				if otRnd(g) < g.re[l8] {
					otAsk(g, &Req{kind: REQ_GOSUB, a: 3180}) // & WIND: NORMAL: & DFT,7,52200
					event(g, l8)
					otAsk(g, &Req{kind: REQ_GOSUB, a: 3181}) // INVERSE
					if g.b > 0 {
						menu4000(g)
						otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
						l8 = 20
					}
				}
			}
			otAsk(g, &Req{kind: REQ_GOSUB, a: 3190}) // & CST: & DFT,7,49152: & WIND
			poll800(g)
		}
		g.h0 = 0 // 3200
		for l := 0; l <= 4; l++ {
			if g.h1[l] > 0 {
				g.h2[l] -= 1
				g.h0 += 1
				if g.h2[l] < 1 {
					g.h1[l] = 0
				}
			}
		}
		if otRnd(g) < 0.5 { // 3205
			t := int(g.qt + math.Floor(otRnd(g)*41))
			g.pp = b2i(otRnd(g) < g.qp)
			g.w = int(math.Floor(float64(t+10) / 20.0))
			g.tm = g.w
		}
		g.tr = 0 // 3206
		g.ts = 0
		if g.pp != 0 {
			z := b2i(otRnd(g) < 0.3)
			g.w = 6 + z + z
			g.tr = a2Round(a2Add(a2Fin(".2"), a2Mul(a2Fin(".6"), a2Fac(float64(z))))) // TR = .2 + .6 * Z
			if g.tm < 2 {
				g.w += 1
				g.ts = a2Round(a2Mul(8, a2Fac(g.tr)))
				g.tr = 0
			}
		}
		zt := float64(g.tm - 3) // 3207
		if zt < 0 {
			zt = float64(2 - g.tm)
		}
		zc := float64(5-g.tm-g.tm) - g.op // 3210
		if zc < 0 {
			zc = 0
		}
		x := b2i(zc > 0.5)
		y := b2i(g.pf == 0) // 3215
		zf := iif[float64](y != 0, 8, g.f0)
		zp := float64(b2i(g.w > 5) + b2i(g.w > 7) + g.p + g.p) // 3220
		z := func() float64 {
			if x != 0 || y != 0 {
				return g.fs + 0.8
			}
			return g.fs * 0.5
		}() // 3225
		g.fs = z // 3230
		g.h = 0.9*g.h + zt + zc + zf + zp + g.fs + g.h0 + g.hr
		g.pf -= g.fc
		if g.pf < 0 {
			g.pf = 0
		}
		if g.w1 == 0 && g.h > 139 {
			illness10300(g) // 3235: ... INVERSE
			otAsk(g, &Req{kind: REQ_GOSUB, a: 3235})
		}
		// The miles (and the weather they depend on) in Applesoft's own
		// arithmetic: INT(M) shows, and M reaches each landmark's total give
		// or take its rounding.
		// 3240: AR = .9 * AR + TR: AS = .97 * AS + TS
		g.ar = a2Round(a2Add(a2Round(a2Mul(a2Fin(".9"), a2Fac(g.ar))), a2Fac(g.tr)))
		g.as = a2Round(a2Add(a2Round(a2Mul(a2Fin(".97"), a2Fac(g.as))), a2Fac(g.ts)))
		if g.as != 0 && (g.tm > 2 || g.w == 8) {
			g.ar = a2Round(a2Add(g.ar, a2Fac(0.5))) // AR = AR + P5
			g.as = a2Round(a2Sub(g.as, a2Fac(5)))   // AS = AS - 5
			if g.as < 0 {
				g.as = 0
			}
		}
		s := a2Round(a2Sub(1, a2Div(g.as, a2Fac(40)))) // 3244: Z = 1 - AS / 40
		if s < 0 {
			s = 0
		}
		// 3245: V = BS * (C1 - .1 * H0) * NOT SD * Z: IF 1.1 * V > D THEN V = D
		t := a2Mul(g.bs, a2Sub(1, a2Mul(a2Fin(".1"), a2Fac(g.h0))))
		t = a2Mul(a2Round(t), a2Fac(float64(b2i(g.sd == 0))))
		v := a2Round(a2Mul(a2Round(t), a2Fac(s)))
		if a2Round(a2Mul(a2Fin("1.1"), a2Fac(v))) > g.d {
			v = g.d
		}
		g.d = a2Round(a2Sub(g.d, a2Fac(v))) // 3246: D = D - V: M = M + V
		g.m = a2Round(a2Add(g.m, a2Fac(v)))
		if g.h > 139 {
			g.h = 139 // 3250
		}
		g.ad += 1 // 3255
		if g.ad > 31 || g.ad > 28 && g.am == 2 || g.ad > 30 && (g.am == 4 || g.am == 6 || g.am == 9 || g.am == 11) {
			g.ad = 1
			g.am += 1
			g.ay += b2i(g.am > 12)
			if g.am > 12 {
				g.am = 1
			}
			climate(g, &g.qt, &g.qp)
		}
		otAsk(g, &Req{kind: REQ_DAY_END, a: b2i(g.sd == 0)}) // 3246-3265
		if g.d == 0 {
			break // 3499: L0 = NOT D
		}
	}
	g.inv[INV_FOOD] = g.pf
	otAsk(g, &Req{kind: REQ_GOSUB, a: 3499}) // NORMAL
}

// ---------------------------------------------------------------------------
// The action menu (4000-4095) and its choices
// ---------------------------------------------------------------------------
func pace4300(g *Game) { // PACE.LIB
	z := otAsk(g, &Req{kind: REQ_PACE})
	if z != 0 {
		g.p = z
	}
	recompute(g)
}

func rations4400(g *Game) { // RATION.LIB
	z := otAsk(g, &Req{kind: REQ_RATIONS})
	if z != 0 {
		g.r = z
	}
	recompute(g)
}

// BUY.LIB: fort store. Returns with PF = I(8).
func storeCheck(g *Game, l int, z int, many int) int { // 50030-50035
	v := storePriceCents(l, g.lm)
	if z*v > g.myCents {
		otAsk(g, &Req{kind: REQ_STORE_MSG, a: iif(many != 0, STORE_MSG_AFFORD_MANY, STORE_MSG_AFFORD), b: l})
		return 1
	}
	t := 0
	if l+1 == 2 && g.inv[2]+float64(z) > 20 {
		t = 1
		otAsk(g, &Req{kind: REQ_STORE_MSG, a: STORE_MSG_OXEN_CAP, b: l})
	}
	if l+1 == 8 && g.inv[8]+float64(z) > 2000 {
		t = 1
		otAsk(g, &Req{kind: REQ_STORE_MSG, a: STORE_MSG_FOOD_CAP, b: l})
	}
	if l+1 < 8 && l+1 > 4 && g.inv[l+1]+float64(z) > 3 {
		t = 1
		otAsk(g, &Req{kind: REQ_STORE_MSG, a: STORE_MSG_PART_CAP, b: l})
	}
	return t
}

func store4800(g *Game) {
	for first := 1; ; first = 0 { // 50000 once, then 50010
		l := otAsk(g, &Req{kind: REQ_STORE_MENU, a: first})
		if l == 8 {
			g.pf = g.inv[INV_FOOD]
			return
		}
		if storeCheck(g, l, 1, 0) != 0 {
			continue // 50015
		}
		z := otAsk(g, &Req{kind: REQ_STORE_QTY, a: l}) // 50020
		if storeCheck(g, l, z, 1) != 0 {
			continue
		}
		k := 1 + 19*b2i(l == 3) // 50025
		g.myCents -= z * storePriceCents(l, g.lm)
		g.inv[l+1] += float64(z * k)
	}
}

// TRADE.LIB
func trade4900(g *Game) {
	otAsk(g, &Req{kind: REQ_TRADE_SHOW, a: 0})
	x := int(math.Floor(otRnd(g) * 7)) // 50010
	y := int(math.Floor(otRnd(g) * 7))
	y = y + b2i(y == x)
	y = y * b2i(y < 7)
	zx := a2Val(STORE_BASE[x]) / float64(1+19*b2i(x == 2)) // 50011
	zy := a2Val(STORE_BASE[y]) / float64(1+19*b2i(y == 2))
	z := zx / (zy * (1 + 1.2*otRnd(g)))
	q := math.Floor(g.inv[x+2] + 0.5)
	v := float64(1)
	f := math.Floor(z)
	if z < 1 {
		v = math.Floor(1 / z)
		f = 1
	}
	if x == 2 && y == 6 || y == 2 && x == 6 {
		v *= 50 // 50015
		f *= 50
	}
	have := g.inv[y+2] + f // 50025
	cap_ := b2i(have > 3)*b2i(y < 6)*b2i(y > 2) + b2i(y == 6)*b2i(have > 2000) + b2i(y == 0)*b2i(have > 20)
	nobody := b2i(otRnd(g) > 0.95) // 50027
	if nobody != 0 || cap_ != 0 {
		otAsk(g, &Req{kind: REQ_TRADE_NOBODY})
		return
	}
	var want string
	var offer string
	var name string
	var num string
	a2ItemName(x+2, v, 1, &name, 40) // 50030
	want = csprintf(64, "%s %s", a2Str(v, &num), name)
	if q < v {
		otAsk(g, &Req{kind: REQ_TRADE_LACK, text: want})
		return
	}
	she := b2i(otRnd(g) > 0.67)      // 50031
	a2ItemName(y+2, f, 1, &name, 40) // 50032
	offer = csprintf(64, "%s %s", a2Str(f, &num), name)
	if otAsk(g, &Req{kind: REQ_TRADE_OFFER, a: she, text: want, text2: offer}) != 0 {
		g.inv[y+2] += f // 50035
		g.inv[x+2] = q - v
		otAsk(g, &Req{kind: REQ_TRADE_SHOW, a: 1})
		recompute(g)
	}
	g.pf = g.inv[INV_FOOD] // 50040
}

// HUNT.LIB
func hunt4600(g *Game) {
	q := g.pf
	r := Req{kind: REQ_HUNT, a: int(g.inv[INV_BULLETS]), b: b2i(g.lm > 3 && g.lm < 13) | b2i(g.lm > 6)<<1 | b2i(g.lm < 7)<<2, c: g.zo}
	if otAsk(g, &r) < 0 {
		gameOver(g, OUTCOME_ABANDONED) // Esc Esc -> GOTO 31000
	}
	l := r.a
	l = int(math.Floor(float64(l) / float64(2-b2i(l < 3)))) // 50011
	shot := l
	g.inv[INV_BULLETS] = float64(r.b)
	flags := 0
	if l != 0 {
		flags |= HUNT_GOT // 50012
	}
	if l != 0 && g.inv[INV_FOOD] >= 2000 {
		l = 0 // 50013
		flags |= HUNT_FULL
	} else {
		if l != 0 && float64(l)+g.inv[INV_FOOD] > 2000 { // 50014
			l = int(2000 - g.inv[INV_FOOD])
			if l != 0 && l <= 100 {
				flags |= HUNT_ROOM
			}
		}
		if l > 100 {
			flags |= HUNT_CARRY100 // 50015
			l = 100
		}
		if l == 0 {
			flags |= HUNT_NONE // 50016
		}
	}
	otAsk(g, &Req{kind: REQ_HUNT_RESULT, a: flags, b: l, c: shot})
	g.inv[INV_FOOD] = q + float64(l) // 50020
	g.pf = g.inv[INV_FOOD]
}

func menu4000(g *Game) {
	g.f9 = 0 // 4000
	g.sr = 0
	for first := 1; ; first = 0 {
		g.b = g.b * b2i(g.b != 1) // 4005
		if g.h > 139 {
			g.h = 139 // 4010
		}
		g.a = (g.a + 1) * b2i(g.a < 2)                       // 4030
		x := otAsk(g, &Req{kind: REQ_ACTION_MENU, a: first}) // 4005-4060
		if g.b == 0 && x == 1 {
			g.b = 2 * b2i(g.inv[INV_OXEN] == 0)
			if g.b == 0 {
				return
			}
		}
		if g.b != 0 && x == 1 {
			otAsk(g, &Req{kind: REQ_MUST_TRADE, a: g.b}) // 4070
			continue
		}
		z := iif(g.ll != 0, 2, 0)*b2i(x > 7) + x // 4090
		switch z {
		case 2:
			otAsk(g, &Req{kind: REQ_SUPPLIES}) // 4100
		case 3:
			otAsk(g, &Req{kind: REQ_MAP}) // 4200
		case 4:
			pace4300(g)
		case 5:
			rations4400(g)
		case 6: // 4500
			g.sd = otAsk(g, &Req{kind: REQ_REST_ASK})
			g.x5 = 9
			rest4505(g)
		case 7: // 4900
			trade4900(g)
			g.sd = 1
			g.inv[INV_OXEN] = g.inv[INV_OXEN] * float64(b2i(g.inv[INV_OXEN] > 0))
		case 8:
			otAsk(g, &Req{kind: REQ_TALK, a: g.a}) // 4700
		case 9:
			store4800(g) // 4800
		case 10:
			hunt4600(g) // 4600
			g.sd = 1
		}
		if g.sd > 0 {
			rest500(g)
		}
		if g.inv[g.b] != 0 {
			g.inv[g.b] -= float64(b2i(g.b > 2))
			g.b = 0
		}
	}
}

// ---------------------------------------------------------------------------
// The trail (1000-3505)
// ---------------------------------------------------------------------------
// 3000-3060: a leg, travelled day by day until D = 0.
func travel3000(g *Game) {
	g.pf = g.inv[INV_FOOD]
	g.sn = float64(g.nm*100 + g.lm)
	otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
	otAsk(g, &Req{kind: REQ_GOSUB, a: 3000}) // X = USR(1)
	g.dd = g.d
	g.sd = 0
	recompute(g)
	g.dl = -1 // 450
	for l4 := 0; l4 <= 1; l4++ {
		if g.sn == g.snRec[l4] && g.dl < g.ml[l4] && g.ml[l4] < g.d {
			g.ln = l4
			g.dl = g.ml[l4]
		}
	}
	g.re[8] = 0.04 + 0.03*float64(b2i(g.zo > 2)) // 3060
	g.re[10] = 0.05 * float64(b2i(g.zo > 2))
	g.re[11] = 0.04 * float64(b2i(g.am > 4 && g.am < 10))
	day3100(g)
}

// 3500-3505: river crossing, animation, outcome, and the drowned.
func river3500(g *Game) {
	g.w1 = 1
	riverRun(g) // RIVER.LIB
	g.w1 = 0
	otAsk(g, &Req{kind: REQ_CROSS, a: g.ci, b: g.nt}) // CROSS.LIB
	// CROSS.LIB's 50070 / 50080 pick splash points (two RND each) that are
	// never plotted, yet the draws move the RND stream: once per line of the
	// water (50010), of the bank (50030), or of a ford gone wrong (50060,
	// which first draws which of the two to call).
	splash := 53 + func() int {
		if g.nt == 0 {
			return 61
		}
		return iif(g.ci == 2, 22, 0)
	}()
	for l := 0; l < splash; l++ {
		otRnd(g)
		otRnd(g)
	}
	if g.nt != 0 && g.ci == 2 {
		for l := 0; l <= 21; l++ {
			otRnd(g)
		}
	}
	listBox(g, g.amsg) // 900
	if g.nt != 0 {
		for l1 := 0; l1 <= 4; l1++ {
			if g.h1[l1] == -2 {
				death(g, l1)
			}
		}
	}
	g.pf = g.inv[INV_FOOD] // 3505
}

// 29000-29020: state from the handoff area, set once.
func trailInit(g *Game) {
	g.myCents = (peek(g, 913) + peek(g, 914)*256) * 10
	g.am = peek(g, 902)
	g.ad = peek(g, 903)
	g.ay = peek(g, 901) + 1800
	// VAR.BIN presets
	g.np = 5
	g.p = 1
	g.r = 1
	g.h = 0
	g.m = 0
	g.lm = 0
	g.s = 0
	g.sr = 1
	g.zo = 0
	rnd := otRnd(g) // AS = RND(1) * 12 * (PEEK(902) < 4)
	g.as = a2Round(a2Mul(a2Round(a2Mul(rnd, a2Fac(12))), a2Fac(float64(b2i(peek(g, 902) < 4)))))
	var qt float64
	var qp float64
	climate(g, &qt, &qp)
	g.w = int(math.Floor((qt + 10) / 20))
	g.re[7] = 0.06 // 29001
	g.re[9] = 0.02
	g.re[12] = 0.01
	g.re[13] = 0.02
	g.re[1] = 0.007
	g.re[2] = 0
	g.tm = g.w                                                      // 29004
	g.ar = a2Round(a2Add(float64(7-peek(g, 902)), a2Fac(otRnd(g)))) // AR = 7 - PEEK(902) + RND(1)
	g.q1 = 1
	tombReadSegments(g)
	for l := 3; l <= 7; l++ {
		g.inv[l] = float64(peek(g, 905+l)) // 29005
	}
	g.inv[INV_FOOD] = float64(peek(g, 906) + peek(g, 907)*256)
	g.inv[INV_OXEN] = float64(2 * peek(g, 905))
	g.inv[INV_BULLETS] = float64(peek(g, 909) * 20)
	g.pf = g.inv[INV_FOOD]
	z := 1920 // 29010-29020
	for l := 0; l <= 4; l++ {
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
}

// FLIP.LIB (side 1): the disk turns over at Fort Laramie.
func flip600(g *Game) {
	g.s = 1
	otAsk(g, &Req{kind: REQ_FLIP})
	tombReadSegments(g)
}

func trailRun(g *Game) {
	trailInit(g)
	look := 1 // 110: Z$ = "Y"
	for {
		g.a = int(math.Floor(otRnd(g) * 3)) // 1000
		g.zo = zoneOf(g.lm)
		if g.lm != 0 { // 1005-1006
			g.f9 = 0
			look = otAsk(g, &Req{kind: REQ_LOOK_AROUND})
			g.q[g.q1] = g.lm
			g.q1 += 1
		}
		if look != 0 { // 1010
			g.ll = 0
			otAsk(g, &Req{kind: REQ_GOSUB, a: 300})
			otAsk(g, &Req{kind: REQ_GOSUB, a: 950})
			menu4000(g)
			g.ll = 1
		}
		var z int
		for { // 1015
			if LM_TYPE[g.lm] == 2 {
				river3500(g)
			}
			oxenCheck(g)
			if g.b > 0 {
				menu4000(g)
			}
			if g.lm == 16 {
				endLib(g) // 2100
			}
			otAsk(g, &Req{kind: REQ_GOSUB, a: 300}) // 2105
			otAsk(g, &Req{kind: REQ_GOSUB, a: 355})
			z = 1
			if LM_ALT[g.lm] != 0 {
				z = otAsk(g, &Req{kind: REQ_SPLIT}) // 2110-2120
			}
			if z != 3 {
				break
			}
			otAsk(g, &Req{kind: REQ_MAP}) // 4200
		}
		k := func() int {
			if z == 2 {
				return LM_ALT[g.lm]
			}
			return LM_LEG[g.lm]
		}() // 2200
		g.d = float64(LEG_MILES[k])
		g.md = float64(LEG_MPD[k])
		g.nm = LEG_DEST[k]
		otAsk(g, &Req{kind: REQ_LEG})
		g.ll = 1 // 1016
		travel3000(g)
		g.lm = g.nm
		if g.lm == 5 {
			flip600(g)
		}
		if g.lm == 17 {
			break
		}
	}
	g.ll = 0 // 1020
	endHandoff(g)
}
