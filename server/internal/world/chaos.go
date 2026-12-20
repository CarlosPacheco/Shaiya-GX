package world

import (
	"errors"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/Spelunkern/Shaiya-GX/internal/chaos"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// chaosBook is ChaoticSquare.ini, loaded once at boot.
var chaosBook chaos.Book

// chaosRoll draws 100..10000, as Shaiya Core does.
var chaosRoll = func() int { return chaos.MinRate + rand.IntN(chaos.FullRate-chaos.MinRate+1) }

func loadChaos(log *logx.Logger) error {
	f, err := os.Open(filepath.Join(gameDataDir(), chaos.FileName))
	if errors.Is(err, fs.ErrNotExist) {
		chaosBook = nil
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if chaosBook, err = chaos.Read(f); err != nil {
		return err
	}
	log.Printf("GX Server World loaded %s squares=%d", chaos.FileName, len(chaosBook))
	return nil
}

// chaoticSquare is the recipes of the square held in a bag slot.
func (s *Session) chaoticSquare(bag, slot uint8) []chaos.Recipe {
	i := findItem(s.items, bag, slot)
	if bag == 0 || i < 0 || s.items[i].Count == 0 {
		return nil
	}
	it := s.items[i]
	def := db.MustDefs().Item(it.Type, it.TypeID)
	if def == nil || def.Special != chaos.SquareEffect {
		return nil
	}
	return chaosBook[int(it.Type)*1000+int(it.TypeID)]
}

// handleChaosList opens the square: its products in recipe order.
func (s *Session) handleChaosList(p []byte) {
	if len(p) < 4 || s.char == nil {
		return
	}
	recipes := s.chaoticSquare(p[2], p[3])
	if recipes == nil {
		return
	}
	s.chaosSquare = [2]uint8{p[2], p[3]}
	s.chaosSquareUID = s.items[findItem(s.items, p[2], p[3])].UID
	var types, ids [chaos.Results]byte
	for i, r := range recipes {
		types[i], ids[i] = r.Product.Type, r.Product.TypeID
	}
	w := packet.New(packet.Opcode(proto.ChaosList))
	w.Bytes(types[:])
	w.Bytes(ids[:])
	w.U32(chaos.GoldPerPercent)
	s.send(w.MustFinish(), "0x0830 chaotic square")
}

// handleChaosRecipe: product type and id, recipe index.
func (s *Session) handleChaosRecipe(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	recipes := s.chaoticSquare(s.chaosSquare[0], s.chaosSquare[1])
	req := proto.NewReader(p)
	typ, id, n := req.U8(), req.U8(), int(req.U32())
	if req.Err() != nil || n < 0 || n >= len(recipes) || recipes[n].Product.Type != typ || recipes[n].Product.TypeID != id {
		return
	}
	r := recipes[n]
	var types, ids, counts [chaos.Cells]byte
	for i, m := range r.Materials {
		types[i], ids[i], counts[i] = m.Type, m.TypeID, m.Count
	}
	w := packet.New(packet.Opcode(proto.ChaosRecipe))
	w.U32(uint32(r.Rate))
	w.Bytes(types[:])
	w.U8(r.Product.Type)
	w.Bytes(ids[:])
	w.U8(r.Product.TypeID)
	w.Bytes(counts[:])
	w.U8(r.Product.Count)
	s.send(w.MustFinish(), "0x0831 chaotic square recipe")
}

func buildChaosResult(result uint8) []byte {
	w := packet.New(packet.Opcode(proto.ChaosSynthesis))
	w.U8(result)
	return w.MustFinish()
}

// handleChaosSynthesis: square bag/slot, Fortune Money, recipe index, hammer
// bag/slot. The square, the hammer, the money and the materials are spent
// whatever the roll; nothing is spent on a refusal (result 0).
func (s *Session) handleChaosSynthesis(p []byte) {
	done := false
	if !s.inventoryOperation(func() { done = s.planChaosSynthesis(p) }) || !done {
		s.send(buildChaosResult(0), "0x0832 chaotic square refused")
	}
}

func (s *Session) planChaosSynthesis(p []byte) bool {
	r := proto.NewReader(p)
	bag, slot, money, index, hBag, hSlot := r.U8(), r.U8(), r.U32(), int(r.U32()), r.U8(), r.U8()
	if r.Err() != nil || s.char == nil {
		return false
	}
	recipes := s.chaoticSquare(bag, slot)
	if index < 0 || index >= len(recipes) || money > s.char.Money {
		return false
	}
	// Only the square that was opened: another one moved onto its slot is kept.
	if s.items[findItem(s.items, bag, slot)].UID != s.chaosSquareUID {
		return false
	}
	recipe := recipes[index]
	product := db.MustDefs().Item(recipe.Product.Type, recipe.Product.TypeID)
	if product == nil {
		return false
	}
	// Every check comes before the first change.
	spend := []int64{s.items[findItem(s.items, bag, slot)].UID}
	rate := recipe.Rate
	if hBag != 0 {
		i := findItem(s.items, hBag, hSlot)
		if i < 0 || s.items[i].Count == 0 || s.items[i].UID == spend[0] {
			return false
		}
		def := db.MustDefs().Item(s.items[i].Type, s.items[i].TypeID)
		if def == nil || def.Special != chaos.HammerEffect {
			return false
		}
		rate += int(def.ReqVg) * chaos.MinRate
		spend = append(spend, s.items[i].UID)
	}
	reserved := map[int64]int{}
	for _, uid := range spend {
		reserved[uid]++
	}
	for item, need := range recipe.Need() {
		for _, it := range s.items {
			if it.Bag != 0 && it.Type == item[0] && it.TypeID == item[1] {
				n := min(need, int(it.Count)-reserved[it.UID])
				for range max(n, 0) {
					spend = append(spend, it.UID)
				}
				need -= max(n, 0)
			}
		}
		if need > 0 {
			return false
		}
	}
	touched := map[int64]db.Item{}
	var order []int64
	for _, uid := range spend {
		it, err := s.consumeOne(findItemByUID(s.items, uid))
		if err != nil {
			s.operation.err = err
			return false
		}
		if _, ok := touched[uid]; !ok {
			order = append(order, uid)
		}
		touched[uid] = it
	}
	// The product must fit before the roll, or a full bag would keep only
	// the failures.
	tpl := db.Item{Type: product.Type, TypeID: product.TypeID, Quality: product.Quality, MakeType: "G"}
	room := append([]db.Item(nil), s.items...)
	if _, left := planGiveItem(&room, &tpl, uint16(recipe.Product.Count), product.MaxStack()); left != 0 {
		s.operation.err = errors.New("no room for the synthesis product")
		return false
	}
	for _, uid := range order {
		it := touched[uid]
		s.send(buildUseItemResult(s.char.ID, &it), "0x050A synthesis material")
	}
	bonus, cost := chaos.MoneyBonus(money)
	if cost != 0 {
		s.char.Money -= cost
		s.send(buildSetMoney(s.char.Money), "0x0213 fortune money")
	}
	rate += bonus
	result := uint8(proto.ChaosFailed)
	if rate >= chaos.FullRate || chaosRoll() <= rate {
		result = proto.ChaosSucceeded
		packets, _, err := s.giveItem(&tpl, uint16(recipe.Product.Count), product.MaxStack())
		if err != nil {
			s.operation.err = err
			return false
		}
		for _, p := range packets {
			s.send(p, "0x0205 synthesis product")
		}
	}
	s.log.Printf("GX Server World synthesis product=%d/%d rate=%d result=%d", product.Type, product.TypeID, rate, result)
	s.send(buildChaosResult(result), "0x0832 chaotic square result")
	return true
}
