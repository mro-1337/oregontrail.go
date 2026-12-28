package trail

import (
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"testing"
)

type stop struct{}

// runScript plays random keys and returns a digest of every screen. The C
// program it is compared with is OpenTrail's own code driven the same way.
func runScript(seed uint32, maxFrames int, pool, pre string, god bool) string {
	var out strings.Builder
	h := uint64(1469598103934665603)
	frame, wait := 0, 0
	first := seed
	var s *Session
	idle := func() {
		m, g := &s.m, &s.g
		frame++
		if frame%5 == 0 {
			p := s.Page()
			for i := 0; i < 8192; i += 8 {
				h = (h ^ binary.LittleEndian.Uint64(p[i:])) * 1099511628211
			}
		}
		if frame%20000 == 0 {
			fmt.Fprintf(&out, "%d %016x %d lm%d d%d.%d np%d food%v my%d\n", frame, h, m.cycles, g.lm, g.am, g.ad, g.np, applesoftG(g.pf), g.myCents)
		}
		if frame >= maxFrames {
			panic(stop{})
		}
		if wait > 0 {
			wait--
			return
		}
		if frame < 300 || s.KeyPending() {
			return
		}
		var k byte
		if pre != "" {
			k, pre = pre[0], pre[1:]
		} else {
			seed = seed*1103515245 + 12345
			k = pool[(seed>>16)%uint32(len(pool))]
		}
		switch k {
		case '~':
			k = 13
		case '^':
			k = 27
		case '<':
			k = 8
		case '>':
			k = 21
		case '@':
			k = 1
		}
		s.Key(k)
		wait = 3
	}
	hunt := H // the card keeps its RAM between hunts: start clean
	defer func() { H = hunt }()
	H = huntState{}
	s = NewSession(Options{Idle: idle, Sound: true, Sysop: true})
	s.Seed(uint64(first) * 1000003)
	if god {
		observe = func(g *Game) {
			if g.lm == 0 && g.m == 0 {
				return
			}
			g.h, g.pf, g.inv[8], g.inv[2], g.inv[3], g.inv[4] = 20, 900, 900, 8, 9, 300
			g.inv[5], g.inv[6], g.inv[7] = 2, 2, 2
			g.myCents = max(g.myCents, 50000)
		}
		defer func() { observe = nil }()
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(stop); !ok {
					panic(r)
				}
			}
		}()
		s.Run()
	}()
	fmt.Fprintf(&out, "end %d %016x %d clicks %d\n", frame, h, s.m.cycles, s.m.clicks)
	t := uint64(1469598103934665603)
	for _, b := range s.bodies() {
		for _, c := range b {
			t = (t ^ uint64(c)) * 1099511628211
		}
	}
	fmt.Fprintf(&out, "persist %016x\n", t)
	return out.String()
}

func applesoftG(v float64) string { return strings.TrimSuffix(fmt.Sprintf("%.6g", v), "") }

// TestAgainstC compares whole games with the original C, frame by frame.
// OREGON_CDIFF names the C driver; without it the test only checks that random
// play never crashes.
func TestAgainstC(t *testing.T) {
	c := os.Getenv("OREGON_CDIFF")
	n := 6
	if c != "" {
		n = 40
	}
	pools := []string{"12345~~ YN", "123456789~~~~   YYYYNN0A", "1111~~~~   YYN<> ", "18~ <>  YY~3", "1234 ~Y~ ^@5"}
	r := rand.New(rand.NewSource(1848))
	for i := 0; i < n; i++ {
		seed, pool, god := uint32(i+1), pools[i%len(pools)], i%3 != 2
		pre := ""
		if i%2 == 0 {
			pre = fmt.Sprintf("1%dZeke~~Y%d  1%d~2%d~", 1+r.Intn(3), 1+r.Intn(5), 3+r.Intn(5), 500+r.Intn(900))
		}
		frames := 300000
		got := runScript(seed, frames, pool, pre, god)
		if c == "" {
			continue
		}
		g := "0"
		if god {
			g = "1"
		}
		b, err := exec.Command(c, fmt.Sprint(seed), fmt.Sprint(frames), pool, pre, g).Output()
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != got {
			t.Errorf("seed %d pool %q pre %q differs:\n--- C\n%s--- Go\n%s", seed, pool, pre, b, got)
			if t.Failed() && i > 5 {
				return
			}
		}
	}
}
