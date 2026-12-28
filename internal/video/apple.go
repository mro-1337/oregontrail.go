// Package video turns the emulated Apple II's hi-res page into something a
// terminal can show: sixel, JPEG XL, or ANSI text with half blocks.
package video

import "image/color"

// The Apple's screen at the full width of its 14 MHz dots, lines not doubled.
const (
	AppleW = 560
	AppleH = 192
)

// Palette holds the six hi-res colours of a clean colour monitor.
var Palette = [6]color.RGBA{
	{0x00, 0x00, 0x00, 255}, {0xFF, 0xFF, 0xFF, 255}, {0xFF, 0x44, 0xFD, 255},
	{0x14, 0xF5, 0x3C, 255}, {0x14, 0xCF, 0xFD, 255}, {0xFF, 0x6A, 0x3C, 255},
}

// Decode renders a hi-res page as palette indices, AppleW x AppleH. Ported
// from OpenTrail src/legacy/ntsc.c, Copyright (c) 2026 Dan Heskett (MIT).
//
// Two lit pixels side by side are white, a lone lit pixel takes its column's
// colour (violet/green, or blue/orange with bit 7 set), and a dark pixel
// between two lit ones fills with their colour. A bit-7 byte starts one dot
// later, the last dot of the byte before it held through the gap.
func Decode(page []byte, rowOffset func(int) int, out []uint8) {
	var bit, pal [282]uint8
	for y := 0; y < AppleH; y++ {
		row := page[rowOffset(y):]
		for c := 0; c < 40; c++ {
			for p := 0; p < 7; p++ {
				bit[1+c*7+p] = row[c] >> p & 1
				pal[1+c*7+p] = row[c] >> 7
			}
		}
		o := out[y*AppleW : (y+1)*AppleW]
		held := uint8(0)
		for x := 0; x < 280; x++ {
			on, l, r, h := bit[x+1], bit[x], bit[x+2], pal[x+1]
			odd := x&1 != 0
			k := uint8(0)
			switch {
			case on != 0 && l|r != 0:
				k = 1
			case on != 0:
				k = hue(h, odd)
			case l&r != 0:
				k = hue(h, !odd)
			}
			d := x*2 + int(h)
			if h != 0 && x%7 == 0 {
				o[x*2] = held // the held dot
			}
			o[d] = k
			if d+1 < AppleW {
				o[d+1] = k
			}
			held = k
		}
	}
}

func hue(high uint8, odd bool) uint8 {
	k := uint8(2)
	if high != 0 {
		k = 4
	}
	if odd {
		k++
	}
	return k
}
