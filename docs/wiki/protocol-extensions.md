# Protocol: GX protocol extensions

> Generated from Go source by the local server reference tool.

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
| [`0x7F28`](#opcode-7f28) | GXPartyAssist |
| [`0x7F29`](#opcode-7f29) | GXGMModes |
| [`0x7F2B`](#opcode-7f2b) | GXEquipRefusal |
| [`0x7F2C`](#opcode-7f2c) | GXQuestMobs |
| [`0x7F2D`](#opcode-7f2d) | GXGuildHouseServices |
| [`0x7F2E`](#opcode-7f2e) | GXAPCardCredit |
| [`0x7F2F`](#opcode-7f2f) | GXGiftClaimRefusal |
| [`0x7F30`](#opcode-7f30) | GXMobElement |
| [`0x7F31`](#opcode-7f31) | GXCompulsion |
| [`0x7F32`](#opcode-7f32) | GXForcedTarget |
| [`0x7F33`](#opcode-7f33) | GXLoading |
| [`0x7F34`](#opcode-7f34) | GXSelectEnchants |
| [`0x7F35`](#opcode-7f35) | GXMallHistory |

## Opcode 7f01

**`0x7F01` — GXGMState**

Sends the GM state used by the GX client.

Declarations: [proto.GXGMState](../../internal/proto/gm.go#L11).

Source notes: GXGMState is a GX-only server response: self ID:u32, GM:u8, turbo:u8, message byte length:u16, UTF-8 message. Map teleport requests use GXGMMapTeleport; other requests use chat commands.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [gmReply (server/internal/world/gm.go)](../../server/internal/world/gm.go#L22)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1334)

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

<details><summary>Apply — internal/game/state.go:1334</summary>

[Source branch](../../internal/game/state.go#L1334)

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

**S→C serializers:** [visibilityPacket (server/internal/world/visibility.go)](../../server/internal/world/visibility.go#L30)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1316)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>visibilityPacket — server/internal/world/visibility.go</summary>

[Source definition](../../server/internal/world/visibility.go#L30)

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

<details><summary>Apply — internal/game/state.go:1316</summary>

[Source branch](../../internal/game/state.go#L1316)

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

Declarations: [packet.GXForgeQuote](../../server/internal/packet/packet.go#L340), [proto.GXForgeQuote](../../internal/proto/forge_quote.go#L6).

Source notes: GXForgeQuote is a read-only preview; execution still validates live inventory.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L305)

**S→C serializers:** [handleForgeQuote (server/internal/world/forge_quote.go)](../../server/internal/world/forge_quote.go#L104)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L99)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleForgeQuote — server/internal/world/forge_quote.go</summary>

[Source definition](../../server/internal/world/forge_quote.go#L104)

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

<details><summary>dispatch — server/internal/world/dispatch.go:305</summary>

[Source branch](../../server/internal/world/dispatch.go#L305)

```go
case packet.GXForgeQuote:
		s.handleForgeQuote(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:99</summary>

[Source branch](../../internal/app/world_packets.go#L99)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L308)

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

<details><summary>Apply — internal/game/state.go:308</summary>

[Source branch](../../internal/game/state.go#L308)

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

Declarations: [proto.GXMobEnter](../../internal/proto/world.go#L273).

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

## Opcode 7f06

**`0x7F06` — GXMobMove**

Updates monster movement through GX's extended format.

Declarations: [proto.GXMobMove](../../internal/proto/world.go#L274).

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

## Opcode 7f07

**`0x7F07` — GXPhysicsClock**

Synchronizes the GX physics clock used for prediction.

Declarations: [proto.GXPhysicsClock](../../internal/proto/world.go#L271).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendPhysicsClock (server/internal/world/player_movement.go)](../../server/internal/world/player_movement.go#L330)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1306), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L245)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendPhysicsClock — server/internal/world/player_movement.go</summary>

[Source definition](../../server/internal/world/player_movement.go#L330)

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

<details><summary>Apply — internal/game/state.go:1306</summary>

[Source branch](../../internal/game/state.go#L1306)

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

<details><summary>confirmedPosition — internal/app/world_motion.go:245</summary>

[Source branch](../../internal/app/world_motion.go#L245)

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

**S→C serializers:** [correctMovement (server/internal/world/player_movement.go)](../../server/internal/world/player_movement.go#L145)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1296), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L274)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>correctMovement — server/internal/world/player_movement.go</summary>

[Source definition](../../server/internal/world/player_movement.go#L145)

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

<details><summary>Apply — internal/game/state.go:1296</summary>

[Source branch](../../internal/game/state.go#L1296)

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

<details><summary>confirmedPosition — internal/app/world_motion.go:274</summary>

[Source branch](../../internal/app/world_motion.go#L274)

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

Source notes: GXGMMapTeleport requests an exact map-image coordinate. The server authorizes X/Z.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L303)

**S→C serializers:** [sendFrameGMMapLanding (server/internal/world/gm_map.go)](../../server/internal/world/gm_map.go#L22)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendFrameGMMapLanding — server/internal/world/gm_map.go</summary>

[Source definition](../../server/internal/world/gm_map.go#L22)

**Field operations in source order** — `w.U32(at.ID)` → `w.U16(at.MapID)` → `w.F32(at.X)` → `w.F32(at.Y)` → `w.F32(at.Z)` → `w.U8(1)`.

```go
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
```

</details>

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

<details><summary>GMMapLandingPacket — internal/proto/gm_map.go</summary>

[Source definition](../../internal/proto/gm_map.go#L40)

**Field operations in source order** — `w.U32(at.ID)` → `w.U16(at.MapID)` → `w.F32(at.X)` → `w.F32(at.Y)` → `w.F32(at.Z)`.

```go
func GMMapLandingPacket(at MapPosition) []byte {
	w := NewWriter(GXGMMapTeleport)
	w.U32(at.ID)
	w.U16(at.MapID)
	w.F32(at.X)
	w.F32(at.Y)
	w.F32(at.Z)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeGMMapLanding — internal/proto/gm_map.go</summary>

[Source definition](../../internal/proto/gm_map.go#L50)

```go
func DecodeGMMapLanding(p []byte) (MapPosition, bool) {
	if len(p) != 20 || Op(p) != GXGMMapTeleport {
		return MapPosition{}, false
	}
	at, err := DecodeMapPosition(p)
	return at, err == nil
}
```

</details>

<details><summary>DecodeGMMapTeleport — internal/proto/gm_map.go</summary>

[Source definition](../../internal/proto/gm_map.go#L25)

**Field operations in source order** — `binary.LittleEndian.Uint16(p[2:4])` → `binary.LittleEndian.Uint32(p[4:8])` → `binary.LittleEndian.Uint32(p[8:12])`.

```go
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
```

</details>

<details><summary>handleGMMapTeleport — server/internal/world/gm_map.go</summary>

[Source definition](../../server/internal/world/gm_map.go#L78)

```go
func (s *Session) handleGMMapTeleport(p []byte) {
	if s.char == nil {
		return
	}
	if !s.isAdmin {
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
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:303</summary>

[Source branch](../../server/internal/world/dispatch.go#L303)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L293)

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

<details><summary>Apply — internal/game/state.go:293</summary>

[Source branch](../../internal/game/state.go#L293)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L270)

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

<details><summary>Apply — internal/game/state.go:270</summary>

[Source branch](../../internal/game/state.go#L270)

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

## Opcode 7f0d

**`0x7F0D` — GXLadder**

Requests a ladder action and synchronizes ladder state.

Declarations: [proto.GXLadder](../../internal/proto/ladder.go#L7).

Source notes: GXLadder is additive. Requests contain guide index + mode; notifications also identify the actor. Native movement positions and flags retain their layouts.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L37)

**S→C serializers:** [buildLadderState (server/internal/world/ladders.go)](../../server/internal/world/ladders.go#L21)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L954), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L262)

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

[Source definition](../../server/internal/world/ladders.go#L61)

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
		s.notifyLadder()
		return
	}
	if s.dead || s.compelled() || s.mounted || s.player != nil && s.player.IsSitting() || s.movementSpeed() == 0 ||
		!s.nearLadder(index, m.pos[0], m.pos[1], m.pos[2]) {
		m.ladder.Active = false
		s.notifyLadder()
		return
	}
	if !m.ladder.Active || m.ladder.Index != index {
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

<details><summary>dispatch — server/internal/world/dispatch.go:37</summary>

[Source branch](../../server/internal/world/dispatch.go#L37)

```go
case packet.Opcode(proto.GXLadder):
		s.handleLadder(p)
```

</details>

<details><summary>Apply — internal/game/state.go:954</summary>

[Source branch](../../internal/game/state.go#L954)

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

<details><summary>confirmedPosition — internal/app/world_motion.go:262</summary>

[Source branch](../../internal/app/world_motion.go#L262)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L948), [confirmedAnimation (internal/app/combat_animation.go)](../../internal/app/combat_animation.go#L81), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L22), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L55), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L98), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L260)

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

<details><summary>Apply — internal/game/state.go:948</summary>

[Source branch](../../internal/game/state.go#L948)

```go
case proto.GXSkillFailure:
		result, err := proto.DecodeSkillFailure(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillFailure = result
```

</details>

<details><summary>confirmedAnimation — internal/app/combat_animation.go:81</summary>

[Source branch](../../internal/app/combat_animation.go#L81)

```go
case proto.GXSkillFailure:
		r := a.state.LastSkillFailure
		if (r.Message == proto.MsgCannotUseSkill || r.Message == 12061) && a.state.LastCast.Source == a.state.SelfID &&
			a.state.LastCast.ID == r.Skill && v.self != nil {
			v.self.CancelCast()
		}
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:22</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L22)

```go
case proto.GXSkillFailure:
		a.finishSkillReservation(a.state.LastSkillFailure.Skill, true)
		if cast := a.revolver.cast; cast.deadline != 0 && cast.skill.ID == a.state.LastSkillFailure.Skill {
			a.revolver.cast = revolverCast{}
		}
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:55</summary>

[Source branch](../../internal/app/skill_effects.go#L55)

```go
case proto.GXSkillFailure:
		if a.state.LastSkillFailure.Message == 12061 && a.state.LastCast.Source == a.state.SelfID && a.state.LastSkillFailure.Skill == a.state.LastCast.ID {
			a.stopCastEffects(a.state.SelfID)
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

<details><summary>confirmedPosition — internal/app/world_motion.go:260</summary>

[Source branch](../../internal/app/world_motion.go#L260)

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

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L33)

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
	s.targetElementSent = [2]uint32{}
	s.effectWatchAt = time.Time{}
	s.effectWatchHash = [32]byte{}
	s.tickTargetEffects(time.Now())
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:33</summary>

[Source branch](../../server/internal/world/dispatch.go#L33)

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

**S→C serializers:** [buildVehicleState (server/internal/world/vehicle.go)](../../server/internal/world/vehicle.go#L380)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L458), [confirmedVehicle (internal/app/vehicle.go)](../../internal/app/vehicle.go#L58)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildVehicleState — server/internal/world/vehicle.go</summary>

[Source definition](../../server/internal/world/vehicle.go#L380)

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

<details><summary>Apply — internal/game/state.go:458</summary>

[Source branch](../../internal/game/state.go#L458)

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
					a.startMountAppearance(v, true)
				}
			}
			if v.State == proto.VehicleOff && previous.State >= proto.VehicleDriver {
				a.startMountAppearance(previous, false)
			}
			// Boarding as a passenger sounds like leaving (0x5626c0). A rider
			// that only now comes into view has no actor yet and stays quiet.
			if v.State == proto.VehiclePassenger && previous.State != v.State && (v.ID == a.state.SelfID || a.wv.actors[v.ID] != nil) {
				a.startMountAppearance(v, false)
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

**S→C serializers:** [buildSkillDash (server/internal/world/skill_dash.go)](../../server/internal/world/skill_dash.go#L81)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1290), [confirmedPosition (internal/app/world_motion.go)](../../internal/app/world_motion.go#L269)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSkillDash — server/internal/world/skill_dash.go</summary>

[Source definition](../../server/internal/world/skill_dash.go#L81)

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

<details><summary>Apply — internal/game/state.go:1290</summary>

[Source branch](../../internal/game/state.go#L1290)

```go
case proto.GXSkillDash:
		d, err := proto.DecodeSkillDash(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillDash = d
```

</details>

<details><summary>confirmedPosition — internal/app/world_motion.go:269</summary>

[Source branch](../../internal/app/world_motion.go#L269)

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

**C→S receive adapters:** [frame (server/cmd/gx_login/main.go)](../../server/cmd/gx_login/main.go#L226)

**S→C serializers:** [sendEnchantRules (server/internal/world/enchant_rules.go)](../../server/internal/world/enchant_rules.go#L68)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L287)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendEnchantRules — server/internal/world/enchant_rules.go</summary>

[Source definition](../../server/internal/world/enchant_rules.go#L68)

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
		return ErrCredentials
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

<details><summary>frame — server/cmd/gx_login/main.go:226</summary>

[Source branch](../../server/cmd/gx_login/main.go#L226)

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
			if err := c.write(loginReply(authwire.ResultRateLimited, 0, 11, [16]byte{}), "0xA102 login failed"); err != nil {
				return err
			}
			return fmt.Errorf("login rate exceeded")
		}
		password := secret // never logged
		c.log.Printf("GX Server Login request username=%q", username)
		c.sessionID = session.NewSessionID()
		login, err := db.TryGameLogin(username, password, c.sessionID, remote)
		if err != nil {
			c.log.Printf("GX Server Login database error: %v", err)
			return c.write(loginReply(authwire.ResultStorageError, 0, 11, [16]byte{}), "0xA102 login failed")
		}
		result, permission := db.LoginDecision(login)
		if login.Status == -1 {
			result = 1
		} // same public failure as an unknown account
		// The password matched: a block state without its own code is still a block.
		if login.Status >= 3 && login.Status <= 5 {
			result = 4
		}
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

<details><summary>Apply — internal/game/state.go:287</summary>

[Source branch](../../internal/game/state.go#L287)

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

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L84)

**S→C serializers:** [sendTeleportStone (server/internal/world/teleport_stone.go)](../../server/internal/world/teleport_stone.go#L51)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L242)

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

<details><summary>dispatch — server/internal/world/dispatch.go:84</summary>

[Source branch](../../server/internal/world/dispatch.go#L84)

```go
case packet.Opcode(proto.GXTeleportStone):
		s.handleTeleportStone(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:242</summary>

[Source branch](../../internal/app/world_packets.go#L242)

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

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L82)

**S→C serializers:** [summonResult (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L58), [publishSummonCast (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L65), [tickPartySummon (server/internal/world/summon_rune.go)](../../server/internal/world/summon_rune.go#L134)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L245)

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
	// A guild house only calls its own members, and a rune nobody can receive
	// is kept (0x48db57).
	house := ownGuildHouse(s.char.MapID, s.player)
	targets = slices.DeleteFunc(targets, func(p *ConnectedPlayer) bool {
		return !p.IsAlive() || p.Faction() != s.faction || house && !ownGuildHouse(s.char.MapID, p)
	})
	if len(targets) == 0 || !partyRunePlace(s.char.MapID, s.player) {
		s.summonResult("There are no party members to summon.")
		return
	}
	if !s.consumeCastItem(s.summonItem, "summon rune consumed") {
		s.summonResult("Unable to use the summon rune.")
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
	for _, p := range targets {
		p.mailMu.Lock()
		p.summonOffer = &offer
		p.mailMu.Unlock()
		_ = p.Send(frame, "party summon offer")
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

<details><summary>dispatch — server/internal/world/dispatch.go:82</summary>

[Source branch](../../server/internal/world/dispatch.go#L82)

```go
case packet.Opcode(proto.GXSummonRune):
		s.handleSummonRune(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:245</summary>

[Source branch](../../internal/app/world_packets.go#L245)

```go
if ev.Op == proto.GXSummonRune || ev.Op == proto.UserLeave {
		a.confirmedSummonRune(p)
	}
```

</details>

## Opcode 7f15

**`0x7F15` — GXPartyInviteName**

Requests a party invitation by character name using the GX form.

Declarations: [packet.GXPartyInviteName](../../server/internal/packet/packet.go#L343), [proto.GXPartyInviteName](../../internal/proto/party.go#L107).

Source notes: GXPartyInviteName is the global /party <name> invitation request. GXPartyInviteName is the GX /party <name> request: the party invitation of 0x0B09 without the proximity or same-map requirement. The target still receives the native 0x0B09 prompt.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L137)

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

[Source definition](../../server/internal/world/party.go#L348)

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

<details><summary>dispatch — server/internal/world/dispatch.go:137</summary>

[Source branch](../../server/internal/world/dispatch.go#L137)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L859), [confirmedSkills (internal/app/skill_cooldowns.go)](../../internal/app/skill_cooldowns.go#L45)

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

<details><summary>Apply — internal/game/state.go:859</summary>

[Source branch](../../internal/game/state.go#L859)

```go
case proto.GXSkillCooldown:
		result, err := proto.DecodeSkillCooldown(p)
		if err != nil {
			return fail(err)
		}
		s.LastSkillCooldown = result
```

</details>

<details><summary>confirmedSkills — internal/app/skill_cooldowns.go:45</summary>

[Source branch](../../internal/app/skill_cooldowns.go#L45)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L942), [confirmedEffects (internal/app/skill_effects.go)](../../internal/app/skill_effects.go#L62)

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

<details><summary>Apply — internal/game/state.go:942</summary>

[Source branch](../../internal/game/state.go#L942)

```go
case proto.GXField:
		result, err := proto.DecodeField(p)
		if err != nil {
			return fail(err)
		}
		s.LastField = result
```

</details>

<details><summary>confirmedEffects — internal/app/skill_effects.go:62</summary>

[Source branch](../../internal/app/skill_effects.go#L62)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L929)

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

<details><summary>Apply — internal/game/state.go:929</summary>

[Source branch](../../internal/game/state.go#L929)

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

**S→C serializers:** [sendTargetHealth (server/internal/world/target_effects.go)](../../server/internal/world/target_effects.go#L113)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L904)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendTargetHealth — server/internal/world/target_effects.go</summary>

[Source definition](../../server/internal/world/target_effects.go#L113)

**Field operations in source order** — `w.U32(now[0])` → `w.U32(now[1])` → `w.U32(now[2])`.

```go
func (s *Session) sendTargetHealth(p *ConnectedPlayer) {
	v := p.seenVitals()
	now := [3]uint32{p.CharacterID, v.hp, v.maxHP}
	if !p.IsAlive() {
		now[1] = 0
	}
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

<details><summary>Apply — internal/game/state.go:904</summary>

[Source branch](../../internal/game/state.go#L904)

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

**S→C serializers:** [notifyKill (server/internal/world/pvpdeath.go)](../../server/internal/world/pvpdeath.go#L230)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L872), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L113)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>notifyKill — server/internal/world/pvpdeath.go</summary>

[Source definition](../../server/internal/world/pvpdeath.go#L230)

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

<details><summary>Apply — internal/game/state.go:872</summary>

[Source branch](../../internal/game/state.go#L872)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L343)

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

<details><summary>Apply — internal/game/state.go:343</summary>

[Source branch](../../internal/game/state.go#L343)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L337)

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

<details><summary>Apply — internal/game/state.go:337</summary>

[Source branch](../../internal/game/state.go#L337)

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

**S→C serializers:** [broadcastNotice (server/internal/world/notices.go)](../../server/internal/world/notices.go#L16)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L425), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L130)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>broadcastNotice — server/internal/world/notices.go</summary>

[Source definition](../../server/internal/world/notices.go#L16)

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

<details><summary>Apply — internal/game/state.go:425</summary>

[Source branch](../../internal/game/state.go#L425)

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

<details><summary>confirmedSystemChat — internal/app/system_chat.go:130</summary>

[Source branch](../../internal/app/system_chat.go#L130)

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

**S→C serializers:** [gmRestore (server/internal/world/gm.go)](../../server/internal/world/gm.go#L703)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L266), [confirmedItems (internal/app/item_cooldowns.go)](../../internal/app/item_cooldowns.go#L60)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>gmRestore — server/internal/world/gm.go</summary>

[Source definition](../../server/internal/world/gm.go#L703)

```go
func (s *Session) gmRestore(always bool) {
	s.removeEffectsInternal(func(b *ActiveBuff) bool { return b.Effect == typeEffectDebuff }, "GM cure", true)
	st := s.stats()
	if always || st.CurrentHP < st.MaxHP || st.CurrentMP < st.MaxMP || st.CurrentSP < st.MaxSP {
		s.char.CurrentHP, s.char.CurrentMP, s.char.CurrentSP = st.MaxHP, st.MaxMP, st.MaxSP
		st = s.stats()
		s.send(buildCurrentHitpoints(&st), "0x0521 GM cure")
	}
	skills := len(s.skillCooldowns) > 0
	for id := range s.skillCooldowns {
		s.sendSkillCooldown(id, 0, 0)
	}
	clear(s.skillCooldowns)
	vehicleMu.Lock()
	_, vehicle := vehicleCooldowns[s.char.ID]
	delete(vehicleCooldowns, s.char.ID)
	vehicleMu.Unlock()
	if always || vehicle || len(s.itemCooldowns) > 0 {
		clear(s.itemCooldowns)
		s.send(packet.New(packet.Opcode(proto.GXItemCooldownReset)).MustFinish(), "GM item cooldown reset")
	}
	if always || skills {
		s.persistSkillDelays()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:266</summary>

[Source branch](../../internal/game/state.go#L266)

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

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L35)

**S→C serializers:** [auctionReply (server/internal/world/auction.go)](../../server/internal/world/auction.go#L28)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L95)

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

<details><summary>dispatch — server/internal/world/dispatch.go:35</summary>

[Source branch](../../server/internal/world/dispatch.go#L35)

```go
case packet.Opcode(proto.GXAuction):
		s.handleAuction(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:95</summary>

[Source branch](../../internal/app/world_packets.go#L95)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L865), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L105)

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

<details><summary>Apply — internal/game/state.go:865</summary>

[Source branch](../../internal/game/state.go#L865)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L910), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L162), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L171)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildFormAppearance — server/internal/world/player_forms.go</summary>

[Source definition](../../server/internal/world/player_forms.go#L110)

**Field operations in source order** — `w.U32(id)` → `w.U8(uint8(look.kind))` → `w.U16(look.skill)` → `w.U8(look.rank)` → `w.U16(0)` → `w.U8(0)` → `w.Bytes(look.disguise.shape[2:])`.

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
		// Preserve the appearance packet layout with two empty legacy slots.
		for range 2 {
			w.U16(0)
			w.U8(0)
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

<details><summary>Apply — internal/game/state.go:910</summary>

[Source branch](../../internal/game/state.go#L910)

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

<details><summary>applyWorldPacket — internal/app/world_packets.go:162</summary>

[Source branch](../../internal/app/world_packets.go#L162)

```go
if ev.Op == proto.GXFormAppearance && previousForm.Kind != proto.FormEvolution && a.state.PlayerForms[a.state.SelfID].Kind == proto.FormEvolution {
		a.skills.queuedSkill = nil
		if a.wv != nil && len(a.wv.approachSkill) != 0 {
			a.wv.approachSkill, a.wv.approachTarget, a.wv.travel = nil, 0, false
		}
		if a.wv != nil && a.wv.landingAction.packet != nil {
			a.wv.landingAction = landingAction{}
		}
	}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:171</summary>

[Source branch](../../internal/app/world_packets.go#L171)

```go
if ev.Op == proto.GXFormAppearance && a.wv != nil && previousForm != a.state.PlayerForms[a.state.SelfID] &&
		(previousForm.Kind == proto.FormDisguise || a.state.PlayerForms[a.state.SelfID].Kind == proto.FormDisguise) {
		a.refreshSelf(a.wv)
	}
```

</details>

## Opcode 7f22

**`0x7F22` — GXEvolutionBar**

Legacy evolution bar packet retained for protocol compatibility.

Declarations: [proto.GXEvolutionBar](../../internal/proto/player_forms.go#L7).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L923)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>Apply — internal/game/state.go:923</summary>

[Source branch](../../internal/game/state.go#L923)

```go
case proto.GXEvolutionBar:
		bar, err := proto.DecodeEvolutionBar(p)
		if err != nil {
			return fail(err)
		}
		s.Evolution = bar
```

</details>

## Opcode 7f23

**`0x7F23` — GXEvolutionCast**

Legacy evolution cast opcode retained for protocol compatibility.

Declarations: [proto.GXEvolutionCast](../../internal/proto/player_forms.go#L8).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.

## Opcode 7f24

**`0x7F24` — GXFirecracker**

Broadcasts a firecracker visual event.

Declarations: [proto.GXFirecracker](../../internal/proto/firecracker.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [useFirecracker (server/internal/world/firecracker.go)](../../server/internal/world/firecracker.go#L16)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L87)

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

<details><summary>applyWorldPacket — internal/app/world_packets.go:87</summary>

[Source branch](../../internal/app/world_packets.go#L87)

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

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L81)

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

<details><summary>applyWorldPacket — internal/app/world_packets.go:81</summary>

[Source branch](../../internal/app/world_packets.go#L81)

```go
if proto.Op(p) == proto.GXPlayerFeedback {
		if id, kind, err := proto.DecodePlayerFeedback(p); err == nil && a.state != nil && (id != a.state.SelfID || kind == proto.PlayerLevelFeedback) {
			a.queuePlayerFeedback(id, kind)
		}
		return
	}
```

</details>

## Opcode 7f28

**`0x7F28` — GXPartyAssist**

Publishes a selected target or asks for a party member's selection using an action byte and a 32-bit ID. The server verifies group and visibility rules and replies with the ally and target IDs.

Declarations: [proto.GXPartyAssist](../../internal/proto/party_assist.go#L4).

Source notes: GXPartyAssist shares selected targets with nearby members of the same group.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L31)

**S→C serializers:** [handlePartyAssist (server/internal/world/party_assist.go)](../../server/internal/world/party_assist.go#L8)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L77)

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

<details><summary>dispatch — server/internal/world/dispatch.go:31</summary>

[Source branch](../../server/internal/world/dispatch.go#L31)

```go
case packet.Opcode(proto.GXPartyAssist):
		s.handlePartyAssist(p)
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:77</summary>

[Source branch](../../internal/app/world_packets.go#L77)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1326)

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

<details><summary>Apply — internal/game/state.go:1326</summary>

[Source branch](../../internal/game/state.go#L1326)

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

## Opcode 7f2b

**`0x7F2B` — GXEquipRefusal**

Identifies the item the server refused to equip, using one type byte and one item-ID byte. The client finds its local name and displays native SysMsg 229.

Declarations: [proto.GXEquipRefusal](../../internal/proto/inventory.go#L59).

Source notes: GXEquipRefusal identifies the item for native SysMsg 229.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildEquipRefusal (server/internal/world/inventory.go)](../../server/internal/world/inventory.go#L81)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L110)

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

<details><summary>applyWorldPacket — internal/app/world_packets.go:110</summary>

[Source branch](../../internal/app/world_packets.go#L110)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L304)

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

<details><summary>Apply — internal/game/state.go:304</summary>

[Source branch](../../internal/game/state.go#L304)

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

**S→C serializers:** [houseServicesPacket (server/internal/world/guildhouse.go)](../../server/internal/world/guildhouse.go#L297)

**Client receive paths:** [applyGuild (internal/game/guild.go)](../../internal/game/guild.go#L92), [Apply (internal/game/state.go)](../../internal/game/state.go#L669)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>houseServicesPacket — server/internal/world/guildhouse.go</summary>

[Source definition](../../server/internal/world/guildhouse.go#L297)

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

<details><summary>Apply — internal/game/state.go:669</summary>

[Source branch](../../internal/game/state.go#L669)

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

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L878), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L115)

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

<details><summary>Apply — internal/game/state.go:878</summary>

[Source branch](../../internal/game/state.go#L878)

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

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L117)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L84), [Apply (internal/game/state.go)](../../internal/game/state.go#L691), [confirmedMall (internal/app/mall.go)](../../internal/app/mall.go#L37)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>tradePacket — server/internal/world/trade.go</summary>

[Source definition](../../server/internal/world/trade.go#L117)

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

<details><summary>applyMall — internal/game/mall.go:84</summary>

[Source branch](../../internal/game/mall.go#L84)

```go
case proto.GXGiftClaimRefusal:
		_, _, err := proto.DecodeGiftClaimRefusal(p)
		return err
```

</details>

<details><summary>Apply — internal/game/state.go:691</summary>

[Source branch](../../internal/game/state.go#L691)

```go
case proto.CashPoint, proto.PointBuy, proto.PointGiftSend, proto.PointStoredItemList, proto.PointStoredItemGet, proto.GXGiftClaimRefusal, proto.GXMallHistory:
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

## Opcode 7f30

**`0x7F30` — GXMobElement**

Reports the element of the selected monster, including any AI override; zero means none.

Declarations: [proto.GXMobElement](../../internal/proto/mob_element.go#L7).

Source notes: GXMobElement reports the selected mob's template element with any AI override. A zero element explicitly indicates that no element is active.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [tickTargetEffects (server/internal/world/target_effects.go)](../../server/internal/world/target_effects.go#L35)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L896)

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

<details><summary>DecodeMobElement — internal/proto/mob_element.go</summary>

[Source definition](../../internal/proto/mob_element.go#L9)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeMobElement(p []byte) (id uint32, element uint8, err error) {
	if len(p) != 7 {
		return 0, 0, fmt.Errorf("invalid GX mob element length")
	}
	r := NewReader(p)
	id, element = r.U32(), r.U8()
	if element > 8 {
		return 0, 0, fmt.Errorf("invalid GX mob element %d", element)
	}
	return id, element, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:896</summary>

[Source branch](../../internal/game/state.go#L896)

```go
case proto.GXMobElement:
		id, element, err := proto.DecodeMobElement(p)
		if err != nil {
			return fail(err)
		}
		if e := s.Entities[id]; e != nil && e.Kind == KindMob {
			e.MobElement, e.MobElementKnown = element, true
		}
```

</details>

## Opcode 7f31

**`0x7F31` — GXCompulsion**

Drives forced movement of a character under compulsion, confusion or fear.

Declarations: [proto.GXCompulsion](../../internal/proto/compulsion.go#L4).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [publishCompulsion (server/internal/world/compulsion.go)](../../server/internal/world/compulsion.go#L23)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L885), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L158)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>publishCompulsion — server/internal/world/compulsion.go</summary>

[Source definition](../../server/internal/world/compulsion.go#L23)

**Field operations in source order** — `w.U32(0)` → `w.U8(0)` → `w.U32(id)` → `w.U8(1)` → `w.U8(0)` → `w.U8(b.Detail)` → `w.F32(b.forcedHeading[0])` → `w.F32(b.forcedHeading[1])`.

```go
func (s *Session) publishCompulsion() {
	w := packet.New(packet.Opcode(proto.GXCompulsion))
	b := s.activeCompulsion()
	if b == nil {
		w.U32(0)
		w.U8(0)
	} else {
		id := b.CasterUser
		if id == 0 {
			id = b.CasterMob
		}
		w.U32(id)
		if b.CasterUser == 0 {
			w.U8(1)
		} else {
			w.U8(0)
		}
		if b.Detail != proto.SkillDetailCompulsion {
			w.U8(b.Detail)
			w.F32(b.forcedHeading[0])
			w.F32(b.forcedHeading[1])
		}
	}
	s.send(w.MustFinish(), "0x7F31 forced movement")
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

<details><summary>Apply — internal/game/state.go:885</summary>

[Source branch](../../internal/game/state.go#L885)

```go
case proto.GXCompulsion:
		if len(p) != 7 && len(p) != 16 {
			return fail(fmt.Errorf("invalid GX compulsion length"))
		}
		r := proto.NewReader(p)
		s.CompulsionSource, s.CompulsionSourceIsMob = r.U32(), r.U8() != 0
		s.CompulsionDetail = proto.SkillDetailCompulsion
		if len(p) == 16 {
			s.CompulsionDetail = r.U8()
			s.CompulsionHeading = [2]float32{r.F32(), r.F32()}
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:158</summary>

[Source branch](../../internal/app/world_packets.go#L158)

```go
if ev.Op == proto.GXCompulsion && previousCompulsion == 0 && a.state.CompulsionSource != 0 {
		a.beginCompulsion()
	}
```

</details>

## Opcode 7f32

**`0x7F32` — GXForcedTarget**

Forces the target selection of an affected character.

Declarations: [proto.GXForcedTarget](../../internal/proto/compulsion.go#L5).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [forceCombatTarget (server/internal/world/compulsion.go)](../../server/internal/world/compulsion.go#L113)

**Client receive paths:** [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L68)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>forceCombatTarget — server/internal/world/compulsion.go</summary>

[Source definition](../../server/internal/world/compulsion.go#L113)

**Field operations in source order** — `w.U32(id)`.

```go
func (s *Session) forceCombatTarget(id uint32) {
	if id == 0 {
		return
	}
	s.autoAttack, s.pendingSkill = false, nil
	w := packet.New(packet.Opcode(proto.GXForcedTarget))
	w.U32(id)
	s.send(w.MustFinish(), "0x7F32 forced target change")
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

<details><summary>StopAttackPacket — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L80)

```go
func StopAttackPacket() []byte { return NewWriter(AutoAttackStop).Bytes() }
```

</details>

<details><summary>TargetMobPacket — internal/proto/combat.go</summary>

[Source definition](../../internal/proto/combat.go#L59)

```go
func TargetMobPacket(id uint32) []byte { return idPacket(TargetMobGetState, id) }
```

</details>

### Dispatch and client processing

<details><summary>applyWorldPacket — internal/app/world_packets.go:68</summary>

[Source branch](../../internal/app/world_packets.go#L68)

```go
if proto.Op(p) == proto.GXForcedTarget {
		if a.state != nil && a.wv != nil && len(p) == 6 {
			id := proto.NewReader(p).U32()
			if a.state.Entities[id] != nil && a.abandonAttack() {
				a.selectGroupTarget(id)
			}
		}
		return
	}
```

</details>

## Opcode 7f33

**`0x7F33` — GXLoading**

The client reports that its loading screen went up or down; while up the character is hidden and cannot be attacked.

Declarations: [proto.GXLoading](../../internal/proto/loading.go#L5).

Source notes: GXLoading tells World that the loading screen is up (1) or gone (0). While up, the character is not shown to others and cannot be attacked.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L232)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>LoadingPacket — internal/proto/loading.go</summary>

[Source definition](../../internal/proto/loading.go#L7)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func LoadingPacket(on bool) []byte {
	w := NewWriter(GXLoading)
	if on {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
```

</details>

<details><summary>handleLoading — server/internal/world/loading.go</summary>

[Source definition](../../server/internal/world/loading.go#L10)

```go
func (s *Session) handleLoading(p []byte) {
	if s.char == nil || len(p) != 3 {
		return
	}
	if p[2] != 0 {
		// Only ahead of the map-load acknowledgement: it is no shield in play.
		if s.awaitingMapLoad {
			s.loadingUntil = time.Now().Add(loadingLimit)
		}
		return
	}
	s.endLoading()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:232</summary>

[Source branch](../../server/internal/world/dispatch.go#L232)

```go
case packet.Opcode(proto.GXLoading):
		s.handleLoading(p)
```

</details>

## Opcode 7f34

**`0x7F34` — GXSelectEnchants**

GX extension sent before the character list: weapon and off-hand enchant levels per character slot, so selection shows their effects.

Declarations: [proto.GXSelectEnchants](../../internal/proto/select_enchants.go#L7).

Source notes: GXSelectEnchants carries the weapon enchant levels of the character list, which the original slot frame has no room for: main and off hand per slot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [selectEnchantsFrame (server/internal/world/session.go)](../../server/internal/world/session.go#L768)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L281)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>selectEnchantsFrame — server/internal/world/session.go</summary>

[Source definition](../../server/internal/world/session.go#L768)

**Field operations in source order** — `w.U8(hands[0])` → `w.U8(hands[1])`.

```go
func selectEnchantsFrame(v proto.SelectEnchants) []byte {
	w := packet.New(packet.Opcode(proto.GXSelectEnchants))
	for _, hands := range v {
		w.U8(hands[0])
		w.U8(hands[1])
	}
	return w.MustFinish()
}
```

</details>

<details><summary>SelectEnchantsPacket — internal/proto/select_enchants.go</summary>

[Source definition](../../internal/proto/select_enchants.go#L12)

**Field operations in source order** — `w.U8(hands[0])` → `w.U8(hands[1])`.

```go
func SelectEnchantsPacket(v SelectEnchants) []byte {
	w := NewWriter(GXSelectEnchants)
	for _, hands := range v {
		w.U8(hands[0])
		w.U8(hands[1])
	}
	return w.Bytes()
}
```

```go
type SelectEnchants [8][2]uint8
```

</details>

<details><summary>DecodeSelectEnchants — internal/proto/select_enchants.go</summary>

[Source definition](../../internal/proto/select_enchants.go#L21)

```go
func DecodeSelectEnchants(p []byte) (v SelectEnchants, err error) {
	if len(p) != 2+len(v)*2 || Op(p) != GXSelectEnchants {
		return v, fmt.Errorf("invalid selection enchants")
	}
	for slot := range v {
		for hand := range v[slot] {
			if level := p[2+slot*2+hand]; level < 50 {
				v[slot][hand] = level
			}
		}
	}
	return v, nil
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:281</summary>

[Source branch](../../internal/game/state.go#L281)

```go
case proto.GXSelectEnchants:
		levels, err := proto.DecodeSelectEnchants(p)
		if err != nil {
			return fail(err)
		}
		s.SelectEnchants = levels
```

</details>

## Opcode 7f35

**`0x7F35` — GXMallHistory**

GX extension: World answers with the account's Item Mall purchase history.

Declarations: [proto.GXMallHistory](../../internal/proto/mall_history.go#L7).

Source notes: GXMallHistory asks World for the account's Item Mall purchase history (an empty request) and carries the answer: the newest PointLog rows first.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L301)

**S→C serializers:** [buildMallHistory (server/internal/world/itemmall.go)](../../server/internal/world/itemmall.go#L78)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L27), [Apply (internal/game/state.go)](../../internal/game/state.go#L691)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildMallHistory — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L78)

**Field operations in source order** — `w.U8(uint8(len(logged)))` → `w.U8(e.UseType)` → `w.U32(e.Date)` → `w.FixedString(e.Code, 21)` → `w.FixedString(e.Target, 21)` → `w.U32(e.Cost)` → `w.U32(e.Remaining)`.

```go
func buildMallHistory(logged []db.MallLogEntry) []byte {
	w := packet.New(packet.Opcode(proto.GXMallHistory))
	logged = logged[:min(len(logged), proto.MallHistoryLimit)]
	w.U8(uint8(len(logged)))
	for _, e := range logged {
		w.U8(e.UseType)
		w.U32(e.Date)
		w.FixedString(e.Code, 21)
		w.FixedString(e.Target, 21)
		w.U32(e.Cost)
		w.U32(e.Remaining)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MallHistoryRequestPacket — internal/proto/mall_history.go</summary>

[Source definition](../../internal/proto/mall_history.go#L30)

```go
func MallHistoryRequestPacket() []byte { return NewWriter(GXMallHistory).Bytes() }
```

</details>

<details><summary>MallHistoryPacket — internal/proto/mall_history.go</summary>

[Source definition](../../internal/proto/mall_history.go#L32)

**Field operations in source order** — `w.U8(uint8(min(len(rows), MallHistoryLimit)))` → `w.U8(e.UseType)` → `w.U32(e.Date)` → `w.Fixed(e.Code, 21, true)` → `w.Fixed(e.Target, 21, true)` → `w.U32(e.Cost)` → `w.U32(e.Remaining)`.

```go
func MallHistoryPacket(rows []MallHistoryEntry) []byte {
	w := NewWriter(GXMallHistory)
	w.U8(uint8(min(len(rows), MallHistoryLimit)))
	for _, e := range rows[:min(len(rows), MallHistoryLimit)] {
		w.U8(e.UseType)
		w.U32(e.Date)
		w.Fixed(e.Code, 21, true)
		w.Fixed(e.Target, 21, true)
		w.U32(e.Cost)
		w.U32(e.Remaining)
	}
	return w.Bytes()
}
```

```go
type MallHistoryEntry struct {
	UseType   uint8
	Date      uint32 // unix seconds
	Code      string
	Target    string // gift recipient
	Cost      uint32
	Remaining uint32
}
```

</details>

<details><summary>DecodeMallHistory — internal/proto/mall_history.go</summary>

[Source definition](../../internal/proto/mall_history.go#L46)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U32()` → `r.Fixed(21)` → `r.Fixed(21)` → `r.U32()` → `r.U32()`.

```go
func DecodeMallHistory(p []byte) ([]MallHistoryEntry, error) {
	r := NewReader(p)
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > MallHistoryLimit || n > r.Remaining()/55 {
		return nil, fmt.Errorf("mall: invalid history size")
	}
	rows := make([]MallHistoryEntry, n)
	for i := range rows {
		rows[i] = MallHistoryEntry{UseType: r.U8(), Date: r.U32(), Code: r.Fixed(21), Target: r.Fixed(21), Cost: r.U32(), Remaining: r.U32()}
	}
	return rows, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:301</summary>

[Source branch](../../server/internal/world/dispatch.go#L301)

```go
case packet.Opcode(proto.GXMallHistory):
		s.handleMallHistory()
```

</details>

<details><summary>applyMall — internal/game/mall.go:27</summary>

[Source branch](../../internal/game/mall.go#L27)

```go
case proto.GXMallHistory:
		rows, err := proto.DecodeMallHistory(p)
		if err != nil {
			return err
		}
		s.Mall.History, s.Mall.HistoryReady = rows, true
```

</details>

<details><summary>Apply — internal/game/state.go:691</summary>

[Source branch](../../internal/game/state.go#L691)

```go
case proto.CashPoint, proto.PointBuy, proto.PointGiftSend, proto.PointStoredItemList, proto.PointStoredItemGet, proto.GXGiftClaimRefusal, proto.GXMallHistory:
		if err := s.applyMall(p); err != nil {
			return fail(err)
		}
```

</details>
