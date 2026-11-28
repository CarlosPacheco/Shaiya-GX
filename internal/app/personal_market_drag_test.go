package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// Pressing a market control must reach the control; only blank frame drags.
func TestPersonalMarketControlsNeverStartAWindowDrag(t *testing.T) {
	const w, h = 1024, 768
	for _, buyer := range []bool{false, true} {
		a := inputApp()
		a.personalMarketUI, _ = ui.NewPersonalMarket(inputTextures{})
		if buyer {
			a.state.ShopView.Open, a.state.ShopView.Seller = true, 42
		} else {
			a.state.MyShop.Phase = proto.MyShopSetup
		}
		// A previous frame placed the buttons.
		a.personalMarketUI.Update(&platform.Input{}, w, h, false, buyer)
		x, y := a.personalMarketUI.Origin(w, h)
		cx, cy := ui.PersonalMarketCell(5)
		controls := [][2]int{{cx + 4, cy + 4}, {130, 360}, {170, 10}} // a cell, Cancel, close
		if !buyer {
			controls = append(controls, [2]int{30, 73}, [2]int{30, 360}) // message, Open Market
		}
		for _, c := range controls {
			a.finishWindowDrag()
			a.updateWindowDrag(&platform.Input{MouseX: x + c[0], MouseY: y + c[1], Pressed: true, MouseDown: true}, w, h)
			if a.windowDrag.position != nil {
				t.Fatalf("buyer=%v: control at (%d,%d) started a window drag", buyer, c[0], c[1])
			}
		}
		a.updateWindowDrag(&platform.Input{MouseX: x + 100, MouseY: y + 33, Pressed: true, MouseDown: true}, w, h)
		if a.windowDrag.position != &a.personalMarketUI.Position {
			t.Fatalf("buyer=%v: the blank frame did not drag the market window", buyer)
		}
	}
}
