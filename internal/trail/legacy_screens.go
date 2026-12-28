// Ported from OpenTrail src/legacy/screens.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The engine's io() callback: every Req runs the matching display code.

package trail

// COMMON.LIB:32120, then 31000.
func showError(sh *Shell, r *Req) {
	m := sh.m
	m.invflg = 0xFF
	ampWind(m, -2147483647-1)
	shPrint(sh, "\f\r")
	ampCo(m, -2147483647-1, 80)
	shPrintf(sh, "Error %d at line #%d in %s.\r\rPlease report this error to MECC.\r", r.a, r.b, r.text)
	shSpace(sh)
}

func screensIo(ctx any, g *Game, r *Req) int {
	sh := ctx.(*Shell)
	sh.g = g
	switch uint32(r.kind) {
	case uint32(REQ_GOSUB):
		trailGosub(sh, r.a)
		return 0
	// MENU / BUY SUPPLIES
	case uint32(REQ_OCCUPATION):
		return menuOccupation(sh)
	case uint32(REQ_NAMES):
		menuNames(sh, r.names)
		menuGoingBack(sh)
		return 0
	case uint32(REQ_MONTH):
		sh.common = 0
		return buyMonth(sh)
	case uint32(REQ_MATT_INTRO):
		buyIntro(sh, int(r.x*100+0.5))
		return 0
	case uint32(REQ_MATT_MENU):
		return buyMenu(sh, &g.matt, r.a)
	case uint32(REQ_MATT_QTY):
		return buyQty(sh, r.a, r.b)
	case uint32(REQ_MATT_MSG):
		buyMsg(sh, r.a, r.b)
		return 0
	case uint32(REQ_MATT_DEPART):
		buyDepart(sh)
		return 0
	// OREGON TRAIL
	case uint32(REQ_LOOK_AROUND):
		return trailLookAround(sh)
	case uint32(REQ_ACTION_MENU):
		return trailMenu(sh, r.a)
	case uint32(REQ_MUST_TRADE):
		trailMustTrade(sh, r.a)
		return 0
	case uint32(REQ_SUPPLIES):
		trailSupplies(sh)
		return 0
	case uint32(REQ_MAP):
		trailMap(sh)
		return 0
	case uint32(REQ_PACE):
		return trailPace(sh)
	case uint32(REQ_RATIONS):
		return trailRations(sh)
	case uint32(REQ_REST_ASK):
		return trailRestAsk(sh)
	case uint32(REQ_REST_DATE):
		trailRestDate(sh, r.a)
		return 0
	case uint32(REQ_TALK):
		trailTalk(sh, r.a)
		return 0
	case uint32(REQ_STORE_MENU):
		return trailStoreMenu(sh, r.a)
	case uint32(REQ_STORE_QTY):
		return trailStoreQty(sh, r.a)
	case uint32(REQ_STORE_MSG):
		trailStoreMsg(sh, r.a, r.b)
		return 0
	case uint32(REQ_TRADE_SHOW):
		trailTradeShow(sh, r.a)
		return 0
	case uint32(REQ_TRADE_NOBODY):
		trailTradeNobody(sh)
		return 0
	case uint32(REQ_TRADE_LACK):
		trailTradeLack(sh, r.text)
		return 0
	case uint32(REQ_TRADE_OFFER):
		return trailTradeOffer(sh, r.text, r.text2, r.a)
	case uint32(REQ_HUNT): // HUNT.LIB:50000-50011
		trailHuntIntro(sh)
		var lb int
		var left int
		if huntPlay(sh.m, r.a, r.b&1, r.b>>1&1, r.b>>2&1, 1, r.c, &lb, &left) < 0 {
			return -1 // Esc Esc: GOTO 31000
		}
		r.a = lb
		r.b = left
		return 0
	case uint32(REQ_HUNT_RESULT):
		trailHuntResult(sh, r.a, r.b, r.c)
		return 0
	case uint32(REQ_SPLIT):
		return trailSplit(sh)
	case uint32(REQ_LEG):
		trailLeg(sh)
		return 0
	case uint32(REQ_POLL):
		return b2i(usr(sh.m, 3) == 141)
	case uint32(REQ_DAY_END):
		trailDayEnd(sh, r.a)
		return 0
	case uint32(REQ_EVENT_SHOW):
		trailEventShow(sh, r)
		return 0
	case uint32(REQ_EVENT_END):
		return trailEventEnd(sh, r)
	case uint32(REQ_GRAVE_ASK):
		return trailGraveAsk(sh)
	case uint32(REQ_GRAVE_SHOW):
		trailGraveShow(sh, r.text, r.text2)
		return 0
	case uint32(REQ_PART_ASK):
		return trailPartAsk(sh, r.a)
	case uint32(REQ_PART_MSG):
		return trailPartMsg(sh, r.a, r.text)
	case uint32(REQ_NO_OXEN):
		trailNoOxen(sh)
		return 0
	case uint32(REQ_TOMB_FINAL):
		trailTombFinal(sh, r.text, r.out, r.outlen)
		return 0
	case uint32(REQ_ALL_DEAD):
		trailAllDead(sh)
		return 0
	case uint32(REQ_FLIP):
		trailFlip(sh)
		return 0
	case uint32(REQ_SAVE):
		persistSave(sh.persist, r.a)
		return 0
	case uint32(REQ_ERROR):
		showError(sh, r)
		return 0
	// RIVER.LIB / CROSS.LIB
	case uint32(REQ_RIVER_INTRO):
		riverIntro(sh)
		return 0
	case uint32(REQ_RIVER_MENU):
		return riverMenu(sh, r.a)
	case uint32(REQ_RIVER_INFO):
		riverInfo(sh)
		return 0
	case uint32(REQ_RIVER_CAMP):
		riverCamp(sh)
		return 0
	case uint32(REQ_RIVER_CAMP_DATE):
		riverCampDate(sh)
		return 0
	case uint32(REQ_RIVER_MSG):
		riverMsg(sh, r.a)
		return 0
	case uint32(REQ_FERRY_OFFER):
		return riverFerryOffer(sh, r.a)
	case uint32(REQ_GUIDE_OFFER):
		return riverGuideOffer(sh, r.a, r.b)
	case uint32(REQ_GUIDE_GO):
		riverGuideGo(sh, r.a)
		return 0
	case uint32(REQ_CROSS):
		riverCross(sh, r.a, r.b)
		return 0
	// END.LIB / FLOAT / WIN
	case uint32(REQ_DALLES):
		return endDalles(sh, r.a)
	case uint32(REQ_BARLOW_ASK):
		return endBarlowAsk(sh, r.x)
	case uint32(REQ_BARLOW_PAID):
		shPrint(sh, "\f\r")
		return 0
	case uint32(REQ_BARLOW_NO_CASH):
		endBarlowNoCash(sh)
		return 0
	case uint32(REQ_RAFT_INTRO):
		floatIntro(sh)
		return 0
	case uint32(REQ_RAFT_FRAME):
		return floatFrame(sh)
	case uint32(REQ_RAFT_HIT):
		floatHit(sh, r)
		return 0
	case uint32(REQ_RAFT_LAND):
		floatLand(sh)
		return 0
	case uint32(REQ_ARRIVE):
		winArrive(sh)
		return 0
	case uint32(REQ_TOPTEN_SHOW):
		winToptenShow(sh, r.a)
		return 0
	case uint32(REQ_TOPTEN_NAME):
		winToptenName(sh, r.a, r.data.(*TopTen), r.out, r.outlen)
		return 1
	}
	return 0
}
