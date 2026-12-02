package scene

import (
	"fmt"
	"math"
	"os"
	"path"
	"strings"
	"sync/atomic"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

type cloakGeometry struct {
	record   model.CloakRecord
	vertices []render.Vertex
	indices  []uint32
	mesh     *render.Mesh
	shoulder *skinPart
	texture  *render.Texture
	grid     *clothGrid
}
type cloakInstance struct {
	id, version    uint64
	geometry       *cloakGeometry
	portableSource *CloakSource
	physics        *clothPhysics
	coarse         *clothPhysics
	coarseLocal    []render.V3
	usingGrid      bool
	emblem         *cloakEmblem
	assets         *Assets
	vertices       []render.Vertex
	initialized    bool
	prepared       bool
	reused         bool
	min, max       render.V3
	world          render.M4
	elapsed        float32
	lodInterval    float64
	lodAt          float64
	// Retain the native simulation and animated pin mapping for each grid.
	native           *clothNative
	nativePins       []clothPinRef
	coarseNative     *clothNative
	coarseNativePins []clothPinRef
	body             int
	// detached capes (UI portraits) ignore the world's terrain and water.
	detached bool
	// Crowd LOD: overBudget marks a remote cape beyond the nearest ones that
	// keep the native solver every frame. It updates at a lower rate (lod)
	// with a single water pass, and its drawn surface eases between updates.
	overBudget, lod              bool
	lerpFrom, lerpTo             []render.V3
	lerpStart, lerpLength        float64
	lerpTargetMin, lerpTargetMax render.V3
	lerping                      bool
}

var cloakIDs atomic.Uint64

// HasCloak reports successfully loaded native cloth, including Model zero.
func (c *Character) HasCloak() bool { return c != nil && c.cloak != nil }

// CloakVisible reports whether this pass should render and prepare the cape.
func (c *Character) CloakVisible() bool { return c.HasCloak() && !c.hideDistantCloak }

// SetDistantCloakHidden resets the solver when a cape returns after a long
// absence, avoiding stale cloth positions from the earlier camera view.
func (c *Character) SetDistantCloakHidden(hidden bool) {
	if c.hideDistantCloak && !hidden && c.cloak != nil {
		c.cloak.initialized, c.cloak.prepared, c.cloak.lerping = false, false, false
	}
	c.hideDistantCloak = hidden
}

func cloakPrefix(a Appearance) string {
	family := "f"
	switch a.Race {
	case 0:
		if a.Job >= 4 {
			family = "m"
		}
	case 1, 2:
		family = "r"
		if a.Job >= 4 {
			family = "m"
		}
	case 3:
		if a.Job >= 2 {
			family = "r"
		}
	}
	sex := "m"
	if a.Gender == 1 {
		sex = "w"
	}
	return racePrefix[a.Race%4] + sex + family
}

// CloakSource preserves the authored geometry, texture and bone pins without a GPU upload.
type CloakSource struct {
	Shoulder, Texture string
	Indices           []uint32
	vertices          []render.Vertex
	record            model.CloakRecord
	grid              *clothGrid
}

func (c *CloakSource) VertexCount() int { return len(c.vertices) }

// Native 0x414580 selects PC by the chest's ReqVg-1 (0..7), then indexes
// the record and texture by the cloak's zero-based Model byte.
func cloakSourcePath(a Appearance) (file, key string) {
	file = fmt.Sprintf("cloak/Character/%s/%d_%s.PC", raceFolders[a.Race%4], a.CloakFit+1, cloakPrefix(a))
	return file, fmt.Sprintf("%s:%d", file, a.CloakModel)
}

func (s *Assets) CloakSource(a Appearance) (*CloakSource, error) {
	file, key := cloakSourcePath(a)
	if src := s.cloakSources[key]; src != nil {
		return src, nil
	}
	folder := raceFolders[a.Race%4]
	raw, err := s.Arc.ReadFile(file)
	if err != nil {
		return nil, err
	}
	table, err := model.ParseCloakPC(raw)
	if err != nil {
		return nil, err
	}
	if int(a.CloakModel) >= len(table.Records) {
		return nil, fmt.Errorf("cloak: model %d outside PC", a.CloakModel)
	}
	record := table.Records[a.CloakModel]
	if record.Mode != 0 && record.Mode != 1 {
		return nil, fmt.Errorf("cloak: unsupported native mode %d", record.Mode)
	}
	raw, err = s.Arc.ReadFile(fmt.Sprintf("cloak/Character/%s/3DC/%s", folder, path.Base(table.Bodies[record.Body])))
	if err != nil {
		return nil, err
	}
	mesh, err := model.ParseCloth3DC(raw)
	if err != nil {
		return nil, err
	}
	if len(mesh.Vertices) != record.Columns*record.Rows {
		return nil, fmt.Errorf("cloak: grid/mesh mismatch")
	}
	short := strings.ToUpper(racePrefix[a.Race%4])
	raw, err = s.Arc.ReadFile("cloak/ClothTexture/CLOTH_TEXTHRE_" + short + ".CTL")
	if err != nil {
		return nil, err
	}
	textures, err := model.ParseClothTextures(raw)
	if err != nil {
		return nil, err
	}
	if record.Texture < 0 || record.Texture >= len(textures) {
		return nil, fmt.Errorf("cloak: invalid texture")
	}
	src := &CloakSource{
		record: record, vertices: make([]render.Vertex, len(mesh.Vertices)),
		Indices:  make([]uint32, 0, len(mesh.Faces)*3),
		Shoulder: fmt.Sprintf("cloak/Character/%s/3DC/Static/%s", folder, path.Base(table.Shoulders[record.Shoulder])),
		Texture:  "cloak/ClothTexture/" + short + "/" + path.Base(textures[record.Texture]),
	}
	for i, v := range mesh.Vertices {
		src.vertices[i] = render.Vertex{Pos: render.V3(v.Pos), Normal: render.V3(v.Normal), UV: v.UV}
	}
	for _, f := range mesh.Faces {
		src.Indices = append(src.Indices, uint32(f[0]), uint32(f[1]), uint32(f[2]))
	}
	src.grid = makeClothGrid(src.record, src.vertices)
	if s.cloakSources == nil {
		s.cloakSources = make(map[string]*CloakSource)
	}
	s.cloakSources[key] = src
	return src, nil
}

func (s *Assets) cloakGeometry(a Appearance) (*cloakGeometry, error) {
	_, key := cloakSourcePath(a)
	if g := s.cloaks[key]; g != nil {
		return g, nil
	}
	src, err := s.CloakSource(a)
	if err != nil {
		return nil, err
	}
	shoulder, err := s.skinFile(src.Shoulder)
	if err != nil {
		return nil, err
	}
	texture := s.modelTexture(src.Texture)
	if texture == nil {
		return nil, fmt.Errorf("cloak: missing texture")
	}
	g := &cloakGeometry{record: src.record, vertices: src.vertices, shoulder: shoulder, texture: texture}
	g.indices = src.Indices
	g.mesh = s.newPosedMesh(g.vertices, g.indices)
	g.grid = src.grid
	if s.cloaks == nil {
		s.cloaks = map[string]*cloakGeometry{}
	}
	s.cloaks[key] = g
	return g, nil
}

func (c *Character) attachCloak(a Appearance) {
	if a.CloakType != 24 && a.CloakType != 39 {
		return
	}
	g, err := c.assets.cloakGeometry(a)
	if err != nil {
		c.assets.Missing[err.Error()] = true
		return
	}
	cp := *g.shoulder
	// Native 0x415b88/0x5519c0 draws the shoulder as an opaque skinned
	// part. Its texture alpha is not a cutout mask (often below 0.5).
	// 0x415b75 disables lighting for this draw, then restores it.
	// D3DCULL_NONE set at 0x415212 remains active until 0x415bdb,
	// after the shoulder draw. Its winding is mixed; do not cull it.
	cp.tex, cp.cut, cp.unlit, cp.twoSided, cp.shoulder = g.texture, false, true, true, true
	c.parts = append(c.parts, &cp)
	c.cloak = newCloakInstance(g, a)
	c.cloak.emblem = c.assets.newCloakEmblem(a.CloakEmblem, *g)
	c.cloak.assets = c.assets
}

// AttachPortableCloak creates cloth physics for a renderer-owned mesh.
func (c *Character) AttachPortableCloak(src *CloakSource, a Appearance) {
	if src == nil || c.cloak != nil && c.cloak.portableSource == src {
		return
	}
	c.cloak = newCloakInstance(&cloakGeometry{record: src.record, vertices: src.vertices, grid: src.grid}, a)
	c.cloak.portableSource, c.cloak.assets = src, c.assets
}

// PortableCloakVertices consumes the prepared crowd pose or advances cloth for
// an ordinary draw. The returned revision identifies the vertex contents.
func (c *Character) PortableCloakVertices(world render.M4, bones []render.M4) ([]render.Vertex, uint64) {
	if c.cloak.prepared {
		c.cloak.prepared = false
	} else {
		c.cloak.update(world, bones)
	}
	return c.cloak.vertices, c.cloak.version
}

func newCloakInstance(g *cloakGeometry, a Appearance) *cloakInstance {
	rest := make([]render.V3, len(g.vertices))
	for i, v := range g.vertices {
		rest[i] = v.Pos
	}
	p := newClothPhysics(rest, g.record.Columns, g.record.Rows, g.record.Mode)
	for _, pin := range g.record.Pins {
		p.pins[pin.Vertex] = true
	}
	return &cloakInstance{id: cloakIDs.Add(1), geometry: g, physics: p, vertices: append([]render.Vertex(nil), g.vertices...), body: clothBodyType(a)}
}

func (c *cloakInstance) update(world render.M4, finals []render.M4) {
	c.updateGrid(world, finals, 50, false)
}

func (c *cloakInstance) updateGrid(world render.M4, finals []render.M4, budget int, reduced bool) {
	c.reused = false
	p := c.physics
	pins := c.geometry.record.Pins
	grid := c.geometry.grid
	switched := c.usingGrid != reduced
	reset := !c.initialized || (render.V3{world[12] - c.world[12], world[13] - c.world[13], world[14] - c.world[14]}).Len() > 20
	if reduced {
		if c.coarse == nil {
			c.coarse = grid.simulation()
			c.coarseLocal = make([]render.V3, len(grid.nodes))
		}
		p, pins = c.coarse, grid.pins
		if !reset && !c.usingGrid {
			for i, node := range grid.nodes {
				p.positions[i], p.velocity[i] = c.physics.positions[node], c.physics.velocity[node]
			}
		}
	} else if !reset && c.usingGrid {
		// Resume from the visible surface and its interpolated velocities.
		for i, sample := range grid.samples {
			p.positions[i] = transformPoint(c.vertices[i].Pos, c.world)
			p.velocity[i] = sample.blend(c.coarse.velocity)
		}
	}
	c.usingGrid = reduced
	if reset {
		for i, v := range p.rest {
			p.positions[i] = transformPoint(v, world)
			p.velocity[i] = render.V3{}
		}
		c.initialized = true
	}
	c.world = world
	positions := p.positions
	if !clothLegacy {
		positions = c.updateNative(p, pins, world, finals, reset || switched, budget)
	} else {
		for _, pin := range pins {
			if pin.Bone < len(finals) {
				p.positions[pin.Vertex] = transformPoint(render.V3(pin.Offset), finals[pin.Bone].Mul(world))
				p.velocity[pin.Vertex] = render.V3{}
			}
		}
		steps := min(budget, int(math.Ceil(float64(c.elapsed)*200)))
		c.elapsed = 0
		if p.mode == 1 {
			steps *= 3
		}
		for range steps {
			p.step(.0005)
		}
	}
	// Cloth is unlit in every pass. Keep authored normals and update the
	// positions and bounds used for depth, clipping and the silhouette.
	inverse := world.Inverse()
	if reduced {
		for i, point := range positions {
			c.coarseLocal[i] = transformPoint(point, inverse)
		}
		for i, sample := range grid.samples {
			c.setClothPosition(i, sample.blend(c.coarseLocal).Add(sample.restOffset))
		}
	} else {
		for i, v := range positions {
			c.setClothPosition(i, transformPoint(v, inverse))
		}
	}
	c.version++
}

func (c *cloakInstance) setClothPosition(i int, point render.V3) {
	c.vertices[i].Pos = point
	if i == 0 {
		c.min, c.max = point, point
		return
	}
	for axis, value := range point {
		c.min[axis], c.max[axis] = min(c.min[axis], value), max(c.max[axis], value)
	}
}

// beginLerp keeps the surface drawn before an LOD update and eases toward the
// new one over the update interval, instead of jumping at a low rate.
func (c *cloakInstance) beginLerp(from []render.V3, now, length float64) {
	c.lerpTargetMin, c.lerpTargetMax = c.min, c.max
	c.lerpTo = c.lerpTo[:0]
	c.lerpFrom, c.lerpStart, c.lerpLength, c.lerping = from, now, length, true
	for i, pos := range from {
		c.lerpTo = append(c.lerpTo, c.vertices[i].Pos)
		c.setClothPosition(i, pos)
	}
	// Every interpolated point stays inside the union of the two endpoint
	// bounds, so culling can reuse it between solver updates.
	for axis := range c.min {
		c.min[axis] = min(c.min[axis], c.lerpTargetMin[axis])
		c.max[axis] = max(c.max[axis], c.lerpTargetMax[axis])
	}
}

func (c *cloakInstance) applyLerp(now float64) {
	t := float32(min(max((now-c.lerpStart)/c.lerpLength, 0), 1))
	if t >= 1 {
		for i, to := range c.lerpTo {
			c.vertices[i].Pos = to
		}
		c.min, c.max = c.lerpTargetMin, c.lerpTargetMax
		c.lerping = false
	} else {
		for i, to := range c.lerpTo {
			from := c.lerpFrom[i]
			c.vertices[i].Pos = from.Add(to.Sub(from).Scale(t))
		}
	}
	c.version++
}

// snapshot copies the drawn surface into buffer for a following lerp.
func (c *cloakInstance) snapshot(buffer []render.V3) []render.V3 {
	buffer = buffer[:0]
	for _, v := range c.vertices {
		buffer = append(buffer, v.Pos)
	}
	return buffer
}

func (c *cloakInstance) draw(s *render.Scene3D, world render.M4, concealed bool) {
	s.Begin()
	c.drawInPass(s, world, concealed)
}

func (c *cloakInstance) drawInPass(s *render.Scene3D, world render.M4, concealed bool) {
	opacity := float32(1)
	if concealed {
		opacity = render.StealthOpacity
	}
	if s.UsesVulkan() {
		if !s.ModelBoundsOccluded(c.min, c.max, world) {
			s.DrawStreamedCloth(c.vertices, c.geometry.indices, c.geometry.texture, world, .5, opacity)
		}
	} else {
		c.assets.updatePoseMesh(c.geometry.mesh, c.vertices, c.geometry.indices)
		s.DrawCloth(c.geometry.mesh, c.geometry.texture, world, .5, opacity)
	}
	c.drawEmblem(s, c.assets, world, concealed)
}

// clothCaptureHook records cape inputs in private research builds.
var clothCaptureHook func(id uint64, dt float32, world render.M4, pose []render.M4)

// clothLegacy restores the previous GX cape physics (GX_CLOTH=legacy).
var clothLegacy = os.Getenv("GX_CLOTH") == "legacy"

// updateNative advances the selected grid and returns the original draw snapshot.
func (c *cloakInstance) updateNative(p *clothPhysics, modelPins []model.CloakPin, world render.M4, finals []render.M4, reset bool, budget int) []render.V3 {
	// A view can switch between grids as the projected size or crowd budget
	// changes. Keep the solver state and scratch buffers separate.
	native, cachedPins := &c.native, &c.nativePins
	if p != c.physics {
		native, cachedPins = &c.coarseNative, &c.coarseNativePins
	}
	if *native == nil {
		*native = newClothNative(p, c.body)
		for _, pin := range modelPins {
			*cachedPins = append(*cachedPins, clothPinRef{vertex: pin.Vertex, bone: pin.Bone, offset: render.V3(pin.Offset)})
		}
		reset = true
	}
	n := *native
	if reset {
		copy(n.display, p.positions)
	}
	pins := *cachedPins
	ground := world[13]
	if c.assets != nil && c.assets.ClothGround != nil && !c.detached {
		if h, ok := c.assets.ClothGround(world[12], world[14]); ok {
			ground = h
		}
	}
	if clothCaptureHook != nil && p == c.physics {
		clothCaptureHook(c.id, c.elapsed, world, finals)
	}
	dt := min(c.elapsed, .25)
	if p != c.physics {
		dt = min(dt, float32(budget)/200)
	}
	c.elapsed = 0
	passes := 1
	if c.assets != nil && c.assets.ClothPasses > 1 && !c.detached && !c.lod {
		passes = c.assets.ClothPasses
	}
	if dt > 0 {
		for range passes {
			n.frame(world, finals, pins, ground, false)
			n.advance(dt)
		}
	} else {
		n.frame(world, finals, pins, ground, false)
		// The client steps once per frame with a positive frame time; GX may
		// prepare a cape again within one frame, which only moves its anchors.
		for _, pin := range pins {
			n.display[pin.vertex] = p.positions[pin.vertex]
		}
	}
	return n.display
}

// DetachCloth makes the cape ignore world terrain and water passes. UI
// portraits sit at the origin, where the map height is unrelated to the actor.
func (c *Character) DetachCloth() {
	if c != nil && c.cloak != nil {
		c.cloak.detached = true
	}
}
