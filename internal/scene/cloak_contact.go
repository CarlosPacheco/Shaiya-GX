package scene

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// The contact setup depends on the equipped meshes and cloth grid. The
// animated contour is rebuilt on simulation updates for either grid.
type cloakContact struct {
	bones []cloakContactBone
	pins  [2]model.CloakPin
	folds []cloakFoldLink
}

type cloakContactBone struct {
	index  int
	center render.V3
	axes   [3]render.V3
}

type cloakFoldLink struct {
	a, b    int
	minimum float32
	dir     render.V3
}

func newCloakContact(p *clothPhysics, pins []model.CloakPin, parts []*skinPart) *cloakContact {
	// Mode 1 can become unstable with the post-step contact projection.
	if p.mode != 0 {
		return nil
	}
	contact := &cloakContact{}
	for _, part := range parts {
		if !part.bodyForCloth {
			continue
		}
		for bone, box := range part.bounds {
			if !box.used || bone >= len(part.bones) {
				continue
			}
			bind := part.bones[bone]
			half := box.max.Sub(box.min).Scale(.5)
			entry := cloakContactBone{index: bone, center: transformPoint(box.min.Add(half), bind)}
			for axis, size := range half {
				row := 4 * axis
				entry.axes[axis] = render.V3{bind[row], bind[row+1], bind[row+2]}.Scale(size)
			}
			contact.bones = append(contact.bones, entry)
		}
	}
	if len(contact.bones) == 0 {
		return nil
	}
	if len(pins) > 0 {
		left, right := pins[0], pins[0]
		for _, pin := range pins[1:] {
			x := p.rest[pin.Vertex][0]
			if x < p.rest[left.Vertex][0] {
				left = pin
			}
			if x > p.rest[right.Vertex][0] {
				right = pin
			}
		}
		contact.pins = [2]model.CloakPin{left, right}
	}
	contact.folds = newCloakFoldLinks(p)
	return contact
}

func newCloakFoldLinks(p *clothPhysics) []cloakFoldLink {
	var folds []cloakFoldLink
	add := func(a, b int) {
		if p.pins[a] && p.pins[b] {
			return
		}
		delta := p.rest[b].Sub(p.rest[a])
		if length := delta.Len(); length > 1e-6 {
			folds = append(folds, cloakFoldLink{a, b, .91 * length, delta.Scale(1 / length)})
		}
	}
	for row := range p.rows {
		for col := range p.columns {
			i := row*p.columns + col
			if col+2 < p.columns {
				add(i, i+2)
			}
			if row+2 < p.rows {
				add(i, i+2*p.columns)
			}
		}
	}
	return folds
}

func (c *cloakContact) rearDirection(world render.M4, pose []render.M4) render.V3 {
	left, right := c.pins[0], c.pins[1]
	if left.Vertex != right.Vertex && left.Bone < len(pose) && right.Bone < len(pose) {
		a := transformPoint(transformPoint(render.V3(left.Offset), pose[left.Bone]), world)
		b := transformPoint(transformPoint(render.V3(right.Offset), pose[right.Bone]), world)
		rear := b.Sub(a).Cross(render.V3{0, 1, 0})
		if rear.Dot(rear) > .0001 {
			return rear.Norm()
		}
	}
	return render.V3{world[8], 0, world[10]}.Norm()
}

func cloakAxisInModel(matrix render.M4, axis render.V3) render.V3 {
	return render.V3{
		render.V3{matrix[0], matrix[1], matrix[2]}.Dot(axis),
		render.V3{matrix[4], matrix[5], matrix[6]}.Dot(axis),
		render.V3{matrix[8], matrix[9], matrix[10]}.Dot(axis),
	}
}

func (c *cloakContact) apply(p *clothPhysics, world render.M4, pose []render.M4, folds []cloakFoldLink) {
	origin := render.V3{world[12], world[13], world[14]}
	center := origin
	if len(pose) > 1 {
		pelvis := pose[1].Mul(world)
		center = render.V3{pelvis[12], pelvis[13], pelvis[14]}
	}
	rear := c.rearDirection(world, pose)
	if rear == (render.V3{}) {
		return
	}
	side := render.V3{rear[2], 0, -rear[0]}
	up := render.V3{world[1], world[5], world[9]}
	sideInModel, rearInModel := cloakAxisInModel(world, side), cloakAxisInModel(world, rear)
	base := center[1] - 1.125
	fromCenter := origin.Sub(center)
	baseSide, baseDepth, baseHeight := fromCenter.Dot(side), fromCenter.Dot(rear), origin[1]-base
	var contour cloakContactContour
	for y := range contour {
		for x := range contour[y] {
			contour[y][x] = cloakContactClearance
		}
	}
	for _, bone := range c.bones {
		if bone.index >= len(pose) {
			continue
		}
		m := pose[bone.index]
		translation := render.V3{m[12], m[13], m[14]}
		s, u, r := cloakAxisInModel(m, sideInModel), cloakAxisInModel(m, up), cloakAxisInModel(m, rearInModel)
		x := baseSide + translation.Dot(sideInModel) + bone.center.Dot(s)
		y := baseHeight + translation.Dot(up) + bone.center.Dot(u)
		z := baseDepth + translation.Dot(rearInModel) + bone.center.Dot(r)
		contour.add(s, u, r, bone.axes, x, y, z)
	}
	contour.coverFlanks()

	limitCloakFolds(p, world, origin, folds)
	pinDepth := float32(0)
	for i, pinned := range p.pins {
		if pinned {
			pinDepth = min(pinDepth, p.positions[i].Sub(center).Dot(rear))
		}
	}
	pinDepth -= .025
	const contactWidth = float32(.025)
	for i, point := range p.positions {
		if p.pins[i] {
			continue
		}
		lateral := (point[0]-center[0])*rear[2] - (point[2]-center[2])*rear[0]
		minimum := contour.at(lateral, point[1]-base)
		if i < p.columns {
			// The collar follows its anchors before the full body contour.
			minimum += pinDepth - minimum
		}
		gap := minimum - point.Sub(center).Dot(rear)
		if gap <= -contactWidth {
			continue
		}
		blend := min(1, (gap+contactWidth)*(1/(2*contactWidth)))
		shift := gap
		if gap < contactWidth {
			shift = (gap + contactWidth) * blend * .5
		}
		p.positions[i] = point.Add(rear.Scale(shift))
		inward := min(0, p.velocity[i].Dot(rear))
		p.velocity[i] = p.velocity[i].Sub(rear.Scale(inward * blend))
	}
}

// Second-neighbor limits open sharp folds a little before contact is applied.
// This is one bounded pass after GX's original spring integration.
func limitCloakFolds(p *clothPhysics, world render.M4, origin render.V3, folds []cloakFoldLink) {
	for _, link := range folds {
		a, b := p.positions[link.a], p.positions[link.b]
		delta := b.Sub(a)
		if delta.Dot(delta) >= link.minimum*link.minimum {
			continue
		}
		length := delta.Len()
		axis := delta.Scale(1 / max(length, 1e-6))
		if length < 1e-6 {
			axis = transformPoint(link.dir, world).Sub(origin).Norm()
		}
		shift := axis.Scale(min(.008, (link.minimum-length)*.40))
		if !p.pins[link.a] && !p.pins[link.b] {
			shift = shift.Scale(.5)
		}
		if !p.pins[link.a] {
			p.positions[link.a] = a.Add(shift.Scale(-1))
		}
		if !p.pins[link.b] {
			p.positions[link.b] = b.Add(shift)
		}
	}
}
