package trail

import (
	"embed"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Assets are the original's files (pictures, tunes, font), as OpenTrail
// recovered them. See NOTICE: they are not covered by the MIT License.
//
//go:embed assets/*.bin
var assets embed.FS

// Session is one player's game: the emulated machine, the programs that draw
// on it, and the shared files.
type Session struct {
	m    Mach
	g    Game
	sh   Shell
	p    Persist
	dir  string
	idle func()

	inGame   bool
	sysop    bool // may use the original's Management Options (Ctrl-A)
	onNote   func(pitch int, ms float64)
	overlay  *Mach
	glyphs   []Glyph
	asking   bool
	word     int
	last     Glyph
	boxes    []*box // message boxes, the newest last
	boxing   bool
	headings []heading
}

// Options configure a session.
type Options struct {
	DataDir string // where the Top Ten and the tombstones are kept ("" = nowhere)
	Sysop   bool
	Sound   bool
	Version string
	Rnd     RndFn // nil: seeded from the clock
	// Idle is called every 1/60 s of game time: show the page, pump input,
	// and pace to real time. It may panic to leave the game.
	Idle func()
	// Note is called for every note of a tune (pitch 1..50, 0 a rest).
	Note func(pitch int, ms float64)
}

// NewSession powers the machine on.
func NewSession(o Options) *Session {
	s := &Session{dir: o.DataDir, idle: o.Idle, sysop: o.Sysop, onNote: o.Note}
	sessions = s
	persistDefault(&s.p)
	s.loadFiles()
	shPowerOn(&s.m)
	s.m.sess = s
	s.m.sound = b2i(o.Sound)
	s.m.version = o.Version
	s.m.load = func(_ any, name string, buf []uint8, max int) int {
		b, err := assets.ReadFile("assets/" + name + ".bin")
		if err != nil {
			return -1
		}
		return copy(buf[:min(max, len(buf))], b)
	}
	s.m.idle = func(any) {
		if s.idle != nil {
			s.idle()
		}
	}
	s.m.text.onEscape = s.onEscape
	s.sh.m, s.sh.g, s.sh.persist, s.sh.rnd = &s.m, &s.g, &s.p, o.Rnd
	return s
}

// Seed sets the emulated clock, which seeds the games' random numbers.
func (s *Session) Seed(v uint64) { s.m.cycles = v; s.m.frameAt = v }

// Key types one Apple II key code.
func (s *Session) Key(k byte) {
	if k == 1 && !s.sysop {
		return // Ctrl-A at the main menu: Management Options erase shared files
	}
	machKeyPush(&s.m, k)
}

// KeyPending reports whether a typed key has not been read yet.
func (s *Session) KeyPending() bool { return s.m.kbd&0x80 != 0 || s.m.kqHead != s.m.kqTail }

// Waiting reports whether the game is blocked on a key.
func (s *Session) Waiting() bool { return s.m.waiting != 0 }

// Hunting reports whether a hunt is on the field.
func (s *Session) Hunting() bool { return H.running != 0 }

// Page is the 8K hi-res page shown, in the Apple's own layout.
func (s *Session) Page() []byte {
	m := &s.m
	if s.overlay != nil {
		m = s.overlay
		return m.ram[int(m.hpag)<<8:][:8192]
	}
	if m.page2 != 0 {
		return m.ram[0x4000:0x6000]
	}
	return m.ram[0x2000:0x4000]
}

// RowOffset is where row y starts within a page.
func RowOffset(y int) int { return int(hiresRow(y)) }

// AskQuit puts the quit dialog over the screen, or takes it off. The dialog is
// drawn on a scratch copy, so the game's memory and clock are untouched.
func (s *Session) AskQuit(on bool) {
	if !on {
		s.overlay = nil
		return
	}
	s.asking = true
	defer func() { s.asking = false }()
	c := s.m
	c.idle, c.sess = nil, s
	c.text.onEscape = nil
	c.load(nil, "FONT", c.ram[0x6BEB:], 0x7024-0x6BEB)
	c.hpag = iif[uint8](c.page2 != 0, 0x40, 0x20)
	c.text.noparse = 0
	c.text.bn = 0 // whatever the game had buffered stays unprinted
	ampHook(&c)
	ampHsp(&c, 2, 0)
	c.invflg = 0xFF
	overlayBox(&c, quitBox.x1, quitBox.y1, quitBox.x2, quitBox.y2)
	ampPrint(&c, "Do you want to quit\r")
	ampPrint(&c, "the game? (Y/N)")
	textFlush(&c)
	s.overlay = &c
}

// ---------------------------------------------------------------------------
// The menu program (MENU:100-1020), which owns the loop
// ---------------------------------------------------------------------------

type reboot struct{}

// onEscape is Esc Esc (COMMON.LIB:31000): back to the menu. During a game that
// unwinds the game; at the main menu prompt it is MENU:5000.
func (s *Session) onEscape(*Mach) {
	if s.inGame {
		gameAbandon(&s.g)
	}
	if s.sh.jf != 0 {
		panic(reboot{})
	}
}

// Run plays until Idle panics; it never returns by itself.
func (s *Session) Run() {
	for again := false; ; {
		again = s.menuProgram(again)
	}
}

func (s *Session) menuProgram(rebooted bool) (again bool) {
	defer func() {
		if r := recover(); r != nil {
			if _, ok := r.(reboot); !ok {
				panic(r)
			}
			again = true
		}
	}()
	m, sh := &s.m, &s.sh
	if rebooted { // MENU:5000
		ampWind(m, ARG_NONE)
		shPrint(sh, "\x0C\r")
		ampCo(m, 0, 89)
		shPrint(sh, "Insert another diskette.\x03\r")
		shSpace(sh)
		shPrint(sh, "\x0C\r")
	}
	bootTitle(sh)
	menuStart(sh)
	for {
		ampBox(m, ARG_NONE, ARG_NONE, ARG_NONE, ARG_NONE, ARG_NONE) // 1000
		ampImage(m, 2, 1, 10)
		ampImage(m, 3, 8, 40)
		sh.jf = 1 // 1005
		ampDfw(m, 7, 32, 63, 245, 188)
		ampWind(m, 7)
		ampVsp(m, 3, ARG_NONE)
		shPrint(sh, "You may:\r\r")
		shPrint(sh, "  1. Travel the trail\r  2. Learn about the trail\r  3. See the Oregon Top Ten\r")
		shPrintf(sh, "  4. Turn sound %s\r", SB[1-b2i(m.sound != 0)])
		shPrint(sh, "\r") // 1015
		ampImage(m, 3, 8, 164)
		shPrint(sh, "What is your choice? ")
		var z string
		shInp(sh, 1, "\x01-14", 1, &z, 4)
		sh.jf = 0
		ampVsp(m, ARG_NONE, ARG_NONE)
		s.loadFiles() // other players may have finished since
		switch at(z, 0) {
		case 1:
			shPrint(sh, "\x0C\r")
			ampWind(m, ARG_NONE)
			ampCo(m, 0, 89)
			shPrint(sh, "Getting Management Options...\r")
			shLoading(sh)
			management(sh)
			menuStart(sh) // & RNH,"MENU"
		case '1':
			s.newGame()
		case '2':
			learn(sh)
		case '3':
			topTen(sh)
		case '4':
			toggleSound(sh)
		}
	}
}

// newGame is MENU:9000.
func (s *Session) newGame() {
	m, sh, g := &s.m, &s.sh, &s.g
	*g = Game{io: screensIo, ioCtx: sh, persist: &s.p}
	if sh.rnd != nil {
		g.rnd, g.rndState = sh.rnd, sh.rndState
	} else {
		g.seed = m.cycles*2654435761 + 1
		g.rnd, g.rndState = splitmix, &g.seed
	}
	s.inGame = true
	o := gamePlay(g)
	s.inGame = false
	// Back to the menu. A party that dies on side 1 goes straight to MENU;
	// everything else passes through COMMON.LIB:31000 or side 2's MENU:31000,
	// which say so (FLOAT:760 first says "One moment please...").
	if !(o == OUTCOME_DIED && g.s == 0) {
		if o == OUTCOME_DIED && g.lm == 16 {
			ampWind(m, ARG_NONE)
			shPrint(sh, "\x0C\r")
			ampCo(m, 0, 89)
			shPrint(sh, "One moment please...\r")
			shLoading(sh)
		}
		m.invflg = 0xFF
		ampWind(m, ARG_NONE)
		shPrint(sh, "\x0C\r")
		ampCo(m, ARG_NONE, 89)
		shPrint(sh, "Getting the Oregon Trail menu...\r")
		shLoading(sh)
	}
	menuStart(sh) // & RNH,"MENU"
}

// ---------------------------------------------------------------------------
// The shared files: tombstones and the Top Ten, for every caller of the BBS
// ---------------------------------------------------------------------------

var fileNames = [3]string{"tomb1.seq", "tomb2.seq", "hiscore.seq"}

func (s *Session) bodies() [3][]uint8 {
	return [3][]uint8{s.p.tomb[0][:], s.p.tomb[1][:], s.p.hiscore[:]}
}

func (s *Session) loadFiles() {
	if s.dir == "" {
		return
	}
	for i, b := range s.bodies() {
		if f, err := os.ReadFile(filepath.Join(s.dir, fileNames[i])); err == nil && len(f) == len(b) {
			copy(b, f)
		}
	}
}

func persistSave(p *Persist, which int) {
	if s := current(p); s != nil {
		s.save(which)
	}
}

func (s *Session) save(which int) {
	if s.dir == "" {
		return
	}
	_ = os.MkdirAll(s.dir, 0o755)
	unlock := lockDir(s.dir)
	defer unlock()
	if which == 0 {
		// During a game only the current side's grave changed.
		if !s.inGame || s.g.s == 0 {
			writeFile(filepath.Join(s.dir, fileNames[0]), s.p.tomb[0][:])
		}
		if !s.inGame || s.g.s == 1 {
			writeFile(filepath.Join(s.dir, fileNames[1]), s.p.tomb[1][:])
		}
		return
	}
	name := filepath.Join(s.dir, fileNames[2])
	if s.inGame { // another node may have made the list since we read it
		if f, err := os.ReadFile(name); err == nil && len(f) == SEQ_SIZE {
			var other Persist
			copy(other.hiscore[:], f)
			mergeTopTen(&s.p, &other)
		}
	}
	writeFile(name, s.p.hiscore[:])
}

// mergeTopTen keeps the ten best of two lists.
func mergeTopTen(p, other *Persist) {
	var a, b TopTen
	toptenRead(p, a[:])
	toptenRead(other, b[:])
	seen := map[[3]string]bool{}
	var all [][3]string
	for _, r := range append(a[:], b[:]...) {
		if r[0]+r[1] != "" && !seen[r] {
			seen[r] = true
			all = append(all, r)
		}
	}
	pts := func(r [3]string) int { n, _ := strconv.Atoi(strings.TrimSpace(r[1])); return n }
	sort.SliceStable(all, func(i, j int) bool { return pts(all[i]) > pts(all[j]) })
	var out TopTen
	copy(out[:], all)
	toptenWrite(p, out[:])
}

// writeFile replaces a file in one step, so no reader sees half of it.
func writeFile(name string, b []byte) {
	tmp := name + "." + strconv.Itoa(os.Getpid()) + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		if os.Rename(tmp, name) != nil {
			_ = os.WriteFile(name, b, 0o644)
			_ = os.Remove(tmp)
		}
	}
}

// lockDir serialises savers across nodes. A lock left by a crash expires.
func lockDir(dir string) func() {
	name := filepath.Join(dir, "oregon.lck")
	for i := 0; i < 100; i++ {
		f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { _ = os.Remove(name) }
		}
		if st, e := os.Stat(name); e == nil && time.Since(st.ModTime()) > 10*time.Second {
			_ = os.Remove(name)
		}
		time.Sleep(30 * time.Millisecond)
	}
	return func() {}
}

var sessions *Session // one player per process

func current(p *Persist) *Session {
	if sessions != nil && &sessions.p == p {
		return sessions
	}
	return nil
}
