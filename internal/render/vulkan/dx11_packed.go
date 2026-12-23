package vulkan

import "unsafe"

// Direct3D 11 has no multi-draw. Instead, the frame writes one index stream
// whose values name a placement record and a vertex of its mesh, and the vertex
// shader reads both from raw buffers. One draw then covers many meshes.

const (
	packedTextures    = 10 // t11 holds the sun depth
	packedMeshLimit   = 1 << 16
	packedRecordLimit = 1 << 16
	packedStoreLimit  = 48 << 20
)

// PackedStore keeps one copy of each mesh a map batch has drawn.
type PackedStore struct {
	vertices []byte
	base     map[*Mesh]uint32
	version  int
	dx       any
}

// Close releases the GPU copy.
func (s *PackedStore) Close() {
	if c, ok := s.dx.(interface{ close() }); ok {
		c.close()
	}
	*s = PackedStore{}
}

// PackedDraw places one mesh of a packed map batch.
type PackedDraw struct {
	Mesh      *Mesh
	Texture   MapBatchTexture
	Alpha     float32
	Lit, Cull bool
	World     [16]float32
}

// packedRecord matches the layout packed_map.vert reads.
type packedRecord struct {
	world      [16]float32
	base, slot uint32
	alpha      float32
	lit        uint32
}

type packedRun struct {
	store    *PackedStore
	textures [packedTextures]MapBatchTexture
	count    int
}

// Packable reports whether AddPacked can take the mesh.
func (m *Mesh) Packable() bool {
	return m != nil && !m.skinned && m.cpuIndices != nil && len(m.vertexData) <= packedMeshLimit*meshStride
}

// AddPacked records the draws in order and returns how many GPU draws they take.
func (f *Frame) AddPacked(store *PackedStore, draws []PackedDraw, uniforms SceneUniforms, raster MeshRaster) int {
	if f.err != nil || len(draws) == 0 {
		return 0
	}
	if len(f.packedRecords) == 0 && len(store.vertices) > packedStoreLimit {
		store.vertices, store.base = store.vertices[:0], nil
	}
	if store.base == nil {
		store.base = map[*Mesh]uint32{}
	}
	added := 0
	run := &packedRun{store: store}
	var cull bool
	var first int
	flush := func() {
		count := len(f.packedIndices) - first
		if count == 0 {
			return
		}
		state := raster
		state.CullBack, state.Clockwise = cull, cull
		f.meshes = append(f.meshes, sceneDraw{uniforms: uniforms, raster: state, first: uint32(first), count: uint32(count), packed: run})
		added++
		run, first = &packedRun{store: store}, len(f.packedIndices)
	}
	first = len(f.packedIndices)
	for i := range draws {
		d := &draws[i]
		if len(f.packedRecords) == packedRecordLimit {
			break
		}
		if d.Cull != cull {
			flush()
			cull = d.Cull
		}
		slot := -1
		for j := range run.count {
			if run.textures[j] == d.Texture {
				slot = j
				break
			}
		}
		if slot < 0 {
			if run.count == packedTextures {
				flush()
			}
			if !f.retainMapTexture(d.Texture) {
				return added
			}
			slot = run.count
			run.textures[slot] = d.Texture
			run.count++
		}
		base, ok := store.base[d.Mesh]
		if !ok {
			base = uint32(len(store.vertices) / meshStride)
			store.vertices = append(store.vertices, d.Mesh.vertexData...)
			store.base[d.Mesh] = base
			store.version++
		}
		record := uint32(len(f.packedRecords)) << 16
		lit := uint32(0)
		if d.Lit {
			lit = 1
		}
		f.packedRecords = append(f.packedRecords, packedRecord{d.World, base, uint32(slot), d.Alpha, lit})
		for _, index := range d.Mesh.cpuIndices {
			f.packedIndices = append(f.packedIndices, record|index)
		}
	}
	flush()
	return added
}

func (f *Frame) packedRecordBytes() []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(&f.packedRecords[0])), len(f.packedRecords)*int(unsafe.Sizeof(packedRecord{})))
}

// composeRanges gathers several ranges of one mesh into a single draw.
func (f *Frame) composeRanges(mesh *Mesh, uniforms SceneUniforms, material MeshMaterial, raster MeshRaster, ranges []MeshRange) bool {
	total := uint32(len(mesh.cpuIndices))
	for _, r := range ranges {
		if r.Count == 0 || r.First > total || r.Count > total-r.First {
			return false
		}
	}
	before := len(f.meshes)
	f.AddMeshRange(mesh, uniforms, material, raster, ranges[0].First, ranges[0].Count)
	if f.err != nil || len(f.meshes) == before {
		return false
	}
	draw := &f.meshes[len(f.meshes)-1]
	first := len(f.packedIndices)
	for _, r := range ranges {
		f.packedIndices = append(f.packedIndices, mesh.cpuIndices[r.First:r.First+r.Count]...)
	}
	draw.composed = true
	draw.first, draw.count = uint32(first), uint32(len(f.packedIndices)-first)
	return true
}
