# Protocol: Targets, ground objects and world time

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0303`](#opcode-0303) | CharacterShape |
| [`0x0304`](#opcode-0304) | TargetMobGetState |
| [`0x0305`](#opcode-0305) | TargetMobHpUpdate |
| [`0x0307`](#opcode-0307) | InspectEquipment |
| [`0x030A`](#opcode-030a) | TargetClear |
| [`0x030B`](#opcode-030b) | TargetEffects |
| [`0x030C`](#opcode-030c) | TargetEffectAdd |
| [`0x030D`](#opcode-030d) | TargetEffectRemove |
| [`0x0401`](#opcode-0401) | MapAddItem |
| [`0x0402`](#opcode-0402) | MapRemoveItem |
| [`0x0404`](#opcode-0404) | WorldDay |
| [`0x0406`](#opcode-0406) | CharacterReviveInit |

## Opcode 0303

**`0x0303` — CharacterShape**

Sends the appearance and equipment data used to render a visible player.

Declarations: [packet.CharacterShape](../../server/internal/packet/packet.go#L96), [proto.CharacterShape](../../internal/proto/opcodes.go#L79).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterShapeGuild (server/internal/world/character.go)](../../server/internal/world/character.go#L617)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1348), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L130)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterShapeGuild — server/internal/world/character.go</summary>

[Source definition](../../server/internal/world/character.go#L617)

**Field operations in source order** — `w.U32(charID(ch))` → `w.U8(0)` → `w.U8(1)` → `w.U8(0)` → `w.U8(faction)` → `w.Bytes([]byte{ch.Race, ch.Hair, ch.Face, ch.Height, ch.Class, ch.Gender, 0, 0})` → `w.Bytes(make([]byte, 8))` → `w.U32(ch.Kills)` → `w.U32(0)` → `w.Bytes([]byte{it.Type, it.TypeID, enchantLevel(it)})` → `w.Bytes([]byte{0, 0, 0})` → `w.FixedString(charName(ch), 21)` → `w.Bytes(cloak.Gems[:])` → `w.Bytes(make([]byte, 6))` → `w.FixedString(guildName, 25)`.

```go
func buildCharacterShapeGuild(ch *db.Character, faction uint8, items []db.Item, motion uint8, guildName string) []byte {
	w := packet.New(packet.CharacterShape)
	w.U32(charID(ch))
	w.U8(0) // alive
	if motion == 1 {
		w.U8(1)
	} else {
		w.U8(0)
	}
	w.U8(faction)
	if ch != nil {
		w.Bytes([]byte{ch.Race, ch.Hair, ch.Face, ch.Height, ch.Class, ch.Gender, 0, 0})
	} else {
		w.Bytes(make([]byte, 8))
	}
	if ch != nil {
		w.U32(ch.Kills)
	} else {
		w.U32(0)
	}
	for slot := uint8(0); slot < 8; slot++ {
		if it := equippedItem(items, slot); it != nil {
			w.Bytes([]byte{it.Type, it.TypeID, enchantLevel(it)})
		} else {
			w.Bytes([]byte{0, 0, 0})
		}
	}
	w.FixedString(charName(ch), 21)
	if cloak := equippedItem(items, 7); cloak != nil {
		w.Bytes(cloak.Gems[:])
	} else {
		w.Bytes(make([]byte, 6))
	}
	w.FixedString(guildName, 25)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeUserShape — internal/proto/entities.go</summary>

[Source definition](../../internal/proto/entities.go#L44)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U32()` → `r.U8()` → `r.Fixed(21)` → `r.U8()` → `r.Fixed(25)`.

```go
func DecodeUserShape(p []byte) (m UserShape, err error) {
	r := NewReader(p)
	m.ID = r.U32()
	m.Dead, m.Motion, m.Faction = r.U8(), r.U8(), r.U8()
	m.Race, m.Hair, m.Face, m.Height, m.Class, m.Gender, m.Unk, m.Mode = r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.U8()
	m.Kills = r.U32()
	for i := range m.Equipment {
		for j := range m.Equipment[i] {
			m.Equipment[i][j] = r.U8()
		}
	}
	m.Name = r.Fixed(21)
	// The original reads cloak gems only when equipment slot 7 is set.
	// Rapture also sends six zero bytes without a cloak (discrepancy #2).
	if m.Equipment[7][0] != 0 || r.Remaining() == 31 {
		for i := range m.Cloak {
			m.Cloak[i] = r.U8()
		}
	}
	m.Guild = r.Fixed(25)
	if err := r.Err(); err != nil {
		return m, err
	}
	if r.Remaining() != 0 {
		return m, fmt.Errorf("user shape: %d trailing bytes", r.Remaining())
	}
	return m, nil
}
```

```go
type UserShape struct {
	Costume, Pet, Wings, Aura                          [2]uint8 // Populated by separate equipment updates.
	ID                                                 uint32
	Dead, Motion, Faction                              uint8
	Race, Hair, Face, Height, Class, Gender, Unk, Mode uint8
	Kills                                              uint32
	Equipment                                          [8][3]uint8
	Name                                               string
	Cloak                                              [6]uint8
	Guild                                              string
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

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:130</summary>

[Source branch](../../internal/game/state_entities_packets.go#L130)

```go
case proto.CharacterShape:
		shape, err := proto.DecodeUserShape(p)
		if err != nil {
			return ev.packetError(err)
		}
		e := &s.Self
		if shape.ID != s.SelfID {
			e = s.Entities[shape.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: shape.ID}
				s.Entities[shape.ID] = e
			}
		}
		if e.Shape != nil {
			shape.Costume, shape.Pet, shape.Wings, shape.Aura = e.Shape.Costume, e.Shape.Pet, e.Shape.Wings, e.Shape.Aura
		}
		e.Shape = &shape
		e.PvPKills, e.PvPKillsKnown = shape.Kills, true
		e.Dead = shape.Dead != 0
```

</details>

## Opcode 0304

**`0x0304` — TargetMobGetState**

Queries a selected mob's current state and returns its targeting snapshot.

Declarations: [packet.TargetMobGetState](../../server/internal/packet/packet.go#L82), [proto.TargetMobGetState](../../internal/proto/opcodes.go#L65).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L283)

**S→C serializers:** [buildMobState (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1517)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1055), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L154)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobState — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1517)

**Field operations in source order** — `w.U32(m.ID)` → `w.I32(int32(min(m.CurrentHP, math.MaxInt32)))` → `w.U8(mods.attackSpeedIndex())` → `w.U8(mods.moveSpeedIndex())`.

```go
func buildMobState(m *MapMob) []byte {
	w := packet.New(packet.TargetMobGetState)
	w.U32(m.ID)
	w.I32(int32(min(m.CurrentHP, math.MaxInt32)))
	mods := m.mods()
	w.U8(mods.attackSpeedIndex())
	w.U8(mods.moveSpeedIndex())
	return w.MustFinish()
}
```

</details>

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

<details><summary>dispatch — server/internal/world/dispatch.go:283</summary>

[Source branch](../../server/internal/world/dispatch.go#L283)

```go
case packet.TargetMobHpUpdate, packet.TargetMobGetState:
		if len(p) >= 6 && s.char != nil {
			id, _ := packet.U32(p[2:])
			if m, ok := MobByID(s.char.MapID, id); ok {
				if op == packet.TargetMobHpUpdate {
					s.send(buildMobTargetHP(&m), "0x0305 mob target hp")
				} else {
					// Visibility already publishes movement. A target snapshot would interrupt the active segment.
					s.send(buildMobState(&m), "0x0304 mob state")
				}
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:1055</summary>

[Source branch](../../internal/game/state.go#L1055)

```go
case proto.TargetMobGetState:
		r := proto.NewReader(p)
		id, hp := r.U32(), r.I32()
		attack, move := r.U8(), r.U8()
		if err := r.Err(); err != nil {
			return fail(err)
		}
		if e := s.Entities[id]; e != nil && e.Kind == KindMob {
			e.HP = hp
			e.HealthKnown = true
			e.MobSpeedKnown = true
			e.MobAttackSpeed, e.MobMoveSpeed = attack, move
			e.Dead = hp == 0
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

## Opcode 0305

**`0x0305` — TargetMobHpUpdate**

Requests HP for a runtime mob ID. The world replies with the mob's current HP if it exists on the character's map.

Declarations: [packet.TargetMobHpUpdate](../../server/internal/packet/packet.go#L83), [proto.TargetMobHpUpdate](../../internal/proto/opcodes.go#L66).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L283)

**S→C serializers:** [buildMobTargetHP (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1509)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1107)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobTargetHP — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1509)

**Field operations in source order** — `w.U32(m.ID)` → `w.I32(int32(min(m.CurrentHP, math.MaxInt32)))`.

```go
func buildMobTargetHP(m *MapMob) []byte {
	w := packet.New(packet.TargetMobHpUpdate)
	w.U32(m.ID)
	w.I32(int32(min(m.CurrentHP, math.MaxInt32)))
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

<details><summary>dispatch — server/internal/world/dispatch.go:283</summary>

[Source branch](../../server/internal/world/dispatch.go#L283)

```go
case packet.TargetMobHpUpdate, packet.TargetMobGetState:
		if len(p) >= 6 && s.char != nil {
			id, _ := packet.U32(p[2:])
			if m, ok := MobByID(s.char.MapID, id); ok {
				if op == packet.TargetMobHpUpdate {
					s.send(buildMobTargetHP(&m), "0x0305 mob target hp")
				} else {
					// Visibility already publishes movement. A target snapshot would interrupt the active segment.
					s.send(buildMobState(&m), "0x0304 mob state")
				}
			}
		}
```

</details>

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

## Opcode 0307

**`0x0307` — InspectEquipment**

Requests inspection of another character and returns the permitted equipment data.

Declarations: [packet.InspectEquipment](../../server/internal/packet/packet.go#L84), [proto.InspectEquipment](../../internal/proto/inspect.go#L5).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L281)

**S→C serializers:** [buildInspectEquipment (server/internal/world/inspect.go)](../../server/internal/world/inspect.go#L49)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L106)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildInspectEquipment — server/internal/world/inspect.go</summary>

[Source definition](../../server/internal/world/inspect.go#L49)

**Field operations in source order** — `w.U8(count)` → `w.U8(uint8(slot))` → `w.U8(item.Type)` → `w.U8(item.TypeID)` → `w.U16(item.Quality)` → `w.Bytes(item.Gems[:])` → `w.FixedString(item.CraftName, 21)` → `w.U32(target)`.

```go
func buildInspectEquipment(target uint32, items [proto.InspectSlots]db.Item) []byte {
	w := packet.New(packet.InspectEquipment)
	var count uint8
	for _, item := range items {
		if item.Type != 0 && item.TypeID != 0 {
			count++
		}
	}
	w.U8(count)
	for slot, item := range items {
		if item.Type == 0 || item.TypeID == 0 {
			continue
		}
		w.U8(uint8(slot))
		w.U8(item.Type)
		w.U8(item.TypeID)
		w.U16(item.Quality)
		w.Bytes(item.Gems[:])
		w.FixedString(item.CraftName, 21)
	}
	w.U32(target)
	return w.MustFinish()
}
```

</details>

<details><summary>InspectPacket — internal/proto/inspect.go</summary>

[Source definition](../../internal/proto/inspect.go#L10)

**Field operations in source order** — `w.U32(target)`.

```go
func InspectPacket(target uint32) []byte {
	w := NewWriter(InspectEquipment)
	w.U32(target)
	return w.Bytes()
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

<details><summary>DecodeInspectEquipment — internal/proto/inspect.go</summary>

[Source definition](../../internal/proto/inspect.go#L18)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.Fixed(21)` → `r.U32()`.

```go
func DecodeInspectEquipment(p []byte) (target uint32, items [InspectSlots]InventoryItem, err error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > len(items) || (r.Remaining() != n*32 && r.Remaining() != n*32+4) {
		return 0, items, fmt.Errorf("invalid inspection equipment count")
	}
	for range n {
		slot := r.U8()
		item := InventoryItem{Slot: slot, Type: r.U8(), TypeID: r.U8(), Quality: r.U16(), Count: 1}
		for i := range item.Gems {
			item.Gems[i] = r.U8()
		}
		item.Craft = r.Fixed(21)
		if int(slot) >= len(items) || item.Type == 0 || item.TypeID == 0 || items[slot].Type != 0 {
			return 0, items, fmt.Errorf("invalid inspection slot %d", slot)
		}
		items[slot] = item
	}
	if r.Remaining() == 4 {
		target = r.U32()
		if target == 0 {
			return 0, items, fmt.Errorf("invalid inspection target")
		}
	}
	return target, items, r.Err()
}
```

</details>

<details><summary>handleInspectEquipment — server/internal/world/inspect.go</summary>

[Source definition](../../server/internal/world/inspect.go#L9)

**Field operations in source order** — `proto.NewReader(p).U32()`.

```go
func (s *Session) handleInspectEquipment(p []byte) {
	if s.char == nil || s.awaitingMapLoad || len(p) != 6 {
		return
	}
	id := proto.NewReader(p).U32()
	if id == 0 || id == s.char.ID {
		return
	}
	// Native PacketGetInfo resolves the target inside the requester's zone.
	realm.registryMu.Lock()
	target := realm.registry[s.char.MapID][id]
	if target == nil {
		realm.registryMu.Unlock()
		return
	}
	items, ok := target.inspectEquipment(s.char, s.faction, s.isAdmin)
	realm.registryMu.Unlock()
	if ok {
		s.send(buildInspectEquipment(id, items), "0x0307 inspect equipment")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:281</summary>

[Source branch](../../server/internal/world/dispatch.go#L281)

```go
case packet.InspectEquipment:
		s.handleInspectEquipment(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:106</summary>

[Source branch](../../internal/app/world_packets.go#L106)

```go
if proto.Op(p) == proto.InspectEquipment {
		a.confirmedInspect(p)
		return
	}
```

</details>

## Opcode 030a

**`0x030A` — TargetClear**

Disables the current server auto-attack when the client clears its target. The dispatch branch is shared with [0x0212](protocol-actions.md#opcode-0212).

Declarations: [packet.TargetClear](../../server/internal/packet/packet.go#L85), [proto.TargetClear](../../internal/proto/opcodes.go#L67).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L242)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:242</summary>

[Source branch](../../server/internal/world/dispatch.go#L242)

```go
case packet.AutoAttackStop, packet.TargetClear:
		s.autoAttack = false
```

</details>

## Opcode 030b

**`0x030B` — TargetEffects**

Sends a snapshot of the selected target's active effects.

Declarations: [proto.TargetEffects](../../internal/proto/target_effects.go#L7).

Source notes: Native target-effect readers: 0x5667a0, rendered by 0x50b6a0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [tickTargetEffects (server/internal/world/target_effects.go)](../../server/internal/world/target_effects.go#L35)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L834)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tickTargetEffects — server/internal/world/target_effects.go</summary>

[Source definition](../../server/internal/world/target_effects.go#L35)

**Field operations in source order** — `w.U32(m.ID)` → `w.U8(element)` → `w.U8(s.effectWatchKind)` → `w.U32(s.effectWatchID)` → `w.U8(uint8(len(effects)))` → `w.U16(e.Skill)` → `w.U8(e.Level)` → `w.U32(e.Remaining)`.

```go
func (s *Session) tickTargetEffects(now time.Time) {
	if s.effectWatchID == 0 || s.player == nil || s.char == nil || now.Before(s.effectWatchAt) {
		return
	}
	s.effectWatchAt = now.Add(250 * time.Millisecond)
	var effects []proto.TargetEffect
	valid := false
	left := func(end time.Time) uint32 { return uint32(max(0, math.Ceil(end.Sub(now).Seconds()))) }
	switch s.effectWatchKind {
	case proto.TargetEffectMob:
		if s.player.knows(viewMob, s.effectWatchID) {
			if m, ok := MobByID(s.char.MapID, s.effectWatchID); ok && m.CurrentHP > 0 {
				valid = true
				element := m.scriptedDefensiveElement()
				state := [2]uint32{m.ID, uint32(element)}
				if state != s.targetElementSent {
					s.targetElementSent = state
					w := packet.New(packet.Opcode(proto.GXMobElement))
					w.U32(m.ID)
					w.U8(element)
					s.send(w.MustFinish(), "GX selected mob defensive element")
				}
				for _, b := range m.Effects {
					if n := left(b.endsAt); n > 0 {
						effects = append(effects, proto.TargetEffect{Skill: b.Def.SkillID, Level: b.Def.SkillLevel, Remaining: n})
					}
				}
			}
		}
	case proto.TargetEffectUser:
		p := FindPlayerByID(s.effectWatchID)
		if p != nil && p.MapID() == s.char.MapID && p.IsAlive() && s.player.canSee(p) && (p == s.player || s.player.knows(viewUser, p.CharacterID)) {
			valid = true
			s.sendTargetHealth(p)
			p.mu.Lock()
			for _, b := range p.targetEffects {
				if n := left(b.EndsAt); n > 0 {
					effects = append(effects, proto.TargetEffect{Skill: b.SkillID, Level: b.SkillLevel, Remaining: n})
				}
			}
			p.mu.Unlock()
		}
	}
	effects = effects[:min(len(effects), 255)]
	w := packet.New(packet.Opcode(proto.TargetEffects))
	w.U8(s.effectWatchKind)
	w.U32(s.effectWatchID)
	w.U8(uint8(len(effects)))
	for _, e := range effects {
		w.U16(e.Skill)
		w.U8(e.Level)
		w.U32(e.Remaining)
	}
	frame := w.MustFinish()
	hash := sha256.Sum256(frame)
	if hash != s.effectWatchHash {
		s.effectWatchHash = hash
		s.send(frame, "native selected-target effects")
	}
	// The client asks only when its selection changes, so the watch stays: a
	// target that dies, hides or steps out of view is followed again on return.
	if !valid {
		s.targetHealthSent, s.targetElementSent = [3]uint32{}, [2]uint32{}
	}
}
```

</details>

<details><summary>DecodeTargetEffects — internal/proto/target_effects.go</summary>

[Source definition](../../internal/proto/target_effects.go#L36)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U32()`.

```go
func DecodeTargetEffects(p []byte) (v TargetEffectSnapshot, err error) {
	r := NewReader(p)
	v.Kind, v.ID = r.U8(), r.U32()
	n := int(r.U8())
	if v.Kind != 1 && v.Kind != 2 || r.Remaining() != n*7 {
		return v, fmt.Errorf("invalid target effects snapshot")
	}
	v.Effects = make([]TargetEffect, n)
	for i := range v.Effects {
		v.Effects[i] = TargetEffect{Skill: r.U16(), Level: r.U8(), Remaining: r.U32(), HasRemaining: true}
	}
	return v, r.Err()
}
```

```go
type TargetEffect struct {
	Skill        uint16
	Level        uint8
	Remaining    uint32
	HasRemaining bool
}
```

```go
type TargetEffectSnapshot struct {
	Kind    uint8
	ID      uint32
	Effects []TargetEffect
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:834</summary>

[Source branch](../../internal/game/state.go#L834)

```go
case proto.TargetEffects:
		snapshot, err := proto.DecodeTargetEffects(p)
		if err != nil {
			return fail(err)
		}
		s.TargetEffects = snapshot
		s.TargetEffectsSerial++
```

</details>

## Opcode 030c

**`0x030C` — TargetEffectAdd**

The client applies a target-effect delta to its selected actor. The body contains actor kind, actor ID, skill ID and level. GX uses [0x030B](protocol-targets.md#opcode-030b) for the explicit snapshot request path.

Declarations: [proto.TargetEffectAdd](../../internal/proto/target_effects.go#L8).

Source notes: Native target-effect readers: 0x5667a0, rendered by 0x50b6a0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L841)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeTargetEffectChange — internal/proto/target_effects.go</summary>

[Source definition](../../internal/proto/target_effects.go#L49)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeTargetEffectChange(p []byte) (v TargetEffectSnapshot, e TargetEffect, err error) {
	if len(p) != 10 {
		return v, e, fmt.Errorf("invalid target effect change")
	}
	r := NewReader(p)
	v.Kind, v.ID = r.U8(), r.U32()
	e.Skill, e.Level = r.U16(), r.U8()
	if v.Kind != 1 && v.Kind != 2 {
		return v, e, fmt.Errorf("invalid target effect kind")
	}
	return v, e, r.Err()
}
```

```go
type TargetEffect struct {
	Skill        uint16
	Level        uint8
	Remaining    uint32
	HasRemaining bool
}
```

```go
type TargetEffectSnapshot struct {
	Kind    uint8
	ID      uint32
	Effects []TargetEffect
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

<details><summary>Apply — internal/game/state.go:841</summary>

[Source branch](../../internal/game/state.go#L841)

```go
case proto.TargetEffectAdd, proto.TargetEffectRemove:
		snapshot, e, err := proto.DecodeTargetEffectChange(p)
		if err != nil {
			return fail(err)
		}
		if snapshot.ID == s.TargetEffects.ID && snapshot.Kind == s.TargetEffects.Kind {
			kept := s.TargetEffects.Effects[:0]
			for _, old := range s.TargetEffects.Effects {
				if old.Skill != e.Skill || old.Level != e.Level {
					kept = append(kept, old)
				}
			}
			if proto.Op(p) == proto.TargetEffectAdd {
				kept = append(kept, e)
			}
			s.TargetEffects.Effects = kept
			s.TargetEffectsSerial++
		}
```

</details>

## Opcode 030d

**`0x030D` — TargetEffectRemove**

The client removes the indicated effect from its selected actor. It uses the same kind, actor ID, skill ID and level layout as [0x030C](protocol-targets.md#opcode-030c).

Declarations: [proto.TargetEffectRemove](../../internal/proto/target_effects.go#L9).

Source notes: Native target-effect readers: 0x5667a0, rendered by 0x50b6a0.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L841)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeTargetEffectChange — internal/proto/target_effects.go</summary>

[Source definition](../../internal/proto/target_effects.go#L49)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeTargetEffectChange(p []byte) (v TargetEffectSnapshot, e TargetEffect, err error) {
	if len(p) != 10 {
		return v, e, fmt.Errorf("invalid target effect change")
	}
	r := NewReader(p)
	v.Kind, v.ID = r.U8(), r.U32()
	e.Skill, e.Level = r.U16(), r.U8()
	if v.Kind != 1 && v.Kind != 2 {
		return v, e, fmt.Errorf("invalid target effect kind")
	}
	return v, e, r.Err()
}
```

```go
type TargetEffect struct {
	Skill        uint16
	Level        uint8
	Remaining    uint32
	HasRemaining bool
}
```

```go
type TargetEffectSnapshot struct {
	Kind    uint8
	ID      uint32
	Effects []TargetEffect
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

<details><summary>Apply — internal/game/state.go:841</summary>

[Source branch](../../internal/game/state.go#L841)

```go
case proto.TargetEffectAdd, proto.TargetEffectRemove:
		snapshot, e, err := proto.DecodeTargetEffectChange(p)
		if err != nil {
			return fail(err)
		}
		if snapshot.ID == s.TargetEffects.ID && snapshot.Kind == s.TargetEffects.Kind {
			kept := s.TargetEffects.Effects[:0]
			for _, old := range s.TargetEffects.Effects {
				if old.Skill != e.Skill || old.Level != e.Level {
					kept = append(kept, old)
				}
			}
			if proto.Op(p) == proto.TargetEffectAdd {
				kept = append(kept, e)
			}
			s.TargetEffects.Effects = kept
			s.TargetEffectsSerial++
		}
```

</details>

## Opcode 0401

**`0x0401` — MapAddItem**

Adds a ground item to the receiving client's map view.

Declarations: [packet.MapAddItem](../../server/internal/packet/packet.go#L108), [proto.MapAddItem](../../internal/proto/opcodes.go#L90).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMapAddItem (server/internal/world/mapitems.go)](../../server/internal/world/mapitems.go#L129)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1043), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L10)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMapAddItem — server/internal/world/mapitems.go</summary>

[Source definition](../../server/internal/world/mapitems.go#L129)

**Field operations in source order** — `w.U32(m.ID)` → `w.U8(1)` → `w.Bytes([]byte{moneyItemType, 0})` → `w.Count(1)` → `w.Bytes([]byte{m.Item.Type, m.Item.TypeID})` → `w.Count(m.Item.Count)` → `w.F32(m.PosX)` → `w.F32(m.PosY)` → `w.F32(m.PosZ)`.

```go
func buildMapAddItem(m *MapItem) []byte {
	w := packet.New(packet.MapAddItem)
	w.U32(m.ID)
	w.U8(1)
	if m.Money > 0 {
		w.Bytes([]byte{moneyItemType, 0})
		w.Count(1)
	} else {
		w.Bytes([]byte{m.Item.Type, m.Item.TypeID})
		w.Count(m.Item.Count)
	}
	w.F32(m.PosX)
	w.F32(m.PosY)
	w.F32(m.PosZ) // the client reads no owner (0x0058f320)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeGroundItem — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L84)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodeGroundItem(p []byte) (m GroundItem, err error) {
	r := NewReader(p)
	m.ID = r.U32()
	m.Unk, m.Type, m.TypeID, m.Count = r.U8(), r.U8(), r.U8(), r.Count()
	m.X, m.Y, m.Z = r.F32(), r.F32(), r.F32()
	return m, r.Err()
}
```

```go
type GroundItem struct {
	ID                uint32
	Unk, Type, TypeID uint8
	Count             uint16
	X, Y, Z           float32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1043</summary>

[Source branch](../../internal/game/state.go#L1043)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:10</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L10)

```go
case proto.MapAddItem:
		it, err := proto.DecodeGroundItem(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.GroundItems[it.ID] = it
```

</details>

## Opcode 0402

**`0x0402` — MapRemoveItem**

Removes a ground item from the receiving client's map view.

Declarations: [packet.MapRemoveItem](../../server/internal/packet/packet.go#L109), [proto.MapRemoveItem](../../internal/proto/opcodes.go#L91).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMapRemoveItem (server/internal/world/mapitems.go)](../../server/internal/world/mapitems.go#L146)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1043), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L16)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMapRemoveItem — server/internal/world/mapitems.go</summary>

[Source definition](../../server/internal/world/mapitems.go#L146)

**Field operations in source order** — `w.U32(id)`.

```go
func buildMapRemoveItem(id uint32) []byte {
	w := packet.New(packet.MapRemoveItem)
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

<details><summary>Apply — internal/game/state.go:1043</summary>

[Source branch](../../internal/game/state.go#L1043)

```go
case proto.MapAddItem, proto.MapRemoveItem, proto.CharacterItems, proto.ItemBagToBag, proto.WarehouseItemList, proto.AddItem, proto.RemoveItem, proto.SetMoney:
		return s.applyInventoryPacket(p, ev)
```

</details>

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:16</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L16)

```go
case proto.MapRemoveItem:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return ev.packetError(err)
		}
		delete(s.GroundItems, id)
```

</details>

## Opcode 0404

**`0x0404` — WorldDay**

Sends the world day during initial character state. The current serializer emits a four-byte value.

Declarations: [packet.WorldDay](../../server/internal/packet/packet.go#L100), [proto.WorldDay](../../internal/proto/opcodes.go#L82).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildWorldDay (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L69)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildWorldDay — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L69)

**Field operations in source order** — `w.U32(worldDay())`.

```go
func buildWorldDay() []byte {
	w := packet.New(packet.WorldDay)
	w.U32(worldDay()) // CWorld::GetWorldDay
	return w.MustFinish()
}
```

</details>

## Opcode 0406

**`0x0406` — CharacterReviveInit**

Announces that the corpse of the character identified by a uint32 is leaving the map view during revival or relocation.

Declarations: [packet.CharacterReviveInit](../../server/internal/packet/packet.go#L110), [proto.CharacterReviveInit](../../internal/proto/opcodes.go#L92).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildCharacterReviveInit (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1565)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCharacterReviveInit — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1565)

**Field operations in source order** — `w.U32(characterID)`.

```go
func buildCharacterReviveInit(characterID uint32) []byte {
	w := packet.New(packet.CharacterReviveInit)
	w.U32(characterID)
	return w.MustFinish()
}
```

</details>
