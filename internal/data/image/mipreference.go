package image

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
)

// MipReference is an optional directory of precomputed compressed mip tails.
// Each file is keyed to the authored DDS levels. A missing entry leaves new
// or modified assets eligible for normal mip generation.
type MipReference string

func (r MipReference) Complete(source Texture) (Texture, error) {
	d := source.DDS
	if r == "" || d == nil || d.Format == FormatRGBA {
		return CompleteMipChain(source)
	}
	sizes := d.MissingCompressedMipSizes()
	if len(sizes) == 0 {
		return CompleteMipChain(source)
	}
	name := filepath.Join(string(r), d.MipReferenceKey())
	data, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return CompleteMipChain(source)
	}
	if err != nil {
		return Texture{}, fmt.Errorf("read reference mips: %w", err)
	}
	size := 0
	for _, n := range sizes {
		size += n
	}
	if len(data) != size {
		return Texture{}, fmt.Errorf("%w: reference mips %q have %d bytes, want %d", ErrFormat, name, len(data), size)
	}
	chain := *d
	chain.Levels = slices.Clone(d.Levels)
	for _, n := range sizes {
		chain.Levels = append(chain.Levels, data[:n:n])
		data = data[n:]
	}
	return Texture{DDS: &chain}, nil
}

func (d *DDS) MissingCompressedMipSizes() []int {
	if d.Format < FormatDXT1 || d.Format > FormatDXT5 || d.W < 1 || d.H < 1 || len(d.Levels) == 0 {
		return nil
	}
	count := bits.Len(uint(max(d.W, d.H)))
	var sizes []int
	for level := len(d.Levels); level < count; level++ {
		w, h := max(1, d.W>>level), max(1, d.H>>level)
		sizes = append(sizes, ((w+3)/4)*((h+3)/4)*blockBytes(d.Format))
	}
	return sizes
}

func (d *DDS) MipReferenceKey() string {
	h := sha256.New()
	fmt.Fprintf(h, "gx-mips-v1:%d:%d:%d:%d:", d.W, d.H, d.Format, len(d.Levels))
	for _, level := range d.Levels {
		h.Write(level)
	}
	return hex.EncodeToString(h.Sum(nil))
}
