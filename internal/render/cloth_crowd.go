package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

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

func (b *ClothCrowd) Begin(actors int) {
	b.Uploaded, b.UploadOps = 0, 0
}

func (b *ClothCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, id, version uint64, vertices []Vertex, world M4) bool {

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
