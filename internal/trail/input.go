// Ported from OpenTrail src/legacy/text.c, Copyright (c) 2026 Dan Heskett (MIT).

package trail

// ampInpN is & INP,len,"ranges",flag,var$: a line of input limited to the
// characters in ranges ("-AZ" a range). Returns the length typed.
func ampInpN(m *Mach, len_ int, ranges string, _ int, flag int, out *string, outlen int) int {
	t := &m.text
	if len_ == ARG_NONE {
		len_ = 16
	}
	if ranges == "" {
		ranges = "- ~"
	}
	if flag == ARG_NONE {
		flag = 1
	}
	textFlush(m) // the dispatcher
	r := []uint8(ranges)
	wantQ, wantEsc, wantCtlA := false, false, false // $72C0, $72C1, $72C2
	for y := 0; y < len(r); y++ {
		switch r[y] {
		case '-':
			y += 2
		case 0x01:
			wantCtlA = true
		case 0x1B:
			wantEsc = true
		case '?':
			wantQ = true
		}
	}
	buf := m.ram[0x200:]
	machKeyClear(m)
	lastEsc := false // $725E bit 7
	maxlen, minlen := len_&0xFF, flag&0xFF
	x := 0
	if maxlen != 0 { // clear the field
		textFlush(m)
		for i := 0; i < maxlen; i++ {
			forward(m)
		}
		t.g[0] = t.met[0]
		for i := 0; i < maxlen; i++ {
			eraseCell(m)
			backward(m)
		}
		eraseCell(m)
	}
input:
	for {
		k := inputHook(m, &x) & 0x7F
		if k == 0 {
			break // no host
		}
		if k == 0x1B {
			if wantEsc {
				buf[0], x = 0x1B, 1
				break
			}
			if lastEsc {
				escape(m)
				x = 0
				break
			}
			lastEsc = true
			continue
		}
		lastEsc = false
		buf[x] = uint8(k)
		if maxlen == 0 { // one key, no echo
			if valid(buf, x, r, len(r)) == 0 {
				continue
			}
			x++
			break
		}
		if x == 0 {
			if wantQ && (k == '?' || k == '/') {
				buf[0], x = '?', 1
				textPutc(m, 0x0D)
				break
			}
			if wantCtlA && k == 0x01 {
				x = 1
				textPutc(m, 0x0D)
				break
			}
		}
		if k == 0x0D {
			if x >= minlen {
				textPutc(m, 0x0D)
				break input
			}
			continue
		}
		if x >= maxlen || valid(buf, x, r, len(r)) == 0 {
			continue
		}
		textPutc(m, int(buf[x]|0x80))
		x++
	}
	buf[x] = 0
	n := min(x, max(outlen-1, 0))
	*out = string(buf[:n])
	return n
}
