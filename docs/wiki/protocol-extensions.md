# Protocol: GX protocol extensions

> Generated from Go source by `tools/generate_server_reference.py`; do not edit by hand.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x7F01`](#opcode-7f01) | GXGMState |
| [`0x7F02`](#opcode-7f02) | GXVisibility |
| [`0x7F03`](#opcode-7f03) | GXForgeQuote |
| [`0x7F04`](#opcode-7f04) | GXQuestNPCs |
| [`0x7F05`](#opcode-7f05) | GXMobEnter |
| [`0x7F06`](#opcode-7f06) | GXMobMove |
| [`0x7F07`](#opcode-7f07) | GXPhysicsClock |
| [`0x7F08`](#opcode-7f08) | GXPlayerCorrection |
| [`0x7F09`](#opcode-7f09) | GXGMMapTeleport |
| [`0x7F0A`](#opcode-7f0a) | GXOJLimits |
| [`0x7F0B`](#opcode-7f0b) | GXChestCloakFits |
| [`0x7F0C`](#opcode-7f0c) | GXFallDamage |
| [`0x7F0D`](#opcode-7f0d) | GXLadder |
| [`0x7F0E`](#opcode-7f0e) | GXSkillFailure |
| [`0x7F0F`](#opcode-7f0f) | GXTargetEffectsQuery |
| [`0x7F10`](#opcode-7f10) | GXVehicleState |
| [`0x7F11`](#opcode-7f11) | GXSkillDash |
| [`0x7F12`](#opcode-7f12) | GXEnchantRules, Opcode |
| [`0x7F13`](#opcode-7f13) | GXTeleportStone |
| [`0x7F14`](#opcode-7f14) | GXSummonRune |
| [`0x7F15`](#opcode-7f15) | GXPartyInviteName |
| [`0x7F16`](#opcode-7f16) | GXSkillCooldown |
| [`0x7F17`](#opcode-7f17) | GXField |
| [`0x7F18`](#opcode-7f18) | GXTransform |
| [`0x7F19`](#opcode-7f19) | GXTargetHealth |
| [`0x7F1A`](#opcode-7f1a) | GXKillNotice |
| [`0x7F1B`](#opcode-7f1b) | GXBlessingSnapshot |
| [`0x7F1C`](#opcode-7f1c) | GXWeather |
| [`0x7F1D`](#opcode-7f1d) | GXServerNotice |
| [`0x7F1E`](#opcode-7f1e) | GXItemCooldownReset |
| [`0x7F1F`](#opcode-7f1f) | GXAuction |
| [`0x7F20`](#opcode-7f20) | GXLootNotice |
| [`0x7F21`](#opcode-7f21) | GXFormAppearance |
| [`0x7F22`](#opcode-7f22) | GXEvolutionBar |
| [`0x7F23`](#opcode-7f23) | GXEvolutionCast |
| [`0x7F24`](#opcode-7f24) | GXFirecracker |
| [`0x7F25`](#opcode-7f25) | GXPlayerFeedback |
| [`0x7F26`](#opcode-7f26) | GXOxygen |
| [`0x7F27`](#opcode-7f27) | GXDrowningDamage |
| [`0x7F28`](#opcode-7f28) | GXPartyAssist |
| [`0x7F29`](#opcode-7f29) | GXGMModes |
| [`0x7F2A`](#opcode-7f2a) | GXDrowningDeath |
| [`0x7F2B`](#opcode-7f2b) | GXEquipRefusal |
| [`0x7F2C`](#opcode-7f2c) | GXQuestMobs |
| [`0x7F2D`](#opcode-7f2d) | GXGuildHouseServices |
| [`0x7F2E`](#opcode-7f2e) | GXAPCardCredit |
| [`0x7F2F`](#opcode-7f2f) | GXGiftClaimRefusal |

## Opcode 7f01

**`0x7F01` — GXGMState**

Sends the GM state used by the GX client.

Declarations: [proto.GXGMState](../../internal/proto/gm.go#L11).

Source notes: GXGMState is a GX-only server response: self ID:u32, GM:u8, turbo:u8, message byte length:u16, UTF-8 message. Map teleport requests use GXGMMapTeleport; other requests use chat commands.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [gmReply (server/internal/world/gm.go)](../../server/internal/world/gm.go#L22)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1297)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>gmReply — server/internal/world/gm.go</summary>

[Source definition](../../server/internal/world/gm.go#L22)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U8(role)` → `w.U8(turbo)` → `w.U16(uint16(len(message)))` → `w.Bytes([]byte(message))`.

```go
func (s *Session) gmReply(message string) {
	if s.char == nil {
		return
	}
	w := packet.New(gxGMState)
	w.U32(s.char.ID)
	role, turbo := uint8(0), uint8(0)
	if s.isAdmin {
		role = 1
		if s.turboActive() {
			turbo = 1
		}
	}
	w.U8(role)
	w.U8(turbo)
	w.U16(uint16(len(message)))
	w.Bytes([]byte(message))
	s.send(w.MustFinish(), "GX GM state")
}
```

</details>

<details><summary>DecodeGMState — internal/proto/gm.go</summary>

[Source definition](../../internal/proto/gm.go#L22)

**Field operations in source order** — `binary.LittleEndian.Uint16(p[8:10])` → `binary.LittleEndian.Uint32(p[2:6])`.

```go
func DecodeGMState(p []byte) (GMState, error) {
	if len(p) < 10 {
		return GMState{}, fmt.Errorf("short GX GM state")
	}
	n := int(binary.LittleEndian.Uint16(p[8:10]))
	if len(p) != 10+n || p[6] > 1 || p[7] > 1 || (p[6] == 0 && p[7] != 0) || !utf8.Valid(p[10:]) {
		return GMState{}, fmt.Errorf("invalid GX GM state")
	}
	return GMState{ID: binary.LittleEndian.Uint32(p[2:6]), GM: p[6] == 1, Turbo: p[7] == 1, Message: string(p[10:])}, nil
}
```

```go
type GMState struct {
	ID        uint32
	GM, Turbo bool
	Message   string
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1297</summary>

[Source branch](../../internal/game/state.go#L1297)

```go
case proto.GXGMState:
		g, err := proto.DecodeGMState(p)
		if err != nil {
			return fail(err)
		}
		if g.ID == s.SelfID {
			s.Self.IsGM, s.GMTurbo = g.GM, g.GM && g.Turbo
			if !g.GM {
				s.GMConcealed, s.GMImmune = false, false
			}
			if g.Message != "" {
				s.addChat(ChatLine{Op: proto.ChatError, Text: g.Message, Style: 4})
			}
		}
```

</details>

## Opcode 7f02

**`0x7F02` — GXVisibility**

Toggles the visibility of an entity when GX visibility rules change.

Declarations: [proto.GXVisibility](../../internal/proto/gm.go#L14).

Source notes: GXVisibility: character ID:u32, concealed:u8. Sent only to authorized viewers.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [visibilityPacket (server/internal/world/visibility.go)](../../server/internal/world/visibility.go#L27)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1279)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>visibilityPacket — server/internal/world/visibility.go</summary>

[Source definition](../../server/internal/world/visibility.go#L27)

**Field operations in source order** — `w.U32(p.CharacterID)` → `w.U8(hidden)`.

```go
func (p *ConnectedPlayer) visibilityPacket() []byte {
	w := packet.New(gxVisibility)
	w.U32(p.CharacterID)
	hidden := uint8(0)
	if p.hidden.Load() {
		hidden = 1
	}
	w.U8(hidden)
	return w.MustFinish()
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1279</summary>

[Source branch](../../internal/game/state.go#L1279)

```go
case proto.GXVisibility:
		if len(p) != 7 || p[6] > 1 {
			return fail(fmt.Errorf("invalid GX visibility"))
		}
		id := binary.LittleEndian.Uint32(p[2:6])
		if id == s.SelfID {
			s.Self.Concealed = p[6] != 0
		} else if e := s.Entities[id]; e != nil {
			e.Concealed = p[6] != 0
		}
```

</details>

## Opcode 7f03

**`0x7F03` — GXForgeQuote**

Requests a quote for a specific blacksmith operation and its inventory inputs. The response supplies operation-specific costs and chances for the forge UI. Actual operations use their own packets and server validation.

Declarations: [packet.GXForgeQuote](../../server/internal/packet/packet.go#L341), [proto.GXForgeQuote](../../internal/proto/forge_quote.go#L6).

Source notes: GXForgeQuote is a read-only preview; execution still validates live inventory.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L299)

**S→C serializers:** [handleForgeQuote (server/internal/world/forge_quote.go)](../../server/internal/world/forge_quote.go#L107)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L66)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleForgeQuote — server/internal/world/forge_quote.go</summary>

[Source definition](../../server/internal/world/forge_quote.go#L107)

**Field operations in source order** — `w.U32(out.Serial)` → `w.U8(out.Kind)` → `w.Bool(out.Valid)` → `w.U32(out.Rate)` → `w.U32(out.Gold)` → `w.U8(out.Lapis)` → `w.U32(out.Material)`.

```go
func (s *Session) handleForgeQuote(p []byte) {
	q, err := proto.DecodeForgeQuoteRequest(p)
	if err != nil {
		return
	}
	out := s.forgeQuote(q)
	w := packet.New(packet.GXForgeQuote)
	w.U32(out.Serial)
	w.U8(out.Kind)
	w.Bool(out.Valid)
	w.U32(out.Rate)
	w.U32(out.Gold)
	w.U8(out.Lapis)
	w.U32(out.Material)
	s.send(w.MustFinish(), "GX forge quote")
}
```

</details>

<details><summary>ForgeQuotePacket — internal/proto/forge_quote.go</summary>

[Source definition](../../internal/proto/forge_quote.go#L28)

**Field operations in source order** — `w.U32(q.Serial)` → `w.U8(q.Kind)` → `w.Raw(k[:])` → `w.U8(q.Count)`.

```go
func ForgeQuotePacket(q ForgeQuoteRequest) []byte {
	w := NewWriter(GXForgeQuote)
	w.U32(q.Serial)
	w.U8(q.Kind)
	for _, k := range [][2]uint8{q.Item, q.Lapis, q.Material, q.Hammer} {
		w.Raw(k[:])
	}
	w.U8(q.Count)
	return w.Bytes()
}
```

```go
type ForgeQuoteRequest struct {
	Serial                        uint32
	Kind                          uint8
	Item, Lapis, Material, Hammer [2]uint8
	Count                         uint8
}
```

</details>

<details><summary>DecodeForgeQuoteRequest — internal/proto/forge_quote.go</summary>

[Source definition](../../internal/proto/forge_quote.go#L38)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()`.

```go
func DecodeForgeQuoteRequest(p []byte) (q ForgeQuoteRequest, err error) {
	r := NewReader(p)
	q.Serial = r.U32()
	q.Kind = r.U8()
	for _, k := range []*[2]uint8{&q.Item, &q.Lapis, &q.Material, &q.Hammer} {
		k[0], k[1] = r.U8(), r.U8()
	}
	q.Count = r.U8()
	if r.Err() != nil || r.Remaining() != 0 || q.Kind > ForgeQuoteExtract {
		return q, fmt.Errorf("invalid forge quote request")
	}
	return q, nil
}
```

</details>

<details><summary>DecodeForgeQuote — internal/proto/forge_quote.go</summary>

[Source definition](../../internal/proto/forge_quote.go#L51)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.Bool()` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U32()`.

```go
func DecodeForgeQuote(p []byte) (q ForgeQuote, err error) {
	r := NewReader(p)
	q.Serial = r.U32()
	q.Kind = r.U8()
	q.Valid = r.Bool()
	q.Rate = r.U32()
	q.Gold = r.U32()
	q.Lapis = r.U8()
	q.Material = r.U32()
	if r.Err() != nil || r.Remaining() != 0 || q.Kind > ForgeQuoteExtract || q.Rate > 1000000 {
		return q, fmt.Errorf("invalid forge quote")
	}
	return q, nil
}
```

```go
type ForgeQuote struct {
	Serial     uint32
	Kind       uint8
	Valid      bool
	Rate, Gold uint32 // rate in successes per million
	Lapis      uint8
	Material   uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:299</summary>

[Source branch](../../server/internal/world/dispatch.go#L299)

```go
case packet.GXForgeQuote:
		s.handleForgeQuote(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:66</summary>

[Source branch](../../internal/app/world_packets.go#L66)

```go
if proto.Op(p) == proto.GXForgeQuote {
		a.confirmedForgeQuote(p)
		return
	}
```

</details>

## Opcode 7f04

**`0x7F04` — GXQuestNPCs**

Sends quest-related NPC markers for the GX map and quest UI.

Declarations: [proto.GXQuestNPCs](../../internal/proto/quest_map.go#L9).

Source notes: GXQuestNPCs supplies map metadata, not visible/interactive world entities.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [questNPCFrames (server/internal/world/quest_map.go)](../../server/internal/world/quest_map.go#L51)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L291)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>questNPCFrames — server/internal/world/quest_map.go</summary>

[Source definition](../../server/internal/world/quest_map.go#L51)

**Field operations in source order** — `w.U16(mapID)` → `w.U8(flags)` → `w.U16(uint16(end - start))` → `w.U8(n.Type)` → `w.U16(n.TypeID)` → `w.F32(n.X)` → `w.F32(n.Z)`.

```go
func questNPCFrames(mapID uint16, rows []proto.QuestNPC) [][]byte {
	// length/opcode 4 + map/flags/count 5 + 11 bytes per NPC.
	const batch = proto.QuestNPCChunkLimit
	var frames [][]byte
	for start := 0; ; {
		end := min(start+batch, len(rows))
		flags := uint8(0)
		if start == 0 {
			flags |= proto.QuestNPCBegin
		}
		if end == len(rows) {
			flags |= proto.QuestNPCEnd
		}
		w := packet.New(packet.Opcode(proto.GXQuestNPCs))
		w.U16(mapID)
		w.U8(flags)
		w.U16(uint16(end - start))
		for _, n := range rows[start:end] {
			w.U8(n.Type)
			w.U16(n.TypeID)
			w.F32(n.X)
			w.F32(n.Z)
		}
		frames = append(frames, w.MustFinish())
		if end == len(rows) {
			return frames
		}
		start = end
	}
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:291</summary>

[Source branch](../../internal/game/state.go#L291)

```go
case proto.GXQuestNPCs:
		if err := s.applyQuestNPCs(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 7f05

**`0x7F05` — GXMobEnter**

Introduces a monster through GX's extended spawn format.

Declarations: [proto.GXMobEnter](../../internal/proto/world.go#L266).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobEnter (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1400)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L126), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L155), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L35)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobEnter — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1400)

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

[Source definition](../../internal/proto/world.go#L281)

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

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:126</summary>

[Source branch](../../internal/game/state_entities_packets.go#L126)

```go
case proto.MobEnter, proto.GXMobEnter:
		m, err := proto.DecodeMobEnter(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.Entities[m.ID] = &Entity{Kind: KindMob, ID: m.ID, TypeID: m.MobID, X: m.X, Y: m.Y, Z: m.Z, MobHeightKnown: m.HeightKnown, MobCountry: m.Country, MobCountryKnown: m.CountryKnown}
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:155</summary>

[Source branch](../../internal/app/combat_animation.go#L155)

```go
case proto.MobEnter, proto.GXMobEnter:
		a.trackMob(a.state.Entities[proto.NewReader(p).U32()])
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:35</summary>

[Source branch](../../internal/app/skill_effects.go#L35)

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

## Opcode 7f06

**`0x7F06` — GXMobMove**

Updates monster movement through GX's extended format.

Declarations: [proto.GXMobMove](../../internal/proto/world.go#L267).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildMobMove (server/internal/world/entities.go)](../../server/internal/world/entities.go#L1422)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1311), [applyEntitiesPacket (internal/game/state_entities_packets.go)](../../internal/game/state_entities_packets.go#L132), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L157)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMobMove — server/internal/world/entities.go</summary>

[Source definition](../../server/internal/world/entities.go#L1422)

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

[Source definition](../../internal/proto/world.go#L313)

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

<details><summary>Apply — internal/game/state.go:1311</summary>

[Source branch](../../internal/game/state.go#L1311)

```go
case proto.CharacterEnteredMap, proto.UserLeave, proto.MobLeave, proto.MapNpcLeave, proto.ChangeAppearance, proto.CharacterEquipment, proto.CharacterShape, proto.CharacterMove, proto.MobEnter, proto.GXMobEnter, proto.MobMove, proto.GXMobMove, proto.MapNpcEnter, proto.MapNpcMove, proto.MapNpcAttackPlayer, proto.MapNpcAttackMob:
		return s.applyEntitiesPacket(p, ev)
```

</details>

<details><summary>applyEntitiesPacket — internal/game/state_entities_packets.go:132</summary>

[Source branch](../../internal/game/state_entities_packets.go#L132)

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

<details><summary>confirmedAnimation — internal/app/combat_animation.go:157</summary>

[Source branch](../../internal/app/combat_animation.go#L157)

```go
case proto.MobMove, proto.GXMobMove, proto.MobSpeed, proto.TargetMobGetState:
		if mob := a.trackMob(a.state.Entities[proto.NewReader(p).U32()]); mob != nil {
			a.updateMobPosition(mob)
		}
```

</details>

## Opcode 7f07

**`0x7F07` — GXPhysicsClock**

Synchronizes the GX physics clock used for prediction.

Declarations: [proto.GXPhysicsClock](../../internal/proto/world.go#L264).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendPhysicsClock (server/internal/world/player_movement.go)](../../server/internal/world/player_movement.go#L341)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1269), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L244)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendPhysicsClock — server/internal/world/player_movement.go</summary>

[Source definition](../../server/internal/world/player_movement.go#L341)

**Field operations in source order** — `w.U16(realMap(s.char.MapID))` → `w.U64(math.Float64bits(mapgeometry.PhysicsSeconds()))`.

```go
func (s *Session) sendPhysicsClock() {
	if s.char == nil {
		return
	}
	w := packet.New(packet.Opcode(proto.GXPhysicsClock))
	w.U16(realMap(s.char.MapID))
	w.U64(math.Float64bits(mapgeometry.PhysicsSeconds()))
	s.send(w.MustFinish(), "GX physics clock")
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1269</summary>

[Source branch](../../internal/game/state.go#L1269)

```go
case proto.GXPhysicsClock:
		if len(p) != 12 {
			return fail(fmt.Errorf("invalid physics clock"))
		}
		clock := math.Float64frombits(binary.LittleEndian.Uint64(p[4:12]))
		if math.IsNaN(clock) || math.IsInf(clock, 0) || clock < 0 {
			return fail(fmt.Errorf("invalid physics time"))
		}
		s.PhysicsMapID = binary.LittleEndian.Uint16(p[2:4])
		s.PhysicsTime = clock
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:244</summary>

[Source branch](../../internal/app/world_motion.go#L244)

```go
if proto.Op(p) == proto.GXPhysicsClock {
		a.physicsClockAt = time.Now()
		if a.wv != nil && a.wv.world != nil && a.state.PhysicsMapID == a.wv.mapID {
			a.wv.world.SyncPhysicsClock(a.state.PhysicsTime)
		}
		return
	}
```

</details>

## Opcode 7f08

**`0x7F08` — GXPlayerCorrection**

Corrects the local player's predicted position or movement state using server data.

Declarations: [proto.GXPlayerCorrection](../../internal/proto/player_physics.go#L8).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [correctMovement (server/internal/world/player_movement.go)](../../server/internal/world/player_movement.go#L143)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1259), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L270)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>correctMovement — server/internal/world/player_movement.go</summary>

[Source definition](../../server/internal/world/player_movement.go#L143)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.F32(s.char.PosX)` → `w.F32(s.char.PosY)` → `w.F32(s.char.PosZ)` → `w.U8(m.motion)` → `w.U16(m.direction)` → `w.Bool(m.jumping)` → `w.F32(-2.98)` → `w.F32(-2.98)` → `w.F32(0)`.

```go
func (s *Session) correctMovement(reason string) {
	m := &s.movement
	if s.log != nil {
		s.log.Debugf("movement correction map=%d reason=%s", s.char.MapID, reason)
	}
	w := packet.New(packet.Opcode(proto.GXPlayerCorrection))
	w.U32(s.char.ID)
	w.F32(s.char.PosX)
	w.F32(s.char.PosY)
	w.F32(s.char.PosZ)
	w.U8(m.motion)
	w.U16(m.direction)
	w.Bool(m.jumping)
	w.F32(-2.98)
	w.F32(-2.98)
	w.F32(0)
	s.send(w.MustFinish(), "movement correction: "+reason)
}
```

</details>

<details><summary>DecodePlayerCorrection — internal/proto/player_physics.go</summary>

[Source definition](../../internal/proto/player_physics.go#L20)

**Field operations in source order** — `r.U32()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U8()` → `r.U16()` → `r.Bool()` → `r.F32()` → `r.F32()` → `r.F32()`.

```go
func DecodePlayerCorrection(p []byte) (c PlayerCorrection, err error) {
	if len(p) != 34 || p[21] > 1 {
		return c, fmt.Errorf("invalid player physics correction")
	}
	r := NewReader(p)
	c.ID = r.U32()
	c.X, c.Y, c.Z = r.F32(), r.F32(), r.F32()
	c.Motion, c.Direction, c.Jumping = r.U8(), r.U16(), r.Bool()
	c.JumpFall, c.Fall = r.F32(), r.F32()
	c.SlopeFrames = r.F32()
	if c.SlopeFrames < 0 {
		return PlayerCorrection{}, fmt.Errorf("negative slope pressure")
	}
	for _, v := range []float32{c.X, c.Y, c.Z, c.JumpFall, c.Fall, c.SlopeFrames} {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return PlayerCorrection{}, fmt.Errorf("non-finite physics correction")
		}
	}
	return c, r.Err()
}
```

```go
type PlayerCorrection struct {
	ID             uint32
	X, Y, Z        float32
	Motion         uint8
	Direction      uint16
	Jumping        bool
	JumpFall, Fall float32
	SlopeFrames    float32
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

<details><summary>Apply — internal/game/state.go:1259</summary>

[Source branch](../../internal/game/state.go#L1259)

```go
case proto.GXPlayerCorrection:
		correction, err := proto.DecodePlayerCorrection(p)
		if err != nil {
			return fail(err)
		}
		if correction.ID == s.SelfID {
			s.Self.X, s.Self.Y, s.Self.Z = correction.X, correction.Y, correction.Z
			s.Self.Motion, s.Self.Dir = correction.Motion, correction.Direction
			s.LastPlayerCorrection = correction
		}
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:270</summary>

[Source branch](../../internal/app/world_motion.go#L270)

```go
case proto.GXPlayerCorrection:
		if proto.NewReader(p).U32() != a.state.SelfID {
			return
		}
		_, dashing := v.dashes[a.state.SelfID]
		if dashing && v.self != nil && v.self.PlayingAction(101) {
			v.self.ReleaseAction()
		}
		delete(v.dashes, a.state.SelfID)
		correction := a.state.LastPlayerCorrection
		if correction.ID != a.state.SelfID {
			return
		}
		smooth := v.moving && !v.jumping && !correction.Jumping && !dashing && !v.ladder.Active && !v.evading &&
			!a.state.Self.Dead && !a.state.Self.Sitting && a.clock >= v.attackMoveUntil &&
			(correction.Motion&0x3f != 0 || v.walking)
		v.reconcilePosition(render.V3{correction.X, correction.Y, correction.Z}, smooth)
		v.jumping, v.jumpFall, v.groundFall = correction.Jumping, correction.JumpFall, correction.Fall
		v.slope.Frames = correction.SlopeFrames
		v.motion = correction.Motion
		v.waterFallSpeed = 0
		v.sendT = .1
```

</details>

## Opcode 7f09

**`0x7F09` — GXGMMapTeleport**

Requests a GX GM map teleport under server authorization.

Declarations: [proto.GXGMMapTeleport](../../internal/proto/gm_map.go#L10).

Source notes: GXGMMapTeleport requests an exact map-image coordinate. The server owns Y.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L297)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>GMMapTeleportPacket — internal/proto/gm_map.go</summary>

[Source definition](../../internal/proto/gm_map.go#L12)

**Field operations in source order** — `w.U16(mapID)` → `w.F32(u)` → `w.F32(v)`.

```go
func GMMapTeleportPacket(mapID uint16, u, v float32) []byte {
	w := NewWriter(GXGMMapTeleport)
	w.U16(mapID)
	w.F32(u)
	w.F32(v)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeGMMapTeleport — internal/proto/gm_map.go</summary>

[Source definition](../../internal/proto/gm_map.go#L20)

**Field operations in source order** — `binary.LittleEndian.Uint16(p[2:4])` → `binary.LittleEndian.Uint32(p[4:8])` → `binary.LittleEndian.Uint32(p[8:12])`.

```go
func DecodeGMMapTeleport(p []byte) (mapID uint16, u, v float32, err error) {
	if len(p) != 12 || Op(p) != GXGMMapTeleport {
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
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:297</summary>

[Source branch](../../server/internal/world/dispatch.go#L297)

```go
case 0x7F09:
		s.handleGMMapTeleport(p)
```

</details>

## Opcode 7f0a

**`0x7F0A` — GXOJLimits**

Sends orange-stat limits used by the client item UI.

Declarations: [proto.GXOJLimits](../../internal/proto/oj_limits.go#L9).

Source notes: GXOJLimits publishes static equipment recreation limits from the server DB.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendOJLimits (server/internal/world/oj_limits.go)](../../server/internal/world/oj_limits.go#L32)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L276)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendOJLimits — server/internal/world/oj_limits.go</summary>

[Source definition](../../server/internal/world/oj_limits.go#L32)

**Field operations in source order** — `w.Bytes(payload[2:])`.

```go
func (s *Session) sendOJLimits() {
	limits := equipmentOJLimits(db.MustDefs())
	for len(limits) > 0 {
		n := min(len(limits), 256)
		payload := proto.OJLimitsPacket(limits[:n])
		w := packet.New(packet.Opcode(proto.GXOJLimits))
		w.Bytes(payload[2:])
		s.send(w.MustFinish(), "GX equipment OJ limits")
		limits = limits[n:]
	}
}
```

</details>

<details><summary>OJLimitsPacket — internal/proto/oj_limits.go</summary>

[Source definition](../../internal/proto/oj_limits.go#L13)

**Field operations in source order** — `w.U16(uint16(len(limits)))` → `w.U8(v.Type)` → `w.U8(v.TypeID)` → `w.U8(v.Stats)` → `w.U8(v.Value)`.

```go
func OJLimitsPacket(limits []OJLimit) []byte {
	w := NewWriter(GXOJLimits)
	w.U16(uint16(len(limits)))
	for _, v := range limits {
		w.U8(v.Type)
		w.U8(v.TypeID)
		w.U8(v.Stats)
		w.U8(v.Value)
	}
	return w.Bytes()
}
```

```go
type OJLimit struct{ Type, TypeID, Stats, Value uint8 }
```

</details>

<details><summary>DecodeOJLimits — internal/proto/oj_limits.go</summary>

[Source definition](../../internal/proto/oj_limits.go#L24)

**Field operations in source order** — `binary.LittleEndian.Uint16(p[2:4])`.

```go
func DecodeOJLimits(p []byte) ([]OJLimit, error) {
	if len(p) < 4 || Op(p) != GXOJLimits || len(p) != 4+4*int(binary.LittleEndian.Uint16(p[2:4])) {
		return nil, fmt.Errorf("invalid OJ limits")
	}
	out := make([]OJLimit, 0, (len(p)-4)/4)
	for i := 4; i < len(p); i += 4 {
		v := OJLimit{p[i], p[i+1], p[i+2], p[i+3]}
		if v.Type == 0 || v.TypeID == 0 || v.Stats > 9 || v.Value > 99 || (v.Stats == 0) != (v.Value == 0) {
			return nil, fmt.Errorf("invalid OJ limit")
		}
		out = append(out, v)
	}
	return out, nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:276</summary>

[Source branch](../../internal/game/state.go#L276)

```go
case proto.GXOJLimits:
		limits, err := proto.DecodeOJLimits(p)
		if err != nil {
			return fail(err)
		}
		if s.OJLimits == nil {
			s.OJLimits = make(map[[2]uint8]proto.OJLimit)
		}
		for _, limit := range limits {
			s.OJLimits[[2]uint8{limit.Type, limit.TypeID}] = limit
		}
```

</details>

## Opcode 7f0b

**`0x7F0B` — GXChestCloakFits**

Sends cloak and chest compatibility data for the GX forge UI.

Declarations: [proto.GXChestCloakFits](../../internal/proto/cloak_fits.go#L10).

Source notes: GXChestCloakFits supplies the native chest-dependent cloak fit. It is an additive cosmetic catalog; existing packet layouts and game rules are unchanged.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendChestCloakFits (server/internal/world/cloak_fits.go)](../../server/internal/world/cloak_fits.go#L28)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L259)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendChestCloakFits — server/internal/world/cloak_fits.go</summary>

[Source definition](../../server/internal/world/cloak_fits.go#L28)

**Field operations in source order** — `w.Bytes(payload[2:])`.

```go
func (s *Session) sendChestCloakFits() {
	rows := chestCloakFits(db.MustDefs())
	for len(rows) > 0 {
		n := min(len(rows), 256)
		payload := proto.ChestCloakFitsPacket(rows[:n])
		w := packet.New(packet.Opcode(proto.GXChestCloakFits))
		w.Bytes(payload[2:])
		s.send(w.MustFinish(), "GX chest cloak fits")
		rows = rows[n:]
	}
}
```

</details>

<details><summary>ChestCloakFitsPacket — internal/proto/cloak_fits.go</summary>

[Source definition](../../internal/proto/cloak_fits.go#L14)

**Field operations in source order** — `w.U16(uint16(len(rows)))` → `w.U8(v.Type)` → `w.U8(v.TypeID)` → `w.U8(v.Fit)`.

```go
func ChestCloakFitsPacket(rows []ChestCloakFit) []byte {
	w := NewWriter(GXChestCloakFits)
	w.U16(uint16(len(rows)))
	for _, v := range rows {
		w.U8(v.Type)
		w.U8(v.TypeID)
		w.U8(v.Fit)
	}
	return w.Bytes()
}
```

```go
type ChestCloakFit struct{ Type, TypeID, Fit uint8 }
```

</details>

<details><summary>DecodeChestCloakFits — internal/proto/cloak_fits.go</summary>

[Source definition](../../internal/proto/cloak_fits.go#L24)

**Field operations in source order** — `binary.LittleEndian.Uint16(p[2:4])`.

```go
func DecodeChestCloakFits(p []byte) ([]ChestCloakFit, error) {
	if len(p) < 4 || Op(p) != GXChestCloakFits || len(p) != 4+3*int(binary.LittleEndian.Uint16(p[2:4])) {
		return nil, fmt.Errorf("invalid chest cloak fits")
	}
	rows := make([]ChestCloakFit, 0, (len(p)-4)/3)
	for i := 4; i < len(p); i += 3 {
		v := ChestCloakFit{p[i], p[i+1], p[i+2]}
		if v.Type == 0 || v.TypeID == 0 || v.Fit > 7 {
			return nil, fmt.Errorf("invalid chest cloak fit")
		}
		rows = append(rows, v)
	}
	return rows, nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:259</summary>

[Source branch](../../internal/game/state.go#L259)

```go
case proto.GXChestCloakFits:
		rows, err := proto.DecodeChestCloakFits(p)
		if err != nil {
			return fail(err)
		}
		if s.ChestCloakFits == nil {
			s.ChestCloakFits = make(map[[2]uint8]uint8)
		}
		for _, row := range rows {
			s.ChestCloakFits[[2]uint8{row.Type, row.TypeID}] = row.Fit
		}
```

</details>

## Opcode 7f0c

**`0x7F0C` — GXFallDamage**

Reports authoritative fall damage to the player and viewers. The body contains the character ID and applied damage as two little-endian uint32 values.

Declarations: [proto.GXFallDamage](../../internal/proto/fall_damage.go#L7).

Source notes: GXFallDamage is an additive server notification. Health still uses 0x0521. No client-authored fall height or damage report is accepted by the server.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyEnvironmentalDamage (server/internal/world/fall_damage.go)](../../server/internal/world/fall_damage.go#L27)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L930), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L46), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L126)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyEnvironmentalDamage — server/internal/world/fall_damage.go</summary>

[Source definition](../../server/internal/world/fall_damage.go#L27)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U32(damage)` → `notice.U32(s.char.ID)`.

```go
func (s *Session) applyEnvironmentalDamage(amount uint32, opcode proto.Opcode, cause string) {
	// Environmental damage ignores GM immunity: "attack on" never stops drowning.
	if s.char == nil || s.dead {
		return
	}
	damage := min(s.char.CurrentHP, amount)
	if damage == 0 {
		return
	}
	s.cancelTravelCast()
	s.commitMovement()
	s.cancelMove()
	s.breakStealth()
	s.char.CurrentHP = satSub(s.char.CurrentHP, damage)
	s.persist()
	w := packet.New(packet.Opcode(opcode))
	w.U32(s.char.ID)
	w.U32(damage)
	frame := w.MustFinish()
	s.send(frame, "GX "+cause+" damage")
	s.sendToViewers(frame, "GX "+cause+" damage (view)")
	current := s.stats()
	s.send(buildCurrentHitpoints(&current), "current hp after "+cause)
	if current.CurrentHP > 0 {
		s.wake()
		return
	}
	s.damageLedger = nil
	state, death := buildCharacterDeathState(s.char.ID), buildCharacterDeath(s.char.ID, deathTypeMob, 0)
	s.send(state, cause+" death state")
	s.send(death, cause+" death")
	s.sendToViewers(state, cause+" death state (view)")
	s.sendToViewers(death, cause+" death (view)")
	if s.player != nil {
		s.player.SetAlive(false)
		duelLeave(s.player, 3, true)
		guildDuelLeave(s.player, nil, 3)
	}
	s.dead, s.autoAttack, s.cast = true, false, nil
	s.clearBuffsOnDeath()
	// Environmental deaths grant no PvP credit, item or XP loss.
	s.deathLoss = -1
	if opcode == proto.GXDrowningDamage {
		notice := packet.New(packet.Opcode(proto.GXDrowningDeath))
		notice.U32(s.char.ID)
		frame := notice.MustFinish()
		s.send(frame, "GX drowning death")
		s.sendToViewers(frame, "GX drowning death (view)")
	}
}
```

</details>

<details><summary>DecodeFallDamage — internal/proto/fall_damage.go</summary>

[Source definition](../../internal/proto/fall_damage.go#L13)

```go
func DecodeFallDamage(p []byte) (FallDamage, error) {
	return decodeEnvironmentalDamage(p, "fall")
}
```

```go
type FallDamage = EnvironmentalDamage
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:930</summary>

[Source branch](../../internal/game/state.go#L930)

```go
case proto.GXFallDamage:
		result, err := proto.DecodeFallDamage(p)
		if err != nil {
			return fail(err)
		}
		s.LastFallDamage = result
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:46</summary>

[Source branch](../../internal/app/combat_animation.go#L46)

```go
case proto.GXFallDamage:
		r := a.state.LastFallDamage
		a.showCombatNumberAmount(r.Target, r.Amount, false, false, combatDamage)
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:126</summary>

[Source branch](../../internal/app/system_chat.go#L126)

```go
case proto.GXFallDamage:
		r := s.LastFallDamage
		if r.Target == s.SelfID {
			a.combatMessage(1, 5, map[string]string{"v": number(r.Amount)})
		}
```

</details>

## Opcode 7f0d

**`0x7F0D` — GXLadder**

Requests a ladder action and synchronizes ladder state.

Declarations: [proto.GXLadder](../../internal/proto/ladder.go#L7).

Source notes: GXLadder is additive. Requests contain guide index + mode; notifications also identify the actor. Native movement positions and flags retain their layouts.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39)

**S→C serializers:** [buildLadderState (server/internal/world/ladders.go)](../../server/internal/world/ladders.go#L21)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L902), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L258)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildLadderState — server/internal/world/ladders.go</summary>

[Source definition](../../server/internal/world/ladders.go#L21)

**Field operations in source order** — `w.U32(id)` → `w.U16(index)` → `w.U8(mode)`.

```go
func buildLadderState(id uint32, index uint16, mode uint8) []byte {
	w := packet.New(packet.Opcode(proto.GXLadder))
	w.U32(id)
	w.U16(index)
	w.U8(mode)
	return w.MustFinish()
}
```

</details>

<details><summary>LadderPacket — internal/proto/ladder.go</summary>

[Source definition](../../internal/proto/ladder.go#L15)

**Field operations in source order** — `w.U16(index)` → `w.U8(mode)`.

```go
func LadderPacket(index uint16, mode uint8) []byte {
	w := NewWriter(GXLadder)
	w.U16(index)
	w.U8(mode)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeLadderState — internal/proto/ladder.go</summary>

[Source definition](../../internal/proto/ladder.go#L21)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()`.

```go
func DecodeLadderState(p []byte) (v LadderState, err error) {
	if len(p) != 9 {
		return v, fmt.Errorf("ladder state: expected 9 bytes, got %d", len(p))
	}
	r := NewReader(p)
	v.ID = r.U32()
	v.Index = r.U16()
	v.Mode = r.U8()
	if v.Mode > 3 {
		return v, fmt.Errorf("invalid ladder mode")
	}
	return v, r.Err()
}
```

```go
type LadderState struct {
	ID    uint32
	Index uint16
	Mode  uint8
}
```

</details>

<details><summary>handleLadder — server/internal/world/ladders.go</summary>

[Source definition](../../server/internal/world/ladders.go#L62)

```go
func (s *Session) handleLadder(p []byte) {
	if len(p) != 5 || s.char == nil {
		return
	}
	index := int(uint16(p[2]) | uint16(p[3])<<8)
	mode := p[4]
	if mode > mapgeometry.LadderDown {
		return
	}
	now := time.Now()
	if err := s.initPlayerMovement(now); err != nil {
		return
	}
	m := &s.movement
	if mode == mapgeometry.LadderDetach {
		if m.ladder.Active {
			m.ladderExitUntil = now.Add(time.Second)
		}
		m.ladder.Active = false
		m.motion = 0
		m.fallPeak = m.pos[1]
		s.notifyLadder()
		return
	}
	if s.dead || s.mounted || s.player != nil && s.player.IsSitting() || s.movementSpeed() == 0 ||
		!s.nearLadder(index, m.pos[0], m.pos[1], m.pos[2]) {
		m.ladder.Active = false
		s.notifyLadder()
		return
	}
	if !m.ladder.Active || m.ladder.Index != index {
		ladders := mapgeometry.NativeLadders(realMap(s.char.MapID))
		normal := ladders[index].Normal
		m.direction = uint16(int(math.Atan2(-float64(normal[0]), -float64(normal[2])) * 65536 / (2 * math.Pi)))
		m.jumping, m.falling = false, false
		s.cancelMove()
		s.autoAttack = false
	}
	if now.Before(s.attackMoveUntil) {
		mode = mapgeometry.LadderHold
	}
	m.ladder = serverLadder{Active: true, Index: index, Mode: mode}
	m.motion = 0
	if mode == mapgeometry.LadderUp {
		m.motion = 1
	}
	if mode == mapgeometry.LadderDown {
		m.motion = 2
	}
	s.notifyLadder()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case packet.Opcode(proto.GXLadder):
		s.handleLadder(p)
```

</details>

<details><summary>Apply — internal/game/state.go:902</summary>

[Source branch](../../internal/game/state.go#L902)

```go
case proto.GXLadder:
		result, err := proto.DecodeLadderState(p)
		if err != nil {
			return fail(err)
		}
		if result.ID == s.SelfID {
			s.Self.ClimbMode, s.Self.ClimbIndex = result.Mode, result.Index
		} else if e := s.Entities[result.ID]; e != nil {
			e.ClimbMode, e.ClimbIndex = result.Mode, result.Index
		}
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:258</summary>

[Source branch](../../internal/app/world_motion.go#L258)

```go
case proto.GXLadder:
		result, err := proto.DecodeLadderState(p)
		if err == nil && result.ID == a.state.SelfID && result.Mode == mapgeometry.LadderDetach {
			v.ladder.Active = false
			v.ladderFinishing = false
			v.ladderRetryAt = a.clock + .35
		}
```

</details>

## Opcode 7f0e

**`0x7F0E` — GXSkillFailure**

Reports a server-rejected skill use with the GX failure reason.

Declarations: [proto.GXSkillFailure](../../internal/proto/skill_failure.go#L6).

Source notes: GXSkillFailure supplies a native SysMsg ID without inventing native result codes.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendSkillMessage (server/internal/world/skill_range.go)](../../server/internal/world/skill_range.go#L49)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L896), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L84), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L19), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L98), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L256)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendSkillMessage — server/internal/world/skill_range.go</summary>

[Source definition](../../server/internal/world/skill_range.go#L49)

**Field operations in source order** — `w.U16(skillID)` → `w.U16(message)`.

```go
func (s *Session) sendSkillMessage(skillID, message uint16) {
	w := packet.New(packet.Opcode(proto.GXSkillFailure))
	w.U16(skillID)
	w.U16(message)
	s.send(w.MustFinish(), "localized skill failure")
}
```

</details>

<details><summary>DecodeSkillFailure — internal/proto/skill_failure.go</summary>

[Source definition](../../internal/proto/skill_failure.go#L15)

**Field operations in source order** — `r.U16()` → `r.U16()`.

```go
func DecodeSkillFailure(p []byte) (v SkillFailure, err error) {
	if len(p) != 6 {
		return v, fmt.Errorf("invalid GX skill failure length")
	}
	r := NewReader(p)
	v.Skill, v.Message = r.U16(), r.U16()
	return v, r.Err()
}
```

```go
type SkillFailure struct{ Skill, Message uint16 }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:896</summary>

[Source branch](../../internal/game/state.go#L896)

```go
case proto.GXSkillFailure:
		result, err := proto.DecodeSkillFailure(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillFailure = result
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:84</summary>

[Source branch](../../internal/app/combat_animation.go#L84)

```go
case proto.GXSkillFailure:
		r := a.state.LastSkillFailure
		if r.Message == proto.MsgCannotUseSkill && a.state.LastCast.Source == a.state.SelfID &&
			a.state.LastCast.ID == r.Skill && v.self != nil {
			v.self.CancelCast()
		}
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:19</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L19)

```go
case proto.GXSkillFailure:
		if cast := a.revolver.cast; cast.deadline != 0 && cast.skill.ID == a.state.LastSkillFailure.Skill {
			a.revolver.cast = revolverCast{}
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:98</summary>

[Source branch](../../internal/app/system_chat.go#L98)

```go
case proto.GXSkillFailure:
		style := uint8(1)
		switch s.LastSkillFailure.Message {
		case proto.MsgCannotUseSkill, proto.MsgCannotAttack, 317:
			style = 17
		}
		a.systemMessage(style, int(s.LastSkillFailure.Message), nil)
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:256</summary>

[Source branch](../../internal/app/world_motion.go#L256)

```go
case proto.GXSkillFailure:
		a.rejectInstantPrediction(a.state.LastSkillFailure.Skill)
```

</details>

## Opcode 7f0f

**`0x7F0F` — GXTargetEffectsQuery**

Requests the active effects snapshot for a selected target.

Declarations: [proto.GXTargetEffectsQuery](../../internal/proto/target_effects.go#L11).

Source notes: GX requests a selected target's native snapshot; no native request is claimed.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L35)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>TargetEffectsQuery — internal/proto/target_effects.go</summary>

[Source definition](../../internal/proto/target_effects.go#L30)

**Field operations in source order** — `w.U8(kind)` → `w.U32(id)`.

```go
func TargetEffectsQuery(kind uint8, id uint32) []byte {
	w := NewWriter(GXTargetEffectsQuery)
	w.U8(kind)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>handleTargetEffects — server/internal/world/target_effects.go</summary>

[Source definition](../../server/internal/world/target_effects.go#L19)

**Field operations in source order** — `packet.U32(p[3:])`.

```go
func (s *Session) handleTargetEffects(p []byte) {
	if len(p) != 7 || s.char == nil || s.player == nil {
		return
	}
	kind := p[2]
	id, _ := packet.U32(p[3:])
	if kind > 2 || kind == 0 && id != 0 {
		return
	}
	s.effectWatchKind, s.effectWatchID = kind, id
	s.targetHealthSent = [3]uint32{}
	s.effectWatchAt = time.Time{}
	s.effectWatchHash = [32]byte{}
	s.tickTargetEffects(time.Now())
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:35</summary>

[Source branch](../../server/internal/world/dispatch.go#L35)

```go
case packet.Opcode(proto.GXTargetEffectsQuery):
		s.handleTargetEffects(p)
```

</details>

## Opcode 7f10

**`0x7F10` — GXVehicleState**

Synchronizes authoritative vehicle state for a player.

Declarations: [proto.GXVehicleState](../../internal/proto/mount_state.go#L12).

Source notes: Native requests and invitation messages. 0x021C is also the server's passenger attachment notification; direction determines its layout.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildVehicleState (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L379)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L441), [confirmedVehicle (internal/app/vehicle.go)](../../internal/app/vehicle.go#L58)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildVehicleState — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L379)

**Field operations in source order** — `w.Bytes(raw[2:])`.

```go
func buildVehicleState(v proto.VehicleState) []byte {
	raw := proto.VehicleStatePacket(v)
	w := packet.New(packet.Opcode(proto.GXVehicleState))
	w.Bytes(raw[2:])
	return w.MustFinish()
}
```

</details>

<details><summary>VehicleStatePacket — internal/proto/mount_state.go</summary>

[Source definition](../../internal/proto/mount_state.go#L31)

**Field operations in source order** — `w.U32(v.ID)` → `w.U8(v.State)` → `w.U8(v.Race)` → `w.U8(v.Model)` → `w.U8(v.Speed)` → `w.U8(v.Seats)` → `w.U32(v.Driver)` → `w.U32(v.Passenger)` → `w.U32(v.CastMS)` → `w.U32(v.CooldownMS)`.

```go
func VehicleStatePacket(v VehicleState) []byte {
	w := NewWriter(GXVehicleState)
	w.U32(v.ID)
	w.U8(v.State)
	w.U8(v.Race)
	w.U8(v.Model)
	w.U8(v.Speed)
	w.U8(v.Seats)
	w.U32(v.Driver)
	w.U32(v.Passenger)
	w.U32(v.CastMS)
	w.U32(v.CooldownMS)
	return w.Bytes()
}
```

```go
type VehicleState struct {
	ID                               uint32
	State, Race, Model, Speed, Seats uint8
	Driver, Passenger                uint32
	CastMS, CooldownMS               uint32
}
```

</details>

<details><summary>DecodeVehicleState — internal/proto/mount_state.go</summary>

[Source definition](../../internal/proto/mount_state.go#L45)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U32()`.

```go
func DecodeVehicleState(p []byte) (VehicleState, error) {
	if len(p) != 27 || Op(p) != GXVehicleState {
		return VehicleState{}, fmt.Errorf("invalid vehicle state size")
	}
	r := NewReader(p)
	v := VehicleState{ID: r.U32(), State: r.U8(), Race: r.U8(), Model: r.U8(), Speed: r.U8(), Seats: r.U8(), Driver: r.U32(), Passenger: r.U32(), CastMS: r.U32(), CooldownMS: r.U32()}
	if v.State > VehiclePassenger || v.Race > 3 || (v.State >= VehicleDriver && (v.Speed < 4 || v.Speed > 5 || v.Seats < 1 || v.Seats > 2 || v.Driver == 0)) {
		return v, fmt.Errorf("invalid vehicle state")
	}
	return v, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:441</summary>

[Source branch](../../internal/game/state.go#L441)

```go
case proto.GXVehicleState:
		v, err := proto.DecodeVehicleState(p)
		if err != nil {
			return fail(err)
		}
		e := &s.Self
		if v.ID != s.SelfID {
			e = s.Entities[v.ID]
			if e == nil {
				e = &Entity{Kind: KindUser, ID: v.ID}
				s.Entities[v.ID] = e
			}
		}
		e.Vehicle = v
		e.VehicleKnown = true
		e.Mounted = v.State >= proto.VehicleDriver
		e.MountShape = v.Model
```

</details>

<details><summary>confirmedVehicle — internal/app/vehicle.go:58</summary>

[Source branch](../../internal/app/vehicle.go#L58)

```go
if proto.Op(p) == proto.GXVehicleState {
		v, err := proto.DecodeVehicleState(p)
		if err != nil {
			return
		}
		if a.vehicle.states == nil {
			a.vehicle.states = map[uint32]proto.VehicleState{}
		}
		previous := a.vehicle.states[v.ID]
		if v.State == proto.VehicleOff {
			delete(a.vehicle.states, v.ID)
		} else {
			a.vehicle.states[v.ID] = v
		}
		if a.wv != nil {
			if v.State == proto.VehicleCasting && previous.State != v.State {
				if actor := a.playerActor(v.ID); actor != nil {
					actor.PlayCast(85, float32(v.CastMS)/1000)
				}
				a.startMountCastEffects(v.ID, float64(v.CastMS)/1000)
				if pos, ok := a.effectPosition(v.ID); ok {
					a.playSound("ef_in_atrbu01.wav", pos[0], pos[2])
				}
			}
			if previous.State == proto.VehicleCasting && v.State != previous.State {
				a.stopCastEffects(v.ID)
				if actor := a.playerActor(v.ID); actor != nil {
					actor.CancelCast()
				}
				if v.State == proto.VehicleDriver {
					a.startMountAppearance(v)
				}
			}
			if v.State == proto.VehicleOff && previous.State >= proto.VehicleDriver {
				a.startMountAppearance(previous)
			}
		}
		if v.ID != a.state.SelfID {
			return
		}
		if v.State >= proto.VehicleDriver && previous.State < proto.VehicleDriver {
			a.cancelSkillIntentOnMount()
		}
		a.vehicle.cooldownEnd = a.clock + float64(v.CooldownMS)/1000
		if v.State != proto.VehicleCasting {
			a.vehicle.pending = false
		}
		if v.State >= proto.VehicleDriver && a.vehicle.castState < proto.VehicleDriver {
			a.questMessage(a.chatEntityName(v.ID) + " " + a.msg.Get(5243))
		}
		if v.State == proto.VehicleOff && a.vehicle.castState >= proto.VehicleDriver {
			a.questMessage(a.chatEntityName(v.ID) + " " + a.msg.Get(5244))
		}
		a.vehicle.castState = v.State
		return
	}
```

</details>

## Opcode 7f11

**`0x7F11` — GXSkillDash**

Synchronizes skill-driven dash movement.

Declarations: [proto.GXSkillDash](../../internal/proto/skill_dash.go#L11).

Source notes: GXSkillDash is a server-authored Stinger trajectory. Native skill and move packets keep their layouts. Clients never submit dash destinations or speed.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSkillDash (server/internal/world/skill_dash.go)](../../server/internal/world/skill_dash.go#L83)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1253), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L265)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillDash — server/internal/world/skill_dash.go</summary>

[Source definition](../../server/internal/world/skill_dash.go#L83)

**Field operations in source order** — `w.Bytes(raw[2:])`.

```go
func buildSkillDash(d proto.SkillDash) []byte {
	raw := proto.SkillDashPacket(d)
	w := packet.New(packet.Opcode(proto.GXSkillDash))
	w.Bytes(raw[2:])
	return w.MustFinish()
}
```

</details>

<details><summary>SkillDashPacket — internal/proto/skill_dash.go</summary>

[Source definition](../../internal/proto/skill_dash.go#L24)

**Field operations in source order** — `w.U32(d.Source)` → `w.F32(v)` → `w.U32(uint32(bits))` → `w.U32(uint32(bits >> 32))` → `w.F32(d.Contact)` → `w.U8(1)` → `w.U8(0)`.

```go
func SkillDashPacket(d SkillDash) []byte {
	w := NewWriter(GXSkillDash)
	w.U32(d.Source)
	for _, p := range [][3]float32{d.From, d.To} {
		for _, v := range p {
			w.F32(v)
		}
	}
	bits := math.Float64bits(d.Started)
	w.U32(uint32(bits))
	w.U32(uint32(bits >> 32))
	w.F32(d.Contact)
	if d.Stopped {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
```

```go
type SkillDash struct {
	Stopped  bool
	Source   uint32
	From, To [3]float32
	Started  float64 // synchronized map physics seconds
	Contact  float32 // native ALT contact frame
}
```

</details>

<details><summary>DecodeSkillDash — internal/proto/skill_dash.go</summary>

[Source definition](../../internal/proto/skill_dash.go#L43)

**Field operations in source order** — `r.U32()` → `r.F32()` → `r.F32()` → `r.U64()` → `r.F32()` → `r.Bool()`.

```go
func DecodeSkillDash(p []byte) (d SkillDash, err error) {
	if len(p) != 43 || p[42] > 1 || Op(p) != GXSkillDash {
		return d, fmt.Errorf("invalid skill dash size")
	}
	r := NewReader(p)
	d.Source = r.U32()
	for i := range d.From {
		d.From[i] = r.F32()
	}
	for i := range d.To {
		d.To[i] = r.F32()
	}
	d.Started = math.Float64frombits(r.U64())
	d.Contact = r.F32()
	d.Stopped = r.Bool()
	if d.Source == 0 || math.IsNaN(d.Started) || math.IsInf(d.Started, 0) || d.Started < 0 || d.Contact < 10 || d.Contact > 30 {
		return SkillDash{}, fmt.Errorf("invalid skill dash metadata")
	}
	for _, v := range append(d.From[:], d.To[:]...) {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return SkillDash{}, fmt.Errorf("non-finite skill dash")
		}
	}
	if math.IsNaN(float64(d.Contact)) || d.Distance() > MaxSkillDashDistance {
		return SkillDash{}, fmt.Errorf("invalid skill dash range")
	}
	return d, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1253</summary>

[Source branch](../../internal/game/state.go#L1253)

```go
case proto.GXSkillDash:
		d, err := proto.DecodeSkillDash(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillDash = d
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:265</summary>

[Source branch](../../internal/app/world_motion.go#L265)

```go
case proto.GXSkillDash:
		if a.state.LastSkillDash.Source == a.state.SelfID {
			v.clearVisualCorrection()
		}
		a.receiveSkillDash(a.state.LastSkillDash)
```

</details>

## Opcode 7f12

**`0x7F12` — GXEnchantRules, Opcode**

Uses a phase-dependent payload. The login connection uses this opcode for UTF-8 credentials with passwords up to 128 bytes and answers with [0xA102](protocol-authentication.md#opcode-a102). The world connection uses [0x7F12](protocol-extensions.md#opcode-7f12) for enchant rules.

Declarations: [proto.GXEnchantRules](../../internal/proto/enchant_rules.go#L9), [authwire.Opcode](../../internal/authwire/credentials.go#L12).

Source notes: GXEnchantRules publishes server enchant bonuses for authoritative tooltips.

**C→S receive adapters:** [frame (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L224)

**S→C serializers:** [sendEnchantRules (server/internal/world/enchant_rules.go)](../../server/internal/world/enchant_rules.go#L80)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L270)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendEnchantRules — server/internal/world/enchant_rules.go</summary>

[Source definition](../../server/internal/world/enchant_rules.go#L80)

**Field operations in source order** — `w.Bytes(payload[2:])`.

```go
func (s *Session) sendEnchantRules() {
	// The legacy packet has one display bound. Quotes and attempts use
	// their equipment-specific cap on the server.
	payload := proto.EnchantRulesPacket(proto.EnchantRules{MaxLevel: max(enchantConfig.WeaponCap, enchantConfig.ArmorCap), WeaponBonus: weaponEnchantAttackBonus, ArmorBonus: armorEnchantAbsorption})
	w := packet.New(packet.Opcode(proto.GXEnchantRules))
	w.Bytes(payload[2:])
	s.send(w.MustFinish(), "GX enchant rules")
}
```

</details>

<details><summary>EnchantRulesPacket — internal/proto/enchant_rules.go</summary>

[Source definition](../../internal/proto/enchant_rules.go#L16)

**Field operations in source order** — `w.U8(r.MaxLevel)` → `w.U32(v)`.

```go
func EnchantRulesPacket(r EnchantRules) []byte {
	w := NewWriter(GXEnchantRules)
	w.U8(r.MaxLevel)
	for _, table := range [2][50]uint32{r.WeaponBonus, r.ArmorBonus} {
		for _, v := range table {
			w.U32(v)
		}
	}
	return w.Bytes()
}
```

```go
type EnchantRules struct {
	MaxLevel                uint8
	WeaponBonus, ArmorBonus [50]uint32
}
```

</details>

<details><summary>DecodeEnchantRules — internal/proto/enchant_rules.go</summary>

[Source definition](../../internal/proto/enchant_rules.go#L27)

**Field operations in source order** — `binary.LittleEndian.Uint32(p[off:])`.

```go
func DecodeEnchantRules(p []byte) (EnchantRules, error) {
	var r EnchantRules
	if len(p) != 403 || Op(p) != GXEnchantRules || p[2] > 49 {
		return r, fmt.Errorf("invalid enchant rules")
	}
	r.MaxLevel = p[2]
	off := 3
	for _, table := range []*[50]uint32{&r.WeaponBonus, &r.ArmorBonus} {
		for i := range table {
			v := binary.LittleEndian.Uint32(p[off:])
			off += 4
			if v > 2147483647 {
				return EnchantRules{}, fmt.Errorf("invalid enchant bonus")
			}
			table[i] = v
		}
	}
	return r, nil
}
```

</details>

<details><summary>Validate — internal/authwire/credentials.go</summary>

[Source definition](../../internal/authwire/credentials.go#L16)

```go
func Validate(user, password string) error {
	if len(user) < 1 || len(user) > MaxUser || len(password) < 1 || len(password) > MaxPassword || !utf8.ValidString(user) || !utf8.ValidString(password) || strings.ContainsRune(user, 0) || strings.ContainsRune(password, 0) {
		return errors.New("credentials exceed UTF-8 byte limits (18/128) or contain invalid text")
	}
	return nil
}
```

</details>

<details><summary>Encode — internal/authwire/credentials.go</summary>

[Source definition](../../internal/authwire/credentials.go#L22)

```go
func Encode(user, password string) ([]byte, error) {
	if err := Validate(user, password); err != nil {
		return nil, err
	}
	out := binary.LittleEndian.AppendUint16(nil, Opcode)
	out = append(out, byte(len(user)), byte(len(password)))
	out = append(out, user...)
	out = append(out, password...)
	return out, nil
}
```

</details>

<details><summary>Decode — internal/authwire/credentials.go</summary>

[Source definition](../../internal/authwire/credentials.go#L32)

**Field operations in source order** — `binary.LittleEndian.Uint16(payload)`.

```go
func Decode(payload []byte) (string, string, error) {
	if len(payload) < 4 || binary.LittleEndian.Uint16(payload) != Opcode {
		return "", "", errors.New("invalid credential extension")
	}
	u, p := int(payload[2]), int(payload[3])
	if len(payload) != 4+u+p {
		return "", "", errors.New("invalid credential lengths")
	}
	user, password := string(payload[4:4+u]), string(payload[4+u:])
	return user, password, Validate(user, password)
}
```

</details>

### Dispatch and client processing

<details><summary>frame — server/cmd/gx_login/main.go:224</summary>

[Source branch](../../server/cmd/gx_login/main.go#L224)

```go
case packet.LoginRequest, packet.Opcode(authwire.Opcode):
		var username, secret string
		if packet.Opcode(opcode) == packet.LoginRequest {
			if len(payload) < 50 {
				return fmt.Errorf("short login request")
			}
			username = packet.FixedText(payload[2:34])
			secret = packet.FixedText(payload[34:50])
			if err := authwire.Validate(username, secret); err != nil {
				return err
			}
		} else {
			var err error
			username, secret, err = authwire.Decode(payload)
			if err != nil {
				return err
			}
		}
		if !loginByIP.Allow(remote) || !loginByAccount.Allow(strings.ToLower(username)) {
			return fmt.Errorf("login rate exceeded")
		}
		password := secret // never logged
		c.log.Printf("GX Server Login request username=%q", username)
		c.sessionID = session.NewSessionID()
		login, err := db.TryGameLogin(username, password, c.sessionID, remote)
		if err != nil {
			c.log.Printf("GX Server Login database error: %v", err)
			return c.write(loginReply(1, 0, 11, [16]byte{}), "0xA102 login failed")
		}
		result, permission := db.LoginDecision(login)
		if login.Status == -1 {
			result = 1
		} // same public failure as an unknown account
		if result != 0 {
			c.log.Printf("GX Server Login rejected username=%q status=%d result=%d", username, login.Status, result)
			return c.write(loginReply(result, 0, permission, [16]byte{}), "0xA102 login failed")
		}
		c.userUID = uint32(login.UserUID)
		c.log.SetTag(c.log.Tag() + "/" + username)
		identity := session.NewIdentity()
		if err := session.Save(session.Handoff{Identity: identity, AESMaterial: c.material,
			UserUID: c.userUID, SessionID: c.sessionID, CredentialVersion: login.CredentialVersion}); err != nil {
			return err
		}
		c.log.Printf("GX Server Login authenticated user_uid=%d permission=%d", c.userUID, permission)
		if err := c.write(loginReply(0, c.userUID, permission, identity), "0xA102 login success"); err != nil {
			return err
		}
		return c.write(serverList(), "0xA201 server list")
```

</details>

<details><summary>Apply — internal/game/state.go:270</summary>

[Source branch](../../internal/game/state.go#L270)

```go
case proto.GXEnchantRules:
		rules, err := proto.DecodeEnchantRules(p)
		if err != nil {
			return fail(err)
		}
		s.EnchantRules = &rules
```

</details>

## Opcode 7f13

**`0x7F13` — GXTeleportStone**

Requests or reports a teleport stone operation.

Declarations: [proto.GXTeleportStone](../../internal/proto/teleport_stone.go#L4).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L86)

**S→C serializers:** [sendTeleportStone (server/internal/world/teleport_stone.go)](../../server/internal/world/teleport_stone.go#L51)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L190)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendTeleportStone — server/internal/world/teleport_stone.go</summary>

[Source definition](../../server/internal/world/teleport_stone.go#L51)

**Field operations in source order** — `w.U8(action)` → `w.Bool(ok)` → `w.Bool(p.Saved)` → `w.U16(p.Map)` → `w.F32(p.X)` → `w.F32(p.Y)` → `w.F32(p.Z)` → `w.U16(uint16(teleportStoneCastDuration / time.Millisecond))`.

```go
func (s *Session) sendTeleportStone(action uint8, ok bool, message string, points [proto.TeleportPointCount]db.TeleportPoint) {
	w := packet.New(packet.Opcode(proto.GXTeleportStone))
	w.U8(action)
	w.Bool(ok)
	writeChatText(w, message)
	for _, p := range points {
		w.Bool(p.Saved)
		w.U16(p.Map)
		w.F32(p.X)
		w.F32(p.Y)
		w.F32(p.Z)
	}
	if action == proto.TeleportCasting {
		w.U16(uint16(teleportStoneCastDuration / time.Millisecond))
	}
	s.send(w.MustFinish(), "recorded points")
}
```

</details>

<details><summary>TeleportStonePacket — internal/proto/teleport_stone.go</summary>

[Source definition](../../internal/proto/teleport_stone.go#L27)

**Field operations in source order** — `w.U8(action)` → `w.U8(slot)`.

```go
func TeleportStonePacket(action, slot uint8) []byte {
	w := NewWriter(GXTeleportStone)
	w.U8(action)
	w.U8(slot)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeTeleportStone — internal/proto/teleport_stone.go</summary>

[Source definition](../../internal/proto/teleport_stone.go#L34)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Text()` → `r.U8()` → `r.U16()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U16()`.

```go
func DecodeTeleportStone(p []byte) (out TeleportStoneResult, err error) {
	r := NewReader(p)
	out.Action, out.OK, out.Message = r.U8(), r.U8() != 0, r.Text()
	for i := range out.Points {
		out.Points[i] = TeleportPoint{Saved: r.U8() != 0, Map: r.U16(), X: r.F32(), Y: r.F32(), Z: r.F32()}
	}
	if out.Action == TeleportCasting {
		out.CastMS = r.U16()
	}
	return out, r.Err()
}
```

```go
type TeleportPoint struct {
	Saved   bool
	Map     uint16
	X, Y, Z float32
}
```

```go
type TeleportStoneResult struct {
	Action  uint8
	CastMS  uint16
	OK      bool
	Message string
	Points  [TeleportPointCount]TeleportPoint
}
```

</details>

<details><summary>handleTeleportStone — server/internal/world/teleport_stone.go</summary>

[Source definition](../../server/internal/world/teleport_stone.go#L122)

```go
func (s *Session) handleTeleportStone(p []byte) {
	if len(p) != 4 || s.char == nil {
		return
	}
	action, slot := p[2], p[3]
	if action == proto.TeleportCancel {
		s.cancelRecordedPointCast()
		return
	}
	if s.teleportCast != nil || (action != proto.TeleportSave && action != proto.TeleportTravel) || slot >= proto.TeleportPointCount {
		return
	}
	s.resolveTeleportStone(action, slot, false)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:86</summary>

[Source branch](../../server/internal/world/dispatch.go#L86)

```go
case packet.Opcode(proto.GXTeleportStone):
		s.handleTeleportStone(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:190</summary>

[Source branch](../../internal/app/world_packets.go#L190)

```go
if ev.Op == proto.GXTeleportStone {
		a.confirmedTeleportStone(p)
	}
```

</details>

## Opcode 7f14

**`0x7F14` — GXSummonRune**

Requests or reports a summon rune operation.

Declarations: [proto.GXSummonRune](../../internal/proto/summon_rune.go#L4).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L84)

**S→C serializers:** [summonResult (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L58), [publishSummonCast (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L65), [tickPartySummon (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L134)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L193)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>summonResult — server/internal/world/summon_rune.go</summary>

[Source definition](../../server/internal/world/summon_rune.go#L58)

**Field operations in source order** — `w.U8(proto.SummonResult)`.

```go
func (s *Session) summonResult(message string) {
	w := packet.New(packet.Opcode(proto.GXSummonRune))
	w.U8(proto.SummonResult)
	writeChatText(w, message)
	s.send(w.MustFinish(), "party summon result")
}
```

</details>

<details><summary>publishSummonCast — server/internal/world/summon_rune.go</summary>

[Source definition](../../server/internal/world/summon_rune.go#L65)

**Field operations in source order** — `w.U8(proto.SummonCast)` → `w.U8(proto.SummonCastEnd)` → `w.U32(s.char.ID)` → `w.U16(ms)`.

```go
func (s *Session) publishSummonCast(active bool) {
	w := packet.New(packet.Opcode(proto.GXSummonRune))
	if active {
		w.U8(proto.SummonCast)
	} else {
		w.U8(proto.SummonCastEnd)
	}
	w.U32(s.char.ID)
	ms := uint16(0)
	if active {
		ms = uint16(summonCastTime / time.Millisecond)
	}
	w.U16(ms)
	s.broadcastNear(w.MustFinish(), "party summon cast", true)
}
```

</details>

<details><summary>tickPartySummon — server/internal/world/summon_rune.go</summary>

[Source definition](../../server/internal/world/summon_rune.go#L134)

**Field operations in source order** — `w.U8(proto.SummonOffer)` → `w.U32(offer.id)` → `w.U32(s.char.ID)` → `w.U16(realMap(s.char.MapID))` → `w.U16(uint16(summonOfferTime / time.Millisecond))` → `w.FixedString(s.char.Name, 21)`.

```go
func (s *Session) tickPartySummon(now time.Time) {
	if s.summonCastEnd.IsZero() {
		return
	}
	if s.char == nil || s.player == nil || s.dead || s.char.CurrentHP == 0 || s.actionBlocked() || s.inCombat() {
		s.cancelPartySummon()
		return
	}
	if now.Before(s.summonCastEnd) {
		return
	}
	s.summonCastEnd = time.Time{}
	s.publishSummonCast(false)
	group, targets := partySummonTargets(s.player)
	if len(targets) == 0 || !teleportStoneField(s.char.MapID) {
		s.summonResult("There are no party members to summon.")
		return
	}

	offer := partySummonOffer{summonOfferSerial.Add(1), s.player, group, now.Add(summonOfferTime)}
	w := packet.New(packet.Opcode(proto.GXSummonRune))
	w.U8(proto.SummonOffer)
	w.U32(offer.id)
	w.U32(s.char.ID)
	w.U16(realMap(s.char.MapID))
	w.U16(uint16(summonOfferTime / time.Millisecond))
	w.FixedString(s.char.Name, 21)
	frame := w.MustFinish()
	sent := false
	for _, p := range targets {
		if !p.IsAlive() || p.Faction() != s.faction {
			continue
		}
		p.mailMu.Lock()
		p.summonOffer = &offer
		p.mailMu.Unlock()
		_ = p.Send(frame, "party summon offer")
		sent = true
	}
	if !sent {
		s.summonResult("There are no party members to summon.")
	}
}
```

</details>

<details><summary>SummonAnswerPacket — internal/proto/summon_rune.go</summary>

[Source definition](../../internal/proto/summon_rune.go#L35)

**Field operations in source order** — `w.U8(SummonAnswer)` → `w.U32(id)` → `w.Bool(accept)`.

```go
func SummonAnswerPacket(id uint32, accept bool) []byte {
	w := NewWriter(GXSummonRune)
	w.U8(SummonAnswer)
	w.U32(id)
	w.Bool(accept)
	return w.Bytes()
}
```

</details>

<details><summary>SummonCancelPacket — internal/proto/summon_rune.go</summary>

[Source definition](../../internal/proto/summon_rune.go#L43)

**Field operations in source order** — `w.U8(SummonCancel)`.

```go
func SummonCancelPacket() []byte {
	w := NewWriter(GXSummonRune)
	w.U8(SummonCancel)
	return w.Bytes()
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

<details><summary>DecodeSummonRune — internal/proto/summon_rune.go</summary>

[Source definition](../../internal/proto/summon_rune.go#L20)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U16()` → `r.U32()` → `r.U32()` → `r.U16()` → `r.U16()` → `r.Fixed(21)` → `r.Text()`.

```go
func DecodeSummonRune(p []byte) (v SummonRuneEvent, err error) {
	r := NewReader(p)
	v.Action = r.U8()
	switch v.Action {
	case SummonCast, SummonCastEnd:
		v.Caster, v.RemainingMS = r.U32(), r.U16()
	case SummonOffer:
		v.Offer, v.Caster, v.Map, v.RemainingMS = r.U32(), r.U32(), r.U16(), r.U16()
		v.Name = r.Fixed(21)
	case SummonResult:
		v.Message = r.Text()
	}
	return v, r.Err()
}
```

```go
type SummonRuneEvent struct {
	Action           uint8
	Caster, Offer    uint32
	Map, RemainingMS uint16
	Name, Message    string
}
```

</details>

<details><summary>handleSummonRune — server/internal/world/summon_rune.go</summary>

[Source definition](../../server/internal/world/summon_rune.go#L178)

**Field operations in source order** — `packet.U32(p[3:])`.

```go
func (s *Session) handleSummonRune(p []byte) {
	if s.player == nil || s.char == nil || len(p) < 3 {
		return
	}
	if p[2] == proto.SummonCancel && len(p) == 3 {
		s.cancelPartySummon()
		return
	}
	if p[2] != proto.SummonAnswer || len(p) != 8 || p[7] > 1 {
		return
	}
	id, _ := packet.U32(p[3:])
	s.player.mailMu.Lock()
	offer := s.player.summonOffer
	if offer != nil && offer.id == id {
		s.player.summonOffer = nil
	} else {
		offer = nil
	}
	s.player.mailMu.Unlock()
	if offer == nil || p[7] == 0 {
		return
	}
	if !time.Now().Before(offer.expires) || FindPlayerByID(offer.caster.CharacterID) != offer.caster ||
		!offer.caster.IsAlive() || s.dead || s.char.CurrentHP == 0 || tradeFor(s.char.ID) != nil || s.teleportStoneDueling() {
		s.summonResult("This summon is no longer available.")
		return
	}
	group, targets := partySummonTargets(offer.caster)
	ch := offer.caster.Snapshot()
	if group != offer.group || !slices.Contains(targets, s.player) || offer.caster.Faction() != s.faction ||
		!s.teleportStoneMapAllowed(ch.MapID) {
		s.summonResult("This summon is no longer available.")
		return
	}
	dest := [3]float32{ch.PosX, ch.PosY, ch.PosZ}
	s.cancelMove()
	s.cast, s.autoAttack = nil, false
	s.applyTeleport(ch.MapID, dest[0], dest[1], dest[2], "party summon")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:84</summary>

[Source branch](../../server/internal/world/dispatch.go#L84)

```go
case packet.Opcode(proto.GXSummonRune):
		s.handleSummonRune(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:193</summary>

[Source branch](../../internal/app/world_packets.go#L193)

```go
if ev.Op == proto.GXSummonRune || ev.Op == proto.UserLeave {
		a.confirmedSummonRune(p)
	}
```

</details>

## Opcode 7f15

**`0x7F15` — GXPartyInviteName**

Requests a party invitation by character name using the GX form.

Declarations: [packet.GXPartyInviteName](../../server/internal/packet/packet.go#L344), [proto.GXPartyInviteName](../../internal/proto/party.go#L107).

Source notes: GXPartyInviteName is the global /party <name> invitation request. GXPartyInviteName is the GX /party <name> request: the party invitation of 0x0B09 without the proximity or same-map requirement. The target still receives the native 0x0B09 prompt.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L131)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>PartyGlobalInvitePacket — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L109)

**Field operations in source order** — `w.Fixed(name, 21, true)`.

```go
func PartyGlobalInvitePacket(name string) []byte {
	w := NewWriter(GXPartyInviteName)
	w.Fixed(name, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>handlePartyInviteGlobal — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L350)

```go
func (s *Session) handlePartyInviteGlobal(p []byte) {
	me := s.player
	if me == nil || len(p) < 23 {
		return
	}
	var target *ConnectedPlayer
	var targetID uint32
	if t := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " ")); t != nil && t != me && (!t.IsAdmin || me.IsAdmin) {
		target, targetID = t, t.CharacterID
	}
	s.partyInviteTarget(me, target, targetID, packet.PartyInviteName, true)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:131</summary>

[Source branch](../../server/internal/world/dispatch.go#L131)

```go
case packet.GXPartyInviteName:
		s.handlePartyInviteGlobal(p)
```

</details>

## Opcode 7f16

**`0x7F16` — GXSkillCooldown**

Sends the server skill cooldown update to the skill UI.

Declarations: [proto.GXSkillCooldown](../../internal/proto/skill_cooldown.go#L10).

Source notes: GXSkillCooldown tells the client that a skill's reuse timer has started by itself: skill uint16, remaining seconds uint16, total seconds uint16. Total is what a full timer bar represents; 0 keeps the current one. A Potential triggering, a cooldown shortened by a cooldown reduction and a reduction applied to a timer that is already running all use it.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendSkillCooldown (server/internal/world/cooldown_reduction.go)](../../server/internal/world/cooldown_reduction.go#L33)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L826), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L41)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendSkillCooldown — server/internal/world/cooldown_reduction.go</summary>

[Source definition](../../server/internal/world/cooldown_reduction.go#L33)

**Field operations in source order** — `w.U16(skillID)` → `w.U16(remaining)` → `w.U16(total)`.

```go
func (s *Session) sendSkillCooldown(skillID, remaining, total uint16) {
	w := packet.New(packet.Opcode(proto.GXSkillCooldown))
	w.U16(skillID)
	w.U16(remaining)
	w.U16(total)
	s.send(w.MustFinish(), "GX skill reuse")
}
```

</details>

<details><summary>DecodeSkillCooldown — internal/proto/skill_cooldown.go</summary>

[Source definition](../../internal/proto/skill_cooldown.go#L14)

**Field operations in source order** — `r.U16()` → `r.U16()` → `r.U16()`.

```go
func DecodeSkillCooldown(p []byte) (v SkillCooldown, err error) {
	if len(p) != 8 {
		return v, fmt.Errorf("invalid GX skill cooldown length")
	}
	r := NewReader(p)
	v.Skill, v.Seconds, v.Total = r.U16(), r.U16(), r.U16()
	return v, r.Err()
}
```

```go
type SkillCooldown struct{ Skill, Seconds, Total uint16 }
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:826</summary>

[Source branch](../../internal/game/state.go#L826)

```go
case proto.GXSkillCooldown:
		result, err := proto.DecodeSkillCooldown(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillCooldown = result
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:41</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L41)

```go
if op == proto.GXSkillCooldown {
		// The server started or changed a timer: a Potential triggering, a
		// cooldown reduction, or a spell cast while one is active.
		c := a.state.LastSkillCooldown
		if v.cooldowns == nil {
			v.cooldowns = map[uint16]float64{}
		}
		v.cooldowns[c.Skill] = a.clock + float64(c.Seconds)
		if c.Seconds == 0 {
			delete(v.cooldownTotal, c.Skill)
		} else if c.Total > 0 {
			if v.cooldownTotal == nil {
				v.cooldownTotal = map[uint16]float64{}
			}
			v.cooldownTotal[c.Skill] = float64(c.Total)
		}
		return
	}
```

</details>

## Opcode 7f17

**`0x7F17` — GXField**

Synchronizes a server-managed field effect in the client.

Declarations: [proto.GXField](../../internal/proto/field.go#L9).

Source notes: GXField announces a field left on the ground (Fire Bush's curtain of fire) to the users around it: owner uint32, skill uint16, level uint8, position x, y, z float32 and the seconds it lasts uint16. The client shows the field's area effect there until it ends. Traps are not announced: they are invisible.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [skillField (server/internal/world/trap.go)](../../server/internal/world/trap.go#L35)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L890), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L56)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>skillField — server/internal/world/trap.go</summary>

[Source definition](../../server/internal/world/trap.go#L35)

**Field operations in source order** — `w.U32(ch.ID)` → `w.U16(k.SkillID)` → `w.U8(k.Level)` → `w.F32(ch.PosX)` → `w.F32(ch.PosY)` → `w.F32(ch.PosZ)` → `w.U16(uint16(min(def.KeepSeconds, 65535)))`.

```go
func (s *Session) skillField(k db.CharacterSkill, def *db.SkillDef, stats CharacterStats, completed ...bool) {
	if def.TypeDetail != detailTrap && def.TypeDetail != detailFireBush {
		s.log.Printf("GX Server World rejected skill use: field detail %d not modeled skill_id=%d", def.TypeDetail, k.SkillID)
		return
	}
	ch := s.char
	s.startCooldown(k, def, len(completed) > 0 && completed[0])
	sp, mp := s.skillCosts(def, &stats)
	s.spendDelta(mp, sp)
	s.persist()
	s.send(buildSkillUsedSpMp(sp, mp), "0x050C skill used sp/mp")
	s.broadcastNear(buildSkillUseResult(packet.SkillUseNoTarget, 0, ch.ID, 0, k.SkillID, k.Level, 0, 0, 0), "0x0511 trap placed", true)
	t := placedTrap{mapID: ch.MapID, x: ch.PosX, y: ch.PosY, z: ch.PosZ, def: def,
		endsAt: time.Now().Add(time.Duration(def.KeepSeconds) * time.Second)}
	if def.TypeDetail == detailFireBush {
		t.nextHit = time.Now()
		// Everybody around sees the curtain of fire; a trap is invisible and is not announced.
		w := packet.New(packet.Opcode(proto.GXField))
		w.U32(ch.ID)
		w.U16(k.SkillID)
		w.U8(k.Level)
		w.F32(ch.PosX)
		w.F32(ch.PosY)
		w.F32(ch.PosZ)
		w.U16(uint16(min(def.KeepSeconds, 65535)))
		sendNear(ch.MapID, ch.PosX, ch.PosZ, CombatRadius, w.MustFinish(), "GX field placed")
	}
	s.traps = append(s.traps, t)
	s.log.Printf("GX Server World trap placed skill_id=%d level=%d radius=%d seconds=%d", k.SkillID, k.Level, def.ApplyRange, def.KeepSeconds)
}
```

</details>

<details><summary>DecodeField — internal/proto/field.go</summary>

[Source definition](../../internal/proto/field.go#L19)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.U16()`.

```go
func DecodeField(p []byte) (v Field, err error) {
	if len(p) != 23 {
		return v, fmt.Errorf("invalid GX field length")
	}
	r := NewReader(p)
	v.Owner, v.Skill, v.Level = r.U32(), r.U16(), r.U8()
	v.X, v.Y, v.Z = r.F32(), r.F32(), r.F32()
	v.Seconds = r.U16()
	return v, r.Err()
}
```

```go
type Field struct {
	Owner   uint32
	Skill   uint16
	Level   uint8
	X, Y, Z float32
	Seconds uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:890</summary>

[Source branch](../../internal/game/state.go#L890)

```go
case proto.GXField:
		result, err := proto.DecodeField(p)
		if err != nil {
			return fail(err)
		}
		s.LastField = result
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:56</summary>

[Source branch](../../internal/app/skill_effects.go#L56)

```go
case proto.GXField:
		a.placeField(a.state.LastField)
```

</details>

## Opcode 7f18

**`0x7F18` — GXTransform**

Synchronizes a GX transformation.

Declarations: [proto.GXTransform](../../internal/proto/transform.go#L9).

Source notes: GXTransform tells the users around a character that it looks like a monster (Degeneration) or is back to normal: character id uint32 and the monster type uint16, 0 when the transformation ends. The server also repeats it for every transformed character that enters a user's view.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildTransform (server/internal/world/degeneration.go)](../../server/internal/world/degeneration.go#L31)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L877)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildTransform — server/internal/world/degeneration.go</summary>

[Source definition](../../server/internal/world/degeneration.go#L31)

**Field operations in source order** — `w.U32(user)` → `w.U16(mob)`.

```go
func buildTransform(user uint32, mob uint16) []byte {
	w := packet.New(packet.Opcode(proto.GXTransform))
	w.U32(user)
	w.U16(mob)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeTransform — internal/proto/transform.go</summary>

[Source definition](../../internal/proto/transform.go#L16)

**Field operations in source order** — `r.U32()` → `r.U16()`.

```go
func DecodeTransform(p []byte) (v Transform, err error) {
	if len(p) != 8 {
		return v, fmt.Errorf("invalid GX transform length")
	}
	r := NewReader(p)
	v.User, v.Mob = r.U32(), r.U16()
	return v, r.Err()
}
```

```go
type Transform struct {
	User uint32
	Mob  uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:877</summary>

[Source branch](../../internal/game/state.go#L877)

```go
case proto.GXTransform:
		result, err := proto.DecodeTransform(p)
		if err != nil {
			return fail(err)
		}
		if s.Transforms == nil {
			s.Transforms = map[uint32]uint16{}
		}
		if result.Mob == 0 {
			delete(s.Transforms, result.User)
		} else {
			s.Transforms[result.User] = result.Mob
		}
```

</details>

## Opcode 7f19

**`0x7F19` — GXTargetHealth**

Sends GX target health information for the target display.

Declarations: [proto.GXTargetHealth](../../internal/proto/target_health.go#L8).

Source notes: GXTargetHealth gives the HP of the user the client has selected (the native protocol only tells the HP of party members): character id, current and maximum HP, all uint32. The server repeats it whenever it changes.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendTargetHealth (server/internal/world/target_effects.go)](../../server/internal/world/target_effects.go#L90)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L852)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendTargetHealth — server/internal/world/target_effects.go</summary>

[Source definition](../../server/internal/world/target_effects.go#L90)

**Field operations in source order** — `w.U32(now[0])` → `w.U32(now[1])` → `w.U32(now[2])`.

```go
func (s *Session) sendTargetHealth(p *ConnectedPlayer) {
	ch := p.Snapshot()
	p.mu.Lock()
	st := StatsFor(&ch, GetEquipmentStats(p.items))
	p.mu.Unlock()
	now := [3]uint32{ch.ID, st.CurrentHP, st.MaxHP}
	if now == s.targetHealthSent {
		return
	}
	s.targetHealthSent = now
	w := packet.New(packet.Opcode(proto.GXTargetHealth))
	w.U32(now[0])
	w.U32(now[1])
	w.U32(now[2])
	s.send(w.MustFinish(), "GX selected user HP")
}
```

</details>

<details><summary>DecodeTargetHealth — internal/proto/target_health.go</summary>

[Source definition](../../internal/proto/target_health.go#L15)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U32()`.

```go
func DecodeTargetHealth(p []byte) (v TargetHealth, err error) {
	if len(p) != 14 {
		return v, fmt.Errorf("invalid GX target health length")
	}
	r := NewReader(p)
	v.User, v.HP, v.Max = r.U32(), r.U32(), r.U32()
	return v, r.Err()
}
```

```go
type TargetHealth struct {
	User    uint32
	HP, Max uint32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:852</summary>

[Source branch](../../internal/game/state.go#L852)

```go
case proto.GXTargetHealth:
		result, err := proto.DecodeTargetHealth(p)
		if err != nil {
			return fail(err)
		}
		s.UserHealth = map[uint32]proto.TargetHealth{result.User: result}
```

</details>

## Opcode 7f1a

**`0x7F1A` — GXKillNotice**

Sends a PvP kill notice.

Declarations: [proto.GXKillNotice](../../internal/proto/kill_notice.go#L7).

Source notes: GXKillNotice tells a user that it killed another player: the victim's name (21 bytes). The client says it in red with SysMsg 8, "Killed <t>".

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [notifyKill (server/internal/world/pvpdeath.go)](../../server/internal/world/pvpdeath.go#L240)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L839), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L113)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>notifyKill — server/internal/world/pvpdeath.go</summary>

[Source definition](../../server/internal/world/pvpdeath.go#L240)

**Field operations in source order** — `w.FixedString(s.char.Name, 21)`.

```go
func (s *Session) notifyKill(killer *ConnectedPlayer) {
	w := packet.New(packet.Opcode(proto.GXKillNotice))
	w.FixedString(s.char.Name, 21)
	killer.Send(w.MustFinish(), "GX kill notice")
}
```

</details>

<details><summary>DecodeKillNotice — internal/proto/kill_notice.go</summary>

[Source definition](../../internal/proto/kill_notice.go#L9)

**Field operations in source order** — `r.Fixed(21)`.

```go
func DecodeKillNotice(p []byte) (string, error) {
	if len(p) != 23 {
		return "", fmt.Errorf("invalid GX kill notice length")
	}
	r := NewReader(p)
	name := r.Fixed(21)
	return name, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:839</summary>

[Source branch](../../internal/game/state.go#L839)

```go
case proto.GXKillNotice:
		name, err := proto.DecodeKillNotice(p)
		if err != nil {
			return fail(err)
		}
		s.LastKillNotice = name
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:113</summary>

[Source branch](../../internal/app/system_chat.go#L113)

```go
case proto.GXKillNotice:
		a.systemMessage(1, 8, map[string]string{"t": s.LastKillNotice})
```

</details>

## Opcode 7f1b

**`0x7F1B` — GXBlessingSnapshot**

Sends a GX snapshot of goddess blessing state.

Declarations: [proto.GXBlessingSnapshot](../../internal/proto/blessing.go#L29).

Source notes: GXBlessingSnapshot carries the server's presentation data independently of the native count packets. Entry snapshots restore the timer without a burst.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [blessingSnapshotLocked (server/internal/world/killcount.go)](../../server/internal/world/killcount.go#L299)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L326)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>blessingSnapshotLocked — server/internal/world/killcount.go</summary>

[Source definition](../../server/internal/world/killcount.go#L299)

**Field operations in source order** — `w.U8(c)` → `w.U8(flags)` → `w.U32(count)` → `w.U32(maximum)` → `w.U32(remaining)` → `w.U16(value)`.

```go
func blessingSnapshotLocked(c uint8, entry bool) []byte {
	if c >= uint8(len(kcWorld)) {
		return nil
	}
	world := kcWorld[c]
	maximum := kcMaxKill()
	count := min(world.count, maximum)
	var remaining uint32
	if !world.resetAt.IsZero() {
		remaining = uint32(max(time.Until(world.resetAt).Milliseconds(), 0))
	}
	w := packet.New(packet.Opcode(proto.GXBlessingSnapshot))
	w.U8(c)
	var flags uint8
	if entry {
		flags = 1
	}
	w.U8(flags)
	w.U32(count)
	w.U32(maximum)
	w.U32(remaining)
	// The native tooltip selects by count. Actual stats keep debit hysteresis.
	index := kcTierFor(count)
	for typ := 1; typ < kcTypes; typ++ {
		var value uint16
		if index >= 0 {
			value = uint16(kcTiers[index].Status[typ])
		}
		w.U16(value)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeBlessingSnapshot — internal/proto/blessing.go</summary>

[Source definition](../../internal/proto/blessing.go#L38)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U32()` → `r.U32()` → `r.U32()` → `r.U16()`.

```go
func DecodeBlessingSnapshot(p []byte) (BlessingSnapshot, error) {
	r := NewReader(p)
	country, flags := r.U8(), r.U8()
	b := BlessingSnapshot{Country: country, Entry: flags == 1, Count: r.U32(), Maximum: r.U32(), RemainingMS: r.U32()}
	for i := range b.Bonuses {
		b.Bonuses[i] = r.U16()
	}
	if err := r.Err(); err != nil {
		return b, err
	}
	if country > 1 || flags > 1 || b.Maximum == 0 || b.Count > b.Maximum || b.RemainingMS > 600000 ||
		b.RemainingMS != 0 && b.Count != b.Maximum || r.Remaining() != 0 {
		return b, fmt.Errorf("invalid blessing snapshot")
	}
	return b, nil
}
```

```go
type BlessingSnapshot struct {
	Country                     uint8
	Entry                       bool
	Count, Maximum, RemainingMS uint32
	Bonuses                     [27]uint16
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:326</summary>

[Source branch](../../internal/game/state.go#L326)

```go
case proto.GXBlessingSnapshot:
		value, err := proto.DecodeBlessingSnapshot(p)
		if err != nil {
			return fail(err)
		}
		s.Blessing.applySnapshot(value)
```

</details>

## Opcode 7f1c

**`0x7F1C` — GXWeather**

Sends the server weather state used by the client.

Declarations: [proto.GXWeather](../../internal/proto/weather.go#L5).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [updateWeather (server/internal/world/weather.go)](../../server/internal/world/weather.go#L30)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L320)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>updateWeather — server/internal/world/weather.go</summary>

[Source definition](../../server/internal/world/weather.go#L30)

**Field operations in source order** — `w.U16(s.char.MapID)` → `w.U8(current)`.

```go
func (s *Session) updateWeather(now time.Time, force bool) {
	if s.char == nil || s.awaitingMapLoad || (!force && now.Before(s.weatherCheck)) {
		return
	}
	s.weatherCheck = now.Add(time.Second)
	current := weatherAt(mapConfig.Zones[realMap(s.char.MapID)], weatherStarted, now)
	if now.Before(s.weatherOverrideUntil) {
		current = s.weatherOverride
	}
	if current == s.lastWeather && !force {
		return
	}
	s.lastWeather = current
	w := packet.New(packet.Opcode(proto.GXWeather))
	w.U16(s.char.MapID)
	w.U8(current)
	s.send(w.MustFinish(), "GX local weather")
}
```

</details>

<details><summary>DecodeWeather — internal/proto/weather.go</summary>

[Source definition](../../internal/proto/weather.go#L18)

**Field operations in source order** — `r.U16()` → `r.U8()`.

```go
func DecodeWeather(p []byte) (Weather, error) {
	r := NewReader(p)
	v := Weather{r.U16(), r.U8()}
	if err := r.Err(); err != nil {
		return Weather{}, err
	}
	if v.Type > WeatherSnow || r.Remaining() != 0 {
		return Weather{}, fmt.Errorf("invalid weather snapshot")
	}
	return v, nil
}
```

```go
type Weather struct {
	MapID uint16
	Type  uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:320</summary>

[Source branch](../../internal/game/state.go#L320)

```go
case proto.GXWeather:
		value, err := proto.DecodeWeather(p)
		if err != nil {
			return fail(err)
		}
		s.Weather = value
```

</details>

## Opcode 7f1d

**`0x7F1D` — GXServerNotice**

Delivers a server notice to the client.

Declarations: [proto.GXServerNotice](../../internal/proto/server_notice.go#L9).

Source notes: GXServerNotice carries a global announcement as native length-prefixed chat text.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [broadcastNotice (server/internal/world/notices.go)](../../server/internal/world/notices.go#L107)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L408), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L144)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>broadcastNotice — server/internal/world/notices.go</summary>

[Source definition](../../server/internal/world/notices.go#L107)

```go
func broadcastNotice(message string) {
	w := packet.New(packet.Opcode(proto.GXServerNotice))
	writeChatText(w, message)
	frame := w.MustFinish()
	for _, p := range AllPlayers() {
		p.Send(frame, "global server notice")
	}
}
```

</details>

<details><summary>DecodeServerNotice — internal/proto/server_notice.go</summary>

[Source definition](../../internal/proto/server_notice.go#L11)

**Field operations in source order** — `r.Text()`.

```go
func DecodeServerNotice(payload []byte) (string, error) {
	if Op(payload) != GXServerNotice || len(payload) < 5 || len(payload) > 131 || payload[len(payload)-1] != 0 {
		return "", fmt.Errorf("invalid server notice")
	}
	r := NewReader(payload)
	text := r.Text()
	if err := r.Err(); err != nil {
		return "", err
	}
	if r.Remaining() != 0 || strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("invalid server notice text")
	}
	return text, nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:408</summary>

[Source branch](../../internal/game/state.go#L408)

```go
case proto.GXServerNotice:
		text, err := proto.DecodeServerNotice(p)
		if err != nil {
			return fail(err)
		}
		s.LastServerNotice = text
		ev.Text = text
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:144</summary>

[Source branch](../../internal/app/system_chat.go#L144)

```go
case proto.GXServerNotice:
		if a.msg.Get(356) != "" {
			a.systemMessage(8, 356, map[string]string{"b": s.LastServerNotice}) // "[Notice] <b>"
		} else {
			a.addSystemText(8, 0, s.LastServerNotice)
		}
```

</details>

## Opcode 7f1e

**`0x7F1E` — GXItemCooldownReset**

Clears the indicated item cooldown state in the GX client.

Declarations: [proto.GXItemCooldownReset](../../internal/proto/gm.go#L34).

Source notes: GXItemCooldownReset clears the recipient’s item and mount cooldowns.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [gmCure (server/internal/world/gm.go)](../../server/internal/world/gm.go#L657)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L255), [confirmedItems (internal/app/item_cooldowns.go)](../../internal/app/item_cooldowns.go#L60)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>gmCure — server/internal/world/gm.go</summary>

[Source definition](../../server/internal/world/gm.go#L657)

```go
func (s *Session) gmCure() error {
	if s.dead {
		return fmt.Errorf("you are dead")
	}
	s.removeEffectsInternal(func(b *ActiveBuff) bool { return b.Effect == typeEffectDebuff }, "GM cure", true)
	s.refillPools()
	s.persist()
	st := s.stats()
	s.send(buildCurrentHitpoints(&st), "0x0521 GM cure")
	for id := range s.skillCooldowns {
		s.sendSkillCooldown(id, 0, 0)
	}
	clear(s.skillCooldowns)
	clear(s.itemCooldowns)
	vehicleMu.Lock()
	delete(vehicleCooldowns, s.char.ID)
	vehicleMu.Unlock()
	s.send(packet.New(packet.Opcode(proto.GXItemCooldownReset)).MustFinish(), "GM item cooldown reset")
	s.persistSkillDelays()
	s.gmReply("GM: restored HP, MP and SP and cleared all debuffs and cooldowns.")
	return nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:255</summary>

[Source branch](../../internal/game/state.go#L255)

```go
case proto.GXItemCooldownReset:
		if len(p) != 2 {
			return fail(fmt.Errorf("invalid cooldown reset length %d", len(p)))
		}
```

</details>

<details><summary>confirmedItems — internal/app/item_cooldowns.go:60</summary>

[Source branch](../../internal/app/item_cooldowns.go#L60)

```go
if op == proto.GXItemCooldownReset {
		clear(v.cooldowns)
		a.vehicle.cooldownEnd = 0
		return
	}
```

</details>

## Opcode 7f1f

**`0x7F1F` — GXAuction**

Carries GX Auction House requests and server responses distinguished by subcommand.

Declarations: [proto.GXAuction](../../internal/proto/auction.go#L8).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L37)

**S→C serializers:** [auctionReply (server/internal/world/auction.go)](../../server/internal/world/auction.go#L28)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L62)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>auctionReply — server/internal/world/auction.go</summary>

[Source definition](../../server/internal/world/auction.go#L28)

**Field operations in source order** — `w.Bytes(frame[2:])`.

```go
func (s *Session) auctionReply(reply proto.AuctionReply) {
	if frame := proto.AuctionPacket(reply); frame != nil {
		w := packet.New(packet.Opcode(proto.GXAuction))
		w.Bytes(frame[2:])
		s.send(w.MustFinish(), "GX auction")
	}
}
```

</details>

<details><summary>AuctionPacket — internal/proto/auction.go</summary>

[Source definition](../../internal/proto/auction.go#L80)

**Field operations in source order** — `w.Raw(body)`.

```go
func AuctionPacket(value any) []byte {
	body, err := json.Marshal(value)
	if err != nil || len(body) > 12000 {
		return nil
	}
	w := NewWriter(GXAuction)
	w.Raw(body)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeAuction — internal/proto/auction.go</summary>

[Source definition](../../internal/proto/auction.go#L90)

```go
func DecodeAuction(p []byte, limit int, value any) error {
	if len(p) < 3 || len(p) > limit || Op(p) != GXAuction {
		return errors.New("invalid auction packet")
	}
	return json.Unmarshal(p[2:], value)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:37</summary>

[Source branch](../../server/internal/world/dispatch.go#L37)

```go
case packet.Opcode(proto.GXAuction):
		s.handleAuction(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:62</summary>

[Source branch](../../internal/app/world_packets.go#L62)

```go
if proto.Op(p) == proto.GXAuction {
		a.applyAuction(p)
		return
	}
```

</details>

## Opcode 7f20

**`0x7F20` — GXLootNotice**

Delivers a GX loot notice.

Declarations: [proto.GXLootNotice](../../internal/proto/loot_notice.go#L8).

Source notes: GXLootNotice tells a party or raid which member just received an item from a kill: the receiver's character id and the item type and id. The client says it with SysMsg 61, "<p> attained <i>".

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [announceLoot (server/internal/world/loot.go)](../../server/internal/world/loot.go#L177)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L832), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L105)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>announceLoot — server/internal/world/loot.go</summary>

[Source definition](../../server/internal/world/loot.go#L177)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U8(it.Type)` → `w.U8(it.TypeID)`.

```go
func (s *Session) announceLoot(it db.Item) {
	if s.player == nil {
		return
	}
	partyMu.Lock()
	var others []*ConnectedPlayer
	if pt := partyOf(s.player); pt != nil {
		for _, m := range pt.members {
			if m != s.player {
				others = append(others, m)
			}
		}
	}
	partyMu.Unlock()
	if len(others) == 0 {
		return
	}
	w := packet.New(packet.Opcode(proto.GXLootNotice))
	w.U32(s.char.ID)
	w.U8(it.Type)
	w.U8(it.TypeID)
	broadcast(others, w.MustFinish(), "GX group loot notice", s.logger)
}
```

</details>

<details><summary>DecodeLootNotice — internal/proto/loot_notice.go</summary>

[Source definition](../../internal/proto/loot_notice.go#L15)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()`.

```go
func DecodeLootNotice(p []byte) (LootNotice, error) {
	if len(p) != 8 {
		return LootNotice{}, fmt.Errorf("invalid GX loot notice length")
	}
	r := NewReader(p)
	n := LootNotice{Receiver: r.U32(), Type: r.U8(), TypeID: r.U8()}
	return n, r.Err()
}
```

```go
type LootNotice struct {
	Receiver     uint32
	Type, TypeID uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:832</summary>

[Source branch](../../internal/game/state.go#L832)

```go
case proto.GXLootNotice:
		n, err := proto.DecodeLootNotice(p)
		if err != nil {
			return fail(err)
		}
		s.LastLootNotice = n
		s.LootNoticeSerial++
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:105</summary>

[Source branch](../../internal/app/system_chat.go#L105)

```go
case proto.GXLootNotice:
		n := s.LastLootNotice
		if name := itemName(n.Type, n.TypeID); name != "" && a.msg.Get(61) != "" {
			// SysMsg 61 "<p> attained <i>" for a group mate's item, with its link.
			a.state.AddChat(game.ChatLine{Text: a.msg.Format(61, map[string]string{"p": a.chatEntityName(n.Receiver), "i": "\uFFFC " + name}), Style: 3, MessageID: 61, ItemType: n.Type, ItemID: n.TypeID})
		}
```

</details>

## Opcode 7f21

**`0x7F21` — GXFormAppearance**

Synchronizes transformed or alternate form appearance.

Declarations: [proto.GXFormAppearance](../../internal/proto/player_forms.go#L6).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildFormAppearance (server/internal/world/player_forms.go)](../../server/internal/world/player_forms.go#L110)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L858), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L125)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildFormAppearance — server/internal/world/player_forms.go</summary>

[Source definition](../../server/internal/world/player_forms.go#L110)

**Field operations in source order** — `w.U32(id)` → `w.U8(uint8(look.kind))` → `w.U16(look.skill)` → `w.U8(look.rank)` → `w.U16(id)` → `w.U8(action.slot)` → `w.Bytes(look.disguise.shape[2:])`.

```go
func buildFormAppearance(id uint32, look formLook) []byte {
	switch look.kind {
	case proto.FormMonsterCopy, proto.FormDegeneration:
		return buildTransform(id, look.mob)
	}
	w := packet.New(packet.Opcode(proto.GXFormAppearance))
	w.U32(id)
	w.U8(uint8(look.kind))
	switch look.kind {
	case proto.FormEvolution:
		w.U16(look.skill)
		w.U8(look.rank)
		for _, action := range evolutionActions(db.MustDefs().Mobs[look.mob]) {
			var id uint16
			if action.skill != nil {
				id = action.skill.SkillID
			}
			w.U16(id)
			w.U8(action.slot)
		}
	case proto.FormDisguise:
		w.Bytes(look.disguise.shape[2:])
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodePlayerForm — internal/proto/player_forms.go</summary>

[Source definition](../../internal/proto/player_forms.go#L57)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U8()`.

```go
func DecodePlayerForm(p []byte) (v PlayerFormAppearance, err error) {
	r := NewReader(p)
	v.User, v.Kind = r.U32(), PlayerFormKind(r.U8())
	switch v.Kind {
	case FormNone:
		if r.Remaining() == 0 {
			return v, r.Err()
		}
	case FormEvolution:
		v.Skill, v.Rank = r.U16(), r.U8()
		for i := range v.Attacks {
			v.Attacks[i] = FormAttack{Skill: r.U16(), Slot: r.U8()}
		}
		if r.Remaining() == 0 {
			return v, r.Err()
		}
	case FormDisguise:
		if len(p) >= 9 && Op(p[7:]) == CharacterShape {
			v.Shape, err = DecodeUserShape(p[7:])
			if err == nil && v.Shape.ID != v.User {
				err = fmt.Errorf("invalid disguise character")
			}
			return v, err
		}
	}
	return v, fmt.Errorf("invalid player form")
}
```

```go
type PlayerFormKind uint8
```

```go
type PlayerFormAppearance struct {
	User    uint32
	Kind    PlayerFormKind
	Skill   uint16
	Rank    uint8
	Shape   UserShape
	Attacks [2]FormAttack
}
```

```go
type FormAttack struct {
	Skill uint16
	Slot  uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:858</summary>

[Source branch](../../internal/game/state.go#L858)

```go
case proto.GXFormAppearance:
		form, err := proto.DecodePlayerForm(p)
		if err != nil {
			return fail(err)
		}
		if form.Kind == proto.FormNone {
			delete(s.PlayerForms, form.User)
		} else {
			if s.PlayerForms == nil {
				s.PlayerForms = map[uint32]proto.PlayerFormAppearance{}
			}
			s.PlayerForms[form.User] = form
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:125</summary>

[Source branch](../../internal/app/world_packets.go#L125)

```go
if ev.Op == proto.GXFormAppearance && a.wv != nil && previousForm != a.state.PlayerForms[a.state.SelfID] &&
		(previousForm.Kind == proto.FormDisguise || a.state.PlayerForms[a.state.SelfID].Kind == proto.FormDisguise) {
		a.refreshSelf(a.wv)
	}
```

</details>

## Opcode 7f22

**`0x7F22` — GXEvolutionBar**

Updates the GX skill evolution bar.

Declarations: [proto.GXEvolutionBar](../../internal/proto/player_forms.go#L7).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendEvolutionBar (server/internal/world/evolution.go)](../../server/internal/world/evolution.go#L57)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L871), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L122)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendEvolutionBar — server/internal/world/evolution.go</summary>

[Source definition](../../server/internal/world/evolution.go#L57)

**Field operations in source order** — `w.U32(s.evolutionGrant)` → `w.U16(id)` → `w.U8(reach)` → `w.U32(total)` → `w.U32(left)`.

```go
func (s *Session) sendEvolutionBar() {
	w := packet.New(packet.Opcode(proto.GXEvolutionBar))
	w.U32(s.evolutionGrant)
	for _, a := range s.evolutionActions {
		var id uint16
		var reach uint8
		var total, left uint32
		if a.skill != nil {
			id, reach = a.skill.SkillID, a.skill.AttackRange
			total = uint32(a.skill.ResetTimeSeconds) * 1000
			left = uint32(max(time.Until(s.evolutionReadyAt[id]).Milliseconds(), 0))
		}
		w.U16(id)
		w.U8(reach)
		w.U32(total)
		w.U32(left)
	}
	s.send(w.MustFinish(), "temporary monster skills")
}
```

</details>

<details><summary>DecodeEvolutionBar — internal/proto/player_forms.go</summary>

[Source definition](../../internal/proto/player_forms.go#L96)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()` → `r.U32()` → `r.U32()`.

```go
func DecodeEvolutionBar(p []byte) (v EvolutionBar, err error) {
	if len(p) != 28 {
		return v, fmt.Errorf("invalid evolution bar length")
	}
	r := NewReader(p)
	v.Generation = r.U32()
	for i := range v.Actions {
		a := &v.Actions[i]
		a.Skill, a.Range, a.CooldownMS, a.LeftMS = r.U16(), r.U8(), r.U32(), r.U32()
	}
	return v, r.Err()
}
```

```go
type EvolutionBar struct {
	Generation uint32
	Actions    [2]EvolutionAction
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:871</summary>

[Source branch](../../internal/game/state.go#L871)

```go
case proto.GXEvolutionBar:
		bar, err := proto.DecodeEvolutionBar(p)
		if err != nil {
			return fail(err)
		}
		s.Evolution = bar
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:122</summary>

[Source branch](../../internal/app/world_packets.go#L122)

```go
if ev.Op == proto.GXEvolutionBar {
		a.confirmEvolutionBar()
	}
```

</details>

## Opcode 7f23

**`0x7F23` — GXEvolutionCast**

Requests the cast of a GX evolution skill.

Declarations: [proto.GXEvolutionCast](../../internal/proto/player_forms.go#L8).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L31)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [updateActionApproach (internal/app/action_approach.go)](../../internal/app/action_approach.go#L106), [updateActionApproach (internal/app/action_approach.go)](../../internal/app/action_approach.go#L179), [updateLandingAction (internal/app/attack_movement.go)](../../internal/app/attack_movement.go#L75)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>EvolutionCastPacket — internal/proto/player_forms.go</summary>

[Source definition](../../internal/proto/player_forms.go#L109)

**Field operations in source order** — `w.U32(generation)` → `w.U8(cell)` → `w.U32(target)`.

```go
func EvolutionCastPacket(generation uint32, cell uint8, target uint32) []byte {
	w := NewWriter(GXEvolutionCast)
	w.U32(generation)
	w.U8(cell)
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

<details><summary>SkillForm — internal/proto/player_forms.go</summary>

[Source definition](../../internal/proto/player_forms.go#L21)

```go
func SkillForm(effect uint8, detail, change uint16) PlayerFormKind {
	if detail != 90 {
		return FormNone
	}
	if effect == 3 && change == 101 {
		return FormDegeneration
	}
	if effect != 4 {
		return FormNone
	}
	switch change {
	case 100:
		return FormDisguise
	case 102:
		return FormMonsterCopy
	case 10, 11, 12:
		return FormEvolution
	default:
		return FormNone
	}
}
```

```go
type PlayerFormKind uint8
```

</details>

<details><summary>SupportsRaidSkillTarget — internal/proto/skills.go</summary>

[Source definition](../../internal/proto/skills.go#L9)

```go
func SupportsRaidSkillTarget(effect uint8) bool { return effect == 2 || effect == 4 }
```

</details>

<details><summary>handleEvolutionCast — server/internal/world/evolution.go</summary>

[Source definition](../../server/internal/world/evolution.go#L85)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U32()`.

```go
func (s *Session) handleEvolutionCast(p []byte) {
	if len(p) != 11 || s.char == nil || s.dead || s.ridingVehicle() || s.cast != nil || s.cannotAct() {
		return
	}
	r := proto.NewReader(p)
	generation, cell, target := r.U32(), r.U8(), r.U32()
	def := s.evolutionSkill(generation, cell)
	if def == nil {
		return
	}
	op := packet.Opcode(packet.SkillUse)
	if def.TypeEffect == typeEffectHeal || def.TypeEffect == typeEffectBuff || def.TargetType == targetTypeEnemiesNearCaster {
		if def.TypeEffect == typeEffectHeal {
			// A monster heals itself, regardless of the currently selected enemy.
			target = s.char.ID
		}
		op = packet.SkillUseNoTarget
	} else if p := FindPlayerByID(target); p != nil {
		op = packet.SkillUseNoTarget
	}
	s.cancelMove()
	s.cancelVehicleCast()
	s.cancelTravelCast()
	s.beginSkill(op, db.CharacterSkill{SkillID: def.SkillID, Level: def.SkillLevel, Number: cell}, def, target, generation, nil)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:31</summary>

[Source branch](../../server/internal/world/dispatch.go#L31)

```go
case packet.Opcode(proto.GXEvolutionCast):
		s.handleEvolutionCast(p)
```

</details>

<details><summary>updateActionApproach — internal/app/action_approach.go:106</summary>

[Source branch](../../internal/app/action_approach.go#L106)

```go
if proto.Op(v.approachSkill) == proto.GXEvolutionCast {
				def, ok = a.evolutionCastDefinition(v.approachSkill)
			}
```

</details>

<details><summary>updateActionApproach — internal/app/action_approach.go:179</summary>

[Source branch](../../internal/app/action_approach.go#L179)

```go
if proto.Op(packet) == proto.GXEvolutionCast {
			if def, ok := a.evolutionCastDefinition(packet); ok && a.validSkillTarget(def, id) && a.skillResourcesAvailable(def) {
				return a.sendEvolutionCast(packet, id)
			}
			return true
		}
```

</details>

<details><summary>updateLandingAction — internal/app/attack_movement.go:75</summary>

[Source branch](../../internal/app/attack_movement.go#L75)

```go
if proto.Op(q.packet) == proto.GXEvolutionCast {
		v.landingAction = landingAction{}
		if d, ok := a.evolutionCastDefinition(q.packet); ok && a.validSkillTarget(d, q.target) && a.skillResourcesAvailable(d) &&
			!a.approachEvolutionCast(q.packet, q.target, d.AttackRange, d) {
			a.sendEvolutionCast(q.packet, q.target)
		}
		return
	}
```

</details>

## Opcode 7f24

**`0x7F24` — GXFirecracker**

Broadcasts a firecracker visual event.

Declarations: [proto.GXFirecracker](../../internal/proto/firecracker.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [useFirecracker (server/internal/world/firecracker.go)](../../server/internal/world/firecracker.go#L16)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L54)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>useFirecracker — server/internal/world/firecracker.go</summary>

[Source definition](../../server/internal/world/firecracker.go#L16)

**Field operations in source order** — `w.Bytes(payload[2:])`.

```go
func (s *Session) useFirecracker(index int, def *db.ItemDef) bool {
	ch := s.char
	variant := proto.FirecrackerVariant(def.Type, def.TypeID)
	if variant == 0 || s.dead || ch.CurrentHP == 0 {
		return false
	}
	now := time.Now()
	delay := cooldownForReqIg(def.ReqIg)
	if delay > 0 && now.Sub(s.itemCooldowns[def.ReqIg]) < delay {
		return false
	}
	item, err := s.consumeOne(index)
	if err != nil {
		s.logErr("consume firecracker", err)
		return false
	}
	if delay > 0 {
		if s.itemCooldowns == nil {
			s.itemCooldowns = make(map[uint8]time.Time)
		}
		s.itemCooldowns[def.ReqIg] = now
	}
	s.send(buildUseItemResult(ch.ID, &item), "0x050A firecracker used")
	payload := proto.FirecrackerPacket(proto.Firecracker{Variant: variant, X: ch.PosX, Y: ch.PosY, Z: ch.PosZ, Name: ch.Name})
	w := packet.New(packet.Opcode(proto.GXFirecracker))
	w.Bytes(payload[2:])
	frame := w.MustFinish()
	s.send(frame, "local firecracker")
	for _, viewer := range PlayersNearExcluding(ch.MapID, ch.ID, ch.PosX, ch.PosZ, firecrackerRadius) {
		viewer.Send(frame, "local firecracker")
	}
	return true
}
```

</details>

<details><summary>FirecrackerPacket — internal/proto/firecracker.go</summary>

[Source definition](../../internal/proto/firecracker.go#L32)

**Field operations in source order** — `w.U8(v.Variant)` → `w.F32(v.X)` → `w.F32(v.Y)` → `w.F32(v.Z)` → `w.Text(v.Name)`.

```go
func FirecrackerPacket(v Firecracker) []byte {
	w := NewWriter(GXFirecracker)
	w.U8(v.Variant)
	w.F32(v.X)
	w.F32(v.Y)
	w.F32(v.Z)
	w.Text(v.Name)
	return w.Bytes()
}
```

```go
type Firecracker struct {
	Variant uint8
	X, Y, Z float32
	Name    string
}
```

</details>

<details><summary>DecodeFirecracker — internal/proto/firecracker.go</summary>

[Source definition](../../internal/proto/firecracker.go#L42)

**Field operations in source order** — `r.U8()` → `r.F32()` → `r.F32()` → `r.F32()` → `r.Text()`.

```go
func DecodeFirecracker(p []byte) (Firecracker, error) {
	r := NewReader(p)
	v := Firecracker{Variant: r.U8(), X: r.F32(), Y: r.F32(), Z: r.F32(), Name: r.Text()}
	if Op(p) != GXFirecracker || r.Err() != nil || r.Remaining() != 0 || p[len(p)-1] != 0 ||
		v.Variant < 1 || v.Variant > 4 || strings.TrimSpace(v.Name) == "" {
		return Firecracker{}, fmt.Errorf("invalid firecracker event")
	}
	for _, coordinate := range []float32{v.X, v.Y, v.Z} {
		if math.IsNaN(float64(coordinate)) || math.IsInf(float64(coordinate), 0) {
			return Firecracker{}, fmt.Errorf("invalid firecracker position")
		}
	}
	return v, nil
}
```

</details>

### Dispatch and client processing

<details><summary>applyWorldPacket — internal/app/world_packets.go:54</summary>

[Source branch](../../internal/app/world_packets.go#L54)

```go
if proto.Op(p) == proto.GXFirecracker {
		a.confirmedFirecracker(p)
		return
	}
```

</details>

## Opcode 7f25

**`0x7F25` — GXPlayerFeedback**

Delivers a presentation event for a visible character, such as level feedback. The client looks up the character by ID and plays the corresponding feedback.

Declarations: [proto.GXPlayerFeedback](../../internal/proto/player_feedback.go#L6).

Source notes: GXPlayerFeedback carries a presentation event for an already visible player.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendPlayerFeedback (server/internal/world/player_feedback.go)](../../server/internal/world/player_feedback.go#L8)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L48)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendPlayerFeedback — server/internal/world/player_feedback.go</summary>

[Source definition](../../server/internal/world/player_feedback.go#L8)

**Field operations in source order** — `w.Bytes(p[2:])`.

```go
func (s *Session) sendPlayerFeedback(kind uint8) {
	p := proto.PlayerFeedbackPacket(s.char.ID, kind)
	w := packet.New(packet.Opcode(proto.GXPlayerFeedback))
	w.Bytes(p[2:])
	frame := w.MustFinish()
	if kind == proto.PlayerLevelFeedback {
		s.send(frame, "GX level feedback")
	}
	s.sendToViewers(frame, "GX player feedback")
}
```

</details>

<details><summary>PlayerFeedbackPacket — internal/proto/player_feedback.go</summary>

[Source definition](../../internal/proto/player_feedback.go#L14)

**Field operations in source order** — `w.U32(id)` → `w.U8(kind)`.

```go
func PlayerFeedbackPacket(id uint32, kind uint8) []byte {
	w := NewWriter(GXPlayerFeedback)
	w.U32(id)
	w.U8(kind)
	return w.Bytes()
}
```

</details>

<details><summary>DecodePlayerFeedback — internal/proto/player_feedback.go</summary>

[Source definition](../../internal/proto/player_feedback.go#L21)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodePlayerFeedback(p []byte) (id uint32, kind uint8, err error) {
	r := NewReader(p)
	id, kind = r.U32(), r.U8()
	if Op(p) != GXPlayerFeedback || r.Err() != nil || r.Remaining() != 0 ||
		id == 0 || (kind != PlayerSpawnFeedback && kind != PlayerSkillFeedback && kind != PlayerLevelFeedback) {
		err = fmt.Errorf("invalid player feedback")
	}
	return
}
```

</details>

### Dispatch and client processing

<details><summary>applyWorldPacket — internal/app/world_packets.go:48</summary>

[Source branch](../../internal/app/world_packets.go#L48)

```go
if proto.Op(p) == proto.GXPlayerFeedback {
		if id, kind, err := proto.DecodePlayerFeedback(p); err == nil && a.state != nil && (id != a.state.SelfID || kind == proto.PlayerLevelFeedback) {
			a.queuePlayerFeedback(id, kind)
		}
		return
	}
```

</details>

## Opcode 7f26

**`0x7F26` — GXOxygen**

Updates underwater oxygen state.

Declarations: [proto.GXOxygen](../../internal/proto/oxygen.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendOxygen (server/internal/world/oxygen.go)](../../server/internal/world/oxygen.go#L19)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L912), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L117)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendOxygen — server/internal/world/oxygen.go</summary>

[Source definition](../../server/internal/world/oxygen.go#L19)

**Field operations in source order** — `w.Bytes(proto.OxygenPacket(status)[2:])`.

```go
func (s *Session) sendOxygen() {
	b := &s.oxygen
	status := proto.OxygenStatus{Phase: b.phase, RemainingMS: uint16(b.remaining.Milliseconds())}
	w := packet.New(packet.Opcode(proto.GXOxygen))
	w.Bytes(proto.OxygenPacket(status)[2:])
	s.send(w.MustFinish(), "GX oxygen")
}
```

</details>

<details><summary>OxygenPacket — internal/proto/oxygen.go</summary>

[Source definition](../../internal/proto/oxygen.go#L32)

**Field operations in source order** — `w.U8(uint8(v.Phase))` → `w.U16(v.RemainingMS)`.

```go
func OxygenPacket(v OxygenStatus) []byte {
	w := NewWriter(GXOxygen)
	w.U8(uint8(v.Phase))
	w.U16(v.RemainingMS)
	return w.Bytes()
}
```

```go
type OxygenStatus struct {
	Phase       OxygenPhase
	RemainingMS uint16
}
```

</details>

<details><summary>DecodeOxygen — internal/proto/oxygen.go</summary>

[Source definition](../../internal/proto/oxygen.go#L39)

**Field operations in source order** — `r.U8()` → `r.U16()`.

```go
func DecodeOxygen(p []byte) (OxygenStatus, error) {
	r := NewReader(p)
	v := OxygenStatus{Phase: OxygenPhase(r.U8()), RemainingMS: r.U16()}
	if Op(p) != GXOxygen || r.Err() != nil || r.Remaining() != 0 ||
		v.Phase > OxygenRefilling || v.RemainingMS > uint16(OxygenCapacity.Milliseconds()) ||
		v.Phase == OxygenHidden && v.RemainingMS != 0 {
		return OxygenStatus{}, fmt.Errorf("invalid oxygen status")
	}
	return v, nil
}
```

```go
type OxygenPhase uint8
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:912</summary>

[Source branch](../../internal/game/state.go#L912)

```go
case proto.GXOxygen:
		status, err := proto.DecodeOxygen(p)
		if err != nil {
			return fail(err)
		}
		s.Oxygen = status
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:117</summary>

[Source branch](../../internal/app/world_packets.go#L117)

```go
if ev.Op == proto.GXOxygen {
		a.oxygenAt = a.clock
		return
	}
```

</details>

## Opcode 7f27

**`0x7F27` — GXDrowningDamage**

Reports authoritative drowning damage to the player and viewers. The body contains the character ID and applied damage as two little-endian uint32 values.

Declarations: [proto.GXDrowningDamage](../../internal/proto/oxygen.go#L10).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyEnvironmentalDamage (server/internal/world/fall_damage.go)](../../server/internal/world/fall_damage.go#L27)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L918), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L43), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L117)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyEnvironmentalDamage — server/internal/world/fall_damage.go</summary>

[Source definition](../../server/internal/world/fall_damage.go#L27)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U32(damage)` → `notice.U32(s.char.ID)`.

```go
func (s *Session) applyEnvironmentalDamage(amount uint32, opcode proto.Opcode, cause string) {
	// Environmental damage ignores GM immunity: "attack on" never stops drowning.
	if s.char == nil || s.dead {
		return
	}
	damage := min(s.char.CurrentHP, amount)
	if damage == 0 {
		return
	}
	s.cancelTravelCast()
	s.commitMovement()
	s.cancelMove()
	s.breakStealth()
	s.char.CurrentHP = satSub(s.char.CurrentHP, damage)
	s.persist()
	w := packet.New(packet.Opcode(opcode))
	w.U32(s.char.ID)
	w.U32(damage)
	frame := w.MustFinish()
	s.send(frame, "GX "+cause+" damage")
	s.sendToViewers(frame, "GX "+cause+" damage (view)")
	current := s.stats()
	s.send(buildCurrentHitpoints(&current), "current hp after "+cause)
	if current.CurrentHP > 0 {
		s.wake()
		return
	}
	s.damageLedger = nil
	state, death := buildCharacterDeathState(s.char.ID), buildCharacterDeath(s.char.ID, deathTypeMob, 0)
	s.send(state, cause+" death state")
	s.send(death, cause+" death")
	s.sendToViewers(state, cause+" death state (view)")
	s.sendToViewers(death, cause+" death (view)")
	if s.player != nil {
		s.player.SetAlive(false)
		duelLeave(s.player, 3, true)
		guildDuelLeave(s.player, nil, 3)
	}
	s.dead, s.autoAttack, s.cast = true, false, nil
	s.clearBuffsOnDeath()
	// Environmental deaths grant no PvP credit, item or XP loss.
	s.deathLoss = -1
	if opcode == proto.GXDrowningDamage {
		notice := packet.New(packet.Opcode(proto.GXDrowningDeath))
		notice.U32(s.char.ID)
		frame := notice.MustFinish()
		s.send(frame, "GX drowning death")
		s.sendToViewers(frame, "GX drowning death (view)")
	}
}
```

</details>

<details><summary>DecodeDrowningDamage — internal/proto/oxygen.go</summary>

[Source definition](../../internal/proto/oxygen.go#L50)

```go
func DecodeDrowningDamage(p []byte) (EnvironmentalDamage, error) {
	return decodeEnvironmentalDamage(p, "drowning")
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:918</summary>

[Source branch](../../internal/game/state.go#L918)

```go
case proto.GXDrowningDamage:
		result, err := proto.DecodeDrowningDamage(p)
		if err != nil {
			return fail(err)
		}
		s.LastDrowningDamage = result
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:43</summary>

[Source branch](../../internal/app/combat_animation.go#L43)

```go
case proto.GXDrowningDamage:
		r := a.state.LastDrowningDamage
		a.showCombatNumberAmount(r.Target, r.Amount, false, false, combatDamage)
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:117</summary>

[Source branch](../../internal/app/system_chat.go#L117)

```go
case proto.GXDrowningDamage:
		r := s.LastDrowningDamage
		if r.Target == s.SelfID {
			a.combatMessage(1, 12372, map[string]string{"v": number(r.Amount)})
		}
```

</details>

## Opcode 7f28

**`0x7F28` — GXPartyAssist**

Publishes a selected target or asks for a party member's selection using an action byte and a 32-bit ID. The server verifies group and visibility rules and replies with the ally and target IDs.

Declarations: [proto.GXPartyAssist](../../internal/proto/party_assist.go#L4).

Source notes: GXPartyAssist shares selected targets with nearby members of the same group.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L33)

**S→C serializers:** [handlePartyAssist (server/internal/world/party_assist.go)](../../server/internal/world/party_assist.go#L8)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L44)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handlePartyAssist — server/internal/world/party_assist.go</summary>

[Source definition](../../server/internal/world/party_assist.go#L8)

**Field operations in source order** — `r.U8()` → `r.U32()` → `reply.U32(id)` → `reply.U32(target)`.

```go
func (s *Session) handlePartyAssist(frame []byte) {
	me := s.player
	if me == nil || len(frame) != 7 || !me.IsAlive() {
		return
	}
	r := proto.NewReader(frame)
	action, id := r.U8(), r.U32()
	switch action {
	case proto.PartyAssistSelection:
		if id != 0 && !me.knowsAssistTarget(id) {
			id = 0
		}
		me.mu.Lock()
		me.assistTarget = id
		me.mu.Unlock()
	case proto.PartyAssistRequest:
		ally := FindPlayerByID(id)
		if ally == nil || ally == me || !ally.IsAlive() || !samePartyIDs(me.CharacterID, id) ||
			!me.knows(viewUser, id) || !me.canSee(ally) {
			return
		}
		ally.mu.Lock()
		target, sameMap := ally.assistTarget, ally.mapID == s.char.MapID
		ally.mu.Unlock()
		if sameMap && (target == 0 || ally.knowsAssistTarget(target) && me.knowsAssistTarget(target)) {
			reply := packet.New(packet.Opcode(proto.GXPartyAssist))
			reply.U32(id)
			reply.U32(target)
			s.send(reply.MustFinish(), "GX party assist")
		}
	}
}
```

</details>

<details><summary>PartyAssistPacket — internal/proto/party_assist.go</summary>

[Source definition](../../internal/proto/party_assist.go#L11)

**Field operations in source order** — `w.U8(action)` → `w.U32(id)`.

```go
func PartyAssistPacket(action uint8, id uint32) []byte {
	w := NewWriter(GXPartyAssist)
	w.U8(action)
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

<details><summary>dispatch — server/internal/world/dispatch.go:33</summary>

[Source branch](../../server/internal/world/dispatch.go#L33)

```go
case packet.Opcode(proto.GXPartyAssist):
		s.handlePartyAssist(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:44</summary>

[Source branch](../../internal/app/world_packets.go#L44)

```go
if proto.Op(p) == proto.GXPartyAssist {
		a.confirmPartyAssist(p)
		return
	}
```

</details>

## Opcode 7f29

**`0x7F29` — GXGMModes**

Sends a GM their own character ID and active mode flags for the client GM controls.

Declarations: [proto.GXGMModes](../../internal/proto/gm.go#L39).

Source notes: GXGMModes tells a GM's own client which modes are active: self ID:u32, concealed:u8 (/char on), immune:u8 (/attack on), turbo:u8. Every byte is 0 or 1 and the modes require GM. Sent on entry and after every change.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendGMModes (server/internal/world/gm.go)](../../server/internal/world/gm.go#L43)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1289)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendGMModes — server/internal/world/gm.go</summary>

[Source definition](../../server/internal/world/gm.go#L43)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U8(b(s.gmConcealed))` → `w.U8(b(s.gmImmune))` → `w.U8(b(s.turboActive()))`.

```go
func (s *Session) sendGMModes() {
	if s.char == nil || !s.isAdmin {
		return
	}
	b := func(v bool) uint8 {
		if v {
			return 1
		}
		return 0
	}
	w := packet.New(gxGMModes)
	w.U32(s.char.ID)
	w.U8(b(s.gmConcealed))
	w.U8(b(s.gmImmune))
	w.U8(b(s.turboActive()))
	s.send(w.MustFinish(), "GX GM modes")
}
```

</details>

<details><summary>DecodeGMModes — internal/proto/gm.go</summary>

[Source definition](../../internal/proto/gm.go#L46)

**Field operations in source order** — `binary.LittleEndian.Uint32(p[2:6])`.

```go
func DecodeGMModes(p []byte) (GMModes, error) {
	if len(p) != 9 || p[6] > 1 || p[7] > 1 || p[8] > 1 {
		return GMModes{}, fmt.Errorf("invalid GX GM modes")
	}
	return GMModes{ID: binary.LittleEndian.Uint32(p[2:6]), Concealed: p[6] == 1, Immune: p[7] == 1, Turbo: p[8] == 1}, nil
}
```

```go
type GMModes struct {
	ID                       uint32
	Concealed, Immune, Turbo bool
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:1289</summary>

[Source branch](../../internal/game/state.go#L1289)

```go
case proto.GXGMModes:
		m, err := proto.DecodeGMModes(p)
		if err != nil {
			return fail(err)
		}
		if m.ID == s.SelfID && s.Self.IsGM {
			s.GMConcealed, s.GMImmune, s.GMTurbo = m.Concealed, m.Immune, m.Turbo
		}
```

</details>

## Opcode 7f2a

**`0x7F2A` — GXDrowningDeath**

Announces a drowning death.

Declarations: [proto.GXDrowningDeath](../../internal/proto/oxygen.go#L11).

Source notes: target u32: the target died of drowning

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [applyEnvironmentalDamage (server/internal/world/fall_damage.go)](../../server/internal/world/fall_damage.go#L27)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L924), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L122)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>applyEnvironmentalDamage — server/internal/world/fall_damage.go</summary>

[Source definition](../../server/internal/world/fall_damage.go#L27)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U32(damage)` → `notice.U32(s.char.ID)`.

```go
func (s *Session) applyEnvironmentalDamage(amount uint32, opcode proto.Opcode, cause string) {
	// Environmental damage ignores GM immunity: "attack on" never stops drowning.
	if s.char == nil || s.dead {
		return
	}
	damage := min(s.char.CurrentHP, amount)
	if damage == 0 {
		return
	}
	s.cancelTravelCast()
	s.commitMovement()
	s.cancelMove()
	s.breakStealth()
	s.char.CurrentHP = satSub(s.char.CurrentHP, damage)
	s.persist()
	w := packet.New(packet.Opcode(opcode))
	w.U32(s.char.ID)
	w.U32(damage)
	frame := w.MustFinish()
	s.send(frame, "GX "+cause+" damage")
	s.sendToViewers(frame, "GX "+cause+" damage (view)")
	current := s.stats()
	s.send(buildCurrentHitpoints(&current), "current hp after "+cause)
	if current.CurrentHP > 0 {
		s.wake()
		return
	}
	s.damageLedger = nil
	state, death := buildCharacterDeathState(s.char.ID), buildCharacterDeath(s.char.ID, deathTypeMob, 0)
	s.send(state, cause+" death state")
	s.send(death, cause+" death")
	s.sendToViewers(state, cause+" death state (view)")
	s.sendToViewers(death, cause+" death (view)")
	if s.player != nil {
		s.player.SetAlive(false)
		duelLeave(s.player, 3, true)
		guildDuelLeave(s.player, nil, 3)
	}
	s.dead, s.autoAttack, s.cast = true, false, nil
	s.clearBuffsOnDeath()
	// Environmental deaths grant no PvP credit, item or XP loss.
	s.deathLoss = -1
	if opcode == proto.GXDrowningDamage {
		notice := packet.New(packet.Opcode(proto.GXDrowningDeath))
		notice.U32(s.char.ID)
		frame := notice.MustFinish()
		s.send(frame, "GX drowning death")
		s.sendToViewers(frame, "GX drowning death (view)")
	}
}
```

</details>

<details><summary>DecodeDrowningDeath — internal/proto/oxygen.go</summary>

[Source definition](../../internal/proto/oxygen.go#L55)

**Field operations in source order** — `r.U32()`.

```go
func DecodeDrowningDeath(p []byte) (uint32, error) {
	r := NewReader(p)
	id := r.U32()
	if Op(p) != GXDrowningDeath || r.Err() != nil || r.Remaining() != 0 {
		return 0, fmt.Errorf("invalid drowning death")
	}
	return id, nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:924</summary>

[Source branch](../../internal/game/state.go#L924)

```go
case proto.GXDrowningDeath:
		id, err := proto.DecodeDrowningDeath(p)
		if err != nil {
			return fail(err)
		}
		s.LastDrowningDeath = id
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:122</summary>

[Source branch](../../internal/app/system_chat.go#L122)

```go
case proto.GXDrowningDeath:
		if s.LastDrowningDeath == s.SelfID {
			a.systemMessage(1, 12373, nil)
		}
```

</details>

## Opcode 7f2b

**`0x7F2B` — GXEquipRefusal**

Identifies the item the server refused to equip, using one type byte and one item-ID byte. The client finds its local name and displays native SysMsg 229.

Declarations: [proto.GXEquipRefusal](../../internal/proto/inventory.go#L59).

Source notes: GXEquipRefusal identifies the item for native SysMsg 229.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildEquipRefusal (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L81)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L77)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildEquipRefusal — server/internal/world/inventory.go</summary>

[Source definition](../../server/internal/world/inventory.go#L81)

**Field operations in source order** — `w.U8(item.Type)` → `w.U8(item.TypeID)`.

```go
func buildEquipRefusal(item db.Item) []byte {
	w := packet.New(packet.Opcode(proto.GXEquipRefusal))
	w.U8(item.Type)
	w.U8(item.TypeID)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeEquipRefusal — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L61)

```go
func DecodeEquipRefusal(p []byte) (typ, id uint8, err error) {
	if len(p) != 4 || Op(p) != GXEquipRefusal || p[2] == 0 || p[3] == 0 {
		return 0, 0, fmt.Errorf("invalid equipment refusal")
	}
	return p[2], p[3], nil
}
```

</details>

### Dispatch and client processing

<details><summary>applyWorldPacket — internal/app/world_packets.go:77</summary>

[Source branch](../../internal/app/world_packets.go#L77)

```go
if proto.Op(p) == proto.GXEquipRefusal {
		if typ, id, err := proto.DecodeEquipRefusal(p); err == nil {
			if item := a.itemsItem(typ, id); item != nil {
				// EP5.4 0x4df4dd uses native SysMsg 229 in error chat style 17.
				a.systemMessage(17, 229, map[string]string{"i": item.Name})
			}
		}
		return
	}
```

</details>

## Opcode 7f2c

**`0x7F2C` — GXQuestMobs**

Sends quest-related monster marker data.

Declarations: [proto.GXQuestMobs](../../internal/proto/quest_mob_map.go#L9).

Source notes: GXQuestMobs supplies monster spawn locations without creating visible entities.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [questMobFrames (server/internal/world/quest_map.go)](../../server/internal/world/quest_map.go#L128)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L287)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>questMobFrames — server/internal/world/quest_map.go</summary>

[Source definition](../../server/internal/world/quest_map.go#L128)

**Field operations in source order** — `w.U16(mapID)` → `w.U8(flags)` → `w.U16(uint16(end - start))` → `w.U16(mob.MobID)` → `w.F32(mob.X)` → `w.F32(mob.Z)`.

```go
func (sh *mapShard) questMobFrames(mapID uint16) (uint64, [][]byte) {
	sh.mu.Lock()
	defer sh.mu.Unlock()
	revision := sh.questMobRevision.Load()
	if sh.questMobCatalog != nil {
		return revision, sh.questMobCatalog
	}
	catalog := sh.questMobSpawns
	if len(sh.questEventSpawns) > 0 {
		catalog = slices.Clone(catalog)
		for _, id := range slices.Sorted(maps.Keys(sh.questEventSpawns)) {
			catalog = append(catalog, sh.questEventSpawns[id])
		}
	}
	for start := 0; ; {
		end := min(start+proto.QuestMobChunkLimit, len(catalog))
		var flags uint8
		if start == 0 {
			flags |= proto.QuestNPCBegin
		}
		if end == len(catalog) {
			flags |= proto.QuestNPCEnd
		}
		w := packet.New(packet.Opcode(proto.GXQuestMobs))
		w.U16(mapID)
		w.U8(flags)
		w.U16(uint16(end - start))
		for _, mob := range catalog[start:end] {
			w.U16(mob.MobID)
			w.F32(mob.X)
			w.F32(mob.Z)
		}
		sh.questMobCatalog = append(sh.questMobCatalog, w.MustFinish())
		if end == len(catalog) {
			return revision, sh.questMobCatalog
		}
		start = end
	}
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:287</summary>

[Source branch](../../internal/game/state.go#L287)

```go
case proto.GXQuestMobs:
		if err := s.applyQuestMobs(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 7f2d

**`0x7F2D` — GXGuildHouseServices**

Supplies the guild house purchase price, upkeep, active flag and service list. GX sends it in response to the guild Etin query and when house state changes.

Declarations: [proto.GXGuildHouseServices](../../internal/proto/guild_house.go#L8).

Source notes: GXGuildHouseServices follows a GuildEtin request and updates on house changes.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [houseServicesPacket (server/internal/world/guildhouse.go)](../../server/internal/world/guildhouse.go#L319)

**Client receive paths:** [applyGuild (internal/game/guild.go)](../../internal/game/guild.go#L92), [Apply (internal/game/state.go)](../../internal/game/state.go#L636)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>houseServicesPacket — server/internal/world/guildhouse.go</summary>

[Source definition](../../server/internal/world/guildhouse.go#L319)

**Field operations in source order** — `w.U32(id)` → `w.U32(guildHouse.BuyMoney)` → `w.U32(upkeep)` → `w.U8(active)` → `w.U8(uint8(len(guildHouse.Services)))` → `w.U16(table.Type)` → `w.U8(uint8(level))` → `w.U16(table.Keep[level])` → `w.U16(nextCost)`.

```go
func (g *guild) houseServicesPacket() []byte {
	var id uint32
	upkeep, active := guildHouse.DefaultKeep, uint8(0)
	if g != nil {
		id = g.ID
		if g.BuyHouse != 0 {
			upkeep = g.KeepEtin
		}
		if g.houseEnabled() {
			active = 1
		}
	}
	w := packet.New(packet.Opcode(proto.GXGuildHouseServices))
	w.U32(id)
	w.U32(guildHouse.BuyMoney)
	w.U32(upkeep)
	w.U8(active)
	w.U8(uint8(len(guildHouse.Services)))
	for _, table := range guildHouse.Services {
		var level uint16
		if g != nil {
			level = min(g.npcLevel(table.Type), uint16(table.Max))
		}
		var nextCost uint16
		if level < uint16(table.Max) {
			nextCost = table.Cost[level+1]
		}
		w.U16(table.Type)
		w.U8(uint8(level))
		w.U16(table.Keep[level])
		w.U16(nextCost)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeGuildHouseServices — internal/proto/guild_house.go</summary>

[Source definition](../../internal/proto/guild_house.go#L25)

**Field operations in source order** — `r.U32()` → `r.U32()` → `r.U32()` → `r.Bool()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U16()` → `r.U16()`.

```go
func DecodeGuildHouseServices(p []byte) (GuildHouseServices, error) {
	r := NewReader(p)
	v := GuildHouseServices{GuildID: r.U32(), BuyGold: r.U32(), Upkeep: r.U32(), Active: r.Bool()}
	n := int(r.U8())
	if n > r.Remaining()/7 {
		return GuildHouseServices{}, ErrShort
	}
	v.Rows = make([]GuildHouseService, n)
	for i := range v.Rows {
		v.Rows[i] = GuildHouseService{Type: r.U16(), Level: r.U8(), Upkeep: r.U16(), NextCost: r.U16()}
	}
	return v, r.Err()
}
```

```go
type GuildHouseServices struct {
	GuildID uint32
	BuyGold uint32
	Upkeep  uint32
	Active  bool
	Rows    []GuildHouseService
}
```

```go
type GuildHouseService struct {
	Type     uint16
	Level    uint8
	Upkeep   uint16
	NextCost uint16 // zero when the next level is unavailable
}
```

</details>

### Dispatch and client processing

<details><summary>applyGuild — internal/game/guild.go:92</summary>

[Source branch](../../internal/game/guild.go#L92)

```go
case proto.GXGuildHouseServices:
		v, err := proto.DecodeGuildHouseServices(p)
		if err != nil {
			return err
		}
		if v.GuildID == g.ID {
			g.HouseServices = &v
		}
```

</details>

<details><summary>Apply — internal/game/state.go:636</summary>

[Source branch](../../internal/game/state.go#L636)

```go
case proto.GuildListBegin, proto.GuildListEnd, proto.GuildList, proto.GuildNew, proto.GuildDisbanded, proto.GuildOnlineList, proto.GuildOfflineList, proto.GuildMemberAdded, proto.GuildApplicantList, proto.GuildApplicant, proto.GuildApplicantRemoved, proto.GuildApply, proto.GuildStatus, proto.GuildJoinResult, proto.GuildCreate, proto.GuildCreateAgree, proto.GuildCreateFailed, proto.GuildLeave, proto.GuildDisband, proto.GuildDisbandAgree, proto.GuildExpel, proto.GuildBankList, proto.GuildBankPlaced, proto.GuildBankTaken, proto.GuildBankResult, proto.GuildRankingNotice, proto.GuildRankingPoints, proto.GuildRankingList, proto.GuildEtin, proto.GuildRemark, proto.GuildNpcList, proto.GuildNpcUpgrade, proto.GuildHouseBuy, proto.GuildHouseKeepEtin, proto.GuildDonate, proto.GXGuildHouseServices:
		if err := s.applyGuild(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 7f2e

**`0x7F2E` — GXAPCardCredit**

Reports the AP credited by a completed merchant sale of AP cards as a little-endian uint32. The client shows the amount in green using SysMsg 12385.

Declarations: [proto.GXAPCardCredit](../../internal/proto/mall.go#L6).

Source notes: GXAPCardCredit reports the points credited by a completed merchant sale as a u32.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildAPCardCredit (server/internal/world/warehouse.go)](../../server/internal/world/warehouse.go#L349)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L845), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L115)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildAPCardCredit — server/internal/world/warehouse.go</summary>

[Source definition](../../server/internal/world/warehouse.go#L349)

**Field operations in source order** — `w.U32(credit)`.

```go
func buildAPCardCredit(credit uint32) []byte {
	w := packet.New(packet.Opcode(proto.GXAPCardCredit))
	w.U32(credit)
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

<details><summary>Apply — internal/game/state.go:845</summary>

[Source branch](../../internal/game/state.go#L845)

```go
case proto.GXAPCardCredit:
		r := proto.NewReader(p)
		credit := r.U32()
		if r.Err() != nil || r.Remaining() != 0 || credit == 0 {
			return fail(fmt.Errorf("invalid AP card credit"))
		}
		s.LastAPCardCredit = credit
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:115</summary>

[Source branch](../../internal/app/system_chat.go#L115)

```go
case proto.GXAPCardCredit:
		a.systemMessage(4, 12385, map[string]string{"v": number(s.LastAPCardCredit)})
```

</details>

## Opcode 7f2f

**`0x7F2F` — GXGiftClaimRefusal**

Reports a refused gift-box claim with two uint8 values for the slot and reason. Reason 1 means the bags are full. Reason 2 means the gift could not be claimed. The gift and inventory remain unchanged.

Declarations: [proto.GXGiftClaimRefusal](../../internal/proto/mall.go#L9).

Source notes: GXGiftClaimRefusal reports why World could not claim a gift-box slot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L76)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L76), [Apply (internal/game/state.go)](../../internal/game/state.go#L658), [confirmedMall (internal/app/mall.go)](../../internal/app/mall.go#L37)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L76)

**Field operations in source order** — `w.Bytes(b)`.

```go
func tradePacket(op packet.Opcode, b ...byte) []byte {
	w := packet.New(op)
	w.Bytes(b)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeGiftClaimRefusal — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L117)

```go
func DecodeGiftClaimRefusal(p []byte) (slot, reason uint8, err error) {
	if len(p) != 4 || Op(p) != GXGiftClaimRefusal || p[2] >= 240 {
		return 0, 0, fmt.Errorf("mall: invalid gift claim refusal")
	}
	switch p[3] {
	case GiftClaimInventoryFull, GiftClaimUnavailable:
		return p[2], p[3], nil
	default:
		return 0, 0, fmt.Errorf("mall: unknown gift claim refusal reason %d", p[3])
	}
}
```

</details>

### Dispatch and client processing

<details><summary>applyMall — internal/game/mall.go:76</summary>

[Source branch](../../internal/game/mall.go#L76)

```go
case proto.GXGiftClaimRefusal:
		_, _, err := proto.DecodeGiftClaimRefusal(p)
		return err
```

</details>

<details><summary>Apply — internal/game/state.go:658</summary>

[Source branch](../../internal/game/state.go#L658)

```go
case proto.CashPoint, proto.PointBuy, proto.PointGiftSend, proto.PointStoredItemList, proto.PointStoredItemGet, proto.GXGiftClaimRefusal:
		if err := s.applyMall(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedMall — internal/app/mall.go:37</summary>

[Source branch](../../internal/app/mall.go#L37)

```go
case proto.GXGiftClaimRefusal:
		slot, reason, err := proto.DecodeGiftClaimRefusal(packet)
		if err != nil || a.mall.pending != proto.PointStoredItemGet || a.mall.claimSlot != slot {
			return
		}
		a.mall.pending = 0
		if reason == proto.GiftClaimInventoryFull {
			a.questMessageID(12352)
		} else {
			a.questMessageID(12361)
		}
```

</details>
