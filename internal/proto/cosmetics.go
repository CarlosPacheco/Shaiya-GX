package proto

const (
	CostumeSlot    = 15
	WeaponSkinSlot = 17
	WeaponSkinType = 149
	CostumeType    = 150
)

// CosmeticSlot returns the equipment position of a cosmetic item type.
func CosmeticSlot(typ uint8) uint8 {
	switch typ {
	case CostumeType:
		return CostumeSlot
	case WeaponSkinType:
		return WeaponSkinSlot
	}
	return 0
}

func IsCosmeticSlot(slot uint8) bool {
	return slot == CostumeSlot || slot == WeaponSkinSlot
}
