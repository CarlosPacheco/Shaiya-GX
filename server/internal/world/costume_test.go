package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestCosmeticEquipmentStatsAndChangeCooldown(t *testing.T) {
	for _, tc := range []struct {
		name                      string
		itemType, slot, otherSlot uint8
	}{
		{"Pet", proto.PetType, proto.PetSlot, proto.CostumeSlot},
		{"Costume", proto.CostumeType, proto.CostumeSlot, proto.WeaponSkinSlot},
		{"WeaponSkin", proto.WeaponSkinType, proto.WeaponSkinSlot, proto.CostumeSlot},
	} {
		t.Run(tc.name, func(t *testing.T) {
			testCosmeticEquipment(t, tc.itemType, tc.slot, tc.otherSlot)
		})
	}
}

func testCosmeticEquipment(t *testing.T, itemType, slot, otherSlot uint8) {
	t.Helper()
	s, add := forgeRuleSession(t)
	def := &db.ItemDef{Type: itemType, TypeID: 1, Count: 1, Country: 6, Classes: [6]bool{true}, ConstStr: 4, ReqWis: 10, Server: 2}
	db.MustDefs().Items[db.ItemKey{Type: def.Type, TypeID: def.TypeID}] = def
	item := add(db.Item{Bag: 1, Slot: 1, Type: def.Type, TypeID: def.TypeID, Count: 1, CraftName: "03000000000000000000"})
	if canEquip(s.char, def, 1, s.items) || canEquip(s.char, def, otherSlot, s.items) || !canEquip(s.char, def, slot, s.items) {
		t.Fatal("wrong cosmetic slot eligibility")
	}
	s.handleItemBagToBag(proto.ItemMovePacket(1, 1, 0, slot))
	update, err := proto.DecodeEquipment(buildCharacterEquipment(s.char, s.items, slot)[2:])
	if err != nil || update.Slot != slot || update.Type != itemType || update.TypeID != def.TypeID {
		t.Fatalf("equipment update = %+v, %v", update, err)
	}
	if got := GetEquipmentStats(s.items).Str; got != 7 {
		t.Fatalf("cosmetic stats = %d, want 7", got)
	}
	if _, err := recreateWithRune(&db.ItemDef{ReqVg: 201}, def, item); err != nil {
		t.Fatal("cosmetic recreation:", err)
	}
	s.handleItemBagToBag(proto.ItemMovePacket(0, slot, 1, 1))
	if equippedItem(s.items, slot) == nil {
		t.Fatal("rapid cosmetic change was accepted")
	}
	s.cosmeticChangedAt = time.Now().Add(-2 * time.Second)
	s.handleItemBagToBag(proto.ItemMovePacket(0, slot, 1, 1))
	if equippedItem(s.items, slot) != nil || GetEquipmentStats(s.items).Str != 0 {
		t.Fatal("cosmetic or its stats remained equipped")
	}
	items, err := db.CharacterItems(s.char.ID)
	if err != nil || len(items) != 1 || items[0].Bag != 1 || items[0].Slot != 1 {
		t.Fatalf("persisted cosmetic: %+v, %v", items, err)
	}
}
