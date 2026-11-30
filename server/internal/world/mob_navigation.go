package world

import (
	"math"
	"time"

	"github.com/Spelunkern/Shaiya-GX/internal/movespeed"
)

// navPoint is a world position (x, y, z).
type navPoint [3]float32

func navDistance(a, b navPoint) float32 {
	dx, dy, dz := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
}

func (m *MapMob) point() navPoint     { return navPoint{m.PosX, m.PosY, m.PosZ} }
func (m *MapMob) setPoint(p navPoint) { m.PosX, m.PosY, m.PosZ = p[0], p[1], p[2] }

// placeOnNavigation keeps the svmap spawn X/Z, as ps_game.exe does. World
// holds no floor geometry: the height stays the spawn's, and mobs are sent
// without it so the client places them on its floor.
func (m *MapMob) placeOnNavigation(mapID uint16) bool {
	if _, ok := gridFor(mapID); !ok {
		m.nav = nil
		return true
	}
	m.nav = &mobNav{id: realMap(mapID), grid: true}
	p := m.point()
	if !IsMapWalkable(mapID, p[0], p[2]) {
		return false
	}
	if m.spawnHeightKnown {
		p[1] = (m.spawnMinY + m.spawnMaxY) / 2
	}
	m.setMobGround(p)
	return true
}

func (m *MapMob) setMobGround(p navPoint) {
	m.setPoint(p)
	m.cell, m.hasCell = cellFor(p[0], p[2]), true
	m.homeX, m.homeY, m.homeZ = p[0], p[1], p[2]
	m.navPath, m.svRoute = nil, svRoute{}
}

// svmapChaseGoal handles a target standing on a blocked tile like the
// blocked-target arm of CMob::Chase 0x4a6de0: the mob walks to the last free
// tile of the line toward the target when the target is within attack reach
// of it, and gives up when it already stands there or the target is farther.
func (m *MapMob) svmapChaseGoal(mapID uint16, goal navPoint) (navPoint, bool) {
	g, ok := gridFor(mapID)
	if !ok {
		return goal, true
	}
	to := tileOf(goal[0], goal[2])
	if !g.blocked(to) {
		return goal, true
	}
	var previous svTile
	if g.enableLine(tileOf(m.PosX, m.PosZ), to, &previous) {
		return goal, false
	}
	px, pz := float32(previous.x), float32(previous.z)
	if abs32(m.PosX-px) <= 1 && abs32(m.PosZ-pz) <= 1 {
		return goal, false
	}
	limit := float32(.3)
	if m.def != nil {
		limit += float32(m.def.Size) + float32(m.def.Attacks[0].Range)
	}
	if DistanceXZ(goal[0], goal[2], px, pz) > limit {
		return goal, false
	}
	return navPoint{px + .5, m.PosY, pz + .5}, true
}

// svmapHomeGoal retraces the chase trail while home is out of line, as
// CMob::ReturnHome 004a7670 pops ChasePathList before falling back to A*.
func (m *MapMob) svmapHomeGoal(mapID uint16, home navPoint) navPoint {
	g, ok := gridFor(mapID)
	if !ok {
		return home
	}
	from := tileOf(m.PosX, m.PosZ)
	r := &m.svRoute
	for len(r.trail) > 0 && r.trail[len(r.trail)-1] == from {
		r.trail = r.trail[:len(r.trail)-1]
	}
	if len(r.waypoints) > 0 || len(r.trail) == 0 || g.enableLine(from, tileOf(home[0], home[2]), nil) {
		if g.enableLine(from, tileOf(home[0], home[2]), nil) {
			r.trail = r.trail[:0]
		}
		return home
	}
	t := r.trail[len(r.trail)-1]
	return navPoint{float32(t.x) + .5, m.PosY, float32(t.z) + .5}
}

// svmapNavigate moves over the .svmap mask like CMob::Chase/ReturnHome.
func (m *MapMob) svmapNavigate(mapID uint16, goal navPoint, step float32) (navPoint, bool) {
	g, ok := gridFor(mapID)
	if !ok {
		return navPoint{}, false
	}
	next, ok := svNext(g, &m.svRoute, m.point(), goal, step)
	if !ok {
		return navPoint{}, false
	}
	next[1] = m.PosY
	return next, true
}

func (m *MapMob) navigate(now time.Time, mapID uint16, goal navPoint, step float32) (navPoint, bool) {
	return m.svmapNavigate(mapID, goal, step)
}

// Combat reach uses the horizontal plane. Height still comes from the map
// when the mob moves along its walkable surface.
func (m *MapMob) targetDistance(t *PlayerCombatSnapshot) float32 {
	return DistanceXZ(m.PosX, m.PosZ, t.PosX, t.PosZ)
}

// mobNav marks a mob moving over its map's .svmap mask.
type mobNav struct {
	id   uint16
	grid bool
}

func (n *mobNav) allowsXZ(mapID uint16, x, z float32) bool { return IsMapWalkable(mapID, x, z) }

func (m *MapMob) placeRespawn(mapID uint16) bool { return m.placeOnNavigation(mapID) }

// Corner arrivals need a finer scheduler than the legacy half-second sweep.
const mobNavigationTick = 50 * time.Millisecond

func (m *MapMob) movingAt(now time.Time) bool {
	return m.moveDuration > 0 && now.Before(m.moveStart.Add(m.moveDuration))
}

func (m *MapMob) positionAt(now time.Time) navPoint {
	p := m.point()
	if !m.movingAt(now) {
		return p
	}
	t := float32(max(0, now.Sub(m.moveStart))) / float32(m.moveDuration)
	for i := range p {
		p[i] = m.moveFrom[i] + (p[i]-m.moveFrom[i])*t
	}
	return p
}

func (m *MapMob) moveTo(mapID uint16, now time.Time, to navPoint, motion uint8) entityMove {
	from := m.positionAt(now)
	tier := movespeed.MobMoveTier(m.mods().moveSpeedIndex())
	speed := 2.
	if m.def != nil {
		step, ms := m.def.NormalStep, m.def.NormalTimeMS
		if motion == mobMotionRun || step == 0 || ms == 0 {
			step, ms = m.def.ChaseStep, m.def.ChaseTimeMS
		}
		if v := movespeed.MobUnitsPerSecond(int(step), ms, tier); v > 0 {
			speed = v
		}
	}
	travel := DistanceXZ(from[0], from[2], to[0], to[2])
	m.moveFrom, m.moveStart, m.moveMotion, m.moveSpeedTier = from, now, motion, tier
	m.idleWalk = motion == mobMotionWalk && m.AggroTarget == 0 && !m.returningHome && !m.lua.fixed
	// Positive durations use the packet's millisecond resolution, including
	// segments that finish before the next AI sweep.
	m.moveDuration = max(time.Millisecond, time.Duration(math.Ceil(float64(travel)*1000/speed))*time.Millisecond)
	if !m.wireHeightKnown() && travel >= 20 {
		m.moveDuration = 0 // Native 0x0603 jumps at twenty horizontal units.
	}
	m.setPoint(to)
	oldCell, fresh := m.cell, !m.hasCell
	m.cell, m.hasCell = cellAfterMove(m.cell, m.hasCell, to[0], to[2]), true
	entering := *m
	entering.setPoint(from)
	return entityMove{MapID: mapID, Kind: viewMob, ID: m.ID, From: oldCell, To: m.cell, Fresh: fresh,
		Changed: fresh || oldCell != m.cell, Move: buildMobMove(m, motion), Enter: buildMobEnter(&entering, false)}
}

// stopMovePacket syncs the interrupted walk when combat starts in place.
func (m *MapMob) stopMovePacket(mapID uint16) entityMove {
	oldCell, fresh := m.cell, !m.hasCell
	m.cell, m.hasCell = cellAfterMove(m.cell, m.hasCell, m.PosX, m.PosZ), true
	return entityMove{MapID: mapID, Kind: viewMob, ID: m.ID, From: oldCell, To: m.cell, Fresh: fresh,
		Changed: fresh || oldCell != m.cell, Move: buildMobMove(m, mobMotionWalk), Enter: buildMobEnter(m, false)}
}

// The original client reads the current speed index every frame. Update the
// active segment from its current position so World and the client keep the
// same destination and arrival time when a speed effect changes.
func (m *MapMob) refreshMoveSpeed(mapID uint16, now time.Time, tick *MobCombatTick) {
	if m.movingAt(now) && movespeed.MobMoveTier(m.mods().moveSpeedIndex()) != m.moveSpeedTier {
		tick.Moves = append(tick.Moves, m.moveTo(mapID, now, m.point(), m.moveMotion))
	}
}

func (m *MapMob) appearance(now time.Time, fresh bool) (enter, move []byte) {
	if !m.movingAt(now) {
		return buildMobEnter(m, fresh), nil
	}
	snapshot := *m
	snapshot.setPoint(m.positionAt(now))
	remaining := *m
	remaining.moveDuration = max(time.Millisecond, m.moveStart.Add(m.moveDuration).Sub(now))
	return buildMobEnter(&snapshot, fresh), buildMobMove(&remaining, m.moveMotion)
}
