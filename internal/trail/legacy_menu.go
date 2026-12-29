// Ported from OpenTrail src/legacy/menu.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// MENU (side 1) and MANAGEMENT: the main menu, the Top Ten, "Learn about the
// trail", the sound toggle, the management options, and the new-game screens
// the engine asks for (occupation and names, MENU:4000-6045).

package trail

var SB = [2]string{"off", "on"} // SB$
// MENU:29010, the points tables of "how points are earned".
var PTS_HEALTH = [4][2]string{{"good", "500"}, {"fair", "400"}, {"poor", "300"}, {"very poor", "200"}}
var PTS_ITEMS = [7][2]string{
	{"wagon", "50"}, {"ox", "4"}, {"spare wagon part", "2"}, {"set of clothing", "2"},
	{"bullets (each 50)", "1"}, {"food (each 25 pounds)", "1"}, {"cash (each 5 dollars)", "1"},
}

// MENU:2005-2015 / WIN:700-705 / MANAGEMENT:900-915: the Top Ten table rows.
func toptenRows(sh *Shell, hi [][3]string) {
	m := sh.m
	for l := 0; l <= 9; l++ {
		var zx int
		var zy int
		ampGcp(m, &zx, &zy)
		for l1 := 0; l1 <= 2; l1++ {
			var z string
			z = csprintf(20, "%s", hi[l][l1])
			if l1 == 1 { // RIGHT$("  " + Z$, 4)
				var t string
				t = csprintf(20, "  %s", hi[l][l1])
				n := len(t)
				z = csprintf(20, "%s", t[iif(n > 4, n-4, 0):])
			}
			ampCo(m, 139*b2i(l1 == 1)+189*b2i(l1 == 2), zy)
			shPrintf(sh, "%s\r", z)
		}
	}
}

// MENU:2200-2235: how points are earned.
func pointsHelp(sh *Shell) {
	m := sh.m
	shPrint(sh, "\f\r")
	ampWind(m, -2147483647-1)
	ampImage(m, 6, 45, 0)
	m.sess.headed(m, "On Arriving in Oregon")
	shPrint(sh, "\r")
	zy := 20
	ampDfw(m, 7, 0, zy, 279, 191-zy)
	ampWind(m, 7)
	shPrint(sh, "Your most important resource is the people you have with you.  You receive points for each member of your party who arrives safely; you receive more points if they arrive in good health!\r\r")
	ampIn(m, 10)
	m.invflg = 0x3F // INVERSE
	ampBox(m, 6, 61, 81, 81, 3)
	ampBox(m, 146, 61, 229, 81, 3)
	shPrint(sh, "Health of")
	ampCo(m, 140, -2147483647-1)
	shPrint(sh, "Points per\r")
	shPrint(sh, "  Party")
	ampCo(m, 140, -2147483647-1)
	shPrint(sh, "  Person\r")
	m.invflg = 0xFF
	shPrint(sh, "\r")
	for l := 0; l <= 3; l++ {
		shPrint(sh, PTS_HEALTH[l][0])
		ampCo(m, 166, -2147483647-1)
		shPrintf(sh, "%s\r", PTS_HEALTH[l][1])
	}
	ampIn(m, -2147483647-1)
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "The resources you arrive with will help you get started in the new land.  You receive points for each item you bring safely to Oregon.\r\r")
	ampIn(m, 10)
	m.invflg = 0x3F
	ampBox(m, 6, 43, 107, 63, 3)
	ampBox(m, 166, 43, 249, 63, 3)
	shPrint(sh, "Resources of")
	ampCo(m, 160, -2147483647-1)
	shPrint(sh, "Points per\r")
	shPrint(sh, "   Party")
	ampCo(m, 160, -2147483647-1)
	shPrint(sh, "   Item\r")
	m.invflg = 0xFF
	shPrint(sh, "\r")
	for l := 0; l <= 6; l++ {
		shPrint(sh, PTS_ITEMS[l][0])
		ampCo(m, 190, -2147483647-1)
		shPrintf(sh, "%2s\r", PTS_ITEMS[l][1]) // RIGHT$(" " + Z$, 2)
	}
	ampIn(m, -2147483647-1)
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, 50)
	ampImage(m, 3, 10, 30)
	ampImage(m, 3, 10, 160)
	ampDfw(m, 2, 21, 60, 255, 191)
	ampWind(m, 2)
	shPrint(sh, "You receive points for your occupation in the new land.  Because more farmers and carpenters were needed than bankers, you receive double points upon arriving in Oregon as a carpenter, and triple points for arriving as a farmer.\r")
	ampWind(m, -2147483647-1)
	shSpace(sh)
}

// MENU:2000-2020: the Oregon Top Ten.
func topTen(sh *Shell) {
	m := sh.m
	var hi TopTen
	toptenRead(sh.persist, hi[:])
	shPrint(sh, "\f\r")
	ampWind(m, -2147483647-1)
	ampImage(m, 5, 55, 0)
	m.sess.headed(m, "The Oregon Top Ten")
	zy := 20
	m.invflg = 0x3F
	ampBox(m, 30, 18, 69, 29, 3)
	ampCo(m, 34, zy)
	shPrint(sh, "Name\r")
	ampBox(m, 126, 18, 177, 29, 3)
	ampCo(m, 130, zy)
	shPrint(sh, "Points\r")
	ampBox(m, 204, 18, 255, 29, 3)
	ampCo(m, 208, zy)
	shPrint(sh, "Rating\r")
	m.invflg = 0xFF
	shPrint(sh, "\r")
	toptenRows(sh, hi[:])
	shPrint(sh, "\r")
	var zx int
	ampGcp(m, &zx, &zy)
	shBox(sh, 20, zy, 240, zy+30)
	shPrint(sh, "Would you like to see how points are earned? ")
	yes := b2i(shYesno(sh) == 'Y')
	ampWind(m, -2147483647-1)
	if yes != 0 {
		pointsHelp(sh)
	}
}

// MENU:2300: sound on/off.
func toggleSound(sh *Shell) {
	m := sh.m
	ampWind(m, -2147483647-1)
	ampBox(m, 0, 63, 279, 160, -2147483647-1)
	ampDfw(m, 7, 20, 90, 240, 70)
	ampWind(m, 7)
	m.sound = b2i(m.sound == 0)
	shPrintf(sh, "The sound is now turned %s.\r\r", SB[m.sound])
	shPrint(sh, "You may turn the sound on or off during the program by pressing Control-S.\r")
	shSpace(sh)
}

// MENU:7000-7500: Learn about the trail.
func learn(sh *Shell) {
	m := sh.m
	ampWind(m, -2147483647-1)
	ampBox(m, 0, 63, 279, 160, -2147483647-1)
	ampDfw(m, 7, 20, 70, 240, 90)
	ampWind(m, 7)
	pages := [5]string{
		"Try taking a journey by covered wagon across 2000 miles of plains, rivers, and mountains.  Try!  On the plains, will you slosh your oxen through mud and water-filled ruts or will you plod through dust six inches deep?",
		"How will you cross the rivers?  If you have money, you might take a ferry (if there is a ferry).  Or, you can ford the river and hope you and your wagon aren't swallowed alive!",
		"What about supplies?  Well, if you're low on food you can hunt.  You might get a buffalo...you might.  And there are bear in the mountains.",
		"At the Dalles, you can try navigating the Columbia River, but if running the rapids with a makeshift raft makes you queasy, better take the Barlow Road.",
		"If for some reason you don't survive -- your wagon burns, or thieves steal your oxen, or you run out of provisions, or you die of cholera -- don't give up!  Try again...and again...until your name is up with the others on The Oregon Top Ten.",
	}
	for i := 0; i < 5; i++ {
		if i != 0 {
			ampCo(m, -2147483647-1, -2147483647-1)
			shPrint(sh, "\x06\r")
		}
		shPrintf(sh, "%s\r", pages[i])
		shSpace(sh)
	}
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "\x06\r")
	// 7400-7410: the colour bars
	br := [4]string{"Orange", "Green", "Blue", "Violet"}
	shPrint(sh, "You may use these colors to\x03\r")
	shPrint(sh, "adjust your monitor or\x03\r")
	shPrint(sh, "television.\x03\r\r")
	var zx int
	var zy int
	ampGcp(m, &zx, &zy)
	ampWind(m, -2147483647-1)
	zx += 20
	zy += 70
	for l := 0; l <= 3; l++ {
		ampWind(m, -2147483647-1)
		ampBox(m, zx+60*l, zy, zx+50+60*l, zy+30, 5*b2i(l == 0)+1*b2i(l == 1)+6*b2i(l == 2)+2*b2i(l == 3))
		ampDfw(m, 6, zx+60*l, zy+32, 50, 10)
		ampWind(m, 6)
		shPrintf(sh, "%s\x03\r", br[l])
	}
	ampWind(m, 7)
	shSpace(sh)
	ampCo(m, -2147483647-1, -2147483647-1) // 7500
	shPrint(sh, "\x06\r\rControl-S key\x03\r\r")
	shPrint(sh, "You may turn the sound on or off during the program by pressing Control-S.\r")
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
}

// ---------------------------------------------------------------------------
// MANAGEMENT
// ---------------------------------------------------------------------------
var MGMT = [5]string{
	"See the current Top Ten list", "See the original Top Ten list",
	"Erase the current Top Ten list", "Erase the tombstone messages", "Return to main menu",
}

func mgmtList(sh *Shell, original int) { // 900-915
	m := sh.m
	var hi TopTen
	if original != 0 {
		var p Persist
		persistResetTopten(&p)
		toptenRead(&p, hi[:])
	} else {
		toptenRead(sh.persist, hi[:])
	}
	shPrint(sh, "\f\r")
	ampWind(m, 0)
	shPrintf(sh, "%s Top Ten list\x03\r\r\r\r", iif(original != 0, "Original", "Current"))
	var zx int
	var zy int
	ampGcp(m, &zx, &zy)
	ampCo(m, 10, zy)
	shPrint(sh, "Name\r")
	ampCo(m, 130, zy)
	shPrint(sh, "Points\r")
	ampCo(m, 210, zy)
	shPrint(sh, "Rating\r")
	shPrint(sh, "\r")
	toptenRows(sh, hi[:])
	shSpace(sh)
}

func mgmtConfirm(sh *Shell, text string) int {
	shPrint(sh, "\f\r")
	ampWind(sh.m, 7)
	shPrintf(sh, "%s\r\rDo you want to do this? ", text)
	return b2i(shYesno(sh) == 'Y')
}

func management(sh *Shell) {
	m := sh.m
	for { // 1000-1015
		shPrint(sh, "\f\r")
		ampWind(m, 0)
		shPrint(sh, "The Oregon Trail\x03\rVersion 1.4\x03\r\r")
		hcolor(m, 6)
		hplot(m, 0, 20)
		hplotTo(m, 279, 20)
		shPrint(sh, "Management Options\x03\r")
		ampDfw(m, 7, 0, 60, 279, 151)
		ampWind(m, 7)
		shPrint(sh, "You may:\r")
		ampIn(m, 20)
		shPrint(sh, "\r")
		for l := 1; l <= 5; l++ {
			shPrintf(sh, "%d. %s\r", l, MGMT[l-1])
		}
		shPrint(sh, "\r")
		ampIn(m, -2147483647-1)
		shPrint(sh, "What is your choice? ")
		var z string
		shInp(sh, 1, "-15", 1, &z, 4)
		ampWind(m, 0)
		c := atoi(z)
		if c == 1 || c == 2 {
			mgmtList(sh, b2i(c == 2))
		} else if c == 3 {
			if mgmtConfirm(sh, "If you erase the current Top Ten list, the names and scores will be replaced by those on the original list.") != 0 {
				ampWind(m, -2147483647-1)
				shPrint(sh, "\f\r")
				ampCo(m, 0, 89)
				shPrint(sh, "One moment please...\r")
				shLoading(sh)
				persistResetTopten(sh.persist)
				screensIo(sh, sh.g, &Req{kind: REQ_SAVE, a: 1})
			}
		} else if c == 4 {
			if mgmtConfirm(sh, "There may be a tombstone message on each side of the diskette.  If you erase these messages, they will not be replaced until team leaders die along the trail.") != 0 {
				ampWind(m, -2147483647-1)
				shPrint(sh, "\f\r")
				for side := 0; side < 2; side++ { // 250
					shPrint(sh, "\f\r")
					shPrint(sh, "\f\r")
					ampCo(m, 0, 89)
					shPrintf(sh, "Removing tombstones from side %s...\r", iif(side != 0, "two", "one"))
				}
				persistEraseTombs(sh.persist)
				screensIo(sh, sh.g, &Req{kind: REQ_SAVE, a: 0})
				shPrint(sh, "\f\r")
			}
		} else if c == 5 { // 31000
			ampWind(m, -2147483647-1)
			shPrint(sh, "\f\r")
			ampCo(m, -2147483647-1, 89)
			shPrint(sh, "Getting the Oregon Trail menu...\r")
			shLoading(sh)
			return
		}
	}
}

// ---------------------------------------------------------------------------
// New game (asked by the engine)
// ---------------------------------------------------------------------------
// MENU:4000-4110
func menuOccupation(sh *Shell) int {
	m := sh.m
	shPrint(sh, "\f\r")
	for {
		ampImage(m, 3, 10, 5) // 4005
		ampDfw(m, 7, 10, 35, 240, 124)
		ampWind(m, 7)
		shPrint(sh, "Many kinds of people made the trip to Oregon.\r\rYou may:\r\r")
		ampIn(m, 10)
		shPrint(sh, "1. Be a banker from Boston\r")
		shPrint(sh, "2. Be a carpenter from Ohio\r3. Be a farmer from Illinois\r4. Find out the differences\r")
		ampIn(m, 30)
		shPrint(sh, "between these choices\r\r")
		ampImage(m, 3, 10, 160)
		ampIn(m, -2147483647-1)
		shPrint(sh, "What is your choice? ")
		var z string
		shInp(sh, 1, "-14", 1, &z, 4)
		c := atoi(z)
		if c != 4 {
			return c
		}
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1) // 4100
		ampDfw(m, 7, 20, 35, 240, 124)
		ampWind(m, 7)
		shPrint(sh, "Traveling to Oregon isn't easy!  But if you're a banker, you'll have more money for supplies and services than a carpenter or a farmer.\r\r")
		shPrint(sh, "However, the harder you have to try, the more points you deserve!  Therefore, the farmer earns the greatest number of points and the banker earns the least.\r")
		shSpace(sh)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	}
}

// MENU:500: & INP,ZN,"-AZ-az '.-",ZZ,Z$
func nameInp(sh *Shell, zz int, out *string) int {
	return shInp(sh, 9, "-AZ-az '.-", zz, out, 16)
}

// MENU:6015-6042: the leader, then four more (Return fills in the defaults).
func menuNames(sh *Shell, n []string) {
	m := sh.m
	var zpos [5][2]int
	ampDfw(m, 7, 0, 102, 279, 89)
	ampWind(m, 7)
	shPrint(sh, "\f\r")
	ampImage(m, 1, 7, 0)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "What is the first name of the wagon leader? ")
	nameInp(sh, 1, &n[0])
	ampCo(m, -2147483647-1, -2147483647-1) // 6020
	shPrint(sh, "\x06\r")
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrint(sh, "What are the first names of the four other members in your party? \r\r")
	var zx int
	var y int
	var zy int
	ampGcp(m, &zx, &y)
	ampCo(m, -2147483647-1, 81)
	shPrint(sh, "(Enter names or press Return)\x03\r")
	ampCo(m, zx, y) // 6021
	for l := 0; l <= 4; l++ {
		shPrintf(sh, "%d. ", l+1)
		ampGcp(m, &zx, &zy)
		shPrint(sh, "\r")
		zpos[l][0] = zx
		zpos[l][1] = zy
	}
	shPrint(sh, "\r")
	ampCo(m, zpos[0][0], zpos[0][1]) // 6030
	shPrintf(sh, "%s\r", n[0])
	for l := 1; l <= 4; l++ {
		z := ""
		ampCo(m, zpos[l][0], zpos[l][1])
		nameInp(sh, 0, &z)
		if at(z, 0) == 0 { // Return: defaults from here on
			for ; l <= 4; l++ {
				ampCo(m, zpos[l][0], zpos[l][1])
				shPrintf(sh, "%s\r", n[l])
			}
			break
		}
		n[l] = csprintf(16, "%s", z) // 6035
	}
	for { // 6040
		ampCo(m, -2147483647-1, 81)
		ampCel(m)
		shPrint(sh, "Are these names correct? ")
		if shYesno(sh) == 'Y' {
			return
		}
		ampCo(m, -2147483647-1, 81) // 6041
		ampCel(m)
		shPrint(sh, "Change which name? ")
		var c string
		shInp(sh, 1, "-15", 1, &c, 4)
		z := atoi(c) - 1
		ampCo(m, zpos[z][0], zpos[z][1])
		ampCel(m)
		nm := ""
		nameInp(sh, 0, &nm)
		if at(nm, 0) == 0 {
			ampCo(m, zpos[z][0], zpos[z][1])
			shPrintf(sh, "%s\r", n[z])
			nm = csprintf(16, "%s", n[z])
		}
		n[z] = csprintf(16, "%s", nm) // 6042
	}
}

// MENU:9000 after the names: "Going back to 1848..."
func menuGoingBack(sh *Shell) {
	m := sh.m
	ampWind(m, -2147483647-1)
	ampDun(m, "L0.PCK", sh.pa, 16)
	ampCst(m, sh.st)
	shBox(sh, 49, 160, 49+170, 180)
	shPrint(sh, "Going back to 1848...\r")
	shLoading(sh)
}

// ---------------------------------------------------------------------------
// Boot: the MECC title, unpacked to page 1 by the boot loader ($7400) while
// the rest of the disk loads.
// ---------------------------------------------------------------------------
// The title stays up for 2 s, or until a key (which is not passed on). The
// original showed it for 12 s while the rest of the game loaded from disk.
func bootTitle(sh *Shell) {
	m := sh.m
	if m.load != nil {
		m.load(m.loadCtx, "FONT", m.ram[0x6BEB:], 0x7024-0x6BEB) // part of the extension
	}
	var rle [4096]uint8
	n := func() int {
		if m.load != nil {
			return m.load(m.loadCtx, "TITLE.RLE", rle[:], 4096)
		}
		return -1
	}()
	row := 0
	col := 0
	for p := 0; p < n && col < 40; {
		c := int(rle[postInc(&p)])
		if c == 0xC0 {
			break
		}
		k := c&0x3F + 1
		if c < 0x40 {
			for i := 0; i < k && p < n; i++ {
				for {
					m.ram[0x2000+int(hiresRow(row))+col] = rle[postInc(&p)]
					if preInc(&row) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		} else if c < 0x80 {
			v := int(rle[postInc(&p)])
			for i := 0; i < k; i++ {
				for {
					m.ram[0x2000+int(hiresRow(row))+col] = uint8(v)
					if preInc(&row) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		} else {
			a := int(rle[p])
			b := int(rle[p+1])
			p += 2
			for i := 0; i < k; i++ {
				for {
					m.ram[0x2000+int(hiresRow(row))+col] = uint8(a)
					if preInc(&row) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
				for {
					m.ram[0x2000+int(hiresRow(row))+col] = uint8(b)
					if preInc(&row) == 192 {
						row = 0
						col++
					}
					if !(0 != 0) {
						break
					}
				}
			}
		}
	}
	m.sess.note(m,
		heading{words: "The Oregon Trail", page: 0x20, y: 51, h: 16, c1: 6, c2: 33, inverse: true},
		heading{words: "minnesota educational computing corporation", page: 0x20, y: 159, h: 11, c2: 40},
		heading{words: "COPYRIGHT 1985", page: 0x20, y: 174, h: 7, c1: 27, c2: 40, inverse: true})
	m.page2 = 0
	if m.version != "" { // the version in the title's bottom right corner, as the
		hp := int(m.hpag)
		w := 7 * len(m.version)      // family's games show it (6 in, 4 up)
		m.hpag = 0x20                // on the title's page, in the Apple's own text on its
		ampDfw(m, 6, 0, 0, 280, 192) // own black cells (white on the green band fringes into colour)
		ampWind(m, 6)
		ampBox(m, (280-8-w)/7*7, 180, 279, 189, 4) // in the green band (180-191), on whole bytes
		ampDfw(m, 7, 280-6-w, 192-4-8, w, 9)
		ampWind(m, 7)
		ampPrint(m, m.version)
		m.hpag = uint8(hp)
		ampWind(m, 0)
	}
	for f := 0; f < 120 && machKeyPeek(m)&0x80 == 0; f++ {
		machAdvance(m, 17008)
	}
	machKeyClear(m)
	m.page2 = 1
}

// ---------------------------------------------------------------------------
// MENU:100-1020
// ---------------------------------------------------------------------------
func menuStart(sh *Shell) {
	m := sh.m
	sh.common = 0
	sh.pa = 12288
	sh.st = 14848
	sh.sa = 37380
	ampRfl(m, "FIRST.IMA", 49152) // 110
	ampRfl(m, "OREGON.IMA", 37380)
	ampCst(m, sh.st)
	if m.sound == 255 {
		m.sound = 1 // 130
	}
	ampHook(m) // 140
	shPrint(sh, "\f\r")
	ampHsp(m, 2, 0)
	ampDft(m, 7, 49152)
	ampDft(m, 15, 51944)
	ampWind(m, -2147483647-1)
}
