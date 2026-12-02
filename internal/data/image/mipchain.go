package image

import (
	"fmt"
	"math/bits"
	"slices"

	"github.com/woozymasta/bcn"
)

// CompleteMipChain preserves all authored levels and derives missing levels
// from the last authored image. The returned texture keeps the original
// compression format.
func CompleteMipChain(t Texture) (Texture, error) {
	chain := t.DDS
	if chain == nil && t.RGBA != nil {
		chain = &DDS{W: t.RGBA.W, H: t.RGBA.H, Levels: [][]byte{t.RGBA.Pix}}
	}
	if chain == nil || chain.W < 1 || chain.H < 1 || len(chain.Levels) == 0 {
		return Texture{}, fmt.Errorf("%w: empty mip chain", ErrFormat)
	}
	count := bits.Len(uint(max(chain.W, chain.H)))
	if len(chain.Levels) >= count {
		return Texture{DDS: chain}, nil
	}
	level := len(chain.Levels) - 1
	pixels, err := chain.LevelRGBA(level)
	if err != nil {
		return Texture{}, err
	}
	out := *chain
	out.Levels = slices.Clone(chain.Levels)
	width, height := max(1, chain.W>>level), max(1, chain.H>>level)
	if uint64(len(pixels)) != uint64(width)*uint64(height)*4 {
		return Texture{}, fmt.Errorf("%w: invalid source mip pixels", ErrFormat)
	}
	for len(out.Levels) < count {
		pixels = halveRGBA(pixels, width, height)
		width, height = max(1, width/2), max(1, height/2)
		encoded := pixels
		switch chain.Format {
		case FormatDXT1:
			encoded, err = bcn.EncodeBC1(pixels, width, height)
		case FormatDXT3:
			encoded, err = bcn.EncodeBC2(pixels, width, height)
		case FormatDXT5:
			encoded, err = bcn.EncodeBC3(pixels, width, height)
		}
		if err != nil {
			return Texture{}, err
		}
		out.Levels = append(out.Levels, encoded)
		if out.Format != FormatRGBA && len(out.Levels) < count {
			// Each level is filtered from the preceding stored level. This
			// includes the quantization of BC color and alpha.
			pixels, err = out.LevelRGBA(len(out.Levels) - 1)
			if err != nil {
				return Texture{}, err
			}
		}
	}
	return Texture{DDS: &out}, nil
}

func halveRGBA(src []byte, width, height int) []byte {
	w, h := max(1, width/2), max(1, height/2)
	out := make([]byte, w*h*4)
	for y := range h {
		y0, y1 := 2*y, min(2*y+1, height-1)
		for x := range w {
			x0, x1 := 2*x, min(2*x+1, width-1)
			i := (y*w + x) * 4
			a, b := (y0*width+x0)*4, (y0*width+x1)*4
			c, d := (y1*width+x0)*4, (y1*width+x1)*4
			for ch := range 4 {
				out[i+ch] = byte((int(src[a+ch]) + int(src[b+ch]) + int(src[c+ch]) + int(src[d+ch]) + 2) / 4)
			}
		}
	}
	return out
}
