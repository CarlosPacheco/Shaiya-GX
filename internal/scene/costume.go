package scene

import (
	"encoding/binary"
	"fmt"
	"path"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/effect"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
)

type costumeKey struct {
	body string
	id   uint16
}

type costumeLook struct {
	parts sdata.CostumeParts
	valid bool
}

// ApplyCostume resolves a complete appearance once per body and costume ID.
// A missing row or part leaves the equipped appearance intact.
func (s *Assets) ApplyCostume(a *Appearance, id uint16) {
	if s == nil || s.Arc == nil {
		return
	}
	s.loadCostumes()
	if s.costumeLooks == nil {
		s.costumeLooks = make(map[costumeKey]costumeLook)
	}
	folder, prefix := raceFolders[a.Race%4], a.Prefix()
	key := costumeKey{prefix, id}
	look, cached := s.costumeLooks[key]
	if !cached {
		parts, ok := s.costumes[id]
		look = costumeLook{parts, ok}
		for i, part := range [...]string{"upper", "hand", "lower", "foot", "helmet"} {
			if !look.valid {
				break
			}
			m, err := s.mlt(folder, prefix, part)
			index := int(parts[i])
			if err != nil || index >= len(m.Records) {
				look.valid = false
				break
			}
			r := m.Records[index]
			if r.Mesh < 0 || int(r.Mesh) >= len(m.Meshes) || r.Texture < 0 || int(r.Texture) >= len(m.Textures) {
				look.valid = false
				break
			}
			header, meshErr := s.Arc.ReadPrefix(fmt.Sprintf("Character/%s/3DC/%s", folder, path.Base(strings.ReplaceAll(m.Meshes[r.Mesh], `\`, "/"))), 4)
			_, texture := s.Arc.Lookup(fmt.Sprintf("Character/%s/DDS/%s", folder, path.Base(DDSName(m.Textures[r.Texture]))))
			look.valid = meshErr == nil && len(header) == 4 && binary.LittleEndian.Uint32(header) != 444 && texture
		}
		s.costumeLooks[key] = look
	}
	if look.valid {
		a.CostumeParts = look.parts
		a.CostumeActive = true
	}
}

func (s *Assets) loadCostumes() {
	if s.costumesLoaded {
		return
	}
	s.costumesLoaded = true
	if raw, err := s.Arc.ReadFile("Item/DualLayerClothes.SData"); err == nil {
		s.costumes, _ = sdata.ParseCostumes(raw)
	}
}

// ApplyWeaponSkin uses the first selector as a record in the actual
// weapon's ITM. A missing weapon, row or asset leaves the weapon unchanged.
func (s *Assets) ApplyWeaponSkin(a *Appearance, id uint16) {
	if s == nil || s.Arc == nil || effect.WeaponFamily(a.WeaponType) == 0 {
		return
	}
	s.loadCostumes()
	row, ok := s.costumes[id]
	if !ok {
		return
	}
	index := row[0]
	key := [2]uint16{uint16(a.WeaponType), index}
	valid, checked := s.weaponSkinModels[key]
	if !checked {
		table, rec, err := s.itemModel(a.WeaponType, index)
		if err == nil {
			mesh := path.Base(strings.ReplaceAll(table.Meshes[rec.Mesh], `\`, "/"))
			texture := path.Base(DDSName(table.Textures[rec.Texture]))
			_, meshOK := s.Arc.Lookup("Item/3DO/" + mesh)
			_, textureOK := s.Arc.Lookup("Item/DDS/" + texture)
			valid = meshOK && textureOK
		}
		if s.weaponSkinModels == nil {
			s.weaponSkinModels = make(map[[2]uint16]bool)
		}
		s.weaponSkinModels[key] = valid
	}
	if valid {
		a.WeaponSkinModel = index
		a.WeaponSkinActive = true
	}
}
