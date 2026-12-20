package app

import (
	"strconv"

	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func (a *App) confirmedGuildRanking(p []byte) {
	if a.state == nil {
		return
	}
	switch proto.Op(p) {
	case proto.GuildRankingNotice:
		// Native 0x5695e0: the news sound, then the notice (style 24, the
		// screen notice) with 8000 for an opening hour, 8001 at the opening,
		// 8002 ten minutes and 8053 one minute before the close.
		n := a.state.Guild.RankingNotice
		id, values := 0, map[string]string(nil)
		switch {
		case n.Kind < 24:
			id, values = 8000, map[string]string{"b": strconv.Itoa(int(n.Kind))}
		case n.Kind == 100:
			id = 8001
		case n.Kind == 101:
			id = 8002
		case n.Kind == 102:
			id = 8053
		}
		a.playNewsSound()
		if id != 0 {
			a.systemMessage(24, id, values)
		}
	case proto.GuildRankingList:
		a.guild.directoryDirty = true
		a.systemMessage(7, 8054, nil) // native 0x56a0d0: FUN_0041f6b0(7, 8054)
	}
}

// guildPointsVisible: the window exists on the ranking battle map only
// (0x49ee40: FUN_004cbca0 == 2, map 50) and N toggles it (SysMsg 8008).
func (a *App) guildPointsVisible() bool {
	return a.state != nil && a.guildPointUI != nil && a.state.MapID == 50 && !a.guild.pointsHidden
}

func (a *App) updateGuildPoints(in *platform.Input) bool {
	if a.state == nil || a.state.MapID != 50 {
		return false
	}
	for _, r := range in.Chars {
		if r == 'n' || r == 'N' {
			a.guild.pointsHidden = !a.guild.pointsHidden
			return true
		}
	}
	if a.guildPointsVisible() && a.guildPointUI.Update(in) {
		a.guild.pointsHidden = true
		return true
	}
	return false
}

// drawGuildRanking draws the ranking battle point window (0x49ee40): the
// guild's points, the top guild of the country and its points.
func (a *App) drawGuildRanking(w, h int) {
	if !a.guildPointsVisible() {
		return
	}
	v := a.state.Guild.RankingPoints
	top := ""
	if info, ok := a.state.Guild.Directory[v.Leader]; ok {
		top = info.Name
	}
	a.guildPointUI.Draw(a.sprites, a.font,
		[3]string{a.msg.Get(8036), a.msg.Get(8056), a.msg.Get(8055)},
		[3]string{strconv.FormatUint(uint64(v.Points), 10), top, strconv.FormatUint(uint64(v.Maximum), 10)})
}
