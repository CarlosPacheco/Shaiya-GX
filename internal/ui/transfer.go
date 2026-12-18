package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Transfer is the Transfer Cube window: the Recreation page with a third slot,
// source over catalyst over target.
type Transfer struct {
	frame                  *render.Texture
	close, confirm, cancel Button
}

// Slots of the Transfer window.
const (
	TransferSource = iota
	TransferCatalyst
	TransferTarget
	TransferSlots
)

var transferSlots = [TransferSlots][2]int{{371, 105}, {371, 190}, {370, 276}}

// TransferSlot is a slot's position in the window.
func TransferSlot(slot int) (int, int) { return transferSlots[slot][0], transferSlots[slot][1] }

// TransferHit is the slot under a point of the window, or -1.
func TransferHit(x, y int) int {
	for slot := range TransferSlots {
		sx, sy := TransferSlot(slot)
		if x >= sx && x < sx+32 && y >= sy && y < sy+32 {
			return slot
		}
	}
	return -1
}

func NewTransfer(t Textures) (*Transfer, error) {
	ld := &loader{t: t}
	v := &Transfer{frame: ld.get("transfer.png")}
	v.close = nativeClose(ld.get("talk1_close_button.png"), 483, 3)
	v.confirm = Button{Tex: ld.get("Btn_Remodeling.png"), OffX: 351, OffY: 390, DrawW: 128, DrawH: 32, HitW: 65, HitH: 27, UV: npcVerticalUV}
	v.cancel = Button{Tex: ld.get("repair_button1.png"), OffX: 97, OffY: 302, DrawW: 128, DrawH: 32, HitW: 66, HitH: 26}
	for i, row := range []int{0, 1, 3, 3, 2} {
		v.cancel.UV[i] = UV{.5, float32(row) / 4, 1, float32(row+1) / 4}
	}
	return v, ld.err
}

func (v *Transfer) place(x, y int, busy, ready bool) {
	for _, b := range []*Button{&v.close, &v.confirm, &v.cancel} {
		b.OriginX, b.OriginY = x, y
	}
	v.close.Disabled, v.cancel.Disabled, v.confirm.Disabled = busy, busy, busy || !ready
}

// OnButton reports whether the pointer is on one of the buttons, which must not
// start a window drag.
func (v *Transfer) OnButton(in *platform.Input) bool {
	return v.close.hit(in) || v.confirm.hit(in) || v.cancel.hit(in)
}

// Update reports a close and a confirmation.
func (v *Transfer) Update(in *platform.Input, x, y int, busy, ready bool) (closed, confirm bool) {
	v.place(x, y, busy, ready)
	closed = v.close.Update(in)
	cancelled := v.cancel.Update(in)
	return closed || cancelled, v.confirm.Update(in)
}

// Draw shows the window with its description and the plate labels.
func (v *Transfer) Draw(s render.QuadDrawer, f *Font, x, y int, text []TransferLine, labels [TransferSlots]string, busy, ready bool) {
	v.place(x, y, busy, ready)
	s.Draw(v.frame, float32(x), float32(y), BlacksmithWidth, BlacksmithHeight, 0, 0, 1, BlacksmithHeight/512.0, white)
	line := 0
	for _, paragraph := range text {
		for _, part := range wrapLines(f, paragraph.Text, 193) {
			f.Draw(s, part, x+26, y+92+line*15, paragraph.Color, 193)
			line++
		}
	}
	for slot, label := range labels {
		f.Draw(s, label, x+387-f.Width(label)/2, y+[TransferSlots]int{148, 233, 326}[slot], white, 0)
	}
	v.cancel.Draw(s)
	v.confirm.Draw(s)
	v.close.Draw(s)
}

// TransferLine is a paragraph of the window's text.
type TransferLine struct {
	Text  string
	Color [4]float32
}
