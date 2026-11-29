package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// A confirmation drawn over a window (the guild house Etin dialog over its
// NPC window, for example) owns presses on its buttons; the window behind
// must not start a frame drag.
func TestMessageBoxPressDoesNotDragWindowBehind(t *testing.T) {
	const w, h = 1024, 768
	a := inputApp()
	a.inventory.open = true
	box, err := ui.NewMessage(inputTextures{})
	if err != nil {
		t.Fatal(err)
	}
	a.house.confirmBox = box
	bx, by := box.Origin(w, h)
	a.inventoryUI.Position.Move(bx-20, by-40, w, h, ui.InventoryWidth, ui.InventoryHeight)
	press := func(x, y int) bool {
		a.finishWindowDrag()
		return a.updateWindowDrag(&platform.Input{MouseX: x, MouseY: y, Pressed: true, MouseDown: true}, w, h)
	}
	covered := 0
	for y := by; y < by+146; y += 6 {
		for x := bx; x < bx+256; x += 8 {
			box.Visible = false
			if !press(x, y) {
				continue
			}
			covered++
			box.Open("distribute", true)
			if press(x, y) {
				t.Fatalf("press at (%d,%d) on a visible message started a window drag", x, y)
			}
		}
	}
	if covered == 0 {
		t.Fatal("the window behind never offered a draggable point under the message")
	}
	box.Visible = false
	x, y := a.inventoryUI.Origin(w, h)
	if !press(x+50, y+15) {
		t.Fatal("hidden message blocked the window's own drag")
	}
	a.finishWindowDrag()
}
