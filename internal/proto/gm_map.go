package proto

import (
	"encoding/binary"
	"fmt"
	"math"
)

// GXGMMapTeleport requests an exact map-image coordinate. The server authorizes X/Z.
const GXGMMapTeleport Opcode = 0x7F09

func GMMapTeleportPacket(mapID uint16, u, v float32) []byte {
	w := NewWriter(GXGMMapTeleport)
	w.U16(mapID)
	w.F32(u)
	w.F32(v)
	return w.Bytes()
}

// GMMapClickPacket opts in to the resolved-height exchange for this click.
func GMMapClickPacket(mapID uint16, u, v float32) []byte {
	return append(GMMapTeleportPacket(mapID, u, v), 1)
}

func DecodeGMMapTeleport(p []byte) (mapID uint16, u, v float32, err error) {
	if (len(p) != 12 && (len(p) != 13 || p[12] != 1)) || Op(p) != GXGMMapTeleport {
		return 0, 0, 0, fmt.Errorf("invalid GM map request")
	}
	mapID = binary.LittleEndian.Uint16(p[2:4])
	u = math.Float32frombits(binary.LittleEndian.Uint32(p[4:8]))
	v = math.Float32frombits(binary.LittleEndian.Uint32(p[8:12]))
	if math.IsNaN(float64(u)) || math.IsNaN(float64(v)) || u < 0 || u > 1 || v < 0 || v > 1 {
		err = fmt.Errorf("invalid GM map coordinate")
	}
	return
}

// GMMapLandingPacket precedes the native 020B on an accepted GM map click.
// The client replies with the same position and the feet height it resolved.
func GMMapLandingPacket(at MapPosition) []byte {
	w := NewWriter(GXGMMapTeleport)
	w.U32(at.ID)
	w.U16(at.MapID)
	w.F32(at.X)
	w.F32(at.Y)
	w.F32(at.Z)
	return w.Bytes()
}

func DecodeGMMapLanding(p []byte) (MapPosition, bool) {
	if len(p) != 20 || Op(p) != GXGMMapTeleport {
		return MapPosition{}, false
	}
	at, err := DecodeMapPosition(p)
	return at, err == nil
}

// DecodeGMMapLandingNotice also recognizes an instant return to the source.
func DecodeGMMapLandingNotice(p []byte) (at MapPosition, rollback, ok bool) {
	if len(p) == 21 && p[20] == 1 {
		at, ok = DecodeGMMapLanding(p[:20])
		return at, true, ok
	}
	at, ok = DecodeGMMapLanding(p)
	return at, false, ok
}
