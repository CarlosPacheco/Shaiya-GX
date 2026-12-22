package world

import (
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// A rune with a cast (Movement Rune, Party Summon Rune) is only used up when
// its cast completes: starting it announces the cast alone, and the use
// result, which starts the client's cooldown, is sent when the item is taken.
// An interrupted cast keeps the rune and leaves no cooldown.

// castingRune reports a travel rune or stone already being cast.
func (s *Session) castingRune() bool {
	return s.moveRune != nil || s.teleportRune != nil || s.teleportCast != nil || !s.summonCastEnd.IsZero()
}

// consumeCastItem takes one of the rune a completed cast was started with and
// starts its cooldown.
func (s *Session) consumeCastItem(uid int64, what string) bool {
	i := findItemByUID(s.items, uid)
	if i < 0 || s.items[i].Count == 0 {
		return false
	}
	var left db.Item
	if !s.inventoryOperation(func() { left, s.operation.err = s.consumeOne(i) }) {
		return false
	}
	if def := db.MustDefs().Item(left.Type, left.TypeID); def != nil {
		if s.itemCooldowns == nil {
			s.itemCooldowns = make(map[uint8]time.Time)
		}
		s.itemCooldowns[def.ReqIg] = time.Now()
	}
	s.send(buildUseItemResult(s.char.ID, &left), what)
	s.send(buildRemoveItem(&left, left.Count == 0), what)
	return true
}
