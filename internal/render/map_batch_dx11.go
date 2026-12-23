package render

import (
	"cmp"
	"slices"
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// drawPackedDX11 batches different meshes for Direct3D 11. Translucent draws
// keep their submission order.
func (b *MapBatch) drawPackedDX11(s *Scene3D, translucent bool) {
	frame := s.vulkanFrame
	b.packedDraws = b.packedDraws[:0]
	flush := func() {
		if len(b.packedDraws) == 0 {
			return
		}
		if !translucent {
			// Opaque order is free: keep each cull mode and texture together.
			slices.SortStableFunc(b.packedDraws, func(x, y vulkan.PackedDraw) int {
				if x.Cull != y.Cull {
					if y.Cull {
						return -1
					}
					return 1
				}
				return cmp.Compare(uintptr(unsafe.Pointer(x.Texture.Image)), uintptr(unsafe.Pointer(y.Texture.Image)))
			})
		}
		view := s.modelView(Identity())
		uniforms := s.vulkanUniforms(Identity(), view, view.Mul(s.projection), vulkanSceneStyle{}, s.vulkanRaster.DepthTest)
		raster := s.vulkanRaster
		raster.Source, raster.Destination, raster.Blend, raster.DepthEqual = 0, 0, vulkan.MeshOpaque, false
		if translucent {
			raster.Blend, raster.DepthWrite = vulkan.MeshAlpha, false
		}
		drawCalls += frame.AddPacked(&b.packedStore, b.packedDraws, uniforms, raster)
		clear(b.packedDraws)
		b.packedDraws = b.packedDraws[:0]
	}
	for i, d := range b.draws {
		material, ok := s.vulkanMaterial([8]*Texture{d.tex})
		if d.lightmap != nil || !d.mesh.immutable || !d.mesh.vulkan.Packable() || !ok {
			if translucent {
				flush()
				b.drawSerialTranslucentOne(s, d)
			} else {
				b.drawSerial(s, b.draws[i:i+1])
			}
			continue
		}
		draw := vulkan.PackedDraw{
			Mesh:    d.mesh.vulkan,
			Texture: vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
			Alpha:   d.alpha, Lit: !translucent || !d.unlit, Cull: d.mesh.CullBack && !translucent,
		}
		for _, id := range b.visible[d.first : d.first+d.count] {
			draw.World = b.Transforms[id]
			b.packedDraws = append(b.packedDraws, draw)
		}
	}
	flush()
}
