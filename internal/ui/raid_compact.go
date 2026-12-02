package ui

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
)

const RaidCompactWidth, RaidCompactHeight = 160, 336

func (p *PartyPanel) RaidCompactVisible() bool { return p.raidCompact }

// RaidCompactGroups reports whether the group tabs are drawn above the rows.
func (p *PartyPanel) RaidCompactGroups() bool { return p.raidGroups }
func (p *PartyPanel) RaidCompactOrigin(w, h int) (int, int) {
	height := 6 * PartyRowHeight
	if p.raidGroups {
		height += 24
	}
	return p.RaidCompactPosition.Origin(w, h, RaidCompactWidth, height, 25, 150)
}

// RaidGroupUsed reports whether any of the group's six slots in the raid
// starting at base holds a member.
func RaidGroupUsed(slots map[uint16]uint32, base, group int) bool {
	for i := 0; i < 6; i++ {
		if slots[uint16(base+group*6+i)] != 0 {
			return true
		}
	}
	return false
}

// syncRaidGroup keeps the compact list on your own raid and on a group that
// has members (yours by default).
func (p *PartyPanel) syncRaidGroup(self uint32, slots map[uint16]uint32) {
	for slot, id := range slots {
		if id == self && int(slot) < proto.RaidSlots {
			p.raidBase = int(slot) / proto.RaidPageSlots * proto.RaidPageSlots
			if !p.raidGroupInitialized || !p.raidGroups || !RaidGroupUsed(slots, p.raidBase, p.raidGroup) {
				p.raidGroup, p.raidGroupInitialized = int(slot)%proto.RaidPageSlots/6, true
			}
			return
		}
	}
}

func (p *PartyPanel) RaidCompactMemberAt(w, h, mouseX, mouseY int, self uint32, slots map[uint16]uint32) uint32 {
	p.syncRaidGroup(self, slots)
	x, y := p.RaidCompactOrigin(w, h)
	if p.raidGroups {
		y += 24
	}
	if mouseX < x || mouseX >= x+RaidCompactWidth || mouseY < y || mouseY >= y+6*PartyRowHeight {
		return 0
	}
	return slots[uint16(p.raidBase+p.raidGroup*6+(mouseY-y)/PartyRowHeight)]
}

// RaidCompactSlotAt is the slot shown under the pointer in the compact union
// window (empty rows included), or -1.
func (p *PartyPanel) RaidCompactSlotAt(w, h, mouseX, mouseY int, self uint32, slots map[uint16]uint32) int {
	p.syncRaidGroup(self, slots)
	x, y := p.RaidCompactOrigin(w, h)
	if p.raidGroups {
		y += 24
	}
	if mouseX < x || mouseX >= x+RaidCompactWidth || mouseY < y || mouseY >= y+6*PartyRowHeight {
		return -1
	}
	return p.raidBase + p.raidGroup*6 + (mouseY-y)/PartyRowHeight
}

// Native compact raid view: 0x514a30, 0x514f70 and 0x5152c0.
func (p *PartyPanel) UpdateRaidCompact(in *platform.Input, w, h int, self uint32, slots map[uint16]uint32) (uint32, bool) {
	p.syncRaidGroup(self, slots)
	x, y := p.RaidCompactOrigin(w, h)
	height := 6 * PartyRowHeight
	tab := -1
	if p.raidGroups {
		height += 24
		if in.MouseX >= x+20 && in.MouseX < x+140 && in.MouseY >= y+7 && in.MouseY < y+30 {
			tab = (in.MouseX - x - 20) / 24
		}
	}
	id := p.RaidCompactMemberAt(w, h, in.MouseX, in.MouseY, self, slots)
	if in.Pressed {
		p.raidCompactHeld, p.raidTabHeld = id, tab+1
	}
	selected := uint32(0)
	if in.Clicked {
		if p.raidTabHeld == tab+1 && tab >= 0 && tab < 5 && RaidGroupUsed(slots, p.raidBase, tab) {
			p.raidGroup, p.raidGroupInitialized = tab, true
		} else if p.raidCompactHeld == id {
			selected = id
		}
		p.raidCompactHeld, p.raidTabHeld = 0, 0
	}
	inside := in.MouseX >= x && in.MouseX < x+RaidCompactWidth && in.MouseY >= y && in.MouseY < y+height
	return selected, inside && (in.Pressed || in.Clicked || in.MouseDown || in.RightPressed || in.RightDown || in.Wheel != 0)
}

func (p *PartyPanel) DrawRaidCompact(s render.QuadDrawer, f *Font, w, h int, self uint32, members []proto.PartyMember, slots map[uint16]uint32, leader, target uint32) {
	p.syncRaidGroup(self, slots)
	x, y := p.RaidCompactOrigin(w, h)
	if p.raidGroups {
		tint := [4]float32{1, 1, 1, 1}
		for group := 0; group < 5; group++ {
			v := float32(0)
			switch {
			case !RaidGroupUsed(slots, p.raidBase, group):
				v = .75 // an empty group stays grey: nothing to show there
			case group == p.raidGroup:
				v = .25
			}
			s.Draw(p.raidSelector, float32(x+20+group*24), float32(y+7), 32, 32, float32(group)/8, v, float32(group+1)/8, v+.25, tint)
		}
		y += 24
	}
	for row := 0; row < 6; row++ {
		id := slots[uint16(p.raidBase+p.raidGroup*6+row)]
		for _, member := range members {
			if member.ID == id && id != 0 {
				p.drawMemberOpacity(s, f, x, y+row*PartyRowHeight, member, leader, target, 1)
				break
			}
		}
	}
}
