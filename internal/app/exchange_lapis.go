package app

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The other player's linked lapis, in a compact box beside the trade window,
// so that what is being offered is plain to see.
const (
	lapisBoxWidth = 168
	lapisRow      = 24
	lapisIcon     = 20
	lapisPad      = 8
)

func (a *App) drawExchangeLapis(it proto.InventoryItem, px, py, w, h int) {
	type row struct {
		text string
		id   uint8
	}
	var rows []row
	for _, id := range it.Gems {
		if id == 0 {
			continue
		}
		name := ""
		if d := a.itemsItem(30, id); d != nil {
			name = d.Name
		}
		if name == "" {
			name = strings.ReplaceAll(a.tr(12303), "<v>", fmt.Sprint(id))
		}
		rows = append(rows, row{text: name, id: id})
	}
	if len(rows) == 0 {
		return
	}
	height := len(rows)*lapisRow + 2*lapisPad
	left := px + ui.ExchangeWidth
	if left+lapisBoxWidth > w {
		left = max(0, px-lapisBoxWidth)
	}
	top := max(0, min(py, h-height))
	a.drawTipBox(left, top, lapisBoxWidth, height, 1)
	for i, r := range rows {
		y := top + lapisPad + i*lapisRow
		if d := a.itemsItem(30, r.id); d != nil {
			a.drawItemIcon(d, left+lapisPad, y+(lapisRow-lapisIcon)/2, lapisIcon, white)
		}
		ty := float32(y + lapisRow/2 + 4)
		a.font.Draw(a.sprites, r.text, left+lapisPad+lapisIcon+6, int(ty), white, lapisBoxWidth-2*lapisPad-lapisIcon-6)
	}
}
