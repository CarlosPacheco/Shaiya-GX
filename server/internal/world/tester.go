package world

import (
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/config"
	"github.com/Spelunkern/Shaiya-GX/server/internal/db"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

// A tester is a normal player who may also use a few commands that only change
// their own character or view. AdminLevel marks the account; Admin stays 0, so
// nothing that affects other players or grants attributes is reachable.
const testerAdminLevel = 1

func accountIsTester(a db.Account) bool {
	return config.TesterRole() && !a.Admin && a.AdminLevel == testerAdminLevel
}

func testerCommand(command string, args []string) bool {
	switch command {
	case "/getitem", "/cmove", "/cure", "/turbo", "/iclear", "/weather":
		return true
	case "/set":
		if len(args) == 0 {
			return false
		}
		switch strings.ToLower(args[0]) {
		case "level", "money", "kill":
			return true
		}
	}
	return false
}

func (s *Session) sendTesterRole() {
	if s.char == nil || !s.isTester {
		return
	}
	w := packet.New(packet.Opcode(proto.GXTester))
	w.U32(s.char.ID)
	s.send(w.MustFinish(), "GX tester role")
	if s.gmTurbo {
		s.gmReply("") // turbo survives a map change or another character
	}
}
