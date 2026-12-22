package app

import (
	"github.com/Spelunkern/Shaiya-GX/internal/platform"
	"github.com/Spelunkern/Shaiya-GX/internal/proto"
	"github.com/Spelunkern/Shaiya-GX/internal/render"
	"github.com/Spelunkern/Shaiya-GX/internal/scene"
	"github.com/Spelunkern/Shaiya-GX/internal/ui"
	"log"
	"math"
)

type gmClickArrival struct {
	at                           proto.MapPosition
	armed, reported, unsupported bool
	rollback                     bool
}

// mapClick separates a click from panning, including an out-and-back drag.
type mapClick struct {
	active, moved bool
	x, y          int
}

func (c *mapClick) update(in *platform.Input, over bool) bool {
	if in.Pressed {
		*c = mapClick{active: over, x: in.MouseX, y: in.MouseY}
	}
	if c.active {
		dx, dy := in.MouseX-c.x, in.MouseY-c.y
		if dx*dx+dy*dy > 16 || in.Wheel != 0 || in.RightPressed {
			c.moved = true
		}
	}
	clicked := c.active && !c.moved && over && in.Clicked
	if !in.MouseDown {
		c.active = false
	}
	return clicked
}
func (a *App) gmMapTeleport(mapID uint16, view ui.UV, fx, fy float32) {
	if a.world == nil || a.state == nil || !(a.state.Self.IsGM || a.state.Self.IsTester) {
		return
	}
	u, v, ok := a.mapTeleportCoordinates(mapID, view, fx, fy)
	if !ok {
		return
	}
	if err := a.world.Send(proto.GMMapClickPacket(mapID, u, v)); err != nil {
		log.Printf("GM map teleport: %v", err)
	}
}

func (a *App) mapTeleportCoordinates(mapID uint16, view ui.UV, fx, fy float32) (float32, float32, bool) {
	// A size of one returns normalized X/Z; map-image V points downward.
	u, z, ok := ui.MapCoordinates(view, fx, fy, 1)
	if !ok {
		return 0, 0, false
	}
	// Dungeon images have independent native scales and no WLD world extent.
	// Convert their image coordinates to the existing normalized server request.
	if a.wv != nil && mapID == a.wv.mapID && a.wv.world != nil && a.wv.world.WLD != nil && a.wv.world.WLD.Dungeon {
		projection := a.mapProjection(a.mapState())
		size := a.minimapWorldSize(mapID)
		if projection.Width <= 0 || projection.Height <= 0 || size <= 0 {
			return 0, 0, false
		}
		u, z = u*projection.Width/size, z*projection.Height/size
		if u < 0 || u > 1 || z < 0 || z > 1 {
			return 0, 0, false
		}
	}
	return u, 1 - z, true
}

func (g gmClickArrival) matches(id uint32, mapID uint16, p render.V3) bool {
	return g.at.ID != 0 && g.at.ID == id && g.at.MapID == mapID && g.at.X == p[0] && g.at.Z == p[2]
}

// Resolve the authoritative click on the destination's collision geometry
// before the first visible frame and before sending any movement there.
func (a *App) resolveMapEntry(w *scene.World, p render.V3, teleport bool) render.V3 {
	at := a.gmMapArrival.at
	if !teleport || a.gmMapArrival.rollback || !a.gmMapArrival.matches(a.state.SelfID, a.state.MapID, p) {
		return w.EntryPosition(p)
	}
	p, supported := w.GMMapLanding(p)
	if !a.gmMapArrival.reported && a.world != nil {
		at.Y = p[1]
		if !supported {
			at.Y = float32(math.NaN())
		}
		if err := a.world.Send(proto.GMMapLandingPacket(at)); err != nil {
			log.Printf("GM map landing: %v", err)
		} else {
			a.gmMapArrival.reported = true
			a.gmMapArrival.unsupported = !supported
		}
	}
	if !supported && a.wv != nil && a.wv.mapID == at.MapID {
		return a.wv.pos
	}
	return p
}
