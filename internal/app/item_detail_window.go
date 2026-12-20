package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The item details window of Game.exe 0x45cfb0/0x45dbf0, shared by the auction
// house and, as a GX addition, by a browsed personal market.
const (
	detailWidth, detailHeight = 256, 512
	// The description box (0x45dbf0): 200 px wide, 17 rows of 15 px.
	detailTextX, detailTextY = 0x17, 0x53
	detailRows, detailPitch  = 17, 15
	detailTextWidth          = 200
	// The scroll area 0x45db5a and the lapis row 0x45e541.
	detailBarX, detailBarY, detailBarH    = 0xd7, 0x44, 0x127
	detailGemX, detailGemY, detailGemStep = 0x0c, 0x155, 20
)

type itemDetailWindow struct {
	position     ui.WindowPosition
	scroll, rows int
	bar          *ui.PanelScroll
	market       marketDetail
	clickCell    int // personal market double click
	clickAt      float64
}

// marketDetail is the listing of a browsed market shown in the window.
type marketDetail struct {
	open   bool
	cell   int
	seller uint32
	item   proto.InventoryItem
	price  uint32
}

func (a *App) auctionDetailOpen() bool {
	return a.auction.npc != 0 && a.auction.modal == "details"
}

func (a *App) marketDetailOpen() bool {
	d := &a.details.market
	if !d.open {
		return false
	}
	b := &a.state.ShopView
	if !b.Open || b.Seller != d.seller || !b.Present[d.cell] || b.Items[d.cell].Item.Type != d.item.Type || b.Items[d.cell].Item.TypeID != d.item.TypeID || a.state.Self.Dead {
		d.open = false
		return false
	}
	return true
}

func (a *App) openMarketDetail(cell int) {
	b := &a.state.ShopView
	a.details.scroll = 0
	a.details.market = marketDetail{open: true, cell: cell, seller: b.Seller, item: b.Items[cell].Item, price: b.Items[cell].Price}
}

func (a *App) detailOrigin(w, h int) (int, int) {
	b := auctionDialogBox("details", w, h)
	return a.details.position.Origin(w, h, detailWidth, detailHeight, b.x, b.y)
}

func (a *App) detailScrollbar() *ui.PanelScroll {
	if a.details.bar == nil {
		if tex := a.auctionTex("scrollbar"); tex != nil {
			bar := ui.NewPanelScroll(tex, detailBarX, detailBarY, detailBarH)
			a.details.bar = &bar
		}
	}
	return a.details.bar
}

func (a *App) marketDetailClose(x, y int) []*ui.Button {
	return []*ui.Button{
		a.colButton("dclose", "talk1_close_button", 22, x, y, 0xe8, 2),
		a.rowButton("dback", "auction_commission_button", 1, 128, 32, x, y, 0x8d, 0x1d9, 84, 28, auctionRowsUV),
	}
}

// updateDetailWindow runs ahead of the other panels, as the window is drawn
// above them. It reports whether it consumed the input.
func (a *App) updateDetailWindow(in *platform.Input, w, h int) bool {
	auction, market := a.auctionDetailOpen(), a.marketDetailOpen()
	if !auction && !market {
		return false
	}
	d := &a.details
	if a.windowDrag.position == &d.position {
		return a.updateWindowDrag(in, w, h)
	}
	x, y := a.detailOrigin(w, h)
	if market && in.CloseOnEscape() {
		d.market.open = false
		return true
	}
	over := pointInside(in, x, y, detailWidth, detailHeight)
	dragging := false
	if bar := a.detailScrollbar(); bar != nil {
		before := d.scroll
		d.scroll = bar.Update(in, x, y, d.rows, detailRows, d.scroll)
		dragging = d.scroll != before
	}
	if !over {
		return dragging
	}
	if in.Wheel > 0 {
		d.scroll--
	} else if in.Wheel < 0 {
		d.scroll++
	}
	d.scroll = max(0, min(d.scroll, d.rows-detailRows))
	onControl := pointInside(in, x+detailBarX, y+detailBarY, 16, detailBarH)
	if market {
		for _, b := range a.marketDetailClose(x, y) {
			b := b
			onControl = onControl || pointInside(in, x+b.OffX, y+b.OffY, b.HitW, b.HitH)
		}
	} else {
		for _, c := range a.auctionDialogControls(x, y) {
			onControl = onControl || pointInside(in, x+c.b.OffX, y+c.b.OffY, c.b.HitW, c.b.HitH)
		}
	}
	if in.Pressed && !onControl && !a.inventory.dragging {
		a.windowDrag = windowDrag{position: &d.position, offsetX: in.MouseX - x, offsetY: in.MouseY - y, width: detailWidth, height: detailHeight}
		a.wv.uiLeft = -2
		return true
	}
	if auction {
		a.updateAuctionDialog(in, w, h)
		return true
	}
	for _, b := range a.marketDetailClose(x, y) {
		if b.Update(in) {
			d.market.open = false
			break
		}
	}
	return true
}

func (a *App) drawDetailWindow(w, h int) {
	auction, market := a.auctionDetailOpen(), a.marketDetailOpen()
	if !auction && !market {
		return
	}
	x, y := a.detailOrigin(w, h)
	a.clearTooltipUnderPanel(x, y, detailWidth, detailHeight)
	if auction {
		a.drawAuctionDialog(w, h)
		return
	}
	if tex := a.auctionTex(auctionDialogArt["details"]); tex != nil {
		a.sprites.Draw(tex, float32(x), float32(y), float32(tex.W), float32(tex.H), 0, 0, 1, 1, white)
	} else {
		a.auctionBox(x, y, detailWidth, detailHeight, [4]float32{.07, .06, .05, 1})
	}
	d := a.details.market
	a.drawDetailItem(x, y, d.item, d.item.Count, w, h)
	a.auctionText(a.msg.Get(7042), x+0xe, y+0x190, white)
	a.auctionText(ui.GoldText(d.price), x+0x5e, y+0x190, auctionRGB(ui.GoldRGB(d.price)))
	for _, b := range a.marketDetailClose(x, y) {
		b.Draw(a.sprites)
	}
}

// drawDetailItem draws the icon, the scrolled description and the lapis row.
func (a *App) drawDetailItem(x, y int, inst proto.InventoryItem, count uint16, w, h int) {
	def := a.itemsItem(inst.Type, inst.TypeID)
	if def == nil {
		return
	}
	a.drawItemIcon(def, x+0x70, y+0x20, 32, white, &inst)
	tip := a.itemTooltip(def, &inst, count, "")
	f := a.tooltipFont
	if f == nil {
		f = a.font
	}
	layout := layoutTooltipPriced(f, f, tip.tooltip, tip.tooltipItem, tip.tooltipDescription, 0, 0, tip.tooltipExtra)
	// Tooltip rows start at (10, 10); the box places them at its own corner.
	bottom := 0
	for _, run := range layout.runs {
		bottom = max(bottom, run.y-10+detailPitch)
	}
	a.details.rows = (bottom + detailPitch - 1) / detailPitch
	a.details.scroll = max(0, min(a.details.scroll, a.details.rows-detailRows))
	skip := a.details.scroll * detailPitch
	for _, run := range layout.runs {
		ry := run.y - 10 - skip
		if ry < 0 || ry > (detailRows-1)*detailPitch {
			continue
		}
		px, py := float32(x+detailTextX+run.x-10), float32(y+detailTextY+ry)
		if run.shadow {
			f.DrawScaled(a.sprites, run.text, px+1, py+1, 1, [4]float32{0, 0, 0, 1}, detailTextWidth)
		}
		f.DrawScaled(a.sprites, run.text, px, py, 1, run.color, detailTextWidth)
	}
	if bar := a.detailScrollbar(); bar != nil {
		bar.Draw(a.sprites, x, y, a.details.rows, detailRows, a.details.scroll)
	}
	for i, socket := range tip.tooltipSockets {
		gx, gy := x+detailGemX+i*detailGemStep, y+detailGemY
		gem := socket.definition
		if gem == nil {
			a.sprites.Draw(a.white, float32(gx), float32(gy), 16, 16, 0, 0, 1, 1, [4]float32{0, 0, 0, 1})
			continue
		}
		a.drawItemIcon(gem, gx, gy, 16, white, nil)
		if a.lastMouseX >= gx && a.lastMouseX < gx+16 && a.lastMouseY >= gy && a.lastMouseY < gy+16 {
			a.tooltipContent = a.itemTooltip(gem, &proto.InventoryItem{Type: gem.Type, TypeID: gem.TypeID, Count: 1}, 1, "")
			a.tooltipComparison = tooltipContent{}
		}
	}
}
