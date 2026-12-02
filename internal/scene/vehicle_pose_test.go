package scene

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/data/model"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

func TestVehicleSeatUsesCurrentPoseBeforeDrawing(t *testing.T) {
	clip := &Clip{ani: &model.ANI{End: 30, Bones: []model.AniBone{{Parent: -1, Trans: []model.TransKey{
		{Frame: 0, T: [3]float32{0, 1, 0}},
		{Frame: 30, T: [3]float32{0, 3, 0}},
	}}}}, restLocal: []render.M4{render.Identity()}}
	c := &Character{clip: clip, World: render.Identity()}
	v := &Vehicle{CreatureActor: &CreatureActor{Character: c}, seatBone: 0}
	if got := v.Seat()[1]; got != 1 {
		t.Fatalf("initial seat height = %v", got)
	}
	first := c.finals()
	if &first[0] != &c.finals()[0] {
		t.Fatal("unchanged pose was sampled again")
	}
	c.Update(.5)
	if got := v.Seat()[1]; got != 2 {
		t.Fatalf("seat did not follow the new pose: %v", got)
	}
	v.World = render.Basis(render.V3{10, 0, 20}, render.V3{1, 0, 0}, render.V3{0, 1, 0})
	rider := render.Identity()
	rider[5] = 1.2
	mounted := v.PassengerTransform(rider)
	if pos := (render.V3{mounted[12], mounted[13], mounted[14]}); pos != (render.V3{10, 2, 20}) {
		t.Fatalf("passenger position = %v", pos)
	}
	if mounted[5] != 1.2 || mounted[8] != v.World[8] {
		t.Fatalf("passenger scale or heading changed: %v", mounted)
	}
	c.clip = &Clip{ani: &model.ANI{End: 30, Bones: []model.AniBone{{Parent: -1, Trans: []model.TransKey{{T: [3]float32{0, 4, 0}}}}}}, restLocal: []render.M4{render.Identity()}}
	if got := v.Seat()[1]; got != 4 {
		t.Fatalf("seat retained a pose from the old clip: %v", got)
	}
}
