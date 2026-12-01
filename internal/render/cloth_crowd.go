package render

import (
	"unsafe"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

const maxClothPositions = 1 << 20
const clothTextureUnit = 17

type clothPlacement struct {
	World, View, Projection M4
	Offsets                 [4]int32
}

const clothPlacementTexels = int(unsafe.Sizeof(clothPlacement{})) / vertexTexelSize

type clothMaterial struct {
	mesh    *Mesh
	texture *Texture
}
type clothGroup struct {
	material   clothMaterial
	placements []clothPlacement
}
type clothSlot struct {
	start   int
	version uint64
}

// ClothCrowd owns GPU storage for opaque cloth instances. Pose vertices remain
// resident until the actor's mesh version changes. Each camera supplies its own
// placements, with the same mesh IDs and UVs as the serial path.
type ClothCrowd struct {
	slots          map[uint64]clothSlot
	positions      [][4]float32
	positionsDirty bool
	groups         []clothGroup
	materials      map[clothMaterial]int
	packed         []clothPlacement
	resetSlots     bool
	buffers        [2]uint32
	bytes          [2]int
	textures       [2]uint32
	atlases        [2]vertexTexels
	placements     int
	Uploaded       int
	UploadOps      int
}

func (b *ClothCrowd) Begin(actors int) {
	b.Uploaded, b.UploadOps = 0, 0
	if len(b.slots)+actors > 2048 || b.resetSlots {
		clear(b.slots)
		b.positions = b.positions[:0]
		b.resetSlots = false
	}
}

func (b *ClothCrowd) Queue(s *Scene3D, mesh *Mesh, texture *Texture, id, version uint64, vertices []Vertex, world M4) bool {
	if s.uClothBase < 0 {
		return false
	}
	if mesh.Count == 0 || len(vertices) == 0 {
		return true
	}
	positionLimit := maxClothPositions

	texels := coreTextureBufferTexels
	if coreVertexAtlas {
		texels = vertexTextureWidth * vertexTextureWidth
	}
	if b.placements >= texels/clothPlacementTexels {
		return false
	}
	positionLimit = min(positionLimit, texels)

	if b.slots == nil {
		b.slots = make(map[uint64]clothSlot)
		b.materials = make(map[clothMaterial]int)
	}
	slot, cached := b.slots[id]
	if !cached {
		if len(b.positions)+len(vertices) > positionLimit {
			b.resetSlots = true
			return false
		}
		slot.start = len(b.positions)
		b.positions = append(b.positions, make([][4]float32, len(vertices))...)
	}
	if !cached || slot.version != version {
		slot.version = version
		b.slots[id] = slot
		for i, v := range vertices {
			b.positions[slot.start+i] = [4]float32{v.Pos[0], v.Pos[1], v.Pos[2], 1}
		}
		b.positionsDirty = true
	}
	material := clothMaterial{mesh, texture}
	i, existed := b.materials[material]
	if !existed {
		i = len(b.materials)
		b.materials[material] = i
		if i == len(b.groups) {
			b.groups = append(b.groups, clothGroup{})
		}
		b.groups[i].material = material
	}
	view := s.modelView(world)
	b.placements++
	group := &b.groups[i]
	group.placements = append(group.placements, clothPlacement{
		World: world, View: view, Projection: view.Mul(s.depthProjection(s.Proj)), Offsets: [4]int32{int32(slot.start)},
	})
	return true
}

func (b *ClothCrowd) bufferData(i, size int, data unsafe.Pointer) {
	if b.buffers[i] == 0 {
		gl.CreateBuffers(1, &b.buffers[i])
	}
	gl.NamedBufferData(b.buffers[i], size, data, gl.STREAM_DRAW)
	removeGPUBytes(uint64(b.bytes[i]))
	addGPUBytes(uint64(size))
	b.bytes[i] = size
}

func (b *ClothCrowd) upload(i, size int, data unsafe.Pointer) {
	if coreVertexAtlas {
		gl.ActiveTexture(gl.TEXTURE0 + clothTextureUnit + uint32(i))
		b.atlases[i].upload(i == 1, size/vertexTexelSize, data)
	} else {
		b.bufferData(i, size, data)
	}
}

func (b *ClothCrowd) uploadPositions() {
	if !b.positionsDirty {
		return
	}
	size := len(b.positions) * vertexTexelSize
	b.upload(0, size, unsafe.Pointer(&b.positions[0]))
	b.Uploaded += size
	b.UploadOps++
	b.positionsDirty = false
}

func (b *ClothCrowd) Draw(s *Scene3D) {
	count := len(b.materials)
	if count == 0 {
		return
	}
	b.uploadPositions()
	b.packed = b.packed[:0]
	for _, group := range b.groups[:count] {
		b.packed = append(b.packed, group.placements...)
	}
	b.upload(1, len(b.packed)*int(unsafe.Sizeof(b.packed[0])), unsafe.Pointer(&b.packed[0]))
	if coreVertexAtlas {
		gl.BindTextureUnit(clothTextureUnit, b.atlases[0].id)
		gl.BindTextureUnit(clothTextureUnit+1, b.atlases[1].id)
	} else {
		bindBufferTexture(clothTextureUnit, gl.RGBA32F, b.buffers[0], &b.textures[0])
		bindBufferTexture(clothTextureUnit+1, gl.RGBA32I, b.buffers[1], &b.textures[1])
	}
	gl.Uniform1i(s.uMode, 0)
	gl.Uniform1i(s.uLit, 0)
	gl.Uniform1f(s.uRef, .5)
	gl.Uniform1i(s.uInstanced, 0)
	s.blend(false)
	first := 1
	for i := range count {
		group := &b.groups[i]
		mesh := group.material.mesh
		gl.Uniform1i(s.uClothBase, int32(first))
		bindDiffuse(group.material.texture)
		gl.BindVertexArray(mesh.vao)
		gl.DrawElementsInstanced(gl.TRIANGLES, mesh.Count, mesh.indexType, nil, int32(len(group.placements)))
		drawCalls++
		first += len(group.placements)
		group.placements = group.placements[:0]
		group.material = clothMaterial{}
	}
	gl.Uniform1i(s.uClothBase, 0)
	b.placements = 0
	clear(b.materials)
}

func (b *ClothCrowd) Delete() {
	for i, buffer := range b.buffers {
		if b.textures[i] != 0 {
			gl.DeleteTextures(1, &b.textures[i])
		}
		b.atlases[i].delete()
		if buffer != 0 {
			gl.DeleteBuffers(1, &b.buffers[i])
			removeGPUBytes(uint64(b.bytes[i]))
		}
	}
	*b = ClothCrowd{}
}
