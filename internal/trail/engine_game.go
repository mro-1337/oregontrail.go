// Ported from OpenTrail src/engine/game.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// Engine core: setup, host plumbing, persistence, and the two programs that
// run before the trail (MENU's new-game path and BUY SUPPLIES).

package trail

import (
	"math"
)

func gameInit(g *Game, io IoFn, ioCtx any, rnd RndFn, rndState any, seed uint64, persist *Persist) {
	*g = Game{}
	g.io = io
	g.ioCtx = ioCtx
	if rnd != nil {
		g.rnd = rnd
		g.rndState = rndState
	} else {
		g.seed = seed
		g.rnd = splitmix
		g.rndState = &g.seed
	}
	g.persist = persist
}

func otRnd(g *Game) float64 {
	return g.rnd(g.rndState)
}

func gameAbandon(g *Game) {
	gameOver(g, OUTCOME_ABANDONED)
}

// COMMON.LIB:32000-32120. Only errors the shipped game can actually raise
// reach here; they print the MECC message and return to the menu (31000).
func a2Error(g *Game, err int, line int, program string) {
	g.err = err
	g.errLine = line
	otAsk(g, &Req{kind: REQ_ERROR, a: err, b: line, text: program})
	gameOver(g, OUTCOME_ERROR)
}

func poke(g *Game, addr int, v float64, line int) {
	t := math.Floor(v)
	if t < 0 || t > 255 {
		a2Error(g, 53, line, "OREGON TRAIL")
	}
	g.mem[addr] = uint8(t)
}

func peek(g *Game, addr int) int {
	return int(g.mem[addr])
}

// ---------------------------------------------------------------------------
// Persistent files
// ---------------------------------------------------------------------------
var ORIGINAL_TOP = [10][3]string{
	{"Stephen Meek", "7650", "Trail guide"}, {"David Hastings", "5694", "Adventurer"},
	{"Andrew Sublette", "4138", "Adventurer"}, {"Celinda Hines", "2945", "Greenhorn"},
	{"Ezra Meeker", "2052", "Greenhorn"}, {"William Vaughn", "1401", "Greenhorn"},
	{"Mary Bartlett", "937", "Greenhorn"}, {"William Wiggins", "615", "Greenhorn"},
	{"Charles Hopper", "396", "Greenhorn"}, {"Elijah White", "250", "Greenhorn"},
}

func persistEraseTombs(p *Persist) {
	for s := 0; s < 2; s++ {
		pos := 0
		seqWrite(p.tomb[s][:], 1024, &pos, "0\r0\r")
	}
}

func persistDefault(p *Persist) {
	*p = Persist{}
	persistEraseTombs(p)
	persistResetTopten(p)
}

// OREGON TRAIL:29004 and FLIP.LIB:50030: segment id and miles of records 0, 1.
func tombReadSegments(g *Game) {
	f := g.persist.tomb[g.s][:]
	var buf string
	for l := 0; l < 2; l++ {
		pos := l * 49
		seqRead(f, 1024, &pos, &buf, 64)
		g.snRec[l] = a2Val(buf)
		seqRead(f, 1024, &pos, &buf, 64)
		g.ml[l] = a2Val(buf)
	}
}

// TOMB.LIB:50100
func tombRead(g *Game, rec int, name *string, epitaph *string) {
	f := g.persist.tomb[g.s][:]
	var buf string
	pos := rec * 49
	seqRead(f, 1024, &pos, &buf, 256)
	seqRead(f, 1024, &pos, &buf, 256)
	seqRead(f, 1024, &pos, &buf, 256)
	*name = csprintf(16, "%.*s", 16-1, buf)
	seqRead(f, 1024, &pos, &buf, 256)
	*epitaph = csprintf(32, "%.*s", 32-1, buf)
}

// TOMB.LIB:50035: record 0 of the current side; it may run past 49 bytes.
func tombWrite(g *Game, epitaph string) {
	f := g.persist.tomb[g.s][:]
	var num string
	pos := 0
	seqWrite(f, 1024, &pos, a2Str(float64(g.nm*100+g.lm), &num))
	seqWrite(f, 1024, &pos, "\r")
	seqWrite(f, 1024, &pos, a2Str(g.d, &num))
	seqWrite(f, 1024, &pos, "\r")
	seqWrite(f, 1024, &pos, g.name[g.np])
	seqWrite(f, 1024, &pos, "\r")
	seqWrite(f, 1024, &pos, epitaph)
	seqWrite(f, 1024, &pos, "\r")
	otAsk(g, &Req{kind: REQ_SAVE, a: 0})
}

// ---------------------------------------------------------------------------
// Rules shared with the host
// ---------------------------------------------------------------------------
// FN W (OREGON TRAIL:105): base temperature and precipitation for month AM, zone ZO.
func climate(g *Game, qt *float64, qp *float64) {
	wc := WC[g.zo]
	*qt = float64(int(at(wc, g.am*2-2)) - 50)
	*qp = 0.003 * float64(int(at(wc, g.am*2-1))-30)
}

func zoneOf(lm int) int {
	return b2i(lm > 2) + b2i(lm > 5) + b2i(lm > 10) + b2i(lm > 13)
}

// 650-660
func recompute(g *Game) {
	v := g.inv[INV_OXEN] / 4
	if v > 1 {
		v = 1
	}
	g.fc = float64(g.np * (4 - g.r))
	g.bs = g.md * v * float64(g.p+1) / 2
	g.op = g.inv[INV_CLOTHES] / float64(g.np)
	g.f0 = float64(2 * (g.r - 1))
}

// BUY.LIB:50003, 50030: V = VAL(S$(L-1,1)): V = V + .25*Q*V
func storePriceCents(item int, lm int) int {
	base := [7]int{2000, 1000, 200, 1000, 1000, 1000, 20}
	q := b2i(lm > 2) + b2i(lm > 4) + b2i(lm > 7) + b2i(lm > 10) + b2i(lm > 12) + b2i(lm > 13)
	return base[item-1] * (4 + q) / 4
}

func storePrice(item int, lm int) float64 {
	return float64(storePriceCents(item, lm)) / 100.0
}

// MENU:9000 -> 4000 (occupation), 6000 (names), then BUY SUPPLIES.
func menuNewGame(g *Game) {
	poke(g, 901, 48, 9000)
	z := otAsk(g, &Req{kind: REQ_OCCUPATION}) // 4025
	g.occupation = z
	poke(g, 915, float64(z), 4030)
	tenths := (b2i(z == 1)*1600 + b2i(z == 2)*800 + b2i(z == 3)*400) * 10
	poke(g, 913, float64(tenths%256), 4030)
	poke(g, 914, float64(tenths/256), 4030)
	// 6000-6015: the ten default names dealt into ten slots at random.
	n := [10]string{}
	for l := 0; l < 10; l++ {
		k := int(math.Floor(otRnd(g) * 10))
		for at(n[k], 0) != 0 {
			k = k + 1
			k = k * b2i(k < 10)
		}
		n[k] = csprintf(16, "%s", DEFAULT_NAMES[l])
	}
	var names [5]string
	for l := 0; l < 5; l++ {
		names[l] = n[l]
	}
	otAsk(g, &Req{kind: REQ_NAMES, names: names[:]}) // 6015-6042
	// 6045: names into memory at 1920, NUL-terminated.
	na := 1920
	for l := 0; l < 5; l++ {
		for c := names[l]; at(c, 0) != 0; c = c[1:] {
			poke(g, postInc(&na), float64(at(c, 0)), 6045)
		}
		poke(g, postInc(&na), 0, 6045)
	}
}

// BUY SUPPLIES:4000 (910-950): the bill, in cents.
func mattBill(g *Game) int {
	return 4000*peek(g, 905) + 20*(peek(g, 907)*256+peek(g, 906)) + 1000*peek(g, 908) + 200*peek(g, 909) + 1000*(peek(g, 910)+peek(g, 911)+peek(g, 912))
}

func mattSync(g *Game) {
	m := &g.matt
	m.yokes = peek(g, 905)
	m.food = peek(g, 907)*256 + peek(g, 906)
	m.clothing = peek(g, 908)
	m.boxes = peek(g, 909)
	for i := 0; i < 3; i++ {
		m.parts[i] = peek(g, 910+i)
	}
	m.billCents = mattBill(g)
}

func buySupplies(g *Game) {
	// 120: money arrives in tenths of a dollar; 904-912 cleared.
	myCents := (peek(g, 913) + peek(g, 914)*256) * 10
	for a := 904; a <= 912; a++ {
		poke(g, a, 0, 120)
	}
	// 6000-6030: departure month.
	poke(g, 903, 1, 6000)
	c := otAsk(g, &Req{kind: REQ_MONTH})
	poke(g, 902, float64(c+2), 6030)
	otAsk(g, &Req{kind: REQ_MATT_INTRO, x: float64(myCents) / 100.0}) // 2000-2030
	change := 0
	for { // 1010
		poke(g, 904, 1, 900) // the wagon (900)
		mattSync(g)
		g.myCents = myCents
		z := otAsk(g, &Req{kind: REQ_MATT_MENU, a: change})
		if z == 0 {
			z = 6 // 1015
		}
		if z == 1 { // 400
			poke(g, 905, float64(otAsk(g, &Req{kind: REQ_MATT_QTY, a: 1})), 405)
		} else if z == 2 { // 500-530
			for {
				q := otAsk(g, &Req{kind: REQ_MATT_QTY, a: 2})
				if q > 2000 {
					otAsk(g, &Req{kind: REQ_MATT_MSG, a: MATT_MSG_FOOD_LIMIT})
					continue
				}
				poke(g, 906, float64(q%256), 530)
				poke(g, 907, float64(q/256), 530)
				break
			}
		} else if z == 3 { // 600-610
			poke(g, 908, float64(otAsk(g, &Req{kind: REQ_MATT_QTY, a: 3})), 610)
		} else if z == 4 { // 700
			poke(g, 909, float64(otAsk(g, &Req{kind: REQ_MATT_QTY, a: 4})), 700)
		} else if z == 5 { // 800-815
			for l := 0; l <= 2; l++ {
				q := otAsk(g, &Req{kind: REQ_MATT_QTY, a: 5, b: l})
				poke(g, 910+l, float64(q), 810)
				if q > 3 {
					mattSync(g)
					otAsk(g, &Req{kind: REQ_MATT_MSG, a: MATT_MSG_PART_LIMIT, b: l})
					l = l - 1
				}
			}
		} else {
			// 5000-5020
			tb := mattBill(g)
			if myCents < tb {
				otAsk(g, &Req{kind: REQ_MATT_MSG, a: MATT_MSG_OVER_BUDGET})
				change = 1
				continue
			}
			if peek(g, 905) == 0 {
				otAsk(g, &Req{kind: REQ_MATT_MSG, a: MATT_MSG_NO_OXEN})
				continue
			}
			tenths := (myCents - tb) / 10
			poke(g, 913, float64(tenths%256), 5010)
			poke(g, 914, float64(tenths/256), 5010)
			mattSync(g)
			otAsk(g, &Req{kind: REQ_MATT_DEPART})
			return
		}
	}
}
