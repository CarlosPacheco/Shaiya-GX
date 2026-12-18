# Protocol: Relics, friends and PvP rewards

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x2101`](#opcode-2101) | RelicList |
| [`0x2102`](#opcode-2102) | RelicOwner |
| [`0x2103`](#opcode-2103) | RelicNotice |
| [`0x2104`](#opcode-2104) | PortalNotice |
| [`0x2201`](#opcode-2201) | FriendList |
| [`0x2202`](#opcode-2202) | FriendInvite |
| [`0x2203`](#opcode-2203) | FriendAnswer |
| [`0x2204`](#opcode-2204) | FriendAdded |
| [`0x2205`](#opcode-2205) | FriendDelete |
| [`0x2206`](#opcode-2206) | FriendMemo |
| [`0x2207`](#opcode-2207) | FriendPresence |
| [`0x2208`](#opcode-2208) | BlockList |
| [`0x2209`](#opcode-2209) | BlockAdd |
| [`0x220A`](#opcode-220a) | BlockDelete |
| [`0x220B`](#opcode-220b) | BlockMemo |
| [`0x220C`](#opcode-220c) | PartySearchRequest |
| [`0x220D`](#opcode-220d) | PartySearchList |
| [`0x220E`](#opcode-220e) | SocialError |
| [`0x2401`](#opcode-2401) | DuelRequest |
| [`0x2402`](#opcode-2402) | DuelAnswer |
| [`0x2403`](#opcode-2403) | DuelCountdown |
| [`0x2404`](#opcode-2404) | DuelStart |
| [`0x2405`](#opcode-2405) | DuelResult |
| [`0x2406`](#opcode-2406) | DuelEnd |
| [`0x2407`](#opcode-2407) | DuelWindow |
| [`0x2408`](#opcode-2408) | DuelWindowEnd |
| [`0x2409`](#opcode-2409) | DuelReady |
| [`0x240A`](#opcode-240a) | DuelAdd |
| [`0x240B`](#opcode-240b) | DuelRemove |
| [`0x240C`](#opcode-240c) | DuelMoney |
| [`0x240D`](#opcode-240d) | DuelAddOther |
| [`0x2501`](#opcode-2501) | GuildDuelRequest |
| [`0x2502`](#opcode-2502) | GuildDuelAnswer |
| [`0x2503`](#opcode-2503) | GuildDuelCountdown |
| [`0x2504`](#opcode-2504) | GuildDuelStart |
| [`0x2505`](#opcode-2505) | GuildDuelResult |
| [`0x2506`](#opcode-2506) | GuildDuelLeave |

## Opcode 2101

**`0x2101` — RelicList**

Sends the relic roster and ownership state.

Declarations: [proto.RelicList](../../internal/proto/relic.go#L13).

Source notes: EP5.4 SHA256 8e5ef14a...bb3263 readers 0x594d20/0x594d80/0x594dd0 and 0x594e30: lists contain runtime IDs, not map/INI persistence keys. Owner states 0/1/2 are neutral/Light/Fury; portal states 100..103 are closed/Light/Fury/both. A list replaces the current map snapshot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [relicListFor (server/internal/world/relics.go)](../../server/internal/world/relics.go#L547)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L402)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>relicListFor — server/internal/world/relics.go</summary>

[Source definition](../../server/internal/world/relics.go#L547)

**Field operations in source order** — `w.U8(uint8(n))` → `w.U32(r.id)` → `w.U8(r.owner)` → `w.F32(r.x)` → `w.F32(r.z)`.

```go
func relicListFor(mapID uint16) [][]byte {
	relics.Lock()
	defer relics.Unlock()
	type row struct {
		id    uint32
		owner uint8
		x, z  float32
	}
	var rows []row
	for _, r := range relics.byMap[mapID] {
		rows = append(rows, row{r.id, r.owner, r.pos[0], r.pos[2]})
	}
	for _, p := range relics.portals {
		if p.mapID == mapID {
			rows = append(rows, row{p.id, portalMarker(p.country), p.pos[0], p.pos[2]})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].id < rows[j].id })
	var out [][]byte
	for len(rows) > 0 {
		n := min(100, len(rows))
		w := packet.New(relicListOpcode)
		w.U8(uint8(n))
		for _, r := range rows[:n] {
			w.U32(r.id)
			w.U8(r.owner)
			w.F32(r.x)
			w.F32(r.z)
		}
		out = append(out, w.MustFinish())
		rows = rows[n:]
	}
	return out
}
```

</details>

<details><summary>DecodeRelicList — internal/proto/relic.go</summary>

[Source definition](../../internal/proto/relic.go#L25)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()` → `r.F32()` → `r.F32()`.

```go
func DecodeRelicList(p []byte) ([]Relic, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > 100 || r.Remaining() != n*13 {
		return nil, fmt.Errorf("invalid relic list length")
	}
	out := make([]Relic, 0, n)
	seen := make(map[uint32]bool, n)
	for range n {
		v := Relic{ID: r.U32(), Owner: r.U8(), X: r.F32(), Z: r.F32()}
		if seen[v.ID] || !validRelicOwner(v.Owner) || math.IsNaN(float64(v.X)) || math.IsNaN(float64(v.Z)) || math.IsInf(float64(v.X), 0) || math.IsInf(float64(v.Z), 0) {
			return nil, fmt.Errorf("invalid relic list record")
		}
		seen[v.ID] = true
		out = append(out, v)
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("relic list: %d trailing bytes", r.Remaining())
	}
	return out, nil
}
```

```go
type Relic struct {
	ID    uint32
	Owner uint8
	X, Z  float32
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:402</summary>

[Source branch](../../internal/game/state.go#L402)

```go
case proto.RelicList:
		list, err := proto.DecodeRelicList(p)
		if err != nil {
			return fail(err)
		}
		s.Relics = list
```

</details>

## Opcode 2102

**`0x2102` — RelicOwner**

Updates an individual relic's faction ownership.

Declarations: [proto.RelicOwner](../../internal/proto/relic.go#L14).

Source notes: EP5.4 SHA256 8e5ef14a...bb3263 readers 0x594d20/0x594d80/0x594dd0 and 0x594e30: lists contain runtime IDs, not map/INI persistence keys. Owner states 0/1/2 are neutral/Light/Fury; portal states 100..103 are closed/Light/Fury/both. A list replaces the current map snapshot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildRelicOwner (server/internal/world/relics.go)](../../server/internal/world/relics.go#L77)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L408)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildRelicOwner — server/internal/world/relics.go</summary>

[Source definition](../../server/internal/world/relics.go#L77)

**Field operations in source order** — `w.U32(id)` → `w.U8(owner)`.

```go
func buildRelicOwner(id uint32, owner uint8) []byte {
	w := packet.New(relicOwnerOpcode)
	w.U32(id)
	w.U8(owner)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeRelicOwner — internal/proto/relic.go</summary>

[Source definition](../../internal/proto/relic.go#L55)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeRelicOwner(p []byte) (RelicOwnerChange, error) {
	r := NewReader(p)
	v := RelicOwnerChange{ID: r.U32(), Owner: r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 || !validRelicOwner(v.Owner) {
		return v, fmt.Errorf("relic owner: %d trailing bytes", r.Remaining())
	}
	return v, nil
}
```

```go
type RelicOwnerChange struct {
	ID    uint32
	Owner uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:408</summary>

[Source branch](../../internal/game/state.go#L408)

```go
case proto.RelicOwner:
		v, err := proto.DecodeRelicOwner(p)
		if err != nil {
			return fail(err)
		}
		// Native 0x564f20 updates only an ID announced in the snapshot.
		for i := range s.Relics {
			if s.Relics[i].ID == v.ID {
				s.Relics[i].Owner = v.Owner
			}
		}
```

</details>

## Opcode 2103

**`0x2103` — RelicNotice**

Announces a relic event.

Declarations: [proto.RelicNotice](../../internal/proto/relic.go#L15).

Source notes: EP5.4 SHA256 8e5ef14a...bb3263 readers 0x594d20/0x594d80/0x594dd0 and 0x594e30: lists contain runtime IDs, not map/INI persistence keys. Owner states 0/1/2 are neutral/Light/Fury; portal states 100..103 are closed/Light/Fury/both. A list replaces the current map snapshot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildRelicNotice (server/internal/world/relics.go)](../../server/internal/world/relics.go#L83)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L432), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L136)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildRelicNotice — server/internal/world/relics.go</summary>

[Source definition](../../server/internal/world/relics.go#L83)

**Field operations in source order** — `w.U16(mob)` → `w.U8(old)` → `w.U8(next)`.

```go
func buildRelicNotice(mob uint16, old, next uint8) []byte {
	w := packet.New(relicNoticeOpcode)
	w.U16(mob)
	w.U8(old)
	w.U8(next)
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeRelicNotice — internal/proto/relic.go</summary>

[Source definition](../../internal/proto/relic.go#L72)

**Field operations in source order** — `r.U16()` → `r.U8()` → `r.U8()`.

```go
func DecodeRelicNotice(p []byte) (RelicDestroyed, error) {
	r := NewReader(p)
	v := RelicDestroyed{MobID: r.U16(), OldOwner: r.U8(), NewOwner: r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 || v.OldOwner > 2 || v.NewOwner > 2 {
		return v, fmt.Errorf("relic notice: %d trailing bytes", r.Remaining())
	}
	return v, nil
}
```

```go
type RelicDestroyed struct {
	MobID              uint16
	OldOwner, NewOwner uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:432</summary>

[Source branch](../../internal/game/state.go#L432)

```go
case proto.RelicNotice:
		v, err := proto.DecodeRelicNotice(p)
		if err != nil {
			return fail(err)
		}
		s.LastRelicNotice = v
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:136</summary>

[Source branch](../../internal/app/system_chat.go#L136)

```go
case proto.RelicNotice:
		v := s.LastRelicNotice
		if id, ok := relicNoticeMessage(v.OldOwner, v.NewOwner, s.Faction.Faction); ok && a.assets != nil {
			if d, err := a.assets.MonsterDefinition(v.MobID); err == nil {
				style := relicNoticeStyle(s.MapID)
				a.systemMessage(style, id, map[string]string{"p": d.Name})
			}
		}
```

</details>

## Opcode 2104

**`0x2104` — PortalNotice**

Updates portal availability or the corresponding portal notice.

Declarations: [proto.PortalNotice](../../internal/proto/relic.go#L16).

Source notes: EP5.4 SHA256 8e5ef14a...bb3263 readers 0x594d20/0x594d80/0x594dd0 and 0x594e30: lists contain runtime IDs, not map/INI persistence keys. Owner states 0/1/2 are neutral/Light/Fury; portal states 100..103 are closed/Light/Fury/both. A list replaces the current map snapshot.

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [changeRelicPortal (server/internal/world/relic_portals.go)](../../server/internal/world/relic_portals.go#L87)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L419), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L117)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>changeRelicPortal — server/internal/world/relic_portals.go</summary>

[Source definition](../../server/internal/world/relic_portals.go#L87)

**Field operations in source order** — `w.U16(uint16(p.portalID))` → `w.U8(portalMarker(old))` → `w.U8(portalMarker(country))`.

```go
func changeRelicPortal(p *relicPortal, open [2]bool, out *[]eventPublication, log logPrinter) bool {
	country := int32(3)
	switch {
	case open[0] && open[1]:
		country = 0
	case open[0]:
		country = 1
	case open[1]:
		country = 2
	}
	if country == p.country {
		p.open = open
		return false
	}
	if err := db.SaveKeeps([]db.Keep{{ID: p.key, Country: uint8(country)}}); err != nil {
		if log != nil {
			log.Printf("GX Server World portal keep save failed: %v", err)
		}
		return false
	}
	old := p.country
	p.country, p.open = country, open
	setEventPortal(p.mapID, p.portalID, country)
	*out = append(*out, eventPublication{mapID: p.mapID, frame: buildRelicOwner(p.id, portalMarker(country))})
	w := packet.New(0x2104)
	w.U16(uint16(p.portalID))
	w.U8(portalMarker(old))
	w.U8(portalMarker(country))
	*out = append(*out, eventPublication{global: true, frame: w.MustFinish()})
	return true
}
```

</details>

<details><summary>DecodePortalNotice — internal/proto/relic.go</summary>

[Source definition](../../internal/proto/relic.go#L91)

**Field operations in source order** — `r.U16()` → `r.U8()` → `r.U8()`.

```go
func DecodePortalNotice(p []byte) (PortalOwnerNotice, error) {
	r := NewReader(p)
	v := PortalOwnerNotice{r.U16(), r.U8(), r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if r.Remaining() != 0 || v.OldOwner < 100 || v.OldOwner > 103 || v.NewOwner < 100 || v.NewOwner > 103 {
		return v, fmt.Errorf("invalid portal notice")
	}
	return v, nil
}
```

```go
type PortalOwnerNotice struct {
	PortalID           uint16
	OldOwner, NewOwner uint8
}
```

</details>

### Dispatch and client processing

<details><summary>Apply — internal/game/state.go:419</summary>

[Source branch](../../internal/game/state.go#L419)

```go
case proto.PortalNotice:
		v, err := proto.DecodePortalNotice(p)
		if err != nil {
			return fail(err)
		}
		s.LastPortalNotice = v
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:117</summary>

[Source branch](../../internal/app/system_chat.go#L117)

```go
case proto.PortalNotice:
		v := s.LastPortalNotice
		if v.PortalID == 1060 || v.PortalID == 1061 {
			id := 0
			if v.NewOwner == 101 {
				id = 5514
			} else if v.NewOwner == 102 {
				id = 5515
			}
			if id != 0 {
				a.systemMessage(8, id, nil)
			}
		}
```

</details>

## Opcode 2201

**`0x2201` — FriendList**

Populates the client's friend list.

Declarations: [proto.FriendList](../../internal/proto/social.go#L6).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSocialList (server/internal/world/social.go)](../../server/internal/world/social.go#L24)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L19), [Apply (internal/game/state.go)](../../internal/game/state.go#L312)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSocialList — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L24)

**Field operations in source order** — `w.U8(uint8(min(len(rows), 50)))` → `w.U32(r.ID)` → `w.U8(r.Class)` → `w.U8(online)` → `w.FixedString(r.Name, 21)` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func buildSocialList(rows []db.SocialContact, blocked bool) []byte {
	op := packet.Opcode(0x2201)
	if blocked {
		op = 0x2208
	}
	w := packet.New(op)
	w.U8(uint8(min(len(rows), 50)))
	for _, r := range rows[:min(len(rows), 50)] {
		w.U32(r.ID)
		if !blocked {
			w.U8(r.Class)
			online := uint8(0)
			if FindPlayerByID(r.ID) != nil {
				online = 1
			}
			w.U8(online)
		}
		w.FixedString(r.Name, 21)
		memo := truncateSocialMemo(r.Memo)
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSocialList — internal/proto/social.go</summary>

[Source definition](../../internal/proto/social.go#L34)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()` → `r.U8()` → `r.Fixed(21)` → `r.Text()`.

```go
func DecodeSocialList(p []byte) ([]SocialContact, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > 50 {
		return nil, fmt.Errorf("social list count %d", n)
	}
	rows := make([]SocialContact, n)
	for i := range rows {
		v := &rows[i]
		v.ID = r.U32()
		if Op(p) == FriendList {
			v.Class = r.U8()
			v.Online = r.U8() != 0
		}
		v.Name = r.Fixed(21)
		v.Memo = r.Text()
		if len(v.Memo) > 50 {
			return nil, fmt.Errorf("social memo too long")
		}
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("social list trailing data")
	}
	return rows, nil
}
```

```go
type SocialContact struct {
	ID         uint32
	Class      uint8
	Online     bool
	Name, Memo string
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

<details><summary>applySocial — internal/game/social.go:19</summary>

[Source branch](../../internal/game/social.go#L19)

```go
case proto.FriendList, proto.BlockList:
		rows, err := proto.DecodeSocialList(p)
		if err != nil {
			return err
		}
		list := map[uint32]proto.SocialContact{}
		for _, r := range rows {
			list[r.ID] = r
		}
		if proto.Op(p) == proto.FriendList {
			v.Friends = list
		} else {
			v.Blocked = list
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2202

**`0x2202` — FriendInvite**

Sends a friend invitation and presents it to the recipient.

Declarations: [proto.FriendInvite](../../internal/proto/social.go#L7).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L113)

**S→C serializers:** [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L90)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L39), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L72)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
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

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:113</summary>

[Source branch](../../server/internal/world/social.go#L113)

```go
case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
```

</details>

<details><summary>applySocial — internal/game/social.go:39</summary>

[Source branch](../../internal/game/social.go#L39)

```go
case proto.FriendInvite:
		r := proto.NewReader(p)
		name := r.Fixed(21)
		if err := r.Err(); err != nil {
			return err
		}
		v.Invitation = name
		v.InviteSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:72</summary>

[Source branch](../../internal/app/social.go#L72)

```go
if op == proto.FriendInvite && a.socialInviteUI != nil {
		a.social.inviteSerial = a.state.Social.InviteSerial
		a.socialInviteUI.Open(a.msg.Format(12319, map[string]string{"v": a.state.Social.Invitation}), true)
	}
```

</details>

## Opcode 2203

**`0x2203` — FriendAnswer**

Answers a friend invitation and reports the result.

Declarations: [proto.FriendAnswer](../../internal/proto/social.go#L8).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L135)

**S→C serializers:** [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L90)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L47), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L76), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
}
```

</details>

<details><summary>FriendAnswerPacket — internal/proto/social.go</summary>

[Source definition](../../internal/proto/social.go#L86)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func FriendAnswerPacket(accept bool) []byte {
	w := NewWriter(FriendAnswer)
	if accept {
		w.U8(1)
	} else {
		w.U8(0)
	}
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

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:135</summary>

[Source branch](../../server/internal/world/social.go#L135)

```go
case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
```

</details>

<details><summary>applySocial — internal/game/social.go:47</summary>

[Source branch](../../internal/game/social.go#L47)

```go
case proto.FriendAnswer, proto.SocialError, proto.PartySearchRequest:
		r := proto.NewReader(p)
		result := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		v.Result = result
		v.ResultSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:76</summary>

[Source branch](../../internal/app/social.go#L76)

```go
if op == proto.FriendAnswer && a.state.Social.Result <= 2 {
		a.systemMessage(7, 399+int(a.state.Social.Result), nil)
	}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 2204

**`0x2204` — FriendAdded**

Adds a relationship entry to the client's friend list.

Declarations: [proto.FriendAdded](../../internal/proto/social.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L66), [Apply (internal/game/state.go)](../../internal/game/state.go#L312)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>applySocial — internal/game/social.go:66</summary>

[Source branch](../../internal/game/social.go#L66)

```go
case proto.BlockAdd, proto.FriendAdded:
		r := proto.NewReader(p)
		row := proto.SocialContact{ID: r.U32()}
		if proto.Op(p) == proto.FriendAdded {
			row.Class = r.U8()
			row.Online = true
		}
		row.Name = r.Fixed(21)
		if err := r.Err(); err != nil {
			return err
		}
		if proto.Op(p) == proto.FriendAdded {
			if v.Friends == nil {
				v.Friends = map[uint32]proto.SocialContact{}
			}
			v.Friends[row.ID] = row
		} else {
			if v.Blocked == nil {
				v.Blocked = map[uint32]proto.SocialContact{}
			}
			v.Blocked[row.ID] = row
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2205

**`0x2205` — FriendDelete**

Requests removal of a friend and handles the resulting list update.

Declarations: [proto.FriendDelete](../../internal/proto/social.go#L10).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L175)

**S→C serializers:** [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L90)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L55), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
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

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:175</summary>

[Source branch](../../server/internal/world/social.go#L175)

```go
case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
```

</details>

<details><summary>applySocial — internal/game/social.go:55</summary>

[Source branch](../../internal/game/social.go#L55)

```go
case proto.FriendDelete, proto.BlockDelete:
		r := proto.NewReader(p)
		id := r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		if proto.Op(p) == proto.FriendDelete {
			delete(v.Friends, id)
		} else {
			delete(v.Blocked, id)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 2206

**`0x2206` — FriendMemo**

Requests changing a friend's memo and handles the resulting list update.

Declarations: [proto.FriendMemo](../../internal/proto/social.go#L11).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L225)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L99), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:225</summary>

[Source branch](../../server/internal/world/social.go#L225)

```go
case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
```

</details>

<details><summary>applySocial — internal/game/social.go:99</summary>

[Source branch](../../internal/game/social.go#L99)

```go
case proto.FriendMemo, proto.BlockMemo:
		r := proto.NewReader(p)
		id, memo := r.U32(), r.Text()
		if err := r.Err(); err != nil {
			return err
		}
		list := v.Friends
		if proto.Op(p) == proto.BlockMemo {
			list = v.Blocked
		}
		if row, ok := list[id]; ok {
			row.Memo = memo
			list[id] = row
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 2207

**`0x2207` — FriendPresence**

The legacy client reducer reads a friend presence update. The GX server also refreshes presence through complete [0x2201](protocol-social.md#opcode-2201) snapshots.

Declarations: [proto.FriendPresence](../../internal/proto/social.go#L12).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L88), [Apply (internal/game/state.go)](../../internal/game/state.go#L312)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>applySocial — internal/game/social.go:88</summary>

[Source branch](../../internal/game/social.go#L88)

```go
case proto.FriendPresence:
		r := proto.NewReader(p)
		id := r.U32()
		online := r.U8() != 0
		if err := r.Err(); err != nil {
			return err
		}
		if row, ok := v.Friends[id]; ok {
			row.Online = online
			v.Friends[id] = row
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2208

**`0x2208` — BlockList**

Populates the client's blocked-player list.

Declarations: [proto.BlockList](../../internal/proto/social.go#L13).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildSocialList (server/internal/world/social.go)](../../server/internal/world/social.go#L24)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L19), [Apply (internal/game/state.go)](../../internal/game/state.go#L312)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildSocialList — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L24)

**Field operations in source order** — `w.U8(uint8(min(len(rows), 50)))` → `w.U32(r.ID)` → `w.U8(r.Class)` → `w.U8(online)` → `w.FixedString(r.Name, 21)` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func buildSocialList(rows []db.SocialContact, blocked bool) []byte {
	op := packet.Opcode(0x2201)
	if blocked {
		op = 0x2208
	}
	w := packet.New(op)
	w.U8(uint8(min(len(rows), 50)))
	for _, r := range rows[:min(len(rows), 50)] {
		w.U32(r.ID)
		if !blocked {
			w.U8(r.Class)
			online := uint8(0)
			if FindPlayerByID(r.ID) != nil {
				online = 1
			}
			w.U8(online)
		}
		w.FixedString(r.Name, 21)
		memo := truncateSocialMemo(r.Memo)
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeSocialList — internal/proto/social.go</summary>

[Source definition](../../internal/proto/social.go#L34)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.U8()` → `r.U8()` → `r.Fixed(21)` → `r.Text()`.

```go
func DecodeSocialList(p []byte) ([]SocialContact, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > 50 {
		return nil, fmt.Errorf("social list count %d", n)
	}
	rows := make([]SocialContact, n)
	for i := range rows {
		v := &rows[i]
		v.ID = r.U32()
		if Op(p) == FriendList {
			v.Class = r.U8()
			v.Online = r.U8() != 0
		}
		v.Name = r.Fixed(21)
		v.Memo = r.Text()
		if len(v.Memo) > 50 {
			return nil, fmt.Errorf("social memo too long")
		}
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("social list trailing data")
	}
	return rows, nil
}
```

```go
type SocialContact struct {
	ID         uint32
	Class      uint8
	Online     bool
	Name, Memo string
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

<details><summary>applySocial — internal/game/social.go:19</summary>

[Source branch](../../internal/game/social.go#L19)

```go
case proto.FriendList, proto.BlockList:
		rows, err := proto.DecodeSocialList(p)
		if err != nil {
			return err
		}
		list := map[uint32]proto.SocialContact{}
		for _, r := range rows {
			list[r.ID] = r
		}
		if proto.Op(p) == proto.FriendList {
			v.Friends = list
		} else {
			v.Blocked = list
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2209

**`0x2209` — BlockAdd**

Adds a player to the block list and returns the result.

Declarations: [proto.BlockAdd](../../internal/proto/social.go#L14).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L208)

**S→C serializers:** [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L90)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L66), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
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

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:208</summary>

[Source branch](../../server/internal/world/social.go#L208)

```go
case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
```

</details>

<details><summary>applySocial — internal/game/social.go:66</summary>

[Source branch](../../internal/game/social.go#L66)

```go
case proto.BlockAdd, proto.FriendAdded:
		r := proto.NewReader(p)
		row := proto.SocialContact{ID: r.U32()}
		if proto.Op(p) == proto.FriendAdded {
			row.Class = r.U8()
			row.Online = true
		}
		row.Name = r.Fixed(21)
		if err := r.Err(); err != nil {
			return err
		}
		if proto.Op(p) == proto.FriendAdded {
			if v.Friends == nil {
				v.Friends = map[uint32]proto.SocialContact{}
			}
			v.Friends[row.ID] = row
		} else {
			if v.Blocked == nil {
				v.Blocked = map[uint32]proto.SocialContact{}
			}
			v.Blocked[row.ID] = row
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 220a

**`0x220A` — BlockDelete**

Requests removal of a block entry and handles the resulting list update.

Declarations: [proto.BlockDelete](../../internal/proto/social.go#L15).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L175)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L55), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:175</summary>

[Source branch](../../server/internal/world/social.go#L175)

```go
case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
```

</details>

<details><summary>applySocial — internal/game/social.go:55</summary>

[Source branch](../../internal/game/social.go#L55)

```go
case proto.FriendDelete, proto.BlockDelete:
		r := proto.NewReader(p)
		id := r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		if proto.Op(p) == proto.FriendDelete {
			delete(v.Friends, id)
		} else {
			delete(v.Blocked, id)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 220b

**`0x220B` — BlockMemo**

Requests editing a block entry memo and handles the resulting list update.

Declarations: [proto.BlockMemo](../../internal/proto/social.go#L16).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L225)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L99), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:225</summary>

[Source branch](../../server/internal/world/social.go#L225)

```go
case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
```

</details>

<details><summary>applySocial — internal/game/social.go:99</summary>

[Source branch](../../internal/game/social.go#L99)

```go
case proto.FriendMemo, proto.BlockMemo:
		r := proto.NewReader(p)
		id, memo := r.U32(), r.Text()
		if err := r.Err(); err != nil {
			return err
		}
		list := v.Friends
		if proto.Op(p) == proto.BlockMemo {
			list = v.Blocked
		}
		if row, ok := list[id]; ok {
			row.Memo = memo
			list[id] = row
		}
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 220c

**`0x220C` — PartySearchRequest**

Requests the available entries for party search.

Declarations: [proto.PartySearchRequest](../../internal/proto/social.go#L17).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L39), [handleSocial (server/internal/world/social.go)](../../server/internal/world/social.go#L244)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L47), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L86), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>updateSocial — internal/app/social.go</summary>

[Source definition](../../internal/app/social.go#L106)

```go
func (a *App) updateSocial(in *platform.Input, w, h int) bool {
	if a.socialUI == nil {
		return false
	}
	x, y := a.guildUI.Origin(w, h)
	page := a.guildUI.Page
	rows := a.socialRows()
	count := len(rows)
	if page == 3 {
		count = len(a.socialSearchRows())
	}
	if a.social.pending && a.clock >= a.social.deadline {
		a.social.pending = false
		a.questMessageID(12192)
	}
	a.social.offset = max(0, min(a.social.offset, max(0, count-15)))
	row, offset, action, closed := a.socialUI.Update(in, x, y, page, count, a.social.offset, a.social.selected != 0)
	a.social.offset = offset
	if closed {
		a.guild.open = false
		a.socialUI.Focus = false
		a.socialUI.EditingMemo = 0
		a.social.memoQueued = false
		return true
	}
	if a.socialUI.EditingMemo == 0 {
		a.social.memoQueued = false
	}
	if action == 3 && a.social.pending {
		a.social.memoQueued = true
	}
	if a.social.memoQueued && !a.social.pending && a.socialUI.EditingMemo != 0 {
		action = 3
	}
	if row >= 0 {
		if page == 3 {
			a.social.selected = uint32(row + 1)
			a.social.searchName = a.socialSearchRows()[row].Name
		} else {
			a.social.selected = rows[row].ID
		}
	}
	var selected proto.SocialContact
	for _, r := range rows {
		if r.ID == a.social.selected {
			selected = r
			break
		}
	}
	if action >= 0 && !a.social.pending {
		switch {
		case action == 3 && a.socialUI.EditingMemo != 0:
			op := proto.FriendMemo
			if page == 2 {
				op = proto.BlockMemo
			}
			a.sendSocialPacket(proto.SocialMemoPacket(op, a.socialUI.EditingMemo, a.socialUI.Memo.Text))
			a.socialUI.EditingMemo = 0
			a.social.memoQueued = false
			a.socialUI.Memo = ui.TextField{Max: 50}
			a.socialUI.Focus = false
		case page == 3 && action == 0:
			a.sendSocialPacket(proto.NewWriter(proto.PartySearchRequest).Bytes())
		case page == 3 && action == 1:
			if a.social.searchName != "" {
				a.whisperContact(a.social.searchName)
			}
		case page == 3 && action == 2:
			if a.social.searchName != "" {
				a.sendSocialPacket(proto.PartyInviteNamePacket(a.social.searchName))
				a.social.pending = false
			}
		case action == 0:
			op := proto.FriendInvite
			if page == 2 {
				op = proto.BlockAdd
			}
			if a.socialUI.Name.Text != "" {
				a.sendSocialPacket(proto.SocialNamePacket(op, a.socialUI.Name.Text))
				a.socialUI.Name.Text = ""
				a.socialUI.Focus = false
			}
		case page == 1 && action == 1 && selected.ID != 0:
			a.whisperContact(selected.Name)
		case (page == 1 && action == 2 || page == 2 && action == 1) && selected.ID != 0:
			op := proto.FriendDelete
			if page == 2 {
				op = proto.BlockDelete
			}
			a.sendSocialPacket(proto.SocialIDPacket(op, selected.ID))
		}
	}
	// Clicking a memo icon selects the contact and opens an empty memo box.
	if open := a.socialUI.OpenMemo; open >= 0 && open < len(rows) && a.socialUI.EditingMemo == 0 && !a.social.memoQueued {
		a.social.selected = rows[open].ID
		a.socialUI.StartMemo(rows[open].ID)
	}
	return a.socialUI.Focus || panelPointer(in, x, y, ui.GuildWidth, ui.GuildHeight)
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

<details><summary>handleSocial — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L90)

**Field operations in source order** — `w.U8(code)` → `packet.U32(p[2:])` → `w.FixedString(s.char.Name, 21)` → `w.U8(code)` → `w.U32(target)` → `w.U32(s.char.ID)` → `w.U32(target.ID)` → `w.FixedString(target.Name, 21)` → `w.U32(id())` → `w.U8(uint8(len(memo) + 1))` → `w.Bytes(append([]byte(memo), 0))`.

```go
func (s *Session) handleSocial(op packet.Opcode, p []byte) {
	if s.char == nil {
		return
	}
	result := func(op packet.Opcode, code uint8) {
		w := packet.New(op)
		w.U8(code)
		s.send(w.MustFinish(), "social result")
	}
	id := func() uint32 {
		if len(p) < 6 {
			return 0
		}
		v, _ := packet.U32(p[2:])
		return v
	}
	name := func() string {
		if len(p) < 23 {
			return ""
		}
		return strings.TrimSpace(strings.TrimRight(string(p[2:23]), "\x00"))
	}
	switch op {
	case 0x2202:
		target := FindPlayerByName(name())
		if target == nil || target.CharacterID == s.char.ID || target.Faction() != s.faction || target.MapID() != s.char.MapID || db.SocialBlocked(target.CharacterID, s.char.ID) {
			result(0x2203, 2)
			return
		}
		socialState.Lock()
		previous, busy := socialState.invites[target.CharacterID]
		busy = busy && time.Now().Before(previous.until)
		if !busy {
			socialState.invites[target.CharacterID] = socialInvite{s.char.ID, time.Now().Add(30 * time.Second)}
		}
		socialState.Unlock()
		if busy {
			result(0x2203, 0)
			return
		}
		w := packet.New(0x2202)
		w.FixedString(s.char.Name, 21)
		if err := target.Send(w.MustFinish(), "friend invitation"); err != nil {
			s.log.Printf("friend invite: %v", err)
		}
	case 0x2203:
		if len(p) < 3 {
			return
		}
		socialState.Lock()
		invite, ok := socialState.invites[s.char.ID]
		delete(socialState.invites, s.char.ID)
		socialState.Unlock()
		if !ok || time.Now().After(invite.until) {
			return
		}
		sender := FindPlayerByID(invite.from)
		if sender == nil {
			return
		}
		code := uint8(0)
		if p[2] == 1 && sender.Faction() == s.faction && !db.SocialBlocked(s.char.ID, sender.CharacterID) {
			if err := db.AddFriends(sender.Snapshot(), *s.char); err != nil {
				s.log.Printf("add friends: %v", err)
			} else {
				code = 1
			}
		}
		result(0x2203, code)
		w := packet.New(0x2203)
		w.U8(code)
		if err := sender.Send(w.MustFinish(), "friend invitation result"); err != nil {
			s.log.Printf("friend result: %v", err)
		}
		s.sendSocial()
		if code == 1 {
			if sender.owner != nil {
				sender.owner.socialRefresh.Store(true)
			}
			if friends, err := db.SocialContacts(sender.CharacterID, false); err == nil {
				if err = sender.Send(buildSocialList(friends, false), "friend list"); err != nil {
					s.log.Printf("friend list send: %v", err)
				}
			}
		}
	case 0x2205, 0x220a:
		target := id()
		if target == 0 {
			return
		}
		removed := false
		var err error
		if op == 0x2205 {
			removed, err = db.RemoveFriends(s.char.ID, target)
		} else {
			err = db.RemoveSocial(s.char.ID, target, true)
		}
		if err != nil {
			s.log.Printf("remove social: %v", err)
			return
		}

		w := packet.New(op)
		w.U32(target)
		s.send(w.MustFinish(), "social removal")
		s.sendSocial()
		if op == 0x2205 && removed {
			if other := FindPlayerByID(target); other != nil {
				w := packet.New(0x2205)
				w.U32(s.char.ID)
				if err := other.Send(w.MustFinish(), "friend removal"); err != nil {
					s.log.Printf("friend removal send: %v", err)
				}
				if other.owner != nil {
					other.owner.socialRefresh.Store(true)
				}
			}
		}
	case 0x2209:
		target, err := db.SocialCharacter(name())
		if err != nil || target.ID == s.char.ID {
			result(0x220e, 0)
			return
		}
		if err = db.AddSocial(s.char.ID, target, true); err != nil {
			s.log.Printf("block: %v", err)
			result(0x220e, 0)
			return
		}
		w := packet.New(0x2209)
		w.U32(target.ID)
		w.FixedString(target.Name, 21)
		s.send(w.MustFinish(), "block added")
		result(0x220e, 1)
		s.sendSocial()
	case 0x2206, 0x220b:
		if len(p) < 7 {
			return
		}
		n := int(p[6])
		if n < 1 || n > 51 || len(p) != 7+n {
			return
		}
		memo := strings.TrimRight(string(p[7:]), "\x00")
		if err := db.SocialMemo(s.char.ID, id(), memo, op == 0x220b); err != nil {
			s.log.Printf("social memo: %v", err)
			return
		}
		w := packet.New(op)
		w.U32(id())
		w.U8(uint8(len(memo) + 1))
		w.Bytes(append([]byte(memo), 0))
		s.send(w.MustFinish(), "social memo")
		s.sendSocial()
	case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:39</summary>

[Source branch](../../server/internal/world/dispatch.go#L39)

```go
case 0x2202, 0x2203, 0x2205, 0x2206, 0x2209, 0x220a, 0x220b, 0x220c:
		s.handleSocial(op, p)
```

</details>

<details><summary>handleSocial — server/internal/world/social.go:244</summary>

[Source branch](../../server/internal/world/social.go#L244)

```go
case 0x220c:
		socialState.Lock()
		socialState.searching[s.char.ID] = true
		socialState.Unlock()
		result(0x220c, 1)
		s.sendPartySearch()
```

</details>

<details><summary>applySocial — internal/game/social.go:47</summary>

[Source branch](../../internal/game/social.go#L47)

```go
case proto.FriendAnswer, proto.SocialError, proto.PartySearchRequest:
		r := proto.NewReader(p)
		result := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		v.Result = result
		v.ResultSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:86</summary>

[Source branch](../../internal/app/social.go#L86)

```go
if op == proto.PartySearchRequest {
		id := 405
		if a.state.Social.Result != 0 {
			id = 404
		}
		a.systemMessage(7, id, nil)
	}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 220d

**`0x220D` — PartySearchList**

Sends party search results.

Declarations: [proto.PartySearchList](../../internal/proto/social.go#L18).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendPartySearch (server/internal/world/social.go)](../../server/internal/world/social.go#L252)

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L33), [Apply (internal/game/state.go)](../../internal/game/state.go#L312)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendPartySearch — server/internal/world/social.go</summary>

[Source definition](../../server/internal/world/social.go#L252)

**Field operations in source order** — `w.U8(uint8(min(len(rows), 100)))` → `w.U8(uint8(min(r.Level, 255)))` → `w.U8(r.Class)` → `w.FixedString(r.Name, 21)`.

```go
func (s *Session) sendPartySearch() {
	rows := []db.Character{}
	for _, p := range AllPlayers() {
		socialState.Lock()
		registered := socialState.searching[p.CharacterID]
		socialState.Unlock()
		if !registered {
			continue
		}
		if p.CharacterID == s.char.ID || p.Faction() != s.faction {
			continue
		}
		partyMu.Lock()
		available := partyOf(p) == nil
		partyMu.Unlock()
		if available {
			rows = append(rows, p.Snapshot())
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	w := packet.New(0x220d)
	w.U8(uint8(min(len(rows), 100)))
	for _, r := range rows[:min(len(rows), 100)] {
		w.U8(uint8(min(r.Level, 255)))
		w.U8(r.Class)
		w.FixedString(r.Name, 21)
	}
	s.send(w.MustFinish(), "party search list")
}
```

</details>

<details><summary>DecodePartySearch — internal/proto/social.go</summary>

[Source definition](../../internal/proto/social.go#L62)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodePartySearch(p []byte) ([]PartySearchEntry, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > 100 {
		return nil, fmt.Errorf("party search count")
	}
	rows := make([]PartySearchEntry, n)
	for i := range rows {
		rows[i] = PartySearchEntry{r.U8(), r.U8(), r.Fixed(21)}
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	if r.Remaining() != 0 {
		return nil, fmt.Errorf("party search trailing data")
	}
	return rows, nil
}
```

```go
type PartySearchEntry struct {
	Level, Class uint8
	Name         string
}
```

</details>

### Dispatch and client processing

<details><summary>applySocial — internal/game/social.go:33</summary>

[Source branch](../../internal/game/social.go#L33)

```go
case proto.PartySearchList:
		rows, err := proto.DecodePartySearch(p)
		if err != nil {
			return err
		}
		v.Search = rows
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 220e

**`0x220E` — SocialError**

Reports a social-feature error to the client.

Declarations: [proto.SocialError](../../internal/proto/social.go#L19).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applySocial (internal/game/social.go)](../../internal/game/social.go#L47), [Apply (internal/game/state.go)](../../internal/game/state.go#L312), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L79), [confirmedSocial (internal/app/social.go)](../../internal/app/social.go#L94)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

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

<details><summary>applySocial — internal/game/social.go:47</summary>

[Source branch](../../internal/game/social.go#L47)

```go
case proto.FriendAnswer, proto.SocialError, proto.PartySearchRequest:
		r := proto.NewReader(p)
		result := r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		v.Result = result
		v.ResultSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:312</summary>

[Source branch](../../internal/game/state.go#L312)

```go
case proto.FriendList, proto.FriendInvite, proto.FriendAnswer, proto.FriendAdded, proto.FriendDelete, proto.FriendMemo, proto.FriendPresence, proto.BlockList, proto.BlockAdd, proto.BlockDelete, proto.BlockMemo, proto.PartySearchRequest, proto.PartySearchList, proto.SocialError:
		if err := s.applySocial(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:79</summary>

[Source branch](../../internal/app/social.go#L79)

```go
if op == proto.SocialError {
		id := 403
		if a.state.Social.Result != 0 {
			id = 402
		}
		a.systemMessage(7, id, nil)
	}
```

</details>

<details><summary>confirmedSocial — internal/app/social.go:94</summary>

[Source branch](../../internal/app/social.go#L94)

```go
case proto.FriendAnswer, proto.BlockAdd, proto.FriendDelete, proto.BlockDelete, proto.PartySearchRequest, proto.SocialError, proto.FriendMemo, proto.BlockMemo:
		a.social.pending = false
```

</details>

## Opcode 2401

**`0x2401` — DuelRequest**

Starts a duel invitation and delivers the offer to the opponent.

Declarations: [proto.DuelRequest](../../internal/proto/duel.go#L4).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L258)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L35), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [duelAnnounce (internal/app/duel_messages.go)](../../internal/app/duel_messages.go#L37)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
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

<details><summary>DecodeDuelChallenge — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L25)

**Field operations in source order** — `r.U32()` → `r.U32()`.

```go
func DecodeDuelChallenge(p []byte) (d DuelChallenge, err error) {
	r := NewReader(p)
	d = DuelChallenge{r.U32(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelChallenge struct{ Requester, Target uint32 }
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:258</summary>

[Source branch](../../server/internal/world/duel.go#L258)

```go
case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:35</summary>

[Source branch](../../internal/game/duel.go#L35)

```go
case proto.DuelRequest:
		req, err := proto.DecodeDuelChallenge(p)
		if err != nil {
			return err
		}
		if req.Requester != s.SelfID && req.Target != s.SelfID {
			return fmt.Errorf("duel request not addressed to self")
		}
		d.RequestSerial++
		if req.Requester == s.SelfID {
			d.Phase, d.Opponent = DuelOutgoing, req.Target
		} else {
			d.Phase, d.Opponent = DuelIncoming, req.Requester
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>duelAnnounce — internal/app/duel_messages.go:37</summary>

[Source branch](../../internal/app/duel_messages.go#L37)

```go
case proto.DuelRequest:
		from, to := a.state.SelfID, d.Opponent
		if d.Phase == game.DuelIncoming {
			from, to = to, from
		}
		a.duelSay(7, 5325, map[string]string{"p": a.duelPlayerName(from), "t": a.duelPlayerName(to)})
```

</details>

## Opcode 2402

**`0x2402` — DuelAnswer**

Answers a duel invitation and handles the resulting status in the client.

Declarations: [proto.DuelAnswer](../../internal/proto/duel.go#L5).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L263)

**S→C serializers:** [duelResult (server/internal/world/duel.go)](../../server/internal/world/duel.go#L98)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L49), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [duelAnnounce (internal/app/duel_messages.go)](../../internal/app/duel_messages.go#L43)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelResult — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L98)

**Field operations in source order** — `w.U8(result)` → `w.U32(id)`.

```go
func duelResult(op packet.Opcode, result uint8, id uint32) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(result); w.U32(id) })
}
```

</details>

<details><summary>DuelAnswerPacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L42)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func DuelAnswerPacket(accept bool) []byte {
	w := NewWriter(DuelAnswer)
	if accept {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
```

</details>

<details><summary>DecodeDuelResponse — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L30)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeDuelResponse(p []byte) (d DuelResponse, err error) {
	r := NewReader(p)
	d = DuelResponse{r.U8(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelResponse struct {
	Result uint8
	Player uint32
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

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:263</summary>

[Source branch](../../server/internal/world/duel.go#L263)

```go
case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:49</summary>

[Source branch](../../internal/game/duel.go#L49)

```go
case proto.DuelAnswer, proto.DuelEnd:
		res, err := proto.DecodeDuelResponse(p)
		if err != nil {
			return err
		}
		d.Result = res
		d.ResultSerial++
		if proto.Op(p) == proto.DuelEnd || res.Result != 1 {
			d.Phase = DuelNone
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>duelAnnounce — internal/app/duel_messages.go:43</summary>

[Source branch](../../internal/app/duel_messages.go#L43)

```go
case proto.DuelAnswer: // 0x565044
		id := d.Result.Player
		switch d.Result.Result {
		case 0:
			a.duelSay(7, 5326, player(id))
		case 1:
			a.duelSay(7, 5307, map[string]string{"t": a.duelPlayerName(id)})
		case 2:
			a.duelSay(7, 5327, player(id))
		case 3:
			a.duelSay(7, 5328, nil)
		case 4:
			a.duelSay(7, 5334, player(id))
		}
```

</details>

## Opcode 2403

**`0x2403` — DuelCountdown**

Starts or updates the pre-duel countdown.

Declarations: [proto.DuelCountdown](../../internal/proto/duel.go#L6).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L69), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L43)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDuelCenter — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L35)

**Field operations in source order** — `r.F32()` → `r.F32()`.

```go
func DecodeDuelCenter(p []byte) (x, z float32, err error) {
	r := NewReader(p)
	x, z = r.F32(), r.F32()
	return x, z, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:69</summary>

[Source branch](../../internal/game/duel.go#L69)

```go
case proto.DuelCountdown:
		x, z, err := proto.DecodeDuelCenter(p)
		if err != nil {
			return err
		}
		d.CenterX, d.CenterZ, d.Phase = x, z, DuelCounting
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:43</summary>

[Source branch](../../internal/app/duel.go#L43)

```go
case proto.DuelCountdown:
		v.countdownUntil, v.countdownSaid = a.clock+5, 0
		v.effect = a.startDuelEffect("Effect/duel.EFT", d.CenterX, d.CenterZ)
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
```

</details>

## Opcode 2404

**`0x2404` — DuelStart**

Signals the start of the duel.

Declarations: [proto.DuelStart](../../internal/proto/duel.go#L7).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L75), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L49), [duelAnnounce (internal/app/duel_messages.go)](../../internal/app/duel_messages.go#L57)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDuelEmpty — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L40)

```go
func DecodeDuelEmpty(p []byte) error     { return NewReader(p).Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:75</summary>

[Source branch](../../internal/game/duel.go#L75)

```go
case proto.DuelStart:
		if err := proto.DecodeDuelEmpty(p); err != nil {
			return err
		}
		d.Phase = DuelFighting
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:49</summary>

[Source branch](../../internal/app/duel.go#L49)

```go
case proto.DuelStart:
		if d.Phase == game.DuelFighting {
			if e := a.state.Entities[d.Opponent]; e != nil && e.Kind == game.KindUser {
				a.state.Target = d.Opponent
			}
			a.playUISound("ui_challenge01.ogg") // native 0x421dcd: "start battle!!"
		}
```

</details>

<details><summary>duelAnnounce — internal/app/duel_messages.go:57</summary>

[Source branch](../../internal/app/duel_messages.go#L57)

```go
case proto.DuelStart:
		a.duelSay(0, 5311, nil)
```

</details>

## Opcode 2405

**`0x2405` — DuelResult**

Reports the duel result as one byte. GX sends 1 to the winner and 2 to the loser.

Declarations: [proto.DuelResult](../../internal/proto/duel.go#L8).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelByte (server/internal/world/duel.go)](../../server/internal/world/duel.go#L102)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L80), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L56), [duelAnnounce (internal/app/duel_messages.go)](../../internal/app/duel_messages.go#L59)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelByte — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L102)

**Field operations in source order** — `w.U8(v)`.

```go
func duelByte(op packet.Opcode, v uint8) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(v) })
}
```

</details>

<details><summary>DecodeExchangeByte — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L31)

**Field operations in source order** — `r.U8()`.

```go
func DecodeExchangeByte(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:80</summary>

[Source branch](../../internal/game/duel.go#L80)

```go
case proto.DuelResult:
		value, err := proto.DecodeExchangeByte(p)
		if err != nil {
			return err
		}
		d.Outcome, d.Phase = value, DuelNone
		d.ResultSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:56</summary>

[Source branch](../../internal/app/duel.go#L56)

```go
case proto.DuelResult:
		a.playUISound("ui_challenge02.ogg")
```

</details>

<details><summary>duelAnnounce — internal/app/duel_messages.go:59</summary>

[Source branch](../../internal/app/duel_messages.go#L59)

```go
case proto.DuelResult: // 0x4226b5
		switch d.Outcome {
		case 1:
			a.duelSay(7, 5310, player(a.state.SelfID))
		case 2:
			a.duelSay(7, 5310, player(d.Opponent))
		case 3:
			a.duelSay(7, 5312, nil)
		}
```

</details>

## Opcode 2406

**`0x2406` — DuelEnd**

Requests ending or leaving a duel and handles its end in the client.

Declarations: [proto.DuelEnd](../../internal/proto/duel.go#L9).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L267)

**S→C serializers:** [duelResult (server/internal/world/duel.go)](../../server/internal/world/duel.go#L98)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L49), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L58), [duelAnnounce (internal/app/duel_messages.go)](../../internal/app/duel_messages.go#L68)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelResult — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L98)

**Field operations in source order** — `w.U8(result)` → `w.U32(id)`.

```go
func duelResult(op packet.Opcode, result uint8, id uint32) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(result); w.U32(id) })
}
```

</details>

<details><summary>DuelGiveUpPacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L51)

```go
func DuelGiveUpPacket() []byte       { return NewWriter(DuelEnd).Bytes() }
```

</details>

<details><summary>DecodeDuelResponse — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L30)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeDuelResponse(p []byte) (d DuelResponse, err error) {
	r := NewReader(p)
	d = DuelResponse{r.U8(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelResponse struct {
	Result uint8
	Player uint32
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

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:267</summary>

[Source branch](../../server/internal/world/duel.go#L267)

```go
case 0x2406:
		s.duelGiveUp()
```

</details>

<details><summary>applyDuel — internal/game/duel.go:49</summary>

[Source branch](../../internal/game/duel.go#L49)

```go
case proto.DuelAnswer, proto.DuelEnd:
		res, err := proto.DecodeDuelResponse(p)
		if err != nil {
			return err
		}
		d.Result = res
		d.ResultSerial++
		if proto.Op(p) == proto.DuelEnd || res.Result != 1 {
			d.Phase = DuelNone
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:58</summary>

[Source branch](../../internal/app/duel.go#L58)

```go
case proto.DuelEnd:
		a.playUISound("ui_challenge02.ogg")
```

</details>

<details><summary>duelAnnounce — internal/app/duel_messages.go:68</summary>

[Source branch](../../internal/app/duel_messages.go#L68)

```go
case proto.DuelEnd: // 0x562b55
		id, self := d.Result.Player, d.Result.Player == a.state.SelfID
		switch d.Result.Result {
		case 0:
			a.duelSay(7, 5313, player(id))
		case 1:
			if self {
				a.duelSay(7, 5314, nil)
			} else {
				a.duelSay(7, 5336, player(id))
			}
		case 2:
			winner := a.state.SelfID
			if self {
				winner = d.Opponent
			} else {
				a.duelSay(7, 5315, player(id))
			}
			a.duelSay(7, 5310, player(winner))
		case 3:
			a.duelSay(7, 5329, nil)
		}
```

</details>

## Opcode 2407

**`0x2407` — DuelWindow**

Opens the duel setup window.

Declarations: [proto.DuelWindow](../../internal/proto/duel.go#L10).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L59), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L33)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExchangeStart — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L25)

**Field operations in source order** — `r.U32()` → `r.U8()`.

```go
func DecodeExchangeStart(p []byte) (id uint32, result uint8, err error) {
	r := NewReader(p)
	id = r.U32()
	result = r.U8()
	return id, result, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:59</summary>

[Source branch](../../internal/game/duel.go#L59)

```go
case proto.DuelWindow:
		id, result, err := proto.DecodeExchangeStart(p)
		if err != nil {
			return err
		}
		if result != 0 {
			return fmt.Errorf("duel window result %d", result)
		}
		serial, resultSerial := d.RequestSerial, d.ResultSerial
		*d = DuelState{Phase: DuelWager, Opponent: id, RequestSerial: serial, ResultSerial: resultSerial}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:33</summary>

[Source branch](../../internal/app/duel.go#L33)

```go
case proto.DuelWindow:
		if d.Phase == game.DuelWager {
			a.inventory.open = true
			a.inventory.bag = max(a.inventory.bag, 1)
			a.skills.open = false
			a.status.open = false
			if a.duelMessage != nil {
				a.duelMessage.Visible = false
			}
		}
```

</details>

## Opcode 2408

**`0x2408` — DuelWindowEnd**

Closes the duel wager window. The one-byte status is 0 when setup completes, or 2/3 for the two sides when the window is canceled.

Declarations: [proto.DuelWindowEnd](../../internal/proto/duel.go#L11).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelByte (server/internal/world/duel.go)](../../server/internal/world/duel.go#L102)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L87), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L60)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelByte — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L102)

**Field operations in source order** — `w.U8(v)`.

```go
func duelByte(op packet.Opcode, v uint8) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(v) })
}
```

</details>

<details><summary>DecodeExchangeByte — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L31)

**Field operations in source order** — `r.U8()`.

```go
func DecodeExchangeByte(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:87</summary>

[Source branch](../../internal/game/duel.go#L87)

```go
case proto.DuelWindowEnd:
		value, err := proto.DecodeExchangeByte(p)
		if err != nil {
			return err
		}
		d.WindowResult = value
		if value != 0 {
			d.Phase = DuelNone
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:60</summary>

[Source branch](../../internal/app/duel.go#L60)

```go
case proto.DuelWindowEnd:
		v.quantity = nil
		v.moneyOpen = false
		v.mutation = 0
		v.cancelSent = false
```

</details>

## Opcode 2409

**`0x2409` — DuelReady**

Changes a participant's ready state and shares that state with the opponent.

Declarations: [proto.DuelReady](../../internal/proto/duel.go#L12).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L269)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L96), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L65)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DuelReadyPacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L52)

**Field operations in source order** — `w.U8(v)`.

```go
func DuelReadyPacket(v uint8) []byte { w := NewWriter(DuelReady); w.U8(v); return w.Bytes() }
```

</details>

<details><summary>DecodeExchangeUpdate — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L32)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeExchangeUpdate(p []byte) (u ExchangeUpdate, err error) {
	r := NewReader(p)
	u = ExchangeUpdate{r.U8(), r.U8()}
	return u, r.Err()
}
```

```go
type ExchangeUpdate struct{ Kind, Value uint8 }
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:269</summary>

[Source branch](../../server/internal/world/duel.go#L269)

```go
case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:96</summary>

[Source branch](../../internal/game/duel.go#L96)

```go
case proto.DuelReady:
		u, err := proto.DecodeExchangeUpdate(p)
		if err != nil {
			return err
		}
		if u.Kind < 1 || u.Kind > 3 || u.Value > 1 {
			return fmt.Errorf("invalid duel readiness %d/%d", u.Kind, u.Value)
		}
		if u.Kind&1 != 0 {
			d.OwnReady = u.Value == 0
		}
		if u.Kind&2 != 0 {
			d.OtherReady = u.Value == 0
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:65</summary>

[Source branch](../../internal/app/duel.go#L65)

```go
case proto.DuelReady:
		if u, err := proto.DecodeExchangeUpdate(p); err == nil && (u.Kind == 1 || u.Kind == 3 && u.Value == 1) && v.mutation == 4 {
			v.mutation = 0
		}
```

</details>

## Opcode 240a

**`0x240A` — DuelAdd**

Offers a wager item and reports the local listing.

Declarations: [proto.DuelAdd](../../internal/proto/duel.go#L13).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L273)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L123), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L69)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DuelAddPacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L53)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.Count(count)` → `w.U8(dest)`.

```go
func DuelAddPacket(bag, slot uint8, count uint16, dest uint8) []byte {
	w := NewWriter(DuelAdd)
	w.Raw([]byte{bag, slot})
	w.Count(count)
	w.U8(dest)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeExchangeOwnItem — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L42)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()`.

```go
func DecodeExchangeOwnItem(p []byte) (item ExchangeOwnItem, err error) {
	r := NewReader(p)
	item = ExchangeOwnItem{Bag: r.U8(), Slot: r.U8(), Count: r.Count(), Destination: r.U8()}
	if err = r.Err(); err == nil && item.Destination >= ExchangeSlots {
		err = fmt.Errorf("exchange: invalid slot %d", item.Destination)
	}
	return
}
```

```go
type ExchangeOwnItem struct {
	Bag, Slot, Destination uint8
	Count                  uint16
}
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:273</summary>

[Source branch](../../server/internal/world/duel.go#L273)

```go
case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:123</summary>

[Source branch](../../internal/game/duel.go#L123)

```go
case proto.DuelAdd:
		v, err := proto.DecodeExchangeOwnItem(p)
		if err != nil {
			return err
		}
		it, ok := s.Inventory[[2]uint8{v.Bag, v.Slot}]
		if !ok {
			return fmt.Errorf("duel offered unknown item %d/%d", v.Bag, v.Slot)
		}
		d.Own[v.Destination] = ExchangeOwnOffer{Source: [2]uint8{v.Bag, v.Slot}, Item: proto.ExchangeItem{Type: it.Type, TypeID: it.TypeID, Count: v.Count, Quality: it.Quality, Gems: it.Gems, Craft: it.Craft}}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:69</summary>

[Source branch](../../internal/app/duel.go#L69)

```go
case proto.DuelAdd:
		if item, err := proto.DecodeExchangeOwnItem(p); err == nil && v.mutation == 1 && item.Destination == v.slot {
			v.mutation = 0
		}
```

</details>

## Opcode 240b

**`0x240B` — DuelRemove**

Removes a wager item and reports the change.

Declarations: [proto.DuelRemove](../../internal/proto/duel.go#L14).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L281)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L139), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L73)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DuelRemovePacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L60)

**Field operations in source order** — `w.U8(slot)`.

```go
func DuelRemovePacket(slot uint8) []byte  { w := NewWriter(DuelRemove); w.U8(slot); return w.Bytes() }
```

</details>

<details><summary>DecodeExchangeUpdate — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L32)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeExchangeUpdate(p []byte) (u ExchangeUpdate, err error) {
	r := NewReader(p)
	u = ExchangeUpdate{r.U8(), r.U8()}
	return u, r.Err()
}
```

```go
type ExchangeUpdate struct{ Kind, Value uint8 }
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:281</summary>

[Source branch](../../server/internal/world/duel.go#L281)

```go
case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:139</summary>

[Source branch](../../internal/game/duel.go#L139)

```go
case proto.DuelRemove:
		u, err := proto.DecodeExchangeUpdate(p)
		if err != nil {
			return err
		}
		if u.Value >= proto.ExchangeSlots {
			return fmt.Errorf("invalid duel wager slot %d", u.Value)
		}
		switch u.Kind {
		case 1:
			d.Own[u.Value] = ExchangeOwnOffer{}
		case 2:
			d.Other[u.Value] = proto.ExchangeItem{}
		default:
			return fmt.Errorf("invalid duel removal side %d", u.Kind)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:73</summary>

[Source branch](../../internal/app/duel.go#L73)

```go
case proto.DuelRemove:
		if u, err := proto.DecodeExchangeUpdate(p); err == nil && u.Kind == 1 && v.mutation == 2 && u.Value == v.slot {
			v.mutation = 0
		}
```

</details>

## Opcode 240c

**`0x240C` — DuelMoney**

Changes the money offered as a duel wager and shares the update.

Declarations: [proto.DuelMoney](../../internal/proto/duel.go#L15).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L244), [handleDuel (server/internal/world/duel.go)](../../server/internal/world/duel.go#L285)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L110), [Apply (internal/game/state.go)](../../internal/game/state.go#L677), [confirmedDuel (internal/app/duel.go)](../../internal/app/duel.go#L77)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DuelMoneyPacket — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L61)

**Field operations in source order** — `w.U32(money)`.

```go
func DuelMoneyPacket(money uint32) []byte { w := NewWriter(DuelMoney); w.U32(money); return w.Bytes() }
```

</details>

<details><summary>DecodeExchangeMoney — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L37)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeExchangeMoney(p []byte) (m ExchangeMoneyUpdate, err error) {
	r := NewReader(p)
	m = ExchangeMoneyUpdate{r.U8(), r.U32()}
	return m, r.Err()
}
```

```go
type ExchangeMoneyUpdate struct {
	Kind  uint8
	Money uint32
}
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L252)

**Field operations in source order** — `packet.U32(p[2:])` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `packet.U32(p[2:])`.

```go
func (s *Session) handleDuel(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2401:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.duelRequest(id)
		}
	case 0x2402:
		if len(p) >= 3 {
			s.duelAnswer(p[2] != 0)
		}
	case 0x2406:
		s.duelGiveUp()
	case 0x2409:
		if len(p) >= 3 {
			s.duelReady(p[2])
		}
	case 0x240A:
		if len(p) >= 6 {
			r := packet.NewReader(p)
			bag, slot, count, dest := r.U8(), r.U8(), r.Count(), r.U8()
			if r.Err() == nil {
				s.duelAddItem(bag, slot, count, dest)
			}
		}
	case 0x240B:
		if len(p) >= 3 {
			s.duelRemoveItem(p[2])
		}
	case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:244</summary>

[Source branch](../../server/internal/world/dispatch.go#L244)

```go
case 0x2401, 0x2402, 0x2406, 0x2409, 0x240A, 0x240B, 0x240C:
		s.handleDuel(op, p)
```

</details>

<details><summary>handleDuel — server/internal/world/duel.go:285</summary>

[Source branch](../../server/internal/world/duel.go#L285)

```go
case 0x240C:
		if len(p) >= 6 {
			m, _ := packet.U32(p[2:])
			s.duelMoney(m)
		}
```

</details>

<details><summary>applyDuel — internal/game/duel.go:110</summary>

[Source branch](../../internal/game/duel.go#L110)

```go
case proto.DuelMoney:
		u, err := proto.DecodeExchangeMoney(p)
		if err != nil {
			return err
		}
		switch u.Kind {
		case 1:
			d.OwnMoney = u.Money
		case 2:
			d.OtherMoney = u.Money
		default:
			return fmt.Errorf("invalid duel money side %d", u.Kind)
		}
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedDuel — internal/app/duel.go:77</summary>

[Source branch](../../internal/app/duel.go#L77)

```go
case proto.DuelMoney:
		if u, err := proto.DecodeExchangeMoney(p); err == nil && u.Kind == 1 && v.mutation == 3 {
			v.mutation = 0
		}
```

</details>

## Opcode 240d

**`0x240D` — DuelAddOther**

Shows a wager item offered by the opponent.

Declarations: [proto.DuelAddOther](../../internal/proto/duel.go#L16).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyDuel (internal/game/duel.go)](../../internal/game/duel.go#L133), [Apply (internal/game/state.go)](../../internal/game/state.go#L677)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeExchangePartnerItem — internal/proto/exchange.go</summary>

[Source definition](../../internal/proto/exchange.go#L50)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U16()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodeExchangePartnerItem(p []byte) (slot uint8, item ExchangeItem, err error) {
	r := NewReader(p)
	slot = r.U8()
	item.Type, item.TypeID, item.Count = r.U8(), r.U8(), r.Count()
	item.Quality = r.U16()
	for i := range item.Gems {
		item.Gems[i] = r.U8()
	}
	item.Craft = r.Fixed(21)
	if err = r.Err(); err == nil && slot >= ExchangeSlots {
		err = fmt.Errorf("exchange: invalid slot %d", slot)
	}
	return
}
```

```go
type ExchangeItem struct {
	Type, TypeID uint8
	Count        uint16
	Quality      uint16
	Gems         [6]uint8
	Craft        string
}
```

</details>

### Dispatch and client processing

<details><summary>applyDuel — internal/game/duel.go:133</summary>

[Source branch](../../internal/game/duel.go#L133)

```go
case proto.DuelAddOther:
		slot, it, err := proto.DecodeExchangePartnerItem(p)
		if err != nil {
			return err
		}
		d.Other[slot] = it
```

</details>

<details><summary>Apply — internal/game/state.go:677</summary>

[Source branch](../../internal/game/state.go#L677)

```go
case proto.DuelRequest, proto.DuelAnswer, proto.DuelCountdown, proto.DuelStart, proto.DuelResult, proto.DuelEnd, proto.DuelWindow, proto.DuelWindowEnd, proto.DuelReady, proto.DuelAdd, proto.DuelRemove, proto.DuelMoney, proto.DuelAddOther:
		if err := s.applyDuel(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 2501

**`0x2501` — GuildDuelRequest**

Sends a guild duel invitation and delivers it to its recipient.

Declarations: [proto.GuildDuelRequest](../../internal/proto/guild_duel.go#L4).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L246), [handleGuildDuel (server/internal/world/guildduel.go)](../../server/internal/world/guildduel.go#L125)

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L25), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L29)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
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

<details><summary>DecodeDuelChallenge — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L25)

**Field operations in source order** — `r.U32()` → `r.U32()`.

```go
func DecodeDuelChallenge(p []byte) (d DuelChallenge, err error) {
	r := NewReader(p)
	d = DuelChallenge{r.U32(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelChallenge struct{ Requester, Target uint32 }
```

</details>

<details><summary>handleGuildDuel — server/internal/world/guildduel.go</summary>

[Source definition](../../server/internal/world/guildduel.go#L120)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handleGuildDuel(op packet.Opcode, p []byte) {
	if s.player == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2501:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.guildDuelRequest(id)
		}
	case 0x2502:
		if len(p) >= 3 {
			s.guildDuelAnswer(p[2] != 0)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:246</summary>

[Source branch](../../server/internal/world/dispatch.go#L246)

```go
case 0x2501, 0x2502:
		s.handleGuildDuel(op, p)
```

</details>

<details><summary>handleGuildDuel — server/internal/world/guildduel.go:125</summary>

[Source branch](../../server/internal/world/guildduel.go#L125)

```go
case 0x2501:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.guildDuelRequest(id)
		}
```

</details>

<details><summary>applyGuildDuel — internal/game/guild_duel.go:25</summary>

[Source branch](../../internal/game/guild_duel.go#L25)

```go
case proto.GuildDuelRequest:
		request, err := proto.DecodeDuelChallenge(p)
		if err != nil {
			return err
		}
		if request.Requester != s.SelfID && request.Target != s.SelfID {
			return fmt.Errorf("guild duel request not addressed to self")
		}
		d.RequestSerial++
		d.deathLeavePending = false
		d.Active = false
		if request.Requester == s.SelfID {
			d.Phase, d.Opponent = DuelOutgoing, request.Target
		} else {
			d.Phase, d.Opponent = DuelIncoming, request.Requester
		}
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:29</summary>

[Source branch](../../internal/app/guild_duel.go#L29)

```go
case proto.GuildDuelRequest: // 0x562d00
		if d.Phase == game.DuelIncoming {
			v.inviteUntil = a.clock + 10
		} else {
			a.duelSay(7, 5340, map[string]string{"p": a.duelPlayerName(a.state.SelfID), "t": a.duelPlayerName(d.Opponent)})
		}
```

</details>

## Opcode 2502

**`0x2502` — GuildDuelAnswer**

Answers a guild duel invitation and handles its status in the client.

Declarations: [proto.GuildDuelAnswer](../../internal/proto/guild_duel.go#L5).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L246), [handleGuildDuel (server/internal/world/guildduel.go)](../../server/internal/world/guildduel.go#L130)

**S→C serializers:** [duelResult (server/internal/world/duel.go)](../../server/internal/world/duel.go#L98)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L41), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L35)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelResult — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L98)

**Field operations in source order** — `w.U8(result)` → `w.U32(id)`.

```go
func duelResult(op packet.Opcode, result uint8, id uint32) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(result); w.U32(id) })
}
```

</details>

<details><summary>GuildDuelAnswerPacket — internal/proto/guild_duel.go</summary>

[Source definition](../../internal/proto/guild_duel.go#L23)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func GuildDuelAnswerPacket(accept bool) []byte {
	w := NewWriter(GuildDuelAnswer)
	if accept {
		w.U8(1)
	} else {
		w.U8(0)
	}
	return w.Bytes()
}
```

</details>

<details><summary>DecodeDuelResponse — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L30)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeDuelResponse(p []byte) (d DuelResponse, err error) {
	r := NewReader(p)
	d = DuelResponse{r.U8(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelResponse struct {
	Result uint8
	Player uint32
}
```

</details>

<details><summary>handleGuildDuel — server/internal/world/guildduel.go</summary>

[Source definition](../../server/internal/world/guildduel.go#L120)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handleGuildDuel(op packet.Opcode, p []byte) {
	if s.player == nil || s.char == nil {
		return
	}
	switch op {
	case 0x2501:
		if len(p) >= 6 {
			id, _ := packet.U32(p[2:])
			s.guildDuelRequest(id)
		}
	case 0x2502:
		if len(p) >= 3 {
			s.guildDuelAnswer(p[2] != 0)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:246</summary>

[Source branch](../../server/internal/world/dispatch.go#L246)

```go
case 0x2501, 0x2502:
		s.handleGuildDuel(op, p)
```

</details>

<details><summary>handleGuildDuel — server/internal/world/guildduel.go:130</summary>

[Source branch](../../server/internal/world/guildduel.go#L130)

```go
case 0x2502:
		if len(p) >= 3 {
			s.guildDuelAnswer(p[2] != 0)
		}
```

</details>

<details><summary>applyGuildDuel — internal/game/guild_duel.go:41</summary>

[Source branch](../../internal/game/guild_duel.go#L41)

```go
case proto.GuildDuelAnswer:
		response, err := proto.DecodeDuelResponse(p)
		if err != nil {
			return err
		}
		d.Response = response
		d.ResultSerial++
		if response.Result != 1 {
			d.Phase = DuelNone
			d.Active = false
		}
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:35</summary>

[Source branch](../../internal/app/guild_duel.go#L35)

```go
case proto.GuildDuelAnswer: // 0x562dd0
		id := d.Response.Player
		_, seen := a.state.Entities[id]
		switch {
		case d.Response.Result == 0 && seen:
			a.duelSay(7, 5341, player(id))
		case d.Response.Result == 0:
			a.duelSay(7, 5342, nil)
		case d.Response.Result == 2 && seen:
			a.duelSay(7, 5343, player(id))
		case d.Response.Result == 2:
			a.duelSay(7, 5344, nil)
		case d.Response.Result == 3 && id != a.state.SelfID:
			a.duelSay(7, 5345, nil)
		default:
			return
		}
		hide()
		a.playUISound("ui_error001.ogg")
```

</details>

## Opcode 2503

**`0x2503` — GuildDuelCountdown**

Starts or updates the guild duel countdown.

Declarations: [proto.GuildDuelCountdown](../../internal/proto/guild_duel.go#L6).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L52), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L54)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeGuildDuelCenter — internal/proto/guild_duel.go</summary>

[Source definition](../../internal/proto/guild_duel.go#L17)

**Field operations in source order** — `r.F32()` → `r.F32()` → `r.U32()`.

```go
func DecodeGuildDuelCenter(p []byte) (GuildDuelCenter, error) {
	r := NewReader(p)
	v := GuildDuelCenter{X: r.F32(), Z: r.F32(), OpponentGuild: r.U32()}
	return v, r.Err()
}
```

```go
type GuildDuelCenter struct {
	X, Z          float32
	OpponentGuild uint32
}
```

</details>

### Dispatch and client processing

<details><summary>applyGuildDuel — internal/game/guild_duel.go:52</summary>

[Source branch](../../internal/game/guild_duel.go#L52)

```go
case proto.GuildDuelCountdown:
		center, err := proto.DecodeGuildDuelCenter(p)
		if err != nil {
			return err
		}
		d.CenterX, d.CenterZ, d.OpponentGuild = center.X, center.Z, center.OpponentGuild
		d.Phase, d.Active = DuelCounting, true
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:54</summary>

[Source branch](../../internal/app/guild_duel.go#L54)

```go
case proto.GuildDuelCountdown:
		a.duel.countdownUntil, a.duel.countdownSaid = a.clock+5, 0
		a.duel.guildEffect = a.startDuelEffect("Effect/Guild.EFT", d.CenterX, d.CenterZ)
		hide()
```

</details>

## Opcode 2504

**`0x2504` — GuildDuelStart**

Signals the start of a guild duel.

Declarations: [proto.GuildDuelStart](../../internal/proto/guild_duel.go#L7).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L59), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L58)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDuelEmpty — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L40)

```go
func DecodeDuelEmpty(p []byte) error     { return NewReader(p).Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyGuildDuel — internal/game/guild_duel.go:59</summary>

[Source branch](../../internal/game/guild_duel.go#L59)

```go
case proto.GuildDuelStart:
		if err := proto.DecodeDuelEmpty(p); err != nil {
			return err
		}
		d.Phase = DuelFighting
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:58</summary>

[Source branch](../../internal/app/guild_duel.go#L58)

```go
case proto.GuildDuelStart:
		a.duelSay(0, 5316, nil)
```

</details>

## Opcode 2505

**`0x2505` — GuildDuelResult**

Reports a guild duel result to participants using the one-byte winner or loser status.

Declarations: [proto.GuildDuelResult](../../internal/proto/guild_duel.go#L8).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelByte (server/internal/world/duel.go)](../../server/internal/world/duel.go#L102)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L64), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L71)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelByte — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L102)

**Field operations in source order** — `w.U8(v)`.

```go
func duelByte(op packet.Opcode, v uint8) []byte {
	return duelPacket(op, func(w *packet.Writer) { w.U8(v) })
}
```

</details>

<details><summary>DecodeU8 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L210)

**Field operations in source order** — `r.U8()`.

```go
func DecodeU8(p []byte) (uint8, error) { r := NewReader(p); v := r.U8(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>applyGuildDuel — internal/game/guild_duel.go:64</summary>

[Source branch](../../internal/game/guild_duel.go#L64)

```go
case proto.GuildDuelResult:
		result, err := proto.DecodeU8(p)
		if err != nil {
			return err
		}
		d.Outcome, d.Phase, d.Active = result, DuelNone, false
		d.ResultSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:71</summary>

[Source branch](../../internal/app/guild_duel.go#L71)

```go
case proto.GuildDuelResult: // 0x421f90
		name := a.state.Guild.Name
		if d.Outcome == 2 {
			name = a.state.Guild.Directory[d.OpponentGuild].Name
		}
		if d.Outcome == 1 || d.Outcome == 2 {
			a.duelSay(7, 5317, map[string]string{"b": name})
		} else {
			a.duelSay(7, 5312, nil)
		}
```

</details>

## Opcode 2506

**`0x2506` — GuildDuelLeave**

Notifies the client that a participant left the guild duel.

Declarations: [proto.GuildDuelLeave](../../internal/proto/guild_duel.go#L9).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [duelPacket (server/internal/world/duel.go)](../../server/internal/world/duel.go#L90)

**Client receive paths:** [applyGuildDuel (internal/game/guild_duel.go)](../../internal/game/guild_duel.go#L71), [Apply (internal/game/state.go)](../../internal/game/state.go#L665), [confirmedGuildDuel (internal/app/guild_duel.go)](../../internal/app/guild_duel.go#L60)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>duelPacket — server/internal/world/duel.go</summary>

[Source definition](../../server/internal/world/duel.go#L90)

```go
func duelPacket(op packet.Opcode, write func(*packet.Writer)) []byte {
	w := packet.New(op)
	if write != nil {
		write(w)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeDuelResponse — internal/proto/duel.go</summary>

[Source definition](../../internal/proto/duel.go#L30)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodeDuelResponse(p []byte) (d DuelResponse, err error) {
	r := NewReader(p)
	d = DuelResponse{r.U8(), r.U32()}
	return d, r.Err()
}
```

```go
type DuelResponse struct {
	Result uint8
	Player uint32
}
```

</details>

### Dispatch and client processing

<details><summary>applyGuildDuel — internal/game/guild_duel.go:71</summary>

[Source branch](../../internal/game/guild_duel.go#L71)

```go
case proto.GuildDuelLeave:
		leave, err := proto.DecodeDuelResponse(p)
		if err != nil {
			return err
		}
		d.LastLeave = leave
		d.LeaveSerial++
		if leave.Player == s.SelfID {
			// Rapture sends this before 0x0504 only for a death caused by
			// an opponent in the guild duel. Other deaths send it after.
			if leave.Result == 3 && d.Active && !s.Self.Dead {
				d.deathLeavePending = true
			}
			d.Active, d.Phase = false, DuelNone // out of it; 0x2505 still follows
		}
```

</details>

<details><summary>Apply — internal/game/state.go:665</summary>

[Source branch](../../internal/game/state.go#L665)

```go
case proto.GuildDuelRequest, proto.GuildDuelAnswer, proto.GuildDuelCountdown, proto.GuildDuelStart, proto.GuildDuelResult, proto.GuildDuelLeave:
		if err := s.applyGuildDuel(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedGuildDuel — internal/app/guild_duel.go:60</summary>

[Source branch](../../internal/app/guild_duel.go#L60)

```go
case proto.GuildDuelLeave: // 0x421e00 and, for deaths, 0x42278d
		id, self := d.LastLeave.Player, d.LastLeave.Player == a.state.SelfID
		own, other := 5332, 5333
		if d.LastLeave.Result == 3 {
			own, other = 5337, 5338
		}
		if self {
			a.duelSay(7, own, nil)
		} else {
			a.duelSay(7, other, player(id))
		}
```

</details>
