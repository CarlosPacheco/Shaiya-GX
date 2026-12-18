package scene

import "github.com/Spelunkern/Shaiya-GX/internal/render"

// DrawEffectInstances draws one simulated effect at several places. The effect
// must be attached at the origin (SetAttachedTransform), so its particles are
// local and each place only translates them. One simulation and one batch per
// emitter serve every instance. With a world, flat quads follow its terrain.
func DrawEffectInstances(s *render.Scene3D, x *Effect, at []render.V3, ground *World) {
	if len(at) == 0 {
		return
	}
	x.prepareDraw(s.View, nil, nil)
	x.repeatDraws(at, ground)
	s.BeginEffects()
	for i := range x.draws {
		d := &x.draws[i]
		x.submit(s, *d)
		for _, piece := range x.groundPieces[d.ground0:d.ground1] {
			s.DrawEffectMeshClamped(piece.vertices, piece.indices, d.texture, render.Identity(), piece.color, d.source, d.destination, d.clamp)
		}
	}
	s.EndEffects()
}

// repeatDraws replaces the prepared batches with one copy of each per place.
// Flat quads over uneven ground leave the batch for a clipped mesh per
// particle, shared by all those places.
func (x *Effect) repeatDraws(at []render.V3, ground *World) {
	worlds, colors := x.instanceWorld[:0], x.instanceColor[:0]
	frames, poses := x.instanceFrames[:0], x.instancePoses[:0]
	x.groundWeights = x.groundWeights[:0]
	for _, p := range at {
		x.groundWeights = append(x.groundWeights, ground.groundWeight(p))
	}
	x.groundPieces = x.groundPieces[:0]
	for i := range x.draws {
		d := &x.draws[i]
		start, first := len(worlds), len(poses)
		d.ground0 = len(x.groundPieces)
		if d.flat {
			for k := d.start; k < d.end; k++ {
				piece := x.nextGroundPiece(x.batchColor[k])
				for j, p := range at {
					m := placed(x.batchWorld[k], p)
					if weight := x.groundWeights[j]; weight > 0 && piece.add(ground, m, p[1], weight, d.clamp) {
						continue
					}
					worlds = append(worlds, m)
					colors = append(colors, x.batchColor[k])
				}
				if len(piece.indices) == 0 {
					x.groundPieces = x.groundPieces[:len(x.groundPieces)-1]
				}
			}
		} else {
			for j, p := range at {
				for _, m := range x.batchWorld[d.start:d.end] {
					m = placed(m, p)
					// Particles away from the centre rise or sink with the ground there.
					if weight := x.groundWeights[j]; weight > 0 {
						m[13] += weight * (ground.Height(m[12], m[14]) - ground.Height(p[0], p[2]))
					}
					worlds = append(worlds, m)
				}
				colors = append(colors, x.batchColor[d.start:d.end]...)
				if d.geometry != nil {
					n := d.end - d.start
					frames = append(frames, x.batchFrames[d.poses:d.poses+n]...)
					poses = append(poses, x.batchPoses[d.poses:d.poses+n]...)
				}
			}
		}
		d.ground1 = len(x.groundPieces)
		d.start, d.end, d.poses = start, len(worlds), first
	}
	// Keep both sets of buffers, so neither is allocated again.
	x.batchWorld, x.instanceWorld = worlds, x.batchWorld
	x.batchColor, x.instanceColor = colors, x.batchColor
	x.batchFrames, x.instanceFrames = frames, x.batchFrames
	x.batchPoses, x.instancePoses = poses, x.batchPoses
}

type groundPiece struct {
	groundMesh
	color [4]float32
}

func (x *Effect) nextGroundPiece(color [4]float32) *groundPiece {
	if len(x.groundPieces) == cap(x.groundPieces) {
		x.groundPieces = append(x.groundPieces, groundPiece{})
	} else {
		x.groundPieces = x.groundPieces[:len(x.groundPieces)+1]
	}
	piece := &x.groundPieces[len(x.groundPieces)-1]
	piece.reset()
	piece.color = color
	return piece
}

func placed(m render.M4, at render.V3) render.M4 {
	m[12] += at[0]
	m[13] += at[1]
	m[14] += at[2]
	return m
}
