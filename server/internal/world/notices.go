package world

import (
	"fmt"
	"strings"

	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

func validNoticeMessage(message string) bool {
	return strings.TrimSpace(message) != "" && len(encodeText(message)) <= maxChatMessageLen &&
		!strings.ContainsAny(message, "\x00\r\n")
}

func broadcastNotice(message string) {
	w := packet.New(packet.Opcode(proto.GXServerNotice))
	writeChatText(w, message)
	frame := w.MustFinish()
	for _, p := range AllPlayers() {
		p.Send(frame, "global server notice")
	}
}

func (s *Session) gmNotice(message string) error {
	if !validNoticeMessage(message) {
		return fmt.Errorf("usage: /notice message")
	}
	broadcastNotice(message)
	return nil
}
