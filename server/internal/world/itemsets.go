package world

import (
	"path/filepath"

	"github.com/Spelunkern/Shaiya-GX/internal/synergy"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
)

// itemSets is SetItem.ini, loaded once at boot.
var itemSets synergy.Catalog

// itemSetOf maps each piece to its set.
var itemSetOf map[uint32]uint16

func loadItemSets(log *logx.Logger) error {
	sets, err := synergy.Load(filepath.Join(gameDataDir(), synergy.FileName))
	if err != nil {
		return err
	}
	itemSets, itemSetOf = sets, sets.Members()
	log.Printf("GX Server World loaded %s sets=%d", synergy.FileName, len(sets))
	return nil
}

// addSetBonus applies a set tier. REC, WIS and DEX raise the pools through
// StatsFor like any equipment stat.
func (e *EquipmentStats) addSetBonus(b synergy.Bonus) {
	for i, stat := range []*uint32{&e.Str, &e.Dex, &e.Rec, &e.Int, &e.Wis, &e.Luc, &e.MaxHP, &e.MaxMP, &e.MaxSP} {
		*stat = satAdd(*stat, uint32(b[synergy.Str+i]))
	}
	for kind, column := range map[int][2]int{
		attackMelee:  {synergy.AtkMelee, synergy.DefMelee},
		attackRanged: {synergy.AtkRanged, synergy.DefRanged},
		attackMagic:  {synergy.AtkMagic, synergy.DefMagic},
	} {
		e.Mods[kind].Attack += int32(b[column[0]])
		e.Mods[kind].Defense += int32(b[column[1]])
	}
}
