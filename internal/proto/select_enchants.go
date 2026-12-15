package proto

import "fmt"

// GXSelectEnchants carries the weapon enchant levels of the character list,
// which the original slot frame has no room for: main and off hand per slot.
const GXSelectEnchants Opcode = 0x7F34

// SelectEnchants is indexed by character slot, then main and off hand.
type SelectEnchants [8][2]uint8

func SelectEnchantsPacket(v SelectEnchants) []byte {
	w := NewWriter(GXSelectEnchants)
	for _, hands := range v {
		w.U8(hands[0])
		w.U8(hands[1])
	}
	return w.Bytes()
}

func DecodeSelectEnchants(p []byte) (v SelectEnchants, err error) {
	if len(p) != 2+len(v)*2 || Op(p) != GXSelectEnchants {
		return v, fmt.Errorf("invalid selection enchants")
	}
	for slot := range v {
		for hand := range v[slot] {
			if level := p[2+slot*2+hand]; level < 50 {
				v[slot][hand] = level
			}
		}
	}
	return v, nil
}
