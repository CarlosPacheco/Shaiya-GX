package render

import (
	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
	"github.com/Spelunkern/Shaiya-GX/internal/render/vulkan"
)

type clothMaterial struct {
	mesh    *Mesh
	texture *Texture
}
type clothGroup struct {
	material         clothMaterial
	vulkanPlacements []vulkan.MeshInstance

	// OpenGL 3.3 state.
	placements []clothPlacement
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

	// OpenGL 3.3 state.
	slots              map[uint64]clothSlot
	positions          [][4]float32
	atlases            [2]vertexTexels
	dirty              []clothSpan
	packed             []clothPlacement
	scatter            [][4]uint32
	scatterProgram     uint32
	scatterUnavailable bool
	resetSlots         bool
	buffers            [2]uint32
	bytes              [2]int
}

func (b *ClothCrowd) Begin(actors int) {
	b.Uploaded, b.UploadOps = 0, 0
	// The GL renderer keeps one position slot per cape across frames.
	if len(b.slots)+actors > 2048 || b.resetSlots {
		clear(b.slots)
		b.positions = b.positions[:0]
		b.resetSlots = false
	}
}

func (b *ClothCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, id, version uint64, vertices []Vertex, world M4) bool {
	if gl.Active() {
		return b.QueueGL(s, mesh, texture, id, version, vertices, world)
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

func (b *ClothCrowd) Pending() bool { return len(b.materials) != 0 }

func (b *ClothCrowd) Draw(s *Scene3D) {
	if gl.Active() {
		b.DrawGL(s)
		return
	}
	if len(b.materials) != 0 {
		b.drawVulkan(s)
	}
}

func (b *ClothCrowd) Delete() {
	if gl.Active() {
		b.DeleteGL()
		return
	}
	b.vulkanGeometry.Close()
	*b = ClothCrowd{}
}
