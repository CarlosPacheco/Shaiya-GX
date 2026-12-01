package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/world"
	"github.com/Spelunkern/Shaiya-GX/internal/meshopt"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type staticLODCPU struct {
	vertices []render.Vertex
	indices  []uint32
	error    float32
}
type staticMeshLOD struct {
	mesh  *render.Mesh
	error float32
}

// Static LOD targets: share of the original triangles and the largest
// deviation allowed, relative to the mesh extent. LOD 1 serves Details
// Medium, LOD 2 Details Low.
var staticLODTargets = [2]struct {
	ratio, maxError float32
	sloppy          bool
}{{.5, .05, false}, {.2, .2, true}}

// simplifyStatic reduces one SMOD mesh with meshoptimizer's quadric
// simplifier (welding split vertices, keeping UV seams). Meshes it cannot
// reduce by at least 10% get no LOD.
func simplifyStatic(mesh world.SMODMesh, ratio, maxError float32, sloppy bool) staticLODCPU {
	if len(mesh.Faces) < 64 || len(mesh.Vertices) == 0 {
		return staticLODCPU{}
	}
	vertices := make([]float32, 0, len(mesh.Vertices)*meshopt.VertexFloats)
	for _, v := range mesh.Vertices {
		vertices = append(vertices, v.Pos[0], v.Pos[1], v.Pos[2], v.Normal[0], v.Normal[1], v.Normal[2], v.UV[0], v.UV[1])
	}
	indices := make([]uint32, 0, len(mesh.Faces)*3)
	for _, f := range mesh.Faces {
		indices = append(indices, uint32(f[0]), uint32(f[1]), uint32(f[2]))
	}
	outVertices, outIndices, deviation, ok := meshopt.Simplify(vertices, indices, ratio, maxError, sloppy)
	if !ok || len(outIndices)*100 > len(indices)*90 {
		return staticLODCPU{}
	}
	result := staticLODCPU{indices: outIndices, error: deviation}
	for i := 0; i < len(outVertices); i += meshopt.VertexFloats {
		v := outVertices[i : i+meshopt.VertexFloats]
		result.vertices = append(result.vertices, render.Vertex{Pos: render.V3{v[0], v[1], v[2]}, Normal: render.V3{v[3], v[4], v[5]}, UV: [2]float32{v[6], v[7]}})
	}
	return result
}
func buildStaticLODs(sm *world.SMOD) [][]staticLODCPU {
	result := make([][]staticLODCPU, len(sm.Meshes))
	for i, m := range sm.Meshes {
		result[i] = make([]staticLODCPU, len(staticLODTargets))
		for level, t := range staticLODTargets {
			result[i][level] = simplifyStatic(m, t.ratio, t.maxError, t.sloppy)
		}
	}
	return result
}
func (m *Model) delete() {
	for _, p := range m.Parts {
		p.Mesh.Delete()
		for _, lod := range p.lods {
			if lod.mesh != nil {
				lod.mesh.Delete()
			}
		}
	}
}
func (p *Part) meshAtLOD(level int) *render.Mesh {
	if level > 0 && level <= len(p.lods) && p.lods[level-1].mesh != nil {
		return p.lods[level-1].mesh
	}
	return p.Mesh
}

func projectedLODError(error float32, center render.V3, radius float32, s *render.Scene3D) float32 {
	v := s.View
	z := center[0]*v[2] + center[1]*v[6] + center[2]*v[10] + v[14] - radius
	if z <= error || s.ViewportW <= 0 || s.ViewportH <= 0 {
		return float32(math.Inf(1))
	}
	x := center[0]*v[0] + center[1]*v[4] + center[2]*v[8] + v[12]
	y := center[0]*v[1] + center[1]*v[5] + center[2]*v[9] + v[13]
	fx := float32(math.Abs(float64(s.Proj[0]))) * float32(s.ViewportW) * .5 * (1 + (float32(math.Abs(float64(x)))+radius)/z)
	fy := float32(math.Abs(float64(s.Proj[5]))) * float32(s.ViewportH) * .5 * (1 + (float32(math.Abs(float64(y)))+radius)/z)
	return error / (z - error) * max(fx, fy)
}

// chooseLOD keeps the default quality's sub-pixel selection. The reduced
// Details positions force LOD 1 (medium) or LOD 2 (low) on every static
// object at any distance, shadows included, falling back to the nearest
// available finer level.
func (e *fieldDrawEntry) chooseLOD(s *render.Scene3D, center render.V3, radius float32) int {
	if !s.StaticObjectLOD || e.object.rotor != nil {
		return 0
	}
	m := e.batch.model
	if s.GeometryReduction > 0 {
		for level := min(s.GeometryReduction, 2); level > 0; level-- {
			if m.lodAvailable[level-1] {
				return level
			}
		}
		return 0
	}
	if s.Shadow {
		return 0
	}
	for level := 2; level > 0; level-- {
		if !m.lodAvailable[level-1] {
			continue
		}
		limit := float32(.35)
		if e.object.drawLOD == level {
			limit = .45
		} // hysteresis at subpixel error
		if projectedLODError(m.lodErrors[level-1]*e.object.scale, center, radius, s) <= limit {
			return level
		}
	}
	return 0
}
