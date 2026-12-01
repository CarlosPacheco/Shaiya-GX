package scene

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// The expected hash is the output of the original x86 cloth step (Game.exe
// EP5.4, 0x584ba0 with the SSE2 D3DX dispatch and 24-bit x87 precision) for
// this synthetic 5x10 state: ten substeps with ground clamping, body sphere
// contacts, push and wind. It covers every node position and drawn copy.
func TestClothNativeMatchesOriginalStepBitForBit(t *testing.T) {
	const cols, rows = 5, 10
	rest := make([]render.V3, cols*rows)
	for i := range rest {
		r, c := i/cols, i%cols
		rest[i] = render.V3{float32(c) * .07, 2 - float32(r)*.1, .002 * float32(c*c)}
	}
	p := newClothPhysics(rest, cols, rows, 0)
	for i := range rest {
		if i < cols {
			p.pins[i] = true
			continue
		}
		b := rest[i]
		p.positions[i] = render.V3{
			b[0] + float32((i*7)%11-5)*.004,
			b[1] + (-.01 + float32((i*3)%5-2)*.003),
			b[2] + (.015 + float32((i*5)%7-3)*.002),
		}
		p.velocity[i] = render.V3{float32((i*13)%9-4) * .4, float32((i*11)%7-3) * .3, float32((i*17)%5-2) * .2}
	}
	n := newClothNative(p, 0)
	copy(n.display, p.positions)
	pose := make([]render.M4, 6)
	for b, at := range [6]render.V3{{}, {.14, 1.55, .05}, {}, {.1, 1.3, 0}, {.14, 1.75, .03}, {0, 2.2, 0}} {
		pose[b] = render.Identity()
		pose[b][12], pose[b][13], pose[b][14] = at[0], at[1], at[2]
	}
	n.frame(render.Identity(), pose, nil, 1.18, false)
	n.push, n.wind, n.strength = render.V3{0, 0, 1}, render.V3{0, 0, 1}, .05
	n.advance(.05)

	hash := uint64(0xcbf29ce484222325)
	mix := func(v float32) {
		w := math.Float32bits(v)
		for k := range 4 {
			hash ^= uint64(w >> (8 * k) & 0xff)
			hash *= 0x100000001b3
		}
	}
	for _, table := range [][]render.V3{p.positions, n.display} {
		for _, v := range table {
			mix(v[0])
			mix(v[1])
			mix(v[2])
		}
	}
	if hash != 0xd9cda34443ec5859 {
		t.Fatalf("cloth step differs from the original: hash %#x, node 47 %v", hash, p.positions[47])
	}
}

func TestClothNativeContactsUseOnlyTheCurrentDetection(t *testing.T) {
	p := newClothPhysics([]render.V3{{.252, 1, 0}, {0, 2.252, 0}, {.5, .5, 0}, {.5, 1.5, 0}}, 2, 2, 0)
	n := newClothNative(p, 0)
	n.centers[0], n.centers[1] = render.V3{0, 1, 0}, render.V3{0, 2, 0}
	n.radii[0], n.radii[1] = .25, .25
	p.velocity[1] = render.V3{0, 1, 0}
	if state := n.detectContacts(); state != 1 {
		t.Fatalf("expected two near contacts, got state %d", state)
	}
	n.respond()
	if p.velocity[1][1] >= 0 {
		t.Fatal("second near contact never responded")
	}

	p.positions[1] = render.V3{0, 4, 0}
	p.velocity[0], p.velocity[1] = render.V3{1, 0, 0}, render.V3{3, 4, 5}
	if state := n.detectContacts(); state != 1 {
		t.Fatalf("expected one near contact, got state %d", state)
	}
	n.respond()
	if p.velocity[0][0] >= 0 || p.velocity[1] != (render.V3{3, 4, 5}) {
		t.Fatalf("response used stale contacts: %v", p.velocity)
	}

	p.positions[1] = render.V3{.1, 2, 0}
	n.push = render.V3{1, 0, 0}
	if state := n.detectContacts(); state != -1 {
		t.Fatalf("expected the inside contact to take priority, got state %d", state)
	}
	n.pushOut(1)
	if p.positions[0] != (render.V3{.252, 1, 0}) || math.Abs(float64(p.positions[1][0]-.25)) > .00001 {
		t.Fatalf("inside contact displaced the wrong nodes: %v", p.positions)
	}
}
