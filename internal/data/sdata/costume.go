package sdata

import (
	"encoding/binary"
	"fmt"
)

// CostumeParts lists the upper, hand, lower, foot and helmet MLT records.
type CostumeParts [5]uint16

// ParseCostumes reads native DualLayerClothes.SData by explicit row ID.
// GX keeps the character's own face and hair.
func ParseCostumes(raw []byte) (map[uint16]CostumeParts, error) {
	b, err := Decrypt(raw)
	if err != nil {
		return nil, err
	}
	if len(b) < 4 || (len(b)-4)%14 != 0 || uint64(binary.LittleEndian.Uint32(b)) != uint64((len(b)-4)/14) {
		return nil, fmt.Errorf("invalid DualLayerClothes.SData count or size")
	}
	out := make(map[uint16]CostumeParts, (len(b)-4)/14)
	for b = b[4:]; len(b) > 0; b = b[14:] {
		id := binary.LittleEndian.Uint16(b)
		if _, exists := out[id]; exists {
			return nil, fmt.Errorf("duplicate costume ID %d", id)
		}
		out[id] = CostumeParts{
			binary.LittleEndian.Uint16(b[2:]), binary.LittleEndian.Uint16(b[4:]),
			binary.LittleEndian.Uint16(b[6:]), binary.LittleEndian.Uint16(b[8:]),
			binary.LittleEndian.Uint16(b[12:]),
		}
	}
	return out, nil
}
