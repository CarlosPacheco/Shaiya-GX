//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"bytes"
	"testing"

	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
)

func TestTextureDDSRetainsAuthoredMipChain(t *testing.T) {
	for _, tc := range []struct {
		name     string
		format   gximage.Format
		top, mip int
	}{
		{"RGBA", gximage.FormatRGBA, 128, 32},
		{"DXT1", gximage.FormatDXT1, 16, 8},
		{"DXT3", gximage.FormatDXT3, 32, 16},
		{"DXT5", gximage.FormatDXT5, 32, 16},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := &gximage.DDS{W: 8, H: 4, Format: tc.format, Levels: [][]byte{
				bytes.Repeat([]byte{0x47}, tc.top),
				bytes.Repeat([]byte{0xad}, tc.mip),
			}}
			data, err := textureDDS(src, 8192)
			if err != nil {
				t.Fatal(err)
			}
			decoded, err := gximage.DecodeDDS(data)
			if err != nil {
				t.Fatal(err)
			}
			if decoded.Format != src.Format || decoded.W != src.W || decoded.H != src.H ||
				len(decoded.Levels) != 2 || !bytes.Equal(decoded.Levels[0], src.Levels[0]) ||
				!bytes.Equal(decoded.Levels[1], src.Levels[1]) {
				t.Fatal("DDS payload or authored mip count changed")
			}
			src.Levels[1] = src.Levels[1][1:]
			if _, err := textureDDS(src, 8192); err == nil {
				t.Error("truncated mip accepted")
			}
		})
	}
}

func TestWorldMipChainPreservesAuthoredLevelsAndExtendsTheirTail(t *testing.T) {
	base, authored := make([]byte, 4*4*4), []byte{
		0, 100, 0, 0, 100, 200, 0, 0,
		200, 100, 0, 255, 100, 0, 40, 255,
	}
	src := gximage.Texture{DDS: &gximage.DDS{W: 4, H: 4, Format: gximage.FormatRGBA, Levels: [][]byte{base, authored}}}
	got, err := worldMipChain(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.DDS.Levels) != 3 || !bytes.Equal(got.DDS.Levels[0], base) ||
		!bytes.Equal(got.DDS.Levels[1], authored) || !bytes.Equal(got.DDS.Levels[2], []byte{100, 100, 10, 128}) {
		t.Fatalf("unexpected generated chain: %v", got.DDS.Levels)
	}
}

func TestWorldMipChainKeepsCompleteBC1Compressed(t *testing.T) {
	src := gximage.Texture{DDS: &gximage.DDS{W: 4, H: 4, Format: gximage.FormatDXT1,
		Levels: [][]byte{make([]byte, 8), make([]byte, 8), make([]byte, 8)}}}
	got, err := worldMipChain(src)
	if err != nil {
		t.Fatal(err)
	}
	if got.DDS != src.DDS {
		t.Fatal("complete compressed texture was replaced")
	}
}

func TestWorldMipChainEncodesOnlyMissingBCLevels(t *testing.T) {
	for _, format := range []gximage.Format{gximage.FormatDXT1, gximage.FormatDXT3, gximage.FormatDXT5} {
		pixels := bytes.Repeat([]byte{96, 128, 160, 255}, 16)
		base, err := encodeWorldMip(format, pixels, 4, 4)
		if err != nil {
			t.Fatal(err)
		}
		src := gximage.Texture{DDS: &gximage.DDS{W: 4, H: 4, Format: format, Levels: [][]byte{base}}}
		got, err := worldMipChain(src)
		if err != nil {
			t.Fatal(err)
		}
		if got.DDS.Format != format || len(got.DDS.Levels) != 3 || !bytes.Equal(got.DDS.Levels[0], base) {
			t.Fatalf("format %v lost its original compressed level", format)
		}
		if _, err := textureDDS(got.DDS, 8192); err != nil {
			t.Fatal(err)
		}
		last, err := got.DDS.LevelRGBA(2)
		if err != nil || len(last) != 4 || last[3] != 255 {
			t.Fatalf("format %v did not produce an opaque 1x1 tail: %v, %v", format, last, err)
		}
	}
}
