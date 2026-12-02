//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"fmt"
	"math"

	gximage "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// UI draws the game's widgets and text on the bgfx device.
type UI struct {
	device  *Device
	sprites *Sprites
	err     error
}

var _ render.SpriteBackend = (*UI)(nil)

func (d *Device) NewUI(vertex, fragment []byte) (*UI, error) {
	sprites, err := d.NewSprites(vertex, fragment)
	if err != nil {
		return nil, err
	}
	return &UI{device: d, sprites: sprites}, nil
}

func (u *UI) Upload(src gximage.Texture) (*render.Texture, error) {
	return u.upload(src, false)
}

func (u *UI) UploadWrapped(src gximage.Texture) (*render.Texture, error) {
	return u.upload(src, true)
}

func (u *UI) upload(src gximage.Texture, wrap bool) (*render.Texture, error) {
	var texture *Texture
	var err error
	if wrap {
		texture, err = u.device.uploadTexture(src, 0)
	} else {
		texture, err = u.device.UploadTexture(src)
	}
	if err != nil {
		u.err = err
		return nil, err
	}
	w, h := texture.Size()
	return render.NewExternalTexture(w, h, texture), nil
}

func (u *UI) Begin(w, h int) {
	u.sprites.clip.Reset()
	u.device.SetUIResolution(w, h)
}

func (u *UI) DrawFlat(texture *render.Texture, x, y, w, h float32, tint [4]float32) {
	u.Draw(texture, x, y, w, h, 0, 0, 1, 1, tint)
}

func (u *UI) ClipRect(x, y, w, h float32) func() { return u.sprites.clip.Push(x, y, w, h) }

func (u *UI) Draw(texture *render.Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32) {
	u.draw(texture, x, y, w, h, u0, v0, u1, v1, tint, spriteAlpha)
}

func (u *UI) DrawRotated(texture *render.Texture, cx, cy, w, h, angle, u0, v0, u1, v1 float32, tint [4]float32) {
	if _, _, _, _, _, _, _, _, visible := u.sprites.clip.Apply(cx-w/2, cy-h/2, w, h, u0, v0, u1, v1); !visible {
		return
	}
	u.Draw(texture, cx-w/2, cy-h/2, w, h, u0, v0, u1, v1, tint)
	if u.err != nil {
		return
	}
	vertices := u.sprites.vertices
	sine, cosine := math.Sincos(float64(angle))
	sn, cs := float32(sine), float32(cosine)
	for i := len(vertices) - 6; i < len(vertices); i++ {
		v := &vertices[i]
		x, y := v.x-cx, v.y-cy
		v.x, v.y = cx+x*cs-y*sn, cy+x*sn+y*cs
	}
}

func (u *UI) DrawCircle(texture *render.Texture, x, y, diameter, u0, v0, u1, v1 float32, tint [4]float32) {
	if u.err != nil || diameter <= 2 {
		return
	}
	if texture == nil {
		u.err = fmt.Errorf("missing bgfx UI circle texture")
		return
	}
	resource, ok := texture.Resource().(*Texture)
	if !ok {
		u.err = fmt.Errorf("UI circle texture belongs to a different renderer")
		return
	}
	const segments = 96
	s := u.sprites
	if s.texture != resource || s.blend != spriteAlpha || len(s.vertices)+segments*9 > maxBatchVertices {
		if u.err = s.Flush(); u.err != nil {
			return
		}
		s.texture, s.blend = resource, spriteAlpha
	}
	r := diameter / 2
	transparent := tint
	transparent[3] = 0
	vertex := func(dx, dy float32, color [4]float32) spriteVertex {
		return spriteVertex{x + r + dx, y + r + dy, (u0+u1)/2 + (u1-u0)*dx/diameter,
			(v0+v1)/2 + (v1-v0)*dy/diameter, color, s.labelDepth}
	}
	center := vertex(0, 0, tint)
	rim := func(i int) (spriteVertex, spriteVertex) {
		sn, cs := math.Sincos(float64(i) * 2 * math.Pi / segments)
		dx, dy := float32(cs), float32(sn)
		return vertex(dx*(r-1), dy*(r-1), tint), vertex(dx*r, dy*r, transparent)
	}
	inner, outer := rim(0)
	for i := 1; i <= segments; i++ {
		nextInner, nextOuter := rim(i)
		s.vertices = append(s.vertices, center, inner, nextInner, inner, outer, nextOuter, inner, nextOuter, nextInner)
		inner, outer = nextInner, nextOuter
	}
}

func (u *UI) DrawGrayscale(texture *render.Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32) {
	u.Flush()
	u.sprites.grayscale = true
	u.Draw(texture, x, y, w, h, u0, v0, u1, v1, tint)
	u.Flush()
	u.sprites.grayscale = false
}

func (u *UI) DrawAdditive(texture *render.Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, useAlpha bool) {
	blend := spriteAdditive
	if !useAlpha {
		blend = spriteAdditiveRGB
	}
	u.draw(texture, x, y, w, h, u0, v0, u1, v1, tint, blend)
}

func (u *UI) draw(texture *render.Texture, x, y, w, h, u0, v0, u1, v1 float32, tint [4]float32, blend spriteBlend) {
	if u.err != nil {
		return
	}
	if texture == nil {
		u.err = fmt.Errorf("missing bgfx UI texture")
		return
	}
	resource, ok := texture.Resource().(*Texture)
	if !ok {
		u.err = fmt.Errorf("UI texture belongs to a different renderer")
		return
	}
	u.err = u.sprites.draw(resource, x, y, w, h, u0, v0, u1, v1, tint, blend)
}

// DrawCooldown draws the native square sweep with a solid white texture.
func (u *UI) DrawCooldown(texture *render.Texture, x, y, size, remaining float32, tint [4]float32) {
	if u.err != nil || remaining <= 0 {
		return
	}
	resource, ok := texture.Resource().(*Texture)
	if !ok {
		u.err = fmt.Errorf("cooldown texture belongs to a different renderer")
		return
	}
	s := u.sprites
	if s.texture != resource || s.blend != spriteAlpha || len(s.vertices)+24 > maxBatchVertices {
		if u.err = s.Flush(); u.err != nil {
			return
		}
		s.texture, s.blend = resource, spriteAlpha
	}
	render.CooldownTriangles(remaining, func(triangle [3][2]float32) {
		for _, v := range triangle {
			s.vertices = append(s.vertices, spriteVertex{x + v[0]*size, y + v[1]*size, .5, .5, tint, s.labelDepth})
		}
	})
}

func (u *UI) DrawImage(texture *render.Texture, x, y float32) {
	u.Draw(texture, x, y, float32(texture.W), float32(texture.H), 0, 0, 1, 1, [4]float32{1, 1, 1, 1})
}

func (u *UI) Flush() {
	if u.err == nil {
		u.err = u.sprites.Flush()
	}
}

func (u *UI) DrawTarget(target *RenderTarget, x, y, w, h float32) {
	if u.err == nil {
		u.err = u.sprites.DrawTarget(target, x, y, w, h)
	}
}

func (u *UI) DrawTransparentTarget(target *RenderTarget, x, y, w, h float32) {
	if u.err == nil {
		u.err = u.sprites.drawTarget(target, x, y, w, h, spritePremultiplied)
	}
}

func (u *UI) DrawMaskedTarget(target *RenderTarget, mask *render.Texture, x, y float32) {
	if u.err != nil {
		return
	}
	resource, ok := mask.Resource().(*Texture)
	if !ok {
		u.err = fmt.Errorf("UI mask belongs to a different renderer")
		return
	}
	u.err = u.sprites.drawSnapshot(&target.color, resource, x, y, float32(resource.width), float32(resource.height))
}

func (u *UI) DrawMasked(texture, mask *render.Texture, x, y float32) {
	if u.err != nil {
		return
	}
	image, imageOK := snapshotTexture(texture)
	clip, clipOK := mask.Resource().(*Texture)
	if !imageOK || !clipOK {
		u.err = fmt.Errorf("UI snapshot or mask belongs to a different renderer")
		return
	}
	u.err = u.sprites.drawSnapshot(image, clip, x, y, float32(clip.width), float32(clip.height))
}

func (u *UI) DrawPortrait(texture *render.Texture, x, y, w, h float32) {
	if u.err != nil {
		return
	}
	resource, ok := snapshotTexture(texture)
	if !ok {
		u.err = fmt.Errorf("UI portrait belongs to a different renderer")
		return
	}
	u.err = u.sprites.drawSnapshot(resource, nil, x, y, w, h)
}

func (u *UI) SetNameDepth(target *RenderTarget, depth float32) {
	if u.err == nil {
		u.err = u.sprites.SetNameDepth(target, depth)
	}
}

func (u *UI) Err() error { return u.err }

func (u *UI) Close() { u.sprites.Close() }
