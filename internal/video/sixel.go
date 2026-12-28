package video

import (
	"fmt"
	"strconv"
)

// Image is a picture of palette indices.
type Image struct {
	W, H int
	Pix  []uint8
}

// Sub copies out a rectangle.
func (m *Image) Sub(x, y, w, h int) *Image {
	r := &Image{W: w, H: h, Pix: make([]uint8, w*h)}
	for i := 0; i < h; i++ {
		copy(r.Pix[i*w:(i+1)*w], m.Pix[(y+i)*m.W+x:])
	}
	return r
}

// Sixel appends the picture as one sixel string, drawn with its top left at
// (padX, padY) from where the string starts; the pad is transparent. padY must
// be a multiple of 6.
func Sixel(b []byte, m *Image, padX, padY int) []byte {
	b = append(b, "\x1bP0;1;0q"...)
	b = fmt.Appendf(b, "\"1;1;%d;%d", padX+m.W, padY+m.H)
	var used [len(Palette)]bool
	for _, p := range m.Pix {
		used[p] = true
	}
	for i, u := range used {
		if u {
			c := Palette[i]
			b = fmt.Appendf(b, "#%d;2;%d;%d;%d", i, pct(c.R), pct(c.G), pct(c.B))
		}
	}
	for i := 0; i < padY/6; i++ {
		b = append(b, '-')
	}
	cols := make([][len(Palette)]uint8, m.W)
	for y := 0; y < m.H; y += 6 {
		if y > 0 {
			b = append(b, '-')
		}
		var here [len(Palette)]bool
		clear(cols)
		for k := 0; k < 6 && y+k < m.H; k++ {
			row := m.Pix[(y+k)*m.W : (y+k+1)*m.W]
			for x, p := range row {
				cols[x][p] |= 1 << k
				here[p] = true
			}
		}
		first := true
		for c := range here {
			if !here[c] {
				continue
			}
			if !first {
				b = append(b, '$')
			}
			first = false
			b = append(b, '#', byte('0'+c))
			b = run(b, '?', padX)
			last := m.W
			for last > 0 && cols[last-1][c] == 0 {
				last-- // nothing more of this colour on the band
			}
			for x := 0; x < last; {
				v, n := cols[x][c], 1
				for x+n < last && cols[x+n][c] == v {
					n++
				}
				b = run(b, '?'+v, n)
				x += n
			}
		}
	}
	return append(b, "\x1b\\"...)
}

func pct(v uint8) int { return (int(v)*100 + 127) / 255 }

func run(b []byte, c byte, n int) []byte {
	if n > 3 {
		b = append(b, '!')
		b = strconv.AppendInt(b, int64(n), 10)
		return append(b, c)
	}
	for ; n > 0; n-- {
		b = append(b, c)
	}
	return b
}
