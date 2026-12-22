package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
	"slices"
)

// WarmFieldMesh packs geometry without enqueuing a draw or changing visibility.
func (b *MapBatch) WarmFieldMesh(s *Scene3D, mesh *Mesh) bool {
	if gl.Active() {
		return false // GL streams field meshes as they are drawn
	}
	frame := s.vulkanFrame
	if frame != s.vulkanMapPackingFrame {
		return false
	}
	if frame == nil || b.vulkanStream == nil ||
		frame.Device().MapAssetBatchLimit() == 0 || mesh == nil || !mesh.immutable {
		return true
	}
	return frame.WarmStreamedMapMesh(b.vulkanStream, mesh.vulkan, mapMaxVertices, mapMaxIndices)
}

func (b *MapBatch) drawVulkan(s *Scene3D, translucent bool) {
	frame := s.vulkanFrame
	limit := frame.Device().MapAssetBatchLimit()
	var textureSlots [vulkan.MapBatchTextures]vulkan.MapBatchTexture
	textures := textureSlots[:0]
	b.vulkanPlacements = slices.Grow(b.vulkanPlacements[:0], len(b.visible))[:len(b.visible)]
	b.vulkanPoseReady = slices.Grow(b.vulkanPoseReady[:0], len(b.visible))[:len(b.visible)]
	clear(b.vulkanPoseReady)
	var cull bool
	var page *vulkan.MapGeometry
	flush := func() {
		if len(b.vulkanDraws) == 0 {
			return
		}
		style := vulkanSceneStyle{}
		uniforms := s.vulkanUniforms(Identity(), M4{}, M4{}, style, s.vulkanRaster.DepthTest)
		raster := s.vulkanRaster
		raster.CullBack, raster.Clockwise = cull, cull
		raster.Source, raster.Destination, raster.Blend, raster.DepthEqual = 0, 0, vulkan.MeshOpaque, false
		if translucent {
			raster.Blend, raster.DepthWrite = vulkan.MeshAlpha, false
		}
		frame.AddMapAssetBatch(page, b.vulkanDraws, b.vulkanPlacements, uniforms, raster)
		clear(b.vulkanDraws)
		b.vulkanDraws = b.vulkanDraws[:0]
		textures = textures[:0]
		drawCalls++
	}
	drawOne := func(i int) {
		flush()
		if translucent {
			b.drawSerialTranslucentOne(s, b.draws[i])
		} else {
			b.drawSerial(s, b.draws[i:i+1])
		}
	}
	for i, d := range b.draws {
		if d.lightmap != nil || !d.mesh.immutable {
			drawOne(i)
			continue
		}
		var geometry vulkan.MapMeshRange
		var ok bool
		nextPage := &b.vulkanGeometry
		if b.vulkanStream != nil {
			// Reflection targets share the presentation frame's packing budget.
			nextPage, geometry, ok = s.vulkanMapPackingFrame.IncludeStreamedMapMesh(b.vulkanStream, d.mesh.vulkan, mapMaxVertices, mapMaxIndices)
		} else {
			geometry, ok = nextPage.Include(d.mesh.vulkan, mapMaxVertices, mapMaxIndices)
		}
		if !ok {
			drawOne(i)
			continue
		}
		nextCull := d.mesh.CullBack && !translucent
		nextLit := !translucent || !d.unlit
		if len(b.vulkanDraws) == limit || nextCull != cull || nextPage != page {
			flush()
		}
		cull, page = nextCull, nextPage
		material, ok := s.vulkanMaterial([8]*Texture{d.tex})
		if !ok {
			clear(b.vulkanDraws)
			b.vulkanDraws = b.vulkanDraws[:0]
			return
		}
		texture := vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]}
		if !slices.Contains(textures, texture) {
			if len(textures) == len(textureSlots) {
				flush()
			}
			textures = append(textures, texture)
		}
		b.vulkanDraws = append(b.vulkanDraws, vulkan.MapBatchDraw{
			Range: geometry, First: d.first, Count: d.count, Texture: texture,
			MapAlpha: d.alpha, MapLit: nextLit,
		})
		for i := d.first; i < d.first+d.count; i++ {
			if b.vulkanPoseReady[i] {
				continue
			}
			model := b.Transforms[b.visible[i]]
			view := s.modelView(model)
			b.vulkanPlacements[i] = vulkan.MeshInstance{
				Model: model, ModelView: view, ModelViewProjection: view.Mul(s.projection),
			}
			b.vulkanPoseReady[i] = true
		}
	}
	flush()
}

// EnableFieldStreaming keeps Vulkan map geometry resident in stable pages.
func (b *MapBatch) EnableFieldStreaming() {
	if b.vulkanStream == nil {
		b.vulkanStream = &vulkan.StreamedMapGeometry{}
	}
}
