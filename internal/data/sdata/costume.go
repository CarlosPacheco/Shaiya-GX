package sdata

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/gameini"
)

// CostumeParts lists the upper, hand, lower, foot and helmet MLT records.
type CostumeParts [5]uint16

// ParseCostumes reads Costumes.ini: one [Costume_N] section per costume, N
// being the item Model. GX keeps the character's own face and hair.
func ParseCostumes(raw []byte) (map[uint16]CostumeParts, error) {
	file, err := gameini.Parse(raw)
	if err != nil {
		return nil, err
	}
	out := map[uint16]CostumeParts{}
	for name, keys := range file {
		number, ok := strings.CutPrefix(name, "COSTUME_")
		if !ok {
			continue
		}
		id, err := strconv.ParseUint(number, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("[%s]: the ID goes from 0 to 255", name)
		}
		var parts CostumeParts
		for i, key := range [...]string{"UPPER", "HANDS", "LOWER", "FEET", "HELMET"} {
			v, err := strconv.ParseUint(keys[key], 10, 16)
			if err != nil {
				return nil, fmt.Errorf("[%s] %s must be a number from 0 to 65535", name, key)
			}
			parts[i] = uint16(v)
		}
		out[uint16(id)] = parts
	}
	return out, nil
}
