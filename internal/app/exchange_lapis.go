package app

import (
	"fmt"
	"strings"
)

// The other player's linked lapis, in a compact box beside the item tooltip
// in the trade window, so that what is being offered is plain to see.
const (
	lapisRow  = 17
	lapisIcon = 15
	lapisPad  = 6
	lapisGap  = 2
)

// drawLinkedLapis lists the lapis right of a tooltip spanning [left, right),
// or at its left when there is no room.
func (a *App) drawLinkedLapis(ids [6]uint8, left, right, top, w, h int, scale float32) {
	type row struct {
		text string
		id   uint8
	}
	var rows []row
	textW := 0
	for _, id := range ids {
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
		rows = append(rows, row{name, id})
		textW = max(textW, a.font.Width(name))
	}
	if len(rows) == 0 {
		return
	}
	width := 2*lapisPad + lapisIcon + lapisPad + textW
	height := len(rows)*lapisRow + 2*lapisPad
	x := right + int(lapisGap*scale)
	if x+int(float32(width)*scale) > w {
		x = max(0, left-int(float32(width)*scale)-int(lapisGap*scale))
	}
	y := max(0, min(top, h-int(float32(height)*scale)))
	a.drawTipBox(x, y, width, height, scale)
	for i, r := range rows {
		ry := y + int(float32(lapisPad+2+i*lapisRow)*scale)
		if d := a.itemsItem(30, r.id); d != nil {
			a.drawItemIcon(d, x+int(lapisPad*scale), ry, int(lapisIcon*scale), white)
		}
		a.font.Draw(a.sprites, r.text, x+int(float32(2*lapisPad+lapisIcon)*scale), ry+int(scale), white, 0)
	}
}
