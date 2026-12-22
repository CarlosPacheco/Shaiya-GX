package world

import (
	"fmt"
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/server/internal/packet"
)

const gmMapClickLabel = "GM map click"
const gmMapReturnLabel = "GM map click fallback"

type gmMapLanding struct {
	at     proto.MapPosition
	until  time.Time
	origin pendingTeleport
}

func (s *Session) sendFrameGMMapLanding(at proto.MapPosition, rollback bool) {
	w := packet.New(packet.Opcode(proto.GXGMMapTeleport))
	w.U32(at.ID)
	w.U16(at.MapID)
	w.F32(at.X)
	w.F32(at.Y)
	w.F32(at.Z)
	if rollback {
		w.U8(1)
	}
	s.send(w.MustFinish(), "GX GM map landing")
}

func (s *Session) confirmGMMapLanding(at proto.MapPosition, now time.Time) {
	pending := s.gmMapLanding
	if pending.at.ID == 0 || !now.Before(pending.until) || at.ID != s.char.ID ||
		at.MapID != realMap(s.char.MapID) || at.MapID != pending.at.MapID ||
		at.X != pending.at.X || at.Z != pending.at.Z {
		return
	}
	if math.IsNaN(float64(at.Y)) {
		s.cancelGMMapLanding("GM: no supported floor at the map destination.")
		return
	}
	if !validPlayerHeight(at.Y) {
		return
	}
	s.gmMapLanding = gmMapLanding{}
	s.char.PosY = at.Y
	s.movement = playerMovement{}
	_ = s.initPlayerMovement(now)
	s.syncPlayer()
	s.savePosition()
	s.sendToViewers(buildCharacterMove(s.char, 0, uint16(s.char.Dir)), "GM map landing height")
	s.replyGMMapPosition(at.MapID)
}

func (s *Session) cancelGMMapLanding(message string) {
	from := s.gmMapLanding.origin
	s.gmMapLanding = gmMapLanding{}
	s.applyTeleport(from.MapID, from.X, from.Y, from.Z, gmMapReturnLabel, true)
	s.gmReply(message)
}

// A click may land inside a portal. Wait until the GM leaves the volume
// before accepting automatic contact or a delayed client portal request.
func (s *Session) blocksGMMapPortal() bool {
	if s.gmMapLanding.at.ID != 0 {
		return true
	}
	if s.gmPortalBlocked {
		_, s.gmPortalBlocked = FindPortalAt(s.char.MapID, s.char.PosX, s.char.PosY, s.char.PosZ, s.faction)
	}
	return s.gmPortalBlocked
}

func (s *Session) handleGMMapTeleport(p []byte) {
	if s.char == nil {
		return
	}
	if !s.isAdmin && !s.isTester {
		s.gmReply("GM: access denied.")
		return
	}
	if at, ok := proto.DecodeGMMapLanding(p); ok {
		s.confirmGMMapLanding(at, time.Now())
		return
	}
	if s.gmMapLanding.at.ID != 0 {
		s.gmReply("GM: a map landing is already pending.")
		return
	}
	if tradeFor(s.char.ID) != nil {
		s.gmReply("GM: finish trading before teleporting.")
		return
	}
	mapID, u, v, err := proto.DecodeGMMapTeleport(p)
	if err == nil {
		err = s.gmMapTeleport(mapID, u, v, len(p) == 13)
	}
	if err != nil {
		s.gmReply("GM: " + err.Error() + ".")
	}
}

func (s *Session) gmMapTeleport(mapID uint16, u, v float32, resolvedLanding bool) error {
	if isInstanceZone(mapID) {
		return fmt.Errorf("unknown map")
	}
	zone := s.destinationZone(mapID)
	size, ok := mapSize(zone)
	if !ok || size <= 0 {
		return fmt.Errorf("unknown map")
	}
	x, z := u*size, (1-v)*size
	if x < 0 || z < 0 || x > size || z > size {
		return fmt.Errorf("destination is outside the playable map")
	}
	// World holds no floor geometry: the height is a hint the client places
	// on its floor.
	hint := float32(0)
	if s.char.MapID == zone {
		hint = s.char.PosY
	}
	at, ok := nearbyMapDestination(zone, size, x, hint, z)
	if !ok {
		return fmt.Errorf("no walkable destination within 32 units")
	}

	s.cancelMove()
	s.cast = nil
	s.syncPlayerSpeed(false)
	s.autoAttack = false
	s.useNpc(0)
	label := "GM map teleport"
	if resolvedLanding {
		label = gmMapClickLabel
	}
	if !s.applyTeleport(zone, at[0], at[1], at[2], label, true) ||
		s.char.MapID != zone || math.Abs(float64(s.char.PosX-at[0])) > .001 || math.Abs(float64(s.char.PosZ-at[2])) > .001 {
		return fmt.Errorf("destination unavailable")
	}
	if !resolvedLanding {
		s.replyGMMapPosition(mapID)
	}
	return nil
}

func (s *Session) replyGMMapPosition(mapID uint16) {
	s.gmReply(fmt.Sprintf("GM: map %d, X %.2f Y %.2f Z %.2f.", mapID, s.char.PosX, s.char.PosY, s.char.PosZ))
}

// nearbyMapDestination prefers the exact click, then the nearest walkable
// .svmap tile within 32 units.
func nearbyMapDestination(mapID uint16, size, x, hint, z float32) (mapgeometry.Position, bool) {
	pick := func(px, pz float32) (mapgeometry.Position, bool) {
		if px < 0 || pz < 0 || px >= size || pz >= size || !IsMapWalkable(mapID, px, pz) {
			return mapgeometry.Position{}, false
		}
		return mapgeometry.Position{px, hint, pz}, true
	}
	if p, ok := pick(x, z); ok {
		return p, true
	}
	for radius := float64(1); radius <= 32; radius++ {
		points := int(math.Ceil(2 * math.Pi * radius))
		for i := 0; i < points; i++ {
			angle := 2 * math.Pi * float64(i) / float64(points)
			if p, ok := pick(x+float32(radius*math.Cos(angle)), z+float32(radius*math.Sin(angle))); ok {
				return p, true
			}
		}
	}
	return mapgeometry.Position{}, false
}
