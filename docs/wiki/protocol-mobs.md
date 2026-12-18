# Protocol: Monsters and NPCs

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0601`](#opcode-0601) | MobEnter |
| [`0x0602`](#opcode-0602) | MobLeave |
| [`0x0603`](#opcode-0603) | MobMove |
| [`0x0605`](#opcode-0605) | MobAttackCharacter |
| [`0x0606`](#opcode-0606) | MobDeath |
| [`0x0607`](#opcode-0607) | MobPeriodicDamage |
| [`0x0609`](#opcode-0609) | MobSpeed |
| [`0x060B`](#opcode-060b) | MobSkillUse |
| [`0x060C`](#opcode-060c) | MobSkillDrain |
| [`0x060D`](#opcode-060d) | MobSkillOther |
| [`0x060E`](#opcode-060e) | Literal opcode |
| [`0x0610`](#opcode-0610) | MobCurrentHitpoints |
| [`0x0E01`](#opcode-0e01) | MapNpcEnter |
| [`0x0E02`](#opcode-0e02) | MapNpcLeave |
| [`0x0E03`](#opcode-0e03) | MapNpcMove |
| [`0x0E04`](#opcode-0e04) | NpcTalk |
| [`0x0E05`](#opcode-0e05) | MapNpcAttackPlayer |
| [`0x0E06`](#opcode-0e06) | MapNpcAttackMob |

## Opcode 0601

**`0x0601` — MobEnter**

Introduces a visible monster with its runtime identity, mob definition and position. See also the GX extended spawn form.

Declarations: [packet.MobEnter](../../server/internal/packet/packet.go#L111), [proto.MobEnter](../../internal/proto/opcodes.go#L93).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobEnter (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1460)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L163), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L152), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L37)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobEnter — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1460)

**Field operations in source order** — `w.U32(m.ID)` → `w.Bool(isNew)` → `w.U16(m.MobID)` → `w.F32(m.PosX)` → `w.F32(m.PosY)` → `w.F32(m.PosZ)` → `w.U8(m.def.Country)` → `w.Bool(heightKnown)`.

```go
func buildMobEnter(m *MapMob, isNew bool) []byte {
	op := packet.MobEnter
	heightKnown := m.wireHeightKnown()
	if heightKnown || m.def != nil && m.def.Country < 2 {
		op = packet.Opcode(proto.GXMobEnter)
	}
	w := packet.New(op)
	w.U32(m.ID)
	w.Bool(isNew)
	w.U16(m.MobID)
	w.F32(m.PosX)
	if op == packet.Opcode(proto.GXMobEnter) {
		w.F32(m.PosY)
	}
	w.F32(m.PosZ)
	if m.def != nil && m.def.Country < 2 {
		w.U8(m.def.Country)
		w.Bool(heightKnown)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMobEnter — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L288)

**Field operations in source order** — `r.U32()` → `r.Bool()` → `r.U16()` → `r.F32()` → `binary.LittleEndian.Uint16(p[:2])` → `r.F32()` → `r.F32()` → `r.U8()` → `r.U8()`.

```go
func DecodeMobEnter(p []byte) (m MobSpawn, err error) {
	r := NewReader(p)
	m.ID, m.New, m.MobID, m.X = r.U32(), r.Bool(), r.U16(), r.F32()
	m.HeightKnown = len(p) >= 2 && Opcode(binary.LittleEndian.Uint16(p[:2])) == GXMobEnter
	if m.HeightKnown {
		m.Y = r.F32()
	}
	m.Z = r.F32()
	if m.HeightKnown && r.Remaining() > 0 {
		if r.Remaining() != 2 {
			return m, fmt.Errorf("invalid GX mob metadata length")
		}
		m.Country = r.U8()
		height := r.U8()
		if m.Country > 2 || height > 1 {
			return m, fmt.Errorf("invalid GX mob metadata")
		}
		m.CountryKnown = true
		m.HeightKnown = height == 1
	}
	return m, r.Err()
}
```

```go
type MobSpawn struct {
	Country      uint8
	CountryKnown bool
	ID           uint32
	New          bool
	MobID        uint16
	X, Y, Z      float32
	HeightKnown  bool
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:163</summary>

[Source branch](../../internal/game/state_entities_packets.go#L163)

```go
case proto.MobEnter, proto.GXMobEnter:
		m, err := proto.DecodeMobEnter(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.Entities[m.ID] = &Entity{Kind: KindMob, ID: m.ID, TypeID: m.MobID, X: m.X, Y: m.Y, Z: m.Z, MobHeightKnown: m.HeightKnown, MobCountry: m.Country, MobCountryKnown: m.CountryKnown}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:152</summary>

[Source branch](../../internal/app/combat_animation.go#L152)

```go
case proto.MobEnter, proto.GXMobEnter:
		a.trackMob(a.state.Entities[proto.NewReader(p).U32()])
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:37</summary>

[Source branch](../../internal/app/skill_effects.go#L37)

```go
case proto.MobEnter, proto.GXMobEnter:
		// Fresh spawns only: entering an existing population does not replay
		// its appearance. Phoenix's Spawn is native start.EFT, sequence zero.
		if m, err := proto.DecodeMobEnter(p); err == nil && m.New && len(v.impacts) < 32 {
			if x := a.loadSkillEffect("Effect/start.EFT", 0); x != nil {
				matrix := a.mobSpawnTransform(m)
				x.SetTransform(matrix)
				v.impacts = append(v.impacts, skillImpact{instance: x, authoredLifetime: true, fixedWorld: &matrix})
			}
		}
```

</details>

## Opcode 0602

**`0x0602` — MobLeave**

Removes a monster from visibility.

Declarations: [packet.MobLeave](../../server/internal/packet/packet.go#L112), [proto.MobLeave](../../internal/proto/opcodes.go#L94).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobLeave (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1502)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L40), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L158)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobLeave — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1502)

**Field operations in source order** — `w.U32(id)`.

```go
func buildMobLeave(id uint32) []byte {
	w := packet.New(packet.MobLeave)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L213)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:40</summary>

[Source branch](../../internal/game/state_entities_packets.go#L40)

```go
case proto.UserLeave, proto.MobLeave, proto.MapNpcLeave:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return ev.packetError(err)
		}
		delete(s.Entities, id)
		if ev.Op == proto.UserLeave {
			delete(s.ShopSigns, id)
			delete(s.PlayerForms, id)
			delete(s.Transforms, id)
		}
		if s.Target == id {
			s.Target = 0
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:158</summary>

[Source branch](../../internal/app/combat_animation.go#L158)

```go
case proto.MobLeave:
		id := proto.NewReader(p).U32()
		if mob := v.mobs[id]; mob != nil {
			a.finishMobAttack(mob)
			delete(v.mobs, id)
		}
```

</details>

## Opcode 0603

**`0x0603` — MobMove**

Updates visible monster movement. See also the GX extended movement form.

Declarations: [packet.MobMove](../../server/internal/packet/packet.go#L113), [proto.MobMove](../../internal/proto/opcodes.go#L95).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobMove (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1482)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L169), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L154)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobMove — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1482)

**Field operations in source order** — `w.U32(m.ID)` → `w.U8(motion)` → `w.F32(m.PosX)` → `w.F32(m.PosY)` → `w.F32(m.PosZ)` → `w.U32(uint32(m.moveDuration / time.Millisecond))`.

```go
func buildMobMove(m *MapMob, motion uint8) []byte {
	op := packet.MobMove
	heightKnown := m.wireHeightKnown()
	if heightKnown {
		op = packet.Opcode(proto.GXMobMove)
	}
	w := packet.New(op)
	w.U32(m.ID)
	w.U8(motion)
	w.F32(m.PosX)
	if heightKnown {
		w.F32(m.PosY)
	}
	w.F32(m.PosZ)
	if heightKnown {
		w.U32(uint32(m.moveDuration / time.Millisecond))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMobMove — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L320)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.F32()` → `binary.LittleEndian.Uint16(p[:2])` → `r.F32()` → `r.F32()` → `r.U32()`.

```go
func DecodeMobMove(p []byte) (m MobMotion, err error) {
	r := NewReader(p)
	m.ID, m.Motion, m.X = r.U32(), r.U8(), r.F32()
	m.HeightKnown = len(p) >= 2 && Opcode(binary.LittleEndian.Uint16(p[:2])) == GXMobMove
	if m.HeightKnown {
		m.Y = r.F32()
	}
	m.Z = r.F32()
	if m.HeightKnown {
		m.DurationMS = r.U32()
	}
	return m, r.Err()
}
```

```go
type MobMotion struct {
	ID          uint32
	Motion      uint8
	X, Y, Z     float32
	HeightKnown bool
	DurationMS  uint32
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:169</summary>

[Source branch](../../internal/game/state_entities_packets.go#L169)

```go
case proto.MobMove, proto.GXMobMove:
		m, err := proto.DecodeMobMove(p)
		if err != nil {
			return ev.packetError(err)
		}
		if e := s.Entities[m.ID]; e != nil {
			e.Motion, e.X, e.Y, e.Z, e.MobHeightKnown = m.Motion, m.X, m.Y, m.Z, m.HeightKnown
			e.MobMoveDurationMS = m.DurationMS
			e.MoveSerial++
			if m.HeightKnown && m.DurationMS == 0 {
				e.PositionResetSerial++
			}
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:154</summary>

[Source branch](../../internal/app/combat_animation.go#L154)

```go
case proto.MobMove, proto.GXMobMove, proto.MobSpeed, proto.TargetMobGetState:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.updateMobPosition(mob)
		}
```

</details>

## Opcode 0605

**`0x0605` — MobAttackCharacter**

Reports a monster auto-attack against a character.

Declarations: [packet.MobAttackCharacter](../../server/internal/packet/packet.go#L114), [proto.MobAttackCharacter](../../internal/proto/opcodes.go#L96).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobAttackCharacter (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1538)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1117), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L168), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L197)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobAttackCharacter — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1538)

**Field operations in source order** — `w.U8(result)` → `w.U32(mobID)` → `w.U32(characterID)` → `w.U16(damage)` → `w.U16(0)` → `w.U16(0)`.

```go
func buildMobAttackCharacter(result uint8, mobID, characterID uint32, damage uint16) []byte {
	w := packet.New(packet.MobAttackCharacter)
	w.U8(result)
	w.U32(mobID)
	w.U32(characterID)
	w.U16(damage)
	w.U16(0)
	w.U16(0)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeAttackResult — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L35)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeAttackResult(p []byte) (m AttackResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	return m, r.Err()
}
```

```go
type AttackResult struct {
	Result         uint8
	Source, Target uint32
	HP, SP, MP     uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1117</summary>

[Source branch](../../internal/game/state.go#L1117)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		attack, err := proto.DecodeAttackResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastAttack = attack
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:168</summary>

[Source branch](../../internal/app/combat_animation.go#L168)

```go
case proto.MobAttackCharacter:
		a.startMobBasicAttack(a.state.LastAttack)
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:197</summary>

[Source branch](../../internal/app/system_chat.go#L197)

```go
case proto.CharacterMobAutoAttack, proto.CharacterUserAutoAttack, proto.MobAttackCharacter:
		r := s.LastAttack
		target := a.chatEntityName(r.Target)
		message, style := 1000, uint8(0)
		if r.Source == s.SelfID {
			if r.Result == 1 {
				message = 1002
			}
			if r.Result == 3 {
				message = 1004
			}
		} else if r.Target == s.SelfID {
			message, style, target = 1001, 1, a.chatEntityName(r.Source)
			if r.Result == 1 {
				message = 1003
			}
			if r.Result == 3 {
				message = 1005
			}
		} else {
			return
		}
		a.combatMessage(style, message, map[string]string{"t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(r.HP))})
```

</details>

## Opcode 0606

**`0x0606` — MobDeath**

Reports monster death for client state and animation.

Declarations: [packet.MobDeath](../../server/internal/packet/packet.go#L115), [proto.MobDeath](../../internal/proto/opcodes.go#L97).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobDeathBy (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1604)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1123), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L164), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L111)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobDeathBy — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1604)

**Field operations in source order** — `w.U32(mobID)` → `w.U8(deathType)` → `w.U32(killerID)`.

```go
func buildMobDeathBy(mobID, killerID uint32, deathType uint8) []byte {
	w := packet.New(packet.MobDeath)
	w.U32(mobID)
	w.U8(deathType)
	w.U32(killerID)
	return w.MustFinish()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1123</summary>

[Source branch](../../internal/game/state.go#L1123)

```go
case proto.MobDeath, proto.CharacterDeath:
		r := proto.NewReader(p)
		id := r.U32()
		deathType := r.U8()
		killer := r.U32()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if id == s.SelfID && op == proto.CharacterDeath {
			if !s.Self.Dead {
				s.DeathLossFree = deathType == 2 && killer == 0 || deathType == 1 && (s.Duel.Outcome == 2 || s.GuildDuel.deathLeavePending)
				s.GuildDuel.deathLeavePending = false
			}
			s.Self.Dead = true
			s.Pools.HP = 0
		}
		if e := s.Entities[id]; e != nil {
			e.Dead = true
			e.HP = 0
			e.HealthKnown = true
		}
		if op == proto.CharacterDeath {
			// The other bars of a player read these, not the entity.
			if h, ok := s.UserHealth[id]; ok {
				h.HP = 0
				s.UserHealth[id] = h
			}
			if m := s.Party.Member(id); m != nil {
				m.HP = 0
			}
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:164</summary>

[Source branch](../../internal/app/combat_animation.go#L164)

```go
case proto.MobDeath:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.noticeMobDeath(mob)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:111</summary>

[Source branch](../../internal/app/system_chat.go#L111)

```go
case proto.MobDeath:
		a.mobDeathMessage(p)
```

</details>

## Opcode 0607

**`0x0607` — MobPeriodicDamage**

Reports periodic damage applied to a monster.

Declarations: [packet.MobPeriodicDamage](../../server/internal/packet/packet.go#L116), [proto.MobPeriodicDamage](../../internal/proto/opcodes.go#L98).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobPeriodicDamage (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1612)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L964), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L75)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobPeriodicDamage — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1612)

**Field operations in source order** — `w.U32(mobID)` → `w.U16(skillID)` → `w.U8(level)` → `w.U16(hp)` → `w.U16(sp)` → `w.U16(mp)`.

```go
func buildMobPeriodicDamage(mobID uint32, skillID uint16, level uint8, hp, sp, mp uint16) []byte {
	w := packet.New(packet.MobPeriodicDamage)
	w.U32(mobID)
	w.U16(skillID)
	w.U8(level)
	w.U16(hp)
	w.U16(sp)
	w.U16(mp)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodePeriodicEffect — internal/proto/periodic.go</summary>

[Source definition](../../internal/proto/periodic.go#L13)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodePeriodicEffect(p []byte) (v PeriodicEffect, err error) {
	r := NewReader(p)
	v.Target, v.Skill, v.Level = r.U32(), r.U16(), r.U8()
	v.HP, v.Resource1, v.Resource2 = r.U16(), r.U16(), r.U16()
	return v, r.Err()
}
```

```go
type PeriodicEffect struct {
	Target                   uint32
	Skill                    uint16
	Level                    uint8
	HP, Resource1, Resource2 uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:964</summary>

[Source branch](../../internal/game/state.go#L964)

```go
case proto.SkillKeep, proto.MobPeriodicDamage:
		result, err := proto.DecodePeriodicEffect(p)
		if err != nil {
			return fail(err)
		}
		s.LastPeriodicEffect = result
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:75</summary>

[Source branch](../../internal/app/skill_feedback.go#L75)

```go
case proto.MobPeriodicDamage, proto.SkillKeep:
		r := a.state.LastPeriodicEffect
		target, value = r.Target, r.HP
		// A repeating skill plays its own effect on every target it reaches,
		// selected or not.
		if effect.PeriodicHit(r.Skill) && a.wv != nil {
			if d, ok := a.skillDefinition(r.Skill, r.Level); ok {
				a.startSkillImpact(0, r.Target, effect.AttributeDamageLibrary, effect.AttributeDamageSequence(d.Attribute))
			}
		}
		if target != a.state.SelfID && target != a.state.Target {
			return
		}
		if op == proto.SkillKeep {
			d, ok := a.skillDefinition(r.Skill, r.Level)
			if !ok {
				return
			}
			switch d.Effect {
			case 4:
				label = lblHealing
				if d.Detail == 84 { // Fire Thorn is a buff that hurts
					label = lblDamage
				}
			case 2:
				label = lblHealing
			case 1, 3:
				label = lblDamage
			default:
				return
			}
		}
```

</details>

## Opcode 0609

**`0x0609` — MobSpeed**

Refreshes the speed values used for a monster.

Declarations: [proto.MobSpeed](../../internal/proto/opcodes.go#L240).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobSpeed (server/internal/world/mobeffects.go)](../../server/internal/world/mobeffects.go#L154)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1045), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L154)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobSpeed — server/internal/world/mobeffects.go</summary>

[Source definition](../../server/internal/world/mobeffects.go#L154)

**Field operations in source order** — `w.U32(m.ID)` → `w.U8(o.attackSpeedIndex())` → `w.U8(o.moveSpeedIndex())`.

```go
func buildMobSpeed(m *MapMob) []byte {
	o := m.mods()
	w := packet.New(0x0609)
	w.U32(m.ID)
	w.U8(o.attackSpeedIndex())
	w.U8(o.moveSpeedIndex())
	return w.MustFinish()
}
```

</details>

<details><summary>NewReader — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L28)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func NewReader(payload []byte) *Reader {
	r := &Reader{b: payload, off: 2}
	if len(payload) >= 2 {
		r.wide = itemstack.Wide(binary.LittleEndian.Uint16(payload))
	}
	if len(payload) < 2 {
		r.err = ErrShort
	}
	return r
}
```

```go
type Reader struct {
	wide bool
	b    []byte
	off  int
	err  error
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1045</summary>

[Source branch](../../internal/game/state.go#L1045)

```go
case proto.MobSpeed:
		r := proto.NewReader(p)
		id, attack, move := r.U32(), r.U8(), r.U8()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if e := s.Entities[id]; e != nil && e.Kind == KindMob {
			e.MobSpeedKnown = true
			e.MobAttackSpeed, e.MobMoveSpeed = attack, move
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:154</summary>

[Source branch](../../internal/app/combat_animation.go#L154)

```go
case proto.MobMove, proto.GXMobMove, proto.MobSpeed, proto.TargetMobGetState:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.updateMobPosition(mob)
		}
```

</details>

## Opcode 060b

**`0x060B` — MobSkillUse**

Reports a monster skill attack, including repeated or area hits.

Declarations: [proto.MobSkillUse](../../internal/proto/opcodes.go#L235).

Source notes: Monster skill results: native handlers 0x57add0/0x579b80/0x57a2c0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobSkillPacket (server/internal/world/combat.go)](../../server/internal/world/combat.go#L404)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L976), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L182), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L47), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L220), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L241), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L247)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobSkillPacket — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L404)

**Field operations in source order** — `w.U8(result)` → `w.U32(mobID)` → `w.U32(target)` → `w.U8(slot)` → `w.U16(sk.SkillID)` → `w.U8(sk.SkillLevel)` → `w.U16(v)` → `w.U16(v)`.

```go
func buildMobSkillPacket(op packet.Opcode, result uint8, mobID, target uint32, sk *db.SkillDef, damage [3]uint16, healed *[3]uint16, attackSlot ...uint8) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(mobID)
	w.U32(target)
	if op != 0x060D {
		slot := uint8(0)
		if len(attackSlot) > 0 {
			slot = min(attackSlot[0], 2)
		}
		w.U8(slot)
	}
	w.U16(sk.SkillID)
	w.U8(sk.SkillLevel)
	for _, v := range damage {
		w.U16(v)
	}
	if healed != nil {
		for _, v := range healed {
			w.U16(v)
		}
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:976</summary>

[Source branch](../../internal/game/state.go#L976)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:182</summary>

[Source branch](../../internal/app/audio.go#L182)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.HP > 0 {
			a.playMobHitSound(r.Target, r.Result)
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:47</summary>

[Source branch](../../internal/app/skill_effects.go#L47)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		a.startMobSkillEffects(a.state.LastSkill, proto.Op(p) != proto.MobSkillOther)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if !secondary && a.holdSpellHit(r, d) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
				if r.HP > 0 && r.Result <= 1 {
					a.reactToMobHit(a.wv.mobs[r.Target])
				}
			}
			// A spell without a flying missile lands its stored blow now.
			if a.skillCriticalShakes(r, d, secondary) {
				a.cameraShake(.2)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:220</summary>

[Source branch](../../internal/app/system_chat.go#L220)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:241</summary>

[Source branch](../../internal/app/system_chat.go#L241)

```go
if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:247</summary>

[Source branch](../../internal/app/system_chat.go#L247)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 060c

**`0x060C` — MobSkillDrain**

Reports the drain result of a monster skill.

Declarations: [proto.MobSkillDrain](../../internal/proto/opcodes.go#L236).

Source notes: Monster skill results: native handlers 0x57add0/0x579b80/0x57a2c0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobSkillPacket (server/internal/world/combat.go)](../../server/internal/world/combat.go#L404)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L976), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L182), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L47), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L220), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L241), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L247)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobSkillPacket — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L404)

**Field operations in source order** — `w.U8(result)` → `w.U32(mobID)` → `w.U32(target)` → `w.U8(slot)` → `w.U16(sk.SkillID)` → `w.U8(sk.SkillLevel)` → `w.U16(v)` → `w.U16(v)`.

```go
func buildMobSkillPacket(op packet.Opcode, result uint8, mobID, target uint32, sk *db.SkillDef, damage [3]uint16, healed *[3]uint16, attackSlot ...uint8) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(mobID)
	w.U32(target)
	if op != 0x060D {
		slot := uint8(0)
		if len(attackSlot) > 0 {
			slot = min(attackSlot[0], 2)
		}
		w.U8(slot)
	}
	w.U16(sk.SkillID)
	w.U8(sk.SkillLevel)
	for _, v := range damage {
		w.U16(v)
	}
	if healed != nil {
		for _, v := range healed {
			w.U16(v)
		}
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:976</summary>

[Source branch](../../internal/game/state.go#L976)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:182</summary>

[Source branch](../../internal/app/audio.go#L182)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.HP > 0 {
			a.playMobHitSound(r.Target, r.Result)
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:47</summary>

[Source branch](../../internal/app/skill_effects.go#L47)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		a.startMobSkillEffects(a.state.LastSkill, proto.Op(p) != proto.MobSkillOther)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if !secondary && a.holdSpellHit(r, d) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
				if r.HP > 0 && r.Result <= 1 {
					a.reactToMobHit(a.wv.mobs[r.Target])
				}
			}
			// A spell without a flying missile lands its stored blow now.
			if a.skillCriticalShakes(r, d, secondary) {
				a.cameraShake(.2)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:220</summary>

[Source branch](../../internal/app/system_chat.go#L220)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:241</summary>

[Source branch](../../internal/app/system_chat.go#L241)

```go
if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:247</summary>

[Source branch](../../internal/app/system_chat.go#L247)

```go
if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
```

</details>

## Opcode 060d

**`0x060D` — MobSkillOther**

Reports the initial or alternate monster skill hit.

Declarations: [proto.MobSkillOther](../../internal/proto/opcodes.go#L237).

Source notes: Monster skill results: native handlers 0x57add0/0x579b80/0x57a2c0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobSkillPacket (server/internal/world/combat.go)](../../server/internal/world/combat.go#L404)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L976), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L182), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L47), [confirmedSkillFeedback (internal/app/skill_feedback.go)](../../internal/app/skill_feedback.go#L31), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L220), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L241)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobSkillPacket — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L404)

**Field operations in source order** — `w.U8(result)` → `w.U32(mobID)` → `w.U32(target)` → `w.U8(slot)` → `w.U16(sk.SkillID)` → `w.U8(sk.SkillLevel)` → `w.U16(v)` → `w.U16(v)`.

```go
func buildMobSkillPacket(op packet.Opcode, result uint8, mobID, target uint32, sk *db.SkillDef, damage [3]uint16, healed *[3]uint16, attackSlot ...uint8) []byte {
	w := packet.New(op)
	w.U8(result)
	w.U32(mobID)
	w.U32(target)
	if op != 0x060D {
		slot := uint8(0)
		if len(attackSlot) > 0 {
			slot = min(attackSlot[0], 2)
		}
		w.U8(slot)
	}
	w.U16(sk.SkillID)
	w.U8(sk.SkillLevel)
	for _, v := range damage {
		w.U16(v)
	}
	if healed != nil {
		for _, v := range healed {
			w.U16(v)
		}
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSkillResult — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L123)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillResult(p []byte) (m SkillResult, err error) {
	r := NewReader(p)
	m.Result = r.U8()
	m.Source, m.Target = r.U32(), r.U32()
	if Op(p) == MobSkillUse || Op(p) == MobSkillDrain {
		m.AttackSlot = r.U8()
	}
	m.ID, m.Level = r.U16(), r.U8()
	m.HP, m.SP, m.MP = r.U16(), r.U16(), r.U16()
	if Op(p) == SkillUserDrain || Op(p) == SkillMobDrain || Op(p) == MobSkillDrain {
		m.HealedHP, m.HealedSP, m.HealedMP = r.U16(), r.U16(), r.U16()
	}
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("skill result: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type SkillResult struct {
	Result                       uint8
	AttackSlot                   uint8
	Source, Target               uint32
	ID                           uint16
	Level                        uint8
	HP, SP, MP                   uint16
	HealedHP, HealedSP, HealedMP uint16
}
```

</details>

<details><summary>Op — internal/proto/rw.go</summary>

[Source definition](../../internal/proto/rw.go#L161)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Op(payload []byte) Opcode {
	if len(payload) < 2 {
		return 0
	}
	return Opcode(itemstack.Base(binary.LittleEndian.Uint16(payload)))
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:976</summary>

[Source branch](../../internal/game/state.go#L976)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		result, err := proto.DecodeSkillResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkill = result
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:182</summary>

[Source branch](../../internal/app/audio.go#L182)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.HP > 0 {
			a.playMobHitSound(r.Target, r.Result)
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:47</summary>

[Source branch](../../internal/app/skill_effects.go#L47)

```go
case proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		a.startMobSkillEffects(a.state.LastSkill, proto.Op(p) != proto.MobSkillOther)
```

</details>

<details><summary>confirmedSkillFeedback — internal/app/skill_feedback.go:31</summary>

[Source branch](../../internal/app/skill_feedback.go#L31)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := a.state.LastSkill
		if r.Result > 3 || r.Target == 0 {
			return
		}
		source, target, value = r.Source, r.Target, r.HP
		critical = r.Result == 1
		visible := source == a.state.SelfID || target == a.state.SelfID || target == a.state.Target
		if visible && r.Result < 3 {
			a.showDrainRecovery(r.Source, r.HealedHP, r.HealedSP, r.HealedMP, critical)
		}
		d, ok := a.skillDefinition(r.ID, r.Level)
		if a.wv != nil && ok {
			secondary := op == proto.SkillPartyMember || op == proto.SkillMobOther
			if a.queuePhysicalSkill(r, d, secondary) || a.deliverMeleeSkillHit(r, d, secondary) {
				return
			}
			if !secondary && a.holdSpellHit(r, d) {
				return
			}
			if d.Effect == 1 || d.Effect == 3 || d.Effect == 5 {
				a.playCharacterDamageVoice(r.Target, r.Result, r.HP)
				if r.HP > 0 && r.Result <= 1 {
					a.reactToMobHit(a.wv.mobs[r.Target])
				}
			}
			// A spell without a flying missile lands its stored blow now.
			if a.skillCriticalShakes(r, d, secondary) {
				a.cameraShake(.2)
			}
		}
		a.playEntitySound(r.Target, skillHitSound(r))
		if r.Result == 3 {
			label = lblMiss
		} else if ok && d.Effect == 2 {
			label = lblHealing
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:220</summary>

[Source branch](../../internal/app/system_chat.go#L220)

```go
case proto.SkillUse, proto.SkillUseNoTarget, proto.SkillUserDrain, proto.SkillMobDrain, proto.SkillPartyMember, proto.SkillMobOther, proto.MobSkillUse, proto.MobSkillDrain, proto.MobSkillOther:
		r := s.LastSkill
		if r.Source != s.SelfID && r.Target != s.SelfID {
			return
		}
		if r.Result == 4 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1100, map[string]string{"s": skillName(r.ID, r.Level)})
			}
			return
		}
		if r.Result > 3 {
			switch r.Result {
			case 5:
				a.systemMessage(1, 233, nil)
			case 11:
				a.systemMessage(1, 317, nil)
			}
			return
		}
		level := r.Level
		if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
		def, _ := a.skillDefinition(r.ID, level)
		name := def.Name
		target := a.chatEntityName(r.Target)
		if proto.Op(p) == proto.SkillUse || proto.Op(p) == proto.SkillUseNoTarget || proto.Op(p) == proto.SkillUserDrain || proto.Op(p) == proto.SkillMobDrain || proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain {
			id, style := 1100, uint8(0)
			if r.Source != s.SelfID {
				id, style = 1300, 1
			}
			a.systemMessage(style, id, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
		}
		if r.Result == 3 {
			if r.Source == s.SelfID {
				a.systemMessage(0, 1108, map[string]string{"s": name, "t": target})
			} else {
				a.systemMessage(1, 1306, map[string]string{"s": name, "p": a.chatEntityName(r.Source)})
			}
			return
		}
		id := 1101
		if r.Result == 1 {
			id = 1102
		}
		if def.Effect == 2 {
			id = 1104
			if r.Target == s.SelfID {
				id = 1103
			}
		}
		style := uint8(0)
		if r.Source != s.SelfID {
			style = 1
			id = 1301
			if r.Result == 1 {
				id = 1302
			}
			if def.Effect == 2 {
				id = 1303
				style = 4
			}
		}
		if r.HP == 0 && r.MP == 0 && r.SP == 0 {
			notice := 1106
			if r.Source != s.SelfID {
				notice = 1305
			}
			a.systemMessage(style, notice, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source)})
			return
		}
		for poolIndex, amount := range []uint16{r.HP, r.MP, r.SP} {
			if amount > 0 {
				a.combatMessage(style, id, map[string]string{"s": name, "t": target, "p": a.chatEntityName(r.Source), "v": number(uint32(amount)), "hp": a.combatPoolLabel(poolIndex, def.Effect != 2)})
			}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:241</summary>

[Source branch](../../internal/app/system_chat.go#L241)

```go
if proto.Op(p) == proto.MobSkillUse || proto.Op(p) == proto.MobSkillDrain || proto.Op(p) == proto.MobSkillOther {
			level = 100
		}
```

</details>

## Opcode 060e

**`0x060E` — Literal opcode**

Broadcasts the additional damage component of a monster skill to nearby players.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyMobSkill (server/internal/world/combat.go)](../../server/internal/world/combat.go#L273)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyMobSkill — server/internal/world/combat.go</summary>

[Source definition](../../server/internal/world/combat.go#L273)

**Field operations in source order** — `w.U32(d.MobGlobalID)` → `w.U32(ch.ID)` → `w.U16(sk.SkillID)` → `w.U8(sk.SkillLevel)` → `w.U16(shownAdd[0])` → `w.U16(shownAdd[1])` → `w.U16(shownAdd[2])`.

```go
func (s *Session) applyMobSkill(d pendingDamage, md *db.MobDef, mc *mobCombat, sk *db.SkillDef, stats *CharacterStats) bool {
	ch := s.char
	mob, _ := MobByID(ch.MapID, d.MobGlobalID)
	hits := 1
	if sk.TypeDetail == detailMulti {
		hits = int(sk.MultiAttack)
	}
	killed := false
	for i := 0; i < hits && !killed; i++ {
		first := d.First && sk.TypeDetail != detailMulti
		drain := first && sk.TypeDetail == detailDrain
		var damage [3]int32
		result := uint8(attackSuccessNormal)
		if s.blocksDebuff(sk) || s.blocksAttack(int(sk.Kind)) || s.immuneToLapisSkill(sk) || s.blocksStatusSkill(sk) || !mobSkillHits(mc, sk, stats) {
			result = attackResultMiss
		} else {
			duelHitBy(s.player, 0)
			var crit bool
			damage, crit = mobSkillDamage(mc, md, sk, stats, mob.CurrentHP)
			if crit {
				result = attackResultCritical
			}
		}
		if damage[0] > 0 || damage[1] > 0 || damage[2] > 0 {
			s.breakCombatForm()
			s.breakStealth()
		}
		hp := uint32(max(damage[0], 0))
		if hp > 0 && stats.Absorption > 0 {
			hp = max(satSub(hp, stats.Absorption), 1)
		}
		// CMob::AttackUser: a landed skill goes through CUser::ChkMirror for its
		// category; a mirrored hit spares the player and hurts the mob instead.
		mirrored := result != attackResultMiss && s.reflects(min(int(sk.Kind), 2), md)
		if result != attackResultMiss && !mirrored &&
			(damage != [3]int32{} || sk.TypeEffect != typeEffectDebuff || s.canAddEffect(sk)) {
			s.interruptCastOnHit(time.Now())
		}
		var back [3]uint16
		if mirrored {
			back = [3]uint16{uint16(min(hp, 65535)), uint16(min(max(damage[1], 0), 65535)), uint16(min(max(damage[2], 0), 65535))}
			hp, damage[1], damage[2] = 0, 0, 0
		}
		if damage[1] > 0 || damage[2] > 0 {
			s.spendDelta(uint32(max(damage[2], 0)), uint32(max(damage[1], 0)))
			if hp == 0 {
				s.persist()
			}
		}
		if !mirrored {
			killed = s.takeMobDamage(d, hp, stats)
		}
		if hp > 0 {
			hp = s.assisted[0]
			damage[1], damage[2] = damage[1]+int32(s.assisted[1]), damage[2]+int32(s.assisted[2])
		}
		words := [3]uint16{uint16(min(hp, 65535)), uint16(min(max(damage[1], 0), 65535)), uint16(min(max(damage[2], 0), 65535))}
		var frame []byte
		switch {
		case drain:
			var healed [3]uint16
			if mirrored {
				// the mob is not healed by a mirrored drain
			} else if r, gain, ok := HealMob(ch.MapID, d.MobGlobalID, hp); ok {
				healed[0] = uint16(min(gain, 65535))
				sendNear(ch.MapID, r.PosX, r.PosZ, CombatRadius, buildMobCurrentHP(r.ID, r.CurrentHP), "0x0610 mob hp after drain")
			}
			frame = buildMobSkillPacket(0x060C, result, d.MobGlobalID, ch.ID, sk, words, &healed, d.Slot)
		case i == 0 && (d.First || d.StartsCast):
			frame = buildMobSkillPacket(0x060B, result, d.MobGlobalID, ch.ID, sk, words, nil, d.Slot)
		default:
			frame = buildMobSkillPacket(0x060D, result, d.MobGlobalID, ch.ID, sk, words, nil)
		}
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, frame, "mob skill on character")
		if mirrored {
			s.reflectToMob(d.MobGlobalID, back)
		}
		s.log.Printf("GX Server World mob skill mob_global_id=%d mob_id=%d skill_id=%d result=%d damage=%d killed=%t",
			d.MobGlobalID, d.MobID, sk.SkillID, result, hp, killed)
		if !killed && !drain && result != attackResultMiss && (sk.AddDamageHP != 0 || sk.AddDamageSP != 0 || sk.AddDamageMP != 0) {
			add := extraSkillDamage(sk, 100+mobLevelPenalty(stats.Level, mc.Level))
			extra := [3]uint16{uint16(add[0]), uint16(add[1]), uint16(add[2])}
			addMirrored := mirrored || s.reflects(min(int(sk.Kind), 2), md)
			shownAdd := extra
			if addMirrored {
				shownAdd = [3]uint16{}
			} else {
				if add[1] != 0 || add[2] != 0 {
					s.spendDelta(add[2], add[1])
					if add[0] == 0 {
						s.persist()
					}
				}
				killed = s.takeMobDamage(d, add[0], stats)
			}
			w := packet.New(0x060E)
			w.U32(d.MobGlobalID)
			w.U32(ch.ID)
			w.U16(sk.SkillID)
			w.U8(sk.SkillLevel)
			w.U16(shownAdd[0])
			w.U16(shownAdd[1])
			w.U16(shownAdd[2])
			sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "0x060E mob skill extra damage")
			if addMirrored {
				s.reflectToMob(d.MobGlobalID, extra)
			}
		}
		// CMob::AttackUser(skill): a debuff stays on the player.
		if !killed && result != attackResultMiss && sk.TypeEffect == typeEffectDebuff {
			s.applyMobDebuff(sk, d.MobGlobalID)
		}
		if !killed && result != attackResultMiss {
			s.gemCastsOnMob(d.MobGlobalID, armourGemSkills(s.items)) // BeAttackedItemOption(CMob)
		}
		refreshed := s.stats()
		stats = &refreshed
	}
	// A sacrifice skill (detail 23) pays the caster's whole HP after the blow
	// resolves. For a mob ("Self Destruction") that means dying with no credit,
	// drop or experience, exactly like the player's afterSkillStrikes.
	if sk.TypeDetail == detailSacrifice {
		s.eraseMob(d.MobGlobalID)
	}
	s.afterMobDamage(d, killed)
	return killed
}
```

</details>

## Opcode 0610

**`0x0610` — MobCurrentHitpoints**

Updates a monster's current HP.

Declarations: [packet.MobCurrentHitpoints](../../server/internal/packet/packet.go#L117), [proto.MobCurrentHitpoints](../../internal/proto/opcodes.go#L99).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobCurrentHP (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1623)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1107)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobCurrentHP — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1623)

**Field operations in source order** — `w.U32(mobID)` → `w.U32(hp)`.

```go
func buildMobCurrentHP(mobID, hp uint32) []byte {
	w := packet.New(packet.MobCurrentHitpoints)
	w.U32(mobID)
	w.U32(hp)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeMobHealth — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L21)

**Field operations in source order** — `r.U32()` → `r.I32()`.

```go
func DecodeMobHealth(p []byte) (m MobHealth, err error) {
	r := NewReader(p)
	m.ID, m.HP = r.U32(), r.I32()
	return m, r.Err()
}
```

```go
type MobHealth struct {
	ID uint32
	HP int32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1107</summary>

[Source branch](../../internal/game/state.go#L1107)

```go
case proto.TargetMobHpUpdate, proto.MobCurrentHitpoints:
		hp, err := proto.DecodeMobHealth(p)
		if err != nil {
			return fail(err)
		}
		if e := s.Entities[hp.ID]; e != nil && e.Kind == KindMob {
			e.HP = hp.HP
			e.HealthKnown = true
			e.Dead = hp.HP == 0
		}
```

</details>

## Opcode 0e01

**`0x0E01` — MapNpcEnter**

Introduces a map NPC to the receiving client.

Declarations: [packet.MapNpcEnter](../../server/internal/packet/packet.go#L118), [proto.MapNpcEnter](../../internal/proto/opcodes.go#L100).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildNpcEnter (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1422)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L182)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildNpcEnter — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1422)

**Field operations in source order** — `w.U32(n.ID)` → `w.U8(n.Type)` → `w.U16(n.TypeID)` → `w.F32(n.PosX)` → `w.F32(n.PosY)` → `w.F32(n.PosZ)` → `w.U16(n.Angle)` → `w.Bool(true)`.

```go
func buildNpcEnter(n *MapNpc) []byte {
	w := packet.New(packet.MapNpcEnter)
	w.U32(n.ID)
	w.U8(n.Type)
	w.U16(n.TypeID)
	w.F32(n.PosX)
	w.F32(n.PosY)
	w.F32(n.PosZ)
	w.U16(n.Angle)
	if n.Summoned {
		w.Bool(true)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeNpcEnter — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L344)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U16()` → `r.Bool()`.

```go
func DecodeNpcEnter(p []byte) (m NpcSpawn, err error) {
	r := NewReader(p)
	m.ID, m.Type, m.TypeID = r.U32(), r.U8(), r.U16()
	m.X, m.Y, m.Z, m.Angle = r.F32(), r.F32(), r.F32(), r.U16()
	if r.Remaining() > 0 {
		m.Summoned = r.Bool()
	}
	return m, r.Err()
}
```

```go
type NpcSpawn struct {
	Summoned bool
	ID       uint32
	Type     uint8
	TypeID   uint16
	X, Y, Z  float32
	Angle    uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:182</summary>

[Source branch](../../internal/game/state_entities_packets.go#L182)

```go
case proto.MapNpcEnter:
		n, err := proto.DecodeNpcEnter(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.Entities[n.ID] = &Entity{Kind: KindNpc, Summoned: n.Summoned, ID: n.ID, NpcType: n.Type, TypeID: n.TypeID, X: n.X, Y: n.Y, Z: n.Z, Dir: n.Angle}
```

</details>

## Opcode 0e02

**`0x0E02` — MapNpcLeave**

Removes a map NPC from the receiving client.

Declarations: [packet.MapNpcLeave](../../server/internal/packet/packet.go#L119), [proto.MapNpcLeave](../../internal/proto/opcodes.go#L101).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildNpcLeave (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1437)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L40)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildNpcLeave — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1437)

**Field operations in source order** — `w.U32(id)`.

```go
func buildNpcLeave(id uint32) []byte {
	w := packet.New(packet.MapNpcLeave)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L213)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:40</summary>

[Source branch](../../internal/game/state_entities_packets.go#L40)

```go
case proto.UserLeave, proto.MobLeave, proto.MapNpcLeave:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return ev.packetError(err)
		}
		delete(s.Entities, id)
		if ev.Op == proto.UserLeave {
			delete(s.ShopSigns, id)
			delete(s.PlayerForms, id)
			delete(s.Transforms, id)
		}
		if s.Target == id {
			s.Target = 0
		}
```

</details>

## Opcode 0e03

**`0x0E03` — MapNpcMove**

Updates a map NPC following its movement or patrol.

Declarations: [packet.MapNpcMove](../../server/internal/packet/packet.go#L120), [proto.MapNpcMove](../../internal/proto/opcodes.go#L102).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildNpcMove (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1443)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L188)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildNpcMove — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1443)

**Field operations in source order** — `w.U32(n.ID)` → `w.U8(motion)` → `w.F32(n.PosX)` → `w.F32(n.PosY)` → `w.F32(n.PosZ)`.

```go
func buildNpcMove(n *MapNpc, motion uint8) []byte {
	w := packet.New(packet.MapNpcMove)
	w.U32(n.ID)
	w.U8(motion)
	w.F32(n.PosX)
	w.F32(n.PosY)
	w.F32(n.PosZ)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeNpcMove — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L361)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodeNpcMove(p []byte) (n NpcMotion, err error) {
	r := NewReader(p)
	n.ID, n.Motion, n.X, n.Y, n.Z = r.U32(), r.U8(), r.F32(), r.F32(), r.F32()
	return n, r.Err()
}
```

```go
type NpcMotion struct {
	ID      uint32
	Motion  uint8
	X, Y, Z float32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:188</summary>

[Source branch](../../internal/game/state_entities_packets.go#L188)

```go
case proto.MapNpcMove:
		n, err := proto.DecodeNpcMove(p)
		if err != nil {
			return ev.packetError(err)
		}
		if e := s.Entities[n.ID]; e != nil && e.Kind == KindNpc {
			e.Motion, e.X, e.Y, e.Z = n.Motion, n.X, n.Y, n.Z
			e.MoveSerial++
		}
```

</details>

## Opcode 0e04

**`0x0E04` — NpcTalk**

Requests interaction with an NPC and sends the server talk response when applicable.

Declarations: [packet.NpcTalk](../../server/internal/packet/packet.go#L142), [proto.NpcTalk](../../internal/proto/opcodes.go#L125).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L128)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L48)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:128</summary>

[Source branch](../../server/internal/world/dispatch.go#L128)

```go
case packet.NpcTalk:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.useNpc(id)
		}
```

</details>

## Opcode 0e05

**`0x0E05` — MapNpcAttackPlayer**

Represents a map NPC's attack on a player in the client.

Declarations: [packet.MapNpcAttackPlayer](../../server/internal/packet/packet.go#L121), [proto.MapNpcAttackPlayer](../../internal/proto/opcodes.go#L103).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildNpcAttack (server/internal/world/npc_guard.go)](../../server/internal/world/npc_guard.go#L247)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L197), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L148)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildNpcAttack — server/internal/world/npc_guard.go</summary>

[Source definition](../../server/internal/world/npc_guard.go#L247)

**Field operations in source order** — `w.U8(1)` → `w.U32(npcID)` → `w.U32(target)` → `w.U16(uint16(min(hp, 65535)))`.

```go
func buildNpcAttack(npcID, target uint32, mob bool, hp uint32) []byte {
	op := packet.MapNpcAttackPlayer
	if mob {
		op = packet.MapNpcAttackMob
	}
	w := packet.New(op)
	w.U8(1)
	w.U32(npcID)
	w.U32(target)
	w.U16(uint16(min(hp, 65535)))
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeNpcAttack — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L373)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()`.

```go
func DecodeNpcAttack(p []byte) (a NpcAttack, err error) {
	r := NewReader(p)
	a.Result, a.Source, a.Target, a.HP = r.U8(), r.U32(), r.U32(), r.U16()
	return a, r.Err()
}
```

```go
type NpcAttack struct {
	Result         uint8
	Source, Target uint32
	HP             uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:197</summary>

[Source branch](../../internal/game/state_entities_packets.go#L197)

```go
case proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		hit, err := proto.DecodeNpcAttack(p)
		if err != nil {
			return ev.packetError(err)
		}
		if e := s.Entities[hit.Source]; e != nil && e.Kind == KindNpc {
			e.NpcAttackTarget = hit.Target
			e.NpcAttackSerial++
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:148</summary>

[Source branch](../../internal/app/combat_animation.go#L148)

```go
case proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		if hit, err := proto.DecodeNpcAttack(p); err == nil && (hit.Target == a.state.SelfID || hit.Target == a.state.Target) {
			a.showCombatNumber(hit.Target, hit.HP, false, false, combatDamage)
		}
```

</details>

## Opcode 0e06

**`0x0E06` — MapNpcAttackMob**

Represents a map NPC's attack on a monster in the client.

Declarations: [packet.MapNpcAttackMob](../../server/internal/packet/packet.go#L122), [proto.MapNpcAttackMob](../../internal/proto/opcodes.go#L104).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildNpcAttack (server/internal/world/npc_guard.go)](../../server/internal/world/npc_guard.go#L247)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L197), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L148)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildNpcAttack — server/internal/world/npc_guard.go</summary>

[Source definition](../../server/internal/world/npc_guard.go#L247)

**Field operations in source order** — `w.U8(1)` → `w.U32(npcID)` → `w.U32(target)` → `w.U16(uint16(min(hp, 65535)))`.

```go
func buildNpcAttack(npcID, target uint32, mob bool, hp uint32) []byte {
	op := packet.MapNpcAttackPlayer
	if mob {
		op = packet.MapNpcAttackMob
	}
	w := packet.New(op)
	w.U8(1)
	w.U32(npcID)
	w.U32(target)
	w.U16(uint16(min(hp, 65535)))
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeNpcAttack — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L373)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U32()` → `r.U16()`.

```go
func DecodeNpcAttack(p []byte) (a NpcAttack, err error) {
	r := NewReader(p)
	a.Result, a.Source, a.Target, a.HP = r.U8(), r.U32(), r.U32(), r.U16()
	return a, r.Err()
}
```

```go
type NpcAttack struct {
	Result         uint8
	Source, Target uint32
	HP             uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1348</summary>

[Source branch](../../internal/game/state.go#L1348)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:197</summary>

[Source branch](../../internal/game/state_entities_packets.go#L197)

```go
case proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		hit, err := proto.DecodeNpcAttack(p)
		if err != nil {
			return ev.packetError(err)
		}
		if e := s.Entities[hit.Source]; e != nil && e.Kind == KindNpc {
			e.NpcAttackTarget = hit.Target
			e.NpcAttackSerial++
		}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:148</summary>

[Source branch](../../internal/app/combat_animation.go#L148)

```go
case proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		if hit, err := proto.DecodeNpcAttack(p); err == nil && (hit.Target == a.state.SelfID || hit.Target == a.state.Target) {
			a.showCombatNumber(hit.Target, hit.HP, false, false, combatDamage)
		}
```

</details>
