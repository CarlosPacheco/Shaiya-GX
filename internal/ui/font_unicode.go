package ui

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"
	"unicode"

	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	textRender "github.com/go-text/render"
	"github.com/go-text/typesetting/di"
	textFont "github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/segmenter"
	"github.com/go-text/typesetting/shaping"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"
)

type unicodeLayout struct {
	runs  []unicodeRun
	width int
}

// unicodeRun is a shaped run, or plain letters set like the Latin-1 atlas.
type unicodeRun struct {
	shaped shaping.Output
	plain  []rune
	x      fixed.Int26_6 // pen position from the line start
}
type unicodeTexture struct {
	mono, colored      *render.Texture
	pad, width, height int
	bytes              int
}
type unicodeFont struct {
	source         *FontSource
	upload         func(img.Texture) (*render.Texture, error)
	primary        *textFont.Face
	hinted         font.Face // the atlas face: whole-pixel hinting and advances
	size           float32
	height, ascent int
	segmenter      shaping.Segmenter
	shaper         shaping.HarfbuzzShaper
	layouts        map[string]*unicodeLayout
	layoutOrder    []string
	textures       map[string]*unicodeTexture
	textureOrder   []string
	bytes          int
}

func newUnicodeFont(data []byte, size float32, height, ascent int) (*unicodeFont, error) {
	face, err := textFont.ParseTTF(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("unicode font: %w", err)
	}
	return &unicodeFont{primary: face, source: &FontSource{primary: face, resolved: map[rune]*textFont.Face{}, color: map[*textFont.Face]bool{}}, size: size, height: height, ascent: ascent, layouts: map[string]*unicodeLayout{}, textures: map[string]*unicodeTexture{}}, nil
}
func needsUnicode(s string) bool {
	for _, r := range s {
		if r > 255 {
			return true
		}
	}
	return false
}
func (u *unicodeFont) layout(s string) *unicodeLayout {
	if l := u.layouts[s]; l != nil {
		return l
	}
	l := &unicodeLayout{}
	rs := []rune(norm.NFC.String(s))
	if len(rs) == 0 {
		return l
	}
	input := shaping.Input{Text: rs, RunEnd: len(rs), Face: u.primary, Size: fixed.Int26_6(u.size * 64)}
	inputs := u.segmenter.Split(input, u.source)
	var runs []shaping.Output
	for _, run := range u.emojiInputs(inputs, rs) {
		runs = append(runs, u.shaper.Shape(run))
	}

	if len(runs) > 0 {
		direction := runs[0].Direction
		var wrapper shaping.LineWrapper
		wrapper.Prepare(shaping.WrapConfig{Direction: direction}, rs, shaping.NewSliceIterator(runs))
		wrapped, _ := wrapper.WrapNextLine(math.MaxInt)
		runs = append([]shaping.Output(nil), wrapped.Line...)
		sort.SliceStable(runs, func(i, j int) bool { return runs[i].VisualIndex < runs[j].VisualIndex })
	}
	var advance fixed.Int26_6
	for _, run := range runs {
		r := unicodeRun{shaped: run, x: advance}
		if text := rs[run.Runes.Offset : run.Runes.Offset+run.Runes.Count]; u.plain(run, text) {
			// Whole pixels, so the letters land as they do in an ordinary line.
			r.plain, r.x = text, fixed.I(advance.Ceil())
			advance = r.x
			for _, c := range text {
				advance += fixed.I(u.advance(c))
			}
		} else {
			advance += run.Advance
		}
		l.runs = append(l.runs, r)
	}
	l.width = max(0, advance.Ceil())
	if len(u.layoutOrder) >= 512 {
		delete(u.layouts, u.layoutOrder[0])
		u.layoutOrder = u.layoutOrder[1:]
	}
	u.layouts[s] = l
	u.layoutOrder = append(u.layoutOrder, s)
	return l
}

// plain reports whether a run needs no shaping: left-to-right letters and signs
// of the interface font. They are set like the Latin-1 atlas, so an emoji or a
// foreign word does not change the look of the rest of its line.
func (u *unicodeFont) plain(run shaping.Output, text []rune) bool {
	if u.hinted == nil || run.Direction.Progression() != di.FromTopLeft {
		return false
	}
	for _, r := range text {
		if r < 256 {
			continue
		}
		if !unicode.In(r, unicode.Latin, unicode.Greek, unicode.Cyrillic, unicode.Common) || unicode.In(r, unicode.M, unicode.Cf) ||
			u.source.color[run.Face] {
			return false
		}
		if _, ok := u.primary.NominalGlyph(r); !ok {
			return false
		}
	}
	return true
}

func (u *unicodeFont) advance(r rune) int {
	if r < 32 {
		return 0 // absent from the atlas too
	}
	adv, _ := u.hinted.GlyphAdvance(r)
	return adv.Round()
}

func (u *unicodeFont) fit(s string, maxW int) string {
	if maxW <= 0 || u.layout(s).width <= maxW {
		return s
	}
	var seg segmenter.Segmenter
	seg.InitWithString(s)
	it := seg.GraphemeIterator()
	end := 0
	rs := []rune(s)
	for it.Next() {
		g := it.Grapheme()
		next := g.Offset + len(g.Text)
		if u.layout(string(rs[:next])).width > maxW {
			break
		}
		end = next
	}
	return string(rs[:end])
}
func (u *unicodeFont) rasterize(s string) (*unicodeTexture, error) {
	l := u.layout(s)
	pad := int(math.Ceil(float64(u.size*2))) + 2
	width, height := max(1, l.width+pad*2), max(1, u.height+pad*2)
	// Rasterize outlines above the target resolution so small accented and
	// Cyrillic glyphs keep their strokes when reduced to the UI cell.
	const outlineScale = 3
	var mono, colored *image.NRGBA
	alpha := image.NewAlpha(image.Rect(0, 0, width, height))
	outline := textRender.Renderer{FontSize: u.size, PixScale: outlineScale, Color: color.White}
	bitmap := textRender.Renderer{FontSize: u.size, Color: color.White}
	for _, r := range l.runs {
		run, x := r.shaped, r.x+fixed.I(pad)
		if r.plain != nil {
			pen := x.Round()
			for _, c := range r.plain {
				if c >= 32 {
					if dr, mask, mp, _, ok := u.hinted.Glyph(fixed.P(pen, pad+u.ascent), c); ok {
						draw.DrawMask(alpha, dr, image.Opaque, image.Point{}, mask, mp, draw.Over)
					}
				}
				pen += u.advance(c)
			}
		} else if u.source.color[run.Face] {
			if colored == nil {
				colored = image.NewNRGBA(image.Rect(0, 0, width, height))
			}
			bitmap.DrawShapedRunAt(run, colored, x.Round(), pad+u.ascent)
		} else {
			if mono == nil {
				mono = image.NewNRGBA(image.Rect(0, 0, width*outlineScale, height*outlineScale))
			}
			outline.DrawShapedRunAt(run, mono, (x * outlineScale).Round(), (pad+u.ascent)*outlineScale)
		}
	}
	raster := image.NewNRGBA(image.Rect(0, 0, width, height))
	if mono != nil {
		xdraw.CatmullRom.Scale(raster, raster.Bounds(), mono, mono.Bounds(), xdraw.Src, nil)
	}
	// White everywhere, like the atlas, so scaled text gets no dark fringe.
	for i, a := range alpha.Pix {
		p := raster.Pix[i*4 : i*4+4]
		p[0], p[1], p[2], p[3] = 255, 255, 255, byte(int(p[3])+int(a)*(255-int(p[3]))/255)
	}
	t := &unicodeTexture{pad: pad, width: width, height: height}
	var err error
	t.mono, err = u.upload(img.Texture{RGBA: &img.RGBA{W: width, H: height, Pix: raster.Pix}})
	if err != nil {
		return nil, err
	}
	t.bytes = width * height * 4
	if colored != nil {
		t.colored, err = u.upload(img.Texture{RGBA: &img.RGBA{W: width, H: height, Pix: colored.Pix}})
		if err != nil {
			t.mono.Delete()
			return nil, err
		}
		t.bytes *= 2
	}
	return t, nil
}
func (u *unicodeFont) draw(s render.QuadDrawer, text string, x, y, scale float32, tint [4]float32, maxW int, monochromeOnly bool) {
	if maxW <= 0 || maxW > 4096 {
		maxW = 4096
	}
	text = u.fit(text, maxW)
	if text == "" {
		return
	}
	t := u.textures[text]
	if t == nil {
		for len(u.textureOrder) > 0 && (len(u.textureOrder) >= 256 || u.bytes > 16<<20) {
			s.Flush()
			old := u.textureOrder[0]
			u.textureOrder = u.textureOrder[1:]
			v := u.textures[old]
			v.mono.Delete()
			if v.colored != nil {
				v.colored.Delete()
			}
			u.bytes -= v.bytes
			delete(u.textures, old)
		}
		var err error
		t, err = u.rasterize(text)
		if err != nil {
			return
		}
		u.textures[text] = t
		u.textureOrder = append(u.textureOrder, text)
		u.bytes += t.bytes
	}
	draw := func(tex *render.Texture, c [4]float32) {
		s.Draw(tex, x-float32(t.pad)*scale, y-float32(t.pad)*scale, float32(t.width)*scale, float32(t.height)*scale, 0, 0, 1, 1, c)
	}
	draw(t.mono, tint)
	if !monochromeOnly && t.colored != nil {
		colorTint := [4]float32{1, 1, 1, tint[3]}
		if tint[0] == 0 && tint[1] == 0 && tint[2] == 0 {
			colorTint = tint
		}
		draw(t.colored, colorTint)
	}
}
func (u *unicodeFont) delete() {
	for _, t := range u.textures {
		t.mono.Delete()
		if t.colored != nil {
			t.colored.Delete()
		}
	}
	clear(u.textures)
	u.textureOrder = nil
	u.bytes = 0
}

// Preserve emoji presentation and whole ZWJ/keycap clusters across script/font
// segmentation. Ordinary text keeps its native face, direction and shaping.
func (u *unicodeFont) emojiInputs(inputs []shaping.Input, rs []rune) []shaping.Input {
	var spans [][2]int
	var seg segmenter.Segmenter
	seg.Init(rs)
	it := seg.GraphemeIterator()
	for it.Next() {
		g := it.Grapheme()
		requested := false
		for _, r := range g.Text {
			if r == 0xfe0f || r == 0x20e3 || r >= 0x1f000 {
				requested = true
			}
		}
		if !requested {
			continue
		}
		emoji := u.source.emojiFace()
		if emoji == nil {
			continue
		}
		supported := true
		for _, r := range g.Text {
			if r == 0x200d || r == 0xfe0f || r >= 0xe0020 && r <= 0xe007f {
				continue
			}
			if _, ok := emoji.NominalGlyph(r); !ok {
				supported = false
				break
			}
		}
		if supported {
			spans = append(spans, [2]int{g.Offset, g.Offset + len(g.Text)})
		}
	}
	if len(spans) == 0 {
		return inputs
	}
	var out []shaping.Input
	for _, in := range inputs {
		cuts := []int{in.RunStart, in.RunEnd}
		for _, span := range spans {
			for _, cut := range span {
				if cut > in.RunStart && cut < in.RunEnd {
					cuts = append(cuts, cut)
				}
			}
		}
		sort.Ints(cuts)
		for i := 1; i < len(cuts); i++ {
			if cuts[i] == cuts[i-1] {
				continue
			}
			part := in
			part.RunStart, part.RunEnd = cuts[i-1], cuts[i]
			inside := false
			for _, span := range spans {
				if part.RunStart >= span[0] && part.RunEnd <= span[1] {
					part.Face, inside = u.source.emoji, true
				}
			}
			// The segmenter leaves a space after an emoji in the emoji font;
			// joining it would give it that font's narrow advance.
			if len(out) > 0 && inside && out[len(out)-1].Face == part.Face && out[len(out)-1].RunEnd == part.RunStart && out[len(out)-1].Direction == part.Direction {
				out[len(out)-1].RunEnd = part.RunEnd
			} else {
				out = append(out, part)
			}
		}
	}
	return out
}
