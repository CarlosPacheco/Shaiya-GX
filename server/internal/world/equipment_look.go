package world

import (
	"math/bits"
	"time"
)

const (
	equipmentLookGap    = 250 * time.Millisecond
	equipmentLookMaxGap = time.Second
	equipmentLookCalm   = time.Second // quiet time after a gap that ends a burst
)

// equipmentLook paces what other players are told about worn items. The owner's
// change always applies at once; viewers get the first change at once and the
// final look of later ones when the gap ends.
type equipmentLook struct {
	due     time.Time
	gap     time.Duration
	pending uint32          // slots changed since the last announcement
	sent    uint32          // slots announced during this burst
	last    [32]wornDisplay // what was announced for each sent slot
}

// wornDisplay is the item part of 0x0507: type, id, enchant and cloak badge.
type wornDisplay [9]byte

func displayOf(frame []byte) wornDisplay {
	return wornDisplay(frame[len(frame)-len(wornDisplay{}):])
}

// announceEquipment tells viewers about the slots now, or leaves them for
// tickEquipmentLook while the previous announcement's gap is running.
func (s *Session) announceEquipment(slots []uint8, now time.Time) {
	l := &s.look
	for _, slot := range slots {
		l.pending |= 1 << (slot & 31)
	}
	if now.Before(l.due) {
		return
	}
	s.sendEquipmentLook(now, true)
}

func (s *Session) tickEquipmentLook(now time.Time) {
	if l := &s.look; l.pending != 0 && !now.Before(l.due) {
		s.sendEquipmentLook(now, false)
	}
}

func (s *Session) sendEquipmentLook(now time.Time, always bool) {
	l := &s.look
	if !now.Before(l.due.Add(equipmentLookCalm)) {
		l.sent, l.gap = 0, 0
	}
	// Putting on different pieces keeps the short gap. Changing the same piece
	// again in one burst doubles it.
	if l.gap == 0 {
		l.gap = equipmentLookGap
	} else if l.pending&l.sent != 0 {
		l.gap = min(l.gap*2, equipmentLookMaxGap)
	}
	// A viewer who arrived meanwhile may have been shown an intermediate look.
	if p := s.operationPlayer(); p != nil && p.lookShown.Swap(false) {
		always = true
	}
	for pending := l.pending; pending != 0; pending &= pending - 1 {
		slot := uint8(bits.TrailingZeros32(pending))
		frame := buildCharacterEquipment(s.char, s.items, slot)
		display := displayOf(frame)
		if !always && l.sent&(1<<slot) != 0 && l.last[slot] == display {
			continue
		}
		l.last[slot] = display
		l.sent |= 1 << slot
		s.sendToViewers(frame, "0x0507 character equipment (broadcast)")
	}
	l.pending = 0
	l.due = now.Add(l.gap)
}
