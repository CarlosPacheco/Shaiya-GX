package ui

import (
	"math"
	"testing"
)

// The baked border must equal eight black copies blended one after another.
func TestBakedBorderMatchesEightPasses(t *testing.T) {
	const aw, ah = 32, 32
	f := &Font{atlasW: aw, atlasH: ah, alpha: make([]byte, aw*ah)}
	g := glyph{x: 1, y: 1, w: 3, h: 4, bx: 10, by: 10}
	coverage := []byte{0, 255, 40, 128, 255, 0, 7, 200, 90, 255, 255, 13}
	for i, a := range coverage {
		f.alpha[(g.y+i/g.w)*aw+g.x+i%g.w] = a
	}
	for c := range f.glyphs {
		f.glyphs[c].bx = -1
	}
	f.glyphs['a'] = g
	const b = .5
	f.bakeBorderPixels(b)
	for y := 0; y < g.h+2; y++ {
		for x := 0; x < g.w+2; x++ {
			dst := 1.0 // white background
			for _, o := range borderOffsets {
				sx, sy := x-1-o[0], y-1-o[1]
				if sx >= 0 && sy >= 0 && sx < g.w && sy < g.h {
					a := b * float64(f.alpha[(g.y+sy)*aw+g.x+sx]) / 255
					dst *= 1 - a
				}
			}
			baked := 1 - float64(f.alpha[(g.by+y)*aw+g.bx+x])/255
			if math.Abs(baked-dst) > 1.0/255 {
				t.Fatalf("pixel %d,%d: baked %.4f, passes %.4f", x, y, baked, dst)
			}
		}
	}
}
