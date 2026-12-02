package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"testing"
)

func TestAuthoredEFTBlendCatalog(t *testing.T) {
	for _, tc := range []struct {
		s, d     int32
		src, dst uint32
	}{
		{4, 1, gl.SRC_ALPHA, gl.ONE}, {4, 5, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA},
		{11, 8, gl.SRC_ALPHA, gl.ONE_MINUS_SRC_ALPHA}, {12, 8, gl.ONE_MINUS_SRC_ALPHA, gl.SRC_ALPHA},
	} {
		s, d, ok := EFTBlend(tc.s, tc.d)
		if !ok || s != tc.src || d != tc.dst {
			t.Fatalf("%+v → %d/%d", tc, s, d)
		}
	}
	if _, _, ok := EFTBlend(13, 0); ok {
		t.Fatal("accepted invalid authored factor")
	}
}

func TestEffectZeroAlphaIdentityUsesBothBlendFactors(t *testing.T) {
	for _, tc := range []struct {
		source, destination int32
		want                bool
	}{
		{4, 1, true}, {4, 5, true}, {11, 8, true},
		{1, 1, false}, {12, 8, false}, {4, 0, false}, {4, 4, false}, {13, 0, false},
	} {
		if got := EffectZeroAlphaIsInvisible(tc.source, tc.destination); got != tc.want {
			t.Fatalf("blend %d/%d zero-alpha identity = %v, want %v", tc.source, tc.destination, got, tc.want)
		}
	}
}
