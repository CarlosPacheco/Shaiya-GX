package image

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCompressedMipFiltersStoredAlpha(t *testing.T) {
	block := make([]byte, 16)
	block[0], block[1], block[4] = 0x11, 0x11, 0x11
	texture := Texture{DDS: &DDS{W: 4, H: 4, Format: FormatDXT3, Levels: [][]byte{block}}}
	chain, err := CompleteMipChain(texture)
	if err != nil {
		t.Fatal(err)
	}
	if len(chain.DDS.Levels) != 3 || len(texture.DDS.Levels) != 1 || !bytes.Equal(chain.DDS.Levels[0], block) {
		t.Fatal("mip completion did not preserve the authored level")
	}
	pixel, err := chain.DDS.LevelRGBA(2)
	if err != nil {
		t.Fatal(err)
	}
	if pixel[3] != 17 {
		t.Fatalf("1x1 alpha = %d, want 17 after averaging the stored BC2 level", pixel[3])
	}
}

func TestMipReferenceKeepsAuthoredLevelsAndFallsBackForChangedDDS(t *testing.T) {
	base := make([]byte, 16)
	dds := &DDS{W: 4, H: 4, Format: FormatDXT3, Levels: [][]byte{base}}
	reference := MipReference(t.TempDir())
	name := filepath.Join(string(reference), dds.MipReferenceKey())
	tail := bytes.Repeat([]byte{0x88}, 32)
	if err := os.WriteFile(name, tail, 0600); err != nil {
		t.Fatal(err)
	}
	chain, err := reference.Complete(Texture{DDS: dds})
	if err != nil {
		t.Fatal(err)
	}
	if len(dds.Levels) != 1 || len(chain.DDS.Levels) != 3 || !bytes.Equal(chain.DDS.Levels[0], base) ||
		!bytes.Equal(chain.DDS.Levels[1], tail[:16]) || !bytes.Equal(chain.DDS.Levels[2], tail[16:]) {
		t.Fatal("reference did not preserve the authored level and copy both stored mip levels")
	}
	base[0] = 1
	changed, err := reference.Complete(Texture{DDS: dds})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(changed.DDS.Levels[1], tail[:16]) {
		t.Fatal("changed source reused a reference from different authored bytes")
	}
	base[0] = 0
	if err := os.WriteFile(name, tail[:16], 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := reference.Complete(Texture{DDS: dds}); !errors.Is(err, ErrFormat) {
		t.Fatalf("truncated reference error = %v, want %v", err, ErrFormat)
	}
}
