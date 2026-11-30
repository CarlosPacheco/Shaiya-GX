package world

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/logx"
)

func TestExpiredGroupInviteDoesNotJoin(t *testing.T) {
	logger, err := logx.New("gx_world_test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		packet func(bool, uint32) []byte
		answer func(*Session, []byte)
	}{
		{"party", proto.PartyAnswerPacket, (*Session).handlePartyAnswer},
		{"raid", proto.RaidAnswerPacket, (*Session).handleRaidAnswer},
	} {
		t.Run(tc.name, func(t *testing.T) {
			player := func(id uint32, name string) *ConnectedPlayer {
				a, b := net.Pipe()
				t.Cleanup(func() { a.Close(); b.Close() })
				go io.Copy(io.Discard, b)
				p := RegisterPlayer(db.Character{ID: id, Name: name, MapID: 1}, nil, false, FactionLight, &connWriter{conn: a}, logger)
				t.Cleanup(p.Unregister)
				return p
			}
			leader := player(992101, "ExpiryLeader")
			invitee := player(992102, "ExpiryGuest")
			partyMu.Lock()
			invitee.inviterID, invitee.inviteDeadline = leader.CharacterID, time.Now().Add(-time.Second)
			partyMu.Unlock()

			tc.answer(&Session{player: invitee}, tc.packet(true, invitee.CharacterID))

			partyMu.Lock()
			defer partyMu.Unlock()
			if partyOf(leader) != nil || partyOf(invitee) != nil {
				t.Fatalf("answering an expired %s invitation created a group", tc.name)
			}
			if invitee.inviterID != 0 {
				t.Fatal("expired invitation is still pending")
			}
		})
	}
}
