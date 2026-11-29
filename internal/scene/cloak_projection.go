package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// cloakProjection owns the frame-to-frame state of the full-detail solver.
type cloakProjection struct {
	actor                                    *Character
	previous, anchors, targets, displayed    []render.V3
	mobility                                 []float32
	spheres, previousSpheres, nextSpheres    []cloakSphere
	edges                                    []cloakStrut
	surface                                  cloakSurface
	lastCenter, lastAxis, lastOrigin         render.V3
	guideLeft                                float32
	initialized, spinning, rearActive        bool
	origin, rearCenter, rearAxis, back, wind render.V3
	collarDepth                              float32
	world                                    render.M4
	body                                     int
	rng                                      uint32
}

func newCloakProjection(actor *Character, a Appearance) *cloakProjection {
	p := actor.cloak.physics
	n := len(p.positions)
	s := &cloakProjection{
		actor: actor, body: cloakBodyType(a), rng: 1,
		previous: make([]render.V3, n), anchors: make([]render.V3, n),
		targets: make([]render.V3, n), displayed: make([]render.V3, n),
		mobility: make([]float32, n), edges: cloakStruts(p),
		surface: cloakSurface{faces: actor.cloak.geometry.contactFaces, shifts: make([]render.V3, n)},
	}
	for i, mass := range p.mass {
		if !p.pins[i] {
			s.mobility[i] = 1 / mass
		}
	}
	return s
}

func (s *cloakProjection) beginFrame(world render.M4, pose []render.M4) {
	s.world = world
	s.origin = render.V3{world[12], world[13], world[14]}
	s.spinning = s.actor.spinLeft > 0 || s.spinning && s.actor.blendLeft > 0 && !s.actor.ActionActive()
	s.rearCenter, s.rearAxis = cloakBackPlane(world, pose)
	if s.spinning {
		s.rearAxis = cloakTorsoBack(world, pose, s.rearAxis)
	}
	s.spheres = cloakSpheres(s.spheres[:0], s.body, world, pose)
	s.wind = render.V3{}
	if len(pose) > 4 {
		bone := pose[4].Mul(world)
		s.back = render.V3{-bone[8], -bone[9], -bone[10]}.Norm()
		s.rng = s.rng*214013 + 2531011
		value := float32(s.rng>>16&0x7fff) / 32767
		s.wind = s.back.Scale(value * .1)
	}
}

type cloakSphereDef struct {
	bone   int
	radius float32
}

// Order corresponds to the original body type from 0x4103a0. The solver
// consumes these sphere centers from the animated bone matrices.
var cloakBodies = [16][]cloakSphereDef{
	{{1, .25}, {4, .15}}, {{1, .25}, {4, .15}}, {{1, .25}, {4, .15}}, {{1, .25}, {4, .15}},
	{{1, .25}, {4, .15}}, {{1, .25}, {4, .15}}, {{1, .22}, {4, .14}}, {{1, .22}, {4, .14}},
	{{1, .28}, {4, .28}}, {{1, .23}, {2, .18}, {4, .18}, {5, .15}},
	{{1, .23}, {4, .23}}, {{2, .23}, {3, .18}, {4, .18}, {5, .15}},
	{{1, .2}, {3, .15}, {4, .15}, {5, .15}}, {{1, .2}, {3, .15}, {4, .15}, {5, .15}},
	{{1, .2}, {3, .15}, {4, .15}, {5, .15}}, {{1, .2}, {3, .15}, {4, .15}, {5, .15}},
}

func cloakBodyType(a Appearance) int {
	// Native race enumerator 2 is Vail (0xc), 3 is DeathEater (8).
	base := [...]int{0, 4, 12, 8}[a.Race%4]
	prefix := cloakPrefix(a)
	if prefix[len(prefix)-1] != 'f' {
		base++
	}
	return base + int(a.Gender%2)*2
}

type cloakSphere struct {
	center render.V3
	radius float32
}

func cloakSpheres(out []cloakSphere, body int, world render.M4, pose []render.M4) []cloakSphere {
	for _, sphere := range cloakBodies[body] {
		if sphere.bone < len(pose) {
			center := pose[sphere.bone].Mul(world)
			out = append(out, cloakSphere{render.V3{center[12], center[13], center[14]}, sphere.radius})
		}
	}
	return out
}

type cloakStrut struct {
	a, b   int
	length float32
	bend   bool
	dir    render.V3
}

func cloakStruts(p *clothPhysics) []cloakStrut {
	var out []cloakStrut
	add := func(a, b int, bend bool) {
		if p.pins[a] && p.pins[b] {
			return
		}
		d := p.rest[b].Sub(p.rest[a])
		l := d.Len()
		if l > 1e-6 {
			out = append(out, cloakStrut{a, b, l, bend, d.Scale(1 / l)})
		}
	}
	for r := range p.rows {
		for c := range p.columns {
			i := r*p.columns + c
			if c+1 < p.columns {
				add(i, i+1, false)
			}
			if r+1 < p.rows {
				add(i, i+p.columns, false)
				if c+1 < p.columns {
					add(i, i+p.columns+1, false)
				}
				if c > 0 {
					add(i, i+p.columns-1, false)
				}
			}
			if c+2 < p.columns {
				add(i, i+2, true)
			}
			if r+2 < p.rows {
				add(i, i+2*p.columns, true)
			}
		}
	}
	return out
}

func (s *cloakProjection) projectFrame(p *clothPhysics, elapsed float32, reset bool) {
	copy(s.targets, p.positions)
	restart := reset || !s.initialized || len(s.previousSpheres) != len(s.spheres)
	if restart {
		copy(s.anchors, s.targets)
		s.previousSpheres = append(s.previousSpheres[:0], s.spheres...)
		s.lastCenter, s.lastAxis, s.lastOrigin = s.rearCenter, s.rearAxis, s.origin
		s.guideLeft = 0
		s.initialized = true
	}
	s.nextSpheres = append(s.nextSpheres[:0], s.spheres...)
	steps := max(1, int(math.Ceil(float64(elapsed*240))))
	dt := elapsed / float32(steps)
	accelerationStep := render.V3{0, -9.81, 0}.Add(s.wind.Scale(10)).Scale(dt)
	retain := 1 / (1 + 7*dt)
	turn := math.Atan2(float64(s.lastAxis.Cross(s.rearAxis)[1]), float64(s.lastAxis.Dot(s.rearAxis)))
	lift := s.rearCenter[1] - s.lastCenter[1]
	s.guideLeft = max(0, s.guideLeft-elapsed)
	if s.spinning || math.Abs(turn) > float64(1.5*elapsed) || max(lift, -lift) > 3.5*elapsed {
		s.guideLeft = .55
	}
	s.rearActive = s.guideLeft > 0
	carry := turn * float64(float32(.78)) / float64(steps)
	turnSin, turnCos := math.Sincos(carry)
	travel := render.V3{}
	if s.rearActive {
		travel[1] = lift * .88 / float32(steps)
	}
	center, back := s.rearCenter, s.rearAxis
	for step := 1; step <= steps; step++ {
		t := float32(step) / float32(steps)
		if s.rearActive {
			s.rearCenter = s.lastCenter.Add(center.Sub(s.lastCenter).Scale(t))
			n, c := math.Sincos(turn * float64(t))
			s.rearAxis = cloakYaw(s.lastAxis, float32(n), float32(c))
		}
		if carry != 0 || travel != (render.V3{}) {
			pivot := s.lastOrigin.Add(s.origin.Sub(s.lastOrigin).Scale(t))
			for i, pos := range p.positions {
				if !p.pins[i] {
					p.positions[i] = pivot.Add(cloakYaw(pos.Sub(pivot), float32(turnSin), float32(turnCos))).Add(travel)
					p.velocity[i] = cloakYaw(p.velocity[i], float32(turnSin), float32(turnCos))
				}
			}
		}
		for i, sphere := range s.nextSpheres {
			s.spheres[i].center = s.previousSpheres[i].center.Add(sphere.center.Sub(s.previousSpheres[i].center).Scale(t))
		}
		copy(s.previous, p.positions)
		for i, pos := range p.positions {
			if p.pins[i] {
				p.positions[i] = s.anchors[i].Add(s.targets[i].Sub(s.anchors[i]).Scale(t))
			} else {
				p.velocity[i] = p.velocity[i].Scale(retain).Add(accelerationStep)
				p.positions[i] = pos.Add(p.velocity[i].Scale(dt))
			}
		}
		s.updateCollarDepth(p)
		for range 6 {
			s.constrain(p.positions)
			for i, pos := range p.positions {
				if !p.pins[i] {
					p.positions[i] = s.slideOnBody(s.keepBehind(pos, i/p.columns))
				}
			}
		}
		for i, pos := range p.positions {
			if !p.pins[i] {
				corrected := pos.Sub(s.previous[i]).Scale(1 / dt)
				p.velocity[i] = p.velocity[i].Add(corrected.Sub(p.velocity[i]))
				if speed2 := p.velocity[i].Dot(p.velocity[i]); speed2 > 36 {
					p.velocity[i] = p.velocity[i].Scale(6 / float32(math.Sqrt(float64(speed2))))
				}
			}
		}
	}
	for i, pinned := range p.pins {
		if pinned {
			p.positions[i] = s.targets[i]
			s.anchors[i] = s.targets[i]
		}
	}
	s.previousSpheres = append(s.previousSpheres[:0], s.nextSpheres...)
	s.rearCenter, s.rearAxis = center, back
	s.updateCollarDepth(p)
	s.lastCenter, s.lastAxis, s.lastOrigin = center, back, s.origin

	// Body-triangle corrections only affect the rendered surface. Feeding
	// those offsets back into velocity can destabilize the next substep.
	copy(s.displayed, p.positions)
	s.surface.collide(p, s)
	if s.rearActive {
		for i, pos := range s.displayed {
			if !p.pins[i] {
				s.displayed[i] = s.keepBehind(pos, i/p.columns)
			}
		}
	}
}

func (s *cloakProjection) constrain(positions []render.V3) {
	for _, edge := range s.edges {
		a, b := positions[edge.a], positions[edge.b]
		d := b.Sub(a)
		length := d.Len()
		minimum := edge.length * .94
		maximum := edge.length / .94
		gain := float32(.85)
		if edge.bend {
			minimum = edge.length * .91
			maximum = max(length, minimum)
			gain = .55
		}
		target := max(minimum, min(length, maximum))
		if target == length {
			continue
		}
		var axis render.V3
		if length >= 1e-6 {
			axis = d.Scale(1 / length)
		} else {
			axis = transformPoint(edge.dir, s.world).Sub(s.origin).Norm()
		}
		wa, wb := s.mobility[edge.a], s.mobility[edge.b]
		shift := axis.Scale(gain * (target - length) / (wa + wb))
		positions[edge.a] = a.Sub(shift.Scale(wa))
		positions[edge.b] = b.Add(shift.Scale(wb))
	}
}

func (s *cloakProjection) slideOnBody(pos render.V3) render.V3 {
	for _, sphere := range s.spheres {
		radius := sphere.radius + .004
		delta := pos.Sub(sphere.center)
		squared := delta.Dot(delta)
		if squared >= radius*radius {
			continue
		}
		normal := s.back
		if squared > 1e-10 {
			normal = delta.Scale(1 / float32(math.Sqrt(float64(squared))))
		}
		if s.rearActive {
			if forward := normal.Dot(s.rearAxis); forward < .08 {
				normal = normal.Add(s.rearAxis.Scale(.08 - forward)).Norm()
			}
		}
		pos = sphere.center.Add(normal.Scale(radius))
	}
	pos[1] = max(min(0, s.origin[1])+.005, pos[1])
	return pos
}

func cloakYaw(v render.V3, sine, cosine float32) render.V3 {
	return render.V3{cosine*v[0] + sine*v[2], v[1], cosine*v[2] - sine*v[0]}
}

func (s *cloakProjection) updateCollarDepth(p *clothPhysics) {
	if s.rearActive {
		s.collarDepth = 0
		for i, pinned := range p.pins {
			if pinned {
				s.collarDepth = min(s.collarDepth, p.positions[i].Sub(s.rearCenter).Dot(s.rearAxis))
			}
		}
	}
}

func (s *cloakProjection) keepBehind(pos render.V3, row int) render.V3 {
	if s.rearActive {
		depth := pos.Sub(s.rearCenter).Dot(s.rearAxis)
		minimum := -.025 + s.collarDepth*max(0, 1-float32(row)/5)
		if depth < minimum {
			pos = pos.Add(s.rearAxis.Scale(minimum - depth))
		}
	}
	return pos
}

func cloakBackPlane(world render.M4, pose []render.M4) (center, back render.V3) {
	center = render.V3{world[12], world[13], world[14]}
	if len(pose) > 1 {
		pelvis := pose[1].Mul(world)
		center = render.V3{pelvis[12], pelvis[13], pelvis[14]}
	}
	back = render.V3{world[8], 0, world[10]}.Norm()
	return center, back
}

func cloakTorsoBack(world render.M4, pose []render.M4, fallback render.V3) render.V3 {
	if len(pose) > 4 {
		chest := pose[4].Mul(world)
		back := render.V3{-chest[8], 0, -chest[10]}
		if back.Dot(back) > .01 {
			return back.Norm()
		}
	}
	return fallback
}
