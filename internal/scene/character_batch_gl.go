package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"slices"
)

func (b *CharacterBatch) drawGL(k *render.Skinner, s *render.Scene3D, actors []*Character, minimum int) {
	b.Stats = CrowdDrawStats{}
	if len(actors) < minimum || s.Shadow || !k.CrowdInstancing() {
		before := render.DrawCalls()
		for _, c := range actors {
			c.Draw(k, s)
		}
		b.Stats.Fallback = render.DrawCalls() - before
		return
	}
	if b.keys == nil {
		b.keys = make(map[render.SkinGroup]int)
		b.rigidKeys = make(map[rigidMaterial]int)
		b.partOffsets = make(map[*skinPart][2]int32)
		b.sharedPoses = make(map[crowdPaletteKey]int32)
	}
	if !b.frameActive {
		b.resetPalettes()
	}
	b.cloth.Begin(len(actors))
	b.prepared = slices.Grow(b.prepared[:0], len(actors))[:len(actors)]
	occlusion := s.ActiveOcclusion()
	forEachCrowdCharacter(actors, func(i int, c *Character) {
		draw := &b.prepared[i]
		*draw = crowdActorDraw{serial: c.Concealed || c.hasBlendedAttachment()}
		if draw.serial {
			return
		}
		_, draw.visible = c.prepareDrawPose(false)
		if !draw.visible {
			return
		}
		if occlusion != nil {
			if point, valid := c.occlusionWitness(); !valid || occlusion.PointMayBeHidden(point) {
				lo, hi, valid := c.drawOcclusionBounds()
				draw.occluded = valid && occlusion.BoxHidden(lo, hi)
			}
		}
		if !draw.occluded {
			draw.instance = s.CrowdSkinInstance(c.World)
		}
	})
	maxMatrices, maxInstances := s.CrowdLimits()
	if s.UsesVulkan() || s.UsesOpenGL33() {
		// Queue opaque capes for the whole camera pass before skin palettes or
		// serial attachments split the crowd into smaller submissions.
		s.Begin()
		for i, c := range actors {
			draw := &b.prepared[i]
			if c == nil || draw.serial || !draw.visible || draw.occluded ||
				len(c.parts) > maxInstances || len(c.parts) > maxMatrices/render.MaxBones {
				continue
			}
			if cloak := c.cloak; c.CloakVisible() && cloak.emblem == nil {
				draw.clothQueued = s.ModelBoundsOccluded(cloak.min, cloak.max, c.World) ||
					b.cloth.Queue(s, cloak.geometry.mesh, cloak.geometry.texture, cloak.id, cloak.version, cloak.vertices, c.World)
			}
		}
	}
	pending := 0
	for i, c := range actors {
		if c == nil {
			continue
		}
		draw := &b.prepared[i]
		partCount := len(c.parts)
		limitsExceeded := partCount > maxInstances || partCount > maxMatrices/render.MaxBones
		if draw.serial || (draw.visible && !draw.occluded && limitsExceeded) {
			b.flush(k, s)
			pending = 0
			before := render.DrawCalls()
			c.Draw(k, s)
			b.Stats.Fallback += render.DrawCalls() - before
			continue
		}
		if draw.occluded {
			occlusion.Culled++
		} else if draw.visible {
			if len(b.palettes.Matrices)+partCount*render.MaxBones > maxMatrices || pending+partCount > maxInstances {
				b.flush(k, s)
				b.resetPalettes()
				pending = 0
			}
			pending += partCount
			b.add(s, c, draw.instance, c.lastFinals, draw.clothQueued)
		}
	}
	b.flush(k, s)
	b.Stats.ClothBytes, b.Stats.ClothUploads = b.cloth.Uploaded, b.cloth.UploadOps
}
