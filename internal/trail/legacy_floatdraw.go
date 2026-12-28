// Ported from OpenTrail src/legacy/floatdraw.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// See floatdraw.h. The engine runs each pass's rules in raft_tick(); the
// drawing that pass ends with is done afterwards from a copy of what was last
// drawn, so each pass draws exactly what the BASIC drew.

package trail

func rxX(hp int) int {
	return 84 + 8*hp // FN RX, FN RY (1040)
}

func ryX(hp int) int {
	return 5*hp - 6
}

func floatDrawStart(d *FloatDrawn) {
	d.tc = 0
	d.lp = 16
	for z := 0; z < 2; z++ {
		d.rx[z] = 0
		d.ry[z] = 0
	}
}

// Unless the pass left for 900 or 950 first (1115/1116).
func floatDrawPass(m *Mach, r *Raft, d *FloatDrawn) {
	if r.tc == d.tc {
		return
	}
	d.tc = r.tc
	if r.tc > 205 && r.hp == 17 || r.tc > 225 {
		return
	}
	if r.hp != d.lp { // 1140
		d.lp = r.hp
		ampPutp(m, 0, 1, rxX(r.hp), ryX(r.hp))
	}
	if r.fl[2] != 0 {
		dallesImage(m, 5, r.sx-6, r.sy+3) // 1148 (drawn, then moved)
	}
	if r.fl[3] != 0 {
		dallesImage(m, 6, r.tx-6, r.ty+3) // 1149
	}
	var moved [2]int
	for z := 0; z < 2; z++ { // 1150-1155
		// a rock on the river moves every pass; one that did not move was not drawn
		moved[z] = b2i(r.rx[z] != d.rx[z] || r.ry[z] != d.ry[z])
		d.rx[z] = r.rx[z]
		d.ry[z] = r.ry[z]
		if moved[z] != 0 {
			ampPutp(m, z+1, 3, int(r.rx[z]), int(r.ry[z]))
		}
	}
	for z := 1; z >= 0; z-- { // 1160-1165: rocks leaving
		if moved[z] != 0 && !(r.rx[z] < 240 && r.ry[z] > 10) {
			ampPutp(m, z+1, 3, 275, 0)
		}
	}
}

func floatDrawHitRock(m *Mach, r *Raft) { // 770
	if r.rock >= 0 {
		ampPutp(m, r.rock+1, 3, 275, 0)
	}
}

func floatDrawLanding(m *Mach, r *Raft, delay func(any, int), ctx any) {
	hp := (r.x - 84) / 8 // the lane when the last pass ended
	if hp != 17 {
		// 960: carried to the landing
		for a := hp; a <= 17; a++ {
			ampPutp(m, 0, 1, rxX(a), ryX(a))
			if delay != nil {
				delay(ctx, 30) // FOR B = 1 TO 30
			}
		}
	}
	ampPutp(m, 0, 1, rxX(17), ryX(17)) // 900
}
