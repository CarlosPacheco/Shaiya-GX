package proto

const (
	PetSlot     = 14
	PetType     = 120
	CostumeSlot = 15
	CostumeType = 150
	WingSlot    = 16
	WingType    = 121
)

// CosmeticSlot returns the equipment position of a cosmetic item type.
func CosmeticSlot(typ uint8) uint8 {
	switch typ {
	case PetType:
		return PetSlot
	case CostumeType:
		return CostumeSlot
	case WingType:
		return WingSlot
	}
	return 0
}

func IsCosmeticSlot(slot uint8) bool {
	return slot == PetSlot || slot == CostumeSlot || slot == WingSlot
}
