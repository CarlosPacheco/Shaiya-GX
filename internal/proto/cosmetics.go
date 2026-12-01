package proto

const (
	PetSlot        = 14
	PetType        = 120
	PetMonsterBase = 4000
	CostumeSlot    = 15
	WeaponSkinSlot = 17
	WeaponSkinType = 149
	CostumeType    = 150
)

// CosmeticSlot returns the equipment position of a cosmetic item type.
func CosmeticSlot(typ uint8) uint8 {
	switch typ {
	case PetType:
		return PetSlot
	case CostumeType:
		return CostumeSlot
	case WeaponSkinType:
		return WeaponSkinSlot
	}
	return 0
}

func IsCosmeticSlot(slot uint8) bool {
	return slot == PetSlot || slot == CostumeSlot || slot == WeaponSkinSlot
}
