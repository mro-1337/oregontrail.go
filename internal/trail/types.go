// The state of the game and of the emulated Apple II: OpenTrail's structs.
package trail

const (
	INV_WAGON   = 1
	INV_OXEN    = 2
	INV_CLOTHES = 3
	INV_BULLETS = 4
	INV_WHEELS  = 5
	INV_AXLES   = 6
	INV_TONGUES = 7
	INV_FOOD    = 8
	INV_COUNT   = 9
)

const (
	REQ_GOSUB           = 0
	REQ_OCCUPATION      = 1
	REQ_NAMES           = 2
	REQ_MONTH           = 3
	REQ_MATT_INTRO      = 4
	REQ_MATT_MENU       = 5
	REQ_MATT_QTY        = 6
	REQ_MATT_MSG        = 7
	REQ_MATT_DEPART     = 8
	REQ_LOOK_AROUND     = 9
	REQ_ACTION_MENU     = 10
	REQ_MUST_TRADE      = 11
	REQ_SUPPLIES        = 12
	REQ_MAP             = 13
	REQ_PACE            = 14
	REQ_RATIONS         = 15
	REQ_REST_ASK        = 16
	REQ_REST_DATE       = 17
	REQ_TALK            = 18
	REQ_STORE_MENU      = 19
	REQ_STORE_QTY       = 20
	REQ_STORE_MSG       = 21
	REQ_TRADE_SHOW      = 22
	REQ_TRADE_NOBODY    = 23
	REQ_TRADE_LACK      = 24
	REQ_TRADE_OFFER     = 25
	REQ_HUNT            = 26
	REQ_HUNT_RESULT     = 27
	REQ_SPLIT           = 28
	REQ_LEG             = 29
	REQ_POLL            = 30
	REQ_DAY_END         = 31
	REQ_EVENT_SHOW      = 32
	REQ_EVENT_END       = 33
	REQ_GRAVE_ASK       = 34
	REQ_GRAVE_SHOW      = 35
	REQ_PART_ASK        = 36
	REQ_PART_MSG        = 37
	REQ_NO_OXEN         = 38
	REQ_TOMB_FINAL      = 39
	REQ_ALL_DEAD        = 40
	REQ_FLIP            = 41
	REQ_SAVE            = 42
	REQ_ERROR           = 43
	REQ_RIVER_INTRO     = 44
	REQ_RIVER_MENU      = 45
	REQ_RIVER_INFO      = 46
	REQ_RIVER_CAMP      = 47
	REQ_RIVER_CAMP_DATE = 48
	REQ_RIVER_MSG       = 49
	REQ_FERRY_OFFER     = 50
	REQ_GUIDE_OFFER     = 51
	REQ_GUIDE_GO        = 52
	REQ_CROSS           = 53
	REQ_DALLES          = 54
	REQ_BARLOW_ASK      = 55
	REQ_BARLOW_PAID     = 56
	REQ_BARLOW_NO_CASH  = 57
	REQ_RAFT_INTRO      = 58
	REQ_RAFT_FRAME      = 59
	REQ_RAFT_HIT        = 60
	REQ_RAFT_LAND       = 61
	REQ_ARRIVE          = 62
	REQ_TOPTEN_NAME     = 63
	REQ_TOPTEN_SHOW     = 64
)

const (
	MATT_MSG_FOOD_LIMIT  = 0
	MATT_MSG_PART_LIMIT  = 1
	MATT_MSG_OVER_BUDGET = 2
	MATT_MSG_NO_OXEN     = 3
)

const (
	STORE_MSG_AFFORD      = 0
	STORE_MSG_AFFORD_MANY = 1
	STORE_MSG_OXEN_CAP    = 2
	STORE_MSG_FOOD_CAP    = 3
	STORE_MSG_PART_CAP    = 4
)

const (
	PART_MSG_REPAIRED = 0
	PART_MSG_SPARE    = 1
	PART_MSG_NO_SPARE = 2
	PART_MSG_TRADE    = 3
)

const (
	RIVER_MSG_FLOAT_SHALLOW  = 0
	RIVER_MSG_FERRY_SHALLOW  = 1
	RIVER_MSG_FERRY_NO_MONEY = 2
	RIVER_MSG_GUIDE_LACK     = 3
)

const (
	EV_BOX       = 0
	EV_TOAST     = 1
	EV_LOSE_DAYS = 2
	EV_LIST      = 3
)

const (
	ART_NONE     = 0
	ART_SNOW     = 1
	ART_STORM    = 2
	ART_BLIZZARD = 3
	ART_HAIL     = 4
	ART_FIRE     = 5
	ART_FRUIT    = 6
	ART_THIEF    = 7
)

const (
	HUNT_GOT      = 1
	HUNT_FULL     = 2
	HUNT_ROOM     = 4
	HUNT_CARRY100 = 8
	HUNT_NONE     = 16
)

const (
	OUTCOME_NONE      = 0
	OUTCOME_DIED      = 1
	OUTCOME_ARRIVED   = 2
	OUTCOME_ABANDONED = 3
	OUTCOME_ERROR     = 4
)

const (
	RAFT_GO     = 0
	RAFT_HIT    = 1
	RAFT_LANDED = 2
	RAFT_MISSED = 3
)

const (
	HV_SCENERY = 0
	HV_DEAD    = 1
	HV_ANIMAL  = 2
	HV_HUNTER  = 3
)

type Persist struct {
	tomb    [2][1024]uint8
	hiscore [1024]uint8
}

type Req struct {
	kind   int
	a      int
	b      int
	c      int
	x      float64
	text   string
	text2  string
	lines  []string
	nlines int
	out    *string
	outlen int
	names  []string
	data   any
}

type Matt struct {
	yokes     int
	food      int
	clothing  int
	boxes     int
	parts     [3]int
	billCents int
}

type Raft struct {
	hp   int
	dir  int
	lp   int
	tc   int
	rock int
	col  int
	nr   int
	fl   [4]int
	rx   [4]float64
	ry   [4]float64
	sx   int
	sy   int
	tx   int
	ty   int
	x    int
	y    int
	x1   int
	y1   int
	x2   int
	y2   int
	x3   int
	y3   int
	x4   int
	y4   int
}

type Score struct {
	n          [8]int
	cash       float64
	pts        [8]int
	base       int
	occupation int
	band       int
	total      int
	rating     int
	row        int
}

type Game struct {
	io         IoFn
	ioCtx      any
	rnd        RndFn
	rndState   any
	seed       uint64
	persist    *Persist
	occupation int
	matt       Matt
	np         int
	name       [5]string
	h1         [5]float64
	h2         [5]float64
	inv        [9]float64
	pf         float64
	myCents    int
	b          int
	lm         int
	nm         int
	d          float64
	dd         float64
	m          float64
	md         float64
	p          int
	r          int
	am         int
	ad         int
	ay         int
	zo         int
	sd         int
	ll         int
	q          [17]int
	q1         int
	sn         float64
	snRec      [2]float64
	ml         [2]float64
	dl         float64
	ln         int
	s          int
	a          int
	h          float64
	h0         float64
	hr         float64
	fs         float64
	tm         int
	w          int
	pp         int
	qt         float64
	qp         float64
	ar         float64
	as         float64
	tr         float64
	ts         float64
	op         float64
	fc         float64
	f0         float64
	bs         float64
	re         [15]float64
	w1         int
	sr         int
	x5         int
	t          [12]string
	nt         int
	amsg       string
	ci         int
	rc         int
	rd         float64
	rw         float64
	rs         float64
	rb         int
	raft       Raft
	score      Score
	mem        [2048]uint8
	f9         int
	outcome    int
	err        int
	errLine    int
}

type A2Fac struct {
	e uint8
	m [4]uint8
	s uint8
	x uint8
}

type TextState struct {
	inited   int
	hooked   int
	cx       uint16
	cy       uint8
	wx       uint16
	ww       uint16
	wy       uint8
	wh       uint8
	wbit     uint8
	indent   uint8
	pal      uint8
	font     uint16
	fontN    uint8
	win      uint8
	noparse  uint8
	met      [6]uint8
	g        [5]uint8
	bw       uint16
	bn       uint8
	bcont    uint8
	boff     uint8
	bspace   uint8
	low      [256]uint8
	wtab     [8][8]uint8
	row      [192]uint16
	usrEsc   uint8
	onEscape func(*Mach)
	escaped  int
}

type GfxWindow struct {
	x    int
	w    int
	y    int
	h    int
	page int
}

type GfxState struct {
	set       [16]uint16
	shiftBase uint16
	win       GfxWindow
	attr      uint8
	textFlush func(*Mach)
	textCout  func(*Mach, int)
	hcolor    uint8
	hx        int
	hy        int
}

type TuneState struct {
	tune int
	ptr  uint16
}

type Mach struct {
	sess     *Session // the player at this machine
	centred  bool     // the buffered line is centred (CC$)
	ram      [65536]uint8
	hpag     uint8
	invflg   uint8
	page2    int
	textMode int
	sound    int
	version  string
	keyq     [64]uint8
	kqHead   int
	kqTail   int
	kbd      uint8
	cycles   uint64
	frameAt  uint64
	idle     func(any)
	waiting  int
	idleCtx  any
	spk      [8192]uint64
	spkHead  int
	spkTail  int
	clicks   uint64
	load     func(any, string, []uint8, int) int
	loadCtx  any
	text     TextState
	gfx      GfxState
	tune     TuneState
}

type GfxRle struct {
	m        *Mach
	shift    int
	mem      int
	col      uint8
	row      uint8
	row0     uint8
	rowend   uint8
	width    int
	dst      uint16
	colstart uint16
	count    int
}

type FloatDrawn struct {
	tc int
	lp int
	rx [2]float64
	ry [2]float64
}

type huntState struct {
	zp       [256]uint8
	lc       [8192]uint8
	set      [3][4096]uint8
	ready    int
	cur      int
	m        *Mach
	cyc      uint64
	scenId   [8]uint8
	deadType [6]uint8
	deadFlip [6]uint8
	hook     func(any)
	hookCtx  any
	running  int
}

type Shell struct {
	m          *Mach
	g          *Game
	persist    *Persist
	common     int
	pa         int
	sa         int
	st         int
	x1         int
	y1         int
	x2         int
	y2         int
	goff       int
	y5         int
	wg         int
	ix         int
	fx         int
	ni         int
	ia         [5]int
	srShown    int
	tuneLoaded int
	jf         int
	cc         int
	raftLanded int
	td         string
	rnd        RndFn
	rndState   any
}
