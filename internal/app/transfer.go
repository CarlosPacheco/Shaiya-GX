package app

import (
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/transfer"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The Transfer Cube window, as Episode 6: used from the inventory, it moves the
// lapis and recreation of the source to the target, with an optional catalyst.
type transferView struct {
	open, pending bool
	cube          [2]uint8
	keys          [ui.TransferSlots][2]uint8
	items         [ui.TransferSlots]proto.InventoryItem
	set           [ui.TransferSlots]bool
	deadline      float64 // reply timeout
	shineUntil    float64 // success flash over the target
	position      ui.WindowPosition
	dragging      bool
	grabX, grabY  int
}

// GX SysMsg rows of the window.
var (
	transferLabels   = [ui.TransferSlots]int{12610, 12611, 12612}
	transferRefusals = map[transfer.Refusal]int{transfer.NotEquipment: 12616, transfer.NothingToMove: 12617,
		transfer.DifferentKind: 12618, transfer.LowerLevel: 12619, transfer.FewerSockets: 12620, transfer.LessRecreation: 12621}
)

const (
	msgTransferAbout    = 12613
	msgTransferChance   = 12614
	msgTransferReplaced = 12615
	msgTransferDone     = 12622
	msgTransferFailed   = 12623
	msgTransferRefused  = 12624
)

func (a *App) holdsEffect(key [2]uint8, effect uint8) bool {
	it, ok := a.state.Inventory[key]
	if !ok || key[0] == 0 || it.Count == 0 {
		return false
	}
	def := a.itemsItem(it.Type, it.TypeID)
	return def != nil && def.Special == effect
}

func (a *App) openTransfer(key [2]uint8) {
	if a.transferUI == nil {
		return
	}
	if a.blacksmithOpen() {
		a.closeNPC()
	}
	a.chaos.open = false
	a.transfer = transferView{open: true, cube: key, position: a.transfer.position}
	if !a.inventory.open {
		a.toggleInventory()
	}
}

// selectTransferItem places a right-clicked catalyst, source or target.
func (a *App) selectTransferItem(key [2]uint8, it proto.InventoryItem) bool {
	v := &a.transfer
	if !v.open {
		return false
	}
	slot := ui.TransferSource
	if v.set[ui.TransferSource] && v.keys[ui.TransferSource] != key {
		slot = ui.TransferTarget
	}
	if a.holdsEffect(key, transfer.CatalystEffect) {
		slot = ui.TransferCatalyst
	}
	return a.placeTransferItem(slot, key, it)
}

func (a *App) placeTransferItem(slot int, key [2]uint8, it proto.InventoryItem) bool {
	v := &a.transfer
	def := a.itemsItem(it.Type, it.TypeID)
	if def == nil || v.pending {
		return false
	}
	if slot == ui.TransferCatalyst {
		if !a.holdsEffect(key, transfer.CatalystEffect) {
			return false
		}
	} else if rule := transfer.Check(transferGear(it, def), transferGear(it, def)); rule == transfer.NotEquipment || it.Count != 1 {
		return false
	}
	// A piece sits in one slot.
	for i := range v.keys {
		if v.set[i] && v.keys[i] == key {
			v.set[i] = false
		}
	}
	v.keys[slot], v.items[slot], v.set[slot] = key, it, true
	return true
}

func transferGear(it proto.InventoryItem, def *sdata.Item) transfer.Gear {
	return transfer.Gear{Type: it.Type, Level: def.MinLevel, Sockets: def.Slot, RecStats: def.Server,
		RecMax: def.RequiredStats[4], Gems: it.Gems, Craft: it.Craft}
}

func (a *App) transferGearIn(slot int) (transfer.Gear, bool) {
	v := &a.transfer
	def := a.itemsItem(v.items[slot].Type, v.items[slot].TypeID)
	if !v.set[slot] || def == nil {
		return transfer.Gear{}, false
	}
	return transferGear(v.items[slot], def), true
}

// transferRefusal is the rule the placed pieces break, once both are there.
func (a *App) transferRefusal() (transfer.Refusal, bool) {
	source, ok := a.transferGearIn(ui.TransferSource)
	target, ok2 := a.transferGearIn(ui.TransferTarget)
	if ok && !source.HasAbility() {
		return transfer.NothingToMove, true
	}
	if !ok || !ok2 {
		return transfer.Allowed, false
	}
	return transfer.Check(source, target), true
}

func (a *App) transferReady() bool {
	rule, both := a.transferRefusal()
	return both && rule == transfer.Allowed && !a.transfer.pending && a.holdsEffect(a.transfer.cube, transfer.CubeEffect)
}

func (a *App) transferChance() int {
	bonus := 0
	if v := &a.transfer; v.set[ui.TransferCatalyst] {
		if def := a.itemsItem(v.items[ui.TransferCatalyst].Type, v.items[ui.TransferCatalyst].TypeID); def != nil {
			bonus = int(def.ReqVG)
		}
	}
	return transfer.Chance(bonus)
}

// syncTransferItems empties a slot whose item moved, changed or was spent.
// The pieces do change while the server answers a transfer.
func (a *App) syncTransferItems() {
	v := &a.transfer
	for i := range v.keys {
		if !v.set[i] {
			continue
		}
		it, ok := a.state.Inventory[v.keys[i]]
		if !ok || !v.pending && !sameItem(it, v.items[i]) {
			v.set[i] = false
			continue
		}
		v.items[i] = it
	}
}

func (a *App) transferOrigin(w, h int) (int, int) {
	x, y := min(32, max(0, w-ui.BlacksmithWidth)), min(82, max(0, h-ui.BlacksmithHeight))
	if a.inventory.open && a.inventoryUI != nil {
		ix, iy := a.inventoryUI.Origin(w, h)
		if x, y = ix-ui.BlacksmithWidth, iy; x < 0 {
			x = ix + ui.InventoryWidth
		}
	}
	return a.transfer.position.Origin(w, h, ui.BlacksmithWidth, ui.BlacksmithHeight, x, y)
}

func (a *App) updateTransfer(in *platform.Input, w, h int) bool {
	v := &a.transfer
	if !v.open {
		return false
	}
	if v.pending && a.clock > v.deadline {
		v.pending = false
		a.questMessageID(msgTransferRefused)
	}
	// The window outlives its last cube until the flash ends.
	gone := !v.pending && a.clock > v.shineUntil && !a.holdsEffect(v.cube, transfer.CubeEffect)
	if a.state.Self.Dead || a.state.Exchange.Active || gone || in.HasKey(platform.KeyEscape) {
		v.open = false
		return in.HasKey(platform.KeyEscape)
	}
	a.syncTransferItems()
	x, y := a.transferOrigin(w, h)
	rx, ry := in.MouseX-x, in.MouseY-y
	if v.dragging {
		v.position.Move(in.MouseX-v.grabX, in.MouseY-v.grabY, w, h, ui.BlacksmithWidth, ui.BlacksmithHeight)
		v.dragging = in.MouseDown
		return true
	}
	inside := rx >= 0 && ry >= 0 && rx < ui.BlacksmithWidth && ry < ui.BlacksmithHeight
	// An inventory drag released on a slot places the item.
	if inv := &a.inventory; inv.dragging {
		if !inside {
			return false
		}
		if in.Clicked {
			if it, ok := a.state.Inventory[inv.source]; ok {
				if slot := ui.TransferHit(rx, ry); slot >= 0 {
					a.placeTransferItem(slot, inv.source, it)
				}
			}
			inv.cancelItemPointer()
		}
		return true
	}
	closed, confirm := a.transferUI.Update(in, x, y, v.pending, a.transferReady())
	switch {
	case closed:
		v.open = false
		return true
	case confirm:
		a.sendTransfer()
		return true
	}
	if !inside {
		return false
	}
	if in.Pressed {
		if slot := ui.TransferHit(rx, ry); slot >= 0 {
			if !v.pending {
				v.set[slot] = false
			}
		} else if !a.transferUI.OnButton(in) {
			v.dragging, v.grabX, v.grabY = true, rx, ry
		}
	}
	return true
}

func (a *App) sendTransfer() {
	v := &a.transfer
	if !a.transferReady() {
		return
	}
	catalyst := [2]uint8{proto.NoCatalyst, proto.NoCatalyst}
	if v.set[ui.TransferCatalyst] {
		catalyst = v.keys[ui.TransferCatalyst]
	}
	if err := a.world.Send(proto.TransferPacket(v.cube, v.keys[ui.TransferSource], v.keys[ui.TransferTarget], catalyst)); err != nil {
		a.backToLoginID(12129)
		return
	}
	v.pending, v.deadline = true, a.clock+10
}

func (a *App) confirmedTransfer(p []byte) {
	v := &a.transfer
	if proto.Op(p) != proto.ItemTransfer || !v.pending {
		return
	}
	result, err := proto.DecodeTransferResult(p)
	if err != nil {
		return
	}
	v.pending = false
	if result.Result == proto.TransferRefused {
		a.questMessageID(msgTransferRefused)
		return
	}
	// The window stays open, as the blacksmith's does, with its sound and flash.
	success := result.Result == proto.TransferSucceeded
	for i := range v.keys {
		if it, ok := a.state.Inventory[v.keys[i]]; ok && v.set[i] {
			v.items[i] = it
		}
	}
	v.shineUntil = a.forgeCue(success)
	if !success {
		a.questMessageID(msgTransferFailed)
		return
	}
	v.set[ui.TransferSource], v.set[ui.TransferCatalyst] = false, false
	a.questMessageID(msgTransferDone)
}

func (a *App) drawTransfer(w, h int) {
	v := &a.transfer
	if !v.open || a.state == nil {
		return
	}
	x, y := a.transferOrigin(w, h)
	grey := ui.RGBColor(0xc8c8c8)
	text := []ui.TransferLine{
		{Text: a.tr(msgTransferAbout), Color: grey},
		{Text: " ", Color: grey},
		{Text: strings.ReplaceAll(a.tr(msgTransferChance), "<v>", strconv.Itoa(a.transferChance())), Color: ui.RGBColor(0xffd24a)},
	}
	if rule, _ := a.transferRefusal(); rule != transfer.Allowed {
		text = append(text, ui.TransferLine{Text: a.tr(transferRefusals[rule]), Color: ui.RGBColor(0xff5050)})
	} else if target, ok := a.transferGearIn(ui.TransferTarget); ok && target.HasAbility() {
		text = append(text, ui.TransferLine{Text: a.tr(msgTransferReplaced), Color: ui.RGBColor(0xff5050)})
	}
	var labels [ui.TransferSlots]string
	for i := range labels {
		labels[i] = a.tr(transferLabels[i])
	}
	a.transferUI.Draw(a.sprites, a.font, x, y, text, labels, v.pending, a.transferReady())
	for slot := range ui.TransferSlots {
		def := a.itemsItem(v.items[slot].Type, v.items[slot].TypeID)
		if !v.set[slot] || def == nil {
			continue
		}
		sx, sy := ui.TransferSlot(slot)
		a.drawItemIcon(def, x+sx, y+sy, 32, [4]float32{1, 1, 1, 1})
		if mx, my := a.lastMouseX-x, a.lastMouseY-y; ui.TransferHit(mx, my) == slot {
			it := v.items[slot]
			a.drawItemDetails(def, &it, 1, a.lastMouseX+16, a.lastMouseY+16, w, h, "")
		}
	}
	tx, ty := ui.TransferSlot(ui.TransferTarget)
	a.drawSlotShine(x+tx, y+ty, v.shineUntil)
}
