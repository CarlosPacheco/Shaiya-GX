package render

import (
	"io"
	"math"
	"testing"
)

func TestCapturePNGRejectsInvalidFramebufferDimensions(t *testing.T) {
	for _, size := range [][2]int{{0, 10}, {10, 0}, {-1, 10}, {math.MaxInt, 4}} {
		if err := CapturePNG(io.Discard, size[0], size[1]); err == nil {
			t.Errorf("CapturePNG accepted %dx%d", size[0], size[1])
		}
	}
}
