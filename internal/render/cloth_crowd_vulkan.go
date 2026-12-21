package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

func (b *ClothCrowd) queueVulkan(s *Scene3D, mesh *Mesh, texture *Texture, vertices []Vertex, world M4) bool {
	if mesh == nil || mesh.vulkan == nil || len(vertices) == 0 {
		return false
	}
	first, positions := s.vulkanFrame.ReserveClothPose(len(vertices))
	if positions == nil {
		return false
	}
	for i := range positions {
		pos := vertices[i].Pos
		positions[i] = [4]float32{pos[0], pos[1], pos[2], 1}
	}
	view := s.modelView(world)
	group := b.group(clothMaterial{mesh, texture})
	group.vulkanPlacements = append(group.vulkanPlacements, vulkan.MeshInstance{
		Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection), ClothOffset: first,
	})
	b.Uploaded += len(positions) * 16
	return true
}

func (b *ClothCrowd) drawVulkan(s *Scene3D) {
	style := vulkanSceneStyle{alphaRef: .5}
	raster := s.vulkanDrawRaster(style)
	uniforms := s.vulkanUniforms(Identity(), Identity(), Identity(), style, raster.DepthTest)
	b.UploadOps = 1
	frame := s.vulkanFrame
	limit := frame.Device().MapBatchLimit()
	raster.ClothInstanced = true
	b.vulkanGeometry.Crowd = true
	var page *vulkan.MapGeometry
	flush := func() {
		if len(b.vulkanDraws) == 0 {
			return
		}
		frame.AddMapBatch(page, b.vulkanDraws, b.vulkanInstances, uniforms, raster)
		drawCalls++
		clear(b.vulkanDraws)
		b.vulkanDraws, b.vulkanInstances = b.vulkanDraws[:0], b.vulkanInstances[:0]
	}
	for i := range len(b.materials) {
		group := &b.groups[i]
		material, ok := s.vulkanMaterial([8]*Texture{group.material.texture})
		if ok {
			mesh := group.material.mesh.vulkan
			if limit >= 2 && len(b.materials) > 1 {
				if nextPage, geometry, placed := s.vulkanMapPackingFrame.IncludeStreamedCrowdMesh(&b.vulkanGeometry, mesh, 8<<20, 4<<20, s.LimitCrowdUploads); placed {
					if page != nextPage {
						flush()
						page = nextPage
					}
					b.vulkanDraws = append(b.vulkanDraws, vulkan.MapBatchDraw{
						Range: geometry, First: len(b.vulkanInstances), Count: len(group.vulkanPlacements),
						Texture: vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
					})
					b.vulkanInstances = append(b.vulkanInstances, group.vulkanPlacements...)
					if len(b.vulkanDraws) == limit {
						flush()
					}
				} else {
					flush()
					frame.AddClothInstances(mesh, uniforms, material, raster, group.vulkanPlacements)
					drawCalls++
				}
			} else {
				frame.AddClothInstances(mesh, uniforms, material, raster, group.vulkanPlacements)
				drawCalls++
			}
		}
		group.vulkanPlacements = group.vulkanPlacements[:0]
		group.material = clothMaterial{}
	}
	flush()
	clear(b.materials)
}

func (b *ClothCrowd) TrimVulkanGeometry() { b.vulkanGeometry.Trim() }
