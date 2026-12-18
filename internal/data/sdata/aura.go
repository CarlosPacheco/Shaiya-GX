package sdata

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/gameini"
)

// ParseAuras reads Auras.ini: one [Aura_N] section per aura, N being the item
// Model, whose Effect key names an EFT file of the client's Effect folder.
func ParseAuras(raw []byte) (map[uint8]string, error) {
	file, err := gameini.Parse(raw)
	if err != nil {
		return nil, err
	}
	out := map[uint8]string{}
	for name, keys := range file {
		number, ok := strings.CutPrefix(name, "AURA_")
		if !ok {
			continue
		}
		id, err := strconv.ParseUint(number, 10, 8)
		if err != nil {
			return nil, fmt.Errorf("[%s]: the ID goes from 0 to 255", name)
		}
		effect := strings.TrimSpace(keys["EFFECT"])
		if effect == "" || path.Base(effect) != effect || !strings.EqualFold(path.Ext(effect), ".eft") {
			return nil, fmt.Errorf("[%s] Effect must be an .eft file name", name)
		}
		out[uint8(id)] = effect
	}
	return out, nil
}
