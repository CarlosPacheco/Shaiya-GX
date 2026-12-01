package world

import (
	"testing"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
)

// besideMerchant puts a shop NPC next to the session and talks to it.
func besideMerchant(t *testing.T, s *Session) {
	t.Helper()
	sh := shard(s.char.MapID)
	sh.mu.Lock()
	id := uint32(970000 + len(sh.entities.NPCs))
	sh.entities.NPCs = append(sh.entities.NPCs, MapNpc{ID: id, Type: npcTypeShop, TypeID: 1, PosX: s.char.PosX + 2, PosZ: s.char.PosZ})
	sh.mu.Unlock()
	t.Cleanup(func() {
		sh.mu.Lock()
		defer sh.mu.Unlock()
		for i, n := range sh.entities.NPCs {
			if n.ID == id {
				sh.entities.NPCs = append(sh.entities.NPCs[:i], sh.entities.NPCs[i+1:]...)
				break
			}
		}
	})
	s.usingNpc = id
}

// apCardSession is a seller with an account and cards of the given ReqVg.
func apCardSession(t *testing.T, reqVg int16, points int64) (*Session, <-chan []byte, db.Item) {
	t.Helper()
	fixture, add := forgeRuleSession(t)
	db.MustDefs().Items[db.ItemKey{Type: 100, TypeID: 252}] = &db.ItemDef{Type: 100, TypeID: 252, Count: 255, Special: specialAPCard, ReqVg: reqVg, Sell: 3}
	card := add(db.Item{Bag: 1, Slot: 0, Type: 100, TypeID: 252, Count: 5})
	s, wire := gmWireSession(t, *fixture.char, false)
	s.items = fixture.items
	pool, _ := db.Pool(db.GameData)
	var uid int32
	if err := pool.QueryRow("SELECT UserUID FROM PS_GameData_Chars WHERE CharID=?", s.char.ID).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	s.accountID = uint32(uid)
	if _, err := pool.Exec("UPDATE PS_UserData_Users_Master SET Point=? WHERE UserUID=?", points, uid); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { pool.Exec("DELETE FROM PS_GameData_PointLog WHERE UserUID=?", uid) })
	return s, wire, card
}

func TestAPCardSaleCreditsPointsAndGoldOnce(t *testing.T) {
	s, wire, card := apCardSession(t, 3, 50)
	besideMerchant(t, s)
	money := s.char.Money
	s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 4))
	r, err := proto.DecodeShopResult(waitWorldPacket(t, wire, proto.ShopSell))
	if err != nil || r.Result != 0 || r.Count != 1 || r.Money != money+12 {
		t.Fatalf("sale = %+v, %v", r, err)
	}
	waitWorldPacket(t, wire, proto.Opcode(0x2605))
	credited, err := proto.DecodeU32(waitWorldPacket(t, wire, proto.GXAPCardCredit))
	if err != nil || credited != 4000 {
		t.Fatalf("credit notice = %d, %v", credited, err)
	}
	if points, err := db.Points(s.accountID); err != nil || points != 4050 || s.points != 4050 {
		t.Fatalf("points = %d (session %d), %v", points, s.points, err)
	}
	pool, _ := db.Pool(db.GameData)
	var logged, remain int64
	if err := pool.QueryRow("SELECT UsePoint, RemainPoint FROM PS_GameData_PointLog WHERE UserUID=? AND UseType=?", int32(s.accountID), db.PointLogAPCard).Scan(&logged, &remain); err != nil || logged != 4000 || remain != 4050 {
		t.Fatalf("point log = %d/%d, %v", logged, remain, err)
	}
	// A second sale of the four cards already sold finds no stack.
	s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 4))
	if points, _ := db.Points(s.accountID); points != 4050 {
		t.Fatal("cards credited twice", points)
	}
}

func TestAPCardSaleRefusals(t *testing.T) {
	t.Run("away from a merchant", func(t *testing.T) {
		s, _, card := apCardSession(t, 1, 0)
		s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 1))
		if points, _ := db.Points(s.accountID); points != 0 || len(s.items) != 1 {
			t.Fatal("sold without a merchant")
		}
	})
	t.Run("invalid ReqVg", func(t *testing.T) {
		s, _, card := apCardSession(t, 5, 0)
		besideMerchant(t, s)
		s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 1))
		if points, _ := db.Points(s.accountID); points != 0 || s.items[0].Count != 5 {
			t.Fatal("invalid AP card sold")
		}
	})
	t.Run("balance limit", func(t *testing.T) {
		s, wire, card := apCardSession(t, 4, db.MaxPoints-5)
		besideMerchant(t, s)
		s.handleShopSell(proto.ShopSellPacket(card.Bag, card.Slot, 1))
		r, err := proto.DecodeShopResult(waitWorldPacket(t, wire, proto.ShopSell))
		stored, _ := db.CharacterItems(s.char.ID)
		if err != nil || r.Result != 1 || len(stored) != 1 || stored[0].Count != 5 || s.items[0].Count != 5 {
			t.Fatalf("over-limit sale = %+v %v stored %v", r, err, stored)
		}
		if points, _ := db.Points(s.accountID); points != db.MaxPoints-5 {
			t.Fatal("balance changed", points)
		}
	})
}
