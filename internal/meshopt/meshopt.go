// Package meshopt wraps the mesh simplifier of meshoptimizer v0.22
// (https://github.com/zeux/meshoptimizer, MIT, see LICENSE.md). Only the
// simplifier, index generator and allocator sources are vendored.
package meshopt

/*
#cgo CXXFLAGS: -O2 -std=c++11 -fno-exceptions -fno-rtti
#include "meshoptimizer.h"
*/
import "C"

import "unsafe"

// VertexFloats is the vertex layout this package works with: position (3),
// normal (3) and texture coordinates (2).
const VertexFloats = 8

const vertexBytes = VertexFloats * 4

// Attribute weights against position error: normals keep shading, UVs keep
// texture seams from sliding.
var attributeWeights = [5]float32{.5, .5, .5, 1, 1}

// Simplify reduces an indexed triangle list toward targetRatio of its
// triangles while the deviation stays within maxError (relative to the mesh
// extent). Exact duplicate vertices are welded first, so split vertices of
// SMOD faces can collapse; UV seams remain seams. It returns compacted
// vertices and indices, and the reached error in mesh units. ok is false when
// the mesh could not be reduced.
//
// sloppy selects meshopt_simplifySloppy: it ignores topology and seams and
// always reaches the target, at the cost of visible deformation.
func Simplify(vertices []float32, indices []uint32, targetRatio, maxError float32, sloppy bool) (outVertices []float32, outIndices []uint32, worldError float32, ok bool) {
	count := len(vertices) / VertexFloats
	if count == 0 || len(indices) < 3 || len(indices)%3 != 0 {
		return nil, nil, 0, false
	}
	for _, i := range indices {
		if int(i) >= count {
			return nil, nil, 0, false
		}
	}
	remap := make([]uint32, count)
	unique := int(C.meshopt_generateVertexRemap((*C.uint)(unsafe.Pointer(&remap[0])), (*C.uint)(unsafe.Pointer(&indices[0])), C.size_t(len(indices)),
		unsafe.Pointer(&vertices[0]), C.size_t(count), C.size_t(vertexBytes)))
	welded := make([]float32, unique*VertexFloats)
	for i := range count {
		if remap[i] == ^uint32(0) { // not referenced by any triangle
			continue
		}
		copy(welded[int(remap[i])*VertexFloats:], vertices[i*VertexFloats:(i+1)*VertexFloats])
	}
	source := make([]uint32, len(indices))
	for i, v := range indices {
		source[i] = remap[v]
	}
	target := max(3, int(float32(len(source))*targetRatio)/3*3)
	destination := make([]uint32, len(source))
	var reached C.float
	var n int
	if sloppy {
		n = int(C.meshopt_simplifySloppy((*C.uint)(unsafe.Pointer(&destination[0])), (*C.uint)(unsafe.Pointer(&source[0])), C.size_t(len(source)),
			(*C.float)(unsafe.Pointer(&welded[0])), C.size_t(unique), C.size_t(vertexBytes), C.size_t(target), C.float(maxError), &reached))
	} else {
		n = int(C.meshopt_simplifyWithAttributes((*C.uint)(unsafe.Pointer(&destination[0])), (*C.uint)(unsafe.Pointer(&source[0])), C.size_t(len(source)),
			(*C.float)(unsafe.Pointer(&welded[0])), C.size_t(unique), C.size_t(vertexBytes),
			(*C.float)(unsafe.Pointer(&welded[3])), C.size_t(vertexBytes), (*C.float)(unsafe.Pointer(&attributeWeights[0])), C.size_t(len(attributeWeights)),
			nil, C.size_t(target), C.float(maxError), 0, &reached))
	}
	if n == 0 || n >= len(indices) {
		return nil, nil, 0, false
	}
	scale := float32(C.meshopt_simplifyScale((*C.float)(unsafe.Pointer(&welded[0])), C.size_t(unique), C.size_t(vertexBytes)))
	// Compact to the vertices the reduced triangles still use.
	used := make([]int32, unique)
	for i := range used {
		used[i] = -1
	}
	outIndices = make([]uint32, n)
	for i, v := range destination[:n] {
		if used[v] < 0 {
			used[v] = int32(len(outVertices) / VertexFloats)
			outVertices = append(outVertices, welded[int(v)*VertexFloats:(int(v)+1)*VertexFloats]...)
		}
		outIndices[i] = uint32(used[v])
	}
	return outVertices, outIndices, float32(reached) * scale, true
}
