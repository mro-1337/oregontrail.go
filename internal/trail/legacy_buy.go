// Ported from OpenTrail src/legacy/buy.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// BUY SUPPLIES: the departure month and Matt's General Store (display side).
// The engine keeps the quantities and the bill (game.c: buy_supplies).

package trail

var M = [6]string{"February", "March", "April", "May", "June", "July"}
var SP = [3]string{"wagon wheel", "wagon axle", "wagon tongue"}
var ITEMS = [6]string{
	"Covered wagon", "Oxen", "Food", "Clothing",
	"Ammunition", "Spare parts",
}
var sTb string      // TB$: "Bill so far"
var sPartsIntro int // 800's text is up for the part prompts
// 200: V -> "12.34"
func money(cents int, buf *string) string {
	return a2Money(cents, buf)
}

// 910-950: the cost of item L in cents.
func itemCost(mt *Matt, l int) int {
	switch l {
	case 1:
		return 4000 * mt.yokes
	case 2:
		return 20 * mt.food
	case 3:
		return 1000 * mt.clothing
	case 4:
		return 200 * mt.boxes
	case 5:
		return 1000 * (mt.parts[0] + mt.parts[1] + mt.parts[2])
	}
	return 0
}

// 6000-6110
func buyMonth(sh *Shell) int {
	m := sh.m
	for {
		ampDft(m, 7, 49152)
		shPrint(sh, "\f\r")
		ampImage(m, 3, 10, 0)
		ampImage(m, 3, 10, 177)
		ampDfw(m, 1, 15, 19, 260, 172)
		ampWind(m, 1)
		shPrintf(sh, "\rIt is 18%d.  Your jumping off place for Oregon is Independence, Missouri.  You must decide which month to leave Independence.\r\r\r", int(sh.g.mem[901]))
		for l := 1; l <= 5; l++ {
			shPrintf(sh, "   %d. %s\r", l, M[l])
		}
		shPrint(sh, "   6. Ask for advice\r\r\rWhat is your choice? ")
		var z string
		shInp(sh, 1, "-16", 1, &z, 4)
		c := atoi(z)
		if c != 6 {
			return c
		}
		ampWind(m, 0) // 6100
		ampBox(m, 0, 19, 279, 191, -2147483647-1)
		ampImage(m, 3, 10, 164)
		ampDfw(m, 1, 15, 25, 255, 172)
		ampWind(m, 1)
		shPrint(sh, "You attend a public meeting held for \"folks with the California - Oregon fever.\"  You're told:\r\rIf you leave too early, there won't be any grass for your oxen to eat.  ")
		shPrint(sh, "If you leave too late, you may not get to Oregon before winter comes.  If you leave at just the right time, there will be green grass and the weather will still be cool.\r")
		shSpace(sh)
	}
}

// 1005 + 2000-2030
func buyIntro(sh *Shell, myCents int) {
	m := sh.m
	var k string
	ampDun(m, "L0.PCK", sh.pa, 16)
	ampCst(m, sh.st)
	shBox(sh, 21, 84, 256, 140)
	shPrintf(sh, "Before leaving Independence, you should buy equipment and supplies.  You have $%s in cash, but you don't have to spend it all now.\r", money(myCents, &k))
	shBoxDone(sh)
	shRestore(sh)
	shBox(sh, 14, 112, sh.x2, sh.y2) // 2000: Y1 = 112: X1 = 14, X2 and Y2 kept
	shPrint(sh, "You can buy whatever you need at Matt's General Store.\r")
	shBoxDone(sh)
	ampWind(m, 0) // 2010
	shPrint(sh, "\f\r\rHello, I'm Matt.  So you're going to Oregon!  I can fix you up with what you need:\r")
	ampImage(m, 4, 0, 50) // 2020
	ampDfw(m, 1, 70, 60, 200, 131)
	ampWind(m, 1)
	ampIn(m, -16)
	shPrint(sh, "\r\r- a team of oxen to pull your wagon\r\r- clothing for both summer and winter\r")
	shSpace(sh)
	ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	ampCo(m, -2147483647-1, -2147483647-1) // 2030
	shPrint(sh, "- plenty of food for the trip\r\r- ammunition for your rifles\r\r- spare parts for your wagon\r")
	ampIn(m, -2147483647-1)
	shSpace(sh)
	ampDft(m, 7, 37380) // 1005
	ampWind(m, -2147483647-1)
	ampBox(m, 0, 0, 279, 45, -2147483647-1)
	ampBox(m, 50, 0, 279, 191, -2147483647-1)
}

// "Bill so far" box (1010, 510, 811)
func billSoFar(sh *Shell, x int, y int) {
	ampCo(sh.m, x, y)
	shPrintf(sh, "Bill so far: %s\r", sTb)
}

// 3000-3030 and the 1010 display for the chosen item.
func buyMenu(sh *Shell, mt *Matt, change int) int {
	m := sh.m
	g := sh.g
	var z string
	var k string
	sPartsIntro = 0
	sTb = csprintf(24, "$%s", money(mt.billCents, &z)) // 4000: TB$
	ampWind(m, -2147483647-1)                          // 3000
	ampBox(m, 50, 0, 279, 191, -2147483647-1)
	ampDfw(m, 1, 60, 10, 219, 181)
	ampBox(m, 50, 5, 270, 7, 1)
	ampBox(m, 50, 47, 270, 49, 1)
	ampBox(m, 50, 100, 270, 102, 1)
	ampWind(m, 1)
	shPrint(sh, "  Matt's General Store\r  Independence, Missouri\r\r") // 3010
	var zx int
	var zy int
	ampGcp(m, &zx, &zy)
	var date string
	date = csprintf(32, "%s %d, 18%d", M[int(g.mem[902])-2], int(g.mem[903]), int(g.mem[901]))
	ampCo(m, 199-len(date)*8, zy)
	shPrintf(sh, "%s\r\r", date)
	ampGcp(m, &zx, &zy) // 3015
	ampCo(m, zx, zy-2)
	for l := 1; l <= 5; l++ {
		var v string
		var line string
		v = csprintf(24, "   $%s", money(itemCost(mt, l), &z))
		line = csprintf(24, "%s", a2Right(v, 8)) // RIGHT$("   $" + Z$, 8)
		shPrintf(sh, "%d. %s", l, ITEMS[l])
		ampGcp(m, &zx, &zy)
		shPrint(sh, "\r")
		ampCo(m, 135, zy)
		shPrintf(sh, "%s\r", line)
	}
	ampWind(m, -2147483647-1) // 3020
	ampCo(m, 111, 106)
	{
		var t string
		t = csprintf(32, "   %s", sTb)
		shPrintf(sh, "Total bill: %s\r", a2Right(t, 8))
		t = csprintf(32, "    $%s", money(g.myCents, &z))
		k = csprintf(24, "%s", a2Right(t, 8))
	}
	ampCo(m, 61, 135)
	shPrintf(sh, "Amount you have: %s\r", k)
	ampDfw(m, 1, 70, 150, 180, 41) // 3030
	ampWind(m, 1)
	ampCo(m, 0, 23)
	shPrint(sh, "Press SPACE BAR to leave store\r")
	usr(m, 1)
	ampCo(m, -2147483647-1, -2147483647-1)
	shPrintf(sh, "Which item would you like to %s? ", iif(change != 0, "change", "buy"))
	// 250-255: a one-key field: 1-5 then Return, or the space bar at once
	ampGcp(m, &zx, &zy)
	var key int
	for {
		ampCo(m, zx, zy)
		ampCel(m)
		shPrint(sh, "\x7f\r")
		key = usr(m, 5) - 128
		if key == 32 {
			break
		}
		if key < 49 || key > 53 {
			continue
		}
		ampCo(m, zx, zy)
		shPrintf(sh, "%c\x7f\r", key)
		var k2 int
		for {
			k2 = usr(m, 5) - 128
			if !(k2 != 127 && k2 != 8 && k2 != 13) {
				break
			}
		}
		if k2 == 13 {
			break
		}
	}
	shPrint(sh, "\r")
	c := iif(key == 32, 0, key-'0')
	if c != 0 { // 1010
		ampWind(m, -2147483647-1)
		v := mt.billCents - itemCost(mt, c)
		sTb = csprintf(24, "$%s", money(v, &z))
		ampBox(m, 50, 35, 279, 191, -2147483647-1)
		ampBox(m, 50, 29, 270, 31, 1)
		ampDfw(m, 1, 60, 40, 219, 151)
		ampWind(m, 1)
		billSoFar(sh, 0, 142)
		ampCo(m, -2147483647-1, -2147483647-1)
	}
	return c
}

// 400-815: the item's prompt; returns the quantity.
func buyQty(sh *Shell, item int, part int) int {
	m := sh.m
	var z string
	switch item {
	case 1:
		ampImage(m, 8, 150, 140)
		shPrint(sh, "\r\rThere are 2 oxen in a yoke; I recommend at least 3 yoke.  I charge $40 a yoke.\r\rHow many yoke do you\rwant? ")
		shInp(sh, 1, "-19", 1, &z, 8)
		return atoi(z)
	case 2:
		ampImage(m, 2, 150, 140)
		shPrint(sh, "I recommend you take at least 200 pounds of food for each person in your family.  I see that you have 5 people in all.  You'll need flour, sugar, bacon, and coffee.  My price is 20 cents a pound.\r\r")
		shPrint(sh, "How many pounds of food do you want? ")
		shInp(sh, 4, "-09", 1, &z, 8)
		return atoi(z)
	case 3:
		ampImage(m, 5, 146, 140)
		shPrint(sh, "\rYou'll need warm clothing in the mountains.  I recommend taking at least 2 sets of clothes per person.  Each set is $10.00.\r")
		shPrint(sh, "\rHow many sets of clothes do you want? ")
		shInp(sh, 2, "-09", 1, &z, 8)
		return atoi(z)
	case 4:
		shPrint(sh, "\r\r\r")
		ampImage(m, 6, 149, 140)
		shPrint(sh, "I sell ammunition in boxes of 20 bullets.  Each box costs $2.00.\r\rHow many boxes do\ryou want? ")
		shInp(sh, 2, "-09", 1, &z, 8)
		return atoi(z)
	default:
		if sPartsIntro == 0 { // 800
			sPartsIntro = 1
			ampImage(m, 3, 150, 133)
			shPrint(sh, "It's a good idea to have a few spare parts for your wagon.  Here are the prices:\r")
			ampIn(m, 8)
			shPrint(sh, "\r")
			for l := 0; l <= 2; l++ {
				var zx int
				var zy int
				shPrintf(sh, " %s", SP[l])
				ampGcp(m, &zx, &zy)
				shPrint(sh, "\r")
				ampCo(m, 109, zy)
				shPrint(sh, "- $10 each\r")
			}
			ampIn(m, -2147483647-1)
			ampDfw(m, 1, 60, 114, 219, 18) // 810
			ampWind(m, 1)
		}
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		ampCo(m, -2147483647-1, -2147483647-1)
		shPrintf(sh, "How many %ss? ", SP[part])
		shInp(sh, 1, "-09", 1, &z, 8)
		return atoi(z)
	}
}

func buyMsg(sh *Shell, msg int, part int) {
	m := sh.m
	var a string
	var b string
	switch msg {
	case MATT_MSG_FOOD_LIMIT: // 510
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		ampCo(m, -2147483647-1, -2147483647-1)
		shPrint(sh, "\r\rYour wagon may only carry 2000 pounds of food.\r")
		shSpace(sh)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
		billSoFar(sh, 0, 142)
		ampCo(m, -2147483647-1, -2147483647-1) // & CO: GOTO 500
	case MATT_MSG_PART_LIMIT: // 811
		ampCo(m, -2147483647-1, -2147483647-1)
		shPrint(sh, "\x06")
		shPrintf(sh, "Your wagon may only carry 3 %ss.\r", SP[part])
		ampWind(m, 0)
		shBoxDone(sh)
		billSoFar(sh, 60, 184)
		ampWind(m, 1)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	case MATT_MSG_OVER_BUDGET: // 5000
		ampDfw(m, 1, 60, 130, 219, 61)
		ampWind(m, 1)
		shPrint(sh, "\x06")
		b = csprintf(24, "$%s", money(sh.g.matt.billCents, &a))
		shPrintf(sh, "Okay, that comes to a total of %s.  But I see that you only have $%s.  We'd better go over the list again.\r", b, money(sh.g.myCents, &a))
		shBoxDone(sh)
		ampWind(m, 1)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	case MATT_MSG_NO_OXEN: // 5006
		ampDfw(m, 1, 60, 130, 219, 61)
		ampWind(m, 1)
		shPrint(sh, "\x06")
		shPrint(sh, "\x06Don't forget, you'll need oxen to pull your wagon.\r")
		shBoxDone(sh)
		ampWind(m, 1)
		ampBox(m, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1, -2147483647-1)
	}
}

// 5010-5020
func buyDepart(sh *Shell) {
	m := sh.m
	ampWind(m, 0)
	ampBox(m, 50, 0, 279, 191, -2147483647-1)
	ampDfw(m, 1, 60, 60, 190, 131)
	ampWind(m, 1)
	shPrint(sh, "Well then, you're ready to start.  Good luck!  You have a long and difficult journey ahead of you.\r")
	shSpace(sh)
	ampDun(m, "L0.PCK", sh.pa, 16)
	ampCst(m, sh.st)
	shBox(sh, 42, 160, 231, 180)
	shPrint(sh, "Now loading the wagon...\r")
	shLoading(sh)
	ampRfl(m, "EVENTS.IMA", 52200)
	ampRfl(m, "MS0.BIN", 51944)
	ampRfl(m, "PRAIRIE.IMA", 49152)
	// & RNH,"OREGON TRAIL": RUN clears its variables (the leg's icon NI is
	// 0 until 3000 sets it, so the first scene unpacks image 0), then its
	// windows (29000, 29004)
	sh.fx = 0
	sh.ix = sh.fx
	sh.wg = sh.ix
	sh.ni = sh.wg
	clear(sh.ia[:])
	sh.goff = 0
	sh.cc = sh.goff
	sh.y2 = 0
	sh.x2 = sh.y2
	sh.y1 = sh.x2
	sh.x1 = sh.y1
	sh.td = ""
	ampDfw(m, 4, 80, 30, 199, 161)
	ampDfw(m, 3, 28, 100, 210, 37)
	ampDfw(m, 2, 0, 25, 279, 45)
	ampDfw(m, 1, 0, 73, 279, 118)
	ampDfw(m, 5, 135, 125, 144, 57)
}
