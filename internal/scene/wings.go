package scene

import (
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// wingPlacement is one row of the original data/ExcelXml/WingPosition.xml
// (read by Game.exe 0x55e490): the skeleton bone the wings hang from, their
// rotation in degrees and their offsets. The table never changes, so GX keeps
// it in code instead of shipping the XML.
type wingPlacement struct {
	family, job, sex             uint8
	bone                         int
	rotX, rotY, rotZ             float32
	upDown, frontBack, leftRight float32
}

var wingPlacements = [...]wingPlacement{
	{0, 0, 0, 4, 170, 0, 90, 0.05, -0.18, 0},
	{0, 0, 1, 4, 170, 0, 90, 0.05, -0.11, 0},
	{0, 1, 0, 4, 170, 0, 90, 0.05, -0.18, 0},
	{0, 1, 1, 4, 170, 0, 90, 0.05, -0.11, 0},
	{0, 2, 0, 4, 0, 0, 90, 0, 0, 0},
	{0, 2, 1, 4, 0, 0, 90, 0, 0, 0},
	{0, 3, 0, 4, 0, 0, 90, 0, 0, 0},
	{0, 3, 1, 4, 0, 0, 90, 0, 0, 0},
	{0, 4, 0, 4, 0, 0, 90, 0, 0, 0},
	{0, 4, 1, 4, 0, 0, 90, 0, 0, 0},
	{0, 5, 0, 4, 168, 0, 90, 0.05, -0.14, 0},
	{0, 5, 1, 4, 168, 0, 90, 0.04, -0.11, 0},
	{1, 0, 0, 4, 0, 0, 90, 0, 0, 0},
	{1, 0, 1, 4, 0, 0, 90, 0, 0, 0},
	{1, 1, 0, 4, 0, 0, 90, 0, 0, 0},
	{1, 1, 1, 4, 0, 0, 90, 0, 0, 0},
	{1, 2, 0, 4, 180, 0, 90, -0.04, -0.12, 0},
	{1, 2, 1, 4, 175, 0, 90, 0.03, -0.12, 0},
	{1, 3, 0, 4, 180, 0, 90, -0.04, -0.12, 0},
	{1, 3, 1, 4, 175, 0, 90, 0.03, -0.12, 0},
	{1, 4, 0, 4, 183, 0, 90, 0.01, -0.13, 0},
	{1, 4, 1, 4, 175, 0, 90, 0.02, -0.1, 0},
	{1, 5, 0, 4, 0, 0, 90, 0, 0, 0},
	{1, 5, 1, 4, 0, 0, 90, 0, 0, 0},
	{2, 0, 0, 4, 0, 0, 90, 0, 0, 0},
	{2, 0, 1, 4, 0, 0, 90, 0, 0, 0},
	{2, 1, 0, 4, 0, 0, 90, 0, 0, 0},
	{2, 1, 1, 4, 0, 0, 90, 0, 0, 0},
	{2, 2, 0, 4, 180, 0, 90, 0.04, -0.12, 0},
	{2, 2, 1, 4, 173, 0, 90, 0.05, -0.11, 0},
	{2, 3, 0, 4, 0, 0, 90, 0, 0, 0},
	{2, 3, 1, 4, 0, 0, 90, 0, 0, 0},
	{2, 4, 0, 4, 178, 0, 90, 0.06, -0.11, 0},
	{2, 4, 1, 4, 175, 0, 90, 0.04, -0.11, 0},
	{2, 5, 0, 4, 178, 0, 90, 0.06, -0.11, 0},
	{2, 5, 1, 4, 175, 0, 90, 0.04, -0.11, 0},
	{3, 0, 0, 4, 192, 0, 90, 0.1, -0.19, 0},
	{3, 0, 1, 4, 165, 0, 90, 0.04, -0.17, 0},
	{3, 1, 0, 4, 192, 0, 90, 0.1, -0.19, 0},
	{3, 1, 1, 4, 165, 0, 90, 0.04, -0.17, 0},
	{3, 2, 0, 4, 0, 0, 90, 0, 0, 0},
	{3, 2, 1, 4, 0, 0, 90, 0, 0, 0},
	{3, 3, 0, 4, 185, 0, 90, 0.15, -0.14, 0},
	{3, 3, 1, 4, 170, 0, 90, 0, -0.19, 0},
	{3, 4, 0, 4, 0, 0, 90, 0, 0, 0},
	{3, 4, 1, 4, 0, 0, 90, 0, 0, 0},
	{3, 5, 0, 4, 0, 0, 90, 0, 0, 0},
	{3, 5, 1, 4, 0, 0, 90, 0, 0, 0},
}

// WingPlacement returns the table row for a race (family), class (job) and
// gender (sex).
func WingPlacement(family, job, sex uint8) (wingPlacement, bool) {
	for _, p := range wingPlacements {
		if p.family == family && p.job == job && p.sex == sex {
			return p, true
		}
	}
	return wingPlacement{}, false
}

func rotationX(degrees float32) render.M4 {
	s, c := math.Sincos(float64(degrees) * math.Pi / 180)
	sn, cs := float32(s), float32(c)
	return render.M4{1, 0, 0, 0, 0, cs, sn, 0, 0, -sn, cs, 0, 0, 0, 0, 1}
}

func rotationY(degrees float32) render.M4 {
	s, c := math.Sincos(float64(degrees) * math.Pi / 180)
	sn, cs := float32(s), float32(c)
	return render.M4{cs, 0, -sn, 0, 0, 1, 0, 0, sn, 0, cs, 0, 0, 0, 0, 1}
}

func rotationZ(degrees float32) render.M4 {
	s, c := math.Sincos(float64(degrees) * math.Pi / 180)
	sn, cs := float32(s), float32(c)
	return render.M4{cs, sn, 0, 0, -sn, cs, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
}

// WingMatrix is the wing world matrix for a posed character: the table's
// offsets and rotations, then the character's bone pose and world transform
// (Game.exe 0x43aed0 composes offsets * RotX * RotY * RotZ * bone * world).
func WingMatrix(c *Character, wing *CreatureActor, family, job, sex uint8) (render.M4, bool) {
	if c == nil {
		return render.M4{}, false
	}
	p, ok := WingPlacement(family, job, sex)
	if !ok {
		return render.M4{}, false
	}
	finals := c.finals()
	if p.bone < 0 || p.bone >= len(finals) {
		return render.M4{}, false
	}
	offset := render.Identity()
	offset[12], offset[13], offset[14] = p.leftRight, p.upDown, p.frontBack
	m := offset.Mul(rotationX(p.rotX)).Mul(rotationY(p.rotY)).Mul(rotationZ(p.rotZ))
	// The wing's frontal face must look back: turn it half a turn in place
	// around the character's vertical axis through its own origin.
	full := m.Mul(finals[p.bone])
	pv := wing.wingPivot
	cx := pv[0]*full[0] + pv[1]*full[4] + pv[2]*full[8] + full[12]
	cz := pv[0]*full[2] + pv[1]*full[6] + pv[2]*full[10] + full[14]
	turn := render.Identity()
	turn[12], turn[14] = -cx, -cz
	turn = turn.Mul(rotationY(180))
	back := render.Identity()
	back[12], back[14] = cx, cz
	return full.Mul(turn).Mul(back).Mul(c.World), true
}

// WingVisual returns record id of Character/Wing/wing.MON. The item Model byte
// is that record's index; meshes, textures and clips load from the same folder.
func (s *Assets) WingVisual(id uint8) (model.Creature, bool) {
	if !s.wingsLoaded {
		s.wingsLoaded = true
		if b, err := s.Arc.ReadFile("Character/Wing/wing.MON"); err == nil {
			s.wingVisuals, _ = model.ParseMON(b)
		}
	}
	if id == 0 || int(id) >= len(s.wingVisuals) {
		return model.Creature{}, false
	}
	return s.wingVisuals[id], true
}

// BuildWing builds the wings of wing.MON record id. The record's Height is a
// uniform scale where 1 leaves the authored size unchanged.
func (s *Assets) BuildWing(id uint8) *CreatureActor {
	visual, ok := s.WingVisual(id)
	if !ok || len(visual.Parts) == 0 {
		return nil
	}
	actor, err := s.newCreaturePose("Character/Wing", visual, visual.Name)
	if err != nil {
		return nil
	}
	actor.visualScale = PetScale(visual)
	if err := s.loadCreatureParts(actor); err != nil || len(actor.parts) == 0 {
		return nil
	}
	for _, part := range actor.parts {
		if part.tex == nil || part.mesh.Count == 0 {
			return nil
		}
		part.twoSided = true
	}
	actor.World = render.Identity()
	if lo, hi, ok := actor.WorldBounds(); ok {
		actor.wingPivot = lo.Add(hi).Scale(.5)
	}
	return actor
}
