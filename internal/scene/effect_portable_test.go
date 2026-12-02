package scene

import (
	"math"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestPortableMapEffectKeepsBothCamerasAndAdvancesOnce(t *testing.T) {
	projection := render.PerspectiveFovLH(math.Pi/4, 1, .1, 40)
	camera := func(eye render.V3) EffectCamera {
		return EffectCamera{Eye: eye, View: render.LookAtLH(eye, eye.Add(render.V3{0, 0, 1}), render.V3{0, 1, 0}), Projection: projection}
	}
	main, capture := camera(render.V3{500, 0, 0}), camera(render.V3{})
	instance := &Effect{}
	sim := PortableMapEffects{placements: []portableEffectPlacement{{
		world: render.Basis(render.V3{0, 0, 10}, render.V3{0, 0, 1}, render.V3{0, 1, 0}), radius: 1, active: instance,
	}}}
	const tick = 1.0 / 60
	sim.Prepare(tick, main, capture)
	if sim.placements[0].active != instance || instance.Time != float32(tick) {
		t.Fatalf("capture-visible emitter was not retained and stepped once: %v", instance.Time)
	}
	for _, c := range []EffectCamera{main, capture, capture} {
		if err := sim.Submit(c, func(EffectPacket) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if instance.Time != float32(tick) {
		t.Fatalf("submission advanced the emitter to %v", instance.Time)
	}
}

func TestPortableEffectOnlyClampsMirroredBillboards(t *testing.T) {
	emitter := effectEmitter{
		definition: &effect.Emitter{Unk29: 1},
		textures:   []*render.Texture{{}},
		particles:  []effectParticle{{life: 1}},
	}
	mesh := emitter
	mesh.geometry = newEffectGeometry(&effect.Mesh3DE{Vertices: []effect.MeshVertex{{UV: [2]float32{1.5, -.25}}}})
	fx := &Effect{emitters: []effectEmitter{emitter, mesh}, basis: render.Identity()}
	var count int
	err := fx.SubmitPortable(render.Identity(), func(packet EffectPacket) error {
		count++
		if packet.GeometryID == 0 {
			if !packet.Clamp || !packet.MirrorUV {
				t.Fatal("stock billboard lost its clamped, mirrored sampler")
			}
		} else if packet.Clamp || packet.MirrorUV || packet.Vertices[0].UV != [2]float32{1.5, -.25} {
			t.Fatalf("3DE must repeat its authored UVs: %+v", packet)
		}
		return nil
	})
	if err != nil || count != 2 {
		t.Fatalf("got %d packets, error %v", count, err)
	}
}
