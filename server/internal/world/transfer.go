package world

import (
	"math/rand/v2"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/transfer"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// transferRoll draws 0..99.
var transferRoll = func() int { return rand.IntN(100) }

func transferGear(it db.Item, def *db.ItemDef) transfer.Gear {
	return transfer.Gear{Type: it.Type, Level: def.ReqLevel, Sockets: def.Slot, RecStats: def.Server,
		RecMax: uint16(max(def.ReqWis, 0)), Gems: it.Gems, Craft: it.CraftName}
}

// handleItemTransfer: cube, source, target and catalyst positions. The cube and
// the catalyst are spent whatever the roll; a refusal spends nothing.
func (s *Session) handleItemTransfer(p []byte) {
	done := false
	if !s.inventoryOperation(func() { done = s.planItemTransfer(p) }) || !done {
		w := packet.New(packet.Opcode(proto.ItemTransfer))
		w.U8(proto.TransferRefused)
		s.send(w.MustFinish(), "0x0811 transfer refused")
	}
}

func (s *Session) planItemTransfer(p []byte) bool {
	if len(p) < 10 || s.char == nil || s.dead || s.char.CurrentHP == 0 {
		return false
	}
	var found []db.Item
	defs := db.MustDefs()
	used := map[int64]bool{}
	held := func(at int) (db.Item, *db.ItemDef) {
		bag, slot := p[at], p[at+1]
		if !isValidItemPosition(bag, slot) {
			return db.Item{}, nil
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || s.items[i].Count == 0 || used[s.items[i].UID] {
			return db.Item{}, nil
		}
		used[s.items[i].UID] = true
		return s.items[i], defs.Item(s.items[i].Type, s.items[i].TypeID)
	}
	cube, cubeDef := held(2)
	source, sourceDef := held(4)
	target, targetDef := held(6)
	if cubeDef == nil || cube.Bag == 0 || cubeDef.Special != transfer.CubeEffect || sourceDef == nil || targetDef == nil ||
		source.Count != 1 || target.Count != 1 {
		return false
	}
	found = append(found, cube)
	bonus := 0
	if p[9] != proto.NoCatalyst {
		catalyst, def := held(8)
		if def == nil || catalyst.Bag == 0 || def.Special != transfer.CatalystEffect {
			return false
		}
		bonus, found = int(def.ReqVg), append(found, catalyst)
	}
	if transfer.Check(transferGear(source, sourceDef), transferGear(target, targetDef)) != transfer.Allowed {
		return false
	}
	before := s.maxPools()
	for _, spent := range found {
		it, err := s.consumeOne(findItemByUID(s.items, spent.UID))
		if err != nil {
			s.operation.err = err
			return false
		}
		s.send(buildUseItemResult(s.char.ID, &it), "0x050A transfer material")
	}
	chance := transfer.Chance(bonus)
	w := packet.New(packet.Opcode(proto.ItemTransfer))
	success := transferRoll() < chance
	s.log.Printf("GX Server World item transfer source=%d/%d target=%d/%d chance=%d success=%t",
		source.Type, source.TypeID, target.Type, target.TypeID, chance, success)
	if !success {
		w.U8(proto.TransferFailed)
		s.send(w.MustFinish(), "0x0811 transfer failed")
		return true
	}
	w.U8(proto.TransferSucceeded)
	target.Gems, target.CraftName = source.Gems, source.CraftName
	source.Gems, source.CraftName = [6]uint8{}, ""
	var worn []uint8
	for _, changed := range []db.Item{source, target} {
		i := findItemByUID(s.items, changed.UID)
		s.items[i] = changed
		if err := s.saveInventoryItem(&s.items[i]); err != nil {
			s.operation.err = err
			return false
		}
		w.Bytes([]byte{changed.Bag, changed.Slot})
		w.Bytes(changed.Gems[:])
		w.FixedString(changed.CraftName, 21)
		if changed.Bag == 0 {
			worn = append(worn, changed.Slot)
		}
	}
	s.persist()
	s.send(w.MustFinish(), "0x0811 transfer result")
	if len(worn) > 0 {
		s.equipmentChanged(worn)
		s.sendChangedPools(before, "item transfer")
	}
	return true
}
