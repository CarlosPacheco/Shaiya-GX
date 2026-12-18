package proto

import "github.com/Spelunkern/Shaiya-GX/internal/chaos"

// Chaotic Square: 0x0830 opens a square, 0x0831 reads one recipe and 0x0832
// synthesizes it (Shaiya Core's messages).
const (
	ChaosList      Opcode = 0x0830
	ChaosRecipe    Opcode = 0x0831
	ChaosSynthesis Opcode = 0x0832

	ChaosSucceeded = 1
	ChaosFailed    = 2
)

func ChaosListPacket(bag, slot uint8) []byte {
	w := NewWriter(ChaosList)
	w.Raw([]byte{bag, slot})
	return w.Bytes()
}

func ChaosRecipePacket(typ, typeID uint8, index uint32) []byte {
	w := NewWriter(ChaosRecipe)
	w.Raw([]byte{typ, typeID})
	w.U32(index)
	return w.Bytes()
}

// ChaosSynthesisPacket names the square, the Fortune Money, the recipe and an
// optional hammer (bag 0 is none).
func ChaosSynthesisPacket(bag, slot uint8, money, index uint32, hammerBag, hammerSlot uint8) []byte {
	w := NewWriter(ChaosSynthesis)
	w.Raw([]byte{bag, slot})
	w.U32(money)
	w.U32(index)
	w.Raw([]byte{hammerBag, hammerSlot})
	return w.Bytes()
}

// DecodeChaosList returns the products, in recipe order.
func DecodeChaosList(p []byte) ([]chaos.Item, error) {
	r := NewReader(p)
	var all [chaos.Results]chaos.Item
	for i := range all {
		all[i].Type = r.U8()
	}
	for i := range all {
		all[i].TypeID = r.U8()
	}
	r.U32() // gold per percent
	n := 0
	for n < len(all) && all[n].Type != 0 {
		n++
	}
	return all[:n], r.Err()
}

func DecodeChaosRecipe(p []byte) (chaos.Recipe, error) {
	r := NewReader(p)
	v := chaos.Recipe{Rate: int(r.U32())}
	for i := range v.Materials {
		v.Materials[i].Type = r.U8()
	}
	v.Product.Type = r.U8()
	for i := range v.Materials {
		v.Materials[i].TypeID = r.U8()
	}
	v.Product.TypeID = r.U8()
	for i := range v.Materials {
		v.Materials[i].Count = r.U8()
	}
	v.Product.Count = r.U8()
	return v, r.Err()
}
