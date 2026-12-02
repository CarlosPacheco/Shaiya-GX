package ui

import (
	"unicode/utf8"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const PersonalMarketWidth, PersonalMarketHeight = 192, 391

const PersonalMarketNone = -1

// PersonalMarketMessageRect is the message box (x, y, width, height).
var PersonalMarketMessageRect = [4]int{16, 62, 158, 57}

const (
	PersonalMarketClose = proto.MyShopSlots + iota
	PersonalMarketMessage
	PersonalMarketToggle
	PersonalMarketCancel
	PersonalMarketRemove
)

// Native layout (Game.exe 0x4ebae0): Open Market at (23,353) on the
// four-row p_market_button.png and Cancel at (116,353) on the lower half of
// stats_on_button.png, both 64x32. 0x4ec470 enables Open while setting up and
// Cancel while selling; Cancel stops the sale (0x2304) and the close button
// ends the market.
type PersonalMarket struct {
	Position     WindowPosition
	frame        *render.Texture
	open, cancel Button
	close        Button
	held         int
}

func NewPersonalMarket(t Textures) (*PersonalMarket, error) {
	ld := &loader{t: t}
	p := &PersonalMarket{held: PersonalMarketNone, close: nativeClose(ld.get("talk1_close_button.png"), 163, 5)}
	p.open = Button{OffX: 23, OffY: 353, DrawW: 64, DrawH: 32, HitW: 64, HitH: 32, UV: FourRowUV}
	p.cancel = Button{OffX: 116, OffY: 353, DrawW: 64, DrawH: 32, HitW: 64, HitH: 32, Disabled: true}
	for i, column := range []int{0, 1, 2, 2, 3} {
		u := float32(column) / 4
		p.cancel.UV[i] = UV{u, .5, u + .25, 1}
	}
	if optional, ok := t.(interface{ OptionalInterface(string) *render.Texture }); ok {
		p.frame = optional.OptionalInterface("p_market.png")
		p.open.Tex = optional.OptionalInterface("p_market_button.png")
		p.cancel.Tex = optional.OptionalInterface("stats_on_button.png")
	}
	return p, ld.err
}

func (p *PersonalMarket) Origin(w, h int) (int, int) {
	return p.Position.Origin(w, h, PersonalMarketWidth, PersonalMarketHeight, min(46, max(0, w-PersonalMarketWidth)), min(86, max(0, h-PersonalMarketHeight)))
}

func PersonalMarketCell(index int) (x, y int) {
	return 21 + index%4*39, 147 + index/4*39
}

func PersonalMarketCellAt(x, y int) int {
	for i := range proto.MyShopSlots {
		cx, cy := PersonalMarketCell(i)
		if x >= cx && x < cx+32 && y >= cy && y < cy+32 {
			return i
		}
	}
	return PersonalMarketNone
}

func (p *PersonalMarket) CancelHeld() {
	p.held = PersonalMarketNone
	p.close.held = false
	p.open.held = false
	p.cancel.held = false
}

// OpenDisabled reports whether Open Market was last shown disabled.
func (p *PersonalMarket) OpenDisabled() bool { return p.open.Disabled }

func (p *PersonalMarket) place(w, h int, selling, buyer, busy bool) {
	x, y := p.Origin(w, h)
	for _, b := range []*Button{&p.open, &p.cancel, &p.close} {
		b.OriginX, b.OriginY = x, y
	}
	p.open.Disabled = selling || buyer || busy
	p.cancel.Disabled = !selling && !buyer || busy
}

// Update returns the control released this frame: Toggle opens the market,
// Cancel stops the sale, Close ends the market, Message starts editing the
// message and a cell index selects that listing.
// A buyer's window (0x4ec0d0) has only Cancel and close.
func (p *PersonalMarket) Update(in *platform.Input, w, h int, selling, buyer bool) int {
	p.place(w, h, selling, buyer, false)
	if p.close.Update(in) || in.CloseOnEscape() {
		return PersonalMarketClose
	}
	if !buyer && p.open.Update(in) {
		return PersonalMarketToggle
	}
	if p.cancel.Update(in) {
		return PersonalMarketCancel
	}
	x, y := p.Origin(w, h)
	mx, my := in.MouseX-x, in.MouseY-y
	hit := PersonalMarketCellAt(mx, my)
	if r := PersonalMarketMessageRect; !selling && mx >= r[0] && mx < r[0]+r[2] && my >= r[1] && my < r[1]+r[3] {
		hit = PersonalMarketMessage
	}
	if in.Pressed {
		p.held = hit
	}
	if in.Clicked {
		held := p.held
		p.held = PersonalMarketNone
		if held == hit {
			return hit
		}
	}
	return PersonalMarketNone
}

// PersonalMarketLines splits the message by character at 146 px (0x4eb950).
func PersonalMarketLines(f *Font, text string) []string {
	var lines []string
	start := 0
	for i, r := range text {
		if i > start && f.Width(text[start:i+utf8.RuneLen(r)]) > 146 {
			lines = append(lines, text[start:i])
			start = i
		}
	}
	if start < len(text) {
		lines = append(lines, text[start:])
	}
	return lines
}

// Draw the native frame, buttons and the message. Item icons come from the app.
func (p *PersonalMarket) Draw(s render.QuadDrawer, f *Font, w, h int, title string, selling, buyer, busy bool) {
	x, y := p.Origin(w, h)
	if p.frame != nil {
		s.Draw(p.frame, float32(x), float32(y), PersonalMarketWidth, PersonalMarketHeight, 0, 0, float32(PersonalMarketWidth)/256, float32(PersonalMarketHeight)/512, white)
	}
	// 0x4ebdc7 -> 0x4eb950: the message breaks by character at 146 px with
	// three pixels between lines, green (ffccff66) while the market sells.
	color := white
	if selling || buyer {
		color = RGBColor(0xccff66)
	}
	for i, line := range PersonalMarketLines(f, title) {
		f.Draw(s, line, x+20, y+67+i*(f.Height+3), color, 146)
	}
	p.place(w, h, selling, buyer, busy)
	if !buyer {
		p.open.Draw(s)
	}
	p.cancel.Draw(s)
	p.close.Draw(s)
}
