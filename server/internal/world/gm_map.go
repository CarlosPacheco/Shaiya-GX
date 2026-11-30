package world

import (
	"fmt"
	"math"

	"github.com/Spelunkern/Shaiya-GX/internal/mapgeometry"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
)

func (s *Session) handleGMMapTeleport(p []byte) {
	if s.char == nil {
		return
	}
	if !s.isAdmin {
		s.gmReply("GM: access denied.")
		return
	}
	if tradeFor(s.char.ID) != nil {
		s.gmReply("GM: finish trading before teleporting.")
		return
	}
	mapID, u, v, err := proto.DecodeGMMapTeleport(p)
	if err == nil {
		err = s.gmMapTeleport(mapID, u, v)
	}
	if err != nil {
		s.gmReply("GM: " + err.Error() + ".")
	}
}

func (s *Session) gmMapTeleport(mapID uint16, u, v float32) error {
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
	if !s.applyTeleport(zone, at[0], at[1], at[2], "GM map teleport", true) ||
		s.char.MapID != zone || math.Abs(float64(s.char.PosX-at[0])) > .001 || math.Abs(float64(s.char.PosZ-at[2])) > .001 {
		return fmt.Errorf("destination unavailable")
	}
	s.gmReply(fmt.Sprintf("GM: map %d, X %.2f Y %.2f Z %.2f.", mapID, s.char.PosX, s.char.PosY, s.char.PosZ))
	return nil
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
