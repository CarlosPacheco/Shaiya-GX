package scene

import (
	"iter"
	"math"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type maniRotor struct {
	model *Model
	base  render.M4
	axis  render.V3
	speed float32
}

func (r maniRotor) transform(elapsed float64) render.M4 {
	return ManiTransform(r.base, r.axis, r.speed, elapsed)
}

func ManiTransform(base render.M4, axis render.V3, speed float32, elapsed float64) render.M4 {
	a := axis.Norm()
	if a.Len() == 0 || speed == 0 {
		return base
	}
	t := math.Mod(elapsed*float64(speed)*30, 2*math.Pi)
	c, s := float32(math.Cos(t)), float32(math.Sin(t))
	x, y, z := a[0], a[1], a[2]
	d := 1 - c
	rotation := render.M4{
		c + x*x*d, x*y*d + z*s, x*z*d - y*s, 0,
		y*x*d - z*s, c + y*y*d, y*z*d + x*s, 0,
		z*x*d + y*s, z*y*d - x*s, c + z*z*d, 0,
		0, 0, 0, 1,
	}
	return rotation.Mul(base)
}

func readMani(a *Assets, w *world.WLD, id int32, cache map[int32]world.Mani) world.Mani {
	if id < 0 || int(id) >= len(w.ManiAssets) {
		return world.Mani{}
	}
	if mani, ok := cache[id]; ok {
		return mani
	}
	name := path.Base(strings.ReplaceAll(w.ManiAssets[id], `\`, "/"))
	var mani world.Mani
	if data, err := a.Arc.ReadFile("Entity/Mani/" + name); err == nil {
		mani, _ = world.ParseMani(data)
	}
	cache[id] = mani
	return mani
}

type ManiPlacement struct {
	File  string
	Base  render.M4
	Axis  render.V3
	Speed float32
}

func ManiPlacements(a *Assets, w *world.WLD) iter.Seq[ManiPlacement] {
	return func(yield func(ManiPlacement) bool) {
		cache := make(map[int32]world.Mani)
		for _, instance := range w.Manis {
			if instance.Building < 0 || int(instance.Building) >= len(w.Buildings.Assets) {
				continue
			}
			p := ManiPlacement{
				File: "Entity/Building/" + w.Buildings.Assets[instance.Building],
				Base: render.Basis(render.V3(instance.Pos), render.V3(instance.Fwd), render.V3(instance.Up)),
			}
			mani := readMani(a, w, instance.Mani, cache)
			if mani.Rotate && mani.Speed != 0 && render.V3(mani.Axis).Len() > 0 {
				p.Axis, p.Speed = render.V3(mani.Axis), mani.Speed
			}
			if !yield(p) {
				return
			}
		}
	}
}

func (w *World) addManis(a *Assets) {
	for p := range ManiPlacements(a, w.WLD) {
		model, err := a.SMOD(p.File)
		if err != nil {
			continue
		}
		if p.Speed != 0 {
			w.rotors = append(w.rotors, maniRotor{model: model, base: p.Base, axis: p.Axis, speed: p.Speed})
		} else {
			w.Objects = append(w.Objects, Instance{Model: model, World: p.Base, Mani: true})
		}
	}
}

func LayoutManiTransform(base render.M4, animation world.Mani, elapsed float64) render.M4 {
	if !animation.Rotate {
		return base
	}
	return (maniRotor{base: base, axis: render.V3(animation.Axis), speed: animation.Speed}).transform(elapsed)
}
