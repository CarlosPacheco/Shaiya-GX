package world

import (
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/netx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func TestTradeOfferRevalidatesItem(t *testing.T) {
	item := db.Item{UID: 1, Bag: 1, Slot: 2, Type: 1, TypeID: 2, Quality: 8, Count: 3}
	offer := tradeOffer{}
	offer.items[0] = &offeredItem{Item: item, Count: 2}

	for _, tc := range []struct {
		name   string
		change func(*db.Item)
		valid  bool
	}{
		{"unchanged", func(*db.Item) {}, true},
		{"inventory move", func(i *db.Item) { i.Slot++ }, true},
		{"equipped", func(i *db.Item) { i.Bag = 0 }, false},
		{"different quality", func(i *db.Item) { i.Quality-- }, false},
		{"different gems", func(i *db.Item) { i.Gems[0]++ }, false},
		{"different craft", func(i *db.Item) { i.CraftName = "changed" }, false},
		{"insufficient quantity", func(i *db.Item) { i.Count = 1 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			current := item
			tc.change(&current)
			if got := offerValid([]db.Item{current}, &offer, 0); got != tc.valid {
				t.Fatalf("offer accepted: %t, want %t", got, tc.valid)
			}
		})
	}
}

func TestEconomyBudgetRejectsPersistentAndTradeCommands(t *testing.T) {
	s := Session{char: &db.Character{}, economy: netx.NewRateLimiter(1, 1, time.Minute)}
	if err := s.dispatch(packet.CharacterSkillBar, nil); err != nil {
		t.Fatal(err)
	}
	for _, op := range []packet.Opcode{packet.CharacterSkillBar, packet.ExchangeConfirm, 0x2203} {
		if err := s.dispatch(op, nil); err == nil {
			t.Errorf("opcode %#x accepted after exhausting its budget", op)
		}
	}
}
