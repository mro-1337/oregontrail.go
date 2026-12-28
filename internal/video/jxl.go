package video

import (
	"math/bits"
	"sort"
)

// A small lossless JPEG XL encoder for pictures of a few flat colours: one
// frame, modular mode, a palette, LZ77 and prefix codes. It writes a bare
// codestream (ISO/IEC 18181-1) that any decoder reads back exactly. The limit
// is one 1024 x 1024 group, which a terminal's picture fits.

// bitWriter packs bits least significant first.
type bitWriter struct {
	b   []byte
	acc uint64
	n   uint
}

func (w *bitWriter) put(v uint64, n int) {
	w.acc |= v << w.n
	w.n += uint(n)
	for w.n >= 8 {
		w.b = append(w.b, byte(w.acc))
		w.acc >>= 8
		w.n -= 8
	}
}

func (w *bitWriter) align() {
	if w.n > 0 {
		w.put(0, int(8-w.n))
	}
}

// u32 writes v with the first of four (bits, offset) ways that holds it.
func (w *bitWriter) u32(v int, d [4][2]int) {
	for i, f := range d {
		if v >= f[1] && v-f[1] < 1<<f[0] {
			w.put(uint64(i), 2)
			w.put(uint64(v-f[1]), f[0])
			return
		}
	}
	panic("jxl: value out of range")
}

// uintConfig is a hybrid integer: a token, and the bits it leaves out.
type uintConfig struct{ split, msb, lsb int }

func (c uintConfig) encode(v uint32) (token, extra uint32, n int) {
	if v < 1<<c.split {
		return v, 0, 0
	}
	e := bits.Len32(v) - 1
	m := v - 1<<e
	token = 1<<c.split + uint32(e-c.split)<<(c.msb+c.lsb) +
		m>>(e-c.msb)<<c.lsb + m&(1<<c.lsb-1)
	n = e - c.msb - c.lsb
	return token, m >> c.lsb & (1<<n - 1), n
}

const (
	lzMinSymbol = 224
	lzMinLength = 3
)

var (
	litConfig  = uintConfig{4, 1, 0}
	lenConfig  = uintConfig{3, 1, 0}
	distConfig = uintConfig{4, 2, 0}
)

type token struct {
	ctx   int
	sym   uint32
	extra uint32
	n     int
}

// entropy is a set of prefix codes, one per cluster of contexts.
type entropy struct {
	lens  [][]int
	codes [][]uint32
}

// writeCodes writes the header of an entropy-coded stream (the context map
// and the codes) for these tokens. Contexts are already clusters (at most 8);
// ctxMap maps the stream's contexts to them.
func writeCodes(w *bitWriter, toks []token, ctxMap []int, clusters int, lz bool) *entropy {
	if lz {
		w.put(1, 1)
		w.put(0, 2) // min_symbol 224
		w.put(0, 2) // min_length 3
		writeConfig(w, lenConfig, 8)
	} else {
		w.put(0, 1)
	}
	if len(ctxMap) > 1 {
		nb := bits.Len(uint(clusters - 1))
		w.put(1, 1) // simple map
		w.put(uint64(nb), 2)
		for _, c := range ctxMap {
			w.put(uint64(c), nb)
		}
	}
	w.put(1, 1) // prefix codes
	hist := make([]map[uint32]int, clusters)
	for i := range hist {
		hist[i] = map[uint32]int{}
	}
	for _, t := range toks {
		hist[t.ctx][t.sym]++
	}
	for c := 0; c < clusters; c++ {
		cfg := litConfig
		if lz && c == clusters-1 {
			cfg = distConfig
		}
		writeConfig(w, cfg, 15)
	}
	e := &entropy{make([][]int, clusters), make([][]uint32, clusters)}
	size := make([]int, clusters)
	for c, h := range hist {
		size[c] = 1
		for s := range h {
			size[c] = max(size[c], int(s)+1)
		}
		if n := size[c] - 1; n == 0 { // VarLenUint16
			w.put(0, 1)
		} else {
			k := bits.Len(uint(n)) - 1
			w.put(1, 1)
			w.put(uint64(k), 4)
			w.put(uint64(n-1<<k), k)
		}
	}
	for c, h := range hist {
		e.lens[c] = make([]int, size[c])
		if size[c] > 1 {
			e.lens[c] = codeLengths(h, size[c], 15)
			writeHuffman(w, h, e.lens[c])
		}
		e.codes[c] = canonical(e.lens[c])
	}
	return e
}

func (e *entropy) write(w *bitWriter, toks []token) {
	for _, t := range toks {
		w.put(uint64(e.codes[t.ctx][t.sym]), e.lens[t.ctx][t.sym])
		w.put(uint64(t.extra), t.n)
	}
}

func writeConfig(w *bitWriter, c uintConfig, logAlpha int) {
	w.put(uint64(c.split), bits.Len(uint(logAlpha)))
	if c.split != logAlpha {
		w.put(uint64(c.msb), bits.Len(uint(c.split)))
		w.put(uint64(c.lsb), bits.Len(uint(c.split-c.msb)))
	}
}

// codeLengths is Huffman's algorithm; codes too long flatten the counts.
func codeLengths(h map[uint32]int, size, limit int) []int {
	type node struct{ n, l, r, sym int }
	syms := make([]int, 0, len(h))
	for s := range h {
		syms = append(syms, int(s))
	}
	sort.Ints(syms)
	lens := make([]int, size)
	if len(syms) < 2 {
		return lens // a lone symbol takes no bits
	}
	for floor := 1; ; floor *= 2 {
		nodes := make([]node, 0, 2*len(syms))
		for _, s := range syms {
			nodes = append(nodes, node{max(h[uint32(s)], floor), -1, -1, s})
		}
		sort.SliceStable(nodes, func(i, j int) bool { return nodes[i].n < nodes[j].n })
		leaves, a, b := len(nodes), 0, len(nodes)
		take := func() int {
			if a < leaves && (b >= len(nodes) || nodes[a].n <= nodes[b].n) {
				a++
				return a - 1
			}
			b++
			return b - 1
		}
		for i := 1; i < leaves; i++ {
			l, r := take(), take()
			nodes = append(nodes, node{nodes[l].n + nodes[r].n, l, r, -1})
		}
		longest := 0
		var walk func(i, d int)
		walk = func(i, d int) {
			if nodes[i].l < 0 {
				lens[nodes[i].sym] = d
				longest = max(longest, d)
				return
			}
			walk(nodes[i].l, d+1)
			walk(nodes[i].r, d+1)
		}
		walk(len(nodes)-1, 0)
		if longest <= limit {
			return lens
		}
	}
}

// canonical gives each symbol its code, bit-reversed for the bit writer.
func canonical(lens []int) []uint32 {
	out := make([]uint32, len(lens))
	code := uint32(0)
	for l := 1; l <= 15; l++ {
		for s, n := range lens {
			if n == l {
				out[s] = bits.Reverse32(code) >> (32 - l)
				code++
			}
		}
		code <<= 1
	}
	return out
}

// writeHuffman writes one code's description, as Brotli does (RFC 7932 §3.4).
func writeHuffman(w *bitWriter, h map[uint32]int, lens []int) {
	if len(h) < 2 { // simple code, one symbol
		sym := 0
		for s := range h {
			sym = int(s)
		}
		w.put(1, 2)
		w.put(0, 2)
		w.put(uint64(sym), bits.Len(uint(len(lens)-1)))
		return
	}
	type item struct{ sym, extra, n int }
	var items []item
	for i := 0; i < len(lens); {
		if lens[i] != 0 {
			items = append(items, item{lens[i], 0, 0})
			i++
			continue
		}
		n := 1
		for i+n < len(lens) && lens[i+n] == 0 {
			n++
		}
		i += n
		for n > 0 {
			if n < 3 {
				items = append(items, item{})
				n--
				continue
			}
			k := min(n, 10) // 17: 3-10 zeros
			items = append(items, item{17, k - 3, 3})
			if n -= k; n > 0 { // a plain zero keeps the next run separate
				items = append(items, item{})
				n--
			}
		}
	}
	ch := map[uint32]int{}
	for _, t := range items {
		ch[uint32(t.sym)]++
	}
	order := [18]int{1, 2, 3, 4, 0, 5, 17, 6, 16, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	static := [6][2]int{{0, 2}, {7, 4}, {3, 3}, {2, 2}, {1, 2}, {15, 4}} // value, bits
	cl := codeLengths(ch, 18, 5)
	w.put(0, 2) // no skipped lengths
	if len(ch) == 1 {
		// one length only: its own code takes no bits, but is announced as 1..5
		for _, s := range order {
			l := 0
			if ch[uint32(s)] > 0 {
				l = 1
			}
			w.put(uint64(static[l][0]), static[l][1])
		}
		return
	}
	space := 32
	for _, s := range order {
		if space <= 0 {
			break
		}
		w.put(uint64(static[cl[s]][0]), static[cl[s]][1])
		if cl[s] != 0 {
			space -= 32 >> cl[s]
		}
	}
	cc := canonical(cl)
	room := 32768
	for _, t := range items {
		if room <= 0 {
			break
		}
		w.put(uint64(cc[t.sym]), cl[t.sym])
		w.put(uint64(t.extra), t.n)
		if t.sym < 16 && t.sym > 0 {
			room -= 32768 >> t.sym
		}
	}
}

// JXL encodes the picture losslessly.
func JXL(m *Image) []byte {
	w := &bitWriter{}
	w.put(0x0AFF, 16)
	size := [4][2]int{{9, 1}, {13, 1}, {18, 1}, {30, 1}}
	w.put(0, 1) // SizeHeader: not in eighths
	w.u32(m.H, size)
	w.put(0, 3)
	w.u32(m.W, size)
	w.put(0, 1) // ImageMetadata: not all default (not XYB)
	w.put(0, 1) // no extra fields
	w.put(0, 1) // integer samples
	w.put(0, 2) // of 8 bits
	w.put(1, 1) // 16-bit buffers are enough
	w.put(0, 2) // no extra channels
	w.put(0, 1) // not XYB
	w.put(1, 1) // sRGB
	w.put(0, 2) // no extensions
	w.put(1, 1) // default transforms
	w.align()

	w.put(0, 1) // FrameHeader: not all default
	w.put(0, 2) // regular frame
	w.put(1, 1) // modular
	w.put(0, 2) // no flags
	w.put(0, 1) // not YCbCr
	w.put(0, 2) // no upsampling
	w.put(3, 2) // groups of 1024
	w.put(0, 2) // one pass
	w.put(0, 1) // full size
	w.put(0, 2) // replace
	w.put(1, 1) // last frame
	w.put(0, 2) // no name
	w.put(0, 1) // LoopFilter: not default
	w.put(0, 1) // no Gaborish
	w.put(0, 2) // no edge-preserving filter
	w.put(0, 2) // no extensions
	w.put(0, 2) // no extensions
	body := jxlSection(m)
	w.put(0, 1) // TOC: not permuted
	w.align()
	w.u32(len(body), [4][2]int{{10, 0}, {14, 1024}, {22, 17408}, {30, 4211712}})
	w.align()
	return append(w.b, body...)
}

// jxlSection is the frame's only section: the tree, the codes and the pixels.
func jxlSection(m *Image) []byte {
	// only the colours used, in palette order
	var index [256]int
	var used []int
	for _, p := range m.Pix {
		index[p] = 1
	}
	for i := range Palette {
		if index[i] != 0 {
			index[i] = len(used)
			used = append(used, i)
		}
	}
	k := len(used)

	w := &bitWriter{}
	w.put(1, 1) // default DC quantisation
	w.put(1, 1) // a global tree follows

	// The tree. Contexts of an index pixel: its left and upper neighbours are
	// both v (k contexts), or they differ (one more, shared with the palette).
	const pChannel, pN, pW = 0, 6, 7
	mixed := k
	type tnode struct {
		prop, split, ctx int
		l, r             *tnode // l: property > split
	}
	leaf := func(c int) *tnode { return &tnode{prop: -1, ctx: c} }
	var byN func(lo, hi, v int) *tnode
	byN = func(lo, hi, v int) *tnode { // N in lo..hi, W is v
		switch {
		case lo > v || hi < v:
			return leaf(mixed)
		case lo == hi:
			return leaf(v)
		case hi > v:
			return &tnode{prop: pN, split: v, l: leaf(mixed), r: byN(lo, v, v)}
		}
		return &tnode{prop: pN, split: v - 1, l: byN(v, hi, v), r: leaf(mixed)}
	}
	var byW func(lo, hi int) *tnode
	byW = func(lo, hi int) *tnode {
		if lo == hi {
			return byN(0, k-1, lo)
		}
		mid := (lo + hi) / 2
		return &tnode{prop: pW, split: mid, l: byW(mid+1, hi), r: byW(lo, mid)}
	}
	root := &tnode{prop: pChannel, split: 0, l: byW(0, k-1), r: leaf(mixed)}
	var tt []token
	var ctxMap []int
	num := func(ctx int, v uint32) {
		s, x, n := litConfig.encode(v)
		tt = append(tt, token{ctx, s, x, n})
	}
	for q := []*tnode{root}; len(q) > 0; q = q[1:] {
		n := q[0]
		num(1, uint32(n.prop+1))
		if n.prop < 0 {
			num(2, 0) // predictor zero, no offset, multiplier 1
			num(3, 0)
			num(4, 0)
			num(5, 0)
			ctxMap = append(ctxMap, n.ctx)
			continue
		}
		num(0, uint32(2*n.split))
		q = append(q, n.l, n.r)
	}
	writeCodes(w, tt, []int{0, 1, 2, 3, 4, 5}, 6, false).write(w, tt)

	// The pixels: the palette as its own channel, then the indices.
	vals := make([]uint8, 0, 3*k+len(m.Pix)) // values before sign folding
	ctxs := make([]uint8, 0, cap(vals))
	for ch := 0; ch < 3; ch++ {
		for _, u := range used {
			c := Palette[u]
			vals = append(vals, [3]uint8{c.R, c.G, c.B}[ch])
			ctxs = append(ctxs, uint8(mixed))
		}
	}
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			var l, n int
			if y > 0 {
				n = index[m.Pix[(y-1)*m.W+x]]
			}
			if x > 0 {
				l = index[m.Pix[y*m.W+x-1]]
			} else {
				l = n
			}
			if y == 0 {
				n = l
			}
			c := mixed
			if l == n {
				c = l
			}
			vals = append(vals, uint8(index[m.Pix[y*m.W+x]]))
			ctxs = append(ctxs, uint8(c))
		}
	}
	dist := mixed + 1
	toks := lz77(vals, ctxs, dist, max(m.W, k))
	e := writeCodes(w, toks, append(ctxMap, dist), dist+1, true)

	w.put(1, 1) // the global tree
	w.put(1, 1) // default weighted predictor
	w.put(1, 2) // one transform:
	w.put(1, 2) // palette
	w.put(0, 2) // from channel 0
	w.put(0, 3)
	w.put(1, 2) // of 3 channels
	w.put(0, 2)
	w.put(uint64(k), 8)
	w.put(0, 2) // no delta entries
	w.put(0, 4) // predictor zero
	e.write(w, toks)
	w.align()
	// Some decoders look 15 bits ahead for a prefix code, and give up if the
	// data ends within them: leave them something to look at.
	return append(w.b, 0, 0, 0, 0)
}

// lz77 replaces repeats with (length, distance). A distance of one row up and
// one pixel left have the short codes 0 and 1; stride is a row.
func lz77(vals, ctxs []uint8, dist, stride int) []token {
	toks := make([]token, 0, len(vals)/8)
	const hashBits = 14
	head := make([]int32, 1<<hashBits)
	prev := make([]int32, len(vals))
	for i := range head {
		head[i] = -1
	}
	hash := func(i int) uint32 {
		h := uint32(0)
		for _, v := range vals[i : i+8] {
			h = h*31 + uint32(v) + 1
		}
		return h * 2654435761 >> (32 - hashBits)
	}
	match := func(i, d int) int {
		if d > i {
			return 0
		}
		n := 0
		for i+n < len(vals) && vals[i+n] == vals[i+n-d] {
			n++
		}
		return n
	}
	best := func(i int) (n, d int) {
		n, d = match(i, stride), stride
		if l := match(i, 1); l > n {
			n, d = l, 1
		}
		if n < 64 && i+8 <= len(vals) {
			for j, tries := head[hash(i)], 0; j >= 0 && tries < 12; j, tries = prev[j], tries+1 {
				if l := match(i, i-int(j)); l > n+8 {
					n, d = l, i-int(j)
				}
			}
		}
		return n, d
	}
	insert := func(i int) {
		if i+8 <= len(vals) {
			h := hash(i)
			prev[i] = head[h]
			head[h] = int32(i)
		}
	}
	for i := 0; i < len(vals); {
		n, d := best(i)
		if n >= 6 && i+1 < len(vals) { // a longer match one pixel on wins
			if n2, _ := best(i + 1); n2 > n+4 {
				n = 0
			}
		}
		if n < 6 {
			s, x, nb := litConfig.encode(uint32(vals[i]) * 2)
			toks = append(toks, token{int(ctxs[i]), s, x, nb})
			insert(i)
			i++
			continue
		}
		s, x, nb := lenConfig.encode(uint32(n - lzMinLength))
		toks = append(toks, token{int(ctxs[i]), s + lzMinSymbol, x, nb})
		code := uint32(d) + 119
		switch d {
		case stride:
			code = 0
		case 1:
			code = 1
		}
		s, x, nb = distConfig.encode(code)
		toks = append(toks, token{dist, s, x, nb})
		for e := i + n; i < e; i++ {
			if n < 64 || i&3 == 0 {
				insert(i)
			}
		}
	}
	return toks
}
