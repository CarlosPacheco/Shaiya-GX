package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Every weighted vertex lies in the convex hull of its transformed bone
// positions. Bounding each bone's influencing vertices and merging the
// transformed boxes therefore bounds the complete skinned mesh.
type boneBounds struct {
	min, max render.V3
	used     bool
	// radius is the largest |v * inverse bind| over the vertices this bone
	// moves: the exact bone-space reach, tighter than the box corners.
	radius      float64
	radiusKnown bool
}

// setBoneRadii measures each bone's vertices in its own space. A skinned
// vertex is a convex blend of its bones' transforms, so its distance from
// the model origin never exceeds the largest per-bone reach.
func setBoneRadii(bounds []boneBounds, vertices []render.SkinVertex, binds []render.M4) {
	if len(bounds) == 0 {
		return
	}
	for _, v := range vertices {
		indices, weights := v.Influences()
		for i, weight := range weights {
			if weight == 0 {
				continue
			}
			bone := min(max(indices[i], 0), len(bounds)-1)
			m := render.Identity()
			if bone < len(binds) {
				m = binds[bone]
			}
			var squared float64
			for axis := range 3 {
				x := float64(v.Pos[0])*float64(m[axis]) + float64(v.Pos[1])*float64(m[4+axis]) + float64(v.Pos[2])*float64(m[8+axis]) + float64(m[12+axis])
				squared += x * x
			}
			b := &bounds[bone]
			b.radius = math.Max(b.radius, math.Sqrt(squared))
		}
	}
	for i := range bounds {
		b := &bounds[i]
		b.radiusKnown = b.used && finiteBound(b.radius)
	}
}

// Shared palettes reuse bone-to-world matrices for the duration of one
// bounds calculation. Only bones with influencing vertices are transformed.
type boundPalette struct {
	world  []render.M4
	ready  [(render.MaxBones + 63) / 64]uint64
	shared bool
}

func (p *boundPalette) transform(bone int, pose, world render.M4) render.M4 {
	if !p.shared || bone >= len(p.world) {
		return pose.MulAffine(world)
	}
	bit := uint64(1) << (bone % 64)
	if p.ready[bone/64]&bit == 0 {
		p.world[bone] = pose.MulAffine(world)
		p.ready[bone/64] |= bit
	}
	return p.world[bone]
}

func makeBoneBounds(vertices []render.SkinVertex, bones int) ([]boneBounds, bool) {
	count := min(bones, render.MaxBones)
	if count == 0 {
		count = 1
	}
	out := make([]boneBounds, count)
	for _, v := range vertices {
		indices, weights := v.Influences()
		sum := v.Weight + v.SecondWeight + v.ThirdWeight
		if !(v.Weight >= 0 && v.SecondWeight >= 0 && v.ThirdWeight >= 0 && sum >= 1-1e-6 && sum <= 1+1e-6) {
			return nil, false
		}
		for _, x := range v.Pos {
			if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) {
				return nil, false
			}
		}
		for i, weight := range weights {
			if weight == 0 {
				continue
			}
			bone := min(max(indices[i], 0), count-1)
			box := &out[bone]
			if !box.used {
				box.min, box.max, box.used = v.Pos, v.Pos, true
			} else {
				for axis := range 3 {
					box.min[axis] = min(box.min[axis], v.Pos[axis])
					box.max[axis] = max(box.max[axis], v.Pos[axis])
				}
			}
		}
	}
	return out, true
}

func unionTransformedBox(lo, hi *render.V3, valid *bool, minv, maxv render.V3, m render.M4) bool {
	if m[3] != 0 || m[7] != 0 || m[11] != 0 || m[15] != 1 {
		return false
	}
	center := minv.Add(maxv).Scale(.5)
	half := maxv.Sub(minv).Scale(.5)
	world := transformPoint(center, m)
	for axis := range 3 {
		extent := float32(math.Abs(float64(m[axis])))*half[0] + float32(math.Abs(float64(m[4+axis])))*half[1] + float32(math.Abs(float64(m[8+axis])))*half[2]
		if math.IsNaN(float64(world[axis])) || math.IsInf(float64(world[axis]), 0) || math.IsNaN(float64(extent)) || math.IsInf(float64(extent), 0) {
			return false
		}
		a, b := world[axis]-extent, world[axis]+extent
		if !*valid {
			lo[axis], hi[axis] = a, b
		} else {
			lo[axis] = min(lo[axis], a)
			hi[axis] = max(hi[axis], b)
		}
	}
	*valid = true
	return true
}

// WorldBounds bounds skinned parts and equipment in the current pose. Unknown
// geometry returns invalid so callers can use their conservative fallback.
func (c *Character) WorldBounds() (render.V3, render.V3, bool) {
	if c == nil || c.clip == nil {
		return render.V3{}, render.V3{}, false
	}
	if !c.boundReady || c.boundClip != c.clip || c.boundTime != c.Time || c.boundWorld != c.World || c.boundMounted != c.Mounted {
		finals := c.preparePose()
		lo, hi := render.V3{}, render.V3{}
		has, valid := false, true
		for partIndex, p := range c.parts {
			if !p.bounded {
				valid = false
				break
			}
			source := c.poseSources[partIndex]
			palette := &c.boundPalettes[source]
			if source == partIndex && palette.shared {
				palette.world = poseBuffer(palette.world, min(len(p.pose), render.MaxBones))
				clear(palette.ready[:])
			}
			for i, box := range p.bounds {
				if !box.used {
					continue
				}
				m := c.World
				if len(p.pose) > 0 {
					if i >= len(p.pose) {
						valid = false
						break
					}
					m = palette.transform(i, p.pose[i], c.World)
				}
				if !unionTransformedBox(&lo, &hi, &has, box.min, box.max, m) {
					valid = false
					break
				}
			}
			if !valid {
				break
			}
		}
		if valid && !c.Mounted {
			for _, a := range c.attachments {
				if a.bone < 0 || a.bone >= len(finals) {
					continue
				}
				if a.part == nil || !a.part.bounded {
					valid = false
					break
				}
				m := a.extra.MulAffine(finals[a.bone]).MulAffine(c.World)
				if !unionTransformedBox(&lo, &hi, &has, a.part.boundMin, a.part.boundMax, m) {
					valid = false
					break
				}
			}
		}
		c.boundClip, c.boundTime, c.boundWorld, c.boundMounted = c.clip, c.Time, c.World, c.Mounted
		c.boundReady, c.boundValid = true, valid && has
		if c.boundValid {
			for axis := range 3 {
				lo[axis] -= .01
				hi[axis] += .01
			}
			c.boundMin, c.boundMax = lo, hi
		}
	}
	return c.boundMin, c.boundMax, c.boundValid
}

// Visible tests the conservative coarse box first; only a box that straddles
// a plane needs the exact posed bounds.
func (c *Character) Visible(frustum render.Frustum, clip [4]float32) bool {
	return c.crowdVisible(frustum, clip)
}

func (c *Character) crowdVisible(frustum render.Frustum, clip [4]float32) bool {
	if c.preCulled {
		return true
	}
	if lo, hi, valid := c.CoarseBodyBounds(); valid {
		visible, inside := frustum.ClassifyBox(lo, hi, clip)
		if !visible || inside {
			return visible
		}
	}
	lo, hi, valid := c.WorldBounds()
	return !valid || render.ClipBoxVisible(clip, lo, hi) && frustum.BoxVisible(lo, hi)
}

// The crown vertex contributes to a known bone's bounds. Its position under
// that bone alone is inside the union, even for a vertex with mixed weights.
func (c *Character) occlusionWitness() (render.V3, bool) {
	p := c.head
	if p == nil || !p.bounded || len(p.vertices) == 0 || len(p.bounds) == 0 {
		return render.V3{}, false
	}
	m := c.World
	if len(p.pose) != 0 {
		indices, weights := p.top.Influences()
		bone := indices[0]
		for i, weight := range weights {
			if weight > 0 {
				bone = indices[i]
				break
			}
		}
		bone = min(max(0, bone), len(p.bounds)-1)
		if bone >= len(p.pose) || !p.bounds[bone].used {
			return render.V3{}, false
		}
		m = p.pose[bone].MulAffine(m)
	}
	return transformPoint(p.top.Pos, m), true
}

// Companion marks pets and wings: their owner tests them with a cheap sphere
// before queueing, so the crowd never computes their posed bounds.
func (c *Character) Companion() { c.preCulled = true }

// SyncLoop puts the current loop on a shared clock, so equal pets and wings
// reuse one sampled pose.
func (c *Character) SyncLoop(clock float64) {
	if c.clip == nil || c.oneShot || c.blendLeft > 0 {
		return
	}
	if d := float64(c.clip.Duration()); d > 0 {
		c.Time = float32(math.Mod(clock*float64(c.rate.factor()), d))
	}
}
