package proto

const (
	CostumeSlot = 15
	CostumeType = 150
)

// CosmeticSlot returns the equipment position of a cosmetic item type.
func CosmeticSlot(typ uint8) uint8 {
	if typ == CostumeType {
		return CostumeSlot
	}
	return 0
}

func IsCosmeticSlot(slot uint8) bool {
	return slot == CostumeSlot
}
