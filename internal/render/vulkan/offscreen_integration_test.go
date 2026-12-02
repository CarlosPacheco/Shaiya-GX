//go:build integration

package vulkan

import (
	"image/color"
	"os"
	"testing"
)

func TestOffscreenColorReadback(t *testing.T) {
	if os.Getenv("GX_VULKAN_TEST") != "1" {
		t.Skip("set GX_VULKAN_TEST=1 to run tests on a Vulkan 1.3 adapter")
	}
	d, err := Open(os.Getenv("GX_VULKAN_VALIDATION") == "1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	t.Log(d.Name())
	target, err := d.newOffscreen(13, 7)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(target.close)
	for _, want := range []color.NRGBA{{R: 32, G: 100, B: 220, A: 255}, {R: 220, G: 32, B: 100, A: 255}} {
		image, err := target.capture([4]float32{
			float32(want.R) / 255, float32(want.G) / 255, float32(want.B) / 255, 1,
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
		for y := range image.Bounds().Dy() {
			for x := range image.Bounds().Dx() {
				if got := image.NRGBAAt(x, y); got != want {
					t.Fatalf("pixel (%d, %d) is %v, want %v", x, y, got, want)
				}
			}
		}
	}
}
