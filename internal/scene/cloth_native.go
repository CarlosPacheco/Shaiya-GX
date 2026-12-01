package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// clothNative is the EP5.4 cape solver of Game.exe, ported operation by
// operation: the step 0x584ba0 with its mode-0 (0x5849a0/0x5847c0) and
// mode-1 (0x5843e0) substeps, forces 0x582d90, integration 0x581770, body
// contacts 0x583370 and their responses, and the reset 0x5819d0. The actor
// preparation in 0x415fe7..0x416313 supplies anchors, sphere centers, the push
// vector, wind and ground. The original runs on x87 with 24-bit precision, so
// every float32 operation below rounds like the client does; keep the
// association order of sums, which is the one the client executes.
type clothNative struct {
	p       *clothPhysics
	mode    int
	body    int
	display []render.V3 // 0x64 rows: the copy the client draws
	mass    []float32
	invMass []float32
	limit   []float32
	links   []clothNativeLink
	forces  []render.V3

	contacts [clothNativeSlots]clothNativeContact
	// filled bounds the slots that may differ from the cleared state; every
	// slot at or past it is cleared. The original clears all 1000 slots on
	// every pass; clearing only this prefix leaves the same table.
	filled int
	centers  [4]render.V3
	radii    [4]float32

	far      bool // 0x48: contacts are off beyond 20 units
	origin   render.V3
	push     render.V3 // 0x02209674
	wind     render.V3 // 0x85d17c
	strength float32   // 0x85d188
	ground   float32   // 0x02209644
	random   uint32
}

const clothNativeSlots = 1000 // 0x2c

type clothNativeLink struct {
	a, b              int
	stiffness, damper float32
	rest              float32
}

type clothNativeContact struct {
	node   int // -1 when the slot is empty
	vector render.V3
	radius float32
}

type clothNativeSphere struct {
	bone   int
	radius float32
}

// Sphere slots 0xa4/0xb0/0xbc/0xc8 with radii 0xd4..0xe0 by body type
// (0x583370). Radius zero spheres still take part in the near test.
var clothNativeBodies = [16][4]clothNativeSphere{
	{{1, .25}, {3, 0}, {4, .15}, {5, 0}}, {{1, .25}, {3, 0}, {4, .15}, {5, 0}},
	{{1, .25}, {3, 0}, {4, .15}, {5, 0}}, {{1, .25}, {3, 0}, {4, .15}, {5, 0}},
	{{1, .25}, {2, 0}, {4, .15}, {5, 0}}, {{1, .25}, {2, 0}, {4, .15}, {5, 0}},
	{{1, .22}, {2, 0}, {4, .14}, {5, 0}}, {{1, .22}, {2, 0}, {4, .14}, {5, 0}},
	{{1, .28}, {2, 0}, {4, .28}, {5, 0}}, {{1, .23}, {2, .18}, {4, .18}, {5, .15}},
	{{1, .23}, {3, 0}, {4, .23}, {5, 0}}, {{2, .23}, {3, .18}, {4, .18}, {5, .15}},
	{{1, .2}, {3, .15}, {4, .15}, {5, .15}}, {{1, .2}, {3, .15}, {4, .15}, {5, .15}},
	{{1, .2}, {3, .15}, {4, .15}, {5, .15}}, {{1, .2}, {3, .15}, {4, .15}, {5, .15}},
}

// clothBodyType is the original body enumerator of 0x4103a0.
func clothBodyType(a Appearance) int {
	base := [...]int{0, 4, 12, 8}[a.Race%4]
	prefix := cloakPrefix(a)
	if prefix[len(prefix)-1] != 'f' {
		base++
	}
	return base + int(a.Gender%2)*2
}

func f32sqrt(v float32) float32 { return float32(math.Sqrt(float64(v))) }

func newClothNative(p *clothPhysics, body int) *clothNative {
	n := &clothNative{p: p, mode: p.mode, body: body, random: 1, filled: clothNativeSlots}
	count := len(p.rest)
	n.display = append([]render.V3(nil), p.positions...)
	n.forces = make([]render.V3, count)
	n.mass, n.invMass, n.limit = make([]float32, count), make([]float32, count), make([]float32, count)
	cols, rows := p.columns, p.rows
	// 0x580e30: mass = base * corner factor * 1/3, inverse 1/mass.
	base := float32(.5) * float32(.025)
	if n.mode == 1 {
		base = float32(.5) / float32((cols-1)*(rows-1)*2)
	}
	third := float32(1.0 / 3)
	limitScale := float32(1.5)
	if n.mode == 1 {
		limitScale = 10
	}
	for r := range rows {
		for c := range cols {
			i := r*cols + c
			factor := float32(6)
			if r == 0 || r == rows-1 {
				factor = 3
			}
			if r == 0 && c == 0 || r == rows-1 && c == cols-1 {
				factor = 1
			}
			if r == 0 && c == cols-1 || r == rows-1 && c == 0 {
				factor = 2
			}
			m := base * factor
			m *= third
			n.mass[i], n.invMass[i] = m, 1/m
			if r > 0 {
				d := p.rest[i-cols].Sub(p.rest[i])
				l := f32sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
				n.limit[i] = l * limitScale
			}
		}
	}
	// 0x581190: same directed graph and order as newClothPhysics. Rest
	// lengths use the sum order of each direction.
	stiffness, damper := float32(600), float32(2)
	if n.mode == 1 {
		stiffness, damper = 500, 1
	}
	link := func(a, b int) {
		d := p.rest[a].Sub(p.rest[b])
		x, y, z := d[0], d[1], d[2]
		dr, dc := b/cols-a/cols, b%cols-a%cols
		var sum float32
		switch {
		case dr == 0:
			sum = x*x + y*y
			sum += z * z
		case dc == 0 || dr == -1 && dc == -1:
			sum = x*x + z*z
			sum += y * y
		default:
			sum = y*y + z*z
			sum += x * x
		}
		n.links = append(n.links, clothNativeLink{a: a, b: b, stiffness: stiffness, damper: damper, rest: f32sqrt(sum)})
	}
	for r := range rows {
		for c := range cols {
			i := r*cols + c
			if c < cols-1 {
				link(i, i+1)
			}
			if c > 1 {
				link(i, i-1)
			}
			if r < rows-1 {
				link(i, i+cols)
			}
			if r > 1 {
				link(i, i-cols)
				if c > 1 {
					link(i, i-cols-1)
				}
			}
			if r < rows-1 && c > 1 {
				link(i, i+cols-1)
			}
			if r > 1 && c < cols-1 {
				link(i, i-cols+1)
			}
			if r < rows-1 && c < cols-1 {
				link(i, i+cols+1)
			}
		}
	}
	return n
}

// d3dxMultiply is D3DXMatrixMultiply as dispatched on SSE2 CPUs (0x6804a0):
// each element sums its products in pairs.
func d3dxMultiply(a, b render.M4) render.M4 {
	var out render.M4
	for r := range 4 {
		for c := range 4 {
			lo := a[r*4]*b[c] + a[r*4+1]*b[4+c]
			hi := a[r*4+2]*b[8+c] + a[r*4+3]*b[12+c]
			out[r*4+c] = lo + hi
		}
	}
	return out
}

// frame mirrors the actor preparation before 0x584ba0.
func (n *clothNative) frame(world render.M4, pose []render.M4, pins []clothPinRef, ground float32, far bool) {
	p := n.p
	for _, pin := range pins {
		if pin.bone >= len(pose) {
			continue
		}
		local := render.Identity()
		local[12], local[13], local[14] = pin.offset[0], pin.offset[1], pin.offset[2]
		m := d3dxMultiply(d3dxMultiply(local, pose[pin.bone]), world)
		p.positions[pin.vertex] = render.V3{m[12], m[13], m[14]}
	}
	if len(pose) > 5 {
		// 0x4161ac..0x416279: push and wind point away from the chest.
		chest := d3dxMultiply(pose[4], world)
		x, y, z := chest[8], chest[9], chest[10]
		length := x*x + y*y
		length += z * z
		if length > 0 {
			inverse := 1 / f32sqrt(length)
			n.push = render.V3{-(x * inverse), -(y * inverse), -(z * inverse)}
		}
		for s, sphere := range clothNativeBodies[n.body%16] {
			m := d3dxMultiply(pose[sphere.bone], world)
			n.centers[s] = render.V3{m[12], m[13], m[14]}
			n.radii[s] = sphere.radius
		}
	}
	n.wind = n.push
	// MSVC rand(): the client draws once per cape per frame.
	n.random = n.random*214013 + 2531011
	value := float32(int32(n.random >> 16 & 0x7fff))
	value *= float32(3.0518509447574615e-05)
	n.strength = value * float32(.1)
	n.ground = ground
	n.origin = render.V3{world[12], world[13], world[14]}
	n.far = far
}

type clothPinRef struct {
	vertex, bone int
	offset       render.V3
}

// advance is 0x584ba0: 0.0005 s substeps while the float counter stays
// below frame time * 200 (at least one).
func (n *clothNative) advance(dt float32) {
	total := dt * 200
	var count float32
	for {
		if n.mode == 0 {
			if !n.stepModeZero(.0005) {
				n.reset()
			}
		} else {
			// Mode one's light hem corners can overshoot under spring and
			// drag forces. Split its three native substeps in half, keeping
			// the same total simulated time.
			for range 6 {
				if !n.stepModeOne(.00025) {
					n.reset()
				}
			}
		}
		count += 1
		if !(count < total) {
			break
		}
	}
}

// reset is 0x5819d0 with the actor origin: rest shape, unrotated.
func (n *clothNative) reset() {
	p := n.p
	for i, rest := range p.rest {
		p.positions[i] = render.V3{n.origin[0] + rest[0], n.origin[1] + rest[1], n.origin[2] + rest[2]}
		p.velocity[i] = render.V3{}
		n.forces[i] = render.V3{}
		n.display[i] = p.positions[i]
	}
}

// 0x5849a0
func (n *clothNative) stepModeZero(h float32) bool {
	if !n.substepModeZero(h) {
		return false
	}
	p := n.p
	cols := p.columns
	for i := cols; i < len(p.positions); i++ {
		if p.pins[i] {
			continue
		}
		above, at := p.positions[i-cols], p.positions[i]
		x, y, z := above[0]-at[0], above[1]-at[1], above[2]-at[2]
		sum := z*z + y*y
		sum += x * x
		length := f32sqrt(sum)
		if limit := n.limit[i]; limit < length {
			excess := length - limit
			inverse := 1 / length
			p.positions[i] = render.V3{x*inverse*excess + at[0], inverse*y*excess + at[1], inverse*z*excess + at[2]}
		}
	}
	return n.settled()
}

// The snapshot is reset when its first two rows drift 20 units apart.
func (n *clothNative) settled() bool {
	a, b := n.display[0], n.display[n.p.columns]
	x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	sum := x*x + y*y
	sum += z * z
	return !(20 < f32sqrt(sum))
}

// 0x5847c0
func (n *clothNative) substepModeZero(h float32) bool {
	if 0 < h {
		if !n.computeForces() {
			return false
		}
		n.integrate(h)
		switch n.detectContacts() {
		case -1:
			n.pushOut(1)
		case 1:
			n.respond()
		}
	}
	copy(n.display, n.p.positions)
	return true
}

// 0x5843e0
func (n *clothNative) stepModeOne(h float32) bool {
	if !n.computeForces() {
		return false
	}
	p := n.p
	cols := p.columns
	for i := cols; i < len(p.positions); i++ {
		if p.pins[i] {
			continue
		}
		above, at := p.positions[i-cols], p.positions[i]
		x, y, z := above[0]-at[0], above[1]-at[1], above[2]-at[2]
		sum := z*z + y*y
		sum += x * x
		if f32sqrt(sum) <= n.limit[i]*5 {
			f := n.forces[i]
			n.forces[i] = render.V3{x*.2 + f[0], y*.2 + f[1], z*.2 + f[2]}
		} else {
			n.forces[i] = render.V3{}
			p.positions[i] = render.V3{x*.5 + at[0], y*.5 + at[1], z*.5 + at[2]}
			p.velocity[i] = render.V3{}
		}
	}
	n.integrate(h)
	switch n.detectContacts() {
	case -1:
		n.pushOut(1.5)
	case 1:
		for range 10 {
			n.respond()
			if n.detectContacts() != 1 {
				break
			}
		}
	}
	copy(n.display, p.positions)
	return n.settled()
}

// 0x582540: unit vector with tiny components cleared.
func clothNativeUnit(v render.V3) render.V3 {
	sum := v[0]*v[0] + v[1]*v[1]
	sum += v[2] * v[2]
	length := f32sqrt(sum)
	if length <= float32(.0001) {
		length = 1
	}
	inverse := 1 / length
	out := render.V3{inverse * v[0], inverse * v[1], inverse * v[2]}
	for axis, value := range out {
		if float32(math.Abs(float64(value))) < float32(.0001) {
			out[axis] = 0
		}
	}
	return out
}

// 0x582d90
func (n *clothNative) computeForces() bool {
	p := n.p
	for i := range n.forces {
		n.forces[i] = render.V3{}
	}
	for i, v := range p.velocity {
		if p.pins[i] {
			continue
		}
		f := n.forces[i]
		f[1] = n.mass[i]*-100 + f[1]
		unit := clothNativeUnit(v)
		speed := v[0]*v[0] + v[2]*v[2]
		speed += v[1] * v[1]
		speed = f32sqrt(speed)
		speed *= speed
		f[0] = -unit[0]*speed*.01 + f[0]
		f[1] = -unit[1]*speed*.01 + f[1]
		f[2] = -unit[2]*speed*.01 + f[2]
		f[0] = n.wind[0]*n.strength + f[0]
		f[1] = n.wind[1]*n.strength + f[1]
		f[2] = n.wind[2]*n.strength + f[2]
		n.forces[i] = f
	}
	for _, link := range n.links {
		a, b := p.positions[link.a], p.positions[link.b]
		x, y, z := a[0]-b[0], a[1]-b[1], a[2]-b[2]
		va, vb := p.velocity[link.a], p.velocity[link.b]
		var length, relative float32
		if n.mode == 0 { // 0x58317f
			length = x*x + z*z
			length += y * y
			length = f32sqrt(length)
			if length < 0 {
				return false
			}
			relative = (va[0]-vb[0])*x + (va[2]-vb[2])*z
			relative += (va[1] - vb[1]) * y
		} else { // 0x582f90
			length = y*y + z*z
			length += x * x
			length = f32sqrt(length)
			if length < 0 {
				return false
			}
			relative = (va[2]-vb[2])*z + (va[1]-vb[1])*y
			relative += (va[0] - vb[0]) * x
		}
		inverse := 1 / length
		damping := relative * inverse
		damping *= link.damper
		scalar := -((length-link.rest)*link.stiffness + damping)
		fx, fy, fz := inverse*x*scalar, y*inverse*scalar, z*inverse*scalar
		if !p.pins[link.a] {
			f := n.forces[link.a]
			n.forces[link.a] = render.V3{fx + f[0], fy + f[1], fz + f[2]}
		}
		if !p.pins[link.b] {
			f := n.forces[link.b]
			n.forces[link.b] = render.V3{-fx + f[0], -fy + f[1], -fz + f[2]}
		}
	}
	return true
}

// 0x581770: semi-implicit Euler.
func (n *clothNative) integrate(h float32) {
	p := n.p
	for i := range p.positions {
		if p.pins[i] {
			continue
		}
		f, inverse := n.forces[i], n.invMass[i]
		ax, ay, az := f[0]*inverse, f[1]*inverse, f[2]*inverse
		v := p.velocity[i]
		v = render.V3{ax*h + v[0], ay*h + v[1], az*h + v[2]}
		p.velocity[i] = v
		at := p.positions[i]
		p.positions[i] = render.V3{v[0]*h + at[0], v[1]*h + at[1], v[2]*h + at[2]}
	}
}

// 0x583370: ground clamp, then spheres from slot 3 to slot 0. Inside and near
// contacts share one table and both start writing at its first slot.
func (n *clothNative) detectContacts() int {
	for i := range n.contacts[:n.filled] {
		n.contacts[i] = clothNativeContact{node: -1, radius: -1}
	}
	n.filled = 0
	if n.far {
		return 0
	}
	p := n.p
	state, near, inside := 0, 0, 0
	recordNear := func(node int, d render.V3) {
		sum := d[0]*d[0] + d[1]*d[1]
		sum += d[2] * d[2]
		inverse := 1 / f32sqrt(sum)
		if near < clothNativeSlots {
			n.contacts[near] = clothNativeContact{node: node, vector: render.V3{inverse * d[0], inverse * d[1], inverse * d[2]}, radius: n.contacts[near].radius}
			n.filled = max(n.filled, near+1)
		}
		near++
		state = 1
	}
	recordInside := func(node, sphere int, advance bool) {
		if inside < clothNativeSlots {
			n.contacts[inside] = clothNativeContact{node: node, vector: n.centers[sphere], radius: n.radii[sphere]}
			n.filled = max(n.filled, inside+1)
		}
		if advance {
			inside++
		}
		state = -1
	}
	distance := func(d render.V3) float32 {
		sum := d[0]*d[0] + d[1]*d[1]
		sum += d[2] * d[2]
		return f32sqrt(sum)
	}
	for node := range p.positions {
		if p.pins[node] {
			continue
		}
		if p.positions[node][1] < n.ground {
			p.positions[node][1] = n.ground + .005
		}
		pos := p.positions[node]
		d := pos.Sub(n.centers[3])
		if d != (render.V3{}) {
			gap := distance(d) - n.radii[3]
			if gap < -.0001 {
				recordInside(node, 3, false)
				continue
			}
			if gap < .01 && state != -1 {
				recordNear(node, d)
			}
		}
		d = pos.Sub(n.centers[2])
		gap := float32(.1)
		if d != (render.V3{}) {
			gap = distance(d) - n.radii[2]
		}
		if -.0001 <= gap {
			if float32(math.Abs(float64(gap))) < .01 && state != -1 {
				recordNear(node, d)
			}
		} else {
			recordInside(node, 2, true)
		}
		for _, sphere := range [2]int{1, 0} {
			d = pos.Sub(n.centers[sphere])
			if d == (render.V3{}) {
				continue
			}
			gap = distance(d) - n.radii[sphere]
			if -.0001 <= gap {
				if gap < .01 && state != -1 {
					recordNear(node, d)
				}
			} else {
				recordInside(node, sphere, true)
			}
		}
	}
	return state
}

// The inside branch of 0x5847c0/0x5843e0: push along the chest's back
// vector by the depth recomputed after the integration.
func (n *clothNative) pushOut(scale float32) {
	p := n.p
	for _, c := range n.contacts[:n.filled] {
		if c.radius == -1 {
			break
		}
		at := p.positions[c.node]
		d := at.Sub(c.vector)
		sum := d[2]*d[2] + d[1]*d[1]
		sum += d[0] * d[0]
		depth := float32(math.Abs(float64(c.radius - f32sqrt(sum))))
		if scale != 1 {
			depth *= scale
		}
		p.positions[c.node] = render.V3{n.push[0]*depth + at[0], n.push[1]*depth + at[1], n.push[2]*depth + at[2]}
	}
}

// 0x581890: halve the tangential velocity and reflect the normal one.
func (n *clothNative) respond() {
	p := n.p
	for _, c := range n.contacts[:n.filled] {
		if c.node == -1 {
			continue
		}
		v, normal := p.velocity[c.node], c.vector
		dot := v[2]*normal[2] + v[1]*normal[1]
		dot += v[0] * normal[0]
		nx, ny, nz := dot*normal[0], normal[1]*dot, normal[2]*dot
		p.velocity[c.node] = render.V3{nx*-.35 + (v[0]-nx)*.5, ny*-.35 + (v[1]-ny)*.5, nz*-.35 + (v[2]-nz)*.5}
	}
}
