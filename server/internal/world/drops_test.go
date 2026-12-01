package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

func TestMobDropQuestAndGroupOverflowUseNativeGroundHeight(t *testing.T) {
	s, _ := forgeRuleSession(t)
	mapID := s.char.MapID
	t.Cleanup(func() { clearMapItems(mapID) })
	defs := db.MustDefs()
	quest := &db.ItemDef{Type: 27, TypeID: 1, Quality: 100}
	defs.Items[db.ItemKey{Type: quest.Type, TypeID: quest.TypeID}] = quest
	oldLinks := questItemLinks
	t.Cleanup(func() { questItemLinks = oldLinks })
	questItemLinks = map[[2]uint8]questItemLink{{quest.Type, quest.TypeID}: {Start: []uint16{1}}}
	defs.MobDrops[1] = []db.MobDrop{{ItemOrder: 1, Grade: 1, DropRate: 100}}
	buildDropCatalog()

	mob := &MapMob{ID: 1, MobID: 1, PosY: -12.5, def: &db.MobDef{QuestItemID: 1}}
	rewardKill(nil, s.char.ID, mapID, mob, s.log)
	ground := itemsOnMap(mapID)
	if len(ground) != 2 {
		t.Fatalf("expected loot and quest item, got %v", ground)
	}
	for _, drop := range ground {
		if drop.PosY != 0 { // CMob::GetDropPosRand: the client grounds Y 0
			t.Fatalf("item %d/%d drop height %g, want 0", drop.Item.Type, drop.Item.TypeID, drop.PosY)
		}
	}
	clearMapItems(mapID)

	p := &ConnectedPlayer{CharacterID: s.char.ID, party: &party{}}
	if drops := rollMobDrops(mapID, mob, s.char.ID, s.char.ID, []*ConnectedPlayer{p}, s.log); len(drops) != 0 {
		t.Fatalf("group item was not queued: %v", drops)
	}
	for _, slot := range freeInventorySlots(s.items) {
		s.items = append(s.items, db.Item{Bag: slot[0], Slot: slot[1], Type: 16, TypeID: 1, Count: 1})
	}
	s.applyLoot(p)
	ground = itemsOnMap(mapID)
	if len(ground) != 1 || ground[0].PosY != 0 {
		t.Fatalf("group overflow did not fall on the kill floor: %v", ground)
	}
}
