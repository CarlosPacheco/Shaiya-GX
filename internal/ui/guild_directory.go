package ui

import (
	"fmt"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

// Rows follow 0x49a560: first row at +0x6e, 0x1b apart, 12 rows (limit 0x144).
const GuildDirectoryWidth, GuildDirectoryHeight, GuildDirectoryRows = 586, 489, 12

type GuildDirectory struct {
	Position                            WindowPosition
	frame                               *render.Texture
	close, join, create, leave, disband Button
	sorts                               [4]Button // Rank, Name, Point, Master (0x49be22..0x49bfb4)
	message                             Button    // the selected guild's message (0x49c1d9)
	held                                int
	// NPCName and Subtitle are the two centred titles (+0x86, +0x16 / +0x2f).
	NPCName, Subtitle string
	// Text is the guild master's explanation (SysMsg 5179), a 200 px text
	// box at (26, 102) (0x49c7b4).
	Text string
}

func NewGuildDirectory(t Textures) (*GuildDirectory, error) {
	ld := &loader{t: t}
	p := &GuildDirectory{frame: ld.get("guild_manager_list.png"), held: -1}
	p.close = nativeClose(ld.get("talk1_close_button.png"), 557, 7)
	// 0x49c4d1..0x49c6d1: the buttons sit at x 26 / 140, y 289 / 327, with
	// 90x27 hit areas.
	p.join = Button{Tex: ld.get("guild_master_button.png"), OffX: 140, OffY: 289, DrawW: 128, DrawH: 32, HitW: 90, HitH: 27}
	for state, col := range []int{0, 1, 2, 2, 3} {
		p.join.UV[state] = UV{float32(col) / 4, .25, float32(col+1) / 4, .5}
	}
	p.create = Button{Tex: p.join.Tex, OffX: 26, OffY: 289, DrawW: 128, DrawH: 32, HitW: 90, HitH: 27}
	p.leave = Button{Tex: p.join.Tex, OffX: 26, OffY: 327, DrawW: 128, DrawH: 32, HitW: 90, HitH: 27}
	p.disband = Button{Tex: p.join.Tex, OffX: 140, OffY: 327, DrawW: 128, DrawH: 32, HitW: 90, HitH: 27}
	for state, col := range []int{0, 1, 2, 2, 3} {
		p.create.UV[state] = UV{float32(col) / 4, 0, float32(col+1) / 4, .25}
		p.leave.UV[state] = UV{float32(col) / 4, .5, float32(col+1) / 4, .75}
		p.disband.UV[state] = UV{float32(col) / 4, .75, float32(col+1) / 4, 1}
	}
	// The column headers are sort buttons, four states stacked in their
	// textures; missing textures leave the header out.
	if optional, ok := t.(interface{ OptionalInterface(string) *render.Texture }); ok {
		for i, s := range [4]struct {
			name                     string
			x, drawW, hitW, texWidth int
		}{{"guild_manager_sort_ranking.png", 269, 32, 25, 32}, {"guild_manager_sort_name.png", 296, 128, 115, 128}, {"guild_manager_sort_point.png", 412, 64, 61, 64}, {"guild_manager_sort_master.png", 474, 128, 100, 128}} {
			b := Button{Tex: optional.OptionalInterface(s.name), OffX: s.x, OffY: 69, DrawW: s.drawW, DrawH: 32, HitW: s.hitW, HitH: 29}
			for state, row := range []int{0, 1, 2, 2, 3} {
				b.UV[state] = UV{0, float32(row) / 4, 1, float32(row+1) / 4}
			}
			p.sorts[i] = b
		}
		// 0x49c1d9: guild_message_button.tga, four states side by side,
		// at (468, 458) with a 90x27 hit area.
		p.message = Button{Tex: optional.OptionalInterface("guild_message_button.png"), OffX: 468, OffY: 458, DrawW: 128, DrawH: 32, HitW: 90, HitH: 27}
		for state, col := range []int{0, 1, 2, 2, 3} {
			p.message.UV[state] = UV{float32(col) / 4, 0, float32(col+1) / 4, 1}
		}
	}
	return p, ld.err
}

func (p *GuildDirectory) Origin(w, h int) (int, int) {
	return p.Position.Origin(w, h, GuildDirectoryWidth, GuildDirectoryHeight, min(32, max(0, w-GuildDirectoryWidth)), min(82, max(0, h-GuildDirectoryHeight)))
}

// MessageClicked reports a click on Message; it needs a selected guild.
func (p *GuildDirectory) MessageClicked(in *platform.Input, w, h int, selected bool) bool {
	if p.message.Tex == nil {
		return false
	}
	p.message.OriginX, p.message.OriginY = p.Origin(w, h)
	p.message.Disabled = !selected
	return p.message.Update(in)
}

// SortClicked is the sort mode of a header clicked this frame (1 Rank,
// 2 Name, 3 Point, 4 Master), or 0.
func (p *GuildDirectory) SortClicked(in *platform.Input, w, h int) int {
	x, y := p.Origin(w, h)
	for i := range p.sorts {
		b := &p.sorts[i]
		if b.Tex == nil {
			continue
		}
		b.OriginX, b.OriginY = x, y
		if b.Update(in) {
			return i + 1
		}
	}
	return 0
}

func (p *GuildDirectory) Update(in *platform.Input, w, h, count, offset int, canJoin, canCreate, canLeave, canDisband bool) (row, scroll int, join, create, leave, disband, close bool) {
	x, y := p.Origin(w, h)
	p.close.OriginX, p.close.OriginY = x, y
	p.join.OriginX, p.join.OriginY, p.join.Disabled = x, y, !canJoin
	p.create.OriginX, p.create.OriginY, p.create.Disabled = x, y, !canCreate
	p.leave.OriginX, p.leave.OriginY, p.leave.Disabled = x, y, !canLeave
	p.disband.OriginX, p.disband.OriginY, p.disband.Disabled = x, y, !canDisband
	close, join, create, leave, disband = p.close.Update(in), p.join.Update(in), p.create.Update(in), p.leave.Update(in), p.disband.Update(in)
	row, scroll = -1, max(0, min(offset, max(0, count-GuildDirectoryRows)))
	hit := -1
	if in.MouseX >= x+0x112 && in.MouseX <= x+0x230 && in.MouseY >= y+0x6e && in.MouseY < y+0x6e+GuildDirectoryRows*0x1b {
		if in.Wheel != 0 {
			delta := 1
			if in.Wheel < 0 {
				delta = -1
			}
			scroll = max(0, min(max(0, count-GuildDirectoryRows), scroll-delta))
		}
		if rel := in.MouseY - y - 0x6e; rel%0x1b <= 0x12 {
			hit = rel / 0x1b
		}
	}
	if in.Pressed {
		p.held = hit
	}
	if in.Clicked {
		if hit >= 0 && hit == p.held && scroll+hit < count {
			row = scroll + hit
		}
		p.held = -1
	}
	return
}

func (p *GuildDirectory) Draw(s render.QuadDrawer, f *Font, blank *render.Texture, w, h int, entries []proto.GuildInfo, offset int, selected uint32, canJoin, canCreate, canLeave, canDisband bool) {
	x, y := p.Origin(w, h)
	s.Draw(p.frame, float32(x), float32(y), GuildDirectoryWidth, GuildDirectoryHeight, 0, 0, 586.0/1024, 489.0/512, white)
	if p.NPCName != "" {
		f.Draw(s, p.NPCName, x+0x86-f.Width(p.NPCName)/2, y+0x16, white, 0)
	}
	if p.Subtitle != "" {
		f.Draw(s, p.Subtitle, x+0x86-f.Width(p.Subtitle)/2, y+0x2f, white, 0)
	}
	if p.Text != "" {
		for i, line := range wrapLines(f, p.Text, 200) {
			if i >= 10 {
				break
			}
			f.Draw(s, line, x+26, y+102+i*18, white, 200)
		}
	}
	for i := range p.sorts {
		if b := &p.sorts[i]; b.Tex != nil {
			b.OriginX, b.OriginY = x, y
			b.Draw(s)
		}
	}
	if p.message.Tex != nil {
		p.message.OriginX, p.message.OriginY = x, y
		p.message.Disabled = selected == 0
		p.message.Draw(s)
	}
	for i := 0; i < GuildDirectoryRows && offset+i < len(entries); i++ {
		g := entries[offset+i]
		rowY := y + 0x6e + i*0x1b
		if g.ID == selected {
			s.Draw(blank, float32(x+0x112), float32(rowY), 0x11f, 0x13, 0, 0, 1, 1, [4]float32{.28, .23, .15, .55})
		}
		rank, points := " - ", " - "
		if g.Rank <= 30 {
			rank, points = fmt.Sprintf("%3d", g.Rank), fmt.Sprint(g.Points)
		}
		f.Draw(s, rank, x+0x112, rowY, white, 0)
		f.Draw(s, g.Name, x+0x131, rowY, white, 0)
		f.Draw(s, points, x+0x19f, rowY, white, 0)
		f.Draw(s, g.Master, x+0x1e0, rowY, white, 0)
	}
	p.close.OriginX, p.close.OriginY = x, y
	p.join.OriginX, p.join.OriginY, p.join.Disabled = x, y, !canJoin
	p.create.OriginX, p.create.OriginY, p.create.Disabled = x, y, !canCreate
	p.leave.OriginX, p.leave.OriginY, p.leave.Disabled = x, y, !canLeave
	p.disband.OriginX, p.disband.OriginY, p.disband.Disabled = x, y, !canDisband
	p.close.Draw(s)
	p.join.Draw(s)
	p.create.Draw(s)
	p.leave.Draw(s)
	p.disband.Draw(s)
}
