package ui

import (
	"image"
	"image/color"
	"image/draw"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const effectsCloudCaptionWidth = 176

// LoadCloudCaption paints the same external face, pixel sizes, spacing and
// supersampled stroke as the labels authored into the GX Effects atlas.
func (m *GameMenu) LoadCloudCaption(fonts *FontSource, upload func(img.Texture) (*render.Texture, error)) error {
	data, err := fonts.read("fonts/ui.ttf")
	if err != nil {
		data = fonts.primaryData
	}
	face, err := opentype.Parse(data)
	if err != nil {
		return err
	}
	label := image.NewNRGBA(image.Rect(0, 0, effectsCloudCaptionWidth, 35))
	paint := func(text string, size, top, stroke int, ink color.NRGBA) error {
		const scale = 4
		ft, err := opentype.NewFace(face, &opentype.FaceOptions{Size: float64(size * scale), DPI: 72})
		if err != nil {
			return err
		}
		defer ft.Close()
		bounds := image.Rect(0, 0, effectsCloudCaptionWidth, 19)
		mask := image.NewAlpha(image.Rect(0, 0, bounds.Dx()*scale, bounds.Dy()*scale))
		d := font.Drawer{Dst: mask, Src: image.White, Face: ft}
		base := ft.Metrics().Ascent
		origin := fixed.P(scale, 0)
		for _, r := range text {
			for y := -stroke; y <= stroke; y++ {
				for x := -stroke; x <= stroke; x++ {
					if x*x+y*y <= stroke*stroke {
						d.Dot = origin.Add(fixed.P(x, y))
						d.Dot.Y += base
						d.DrawString(string(r))
					}
				}
			}
			advance, _ := ft.GlyphAdvance(r)
			origin.X += advance + fixed.Int26_6((2*scale*64+2)/5)
		}
		coverage := image.NewAlpha(bounds)
		xdraw.CatmullRom.Scale(coverage, bounds, mask, mask.Bounds(), draw.Src, nil)
		draw.DrawMask(label, bounds.Add(image.Pt(1, top+1)), image.NewUniform(color.NRGBA{A: 191}), image.Point{}, coverage, image.Point{}, draw.Over)
		draw.DrawMask(label, bounds.Add(image.Pt(0, top)), image.NewUniform(ink), image.Point{}, coverage, image.Point{}, draw.Over)
		return nil
	}
	if err := paint("Volumetric Clouds", 13, 0, 2, color.NRGBA{R: 236, G: 232, B: 224, A: 255}); err != nil {
		return err
	}
	if err := paint("Requires Better Skies", 11, 17, 0, color.NRGBA{R: 160, G: 154, B: 142, A: 255}); err != nil {
		return err
	}
	m.cloudCaption, err = upload(img.Texture{RGBA: &img.RGBA{W: label.Bounds().Dx(), H: label.Bounds().Dy(), Pix: label.Pix}})
	return err
}

func (m *GameMenu) ReleaseCloudCaption() {
	if m != nil {
		m.cloudCaption.Delete()
	}
}
