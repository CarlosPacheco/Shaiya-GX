package scene

import (
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	img "github.com/Spelunkern/Shaiya-GX/internal/data/image"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// effectLight is what an effect throws on its surroundings at night: its own
// colour, taken from its art, at the middle of its emitters.
type effectLight struct {
	color  [3]float32
	offset render.V3
}

func (l effectLight) lit() bool { return l.color != [3]float32{} }

const blendOne = 1 // destination ONE: an additive, self-lit layer

// lightTint is the colour of a texture's visible, bright texels, weighted by
// how bright they are.
func (a *Assets) lightTint(file string) [3]float32 {
	key := strings.ToLower(file)
	if tint, ok := a.lightTints[key]; ok {
		return tint
	}
	var tint [3]float32
	if raw, err := a.Arc.ReadFile(file); err == nil {
		if decoded, err := img.DecodeResource(file, raw); err == nil {
			var pixels []byte
			if decoded.RGBA != nil {
				pixels = decoded.RGBA.Pix
			} else if decoded.DDS != nil {
				pixels, _ = decoded.DDS.LevelRGBA(min(2, len(decoded.DDS.Levels)-1))
			}
			tint = pixelTint(pixels)
		}
	}
	if a.lightTints == nil {
		a.lightTints = map[string][3]float32{}
	}
	a.lightTints[key] = tint
	return tint
}

func pixelTint(rgba []byte) (tint [3]float32) {
	var total float32
	for i := 0; i+3 < len(rgba); i += 4 {
		p := rgba[i : i+4]
		weight := float32(max(p[0], p[1], p[2])) * float32(p[3])
		weight *= weight
		for c := range 3 {
			tint[c] += float32(p[c]) * weight
		}
		total += weight
	}
	for c := range tint {
		tint[c] /= max(total, 1) * 255
	}
	return tint
}

// lampColor turns a raw tint into a light: the hue at full value, with white
// and grey effects (mist, water spray) far weaker than coloured ones.
func lampColor(raw [3]float32) (color [3]float32) {
	top, low := max(raw[0], raw[1], raw[2]), min(raw[0], raw[1], raw[2])
	if top < .08 {
		return color
	}
	strength := .3 + .7*(top-low)/top
	for i := range color {
		color[i] = raw[i] / top * strength
	}
	return color
}

// meanAlpha is the average alpha of a colour curve; without keys the
// particles are fully opaque.
func meanAlpha(keys []effect.ColorFrame) float32 {
	if len(keys) == 0 {
		return 1
	}
	var sum float32
	for _, k := range keys {
		sum += k.RGBA[3]
	}
	return min(max(sum/float32(len(keys)), 0), 1)
}

// spreadDimming keeps a light's energy roughly constant as it widens: the same
// glow over a big area, such as a drifting cloud, throws less on each part of it.
func spreadDimming(radius float32) float32 {
	const compact = 5
	return min(1, compact/max(radius, compact))
}

// emittersLight averages the additive emitters of an effect.
func (a *Assets) emittersLight(l *effect.Library, emitters []effectEmitter) (light effectLight) {
	var sum [3]float32
	var offset render.V3
	n := float32(0)
	for _, e := range emitters {
		d := e.definition
		if d.Parameters().DestinationBlend != blendOne || len(d.Textures) == 0 {
			continue
		}
		id := d.Textures[0]
		if id < 0 || int(id) >= len(l.Textures) {
			continue
		}
		tint := a.lightTint("Effect/DDS/" + path.Base(strings.ReplaceAll(l.Textures[id], `\`, "/")))
		if len(d.Colors) > 0 {
			var mean [3]float32
			for _, f := range d.Colors {
				for c := range 3 {
					mean[c] += f.RGBA[c] / float32(len(d.Colors))
				}
			}
			for c := range 3 {
				tint[c] *= mean[c]
			}
		}
		// A faint emitter lights little: weigh it by how opaque its particles are
		// over their life.
		visible := meanAlpha(d.Colors)
		for c := range 3 {
			sum[c] += tint[c] * visible
		}
		offset = offset.Add(render.V3(d.Position))
		n++
	}
	if n > 0 {
		light.color = lampColor([3]float32{sum[0] / n, sum[1] / n, sum[2] / n})
		light.offset = offset.Scale(1 / n)
	}
	return light
}

func addLight(s *render.Scene3D, at render.V3, color [3]float32, radius float32) {
	s.AddNightLight(vulkan.NightLight{Pos: at, Radius: radius, Color: color})
}

// addEnchantLight lights around the particles a weapon enchantment has in the air.
func addEnchantLight(s *render.Scene3D, enchant *weaponEnchant) {
	if s.NightGlow <= 0 || len(enchant.worlds) == 0 {
		return
	}
	var at render.V3
	for _, m := range enchant.worlds {
		at = at.Add(render.V3{m[12], m[13], m[14]})
	}
	var sum [3]float32
	for _, layer := range enchant.recipe.layers {
		for c := range 3 {
			sum[c] += layer.tint[c]
		}
	}
	color := lampColor([3]float32{sum[0] / float32(len(enchant.recipe.layers)), sum[1] / float32(len(enchant.recipe.layers)), sum[2] / float32(len(enchant.recipe.layers))})
	if color == [3]float32{} {
		return
	}
	for c := range color {
		color[c] *= .75
	}
	addLight(s, at.Scale(1/float32(len(enchant.worlds))), color, 3.5)
}

func addGlowLight(s *render.Scene3D, glow *Effect, matrix render.M4) {
	if s.NightGlow > 0 && glow.light.lit() {
		color := glow.light.color
		for c := range color {
			color[c] *= .6
		}
		addLight(s, transformPoint(glow.light.offset, matrix), color, 3)
	}
}
