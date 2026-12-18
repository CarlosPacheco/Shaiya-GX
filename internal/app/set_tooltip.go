package app

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/data/sdata"
	"github.com/Spelunkern/Shaiya-GX/internal/synergy"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

// The item set window follows the EP6 client (0x4b6ec0), a box beside the item
// tooltip, abbreviated and framed like that tooltip.
type itemSetCatalog struct {
	sets    synergy.Catalog
	members map[uint32]uint16 // piece -> set
}

var (
	setTitleColor  = ui.RGBColor(0xc8a546)
	setWornColor   = ui.RGBColor(0x6699ff)
	setActiveColor = ui.RGBColor(0xffff00)
	setOffColor    = ui.RGBColor(0x646464)
)

const (
	setWindowWidth = 208 // the item tooltip's
	setLine        = 14
	setPadding     = 8
	setIcon        = 16
	setIconStep    = 18
	setIconsPerRow = (setWindowWidth - 2*setPadding) / setIconStep
)

// itemSetView is what the window shows: a title, one icon per piece and one
// short line per tier.
type itemSetView struct {
	title  string
	pieces []itemSetPiece
	tiers  []itemSetTier
}

type itemSetPiece struct {
	def  *sdata.Item
	worn bool
}

type itemSetTier struct {
	text            string
	reached, active bool // active is the one that applies
}

// itemSetData reads Synergy.ini, once.
func (a *App) itemSetData() *itemSetCatalog {
	if a.itemSets != nil {
		return a.itemSets
	}
	if a.arc == nil {
		return nil
	}
	c := &itemSetCatalog{}
	a.itemSets = c
	raw, err := a.arc.ReadFile("Item/" + synergy.FileName)
	if err != nil {
		return c // no file, no sets
	}
	if c.sets, err = synergy.Parse(raw); err != nil {
		log.Printf("%s: %v", synergy.FileName, err)
		return c
	}
	c.members = c.sets.Members()
	return c
}

func itemSetID(typ, typeID uint8) uint32 { return uint32(typ)*1000 + uint32(typeID) }

func (a *App) itemSetOf(d *sdata.Item) uint16 {
	if c := a.itemSetData(); c != nil {
		return c.members[itemSetID(d.Type, d.TypeID)]
	}
	return 0
}

func (a *App) itemSetView(id uint16) *itemSetView {
	c := a.itemSetData()
	if c == nil || c.sets[id] == nil {
		return nil
	}
	set := c.sets[id]
	worn := map[uint32]int{}
	equipped := 0 // counted like the server: every worn piece, twins included
	if a.state != nil {
		for slot, it := range a.state.Inventory {
			if piece := itemSetID(it.Type, it.TypeID); slot[0] == 0 && c.members[piece] == id {
				worn[piece]++
				equipped++
			}
		}
	}
	view := &itemSetView{}
	for _, piece := range set.Items {
		if d := a.itemsItem(uint8(piece/1000), uint8(piece%1000)); d != nil {
			view.pieces = append(view.pieces, itemSetPiece{d, worn[piece] > 0})
		}
	}
	view.title = fmt.Sprintf("%s  %d/%d", set.Name, equipped, len(view.pieces))
	active := -1
	for tier, bonus := range set.Tiers {
		if bonus == (synergy.Bonus{}) {
			continue
		}
		reached := tier < equipped && equipped <= synergy.MaxTiers
		if reached {
			active = len(view.tiers)
		}
		text := strings.ReplaceAll(a.tr(12432), "<v>", strconv.Itoa(tier+1)) + " " + a.itemSetBonus(bonus)
		view.tiers = append(view.tiers, itemSetTier{text: text, reached: reached})
	}
	if active >= 0 {
		view.tiers[active].active = true
	}
	return view
}

// itemSetBonus abbreviates a tier: stats sharing a value are listed once.
func (a *App) itemSetBonus(bonus synergy.Bonus) string {
	names := [synergy.Stats]string{"STR", "DEX", "REC", "INT", "WIS", "LUC", "HP", "MP", "SP"}
	for i, label := range []string{a.tr(12433), a.tr(12434), a.tr(12435), a.tr(12436), a.tr(12437), a.tr(12438)} {
		names[synergy.AtkMelee+i] = label
	}
	var parts []string
	var done [synergy.Stats]bool
	six := bonus[:synergy.Luc+1]
	if six[0] != 0 && slices.Min(six) == slices.Max(six) {
		parts = append(parts, fmt.Sprintf("%s +%d", a.tr(12439), six[0]))
		for i := range six {
			done[i] = true
		}
	}
	for i, v := range bonus {
		if v == 0 || done[i] {
			continue
		}
		group := []string{}
		for j := i; j < synergy.Stats; j++ {
			if bonus[j] == v && !done[j] {
				group, done[j] = append(group, names[j]), true
			}
		}
		parts = append(parts, fmt.Sprintf("%s +%d", strings.Join(group, "/"), v))
	}
	return strings.Join(parts, ", ")
}

type itemSetLayout struct {
	lines    []itemDetailLine
	iconRows int
	height   int
}

// layoutItemSet keeps the window within the item tooltip's height: when every
// tier does not fit, only the active one and the next remain.
func layoutItemSet(f *ui.Font, view *itemSetView, limit int) itemSetLayout {
	build := func(tiers []itemSetTier) itemSetLayout {
		out := itemSetLayout{iconRows: (len(view.pieces) + setIconsPerRow - 1) / setIconsPerRow}
		add := func(text string, color [4]float32) {
			for _, glyphs := range wrapTooltip(f, text, color) {
				var line strings.Builder
				for _, g := range glyphs {
					line.WriteRune(g.char)
				}
				out.lines = append(out.lines, itemDetailLine{line.String(), color})
			}
		}
		add(view.title, setTitleColor)
		for _, tier := range tiers {
			color := setOffColor
			switch {
			case tier.active:
				color = setActiveColor
			case tier.reached:
				color = setWornColor
			}
			add(tier.text, color)
		}
		out.height = 2*setPadding + len(out.lines)*setLine + out.iconRows*setIconStep
		return out
	}
	full := build(view.tiers)
	if full.height <= limit || len(view.tiers) <= 2 {
		return full
	}
	first := 0
	for i, tier := range view.tiers {
		if tier.active {
			first = i
		}
	}
	first = min(first, len(view.tiers)-2)
	return build(view.tiers[first : first+2])
}

// drawItemSet places the window left of the tooltips, or right when it does
// not fit there. It is never larger than the item tooltip (limit).
func (a *App) drawItemSet(id uint16, f *ui.Font, tooltipLeft, tooltipRight, top, limit, w, h int, scale float32) {
	if id == 0 {
		return
	}
	view := a.itemSetView(id)
	if view == nil {
		return
	}
	layout := layoutItemSet(f, view, limit)
	scale *= min(1, float32(limit)/float32(layout.height))
	width, height := int(setWindowWidth*scale), int(float32(layout.height)*scale)
	left := tooltipLeft - width
	if left < 0 {
		left = min(tooltipRight, max(0, w-width))
	}
	top = max(0, min(top, h-height))
	a.drawTipBox(left, top, setWindowWidth, layout.height, scale)
	y := float32(top) + setPadding*scale
	text := func(line itemDetailLine) {
		x := float32(left) + setPadding*scale
		f.DrawScaled(a.sprites, line.text, x+scale, y+scale, scale, [4]float32{0, 0, 0, 1}, 185)
		f.DrawScaled(a.sprites, line.text, x, y, scale, line.color, 185)
		y += setLine * scale
	}
	text(layout.lines[0])
	for i, piece := range view.pieces {
		file, uv, ok := ui.ItemIcon(piece.def.Type, piece.def.Icon)
		if !ok || a.assets == nil {
			continue
		}
		tex := a.assets.Texture("interface/" + file)
		if tex == nil {
			continue
		}
		x := float32(left) + float32(setPadding+i%setIconsPerRow*setIconStep)*scale
		iy := y + float32(i/setIconsPerRow*setIconStep)*scale
		if piece.worn {
			a.sprites.Draw(tex, x, iy, setIcon*scale, setIcon*scale, uv.U0, uv.V0, uv.U1, uv.V1, white)
		} else {
			a.sprites.DrawGrayscale(tex, x, iy, setIcon*scale, setIcon*scale, uv.U0, uv.V0, uv.U1, uv.V1, [4]float32{.5, .5, .5, 1})
		}
	}
	y += float32(layout.iconRows*setIconStep) * scale
	for _, line := range layout.lines[1:] {
		text(line)
	}
}
