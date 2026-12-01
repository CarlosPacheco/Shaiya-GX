package scene

import (
	"encoding/binary"
	"fmt"
	"path"
	"strings"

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
