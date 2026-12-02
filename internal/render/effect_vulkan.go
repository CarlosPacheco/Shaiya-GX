package render

import "github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"

type vulkanEffectBatch struct {
	geometry  vulkan.MapGeometry
	draws     []vulkan.MapBatchDraw
	instances []vulkan.MeshInstance
	raster    vulkan.MeshRaster
	mesh      *vulkan.Mesh
}

func (s *Scene3D) queueVulkanPackedEffect(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, src, dst uint32, repeat bool) bool {
	if !s.effectPass.active {
		return false
	}
	if !mesh.immutable || texture.vulkan == nil {
		s.flushVulkanEffects()
		return false
	}
	batch := &s.vulkanEffects
	const vertexLimit, indexLimit = 24 << 20, 12 << 20
	geometry, ok := batch.geometry.Include(mesh.vulkan, vertexLimit, indexLimit)
	if !ok {
		s.flushVulkanEffects()
		return false
	}
	style := vulkanEffectStyle(texture, [4]float32{}, src, dst)
	raster := s.vulkanDrawRaster(style)
	raster.InstanceColor = true
	if raster != batch.raster || len(batch.draws) == s.vulkanFrame.Device().MapBatchLimit() {
		s.flushVulkanEffects()
	}
	batch.raster, batch.mesh = raster, mesh.vulkan
	batch.draws = append(batch.draws, vulkan.MapBatchDraw{
		Range: geometry, First: len(batch.instances), Count: len(worlds),
		Texture: vulkan.MapBatchTexture{Image: texture.vulkan, Repeat: repeat, NearestMip: texture.vulkanWorld},
	})
	for i, world := range worlds {
		view := s.modelView(world)
		batch.instances = append(batch.instances, vulkan.MeshInstance{
			Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection), Color: colors[i],
		})
	}
	return true
}

func (s *Scene3D) flushVulkanEffects() {
	batch := &s.vulkanEffects
	if len(batch.draws) == 0 {
		return
	}
	style := vulkanSceneStyle{mode: 3}
	uniforms := s.vulkanUniforms(Identity(), M4{}, M4{}, style, batch.raster.DepthTest)
	if len(batch.draws) == 1 {
		texture := batch.draws[0].Texture
		material := vulkan.MeshMaterial{
			Textures: [8]*vulkan.SpriteTexture{texture.Image},
			Repeat:   [8]bool{texture.Repeat}, NearestMip: [8]bool{texture.NearestMip},
		}
		s.vulkanFrame.AddMeshInstances(batch.mesh, uniforms, material, batch.raster, batch.instances)
	} else {
		s.vulkanFrame.AddMapBatch(&batch.geometry, batch.draws, batch.instances, uniforms, batch.raster)
	}
	drawCalls++
	clear(batch.draws)
	batch.mesh = nil
	batch.draws, batch.instances = batch.draws[:0], batch.instances[:0]
}

func (s *Scene3D) drawVulkanEffectKeys(mesh *Mesh, texture *Texture, worlds []M4, colors [][4]float32, poses []EffectPose, src, dst uint32) {
	s.flushVulkanEffects()
	style := vulkanEffectStyle(texture, [4]float32{}, src, dst)
	material, ok := s.vulkanMaterial(style.textures)
	if !ok {
		return
	}
	material.Repeat[0] = true
	raster := s.vulkanDrawRaster(style)
	raster.InstanceColor, raster.EffectKeyframes = true, true
	uniforms := s.vulkanUniforms(M4{}, M4{}, M4{}, style, raster.DepthTest)
	s.vulkanInstanceTransforms = s.vulkanInstanceTransforms[:0]
	for i, world := range worlds {
		view := s.modelView(world)
		s.vulkanInstanceTransforms = append(s.vulkanInstanceTransforms, vulkan.MeshInstance{
			Model: world, ModelView: view, ModelViewProjection: view.Mul(s.projection),
			Color: colors[i], EffectPose: poses[i],
		})
	}
	s.vulkanFrame.AddMeshInstances(mesh.vulkan, uniforms, material, raster, s.vulkanInstanceTransforms)
	drawCalls++
}
