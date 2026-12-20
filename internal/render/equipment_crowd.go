package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/gl"
import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

// EquipmentCrowd packs opaque weapons and shields while retaining their
// existing depth, lighting, face culling and alpha-test state.
type EquipmentCrowd struct {
	geometry  vulkan.StreamedMapGeometry
	page      *vulkan.MapGeometry
	draws     []vulkan.MapBatchDraw
	instances []vulkan.MeshInstance

	// OpenGL 3.3 state.
	coreWorlds []M4
	coreRanges []equipmentRange
	coreBatch  MapBatch
}

func (b *EquipmentCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, worlds []M4, alphaRef float32) bool {
	if gl.Active() {
		return b.QueueGL(s, mesh, texture, worlds, alphaRef)
	}

	if s.vulkanFrame.Device().MapBatchLimit() < 2 || mesh == nil || mesh.vulkan == nil || (alphaRef != -1 && alphaRef != .5) || len(worlds) == 0 {
		return false
	}
	material, ok := s.vulkanMaterial([8]*Texture{texture})
	if !ok {
		return false
	}
	b.geometry.Crowd = true
	page, packed, ok := s.vulkanMapPackingFrame.IncludeStreamedCrowdMesh(&b.geometry, mesh.vulkan, 24<<20, 12<<20, s.LimitCrowdUploads)
	if !ok {
		return false
	}
	if page != b.page || len(b.draws) == s.vulkanFrame.Device().MapBatchLimit() {
		b.Draw(s)
	}
	b.page = page
	b.draws = append(b.draws, vulkan.MapBatchDraw{
		Range: packed, First: len(b.instances), Count: len(worlds), EquipmentCut: alphaRef == .5,
		Texture: vulkan.MapBatchTexture{Image: material.Textures[0], Repeat: material.Repeat[0], NearestMip: material.NearestMip[0]},
	})
	for _, world := range worlds {
		view := s.modelView(world)
		b.instances = append(b.instances, vulkan.MeshInstance{
			Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection),
		})
	}
	return true
}

func (b *EquipmentCrowd) Draw(s *Scene3D) {
	if gl.Active() {
		if len(b.coreRanges) > 0 {
			b.drawCore(s)
		}
		return
	}
	if len(b.draws) == 0 {
		return
	}
	style := vulkanSceneStyle{lit: true, cullBack: true}
	raster := s.vulkanDrawRaster(style)
	raster.EquipmentBatch = true
	uniforms := s.vulkanUniforms(Identity(), Identity(), Identity(), style, raster.DepthTest)
	s.vulkanFrame.AddMapBatch(b.page, b.draws, b.instances, uniforms, raster)
	drawCalls++
	clear(b.draws)
	b.draws, b.instances = b.draws[:0], b.instances[:0]
}

func (b *EquipmentCrowd) Delete() {
	if gl.Active() {
		b.coreBatch.Delete()
	}
	b.geometry.Close()
	*b = EquipmentCrowd{}
}

func (b *EquipmentCrowd) TrimVulkanGeometry() { b.geometry.Trim() }
