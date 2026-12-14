package ui

import (
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// expPercent follows 0x484ef0: one decimal, never 100.0 before the level cap.
// At the cap the server reports one threshold as current, previous and next:
// Game.exe forces the text to 100% while its bar (0/0) stays empty, as
// progress does.
func expPercent(exp, prev, next uint32) string {
	p := min(progress(exp, prev, next)*100, 99.9)
	if next > 0 && exp == next {
		p = 100
	}
	return strconv.FormatFloat(float64(p), 'f', 1, 32) + "%"
}

// expValues are the in-level amounts of the original status and bar tooltip.
func expValues(exp, prev, next uint32) (string, string) {
	sub := func(v uint32) string {
		s := strconv.FormatUint(uint64(v-min(v, prev)), 10)
		for i := len(s) - 3; i > 0; i -= 3 {
			s = s[:i] + "," + s[i:]
		}
		return s
	}
	return sub(exp), sub(next)
}

// drawExpPercent is 0x484a10: 6x10 count.tga digits, with the dot and the
// percent sign taken from the UI font.
func drawExpPercent(s render.QuadDrawer, f *Font, digits *render.Texture, value string, x, y, sc float32) {
	for i, c := range value {
		cx := x + float32(i)*6*sc
		switch {
		case c >= '0' && c <= '9':
			u := float32(c-'0') * .05
			s.Draw(digits, cx, y, 6*sc, 10*sc, u+.003, 0, u+.049, 1, white)
		case c == '%':
			f.Draw(s, "%", int(cx+2*sc), int(y), white, 0)
		default:
			f.Draw(s, string(c), int(cx), int(y), white, 0)
		}
	}
}
