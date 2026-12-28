// Ported from OpenTrail src/engine/a2num.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// The BASIC's five-byte floating point, as the original computed it. The
// running totals (miles, snow, rain) round differently from float64, and the
// difference shows: "Miles traveled" is INT(M).
//
// A value being worked on is a 40-bit mantissa (the 32 bits a stored number
// keeps, then a rounding byte under them) with its top bit set, an exponent
// biased by 128 (0: the value is zero) and a sign.

package trail

import "math"

const m40 = 0xFFFFFFFFFF

type num struct {
	e   int
	m   uint64
	neg bool
}

func fromFac(f A2Fac) num {
	n := num{e: int(f.e), neg: f.s&0x80 != 0}
	for i := 0; i < 4; i++ {
		n.m = n.m<<8 | uint64(f.m[i])
	}
	n.m = n.m<<8 | uint64(f.x)
	return n
}

func toFac(n num) A2Fac {
	var f A2Fac
	if n.e == 0 {
		return f
	}
	f.e = uint8(n.e)
	for i := 0; i < 4; i++ {
		f.m[i] = uint8(n.m >> (32 - 8*i))
	}
	f.x = uint8(n.m)
	if n.neg {
		f.s = 0xFF
	}
	return f
}

// normalize shifts left until the top bit is set. A value whose top 32 bits
// are clear is zero, as is one whose exponent would fall to 0 or below.
func normalize(n num) num {
	if n.m>>8 == 0 {
		return num{}
	}
	s := 0
	for n.m>>39&1 == 0 {
		n.m <<= 1
		s++
	}
	n.m &= m40
	if s >= n.e {
		return num{}
	}
	n.e -= s
	return n
}

// add returns a + f, a without a rounding byte. Equal exponents add one to
// the rounding byte; an operand shifted right keeps only its own 40 bits.
func add(a, f num) num {
	if f.e == 0 {
		return a
	}
	if a.e == 0 {
		return f
	}
	keep, shift := f, a
	if a.e > f.e {
		keep, shift = a, f
	}
	d := keep.e - shift.e
	var s uint64
	if d < 40 {
		s = shift.m >> d
	}
	r := keep
	if keep.neg == shift.neg {
		t := keep.m + s
		if d == 0 {
			t++
		}
		if t>>40 != 0 {
			r.e++
			t >>= 1
		}
		r.m = t
		return r
	}
	if keep.m >= s {
		r.m = keep.m - s
	} else {
		r.m = s - keep.m
		r.neg = !r.neg
	}
	return normalize(r)
}

// mul returns a * f. The multiplier is f's 40 bits, taken a byte at a time
// from the bottom. A zero byte (other than the top one) moves the partial
// product a whole byte, and one place more unless the step before it added.
func mul(a, f num) num {
	if f.e == 0 {
		return f
	}
	if a.e == 0 {
		return num{}
	}
	e := a.e + f.e - 128
	if e <= 0 {
		return num{}
	}
	am, p := a.m>>8, uint64(0)
	added := a.e+f.e < 256
	for i := 0; i < 5; i++ {
		b := uint32(f.m>>(8*i)) & 0xFF
		if b == 0 && i < 4 {
			p >>= 8
			if !added {
				p = (p>>8>>1)<<8 | p&0xFF
			}
			added = false
			continue
		}
		for k := 0; k < 8; k++ {
			hi := p >> 8
			if b>>k&1 != 0 {
				hi += am
			}
			p = (hi<<8 | p&0xFF) >> 1
		}
		added = true
	}
	return normalize(num{e, p, a.neg != f.neg})
}

// divide returns a / f: the divisor is rounded to 32 bits first, and 34
// quotient bits are kept.
func divide(a, f num) num {
	if f.e == 0 {
		panic("?DIVISION BY ZERO ERROR")
	}
	d := f.m >> 8
	ef := f.e
	if f.m&0x80 != 0 {
		d++
		if d>>32 != 0 {
			d = 0x80000000
			ef++
		}
	}
	if a.e == 0 {
		return num{}
	}
	sum := a.e + 256 - ef
	if sum < 128 {
		return num{}
	}
	if sum >= 383 {
		panic("?OVERFLOW ERROR")
	}
	e := sum - 128
	neg := e != 0 && a.neg != f.neg
	e++
	rem, q := a.m>>8, uint64(0)
	for i := 0; i < 34; i++ {
		q <<= 1
		if rem >= d {
			rem -= d
			q |= 1
		}
		rem <<= 1
	}
	return normalize(num{e, q << 6, neg})
}

// a2Num rounds v to the nearest five-byte number.
func a2Num(v float64) float64 {
	if v == 0 {
		return 0
	}
	f, e := math.Frexp(math.Abs(v))
	r := math.Ldexp(math.Floor(math.Ldexp(f, 32)+.5), e-32)
	if v < 0 {
		return -r
	}
	return r
}

func fromDouble(v float64) num {
	v = a2Num(v)
	if v == 0 {
		return num{}
	}
	f, e := math.Frexp(math.Abs(v))
	return num{e + 0x80, uint64(math.Ldexp(f, 32)) << 8, v < 0}
}

func a2Fac(v float64) A2Fac              { return toFac(fromDouble(v)) }
func a2Add(arg float64, fac A2Fac) A2Fac { return toFac(add(fromDouble(arg), fromFac(fac))) }
func a2Mul(arg float64, fac A2Fac) A2Fac { return toFac(mul(fromDouble(arg), fromFac(fac))) }
func a2Div(arg float64, fac A2Fac) A2Fac { return toFac(divide(fromDouble(arg), fromFac(fac))) }
func a2Sub(arg float64, fac A2Fac) A2Fac {
	f := fromFac(fac)
	f.neg = !f.neg
	return toFac(add(fromDouble(arg), f))
}

// a2Fin reads a decimal constant as Applesoft did: digits as a whole number,
// then divided by 10 once per decimal place, rounding before each division.
func a2Fin(s string) float64 {
	neg := s != "" && s[0] == '-'
	if neg {
		s = s[1:]
	}
	places, n := -1, 0.0
	for _, c := range s {
		if c == '.' {
			places = 0
			continue
		}
		n = n*10 + float64(c-'0')
		if places >= 0 {
			places++
		}
	}
	f := a2Fac(n)
	for i := 0; i < places; i++ {
		f = a2Div(a2Round(f), a2Fac(10))
	}
	if v := a2Round(f); !neg {
		return v
	} else {
		return -v
	}
}

// a2Round rounds to 32 bits: up when the rounding byte's top bit is set.
func a2Round(f A2Fac) float64 {
	if f.e == 0 {
		return 0
	}
	n := fromFac(f)
	m, e := n.m>>8, n.e
	if f.x&0x80 != 0 {
		m++
		if m>>32 != 0 {
			m = 0x80000000
			e++
		}
	}
	v := math.Ldexp(float64(m), e-0x80-32)
	if n.neg {
		return -v
	}
	return v
}

// a2Int is INT: the floor of the 40-bit value, not rounded first.
func a2Int(f A2Fac) float64 {
	if f.e == 0 {
		return 0
	}
	v := math.Ldexp(float64(fromFac(f).m), int(f.e)-0x80-40)
	return math.Floor(iif(f.s&0x80 != 0, -v, v))
}
