package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"slices"
)

func (w *World) DrawTranslucentVANIGL(s *render.Scene3D) {
	if s.Shadow {
		return
	}
	if w.stream != nil && s.ClipPlane == [4]float32{} {
		if s.UsesVulkan() {
			defer w.warmFieldMeshes(s)
		} else if s.UsesOpenGL33() {
			defer w.warmCoreFieldMeshes(s)
		}
	}
	if len(w.blendedVani) != 0 {
		f := render.ViewFrustum(s.View, s.VisibilityProjection())
		for _, placement := range w.blendedVani {
			asset, matrix := placement.asset, placement.matrix
			center := transformPoint(asset.center, matrix)
			if asset.visible(s, f, matrix, center) {
				w.queueBlendedVani(s, asset, matrix, center)
			}
		}
	}
	visible := w.visibleBlendedVani
	if len(visible) == 0 {
		return
	}
	batch := &w.vaniBatch
	order := w.vaniBlendOrder[:0]
	for i, placement := range visible {
		order = append(order, vaniDepthKey(placement.depth, uint32(i)))
	}
	slices.Sort(order)
	w.vaniBlendOrder = order
	w.vaniBlendIDs = w.vaniBlendIDs[:0]
	for _, key := range order {
		w.vaniBlendIDs = append(w.vaniBlendIDs, visible[uint32(key)].placement)
	}
	firstPlacement := batch.Placements(w.vaniBlendIDs)
	for i := 0; i < len(order); {
		first := visible[uint32(order[i])]
		if model := first.model; model != nil {
			runLen := 1
			// Multiple parts can overlap. Grouping those draws by part would
			// interleave placements in a different alpha compositing order.
			for len(model.Parts) == 1 && i+runLen < len(order) {
				next := visible[uint32(order[i+runLen])]
				if next.model != model || next.lod != first.lod {
					break
				}
				runLen++
			}
			for p := range model.Parts {
				part := &model.Parts[p]
				batch.AddTranslucent(part.meshAtLOD(first.lod), part.Tex, true, firstPlacement+i, runLen)
			}
			i += runLen
			continue
		}
		asset := first.asset
		asset.updatePose(w.elapsed)
		runLen := 1
		if len(asset.parts) == 1 {
			for i+runLen < len(order) && visible[uint32(order[i+runLen])].asset == asset {
				runLen++
			}
		}
		for _, part := range asset.parts {
			batch.AddTranslucent(part.mesh, part.texture, !asset.unlit, firstPlacement+i, runLen)
		}
		i += runLen
	}
	batch.DrawTranslucent(s)
	w.clearBlendedVANI()
}
