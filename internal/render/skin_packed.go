package render

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render/gl"
)

// The shared scene fragment shader reserves eight of the sixteen required
// fragment samplers for its other drawing modes.
type packedMeshBuffer struct {
	id             uint32
	used, capacity int
}

func (b *packedMeshBuffer) copy(source uint32, offset, size, limit int) {
	if need := offset + size; need > b.capacity {
		capacity := min(limit, max(need, 2*b.capacity, 256<<10))
		var buffer uint32
		gl.CreateBuffers(1, &buffer)
		gl.NamedBufferData(buffer, capacity, nil, gl.STATIC_DRAW)
		if b.id != 0 {
			copyMapBuffer(b.id, buffer, 0, 0, b.used)
			gl.DeleteBuffers(1, &b.id)
		}
		removeGPUBytes(uint64(b.capacity))
		addGPUBytes(uint64(capacity))
		b.id, b.capacity = buffer, capacity
	}
	copyMapBuffer(source, b.id, 0, offset, size)
	b.used = offset + size
}

func (b *packedMeshBuffer) delete() {
	if b.id != 0 {
		gl.DeleteBuffers(1, &b.id)
		removeGPUBytes(uint64(b.capacity))
		*b = packedMeshBuffer{}
	}
}

// DrawPackedCrowd batches compatible skinned parts using shared geometry and
// independent poses.
func (k *Skinner) DrawPackedCrowd(s *Scene3D, batch *SkinCrowd, groups []SkinGroup, instances []SkinInstance, palettes *CrowdPalettes, ambient float32) (bool, int) {
	return batch.draw(k, s, groups, instances, palettes, ambient)
}

// skinGroupOrder returns the groups' draw order, stably sorted by index type,
// face culling and texture. The batch lists groups in actor order, so helmets
// and cloaks (two-sided) interleave with ordinary parts; unsorted, every switch
// split the multi-draw into a new run with a GL_CULL_FACE toggle, hundreds per
// crowded frame (very costly on AMD drivers). Opaque and alpha-tested groups
// are depth resolved, so their order does not change the image.
func skinGroupOrder(order []int, groups []SkinGroup) []int {
	order = order[:0]
	for i := range groups {
		order = append(order, i)
	}
	key := func(g *SkinGroup) (uint32, bool, uint32) {
		return g.Mesh.indexType, g.TwoSided, diffuseTexture(g.Texture).ID
	}
	slices.SortStableFunc(order, func(a, b int) int {
		ia, ta, xa := key(&groups[a])
		ib, tb, xb := key(&groups[b])
		if ia != ib {
			return cmp.Compare(ia, ib)
		}
		if ta != tb {
			if !ta {
				return -1
			}
			return 1
		}
		return cmp.Compare(xa, xb)
	})
	return order
}
