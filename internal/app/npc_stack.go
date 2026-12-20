package app

import "github.com/Spelunkern/Shaiya-GX/internal/ui"

// npcFrame is the frame of the NPC window drawShop shows, following its
// branches, so the window can take its place in the window stack: Game.exe
// keeps the NPC windows in the same window list as the others, so a skill
// bar or the inventory does not cover them when they are in front.
func (a *App) npcFrame(w, h int) (personalFrame, bool) {
	if a.state == nil {
		return personalFrame{}, false
	}
	v := &a.shop
	e := a.state.Entities[v.npcID]
	if e == nil {
		if v.npcID == 0 && a.remoteWarehouseOpen() && a.bankUI != nil {
			return personalFrame{&a.bankUI.Position, a.bankUI.Origin, ui.WarehouseWidth, ui.WarehouseHeight}, true
		}
		return personalFrame{}, false
	}
	if a.auctionBoard(v.npcID) {
		x, y, width := a.auctionPanel(w, h)
		return personalFrame{&a.auction.position, func(int, int) (int, int) { return x, y }, width, auctionHeight(h)}, true
	}
	if v.talk && a.npcTalkUI != nil {
		return personalFrame{&a.npcTalkUI.Position, a.npcTalkUI.Origin, ui.NPCTalkWidth, ui.NPCTalkHeight}, true
	}
	quest := func() (personalFrame, bool) {
		height := 391
		if a.npcQuest.selected != 0 {
			height = 512
		}
		return personalFrame{&a.npcQuestUI.Position, a.npcQuestUI.Origin, ui.NPCQuestWidth, height}, true
	}
	if v.questMode && a.npcQuestUI != nil {
		return quest()
	}
	if _, ok := a.houseKind(e); ok {
		if a.guildHouseUI == nil {
			return personalFrame{}, false
		}
		return personalFrame{&a.guildHouseUI.Position, a.guildHouseUI.Origin, ui.GuildHouseWidth, ui.GuildHouseHeight}, true
	}
	forge := func() (personalFrame, bool) {
		if a.blacksmithUI == nil {
			return personalFrame{}, false
		}
		bw, bh := a.blacksmithUI.Size()
		return personalFrame{&a.blacksmithUI.Position, a.blacksmithUI.Origin, bw, bh}, true
	}
	if a.recreator(e) {
		return forge()
	}
	if a.emblemNPC(e) {
		if a.emblemUI == nil {
			return personalFrame{}, false
		}
		return personalFrame{&a.emblemUI.Position, a.emblemUI.Origin, ui.EmblemWidth, ui.EmblemHeight}, true
	}
	if e.NpcType == 4 && a.pvpRewardUI != nil {
		return personalFrame{&a.pvpRewardUI.Position, a.pvpRewardUI.Origin, ui.PvPRewardWidth, ui.PvPRewardHeight}, true
	}
	if e.NpcType == 11 && a.guildDirectoryUI != nil {
		return personalFrame{&a.guildDirectoryUI.Position, a.guildDirectoryUI.Origin, ui.GuildDirectoryWidth, ui.GuildDirectoryHeight}, true
	}
	if e.NpcType == 2 && a.gateUI != nil {
		return personalFrame{&a.gateUI.Position, a.gateUI.Origin, ui.GatekeeperWidth, ui.GatekeeperHeight}, true
	}
	if e.NpcType == 3 && a.blacksmithUI != nil {
		return forge()
	}
	if e.NpcType == 6 && a.bankUI != nil {
		return personalFrame{&a.bankUI.Position, a.bankUI.Origin, ui.WarehouseWidth, ui.WarehouseHeight}, true
	}
	if e.NpcType != 1 && e.NpcType != 6 && a.npcQuestUI != nil {
		return quest()
	}
	if e.NpcType == 1 && a.marketUI != nil {
		return personalFrame{&a.marketUI.Position, a.marketUI.Origin, ui.MarketWidth, ui.MarketHeight}, true
	}
	return personalFrame{}, false
}
