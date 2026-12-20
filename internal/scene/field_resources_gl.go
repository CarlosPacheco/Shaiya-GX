package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func (w *World) warmCoreFieldMeshes(s *render.Scene3D) {
	stream := w.stream
	batch := &w.mapBatch
	if stream.loader == nil || len(batch.Transforms) == 0 {
		return
	}
	batch.BeginCoreMapWarmup()
	for range 32 {
		if stream.coreWarmEntry >= len(stream.drawEntries) {
			break
		}
		entry := &stream.drawEntries[stream.coreWarmEntry]
		if entry.batch != nil && !entry.batch.dynamic && entry.object.detailClass != 1 {
			parts := entry.batch.model.Parts
			for stream.coreWarmPart < len(parts) {
				part := &parts[stream.coreWarmPart]
				alpha := render.NativeWorldAlphaRef(entry.batch.key.mani)
				if !batch.WarmCoreMapPlacement(s, part.meshAtLOD(0), part.Tex, entry.placement, alpha) {
					return
				}
				stream.coreWarmPart++
			}
		}
		stream.coreWarmEntry++
		stream.coreWarmPart = 0
	}
}
