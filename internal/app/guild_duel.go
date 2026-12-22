package app

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/game"
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
)

type guildDuelView struct {
	requestSerial uint64
	inviteUntil   float64
}

func (a *App) confirmedGuildDuel(p []byte) {
	if a.state == nil {
		return
	}
	d, v := &a.state.GuildDuel, &a.guildDuel
	hide := func() {
		if a.guildDuelMessage != nil {
			a.guildDuelMessage.Visible = false
		}
	}
	player := func(id uint32) map[string]string { return map[string]string{"p": a.playerName(id)} }
	switch proto.Op(p) {
	case proto.GuildDuelRequest: // 0x562d00
		if d.Phase == game.DuelIncoming {
			v.inviteUntil = a.clock + 10
		} else {
			a.duelSay(7, 5340, map[string]string{"p": a.playerName(a.state.SelfID), "t": a.playerName(d.Opponent)})
		}
	case proto.GuildDuelAnswer: // 0x562dd0
		id := d.Response.Player
		_, seen := a.state.Entities[id]
		switch {
		case d.Response.Result == 0 && seen:
			a.duelSay(7, 5341, player(id))
		case d.Response.Result == 0:
			a.duelSay(7, 5342, nil)
		case d.Response.Result == 2 && seen:
			a.duelSay(7, 5343, player(id))
		case d.Response.Result == 2:
			a.duelSay(7, 5344, nil)
		case d.Response.Result == 3 && id != a.state.SelfID:
			a.duelSay(7, 5345, nil)
		default:
			return
		}
		hide()
		a.playUISound("ui_error001.ogg")
	case proto.GuildDuelCountdown:
		a.duel.countdownUntil, a.duel.countdownSaid = a.clock+5, 0
		a.duel.guildEffect = a.startDuelEffect("Effect/Guild.EFT", d.CenterX, d.CenterZ)
		hide()
	case proto.GuildDuelStart:
		a.duelSay(0, 5316, nil)
	case proto.GuildDuelLeave: // 0x421e00 and, for deaths, 0x42278d
		id, self := d.LastLeave.Player, d.LastLeave.Player == a.state.SelfID
		own, other := 5332, 5333
		if d.LastLeave.Result == 3 {
			own, other = 5337, 5338
		}
		if self {
			a.duelSay(7, own, nil)
		} else {
			a.duelSay(7, other, player(id))
		}
	case proto.GuildDuelResult: // 0x421f90
		name := a.state.Guild.Name
		if d.Outcome == 2 {
			name = a.state.Guild.Directory[d.OpponentGuild].Name
		}
		if d.Outcome == 1 || d.Outcome == 2 {
			a.duelSay(7, 5317, map[string]string{"b": name})
		} else {
			a.duelSay(7, 5312, nil)
		}
	}
}

func (a *App) updateGuildDuelInvite(in *platform.Input, w, h int) bool {
	if a.state == nil || a.guildDuelMessage == nil {
		return false
	}
	d, v := &a.state.GuildDuel, &a.guildDuel
	if d.RequestSerial != v.requestSerial {
		v.requestSerial = d.RequestSerial
		if d.Phase == game.DuelIncoming {
			a.playUISound("ui_party001.ogg") // native 0x572e92 and friends: an incoming request
			id := 5340
			a.guildDuelMessage.Open(a.msg.Format(id, map[string]string{"p": a.playerName(d.Opponent), "t": a.playerName(a.state.SelfID)}), true)
			if v.inviteUntil == 0 {
				v.inviteUntil = a.clock + 10
			}
		}
	}
	if !a.guildDuelMessage.Visible {
		return false
	}
	if d.Phase != game.DuelIncoming || a.clock >= v.inviteUntil {
		a.guildDuelMessage.Visible = false
		return false
	}
	if result := a.guildDuelMessage.Update(in, w, h); result != ui.MessageNone {
		accept := result == ui.MessageOK
		if accept && (a.state.Duel.Phase != game.DuelNone || a.state.Exchange.Active) {
			accept = false
			a.questMessageID(12125)
		}
		if err := a.world.Send(proto.GuildDuelAnswerPacket(accept)); err != nil {
			a.backToLoginID(12118)
			return true
		}
		if !accept {
			d.Phase = game.DuelNone
		}
	}
	return true
}

func (a *App) guildDuelCommand(text string) bool {
	fields := strings.Fields(text)
	if len(fields) == 0 || !strings.EqualFold(fields[0], "/guildduel") {
		return false
	}
	e := a.state.Entities[a.state.Target]
	if len(fields) > 1 {
		e = nil
		name := strings.Join(fields[1:], " ")
		for _, candidate := range a.state.Entities {
			if candidate.Kind == game.KindUser && candidate.Shape != nil && strings.EqualFold(candidate.Shape.Name, name) {
				e = candidate
				break
			}
		}
	}
	if a.state.Guild.ID == 0 || a.state.Guild.Rank == 0 || a.state.Guild.Rank > 4 || a.state.GuildDuel.Phase != game.DuelNone || a.state.Duel.Phase != game.DuelNone || a.state.Exchange.Active || e == nil || e.Kind != game.KindUser || e.ID == a.state.SelfID || e.GuildID == 0 || e.GuildID == a.state.Guild.ID {
		a.questMessageID(12126)
		return true
	}
	if err := a.world.Send(proto.GuildDuelRequestPacket(e.ID)); err != nil {
		a.backToLoginID(12119)
	}
	return true
}
