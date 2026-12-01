package app

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

func TestMallPointerDoesNotReachWorld(t *testing.T) {
	a := inputApp()
	a.mallUI, _ = ui.NewMall(inputTextures{}, nil)
	a.mall.open = true
	a.mall.products[0] = []ui.MallProduct{{Code: "test", Name: "Product"}}
	x, y := a.mallUI.Origin(1024, 768)
	pressed := a.worldControls(&platform.Input{Pressed: true, MouseDown: true, MouseX: x + 250, MouseY: y + 106}, 1024, 768)
	released := a.worldControls(&platform.Input{Clicked: true, MouseX: x + 250, MouseY: y + 106}, 1024, 768)
	if pressed.Pressed || released.Clicked || a.mallUI.Selected != 0 {
		t.Fatal("product click leaked or was not selected")
	}
	a.worldControls(&platform.Input{Pressed: true, MouseDown: true, MouseX: x + 250, MouseY: y + 300}, 1024, 768)
	released = a.worldControls(&platform.Input{Clicked: true, MouseX: 10, MouseY: 700}, 1024, 768)
	if released.Clicked {
		t.Fatal("release outside mall leaked to world")
	}
	a.mallUI.GiftOpen = true
	gx, gy := a.mallUI.GiftOrigin(1024, 768)
	right := a.worldControls(&platform.Input{RightPressed: true, RightDown: true, MouseX: gx + 15, MouseY: gy + 80}, 1024, 768)
	if right.RightPressed || a.playerContext.open {
		t.Fatal("gift box right click leaked to world")
	}
}

func TestMallOffersPurchaseWithoutCatalogHandshake(t *testing.T) {
	a := inputApp()
	a.mallUI, _ = ui.NewMall(inputTextures{}, nil)
	a.mallConfirm, _ = ui.NewMessage(inputTextures{})
	a.mall.open = true
	a.mall.products[0] = []ui.MallProduct{{Code: "SKU", Name: "Product", Cost: 10}}
	a.mallUI.Selected = 0
	x, y := a.mallUI.Origin(1024, 768)
	click := func() {
		a.updateMall(&platform.Input{MouseX: x + ui.MallBuyX + 8, MouseY: y + 540, Pressed: true, MouseDown: true}, 1024, 768)
		a.updateMall(&platform.Input{MouseX: x + ui.MallBuyX + 8, MouseY: y + 540, Clicked: true}, 1024, 768)
	}
	click()
	if !a.mallConfirm.Visible {
		t.Fatal("native catalog did not offer purchase")
	}
}

func TestMallClaimRefusalEndsMatchingRequest(t *testing.T) {
	a := inputApp()
	gift := proto.MallStoredItem{Slot: 7, Type: 100, TypeID: 251, Count: 1}
	a.state.Mall.Stored = map[uint8]proto.MallStoredItem{gift.Slot: gift}
	a.mall.pending, a.mall.claimSlot = proto.PointStoredItemGet, gift.Slot
	refuse := func(slot, reason uint8) {
		w := proto.NewWriter(proto.GXGiftClaimRefusal)
		w.U8(slot)
		w.U8(reason)
		a.applyWorldPacket(w.Bytes())
	}

	refuse(6, proto.GiftClaimInventoryFull)
	refuse(gift.Slot, 255)
	if a.mall.pending != proto.PointStoredItemGet || len(a.state.Chat) != 0 {
		t.Fatal("unrelated or invalid refusal changed the pending claim")
	}
	refuse(gift.Slot, proto.GiftClaimInventoryFull)
	if a.mall.pending != 0 || a.state.Mall.Stored[gift.Slot] != gift || a.state.Mall.PendingClaim != nil || len(a.state.Inventory) != 0 {
		t.Fatal("refusal did not end the request without changing the gift or inventory")
	}
	if len(a.state.Chat) != 1 || a.state.Chat[0].Text != "Not enough inventory slots." {
		t.Fatal("missing inventory-full notice", a.state.Chat)
	}

	a.mall.pending = proto.PointStoredItemGet
	refuse(gift.Slot, proto.GiftClaimUnavailable)
	if a.mall.pending != 0 || len(a.state.Chat) != 2 || a.state.Chat[1].Text != "Gift failed." {
		t.Fatal("unavailable gift did not end the request", a.state.Chat)
	}
}
