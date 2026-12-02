package scene

import (
	"os"
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/archive"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestPortableMonsterAttachmentSubmitsOriginalEmitter(t *testing.T) {
	data := os.Getenv("SHAIYA_DATA")
	if data == "" {
		t.Skip("requires original monster assets")
	}
	arc, err := archive.OpenDirectory(data)
	if err != nil {
		t.Fatal(err)
	}
	defer arc.Close()
	tex := &render.Texture{W: 32, H: 32}
	assets := NewPortableEffectAssets(arc, func(file string, _ bool) *render.Texture {
		if _, ok := arc.Lookup(file); !ok {
			return nil
		}
		return tex
	})
	mob, err := assets.BuildMonsterPose(208)
	if err != nil {
		t.Fatal(err)
	}
	mob.SetTransform(render.Basis(render.V3{10, 2, 20}, render.V3{0, 0, -1}, render.V3{0, 1, 0}))
	for range 30 {
		budget := 2
		mob.Update(1.0 / 30)
		mob.PrepareEffects(1.0/30, true, true, &budget)
	}
	var packets int
	if err := mob.SubmitEffectsPortable(render.Identity(), func(p EffectPacket) error {
		if p.Texture != tex || p.World[12] < 5 || p.World[12] > 15 {
			t.Fatalf("unbound particle in %v", p.World)
		}
		packets++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if packets == 0 {
		t.Fatalf("no portable attachment submitted: %v", assets.Missing)
	}
}
