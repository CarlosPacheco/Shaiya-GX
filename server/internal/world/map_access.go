package world

import "github.com/Spelunkern/Shaiya-GX/server/internal/db"

func (s *Session) canEnterMap(mapID, level uint16) bool {
	return mapLevelAllowed(mapID, level, s.isAdmin)
}

func mapLevelAllowed(mapID, level uint16, gm bool) bool {
	zone := mapConfig.Zones[realMap(mapID)]
	return gm || (zone.MinLevel == 0 || level >= zone.MinLevel) &&
		(zone.MaxLevel == 0 || level <= zone.MaxLevel)
}

// portalLevelAllowed combines the map rule (Map.ini) with the range each
// portal carries in the .svmap. GMs skip the map rule, never the portal range.
func (s *Session) portalLevelAllowed(p *MapPortal, level uint16) bool {
	return s.canEnterMap(p.TargetMapID, level) &&
		p.AllowsLevel(level)
}

func birthPosition(ch *db.Character) MapPos {
	return mapConfig.Start[min(int(ch.Race), len(mapConfig.Start)-1)]
}

func (s *Session) respawnDestination(ch *db.Character) (uint16, float32, float32, float32) {
	return characterRespawn(ch, s.faction, s.isAdmin)
}

func characterRespawn(ch *db.Character, faction uint8, gm bool) (uint16, float32, float32, float32) {
	if m, x, y, z, ok := bindPositionFound(ch.MapID, faction, ch.PosX, ch.PosY, ch.PosZ); ok && mapLevelAllowed(m, ch.Level, gm) {
		return m, x, y, z
	}
	start := birthPosition(ch)
	return start.MapID, start.X, start.Y, start.Z
}

func (s *Session) enforceMapLevel() {
	if s.char == nil || s.canEnterMap(s.char.MapID, s.char.Level) {
		return
	}
	p := birthPosition(s.char)
	s.applyTeleport(p.MapID, p.X, p.Y, p.Z, "map level limit")
}

// buffAboveMap reports whether a buff's skill rank requires a level above the
// map's limit. Buffs without a level, such as remedies, and debuffs stay. GMs
// are exempt, as they are from the map limit itself.
func buffAboveMap(def *db.SkillDef, mapID uint16, gm bool) bool {
	limit := mapConfig.Zones[realMap(mapID)].MaxLevel
	return !gm && limit != 0 && def != nil && def.TypeEffect == typeEffectBuff && def.ReqLevel > limit
}

// dropBuffsAboveMap removes, on arrival, the buffs the map's limit excludes.
func (s *Session) dropBuffsAboveMap() {
	s.removeEffects(func(b *ActiveBuff) bool {
		return buffAboveMap(db.MustDefs().Skill(b.SkillID, b.SkillLevel), s.char.MapID, s.isAdmin)
	}, "above the map level limit")
}
