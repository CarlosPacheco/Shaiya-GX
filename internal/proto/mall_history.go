package proto

import "fmt"

// GXMallHistory asks World for the account's Item Mall purchase history (an
// empty request) and carries the answer: the newest PointLog rows first.
const GXMallHistory Opcode = 0x7F35

// MallHistoryLimit is how many log rows one answer holds.
const MallHistoryLimit = 50

// Item Mall PointLog use types, as the original NCash procedures record them.
const (
	MallLogBuy    uint8 = 1
	MallLogGift   uint8 = 2
	MallLogAPCard uint8 = 3
)

// MallHistoryEntry is one PointLog row: what was bought or gifted, when, the
// points it used and the balance left afterwards.
type MallHistoryEntry struct {
	UseType   uint8
	Date      uint32 // unix seconds
	Code      string
	Target    string // gift recipient
	Cost      uint32
	Remaining uint32
}

func MallHistoryRequestPacket() []byte { return NewWriter(GXMallHistory).Bytes() }

func MallHistoryPacket(rows []MallHistoryEntry) []byte {
	w := NewWriter(GXMallHistory)
	w.U8(uint8(min(len(rows), MallHistoryLimit)))
	for _, e := range rows[:min(len(rows), MallHistoryLimit)] {
		w.U8(e.UseType)
		w.U32(e.Date)
		w.Fixed(e.Code, 21, true)
		w.Fixed(e.Target, 21, true)
		w.U32(e.Cost)
		w.U32(e.Remaining)
	}
	return w.Bytes()
}

func DecodeMallHistory(p []byte) ([]MallHistoryEntry, error) {
	r := NewReader(p)
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > MallHistoryLimit || n > r.Remaining()/55 {
		return nil, fmt.Errorf("mall: invalid history size")
	}
	rows := make([]MallHistoryEntry, n)
	for i := range rows {
		rows[i] = MallHistoryEntry{UseType: r.U8(), Date: r.U32(), Code: r.Fixed(21), Target: r.Fixed(21), Cost: r.U32(), Remaining: r.U32()}
	}
	return rows, r.Err()
}
