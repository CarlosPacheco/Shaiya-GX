package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestCostumeEquipmentStatsAndChangeCooldown(t *testing.T) {
	s, add := forgeRuleSession(t)
	def := &db.ItemDef{Type: proto.CostumeType, TypeID: 1, Count: 1, Country: 6, Classes: [6]bool{true}, ConstStr: 4, ReqWis: 10, Server: 2}
	db.MustDefs().Items[db.ItemKey{Type: def.Type, TypeID: def.TypeID}] = def
	item := add(db.Item{Bag: 1, Slot: 1, Type: def.Type, TypeID: def.TypeID, Count: 1, CraftName: "03000000000000000000"})
	if canEquip(s.char, def, 1, s.items) || !canEquip(s.char, def, proto.CostumeSlot, s.items) {
		t.Fatal("wrong costume slot eligibility")
	}
	s.handleItemBagToBag(proto.ItemMovePacket(1, 1, 0, proto.CostumeSlot))
	if got := GetEquipmentStats(s.items).Str; got != 7 {
		t.Fatalf("costume stats = %d, want 7", got)
	}
	if _, err := recreateWithRune(&db.ItemDef{ReqVg: 201}, def, item); err != nil {
		t.Fatal("costume recreation:", err)
	}
	s.handleItemBagToBag(proto.ItemMovePacket(0, proto.CostumeSlot, 1, 1))
	if equippedItem(s.items, proto.CostumeSlot) == nil {
		t.Fatal("rapid costume change was accepted")
	}
	s.costumeChangedAt = time.Now().Add(-2 * time.Second)
	s.handleItemBagToBag(proto.ItemMovePacket(0, proto.CostumeSlot, 1, 1))
	if equippedItem(s.items, proto.CostumeSlot) != nil || GetEquipmentStats(s.items).Str != 0 {
		t.Fatal("costume or its stats remained equipped")
	}
	items, err := db.CharacterItems(s.char.ID)
	if err != nil || len(items) != 1 || items[0].Bag != 1 || items[0].Slot != 1 {
		t.Fatalf("persisted costume: %+v, %v", items, err)
	}
}
