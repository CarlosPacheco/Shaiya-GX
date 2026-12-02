package scene

import (
	"runtime"
	"slices"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestCloakLerpBoundsContainTheSurface(t *testing.T) {
	from := []render.V3{{-2, 0, 1}, {1, 3, 0}}
	to := []render.V3{{2, -3, 0}, {-1, 2, 4}}
	c := cloakInstance{vertices: make([]render.Vertex, len(to))}
	for i, pos := range to {
		c.setClothPosition(i, pos)
	}
	targetMin, targetMax := c.min, c.max
	c.beginLerp(from, 0, 1)
	for _, now := range []float64{0, .25, .75, 1} {
		c.applyLerp(now)
		for i, v := range c.vertices {
			if want := from[i].Add(to[i].Sub(from[i]).Scale(float32(now))); v.Pos != want {
				t.Fatalf("at %g, vertex %d = %v, want %v", now, i, v.Pos, want)
			}
			for axis, value := range v.Pos {
				if value < c.min[axis] || value > c.max[axis] {
					t.Fatalf("at %g, point %v outside %v–%v", now, v.Pos, c.min, c.max)
				}
			}
		}
	}
	if c.lerping || c.min != targetMin || c.max != targetMax {
		t.Fatal("finished transition did not restore the exact target bounds")
	}
}

func TestCharacterClothBatchMatchesSerial(t *testing.T) {
	previous := runtime.GOMAXPROCS(4)
	defer runtime.GOMAXPROCS(previous)

	rest := []render.V3{{0, 1, 0}, {1, 1, 0}, {0, 0, 0}, {1, 0, 0}}
	clip := poseTestClip(2)
	geometry := &cloakGeometry{
		record:   model.CloakRecord{Columns: 2, Rows: 2},
		vertices: make([]render.Vertex, len(rest)),
	}
	for i, p := range rest {
		geometry.vertices[i] = render.Vertex{Pos: p, Normal: render.V3{0, 0, 1}}
	}
	makeActor := func(i int) *Character {
		world := render.Identity()
		world[12] = float32(i)
		cloak := &cloakInstance{geometry: geometry, physics: newClothPhysics(rest, 2, 2, i%2), vertices: slices.Clone(geometry.vertices)}
		cloak.physics.pins[0] = true
		return &Character{clip: clip, World: world, Time: float32(i) / 60, cloak: cloak}
	}
	batch := make([]*Character, 48)
	serial := make([]*Character, len(batch))
	for i := range batch {
		batch[i], serial[i] = makeActor(i), makeActor(i)
	}
	for frame := range 6 {
		for _, actors := range [][]*Character{batch, serial} {
			for i, c := range actors {
				c.World[14] = float32(frame+i) * .1
				c.Update(1.0 / 60)
			}
		}
		PrepareCharacterCloth(batch)
		for i, c := range serial {
			c.cloak.update(c.World, c.finals())
			got := batch[i].cloak
			if !got.prepared || !slices.Equal(got.vertices, c.cloak.vertices) ||
				!slices.Equal(got.physics.positions, c.cloak.physics.positions) ||
				!slices.Equal(got.physics.velocity, c.cloak.physics.velocity) {
				t.Fatalf("actor %d frame %d differs from serial cloth", i, frame)
			}
		}
	}
}

func TestCrowdClothQualityUsesProjectedSize(t *testing.T) {
	rest := []render.V3{{0, 1, 0}, {1, 1, 0}, {0, 0, 0}, {1, 0, 0}}
	vertices := make([]render.Vertex, len(rest))
	c := &Character{clip: poseTestClip(1), World: render.Identity(), cloak: &cloakInstance{
		geometry: &cloakGeometry{vertices: vertices},
		vertices: slices.Clone(vertices),
		physics:  newClothPhysics(rest, 2, 2, 0),
	}}
	c.World[14] = 60
	s := &render.Scene3D{View: render.Identity(), Proj: render.PerspectiveFovLH(.8, 1, .1, 120), ViewportH: 720}
	c.prepareCrowdCloak(s)
	firstRevision := c.cloak.version
	c.cloak.lodInterval, c.cloak.lodAt = 1.0/20, 1.0/20
	c.Update(1.0 / 60)
	c.prepareCrowdCloak(s)
	if !c.cloak.reused || c.cloak.elapsed == 0 {
		t.Fatal("small cape did not reuse the last mesh")
	}
	checkPreparedCloakRevision(t, c, firstRevision)
	c.Update(1.0 / 20)
	c.prepareCrowdCloak(s)
	if c.cloak.reused || c.cloak.elapsed != 0 {
		t.Fatal("small cape missed its scheduled update")
	}
	checkPreparedCloakRevision(t, c, firstRevision+1)
	c.Update(1.0 / 60)
	s.ClipPlane = [4]float32{0, 1, 0, 0}
	c.prepareCrowdCloak(s)
	if !c.cloak.reused || c.cloak.elapsed == 0 {
		t.Fatal("reflected crowd bypassed the small cape cadence")
	}
	s.Shadow = true
	c.prepareCrowdCloak(s)
	if c.cloak.reused || c.cloak.elapsed != 0 {
		t.Fatal("shadow capture did not use ordinary cloth updates")
	}
	s.Shadow = false
	s.ClipPlane = [4]float32{}
	c.World[14] = 5
	c.prepareCrowdCloak(s)
	c.Update(1.0 / 60)
	c.prepareCrowdCloak(s)
	if c.cloak.reused || c.cloak.elapsed != 0 {
		t.Fatal("large projected cape did not update every frame")
	}
	c.World[14] = 100
	c.prepareCrowdCloak(s)
	c.Update(1.0 / 60)
	c.prepareCrowdCloak(s)
	if c.cloak.lodInterval != 1.0/12 {
		t.Fatal("very small cape did not use the far refresh tier")
	}
}

func checkPreparedCloakRevision(t *testing.T, c *Character, want uint64) {
	t.Helper()
	c.cloak.prepared = true
	if _, got := c.PortableCloakVertices(c.World, c.finals()); got != want || c.cloak.prepared {
		t.Fatalf("portable cape revision = %d, want %d with preparation consumed", got, want)
	}
}

func TestCullCrowdCharactersMatchesSerialVisibility(t *testing.T) {
	actors := make([]*Character, 48)
	for i := range actors {
		if i%7 == 0 {
			continue
		}
		c := envelopeFixture()
		c.Time = float32(i) / 60
		c.World[12], c.World[14] = float32(i-24), 16
		actors[i] = c
	}
	for _, clip := range [][4]float32{{}, {-1, 0, 0, 0}} {
		frustum := render.ViewFrustum(render.Identity(), render.PerspectiveFovLH(.8, 1, .1, 120))
		want := slices.Clone(actors)
		for i, actor := range want {
			if actor != nil && !actor.Visible(frustum, clip) {
				want[i] = nil
			}
		}
		for _, actor := range actors {
			if actor != nil {
				actor.invalidatePose()
			}
		}
		got := slices.Clone(actors)
		CullCrowdCharacters(got, frustum, &render.Scene3D{ClipPlane: clip, HideWeaponEffects: true})
		if !slices.Equal(got, want) {
			t.Fatal("parallel culling changed visible actors or their order")
		}
	}
}

func TestCrowdVisibilitySkipsPoseForContainedEnvelope(t *testing.T) {
	c := envelopeFixture()
	c.World[14] = 48
	view := render.ViewFrustum(render.Identity(), render.PerspectiveFovLH(1.2, 1, .1, 120))
	if !c.crowdVisible(view, [4]float32{}) || c.poseReady {
		t.Fatal("actor inside the view forced exact animated bounds")
	}
	if !c.crowdVisible(view, [4]float32{0, 1, 0, 0}) || !c.poseReady {
		t.Fatal("clip-plane intersection did not refine visibility")
	}
}

func TestDistantCapeRestartsItsSolverWhenVisible(t *testing.T) {
	actor := &Character{cloak: &cloakInstance{initialized: true, lerping: true}}
	actor.SetDistantCloakHidden(true)
	actor.Update(1.0 / 60)
	if actor.CloakVisible() || !actor.HasCloak() || actor.cloak.elapsed != 0 {
		t.Fatal("hidden cape rendered, lost its equipment, or accumulated simulation time")
	}
	actor.SetDistantCloakHidden(false)
	if !actor.CloakVisible() || actor.cloak.initialized || actor.cloak.lerping {
		t.Fatal("returning cape did not reset its solver")
	}
}
