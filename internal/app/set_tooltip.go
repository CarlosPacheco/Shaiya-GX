package app

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/synergy"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The item set window, laid out as the EP6 client draws it (0x4b6ec0): a dark
// box beside the item tooltip with the set's name, its pieces and each tier.
type itemSetCatalog struct {
	sets    synergy.Catalog
	members map[uint16][]*sdata.Item
}

var (
	setBoxColor    = [4]float32{29.0 / 255, 31.0 / 255, 36.0 / 255, 205.0 / 255}
	setBorderColor = ui.RGBColor(0x101010)
	setTitleColor  = ui.RGBColor(0xc8a546)
	setWornColor   = ui.RGBColor(0x6699ff)
	setActiveColor = ui.RGBColor(0xffff00)
	setOffColor    = ui.RGBColor(0x646464)
)

const (
	setWindowWidth = 198 // the tooltip's width less ten
	setLine        = 15
)

// itemSetData reads SetItem.ini and groups the catalog's pieces, once.
func (a *App) itemSetData() *itemSetCatalog {
	if a.itemSets != nil {
		return a.itemSets
	}
	if a.arc == nil || a.items == nil {
		return nil
	}
	c := &itemSetCatalog{members: map[uint16][]*sdata.Item{}}
	a.itemSets = c
	raw, err := a.arc.ReadFile("Item/" + synergy.FileName)
	if err != nil {
		return c // no file, no sets
	}
	if c.sets, err = synergy.Parse(raw); err != nil {
		log.Printf("%s: %v", synergy.FileName, err)
		return c
	}
	for _, d := range a.items {
		if c.sets[d.Set] != nil {
			c.members[d.Set] = append(c.members[d.Set], d)
		}
	}
	for _, list := range c.members {
		slices.SortFunc(list, func(x, y *sdata.Item) int {
			return cmp.Or(cmp.Compare(x.Type, y.Type), cmp.Compare(x.TypeID, y.TypeID))
		})
	}
	return c
}

// itemSetRows are the window's lines; an empty one is a spacer.
func (a *App) itemSetRows(id uint16) []itemDetailLine {
	c := a.itemSetData()
	if c == nil || c.sets[id] == nil || len(c.members[id]) == 0 {
		return nil
	}
	set := c.sets[id]
	worn := map[sdata.ItemKey]bool{}
	equipped := 0 // counted like the server: every worn piece, twins included
	if a.state != nil {
		for slot, it := range a.state.Inventory {
			if d := a.items[sdata.ItemKey{Type: it.Type, TypeID: it.TypeID}]; slot[0] == 0 && d != nil && d.Set == id {
				worn[sdata.ItemKey{Type: it.Type, TypeID: it.TypeID}] = true
				equipped++
			}
		}
	}
	var rows []itemDetailLine
	add := func(text string, color [4]float32) { rows = append(rows, itemDetailLine{text, color}) }
	if set.Name != "" {
		add(set.Name, setTitleColor)
		add("", white)
	}
	for _, d := range c.members[id] {
		color := setOffColor
		if worn[sdata.ItemKey{Type: d.Type, TypeID: d.TypeID}] {
			color = setWornColor
		}
		add("- "+d.Name, color)
	}
	// Indexed by synergy column; the six stats and pools use the item rows' names.
	names := [synergy.Stats]string{"STR", "DEX", "REC", "INT", "WIS", "LUC", "HP", "MP", "SP"}
	for i, label := range []string{a.tr(12433), a.tr(12434), a.tr(12435), a.tr(12436), a.tr(12437), a.tr(12438)} {
		names[synergy.AtkMelee+i] = label
	}
	for tier, bonus := range set.Tiers {
		if bonus == (synergy.Bonus{}) {
			continue
		}
		color := setOffColor
		if tier < equipped && equipped <= synergy.MaxTiers {
			color = setActiveColor
		}
		add("", white)
		add(strings.ReplaceAll(a.tr(12432), "<v>", strconv.Itoa(tier+1)), color)
		for k, v := range bonus {
			if v != 0 {
				add(fmt.Sprintf("- %s +%d", names[k], v), color)
			}
		}
	}
	return rows
}

// drawItemSet places the window left of the tooltips, or right when it does
// not fit there.
func (a *App) drawItemSet(id uint16, f *ui.Font, tooltipLeft, tooltipRight, top, w, h int, scale float32) {
	if id == 0 {
		return
	}
	var lines []itemDetailLine
	for _, row := range a.itemSetRows(id) {
		wrapped := wrapTooltip(f, row.text, row.color)
		for _, glyphs := range wrapped {
			var text strings.Builder
			for _, g := range glyphs {
				text.WriteRune(g.char)
			}
			lines = append(lines, itemDetailLine{text.String(), row.color})
		}
	}
	if len(lines) == 0 {
		return
	}
	height := (len(lines) + 2) * setLine
	scale = min(scale, float32(h)/float32(height))
	width, scaled := int(setWindowWidth*scale), int(float32(height)*scale)
	left := tooltipLeft - width
	if left < 0 {
		left = min(tooltipRight, max(0, w-width))
	}
	top = max(0, min(top, h-scaled))
	rect := func(x, y, rw, rh int, color [4]float32) {
		a.sprites.Draw(a.white, float32(x), float32(y), float32(rw), float32(rh), 0, 0, 1, 1, color)
	}
	rect(left, top, width, scaled, setBorderColor)
	rect(left+1, top+1, width-2, scaled-2, setBoxColor)
	for i, line := range lines {
		x, y := float32(left)+10*scale, float32(top)+float32((i+1)*setLine)*scale
		f.DrawScaled(a.sprites, line.text, x+scale, y+scale, scale, [4]float32{0, 0, 0, 1}, 185)
		f.DrawScaled(a.sprites, line.text, x, y, scale, line.color, 185)
	}
}
