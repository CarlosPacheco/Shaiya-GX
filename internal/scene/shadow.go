package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type characterShadowFit struct {
	view, projection render.M4
	origin           render.V3
	x0, z0, x1, z1   float32
	valid            bool
}

// fitCoarseShadow projects the eight corners of the world bounds.
func (c *Character) fitCoarseShadow() characterShadowFit {
	if c == nil || c.clip == nil {
		return characterShadowFit{}
	}
	blo, bhi, valid := c.WorldBounds()
	if !valid {
		return c.fitShadow()
	}
	origin := render.V3{c.World[12], c.World[13], c.World[14]}
	view := render.LookAtLH(origin.Add(render.V3{0, 50, 20}), origin, render.V3{0, 1, 0})
	lo, hi := render.V3{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32}, render.V3{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32}
	x0, z0, x1, z1 := float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(-math.MaxFloat32)
	for corner := range 8 {
		point := blo
		for axis := range 3 {
			if corner&(1<<axis) != 0 {
				point[axis] = bhi[axis]
			}
		}
		p := transformPoint(point, view)
		for axis := range 3 {
			lo[axis] = min(lo[axis], p[axis])
			hi[axis] = max(hi[axis], p[axis])
		}
		z := point[2] - (point[1]-origin[1])*.4
		x0, x1 = min(x0, point[0]), max(x1, point[0])
		z0, z1 = min(z0, z), max(z1, z)
	}
	pad := max(.5, (hi[0]-lo[0])*.25, (hi[1]-lo[1])*.25)
	projection := orthoBounds(lo[0]-pad, hi[0]+pad, lo[1]-pad, hi[1]+pad, max(.1, lo[2]-10), hi[2]+10)
	return characterShadowFit{view: view, projection: projection, origin: origin, x0: x0 - pad, z0: z0 - pad, x1: x1 + pad, z1: z1 + pad, valid: true}
}

// fitShadow is camera-independent; reflection and main passes use the same
// actor pose and world matrix. Preserve the exact per-vertex fit across them.
func (c *Character) fitShadow() characterShadowFit {
	if c == nil || c.clip == nil {
		return characterShadowFit{}
	}
	if c.shadowFitReady && c.shadowFitClip == c.clip && c.shadowFitTime == c.Time && c.shadowFitWorld == c.World {
		return c.shadowFit
	}
	c.preparePose()
	c.shadowFitClip, c.shadowFitTime, c.shadowFitWorld = c.clip, c.Time, c.World
	c.shadowFitReady = true
	c.shadowFit = characterShadowFit{}
	fit := newShadowFit(render.V3{c.World[12], c.World[13], c.World[14]})
	for _, part := range c.parts {
		if cap(c.shadowScratch) < len(part.pose) {
			c.shadowScratch = make([]render.M4, len(part.pose))
		}
		matrices := c.shadowScratch[:len(part.pose)]
		for i, pose := range part.pose {
			matrices[i] = pose.Mul(c.World)
		}
		for _, v := range part.vertices {
			var point render.V3
			valid := true
			bones, weights := v.Influences()
			for i, weight := range weights {
				if weight == 0 {
					continue
				}
				bone := bones[i]
				if bone < 0 || bone >= len(part.pose) {
					valid = false
					break
				}
				m := matrices[bone]
				point = point.Add(transformPoint(v.Pos, m).Scale(weight))
			}
			if !valid {
				continue
			}
			fit.add(point)
		}
	}
	c.shadowFit = fit.finish()
	return c.shadowFit
}

type shadowBounds struct {
	origin         render.V3
	view           render.M4
	lo, hi         render.V3
	x0, z0, x1, z1 float32
	count          int
}

func newShadowFit(origin render.V3) shadowBounds {
	return shadowBounds{
		origin: origin,
		view:   render.LookAtLH(origin.Add(render.V3{0, 50, 20}), origin, render.V3{0, 1, 0}),
		lo:     render.V3{math.MaxFloat32, math.MaxFloat32, math.MaxFloat32},
		hi:     render.V3{-math.MaxFloat32, -math.MaxFloat32, -math.MaxFloat32},
		x0:     math.MaxFloat32, z0: math.MaxFloat32, x1: -math.MaxFloat32, z1: -math.MaxFloat32,
	}
}

func (b *shadowBounds) add(point render.V3) {
	p := transformPoint(point, b.view)
	for axis := range 3 {
		b.lo[axis] = min(b.lo[axis], p[axis])
		b.hi[axis] = max(b.hi[axis], p[axis])
	}
	z := point[2] - (point[1]-b.origin[1])*.4
	b.x0, b.x1 = min(b.x0, point[0]), max(b.x1, point[0])
	b.z0, b.z1 = min(b.z0, z), max(b.z1, z)
	b.count++
}

func (b *shadowBounds) finish() characterShadowFit {
	if b.count == 0 {
		return characterShadowFit{}
	}
	// Border also covers attached weapons outside the body skin bounds.
	pad := max(.5, (b.hi[0]-b.lo[0])*.25, (b.hi[1]-b.lo[1])*.25)
	projection := orthoBounds(b.lo[0]-pad, b.hi[0]+pad, b.lo[1]-pad, b.hi[1]+pad, max(.1, b.lo[2]-10), b.hi[2]+10)
	return characterShadowFit{view: b.view, projection: projection, origin: b.origin,
		x0: b.x0 - pad, z0: b.z0 - pad, x1: b.x1 + pad, z1: b.z1 + pad, valid: true}
}

// PortableShadow fits a shadow from already skinned body parts and returns the
// same receiver geometry used by the canonical renderer.
func (c *Character) PortableShadow(w *World, matrix render.M4, parts [][]render.Vertex) (view, projection render.M4, vertices []render.Vertex, indices []uint32) {
	bounds := newShadowFit(render.V3{matrix[12], matrix[13], matrix[14]})
	for _, part := range parts {
		for _, vertex := range part {
			bounds.add(transformPoint(vertex.Pos, matrix))
		}
	}
	fit := bounds.finish()
	if fit.valid {
		if w.HasShadowReceivers() {
			vertices, indices = c.shadowReceiver(w, fit)
		} else {
			vertices, indices = shadowQuad(fit.origin)
		}
	}
	return fit.view, fit.projection, vertices, indices
}

// DrawShadow follows the native eye offset (0,50,20), fits the posed silhouette,
// then projects it onto nearby terrain or dungeon geometry.
func (c *Character) DrawShadow(target *render.ShadowMap, k *render.Skinner, s *render.Scene3D, w *World) {
	if c == nil || c.Hidden || w == nil || !w.HasShadowReceivers() {
		return
	}
	fit := c.fitShadow()
	if !fit.valid {
		return
	}
	c.projectShadow(target, k, s, w, fit, nil, nil)
}

// DrawShadowOnQuad projects the silhouette onto a flat 6x6 square at the
// actor's feet, like the creation scene (0x464650), whose floor has no
// shadow receivers.
func (c *Character) DrawShadowOnQuad(target *render.ShadowMap, k *render.Skinner, s *render.Scene3D) {
	if c == nil || c.Hidden {
		return
	}
	fit := c.fitShadow()
	if !fit.valid {
		return
	}
	capture := *s
	capture.View, capture.Proj, capture.Shadow = fit.view, fit.projection, true
	capture.ClipPlane = [4]float32{}
	capture.FogStart, capture.FogEnd = 0, 0
	target.CaptureScene(&capture, func() { capture.Begin(); c.Draw(k, &capture) })
	s.Begin()
	quad, indices := shadowQuad(fit.origin)
	target.Project(s, fit.view.Mul(fit.projection), quad, indices, .45)
	s.Begin()
}

func shadowQuad(o render.V3) ([]render.Vertex, []uint32) {
	up := render.V3{0, 1, 0}
	return []render.Vertex{
		{Pos: render.V3{o[0] - 3, o[1], o[2] - 3}, Normal: up},
		{Pos: render.V3{o[0] + 3, o[1], o[2] - 3}, Normal: up},
		{Pos: render.V3{o[0] + 3, o[1], o[2] + 3}, Normal: up},
		{Pos: render.V3{o[0] - 3, o[1], o[2] + 3}, Normal: up},
	}, []uint32{0, 1, 2, 0, 2, 3}
}

// DrawActorShadows draws other actors' silhouettes. Each is fitted from its
// per-bone world bounds (conservative, much cheaper than every skinned vertex),
// all are captured into atlas tiles 1.. in one batch, then projected.
func DrawActorShadows(chars []*Character, target *render.ShadowMap, k *render.Skinner, s *render.Scene3D, w *World) {
	if w == nil || !w.HasShadowReceivers() || len(chars) == 0 {
		return
	}
	type pending struct {
		c   *Character
		fit characterShadowFit
	}
	var queued [render.ShadowTiles - 1]pending
	n := 0
	for _, c := range chars {
		if n == len(queued) {
			break
		}
		if c == nil || c.Hidden {
			continue
		}
		if fit := c.fitCoarseShadow(); fit.valid {
			queued[n] = pending{c, fit}
			n++
		}
	}
	if n == 0 {
		return
	}
	var scratch shadowSkinScratch
	for i, q := range queued[:n] {
		tile := target.Tile(s, i)
		if tile == nil {
			continue
		}
		if !w.HasTerrain() && q.c.shadowSeen == nil {
			q.c.shadowSeen = make(map[int]bool)
		}
		q.c.projectShadow(tile, k, s, w, q.fit, target, &scratch)
	}
}

func (c *Character) projectShadow(target *render.ShadowMap, k *render.Skinner, s *render.Scene3D, w *World, fit characterShadowFit, batch *render.ShadowMap, scratch *shadowSkinScratch) {
	capture := *s
	capture.View, capture.Proj, capture.Shadow = fit.view, fit.projection, true
	capture.ClipPlane = [4]float32{}
	capture.FogStart, capture.FogEnd = 0, 0
	target.CaptureScene(&capture, func() {
		capture.Begin()
		c.drawWithShadowSkin(k, &capture, batch, scratch)
	})
	s.Begin()
	vertices, indices := c.shadowReceiver(w, fit)
	projector := fit.view.Mul(fit.projection)
	if len(indices) != 0 {
		target.Project(s, projector, vertices, indices, .45)
	}
	s.Begin()
}

type shadowSkinScratch struct {
	groups    []render.SkinGroup
	instances []render.SkinInstance
	palettes  render.CrowdPalettes
	offsets   [][2]int32
}

func (b *shadowSkinScratch) draw(target *render.ShadowMap, c *Character, k *render.Skinner, s *render.Scene3D) bool {
	if !s.UsesVulkan() || len(c.parts) < 2 {
		return false
	}
	b.groups, b.instances, b.offsets = b.groups[:0], b.instances[:0], b.offsets[:0]
	b.palettes.Reset()
	placement := s.CrowdSkinInstance(c.World)
	for i, part := range c.parts {
		source := c.poseSources[i]
		if source == i {
			count := min(len(part.pose), render.MaxBones)
			b.offsets = append(b.offsets, [2]int32{int32(len(b.palettes.Matrices)), int32(count)})
			b.palettes.Matrices = append(b.palettes.Matrices, part.pose[:count]...)
		} else {
			b.offsets = append(b.offsets, b.offsets[source])
		}
		if part.mesh.Count != 0 && (!part.shoulder || !c.hideDistantCloak) {
			placement.Palette[0], placement.Palette[1] = b.offsets[i][0], b.offsets[i][1]
			b.groups = append(b.groups, render.SkinGroup{
				Mesh: part.mesh, Texture: part.tex, AlphaRef: part.alphaTest(), TwoSided: part.twoSided,
				First: len(b.instances), Count: 1,
			})
			b.instances = append(b.instances, placement)
		}
	}
	return target.DrawActorSkin(k, s, b.groups, b.instances, &b.palettes)
}

// Only terrain and dungeon floor geometry receive the local character shadow.
func (c *Character) shadowReceiver(w *World, fit characterShadowFit) ([]render.Vertex, []uint32) {
	bounds := [5]float32{fit.x0, fit.z0, fit.x1, fit.z1, fit.origin[1]}
	if w.HasTerrain() {
		// Terrain receivers use only the aligned lattice; their geometry does not
		// depend on actor height. Small pose changes often stay within these cells.
		bounds = [5]float32{
			float32(math.Floor(float64(fit.x0)/2)) * 2,
			float32(math.Floor(float64(fit.z0)/2)) * 2,
			float32(math.Ceil(float64(fit.x1)/2)) * 2,
			float32(math.Ceil(float64(fit.z1)/2)) * 2,
			0,
		}
	}
	if !c.shadowReceiverReady || c.shadowReceiverWorld != w || c.shadowReceiverBounds != bounds {
		if !w.HasTerrain() && c.shadowSeen == nil {
			c.shadowSeen = make(map[int]bool)
		}
		c.shadowVertices, c.shadowIndices = w.shadowReceiverInto(bounds[0], bounds[1], bounds[2], bounds[3], bounds[4], c.shadowVertices, c.shadowIndices, c.shadowSeen)
		c.shadowReceiverWorld, c.shadowReceiverBounds, c.shadowReceiverReady = w, bounds, true
	}
	return c.shadowVertices, c.shadowIndices
}

func (w *World) shadowReceiver(x0, z0, x1, z1, height float32) ([]render.Vertex, []uint32) {
	return w.shadowReceiverInto(x0, z0, x1, z1, height, nil, nil, nil)
}

// Each character can reuse field receiver buffers after Project uploads them.
func (w *World) shadowReceiverInto(x0, z0, x1, z1, height float32, vertices []render.Vertex, indices []uint32, seen map[int]bool) ([]render.Vertex, []uint32) {
	if !w.HasTerrain() {
		return w.dgShadow.queryInto(x0, z0, x1, z1, height, vertices, indices, seen)
	}
	// Align the receiver to the field lattice; equal diagonals avoid gaps on slopes.
	x0 = float32(math.Floor(float64(x0)/2)) * 2
	z0 = float32(math.Floor(float64(z0)/2)) * 2
	x1 = float32(math.Ceil(float64(x1)/2)) * 2
	z1 = float32(math.Ceil(float64(z1)/2)) * 2
	nx, nz := int((x1-x0)/2), int((z1-z0)/2)
	if nx <= 0 || nz <= 0 || nx > 128 || nz > 128 {
		return nil, nil
	}
	if cap(vertices) < (nx+1)*(nz+1) {
		vertices = make([]render.Vertex, 0, (nx+1)*(nz+1))
	} else {
		vertices = vertices[:0]
	}
	// Loaded field grids have a two-unit step. Inside the map every receiver
	// point lands exactly on a stored height, so interpolation is unnecessary.
	direct := w.step == 2 && x0 >= 0 && z0 >= 0 && x1 <= float32((w.side-1)*2) && z1 <= float32((w.side-1)*2) && len(w.heights) >= w.side*w.side
	baseX, baseZ := int(x0/2), int(z0/2)
	for z := 0; z <= nz; z++ {
		for x := 0; x <= nx; x++ {
			px, pz := x0+float32(x*2), z0+float32(z*2)
			var height float32
			if direct {
				height = w.heights[(baseZ+z)*w.side+baseX+x]
			} else {
				height = w.Height(px, pz)
			}
			vertices = append(vertices, render.Vertex{Pos: render.V3{px, height, pz}})
		}
	}
	if cap(indices) < nx*nz*6 {
		indices = make([]uint32, 0, nx*nz*6)
	} else {
		indices = indices[:0]
	}
	for z := 0; z < nz; z++ {
		for x := 0; x < nx; x++ {
			a := uint32(z*(nx+1) + x)
			b := a + 1
			cc := a + uint32(nx+1)
			d := cc + 1
			if w.terrainFan && ((baseX+x)%4 < 2) == ((baseZ+z)%4 < 2) {
				// Match both diagonals of the native fan, including its centre.
				indices = append(indices, a, b, d, a, d, cc)
			} else {
				indices = append(indices, a, b, cc, b, d, cc)
			}
		}
	}
	if w.dgShadow != nil {
		dv, di := w.dgShadow.query(x0, z0, x1, z1, height)
		base := uint32(len(vertices))
		vertices = append(vertices, dv...)
		for _, i := range di {
			indices = append(indices, base+i)
		}
	}
	return vertices, indices
}

func transformPoint(v render.V3, m render.M4) render.V3 {
	return render.V3{v[0]*m[0] + v[1]*m[4] + v[2]*m[8] + m[12], v[0]*m[1] + v[1]*m[5] + v[2]*m[9] + m[13], v[0]*m[2] + v[1]*m[6] + v[2]*m[10] + m[14]}
}
func orthoBounds(left, right, bottom, top, near, far float32) render.M4 {
	return render.M4{2 / (right - left), 0, 0, 0, 0, 2 / (top - bottom), 0, 0, 0, 0, 1 / (far - near), 0, -(left + right) / (right - left), -(top + bottom) / (top - bottom), -near / (far - near), 1}
}
