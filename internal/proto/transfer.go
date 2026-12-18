package proto

import "fmt"

// ItemTransfer (0x0811) is the Episode 6 Transfer Cube. The request names the
// cube, source, target and catalyst positions; a catalyst slot of 255 is none.
const ItemTransfer Opcode = 0x0811

const (
	TransferSucceeded = iota
	TransferFailed
	TransferRefused
	NoCatalyst = 255
)

// TransferredItem is a piece as a successful transfer left it.
type TransferredItem struct {
	Bag, Slot uint8
	Gems      [6]uint8
	Craft     string
}

type TransferResult struct {
	Result uint8
	Items  [2]TransferredItem // source and target, on success
}

func TransferPacket(cube, source, target, catalyst [2]uint8) []byte {
	w := NewWriter(ItemTransfer)
	for _, key := range [][2]uint8{cube, source, target, catalyst} {
		w.Raw(key[:])
	}
	return w.Bytes()
}

func DecodeTransferResult(p []byte) (TransferResult, error) {
	r := NewReader(p)
	v := TransferResult{Result: r.U8()}
	if v.Result == TransferSucceeded {
		for i := range v.Items {
			item := &v.Items[i]
			item.Bag, item.Slot = r.U8(), r.U8()
			for g := range item.Gems {
				item.Gems[g] = r.U8()
			}
			item.Craft = r.Fixed(21)
			if item.Bag > 5 || item.Slot >= 24 {
				return v, fmt.Errorf("invalid transfer position")
			}
		}
	}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > TransferRefused {
		return v, fmt.Errorf("invalid transfer result")
	}
	return v, nil
}
