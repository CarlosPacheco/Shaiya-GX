// Package synergy reads SetItem.ini, the item set bonuses shared by the server
// and the client's tooltips. Each set lists its own pieces.
package synergy

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/gameini"
)

const (
	FileName = "SetItem.ini"
	MaxSets  = 200
	MaxTiers = 13
)

// Bonus columns, in the order of Keys.
const (
	Str = iota
	Dex
	Rec
	Int
	Wis
	Luc
	HP
	MP
	SP
	AtkMelee
	AtkRanged
	AtkMagic
	DefMelee
	DefRanged
	DefMagic
	Stats
)

// Keys are the INI names of the bonus columns.
var Keys = [Stats]string{"STR", "DEX", "REC", "INT", "WIS", "LUC", "HP", "MP", "SP",
	"AtkFL", "AtkSH", "AtkMG", "DefFL", "DefSH", "DefMG"}

// Bonus is what one tier grants; tiers state totals, they do not add up.
type Bonus [Stats]uint16

// Set is one item set. Tiers[n-1] applies with n pieces equipped. Name and
// Items (item ids, type*1000+typeid) are GX keys in [SetItem_N].
type Set struct {
	Name  string
	Items []uint32
	Tiers [MaxTiers]Bonus
}

// Members maps each piece to its set.
func (c Catalog) Members() map[uint32]uint16 {
	out := map[uint32]uint16{}
	for id, set := range c {
		for _, item := range set.Items {
			out[item] = id
		}
	}
	return out
}

type Catalog map[uint16]*Set

// Active is the bonus for equipped pieces: the highest defined tier at or below
// that count. More pieces than there are tiers grants nothing, as originally.
func (s *Set) Active(equipped int) (Bonus, bool) {
	if s == nil || equipped > MaxTiers {
		return Bonus{}, false
	}
	for i := equipped - 1; i >= 0; i-- {
		if s.Tiers[i] != (Bonus{}) {
			return s.Tiers[i], true
		}
	}
	return Bonus{}, false
}

// Parse reads the original dialect. Sets without any bonus are omitted, and a
// piece belongs to one set only.
func Parse(raw []byte) (Catalog, error) {
	f, err := gameini.Parse(raw)
	if err != nil {
		return nil, err
	}
	number := func(section, key string, limit int) (int, error) {
		text := f[section][strings.ToUpper(key)]
		if text == "" {
			return 0, nil
		}
		n, err := strconv.Atoi(text)
		if err != nil || n < 0 || n > limit {
			return 0, fmt.Errorf("[%s] %s must be a number from 0 to %d", section, key, limit)
		}
		return n, nil
	}
	main := strings.ToUpper(f["SETITEM_STRING"]["MAINSTRING"])
	sub := strings.ToUpper(f["SETITEM_STRING"]["SUBSTRING"])
	out := Catalog{}
	if main == "" || sub == "" {
		return out, nil
	}
	sets, err := number("SETITEM_MAX", "SetItem_Max", MaxSets)
	if err != nil {
		return nil, err
	}
	tiers, err := number("SETITEM_MAX", "Effect_Max", MaxTiers)
	if err != nil {
		return nil, err
	}
	owner := map[uint32]int{}
	for id := 1; id <= sets; id++ {
		set := &Set{Name: f[fmt.Sprintf("%s_%d", main, id)]["NAME"]}
		used := false
		for _, text := range strings.Split(f[fmt.Sprintf("%s_%d", main, id)]["ITEMS"], ",") {
			if text = strings.TrimSpace(text); text == "" {
				continue
			}
			item, err := strconv.Atoi(text)
			if err != nil || item/1000 < 1 || item/1000 > 255 || item%1000 < 1 || item%1000 > 255 {
				return nil, fmt.Errorf("[%s_%d] Items: %q is not an item id", main, id, text)
			}
			if other, taken := owner[uint32(item)]; taken {
				return nil, fmt.Errorf("item %d is listed in sets %d and %d", item, other, id)
			}
			owner[uint32(item)] = id
			set.Items = append(set.Items, uint32(item))
		}
		for i := range tiers {
			section := fmt.Sprintf("%s_%d_%s_%d", main, id, sub, i+1)
			for k, key := range Keys {
				n, err := number(section, key, 0xffff)
				if err != nil {
					return nil, err
				}
				set.Tiers[i][k] = uint16(n)
				used = used || n != 0
			}
		}
		if used {
			out[uint16(id)] = set
		}
	}
	return out, nil
}

// Load reads path. A missing file means no sets.
func Load(path string) (Catalog, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Catalog{}, nil
	}
	if err != nil {
		return nil, err
	}
	return Parse(raw)
}
