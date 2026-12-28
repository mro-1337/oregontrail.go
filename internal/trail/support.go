// Helpers that stand in for the C library and C's own idioms in the ported
// files, and Applesoft's text conventions (OpenTrail src/engine/a2str.c,
// Copyright (c) 2026 Dan Heskett, MIT).

package trail

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ARG_NONE marks an omitted argument of an & command.
const ARG_NONE = math.MinInt32

type (
	// IoFn answers one request of the engine: draw a screen, return the choice.
	IoFn func(ctx any, g *Game, r *Req) int
	// RndFn is Applesoft's RND: the next number in [0, 1).
	RndFn func(state any) float64
	// TopTen is HI$(0..9, name / points / rating).
	TopTen = [10][3]string
)

type integer interface {
	~int | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func iif[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}

func postInc[T integer](p *T) T { v := *p; *p++; return v }
func postDec[T integer](p *T) T { v := *p; *p--; return v }
func preInc[T integer](p *T) T  { *p++; return *p }
func preDec[T integer](p *T) T  { *p--; return *p }

func assign[T any](p *T, v T) T { *p = v; return v }

// at reads a character as C does: past the end is the terminating 0.
func at(s string, i int) uint8 {
	if i < 0 || i >= len(s) {
		return 0
	}
	return s[i]
}

func strcmp(a, b string) int { return strings.Compare(a, b) }

func strncmp(a, b string, n int) int {
	return strings.Compare(a[:min(n, len(a))], b[:min(n, len(b))])
}

func atoi(s string) int {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	v, _ := strconv.Atoi(s[:n])
	return v
}

// csprintf is snprintf into a buffer of n bytes: the result is cut to n-1.
func csprintf(n int, format string, args ...any) string {
	s := fmt.Sprintf(format, args...)
	if len(s) > n-1 {
		s = s[:n-1]
	}
	return s
}

// a2Val is VAL: the leading number, spaces ignored, 0 when there is none.
func a2Val(s string) float64 {
	s = strings.ReplaceAll(s, " ", "")
	n := 0
	for n < len(s) && (s[n] >= '0' && s[n] <= '9' || strings.IndexByte(".-+Ee", s[n]) >= 0) {
		n++
	}
	for ; n > 0; n-- {
		if v, err := strconv.ParseFloat(s[:n], 64); err == nil {
			return v
		}
	}
	return 0
}

// a2Str is STR$(v): up to 9 significant digits, no zero before the point.
func a2Str(v float64, buf *string) string {
	s := applesoft(v)
	if buf != nil {
		*buf = s
	}
	return s
}

func applesoft(v float64) string {
	if v == 0 {
		return "0"
	}
	mant, exp, _ := strings.Cut(strconv.FormatFloat(math.Abs(v), 'e', 8, 64), "e")
	digits := strings.TrimRight(strings.Replace(mant, ".", "", 1), "0")
	e, _ := strconv.Atoi(exp)
	sign := iif(v < 0, "-", "")
	switch {
	case e < -2 || e >= 9:
		s := digits[:1]
		if len(digits) > 1 {
			s += "." + digits[1:]
		}
		return fmt.Sprintf("%s%sE%+03d", sign, s, e)
	case e < 0:
		return sign + "." + strings.Repeat("0", -1-e) + digits
	case len(digits) <= e+1:
		return sign + digits + strings.Repeat("0", e+1-len(digits))
	}
	return sign + digits[:e+1] + "." + digits[e+1:]
}

// a2Money is OREGON TRAIL:200's money format ("12.05") from whole cents.
func a2Money(cents int, buf *string) string {
	k := "0" + applesoft(float64(cents))
	s := applesoft(math.Floor(float64(cents)/100)) + "." + k[len(k)-2:]
	if buf != nil {
		*buf = s
	}
	return s
}

// a2ItemName is RIVER.LIB / LF.LIB / FLOAT 50250 and TRADE.LIB 50250: I$(item)
// made singular when qty = 1. TRADE.LIB's also singularises oxen ("ox").
func a2ItemName(item int, qty float64, tradeRules int, out *string, _ int) {
	name := ITEM[item]
	trade := tradeRules != 0 && item == 2
	switch {
	case qty != 1 || !(item == 8 || item == 3 || strings.HasSuffix(name, "s") || trade):
	case item != 8 && item != 3:
		name = name[:len(name)-1-b2i(trade)]
	default:
		x := 6 - 2*b2i(item == 3)
		name = name[:x-1] + name[x:]
	}
	*out = name
}

// seqRead reads one field of a DOS text file: it ends with CR, high bits masked.
func seqRead(file []uint8, size int, pos *int, out *string, n int) int {
	var b []byte
	found := 0
	for *pos < size {
		c := file[*pos] & 0x7F
		*pos++
		if c == '\r' {
			found = 1
			break
		}
		if len(b) < n-1 {
			b = append(b, c)
		}
	}
	*out = string(b)
	return found
}

func seqWrite(file []uint8, size int, pos *int, s string) {
	for i := 0; i < len(s) && *pos < size; i++ {
		file[*pos] = s[i]
		*pos++
	}
}

var originalTop = TopTen{ // MANAGEMENT:20000-20010
	{"Stephen Meek", "7650", "Trail guide"}, {"David Hastings", "5694", "Adventurer"},
	{"Andrew Sublette", "4138", "Adventurer"}, {"Celinda Hines", "2945", "Greenhorn"},
	{"Ezra Meeker", "2052", "Greenhorn"}, {"William Vaughn", "1401", "Greenhorn"},
	{"Mary Bartlett", "937", "Greenhorn"}, {"William Wiggins", "615", "Greenhorn"},
	{"Charles Hopper", "396", "Greenhorn"}, {"Elijah White", "250", "Greenhorn"},
}

func toptenRead(p *Persist, hi [][3]string) {
	pos := 0
	for l := 0; l < 10; l++ {
		for k := 0; k < 3; k++ {
			seqRead(p.hiscore[:], SEQ_SIZE, &pos, &hi[l][k], OT_NAME_MAX)
		}
	}
}

func toptenWrite(p *Persist, hi [][3]string) {
	pos := 0
	seqWrite(p.hiscore[:], SEQ_SIZE, &pos, "L\r") // write-protect probe (WIN:535)
	pos = 0
	for l := 0; l < 10; l++ {
		for k := 0; k < 3; k++ {
			seqWrite(p.hiscore[:], SEQ_SIZE, &pos, hi[l][k]+"\r")
		}
	}
}

func persistResetTopten(p *Persist) {
	hi := originalTop
	toptenWrite(p, hi[:])
}

const (
	A2_HZ       = 1020484 // average 6502 cycles per second
	SEQ_SIZE    = 1024
	OT_NAME_MAX = 16
	OT_LOSS_MAX = 12
)

// ---------------------------------------------------------------------------
// The engine's plumbing: requests, and leaving a game from any depth
// ---------------------------------------------------------------------------

func splitmix(state any) float64 {
	s := state.(*uint64)
	*s += 0x9E3779B97F4A7C15
	z := *s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	z ^= z >> 31
	return float64(z>>11) / 9007199254740992.0
}

// observe, when set, sees the game before each request (tests).
var observe func(g *Game)

func otAsk(g *Game, r *Req) int {
	if observe != nil {
		observe(g)
	}
	return g.io(g.ioCtx, g, r)
}

type gameEnded struct{ g *Game } // unwinds a game: TOMB.LIB / FLOAT "& RNH,MENU"

func gameOver(g *Game, o int) {
	g.outcome = o
	panic(gameEnded{g})
}

// gamePlay plays one game from "1. Travel the trail" to its end.
func gamePlay(g *Game) (o int) {
	defer func() {
		if r := recover(); r != nil {
			if e, ok := r.(gameEnded); ok && e.g == g {
				o = g.outcome
				return
			}
			panic(r)
		}
	}()
	menuNewGame(g)
	buySupplies(g)
	trailRun(g)
	return g.outcome
}

// ---------------------------------------------------------------------------
// PRINT, and the menu's Esc Esc
// ---------------------------------------------------------------------------

func ampPrint(m *Mach, s string) {
	for i := 0; i < len(s); i++ {
		textPutc(m, int(s[i]))
	}
}

func shPrint(sh *Shell, s string) { ampPrint(sh.m, s) }

func shPrintf(sh *Shell, format string, args ...any) {
	ampPrint(sh.m, fmt.Sprintf(format, args...))
}

// setAt writes one character of a C string: a 0 ends it there.
func setAt(s *string, i int, c uint8) {
	b := []byte(*s)
	for len(b) <= i {
		b = append(b, 0)
	}
	b[i] = c
	if c == 0 {
		b = b[:i]
	}
	*s = string(b)
}

// a2Right is RIGHT$(s, n).
func a2Right(s string, n int) string { return s[max(0, len(s)-n):] }

func abs(v int) int { return max(v, -v) }
