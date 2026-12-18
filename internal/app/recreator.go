package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The special blacksmiths (merchant types 15, 16 and 20, Game.exe 0x48ee58)
// open a conversation window whose Reconstruction button leads to the
// recreation page (0x4ad1d0). The original also offers Creation there.

func (a *App) recreator(e *game.Entity) bool {
	if e == nil || e.NpcType != 1 || a.blacksmithUI == nil || a.npcTalkUI == nil {
		return false
	}
	switch a.npcDefs[sdata.NPCKey{Type: e.NpcType, ID: e.TypeID}].MerchantType {
	case 15, 16, 20:
		return true
	}
	return false
}

// recreationMenu reports the recreator's conversation window, before a choice.
func (a *App) recreationMenu(e *game.Entity) bool {
	return a.recreator(e) && a.blacksmithUI.Mode == ui.ForgeMenu
}

func (a *App) updateRecreator(in *platform.Input, w, h int) bool {
	if a.blacksmith.npcID != a.shop.npcID {
		a.resetBlacksmith()
		a.blacksmith.npcID = a.shop.npcID
	}
	if a.blacksmithUI.Mode != ui.ForgeMenu {
		return a.updateBlacksmith(in, w, h) // Cancel returns to the menu
	}
	x, y := a.npcTalkUI.Origin(w, h)
	captured := panelPointer(in, x, y, ui.NPCTalkWidth, ui.NPCTalkHeight)
	closed, reconstruct, _ := a.npcTalkUI.Update(in, w, h, false)
	switch {
	case closed || in.CloseOnEscape():
		a.closeNPC()
	case reconstruct:
		a.playUI()
		a.blacksmithUI.Mode = ui.ForgeRemake
		if !a.inventory.open {
			a.toggleInventory()
		}
	}
	return captured
}

func (a *App) drawRecreator(w, h int, e *game.Entity) {
	def := a.npcDefs[sdata.NPCKey{Type: e.NpcType, ID: e.TypeID}]
	if a.blacksmithUI.Mode != ui.ForgeMenu {
		a.drawBlacksmith(w, h, def.Name, "")
		return
	}
	greeting := 5504
	if def.MerchantType == 16 {
		greeting = 5505
	}
	a.npcTalkUI.Draw(a.sprites, a.font, w, h, def.Name, a.tr(greeting), a.tr(5509), a.msg.Get(0x14ad), false)
	if portrait := a.npcPortrait(def); portrait != nil {
		x, y := a.npcTalkUI.Origin(w, h)
		a.sprites.Draw(portrait, float32(x+7), float32(y+7), 64, 64, 0, 0, 1, 1, white)
	}
}
