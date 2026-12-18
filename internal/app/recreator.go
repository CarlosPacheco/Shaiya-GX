package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The special blacksmiths (merchant types 15, 16 and 20, Game.exe 0x48ee58)
// offer recreation (0x4ad1d0) straight from their conversation window.

func (a *App) recreator(e *game.Entity) bool {
	if e == nil || e.NpcType != 1 || a.blacksmithUI == nil {
		return false
	}
	switch a.npcDefs[sdata.NPCKey{Type: e.NpcType, ID: e.TypeID}].MerchantType {
	case 15, 16, 20:
		return true
	}
	return false
}

func (a *App) openRecreation() {
	a.resetBlacksmith()
	a.blacksmith.npcID, a.blacksmithUI.Mode = a.shop.npcID, ui.ForgeRemake
	if !a.inventory.open {
		a.toggleInventory()
	}
}

// updateRecreator runs the page; its Cancel button ends the visit.
func (a *App) updateRecreator(in *platform.Input, w, h int) bool {
	captured := a.updateBlacksmith(in, w, h)
	if a.shop.npcID != 0 && a.blacksmithUI.Mode != ui.ForgeRemake {
		a.closeNPC()
		return true
	}
	return captured
}
