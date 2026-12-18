package app

import (
	"fmt"
	"math"
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/chaos"
	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The Chaotic Square window (Shaiya Core's EP6 interface): the list scroll on
// the left and the square with its 24 material cells around the product.
// Offsets are the native ones, relative to the window (0x55a500).
const (
	chaosWidth, chaosHeight  = 617, 409
	chaosBoardX              = 220
	chaosGridX, chaosGridY   = 307, 36
	chaosStep, chaosIcon     = 47, 32
	chaosHammerX             = 307
	chaosHammerY             = 293
	chaosValueRight          = 515 // right edge of both values
	chaosMoneyY, chaosRateY  = 291, 318
	chaosMoneyFieldX         = 350
	chaosMoneyFieldY         = 285
	chaosMoneyFieldW         = 180
	chaosMoneyFieldH         = 22
	chaosOKX, chaosOKY       = 373, 343 // sheet origin; the button is inset
	chaosCloseX, chaosCloseY = 558, 19
	chaosRowX, chaosRowY     = 74, 48 // product names; the icon is 18 to the left
	chaosRowH, chaosRowIcon  = 20, 16
	chaosRowW                = 131
	chaosRows                = 16 // visible without scrolling
	chaosScrollX             = 208
	chaosGlowX, chaosGlowY   = 281, 16
	chaosBannerX             = 420 // banner centre
	chaosBannerY             = 100

	// The square glows as sin(1.5t) until t reaches pi/1.5, then the request
	// is sent; the result banner beats at 1±0.15 (0x557a40, 0x559b55).
	chaosGlowRate    = 1.5
	chaosGlowSeconds = math.Pi / chaosGlowRate
)

type chaosView struct {
	open, pending, typing bool
	square, hammer        [2]uint8
	variant               uint16 // the square's ReqVg: which window art
	products              []chaos.Item
	scroll                ui.ListScroll
	first                 int // first visible recipe
	selected              int // recipe index, -1 none
	recipe                chaos.Recipe
	loaded                bool // recipe holds the selected one
	money                 uint32
	glowing               bool
	result                uint8   // banner shown until the next click
	started, deadline     float64 // glow or banner start; reply timeout
	position              ui.WindowPosition
	dragging              bool
	grabX, grabY          int
}

// chaosSquare reports whether the bag slot still holds a Chaotic Square.
func (a *App) chaosSquare(key [2]uint8) bool {
	it, ok := a.state.Inventory[key]
	def := a.itemsItem(it.Type, it.TypeID)
	return ok && key[0] != 0 && it.Count > 0 && def != nil && def.Special == chaos.SquareEffect
}

// openChaos asks for the square's products; the reply opens the window.
func (a *App) openChaos(key [2]uint8) {
	it := a.state.Inventory[key]
	a.chaos = chaosView{square: key, selected: -1, position: a.chaos.position}
	if def := a.itemsItem(it.Type, it.TypeID); def != nil {
		a.chaos.variant = def.ReqVG
	}
	if err := a.world.Send(proto.ChaosListPacket(key[0], key[1])); err != nil {
		a.backToLoginID(12129)
	}
}

func (a *App) confirmedChaos(p []byte) {
	v := &a.chaos
	switch proto.Op(p) {
	case proto.ChaosList:
		products, err := proto.DecodeChaosList(p)
		if err != nil || v.square == ([2]uint8{}) {
			return
		}
		v.open, v.products, v.first = true, products, 0
		if bar, err := a.Interface("scrollbar.png"); err == nil {
			v.scroll = ui.NewListScroll(bar, chaosScrollX, chaosRowY, chaosRows*chaosRowH)
		}
		if !a.inventory.open {
			a.toggleInventory()
		}
		a.selectChaosRecipe(0)
	case proto.ChaosRecipe:
		if r, err := proto.DecodeChaosRecipe(p); err == nil && v.open && v.selected >= 0 && r.Product == a.chaosProduct(r.Product) {
			v.recipe, v.loaded = r, true
		}
	case proto.ChaosSynthesis:
		r := proto.NewReader(p)
		result := r.U8()
		if r.Err() != nil || !v.pending {
			return
		}
		v.pending = false
		switch result {
		case proto.ChaosSucceeded:
			a.questMessageID(600)
		case proto.ChaosFailed:
			a.questMessageID(601)
		default:
			a.questMessageID(12600)
			return
		}
		v.result, v.started, v.money, v.hammer = result, a.clock, 0, [2]uint8{}
	}
}

// chaosProduct is p when the selected row lists it; replies to an earlier
// selection are ignored.
func (a *App) chaosProduct(p chaos.Item) chaos.Item {
	row := a.chaos.products[a.chaos.selected]
	if row.Type != p.Type || row.TypeID != p.TypeID {
		return chaos.Item{}
	}
	return p
}

func (a *App) selectChaosRecipe(i int) {
	v := &a.chaos
	if i < 0 || i >= len(v.products) || v.pending || v.glowing {
		return
	}
	v.selected, v.loaded, v.money, v.typing = i, false, 0, false
	if err := a.world.Send(proto.ChaosRecipePacket(v.products[i].Type, v.products[i].TypeID, uint32(i))); err != nil {
		a.backToLoginID(12129)
	}
}

// selectChaosHammer puts a right-clicked crafting hammer in its slot.
func (a *App) selectChaosHammer(key [2]uint8, it proto.InventoryItem) bool {
	def := a.itemsItem(it.Type, it.TypeID)
	if !a.chaos.open || def == nil || def.Special != chaos.HammerEffect || key[0] == 0 {
		return false
	}
	if !a.chaos.pending && !a.chaos.glowing {
		a.chaos.hammer = key
	}
	return true
}

func (a *App) chaosHammer() (proto.InventoryItem, *sdata.Item) {
	it, ok := a.state.Inventory[a.chaos.hammer]
	if !ok || a.chaos.hammer[0] == 0 || it.Count == 0 {
		return it, nil
	}
	if def := a.itemsItem(it.Type, it.TypeID); def != nil && def.Special == chaos.HammerEffect {
		return it, def
	}
	return it, nil
}

// chaosRate is the success rate in ten thousandths with hammer and money.
func (a *App) chaosRate() int {
	if !a.chaos.loaded {
		return 0
	}
	rate := a.chaos.recipe.Rate
	if _, def := a.chaosHammer(); def != nil {
		rate += int(def.ReqVG) * chaos.MinRate
	}
	bonus, _ := chaos.MoneyBonus(a.chaos.money)
	return min(rate+bonus, chaos.FullRate)
}

func (a *App) chaosHeld(typ, id uint8) int {
	n := 0
	for key, it := range a.state.Inventory {
		if key[0] != 0 && it.Type == typ && it.TypeID == id {
			n += int(it.Count)
		}
	}
	return n
}

func (a *App) chaosReady() bool {
	v := &a.chaos
	if !v.loaded || v.pending || v.glowing || v.result != 0 || !a.chaosSquare(v.square) {
		return false
	}
	for item, need := range v.recipe.Need() {
		if a.chaosHeld(item[0], item[1]) < need {
			return false
		}
	}
	return true
}

func (a *App) synthesize() {
	v := &a.chaos
	if !a.chaosReady() {
		return
	}
	v.glowing, v.typing, v.started = true, false, a.clock
}

// sendSynthesis asks the server once the square has glowed.
func (a *App) sendSynthesis() {
	v := &a.chaos
	v.glowing = false
	if !a.chaosReady() {
		return
	}
	hammer := v.hammer
	if _, def := a.chaosHammer(); def == nil {
		hammer = [2]uint8{}
	}
	if err := a.world.Send(proto.ChaosSynthesisPacket(v.square[0], v.square[1], v.money, uint32(v.selected), hammer[0], hammer[1])); err != nil {
		a.backToLoginID(12129)
		return
	}
	v.pending, v.deadline = true, a.clock+10
}

func (a *App) chaosOrigin(w, h int) (int, int) {
	x := max(0, (w-chaosWidth)/2)
	if a.inventory.open && a.inventoryUI != nil {
		ix, _ := a.inventoryUI.Origin(w, h)
		if ix-chaosWidth < x {
			x = max(0, ix-chaosWidth)
		}
	}
	return a.chaos.position.Origin(w, h, chaosWidth, chaosHeight, x, max(0, (h-chaosHeight)/2))
}

func (a *App) updateChaos(in *platform.Input, w, h int) bool {
	v := &a.chaos
	if !v.open {
		return false
	}
	if v.glowing && a.clock-v.started >= chaosGlowSeconds {
		a.sendSynthesis()
	}
	if v.pending && a.clock > v.deadline {
		v.pending = false
		a.questMessageID(12600)
	}
	gone := !a.chaosSquare(v.square) && !v.pending && v.result == 0
	if a.state.Self.Dead || a.state.Exchange.Active || gone || in.HasKey(platform.KeyEscape) {
		v.open = false
		return in.HasKey(platform.KeyEscape)
	}
	x, y := a.chaosOrigin(w, h)
	rx, ry := in.MouseX-x, in.MouseY-y
	hit := func(px, py, pw, ph int) bool { return rx >= px && ry >= py && rx < px+pw && ry < py+ph }
	setMoney := func(n int64) {
		v.money = uint32(max(0, min(n, int64(min(chaos.MaxMoney, a.state.Details.Money)))))
	}
	typed := v.typing && len(in.Chars)+len(in.Keys)+len(in.Actions) > 0
	if v.typing {
		for _, r := range in.Chars {
			if r >= '0' && r <= '9' {
				setMoney(int64(v.money)*10 + int64(r-'0'))
			}
		}
		for _, k := range in.Keys {
			switch k {
			case platform.KeyBackspace:
				v.money /= 10
			case platform.KeyEnter:
				v.typing = false
			}
		}
	}
	if v.dragging {
		v.position.Move(in.MouseX-v.grabX, in.MouseY-v.grabY, w, h, chaosWidth, chaosHeight)
		v.dragging = in.MouseDown
		return true
	}
	inside := hit(0, 0, chaosWidth, chaosHeight)
	// The scrollbar, and the wheel anywhere over the list.
	if len(v.products) > chaosRows && !a.inventory.dragging && (hit(0, 0, chaosBoardX, chaosHeight) || in.MouseDown) {
		bar := hit(chaosScrollX, chaosRowY, 13, chaosRows*chaosRowH)
		v.first = v.scroll.Update(in, x, y, len(v.products), chaosRows, v.first)
		if bar && in.Pressed {
			v.typing = false
			return true
		}
	}
	// An inventory drag released here places a hammer, never drops it.
	if inv := &a.inventory; inv.dragging {
		if !inside {
			return typed
		}
		if in.Clicked {
			if it, ok := a.state.Inventory[inv.source]; ok && hit(chaosHammerX-6, chaosHammerY-6, 44, 44) {
				a.selectChaosHammer(inv.source, it)
			}
			inv.cancelItemPointer()
		}
		return true
	}
	if !inside {
		if in.Pressed || in.RightPressed {
			v.typing = false
		}
		return typed
	}
	money := hit(chaosMoneyFieldX, chaosMoneyFieldY, chaosMoneyFieldW, chaosMoneyFieldH) && v.loaded && !v.pending && !v.glowing
	if money && in.Wheel != 0 {
		// One notch is one percent.
		step := int64(chaos.GoldPerPercent)
		if in.Wheel < 0 {
			step = -step
		}
		setMoney(int64(v.money) + step)
	}
	if in.Pressed {
		v.typing = money
		switch {
		case hit(chaosCloseX, chaosCloseY, 16, 16):
			v.open = false
		case v.result != 0:
			v.result = 0
		case hit(chaosOKX+2, chaosOKY+3, 82, 24):
			a.synthesize()
		case hit(chaosHammerX-3, chaosHammerY-3, 38, 38):
			if !v.pending && !v.glowing {
				v.hammer = [2]uint8{}
			}
		case hit(chaosRowX-18, chaosRowY, chaosRowW+18, chaosRowH*min(chaosRows, len(v.products)-v.first)):
			a.selectChaosRecipe(v.first + (ry-chaosRowY)/chaosRowH)
		case !money:
			// Any free part of the window drags it.
			v.dragging, v.grabX, v.grabY = true, rx, ry
		}
	}
	return true
}

// chaosArt is the window art of the square's variant. A variant without a
// folder, or a file a folder lacks, uses the default.
func (a *App) chaosArt(name string) *render.Texture {
	if a.chaos.variant != 0 {
		if t := a.OptionalInterface(fmt.Sprintf("chaoticsquare/%d/%s.png", a.chaos.variant, name)); t != nil {
			return t
		}
	}
	return a.OptionalInterface("chaoticsquare/" + name + ".png")
}

func (a *App) drawChaos(w, h int) {
	v := &a.chaos
	if !v.open || a.state == nil {
		return
	}
	art := a.chaosArt
	bg, list := art("bg"), art("list")
	if bg == nil || list == nil {
		return
	}
	x, y := a.chaosOrigin(w, h)
	white := [4]float32{1, 1, 1, 1}
	draw := func(t *render.Texture, px, py, pw, ph int, u0, v0, u1, v1 float32) {
		if t != nil {
			a.sprites.Draw(t, float32(x+px), float32(y+py), float32(pw), float32(ph), u0, v0, u1, v1, white)
		}
	}
	text := func(s string, px, py int, c [4]float32) { a.font.Draw(a.sprites, s, x+px, y+py, c, 0) }
	draw(list, 0, 0, 256, 512, 0, 0, 1, 1)
	draw(bg, chaosBoardX, 0, 512, 512, 0, 0, 1, 1)
	// Icons are drawn after the glow, so they stay readable over it.
	if v.glowing {
		if t := art("success"); t != nil {
			light := float32(max(0, math.Sin(chaosGlowRate*(a.clock-v.started))))
			a.sprites.DrawAdditive(t, float32(x+chaosGlowX), float32(y+chaosGlowY), 512, 512, 0, 0, 1, 1,
				[4]float32{light, light, light, light}, true)
		}
	}

	mx, my := a.lastMouseX-x, a.lastMouseY-y
	hover := func(px, py, pw, ph int) bool { return mx >= px && my >= py && mx < px+pw && my < py+ph }
	var tip *sdata.Item
	item := func(typ, id uint8, px, py int, tint [4]float32) *sdata.Item {
		def := a.itemsItem(typ, id)
		if def != nil {
			a.drawItemIcon(def, x+px, y+py, chaosIcon, tint)
			if hover(px, py, chaosIcon, chaosIcon) {
				tip = def
			}
		}
		return def
	}
	if len(v.products) > chaosRows {
		v.scroll.Draw(a.sprites, x, y, len(v.products), chaosRows, v.first)
	}
	for i, p := range v.products[v.first:min(len(v.products), v.first+chaosRows)] {
		row := chaosRowY + i*chaosRowH
		i += v.first
		def := a.itemsItem(p.Type, p.TypeID)
		if def == nil {
			continue
		}
		a.drawItemIcon(def, x+chaosRowX-18, y+row, chaosRowIcon, white)
		color := ui.RGBColor(0xffffff)
		if i == v.selected {
			color = ui.RGBColor(0xffd24a)
		}
		if hover(chaosRowX-18, row, chaosRowIcon, chaosRowIcon) {
			tip = def
		}
		a.font.Draw(a.sprites, def.Name, x+chaosRowX+2, y+row+2, color, chaosRowW)
	}
	if v.loaded {
		cell := 0
		for i, m := range v.recipe.Materials {
			if m.Type == 0 || m.TypeID == 0 || m.Count == 0 {
				continue
			}
			cell = i
			if cell >= 12 {
				cell++ // the centre cell holds the product
			}
			px, py := chaosGridX+cell%5*chaosStep, chaosGridY+cell/5*chaosStep
			tint := white
			if a.chaosHeld(m.Type, m.TypeID) < v.recipe.Need()[[2]uint8{m.Type, m.TypeID}] {
				tint = [4]float32{.45, .3, .3, 1}
			}
			item(m.Type, m.TypeID, px, py, tint)
			if m.Count > 1 {
				text(strconv.Itoa(int(m.Count)), px+2, py+19, white)
			}
		}
		px, py := chaosGridX+2*chaosStep, chaosGridY+2*chaosStep
		item(v.recipe.Product.Type, v.recipe.Product.TypeID, px, py, white)
		if v.recipe.Product.Count > 1 {
			text(strconv.Itoa(int(v.recipe.Product.Count)), px+2, py+19, white)
		}
		money := ui.GoldText(v.money)
		width := a.font.Width(money)
		text(money, chaosValueRight-width, chaosMoneyY, ui.GoldTint(v.money))
		if v.typing && int(a.clock*2)%2 == 0 {
			text("_", chaosValueRight, chaosMoneyY, white)
		}
		rate := fmt.Sprintf("%g%%", float64(a.chaosRate())/chaos.MinRate)
		text(rate, chaosValueRight-a.font.Width(rate), chaosRateY, white)
	}
	if it, def := a.chaosHammer(); def != nil {
		item(it.Type, it.TypeID, chaosHammerX+3, chaosHammerY+3, white)
	}
	state := 0
	switch {
	case !a.chaosReady():
		state = 2
	case hover(chaosOKX+2, chaosOKY+3, 82, 24):
		state = 1
	}
	draw(art("ok"), chaosOKX, chaosOKY, 128, 32, 0, float32(state)/4, 1, float32(state+1)/4)
	close := 0
	if hover(chaosCloseX, chaosCloseY, 16, 16) {
		close = 1
	}
	draw(art("close"), chaosCloseX, chaosCloseY, 16, 16, float32(close)/4, 0, float32(close+1)/4, 1)
	banner := map[uint8]string{proto.ChaosSucceeded: "success_text", proto.ChaosFailed: "fail_text"}[v.result]
	if banner != "" {
		scale := 1 + .15*math.Sin(math.Pi*(a.clock-v.started))
		bw, bh := int(math.Round(512*scale)), int(math.Round(128*scale))
		draw(art(banner), chaosBannerX-bw/2, chaosBannerY-bh/2, bw, bh, 0, 0, 1, 1)
	}
	if tip != nil {
		a.drawItemDetails(tip, nil, 1, a.lastMouseX+16, a.lastMouseY+16, w, h, "")
	}
}
