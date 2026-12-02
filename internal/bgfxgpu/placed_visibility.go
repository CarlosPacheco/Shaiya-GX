//go:build gx_bgfx && cgo && (windows || darwin || (linux && !x11 && !wayland))

package bgfxgpu

import (
	"cmp"
	"slices"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type placedBounds struct{ lo, hi render.V3 }

func (b *placedBounds) include(other placedBounds) {
	for axis := range b.lo {
		b.lo[axis] = min(b.lo[axis], other.lo[axis])
		b.hi[axis] = max(b.hi[axis], other.hi[axis])
	}
}

func (b placedBounds) visible(frustum render.Frustum, aboveWater bool) bool {
	return (!aboveWater || b.hi[1] >= 0) && frustum.BoxVisible(b.lo, b.hi)
}

type placedBoundEntry struct {
	index  int
	bounds placedBounds
}

type placedVisibilityNode struct {
	bounds     placedBounds
	start, end int
	right      int // zero for a leaf; otherwise the left child immediately follows this node
}

// placedVisibility indexes static placements in world space. Returned indices
// follow authored draw order and are reused for an unchanged frustum.
type placedVisibility struct {
	entries   []placedBoundEntry
	nodes     []placedVisibilityNode
	unbounded []int
	cache     [2]placedVisibilityCache
}

type placedVisibilityCache struct {
	frustum render.Frustum
	hits    []int
	valid   bool
}

func (v *placedVisibility) build(count int, bounds func(int) (placedBounds, bool)) {
	*v = placedVisibility{}
	for i := range count {
		box, known := bounds(i)
		if !known {
			v.unbounded = append(v.unbounded, i)
			continue
		}
		v.entries = append(v.entries, placedBoundEntry{i, box})
	}
	if len(v.entries) != 0 {
		v.split(0, len(v.entries))
	}
}

func (v *placedVisibility) split(start, end int) {
	bounds := v.entries[start].bounds
	for _, e := range v.entries[start+1 : end] {
		bounds.include(e.bounds)
	}
	index := len(v.nodes)
	v.nodes = append(v.nodes, placedVisibilityNode{bounds: bounds, start: start, end: end})
	if end-start <= 16 {
		return
	}
	span := bounds.hi.Sub(bounds.lo)
	axis := 0
	for i := 1; i < 3; i++ {
		if span[i] > span[axis] {
			axis = i
		}
	}
	slices.SortFunc(v.entries[start:end], func(a, b placedBoundEntry) int {
		return cmp.Compare(a.bounds.lo[axis]+a.bounds.hi[axis], b.bounds.lo[axis]+b.bounds.hi[axis])
	})
	middle := start + (end-start)/2
	v.split(start, middle)
	v.nodes[index].right = len(v.nodes)
	v.split(middle, end)
}

func (v *placedVisibility) visible(frustum render.Frustum, aboveWater bool) []int {
	cache := &v.cache[0]
	if aboveWater {
		cache = &v.cache[1]
	}
	if cache.valid && cache.frustum == frustum {
		return cache.hits
	}
	cache.hits = append(cache.hits[:0], v.unbounded...)
	if len(v.nodes) > 0 {
		v.visit(0, frustum, aboveWater, &cache.hits)
	}
	slices.Sort(cache.hits)
	cache.frustum, cache.valid = frustum, true
	return cache.hits
}

func (v *placedVisibility) visit(index int, frustum render.Frustum, aboveWater bool, hits *[]int) {
	node := &v.nodes[index]
	if !node.bounds.visible(frustum, aboveWater) {
		return
	}
	if node.right != 0 {
		v.visit(index+1, frustum, aboveWater, hits)
		v.visit(node.right, frustum, aboveWater, hits)
		return
	}
	for _, e := range v.entries[node.start:node.end] {
		if e.bounds.visible(frustum, aboveWater) {
			*hits = append(*hits, e.index)
		}
	}
}
