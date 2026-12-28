package video

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func hires(y int) int { return (y&7)*0x400 + (y>>3&7)*0x80 + (y>>6)*0x28 }

// TestWriteSamples writes pictures for an outside decoder to check
// (OREGON_SAMPLES names the directory of pages, output goes beside them).
func TestWriteSamples(t *testing.T) {
	dir := os.Getenv("OREGON_SAMPLES")
	if dir == "" {
		t.Skip("no OREGON_SAMPLES")
	}
	files, _ := filepath.Glob(dir + "/*.bin")
	jt, st := 0, 0
	r := rand.New(rand.NewSource(1))
	for i, f := range files {
		page, _ := os.ReadFile(f)
		m := &Image{W: AppleW, H: AppleH * 2, Pix: make([]uint8, AppleW*AppleH*2)}
		one := make([]uint8, AppleW*AppleH)
		Decode(page, hires, one)
		for y := 0; y < m.H; y++ {
			copy(m.Pix[y*m.W:(y+1)*m.W], one[y/2*m.W:])
		}
		if i%3 != 0 {
			w, h := 1+r.Intn(m.W), 1+r.Intn(m.H)
			m = m.Sub(r.Intn(m.W-w+1), r.Intn(m.H-h+1), w, h)
		}
		j, s := JXL(m), Sixel(nil, m, 0, 0)
		if i%3 == 0 {
			jt += len(j)
			st += len(s)
		}
		os.WriteFile(f+".jxl", j, 0o644)
		os.WriteFile(f+".six", s, 0o644)
		os.WriteFile(f+".idx", append([]byte(fmt.Sprintf("%d %d\n", m.W, m.H)), m.Pix...), 0o644)
	}
	n := (len(files) + 2) / 3
	t.Logf("full screens: jxl %d bytes, sixel %d bytes on average", jt/n, st/n)
}

func BenchmarkJXL(b *testing.B) {
	m := &Image{W: 560, H: 384, Pix: make([]uint8, 560*384)}
	for i := range m.Pix {
		m.Pix[i] = uint8((i/7 + i/560/9*3) % 11 % 6)
	}
	for i := 0; i < b.N; i++ {
		JXL(m)
	}
}
