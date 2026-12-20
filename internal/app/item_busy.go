package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

// itemBusyTint darkens the icon of an item that a window is holding.
var itemBusyTint = [4]float32{.35, .35, .35, 1}

// sameItem reports that a slot still holds the item a window took from it.
// Stacks shrink as they are spent, so the count is not compared.
func sameItem(a, b proto.InventoryItem) bool {
	return a.Type == b.Type && a.TypeID == b.TypeID && a.Quality == b.Quality && a.Gems == b.Gems && a.Craft == b.Craft
}

// itemBusy reports a bag item placed in the blacksmith, the Chaotic Square, the
// Transfer Cube, the emblem window, a trade, a duel wager or the personal market. It stays in its cell but cannot be handled.
func (a *App) itemBusy(key [2]uint8) bool {
	if a.state == nil {
		return false
	}
	if b := &a.blacksmith; a.shop.npcID != 0 && b.npcID == a.shop.npcID && a.blacksmithOpen() {
		for i, placed := range b.selected {
			if placed && b.keys[i] == key {
				return true
			}
		}
	}
	if c := &a.chaos; c.open && (c.square == key || c.hammer == key) {
		return true
	}
	if t := &a.transfer; t.open {
		if t.cube == key {
			return true
		}
		for i := range t.keys {
			if t.set[i] && t.keys[i] == key {
				return true
			}
		}
	}
	if e := &a.emblem; e.hasItem && e.key == key && a.emblemOpen() {
		return true
	}
	offered := func(offers []game.ExchangeOwnOffer) bool {
		for _, o := range offers {
			if o.Source == key && o.Item.Type != 0 {
				return true
			}
		}
		return false
	}
	if a.state.Exchange.Active && offered(a.state.Exchange.Own[:]) {
		return true
	}
	if a.state.Duel.Phase == game.DuelWager && offered(a.state.Duel.Own[:]) {
		return true
	}
	if v := &a.auction; v.modal == "setup" && v.source.Type != 0 && [2]uint8{v.source.Bag, v.source.Slot} == key {
		return true
	}
	if a.state.MyShop.Phase != 0 {
		for _, s := range a.state.MyShop.Slots {
			if s.Used && s.Bag == key[0] && s.Slot == key[1] {
				return true
			}
		}
	}
	return false
}
