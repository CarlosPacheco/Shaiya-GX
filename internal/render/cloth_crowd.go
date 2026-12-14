package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

const maxClothPositions = 1 << 20

type clothMaterial struct {
	mesh    *Mesh
	texture *Texture
}
type clothGroup struct {
	material         clothMaterial
	vulkanPlacements []vulkan.MeshInstance
}

// ClothCrowd groups opaque cloth by shared mesh and texture and streams the
// positions into the active frame.
type ClothCrowd struct {
	vulkanGeometry  vulkan.StreamedMapGeometry
	vulkanDraws     []vulkan.MapBatchDraw
	vulkanInstances []vulkan.MeshInstance
	groups          []clothGroup
	materials       map[clothMaterial]int
	Uploaded        int
	UploadOps       int
}

func (b *ClothCrowd) Begin(actors int) { b.Uploaded, b.UploadOps = 0, 0 }

func (b *ClothCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, id, version uint64, vertices []Vertex, world M4) bool {
	if s.UsesDX11() {
		return false // Direct3D 11 draws each cloak on its own.
	}
	return b.queueVulkan(s, mesh, texture, vertices, world)
}

func (b *ClothCrowd) group(material clothMaterial) *clothGroup {
	if b.materials == nil {
		b.materials = make(map[clothMaterial]int)
	}
	i, existed := b.materials[material]
	if !existed {
		i = len(b.materials)
		b.materials[material] = i
		if i == len(b.groups) {
			b.groups = append(b.groups, clothGroup{})
		}
		b.groups[i].material = material
	}
	return &b.groups[i]
}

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

func (b *ClothCrowd) Pending() bool { return len(b.materials) != 0 }

func (b *ClothCrowd) Draw(s *Scene3D) {
	if len(b.materials) != 0 {
		b.drawVulkan(s)
	}
}

func (b *ClothCrowd) Delete() {
	b.vulkanGeometry.Close()
	*b = ClothCrowd{}
}

func (b *ClothCrowd) TrimVulkanGeometry() { b.vulkanGeometry.Trim() }
