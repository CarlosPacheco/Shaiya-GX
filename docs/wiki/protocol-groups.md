# Protocol: Party, raid and group resources

> Generated from Go source by `tools/generate_server_reference.py`; do not edit by hand.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0B01`](#opcode-0b01) | PartyRoster |
| [`0x0B02`](#opcode-0b02) | PartyInvite |
| [`0x0B03`](#opcode-0b03) | PartyAnswer |
| [`0x0B04`](#opcode-0b04) | PartyJoined |
| [`0x0B05`](#opcode-0b05) | PartyLeft |
| [`0x0B06`](#opcode-0b06) | PartyExpelled |
| [`0x0B07`](#opcode-0b07) | PartyLeader |
| [`0x0B09`](#opcode-0b09) | PartyInviteName |
| [`0x0B0B`](#opcode-0b0b) | RaidRoster |
| [`0x0B0C`](#opcode-0b0c) | RaidJoined |
| [`0x0B0D`](#opcode-0b0d) | PartyLeaveAlt |
| [`0x0B0E`](#opcode-0b0e) | RaidConvert |
| [`0x0B0F`](#opcode-0b0f) | RaidDivision |
| [`0x0B10`](#opcode-0b10) | RaidAutoJoin |
| [`0x0B11`](#opcode-0b11) | RaidAutoJoinName |
| [`0x0B12`](#opcode-0b12) | RaidSwap |
| [`0x0B13`](#opcode-0b13) | RaidSubLeader |
| [`0x0B14`](#opcode-0b14) | RaidInvite |
| [`0x0B15`](#opcode-0b15) | RaidAnswer |
| [`0x0B16`](#opcode-0b16) | RaidDisband |
| [`0x0B17`](#opcode-0b17) | RaidLeader |
| [`0x0B18`](#opcode-0b18) | RaidInviteName |
| [`0x0B19`](#opcode-0b19) | RaidError |
| [`0x0B1A`](#opcode-0b1a) | RaidExpel |
| [`0x0C03`](#opcode-0c03) | PartyPools |
| [`0x0C04`](#opcode-0c04) | PartyEffectAdd |
| [`0x0C05`](#opcode-0c05) | PartyEffectRemove |
| [`0x0C07`](#opcode-0c07) | PartyMove |
| [`0x0C09`](#opcode-0c09) | PartyLevel |
| [`0x0C0C`](#opcode-0c0c) | RaidPools |
| [`0x0C0E`](#opcode-0c0e) | RaidEffectAdd |
| [`0x0C10`](#opcode-0c10) | RaidEffectRemove |
| [`0x0C12`](#opcode-0c12) | RaidMove |
| [`0x0C13`](#opcode-0c13) | RaidLevel |

## Opcode 0b01

**`0x0B01` — PartyRoster**

Sends the party member roster.

Declarations: [packet.PartyRoster](../../server/internal/packet/packet.go#L42), [proto.PartyRoster](../../internal/proto/opcodes.go#L26).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [enterParty (server/internal/world/party.go)](../../server/internal/world/party.go#L234)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L62), [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>enterParty — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L234)

**Field operations in source order** — `w.U8(uint8(pt.leader))` → `w.U8(uint8(len(pt.members)))`.

```go
func enterParty(pt *party, p *ConnectedPlayer) bool {
	if pt.isRaid() {
		return enterRaid(pt, p)
	}
	if len(pt.members) >= partyMax {
		return false
	}
	if len(pt.members) > 0 {
		w := packet.New(packet.PartyJoined)
		writePartyMember(w, p)
		pt.send(w.MustFinish(), "0x0B04 party member joined")
	}
	w := packet.New(packet.PartyRoster)
	w.U8(uint8(pt.leader))
	w.U8(uint8(len(pt.members)))
	for _, m := range pt.members {
		writePartyMember(w, m)
	}
	p.Send(w.MustFinish(), "0x0B01 party roster")
	pt.members = append(pt.members, p)
	pt.lootJoin(p.CharacterID, time.Now())
	p.party, p.inviterID = pt, 0
	pt.refreshLevel()
	partyBadge(p)
	return true
}
```

</details>

<details><summary>DecodePartyList — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L46)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodePartyList(p []byte) (list PartyList, err error) {
	r := NewReader(p)
	list.LeaderIndex = r.U8()
	n := int(r.U8())
	// Native scratch contains eight records; the normal party has at most seven.
	if n > 8 {
		return list, fmt.Errorf("party: invalid member count %d", n)
	}
	if n > r.Remaining()/67 {
		return list, ErrShort
	}
	list.Members = make([]PartyMember, n)
	for i := range list.Members {
		list.Members[i] = readPartyMember(r)
	}
	return list, r.Err()
}
```

```go
type PartyMember struct {
	ID                              uint32
	Name                            string
	Level                           uint16
	Class                           uint8
	HP, MaxHP, MP, MaxMP, SP, MaxSP uint32
	Instance                        uint16
	X, Y, Z                         float32
	Effects                         []PartyEffect
}
```

```go
type PartyList struct {
	LeaderIndex uint8
	Members     []PartyMember
}
```

</details>

### Dispatch and client processing

<details><summary>applyParty — internal/game/party.go:62</summary>

[Source branch](../../internal/game/party.go#L62)

```go
case proto.PartyRoster:
		list, err := proto.DecodePartyList(p)
		if err != nil {
			return err
		}
		leader := s.SelfID
		if len(list.Members) > 0 {
			if int(list.LeaderIndex) >= len(list.Members) {
				return fmt.Errorf("party: invalid leader index %d", list.LeaderIndex)
			}
			leader = list.Members[list.LeaderIndex].ID
		}
		seen := map[uint32]bool{}
		for _, m := range list.Members {
			if m.ID == 0 || seen[m.ID] {
				return fmt.Errorf("party: invalid or duplicate member %d", m.ID)
			}
			seen[m.ID] = true
		}
		members := list.Members
		// Rapture enterParty sends the roster before appending the entering self.
		if !seen[s.SelfID] && s.SelfID != 0 {
			members = append(members, s.SelfPartyMember())
		}
		s.Party.Members, s.Party.Leader = members, leader
		s.Party.InviteID, s.Party.InviteName = 0, ""
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b02

**`0x0B02` — PartyInvite**

Invites another character to a party by ID and delivers the prompt.

Declarations: [packet.PartyInvite](../../server/internal/packet/packet.go#L43), [proto.PartyInvite](../../internal/proto/opcodes.go#L27).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L126)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L101), [Apply (internal/game/state.go)](../../internal/game/state.go#L653), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L313)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handlePartyInvite — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L315)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handlePartyInvite(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	var target *ConnectedPlayer
	var targetID uint32
	if op == packet.PartyInvite {
		if len(p) < 6 {
			return
		}
		targetID, _ = packet.U32(p[2:])
		if targetID == me.CharacterID {
			partyError(me, partyErrNoTarget, targetID)
			return
		}
		if t := FindPlayerByID(targetID); t != nil && t.MapID() == me.MapID() {
			target = t
		}
	} else {
		if len(p) < 23 {
			return
		}
		if t := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " ")); t != nil && t != me && t.MapID() == me.MapID() {
			target, targetID = t, t.CharacterID
		}
	}
	s.partyInviteTarget(me, target, targetID, op, false)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:126</summary>

[Source branch](../../server/internal/world/dispatch.go#L126)

```go
case packet.PartyInvite, packet.PartyInviteName:
		s.handlePartyInvite(op, p)
```

</details>

<details><summary>applyParty — internal/game/party.go:101</summary>

[Source branch](../../internal/game/party.go#L101)

```go
case proto.PartyInvite:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return err
		}
		s.Party.InviteID, s.Party.InviteName = id, ""
		s.Party.RaidInvite = false
		if e := s.Entities[id]; e != nil && e.Shape != nil {
			s.Party.InviteName = e.Shape.Name
		}
		s.Party.InviteSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:313</summary>

[Source branch](../../internal/app/system_chat.go#L313)

```go
case proto.PartyInvite, proto.PartyInviteName:
		name := s.Party.InviteName
		if name == "" {
			name = a.chatEntityName(s.Party.InviteID)
		}
		a.systemMessage(17, 204, map[string]string{"p": name})
```

</details>

## Opcode 0b03

**`0x0B03` — PartyAnswer**

Answers a party invitation and reports the result.

Declarations: [packet.PartyAnswer](../../server/internal/packet/packet.go#L44), [proto.PartyAnswer](../../internal/proto/opcodes.go#L28).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L130)

**S→C serializers:** [partyError (server/internal/world/party.go)](../../server/internal/world/party.go#L207)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L126), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyError — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L207)

**Field operations in source order** — `w.U8(code)` → `w.U32(id)`.

```go
func partyError(to *ConnectedPlayer, code uint8, id uint32) {
	w := packet.New(packet.PartyAnswer)
	w.U8(code)
	w.U32(id)
	to.Send(w.MustFinish(), "0x0B03 party error")
}
```

</details>

<details><summary>PartyAnswerPacket — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L85)

**Field operations in source order** — `w.U8(0)` → `w.U8(1)` → `w.U32(characterID)`.

```go
func PartyAnswerPacket(accept bool, characterID uint32) []byte {
	w := NewWriter(PartyAnswer)
	if accept {
		w.U8(0)
	} else {
		w.U8(1)
	}
	w.U32(characterID)
	return w.Bytes()
}
```

</details>

<details><summary>DecodePartyReply — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L68)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodePartyReply(p []byte) (PartyReply, error) {
	r := NewReader(p)
	m := PartyReply{r.U8(), r.U32()}
	return m, r.Err()
}
```

```go
type PartyReply struct {
	Result uint8
	ID     uint32
}
```

</details>

<details><summary>handlePartyAnswer — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L405)

```go
func (s *Session) handlePartyAnswer(p []byte) {
	me := s.player
	if me == nil || len(p) < 3 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	inviterID, anyMap, deadline := me.inviterID, me.inviteAnyMap, me.inviteDeadline
	me.inviterID, me.inviteAnyMap = 0, false
	if inviterID == 0 || !time.Now().Before(deadline) || partyOf(me) != nil {
		return
	}
	inviter := FindPlayerByID(inviterID)
	if inviter == nil || (!anyMap && inviter.MapID() != me.MapID()) {
		return
	}
	if p[2] != 0 {
		partyError(inviter, partyErrDeclined, me.CharacterID)
		return
	}
	pt := partyOf(inviter)
	if pt == nil {
		nextPartyID++
		pt = &party{id: nextPartyID, itemDivision: 1}
		enterParty(pt, inviter)
	} else if pt.leaderPlayer() != inviter {
		partyError(inviter, partyErrBusy, me.CharacterID)
		return
	}
	if !enterParty(pt, me) {
		partyError(inviter, partyErrBusy, me.CharacterID)
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:130</summary>

[Source branch](../../server/internal/world/dispatch.go#L130)

```go
case packet.PartyAnswer:
		s.handlePartyAnswer(p)
```

</details>

<details><summary>applyParty — internal/game/party.go:126</summary>

[Source branch](../../internal/game/party.go#L126)

```go
case proto.PartyAnswer:
		reply, err := proto.DecodePartyReply(p)
		if err != nil {
			return err
		}
		s.Party.Reply = reply
		s.Party.ReplySerial++
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b04

**`0x0B04` — PartyJoined**

Announces a new member to the party.

Declarations: [packet.PartyJoined](../../server/internal/packet/packet.go#L45), [proto.PartyJoined](../../internal/proto/opcodes.go#L29).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [enterParty (server/internal/world/party.go)](../../server/internal/world/party.go#L234)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L88), [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L653), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L319)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>enterParty — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L234)

**Field operations in source order** — `w.U8(uint8(pt.leader))` → `w.U8(uint8(len(pt.members)))`.

```go
func enterParty(pt *party, p *ConnectedPlayer) bool {
	if pt.isRaid() {
		return enterRaid(pt, p)
	}
	if len(pt.members) >= partyMax {
		return false
	}
	if len(pt.members) > 0 {
		w := packet.New(packet.PartyJoined)
		writePartyMember(w, p)
		pt.send(w.MustFinish(), "0x0B04 party member joined")
	}
	w := packet.New(packet.PartyRoster)
	w.U8(uint8(pt.leader))
	w.U8(uint8(len(pt.members)))
	for _, m := range pt.members {
		writePartyMember(w, m)
	}
	p.Send(w.MustFinish(), "0x0B01 party roster")
	pt.members = append(pt.members, p)
	pt.lootJoin(p.CharacterID, time.Now())
	p.party, p.inviterID = pt, 0
	pt.refreshLevel()
	partyBadge(p)
	return true
}
```

</details>

<details><summary>DecodePartyJoined — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L63)

```go
func DecodePartyJoined(p []byte) (PartyMember, error) {
	r := NewReader(p)
	m := readPartyMember(r)
	return m, r.Err()
}
```

```go
type PartyMember struct {
	ID                              uint32
	Name                            string
	Level                           uint16
	Class                           uint8
	HP, MaxHP, MP, MaxMP, SP, MaxSP uint32
	Instance                        uint16
	X, Y, Z                         float32
	Effects                         []PartyEffect
}
```

</details>

### Dispatch and client processing

<details><summary>applyParty — internal/game/party.go:88</summary>

[Source branch](../../internal/game/party.go#L88)

```go
case proto.PartyJoined:
		m, err := proto.DecodePartyJoined(p)
		if err != nil {
			return err
		}
		if m.ID == 0 {
			return fmt.Errorf("party: zero member ID")
		}
		if old := s.Party.Member(m.ID); old != nil {
			*old = m
		} else {
			s.Party.Members = append(s.Party.Members, m)
		}
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:319</summary>

[Source branch](../../internal/app/system_chat.go#L319)

```go
case proto.PartyJoined:
		a.playUISound("ui_party002.ogg") // native 0x574544: you or a member joined the party
		if m, err := proto.DecodePartyJoined(p); err == nil {
			id := 205
			if m.ID == s.SelfID {
				id = 207
			}
			a.systemMessage(3, id, map[string]string{"p": m.Name})
		}
```

</details>

## Opcode 0b05

**`0x0B05` — PartyLeft**

Handles leaving a party and the client-side removal of a party member.

Declarations: [packet.PartyLeft](../../server/internal/packet/packet.go#L46), [proto.PartyLeft](../../internal/proto/opcodes.go#L30).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L132)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L133), [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L653), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L328)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>PartyLeavePacket — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L95)

```go
func PartyLeavePacket() []byte           { return NewWriter(PartyLeft).Bytes() }
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:132</summary>

[Source branch](../../server/internal/world/dispatch.go#L132)

```go
case packet.PartyLeft, packet.PartyLeaveAlt:
		s.handlePartyLeave()
```

</details>

<details><summary>applyParty — internal/game/party.go:133</summary>

[Source branch](../../internal/game/party.go#L133)

```go
case proto.PartyLeft, proto.PartyExpelled:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return err
		}
		if id == s.SelfID {
			s.Party.Members, s.Party.Leader = nil, 0
			return nil
		}
		for i, m := range s.Party.Members {
			if m.ID == id {
				s.Party.Members = append(s.Party.Members[:i], s.Party.Members[i+1:]...)
				break
			}
		}
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:328</summary>

[Source branch](../../internal/app/system_chat.go#L328)

```go
case proto.PartyLeft, proto.PartyExpelled:
		if id, err := proto.DecodeU32(p); err == nil && id == s.SelfID {
			a.systemMessage(3, 358, nil)
		}
```

</details>

## Opcode 0b06

**`0x0B06` — PartyExpelled**

Requests expulsion and reports the removed party member.

Declarations: [packet.PartyExpelled](../../server/internal/packet/packet.go#L47), [proto.PartyExpelled](../../internal/proto/opcodes.go#L31).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L134)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L133), [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L653), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L328)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handlePartyExpel — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L451)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handlePartyExpel(p []byte) {
	if s.player == nil || len(p) < 6 {
		return
	}
	id, _ := packet.U32(p[2:])
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(s.player)
	if pt == nil || pt.leaderPlayer() != s.player {
		return
	}
	for _, m := range pt.members {
		if m.CharacterID == id && m != s.player {
			leaveParty(pt, m, true)
			return
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:134</summary>

[Source branch](../../server/internal/world/dispatch.go#L134)

```go
case packet.PartyExpelled:
		s.handlePartyExpel(p)
```

</details>

<details><summary>applyParty — internal/game/party.go:133</summary>

[Source branch](../../internal/game/party.go#L133)

```go
case proto.PartyLeft, proto.PartyExpelled:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return err
		}
		if id == s.SelfID {
			s.Party.Members, s.Party.Leader = nil, 0
			return nil
		}
		for i, m := range s.Party.Members {
			if m.ID == id {
				s.Party.Members = append(s.Party.Members[:i], s.Party.Members[i+1:]...)
				break
			}
		}
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:328</summary>

[Source branch](../../internal/app/system_chat.go#L328)

```go
case proto.PartyLeft, proto.PartyExpelled:
		if id, err := proto.DecodeU32(p); err == nil && id == s.SelfID {
			a.systemMessage(3, 358, nil)
		}
```

</details>

## Opcode 0b07

**`0x0B07` — PartyLeader**

Transfers party leadership and updates the party leader.

Declarations: [packet.PartyLeader](../../server/internal/packet/packet.go#L48), [proto.PartyLeader](../../internal/proto/opcodes.go#L32).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L136)

**S→C serializers:** [partyIDPacket (server/internal/world/party.go)](../../server/internal/world/party.go#L201)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L148), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyIDPacket — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L201)

**Field operations in source order** — `w.U32(id)`.

```go
func partyIDPacket(op packet.Opcode, id uint32) []byte {
	w := packet.New(op)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handlePartyLeader — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L470)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handlePartyLeader(p []byte) {
	if s.player == nil || len(p) < 6 {
		return
	}
	id, _ := packet.U32(p[2:])
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(s.player)
	if pt != nil && pt.leaderPlayer() == s.player {
		for i, m := range pt.members {
			if m.CharacterID == id && i != pt.leader {
				old := pt.leaderPlayer()
				pt.leader = i
				pt.send(partyIDPacket(packet.PartyLeader, id), "0x0B07 party leader")
				partyBadge(m)
				partyBadge(old)
				return
			}
		}
	}
	s.player.Send(partyIDPacket(packet.PartyLeader, 0), "0x0B07 party leader refused")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:136</summary>

[Source branch](../../server/internal/world/dispatch.go#L136)

```go
case packet.PartyLeader:
		s.handlePartyLeader(p)
```

</details>

<details><summary>applyParty — internal/game/party.go:148</summary>

[Source branch](../../internal/game/party.go#L148)

```go
case proto.PartyLeader:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return err
		}
		if m := s.Party.Member(id); id != 0 && m != nil {
			s.Party.Leader = id
			if id == s.SelfID { // 0x572f90
				s.Party.notify(307, "")
			} else {
				s.Party.notify(308, m.Name)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b09

**`0x0B09` — PartyInviteName**

Compatibility path for a party invitation addressed by character name. See also the GX name-invite request [0x7F15](protocol-extensions.md#opcode-7f15).

Declarations: [packet.PartyInviteName](../../server/internal/packet/packet.go#L49), [proto.PartyInviteName](../../internal/proto/opcodes.go#L33).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L126)

**S→C serializers:** [partyInviteTarget (server/internal/world/party.go)](../../server/internal/world/party.go#L365)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L112), [Apply (internal/game/state.go)](../../internal/game/state.go#L653), [confirmedSystemChat (internal/app/system_chat.go)](../../internal/app/system_chat.go#L313)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyInviteTarget — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L365)

**Field operations in source order** — `w.U32(me.CharacterID)` → `w.FixedString(me.CharacterName, 21)`.

```go
func (s *Session) partyInviteTarget(me, target *ConnectedPlayer, targetID uint32, op packet.Opcode, anyMap bool) {
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(me); pt != nil && (pt.leaderPlayer() != me || len(pt.members) >= partyMax) {
		s.log.Printf("GX Server World party invite refused: not the leader or party full")
		partyError(me, partyErrNotLead, targetID)
		return
	}
	if target == nil || target.faction != me.faction {
		if t := FindPlayerByID(targetID); t != nil {
			s.log.Printf("GX Server World party invite refused: target %d map %d faction %d vs map %d faction %d", targetID, t.MapID(), t.faction, me.MapID(), me.faction)
		} else {
			s.log.Printf("GX Server World party invite refused: target %d not online", targetID)
		}
		partyError(me, partyErrNoTarget, targetID)
		return
	}
	if partyOf(target) != nil || (target.inviterID != 0 && time.Now().Before(target.inviteDeadline)) {
		code := uint8(partyErrInParty)
		if partyOf(target) != nil && partyOf(target) == partyOf(me) {
			code = partyErrSame
		}
		s.log.Printf("GX Server World party invite refused: target already in a party or invited")
		partyError(me, code, targetID)
		return
	}
	s.log.Printf("GX Server World party invite %d -> %d", me.CharacterID, targetID)
	target.inviterID, target.inviteDeadline = me.CharacterID, time.Now().Add(partyInviteWindow)
	target.inviteAnyMap = anyMap
	w := packet.New(op)
	if op == packet.PartyInvite {
		w.U32(me.CharacterID)
	} else {
		w.FixedString(me.CharacterName, 21)
	}
	target.Send(w.MustFinish(), "party invite")
}
```

</details>

<details><summary>PartyInviteNamePacket — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L98)

**Field operations in source order** — `w.Fixed(name, 21, true)`.

```go
func PartyInviteNamePacket(name string) []byte {
	w := NewWriter(PartyInviteName)
	w.Fixed(name, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>DecodePartyInviteName — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L73)

**Field operations in source order** — `r.Fixed(21)`.

```go
func DecodePartyInviteName(p []byte) (string, error) {
	r := NewReader(p)
	s := r.Fixed(21)
	return s, r.Err()
}
```

</details>

<details><summary>handlePartyInvite — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L315)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handlePartyInvite(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	var target *ConnectedPlayer
	var targetID uint32
	if op == packet.PartyInvite {
		if len(p) < 6 {
			return
		}
		targetID, _ = packet.U32(p[2:])
		if targetID == me.CharacterID {
			partyError(me, partyErrNoTarget, targetID)
			return
		}
		if t := FindPlayerByID(targetID); t != nil && t.MapID() == me.MapID() {
			target = t
		}
	} else {
		if len(p) < 23 {
			return
		}
		if t := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " ")); t != nil && t != me && t.MapID() == me.MapID() {
			target, targetID = t, t.CharacterID
		}
	}
	s.partyInviteTarget(me, target, targetID, op, false)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:126</summary>

[Source branch](../../server/internal/world/dispatch.go#L126)

```go
case packet.PartyInvite, packet.PartyInviteName:
		s.handlePartyInvite(op, p)
```

</details>

<details><summary>applyParty — internal/game/party.go:112</summary>

[Source branch](../../internal/game/party.go#L112)

```go
case proto.PartyInviteName:
		name, err := proto.DecodePartyInviteName(p)
		if err != nil {
			return err
		}
		s.Party.InviteID, s.Party.InviteName = 0, name
		s.Party.RaidInvite = false
		for id, e := range s.Entities {
			if e.Shape != nil && e.Shape.Name == name {
				s.Party.InviteID = id
				break
			}
		}
		s.Party.InviteSerial++
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

<details><summary>confirmedSystemChat — internal/app/system_chat.go:313</summary>

[Source branch](../../internal/app/system_chat.go#L313)

```go
case proto.PartyInvite, proto.PartyInviteName:
		name := s.Party.InviteName
		if name == "" {
			name = a.chatEntityName(s.Party.InviteID)
		}
		a.systemMessage(17, 204, map[string]string{"p": name})
```

</details>

## Opcode 0b0b

**`0x0B0B` — RaidRoster**

Sends the raid member roster.

Declarations: [packet.RaidRoster](../../server/internal/packet/packet.go#L52), [proto.RaidRoster](../../internal/proto/opcodes.go#L36).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [sendRaidRoster (server/internal/world/raid.go)](../../server/internal/world/raid.go#L94)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L21), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>sendRaidRoster — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L94)

**Field operations in source order** — `w.Bool(end < len(pt.members))` → `w.U8(uint8(pt.slots[pt.leader]))` → `w.U8(uint8(pt.slots[pt.subLeader]))` → `w.U16(uint16(pt.itemDivision))` → `w.U8(pt.kind)` → `w.Bool(pt.autoJoin)` → `w.U8(uint8(end - start))` → `w.U16(pt.slots[i])`.

```go
func (pt *party) sendRaidRoster(to *ConnectedPlayer) {
	for start := 0; start < len(pt.members); start += raidRosterChunk {
		end := min(start+raidRosterChunk, len(pt.members))
		w := packet.New(packet.RaidRoster)
		w.Bool(end < len(pt.members))
		w.U8(uint8(pt.slots[pt.leader]))
		w.U8(uint8(pt.slots[pt.subLeader]))
		w.U16(uint16(pt.itemDivision))
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U8(uint8(end - start))
		for i := start; i < end; i++ {
			w.U16(pt.slots[i])
			writePartyMember(w, pt.members[i])
		}
		to.Send(w.MustFinish(), "0x0B0B raid roster")
	}
}
```

</details>

<details><summary>DecodeRaidRoster — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L27)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()`.

```go
func DecodeRaidRoster(p []byte) (RaidRosterChunk, error) {
	r := NewReader(p)
	var chunk RaidRosterChunk
	chunk.More = r.U8() != 0
	chunk.LeaderSlot, chunk.SubLeaderSlot = r.U8(), r.U8()
	chunk.Division, chunk.Kind, chunk.AutoJoin = r.U16(), r.U8(), r.U8() != 0
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return chunk, err
	}
	if n > 6 {
		return chunk, fmt.Errorf("raid: invalid chunk size %d", n)
	}
	if n > r.Remaining()/69 {
		return chunk, ErrShort
	}
	chunk.Members = make([]RaidMember, n)
	for i := range chunk.Members {
		chunk.Members[i] = RaidMember{r.U16(), readPartyMember(r)}
	}
	return chunk, r.Err()
}
```

```go
type RaidMember struct {
	Slot   uint16
	Member PartyMember
}
```

```go
type RaidRosterChunk struct {
	More                      bool
	LeaderSlot, SubLeaderSlot uint8
	Division                  uint16
	Kind                      uint8
	AutoJoin                  bool
	Members                   []RaidMember
}
```

</details>

### Dispatch and client processing

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>applyRaid — internal/game/raid.go:21</summary>

[Source branch](../../internal/game/raid.go#L21)

```go
case proto.RaidRoster:
		chunk, err := proto.DecodeRaidRoster(p)
		if err != nil {
			party.raidPending = nil
			return true, err
		}
		pending := party.raidPending
		if pending == nil {
			pending = &raidRoster{leader: chunk.LeaderSlot, sub: chunk.SubLeaderSlot, division: chunk.Division, kind: chunk.Kind, auto: chunk.AutoJoin, slots: map[uint16]uint32{}}
		} else if pending.leader != chunk.LeaderSlot || pending.sub != chunk.SubLeaderSlot || pending.division != chunk.Division || pending.kind != chunk.Kind || pending.auto != chunk.AutoJoin {
			party.raidPending = nil
			return true, fmt.Errorf("raid: inconsistent roster chunks")
		}
		if pending.kind != 1 || len(pending.members)+len(chunk.Members) > proto.RaidSlots {
			party.raidPending = nil
			return true, fmt.Errorf("raid: invalid roster")
		}
		for _, entry := range chunk.Members {
			if entry.Slot >= proto.RaidSlots || entry.Member.ID == 0 || pending.slots[entry.Slot] != 0 {
				party.raidPending = nil
				return true, fmt.Errorf("raid: invalid slot %d", entry.Slot)
			}
			for _, m := range pending.members {
				if m.ID == entry.Member.ID {
					party.raidPending = nil
					return true, fmt.Errorf("raid: duplicate member %d", m.ID)
				}
			}
			pending.slots[entry.Slot] = entry.Member.ID
			pending.members = append(pending.members, entry.Member)
		}
		if chunk.More {
			party.raidPending = pending
			return true, nil
		}
		leader, sub := pending.slots[uint16(pending.leader)], pending.slots[uint16(pending.sub)]
		if leader == 0 || sub == 0 {
			party.raidPending = nil
			return true, fmt.Errorf("raid: missing leadership")
		}
		party.Members, party.RaidSlots = pending.members, pending.slots
		party.Raid, party.Leader, party.RaidSubLeader = true, leader, sub
		party.RaidDivision, party.RaidAutoJoin = uint32(pending.division), pending.auto
		party.InviteID, party.InviteName, party.RaidInvite, party.raidPending = 0, "", false, nil
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b0c

**`0x0B0C` — RaidJoined**

Announces a new raid member.

Declarations: [packet.RaidJoined](../../server/internal/packet/packet.go#L53), [proto.RaidJoined](../../internal/proto/opcodes.go#L37).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [enterRaid (server/internal/world/raid.go)](../../server/internal/world/raid.go#L65)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L66), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>enterRaid — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L65)

**Field operations in source order** — `w.U16(uint16(slot))`.

```go
func enterRaid(pt *party, p *ConnectedPlayer) bool {
	if len(pt.members) >= raidMax {
		return false
	}
	slot := pt.emptyRaidSlot()
	if slot < 0 {
		return false
	}
	pt.members = append(pt.members, p)
	pt.lootJoin(p.CharacterID, time.Now())
	pt.slots = append(pt.slots, uint16(slot))
	if len(pt.members) == 2 && pt.subLeader == pt.leader {
		pt.subLeader = 1 // a raid started by an invitation: the first to join assists
	}
	p.party, p.inviterID = pt, 0
	if len(pt.members) > 1 {
		w := packet.New(packet.RaidJoined)
		w.U16(uint16(slot))
		writePartyMember(w, p)
		pt.send(w.MustFinish(), "0x0B0C raid member joined")
	}
	pt.sendRaidRoster(p)
	pt.refreshLevel()
	partyBadge(p)
	return true
}
```

</details>

<details><summary>DecodeRaidJoined — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L50)

**Field operations in source order** — `r.U16()`.

```go
func DecodeRaidJoined(p []byte) (RaidMember, error) {
	r := NewReader(p)
	m := RaidMember{r.U16(), readPartyMember(r)}
	return m, r.Err()
}
```

```go
type RaidMember struct {
	Slot   uint16
	Member PartyMember
}
```

</details>

### Dispatch and client processing

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>applyRaid — internal/game/raid.go:66</summary>

[Source branch](../../internal/game/raid.go#L66)

```go
case proto.RaidJoined:
		m, err := proto.DecodeRaidJoined(p)
		if err != nil {
			return true, err
		}
		if m.Slot >= proto.RaidSlots || m.Member.ID == 0 {
			return true, fmt.Errorf("raid: invalid joining member")
		}
		if party.RaidSlots == nil {
			party.RaidSlots = map[uint16]uint32{}
		}
		if old := party.RaidSlots[m.Slot]; old != 0 && old != m.Member.ID {
			return true, fmt.Errorf("raid: occupied slot")
		}
		for slot, id := range party.RaidSlots {
			if id == m.Member.ID && slot != m.Slot {
				delete(party.RaidSlots, slot)
			}
		}
		party.RaidSlots[m.Slot] = m.Member.ID
		if old := party.Member(m.Member.ID); old != nil {
			*old = m.Member
		} else {
			party.Members = append(party.Members, m.Member)
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b0d

**`0x0B0D` — PartyLeaveAlt**

Accepts the alternate request to leave the current group.

Declarations: [packet.PartyLeaveAlt](../../server/internal/packet/packet.go#L50), [proto.PartyLeaveAlt](../../internal/proto/opcodes.go#L34).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L132)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L241), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:132</summary>

[Source branch](../../server/internal/world/dispatch.go#L132)

```go
case packet.PartyLeft, packet.PartyLeaveAlt:
		s.handlePartyLeave()
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>applyRaid — internal/game/raid.go:241</summary>

[Source branch](../../internal/game/raid.go#L241)

```go
case proto.PartyLeaveAlt, proto.RaidExpel:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return true, err
		}
		if id == s.SelfID {
			if op == proto.RaidExpel {
				party.notify(6533, "") // 0x5741a0: kicked by the leader
			}
			party.Members, party.Leader, party.RaidSlots, party.RaidSubLeader, party.Raid, party.raidPending = nil, 0, nil, 0, false, nil
			return true, nil
		}
		if m := party.Member(id); m != nil && op == proto.RaidExpel {
			party.notify(6534, m.Name)
		}
		for i, m := range party.Members {
			if m.ID == id {
				party.Members = append(party.Members[:i], party.Members[i+1:]...)
				break
			}
		}
		for slot, member := range party.RaidSlots {
			if member == id {
				delete(party.RaidSlots, slot)
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b0e

**`0x0B0E` — RaidConvert**

Requests conversion of a party to a raid.

Declarations: [packet.RaidConvert](../../server/internal/packet/packet.go#L54), [proto.RaidConvert](../../internal/proto/opcodes.go#L38).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L138), [handleRaidSettings (server/internal/world/raid.go)](../../server/internal/world/raid.go#L184)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L92), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidConvertPacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L56)

**Field operations in source order** — `w.U8(kind)` → `w.U8(1)` → `w.U8(0)` → `w.U32(division)`.

```go
func RaidConvertPacket(kind uint8, autoJoin bool, division uint32) []byte {
	w := NewWriter(RaidConvert)
	w.U8(kind)
	if autoJoin {
		w.U8(1)
	} else {
		w.U8(0)
	}
	w.U32(division)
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

<details><summary>handleRaidSettings — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L172)

**Field operations in source order** — `packet.U32(p[4:])` → `w.U8(pt.kind)` → `w.Bool(pt.autoJoin)` → `w.U32(div)` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))` → `packet.U32(p[2:])` → `w.U32(div)` → `w.Bool(pt.autoJoin)`.

```go
func (s *Session) handleRaidSettings(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || pt.leaderPlayer() != me {
		return
	}
	switch op {
	case packet.RaidConvert:
		if len(p) < 8 || p[2] == 0 {
			return
		}
		pt.kind = raidKindRaid
		pt.slots = pt.slots[:0]
		for i := range pt.members {
			pt.slots = append(pt.slots, uint16(i))
		}
		for i := range pt.members {
			if i != pt.leader {
				pt.subLeader = i
				break
			}
		}
		pt.kind, pt.autoJoin = p[2], p[3] != 0
		div, _ := packet.U32(p[4:])
		pt.itemDivision = int32(div)
		w := packet.New(op)
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U32(div)
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B0E raid converted")
		return
	}
	if pt.kind == raidKindNormal {
		return
	}
	w := packet.New(op)
	switch op {
	case packet.RaidDivision:
		if len(p) < 6 {
			return
		}
		div, _ := packet.U32(p[2:])
		pt.itemDivision = int32(div)
		w.U32(div)
		pt.send(w.MustFinish(), "0x0B0F raid item division")
	case packet.RaidAutoJoin:
		if len(p) < 3 {
			return
		}
		pt.autoJoin = p[2] != 0
		w.Bool(pt.autoJoin)
		pt.send(w.MustFinish(), "0x0B10 raid auto-join")
	case packet.RaidDisband:
		pt.send(w.MustFinish(), "0x0B16 raid disbanded")
		for len(pt.members) > 0 {
			removeRaid(pt, pt.members[len(pt.members)-1], false)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:138</summary>

[Source branch](../../server/internal/world/dispatch.go#L138)

```go
case packet.RaidConvert, packet.RaidDivision, packet.RaidAutoJoin, packet.RaidDisband:
		s.handleRaidSettings(op, p)
```

</details>

<details><summary>handleRaidSettings — server/internal/world/raid.go:184</summary>

[Source branch](../../server/internal/world/raid.go#L184)

```go
case packet.RaidConvert:
		if len(p) < 8 || p[2] == 0 {
			return
		}
		pt.kind = raidKindRaid
		pt.slots = pt.slots[:0]
		for i := range pt.members {
			pt.slots = append(pt.slots, uint16(i))
		}
		for i := range pt.members {
			if i != pt.leader {
				pt.subLeader = i
				break
			}
		}
		pt.kind, pt.autoJoin = p[2], p[3] != 0
		div, _ := packet.U32(p[4:])
		pt.itemDivision = int32(div)
		w := packet.New(op)
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U32(div)
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B0E raid converted")
		return
```

</details>

<details><summary>applyRaid — internal/game/raid.go:92</summary>

[Source branch](../../internal/game/raid.go#L92)

```go
case proto.RaidConvert:
		r := proto.NewReader(p)
		kind, auto, div, leader, sub := r.U8(), r.U8(), r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return true, err
		}
		if kind != 1 || leader >= uint32(len(party.Members)) || sub >= uint32(len(party.Members)) || len(party.Members) > proto.RaidSlots {
			return true, fmt.Errorf("raid: invalid conversion")
		}
		slots := make(map[uint16]uint32, len(party.Members))
		for i, m := range party.Members {
			slots[uint16(i)] = m.ID
		}
		party.Raid, party.RaidSlots, party.RaidDivision, party.RaidAutoJoin = true, slots, div, auto != 0
		party.Leader, party.RaidSubLeader = slots[uint16(leader)], slots[uint16(sub)]
		party.notify(6532, "") // 0x574d76: Union Party created
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b0f

**`0x0B0F` — RaidDivision**

Changes or reports a member's division in the raid.

Declarations: [packet.RaidDivision](../../server/internal/packet/packet.go#L55), [proto.RaidDivision](../../internal/proto/opcodes.go#L39).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L138), [handleRaidSettings (server/internal/world/raid.go)](../../server/internal/world/raid.go#L216)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L109), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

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

<details><summary>handleRaidSettings — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L172)

**Field operations in source order** — `packet.U32(p[4:])` → `w.U8(pt.kind)` → `w.Bool(pt.autoJoin)` → `w.U32(div)` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))` → `packet.U32(p[2:])` → `w.U32(div)` → `w.Bool(pt.autoJoin)`.

```go
func (s *Session) handleRaidSettings(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || pt.leaderPlayer() != me {
		return
	}
	switch op {
	case packet.RaidConvert:
		if len(p) < 8 || p[2] == 0 {
			return
		}
		pt.kind = raidKindRaid
		pt.slots = pt.slots[:0]
		for i := range pt.members {
			pt.slots = append(pt.slots, uint16(i))
		}
		for i := range pt.members {
			if i != pt.leader {
				pt.subLeader = i
				break
			}
		}
		pt.kind, pt.autoJoin = p[2], p[3] != 0
		div, _ := packet.U32(p[4:])
		pt.itemDivision = int32(div)
		w := packet.New(op)
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U32(div)
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B0E raid converted")
		return
	}
	if pt.kind == raidKindNormal {
		return
	}
	w := packet.New(op)
	switch op {
	case packet.RaidDivision:
		if len(p) < 6 {
			return
		}
		div, _ := packet.U32(p[2:])
		pt.itemDivision = int32(div)
		w.U32(div)
		pt.send(w.MustFinish(), "0x0B0F raid item division")
	case packet.RaidAutoJoin:
		if len(p) < 3 {
			return
		}
		pt.autoJoin = p[2] != 0
		w.Bool(pt.autoJoin)
		pt.send(w.MustFinish(), "0x0B10 raid auto-join")
	case packet.RaidDisband:
		pt.send(w.MustFinish(), "0x0B16 raid disbanded")
		for len(pt.members) > 0 {
			removeRaid(pt, pt.members[len(pt.members)-1], false)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:138</summary>

[Source branch](../../server/internal/world/dispatch.go#L138)

```go
case packet.RaidConvert, packet.RaidDivision, packet.RaidAutoJoin, packet.RaidDisband:
		s.handleRaidSettings(op, p)
```

</details>

<details><summary>handleRaidSettings — server/internal/world/raid.go:216</summary>

[Source branch](../../server/internal/world/raid.go#L216)

```go
case packet.RaidDivision:
		if len(p) < 6 {
			return
		}
		div, _ := packet.U32(p[2:])
		pt.itemDivision = int32(div)
		w.U32(div)
		pt.send(w.MustFinish(), "0x0B0F raid item division")
```

</details>

<details><summary>applyRaid — internal/game/raid.go:109</summary>

[Source branch](../../internal/game/raid.go#L109)

```go
case proto.RaidDivision, proto.RaidAutoJoin:
		r := proto.NewReader(p)
		if op == proto.RaidDivision {
			div := r.U32()
			if err := r.Err(); err != nil {
				return true, err
			}
			party.RaidDivision = div
			switch div { // 0x572f00
			case 1:
				party.notify(6516, "")
			case 2:
				party.notify(6517, "")
			case 4:
				party.notify(6518, "")
			}
		} else {
			auto := r.U8()
			if err := r.Err(); err != nil {
				return true, err
			}
			party.RaidAutoJoin = auto != 0
			if auto != 0 { // 0x572f50
				party.notify(6520, "")
			} else {
				party.notify(6521, "")
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b10

**`0x0B10` — RaidAutoJoin**

Updates the raid auto-join setting.

Declarations: [packet.RaidAutoJoin](../../server/internal/packet/packet.go#L56), [proto.RaidAutoJoin](../../internal/proto/opcodes.go#L40).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L138), [handleRaidSettings (server/internal/world/raid.go)](../../server/internal/world/raid.go#L224)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L109), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidAutoJoinPacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L68)

**Field operations in source order** — `w.U8(1)` → `w.U8(0)`.

```go
func RaidAutoJoinPacket(enabled bool) []byte {
	w := NewWriter(RaidAutoJoin)
	if enabled {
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

<details><summary>handleRaidSettings — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L172)

**Field operations in source order** — `packet.U32(p[4:])` → `w.U8(pt.kind)` → `w.Bool(pt.autoJoin)` → `w.U32(div)` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))` → `packet.U32(p[2:])` → `w.U32(div)` → `w.Bool(pt.autoJoin)`.

```go
func (s *Session) handleRaidSettings(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || pt.leaderPlayer() != me {
		return
	}
	switch op {
	case packet.RaidConvert:
		if len(p) < 8 || p[2] == 0 {
			return
		}
		pt.kind = raidKindRaid
		pt.slots = pt.slots[:0]
		for i := range pt.members {
			pt.slots = append(pt.slots, uint16(i))
		}
		for i := range pt.members {
			if i != pt.leader {
				pt.subLeader = i
				break
			}
		}
		pt.kind, pt.autoJoin = p[2], p[3] != 0
		div, _ := packet.U32(p[4:])
		pt.itemDivision = int32(div)
		w := packet.New(op)
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U32(div)
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B0E raid converted")
		return
	}
	if pt.kind == raidKindNormal {
		return
	}
	w := packet.New(op)
	switch op {
	case packet.RaidDivision:
		if len(p) < 6 {
			return
		}
		div, _ := packet.U32(p[2:])
		pt.itemDivision = int32(div)
		w.U32(div)
		pt.send(w.MustFinish(), "0x0B0F raid item division")
	case packet.RaidAutoJoin:
		if len(p) < 3 {
			return
		}
		pt.autoJoin = p[2] != 0
		w.Bool(pt.autoJoin)
		pt.send(w.MustFinish(), "0x0B10 raid auto-join")
	case packet.RaidDisband:
		pt.send(w.MustFinish(), "0x0B16 raid disbanded")
		for len(pt.members) > 0 {
			removeRaid(pt, pt.members[len(pt.members)-1], false)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:138</summary>

[Source branch](../../server/internal/world/dispatch.go#L138)

```go
case packet.RaidConvert, packet.RaidDivision, packet.RaidAutoJoin, packet.RaidDisband:
		s.handleRaidSettings(op, p)
```

</details>

<details><summary>handleRaidSettings — server/internal/world/raid.go:224</summary>

[Source branch](../../server/internal/world/raid.go#L224)

```go
case packet.RaidAutoJoin:
		if len(p) < 3 {
			return
		}
		pt.autoJoin = p[2] != 0
		w.Bool(pt.autoJoin)
		pt.send(w.MustFinish(), "0x0B10 raid auto-join")
```

</details>

<details><summary>applyRaid — internal/game/raid.go:109</summary>

[Source branch](../../internal/game/raid.go#L109)

```go
case proto.RaidDivision, proto.RaidAutoJoin:
		r := proto.NewReader(p)
		if op == proto.RaidDivision {
			div := r.U32()
			if err := r.Err(); err != nil {
				return true, err
			}
			party.RaidDivision = div
			switch div { // 0x572f00
			case 1:
				party.notify(6516, "")
			case 2:
				party.notify(6517, "")
			case 4:
				party.notify(6518, "")
			}
		} else {
			auto := r.U8()
			if err := r.Err(); err != nil {
				return true, err
			}
			party.RaidAutoJoin = auto != 0
			if auto != 0 { // 0x572f50
				party.notify(6520, "")
			} else {
				party.notify(6521, "")
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b11

**`0x0B11` — RaidAutoJoinName**

Requests entry into the named player's raid using a 21-byte name. GX checks current membership, faction, capacity and whether the raid permits auto-join.

Declarations: [packet.RaidAutoJoinName](../../server/internal/packet/packet.go#L57), [proto.RaidAutoJoinName](../../internal/proto/opcodes.go#L41).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L144)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidNamePacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L98)

**Field operations in source order** — `w.Fixed(name, 21, true)`.

```go
func RaidNamePacket(op Opcode, name string) []byte {
	w := NewWriter(op)
	w.Fixed(name, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>handleRaidAutoJoin — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L341)

```go
func (s *Session) handleRaidAutoJoin(p []byte) {
	me := s.player
	if me == nil || len(p) < 23 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	if partyOf(me) != nil {
		return
	}
	found := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " "))
	if found == nil || partyOf(found) == nil || !partyOf(found).isRaid() || found.faction != me.faction {
		raidError(me, raidErrNoRaid, 0)
		return
	}
	pt := partyOf(found)
	switch {
	case !pt.autoJoin:
		raidError(me, raidErrNoAutoJoin, 0)
	case len(pt.members) >= raidMax:
		raidError(me, raidErrFull, 0)
	default:
		enterRaid(pt, me)
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:144</summary>

[Source branch](../../server/internal/world/dispatch.go#L144)

```go
case packet.RaidAutoJoinName:
		s.handleRaidAutoJoin(p)
```

</details>

## Opcode 0b12

**`0x0B12` — RaidSwap**

Requests swapping raid member assignments.

Declarations: [packet.RaidSwap](../../server/internal/packet/packet.go#L58), [proto.RaidSwap](../../internal/proto/opcodes.go#L42).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L146), [handleRaidRoles (server/internal/world/raid.go)](../../server/internal/world/raid.go#L414)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L138), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidSwapPacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L77)

**Field operations in source order** — `w.U32(first)` → `w.U32(second)`.

```go
func RaidSwapPacket(first, second uint32) []byte {
	w := NewWriter(RaidSwap)
	w.U32(first)
	w.U32(second)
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

<details><summary>handleRaidRoles — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L369)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U32(p[6:])` → `w.U32(uint32(first))` → `w.U32(uint32(second))` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))`.

```go
func (s *Session) handleRaidRoles(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || len(p) < 6 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || !pt.isRaid() {
		return
	}
	leader := pt.leaderPlayer() == me
	if !leader && (op != packet.RaidSwap || pt.subLeaderPlayer() != me) {
		return
	}
	id, _ := packet.U32(p[2:])
	switch op {
	case packet.RaidSubLeader:
		for i, m := range pt.members {
			if m.CharacterID == id && i != pt.leader {
				pt.subLeader = i
			}
		}
		pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
	case packet.RaidLeader:
		for i, m := range pt.members {
			if m.CharacterID != id || i == pt.leader {
				continue
			}
			old := pt.leaderPlayer()
			pt.leader = i
			pt.send(partyIDPacket(packet.RaidLeader, id), "0x0B17 raid leader")
			if i == pt.subLeader {
				for j := range pt.members {
					if j != pt.leader {
						pt.subLeader = j
						break
					}
				}
				pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
			}
			partyBadge(m)
			partyBadge(old)
			return
		}
	case packet.RaidSwap:
		if len(p) < 10 {
			return
		}
		first, second := uint16(id), uint16(0)
		v, _ := packet.U32(p[6:])
		if id >= raidMax || v >= raidMax {
			return
		}
		second = uint16(v)
		for i, sl := range pt.slots {
			switch sl {
			case first:
				pt.slots[i] = second
			case second:
				pt.slots[i] = first
			}
		}
		w := packet.New(op)
		w.U32(uint32(first))
		w.U32(uint32(second))
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B12 raid slots swapped")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:146</summary>

[Source branch](../../server/internal/world/dispatch.go#L146)

```go
case packet.RaidSwap, packet.RaidSubLeader, packet.RaidLeader:
		s.handleRaidRoles(op, p)
```

</details>

<details><summary>handleRaidRoles — server/internal/world/raid.go:414</summary>

[Source branch](../../server/internal/world/raid.go#L414)

```go
case packet.RaidSwap:
		if len(p) < 10 {
			return
		}
		first, second := uint16(id), uint16(0)
		v, _ := packet.U32(p[6:])
		if id >= raidMax || v >= raidMax {
			return
		}
		second = uint16(v)
		for i, sl := range pt.slots {
			switch sl {
			case first:
				pt.slots[i] = second
			case second:
				pt.slots[i] = first
			}
		}
		w := packet.New(op)
		w.U32(uint32(first))
		w.U32(uint32(second))
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B12 raid slots swapped")
```

</details>

<details><summary>applyRaid — internal/game/raid.go:138</summary>

[Source branch](../../internal/game/raid.go#L138)

```go
case proto.RaidSwap:
		r := proto.NewReader(p)
		first, second, leader, sub := r.U32(), r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return true, err
		}
		if first >= proto.RaidSlots || second >= proto.RaidSlots || leader >= proto.RaidSlots || sub >= proto.RaidSlots || !party.Raid || party.RaidSlots == nil {
			return true, fmt.Errorf("raid: invalid swap")
		}
		a, b := party.RaidSlots[uint16(first)], party.RaidSlots[uint16(second)]
		valueAt := func(slot uint32) uint32 {
			if slot == first {
				return b
			}
			if slot == second {
				return a
			}
			return party.RaidSlots[uint16(slot)]
		}
		if valueAt(leader) == 0 || valueAt(sub) == 0 {
			return true, fmt.Errorf("raid: swap lost leadership")
		}
		delete(party.RaidSlots, uint16(first))
		delete(party.RaidSlots, uint16(second))
		if a != 0 {
			party.RaidSlots[uint16(second)] = a
		}
		if b != 0 {
			party.RaidSlots[uint16(first)] = b
		}
		party.Leader, party.RaidSubLeader = party.RaidSlots[uint16(leader)], party.RaidSlots[uint16(sub)]
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b13

**`0x0B13` — RaidSubLeader**

Assigns or reports the raid subleader.

Declarations: [packet.RaidSubLeader](../../server/internal/packet/packet.go#L59), [proto.RaidSubLeader](../../internal/proto/opcodes.go#L43).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L146), [handleRaidRoles (server/internal/world/raid.go)](../../server/internal/world/raid.go#L386)

**S→C serializers:** [partyIDPacket (server/internal/world/party.go)](../../server/internal/world/party.go#L201)

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L170), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyIDPacket — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L201)

**Field operations in source order** — `w.U32(id)`.

```go
func partyIDPacket(op packet.Opcode, id uint32) []byte {
	w := packet.New(op)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handleRaidRoles — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L369)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U32(p[6:])` → `w.U32(uint32(first))` → `w.U32(uint32(second))` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))`.

```go
func (s *Session) handleRaidRoles(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || len(p) < 6 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || !pt.isRaid() {
		return
	}
	leader := pt.leaderPlayer() == me
	if !leader && (op != packet.RaidSwap || pt.subLeaderPlayer() != me) {
		return
	}
	id, _ := packet.U32(p[2:])
	switch op {
	case packet.RaidSubLeader:
		for i, m := range pt.members {
			if m.CharacterID == id && i != pt.leader {
				pt.subLeader = i
			}
		}
		pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
	case packet.RaidLeader:
		for i, m := range pt.members {
			if m.CharacterID != id || i == pt.leader {
				continue
			}
			old := pt.leaderPlayer()
			pt.leader = i
			pt.send(partyIDPacket(packet.RaidLeader, id), "0x0B17 raid leader")
			if i == pt.subLeader {
				for j := range pt.members {
					if j != pt.leader {
						pt.subLeader = j
						break
					}
				}
				pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
			}
			partyBadge(m)
			partyBadge(old)
			return
		}
	case packet.RaidSwap:
		if len(p) < 10 {
			return
		}
		first, second := uint16(id), uint16(0)
		v, _ := packet.U32(p[6:])
		if id >= raidMax || v >= raidMax {
			return
		}
		second = uint16(v)
		for i, sl := range pt.slots {
			switch sl {
			case first:
				pt.slots[i] = second
			case second:
				pt.slots[i] = first
			}
		}
		w := packet.New(op)
		w.U32(uint32(first))
		w.U32(uint32(second))
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B12 raid slots swapped")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:146</summary>

[Source branch](../../server/internal/world/dispatch.go#L146)

```go
case packet.RaidSwap, packet.RaidSubLeader, packet.RaidLeader:
		s.handleRaidRoles(op, p)
```

</details>

<details><summary>handleRaidRoles — server/internal/world/raid.go:386</summary>

[Source branch](../../server/internal/world/raid.go#L386)

```go
case packet.RaidSubLeader:
		for i, m := range pt.members {
			if m.CharacterID == id && i != pt.leader {
				pt.subLeader = i
			}
		}
		pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
```

</details>

<details><summary>applyRaid — internal/game/raid.go:170</summary>

[Source branch](../../internal/game/raid.go#L170)

```go
case proto.RaidSubLeader, proto.RaidLeader:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return true, err
		}
		if m := party.Member(id); m != nil {
			self := id == s.SelfID
			if op == proto.RaidLeader { // 0x572f90
				party.Leader = id
				if self {
					party.notify(307, "")
				} else {
					party.notify(308, m.Name)
				}
			} else { // 0x573000
				party.RaidSubLeader = id
				if self {
					party.notify(6514, "")
				} else {
					party.notify(6515, m.Name)
				}
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b14

**`0x0B14` — RaidInvite**

Invites another character to a raid by ID and delivers the prompt.

Declarations: [packet.RaidInvite](../../server/internal/packet/packet.go#L60), [proto.RaidInvite](../../internal/proto/opcodes.go#L44).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L140)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L194), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>DecodePartyInviteName — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L73)

**Field operations in source order** — `r.Fixed(21)`.

```go
func DecodePartyInviteName(p []byte) (string, error) {
	r := NewReader(p)
	s := r.Fixed(21)
	return s, r.Err()
}
```

</details>

<details><summary>handleRaidInvite — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L245)

**Field operations in source order** — `packet.U32(p[2:])` → `w.U32(me.CharacterID)` → `w.FixedString(me.CharacterName, 21)`.

```go
func (s *Session) handleRaidInvite(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	var target *ConnectedPlayer
	var id uint32
	if op == packet.RaidInvite {
		if len(p) < 6 {
			return
		}
		id, _ = packet.U32(p[2:])
		if id == me.CharacterID {
			raidError(me, partyErrNoTarget, id)
			return
		}
		if t := FindPlayerByID(id); t != nil && t.MapID() == me.MapID() {
			target = t
		}
	} else {
		if len(p) < 23 {
			return
		}
		if t := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " ")); t != nil && t != me && t.MapID() == me.MapID() {
			target, id = t, t.CharacterID
		}
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(me); pt != nil && !pt.mayInvite(me) {
		raidError(me, partyErrNotLead, id)
		return
	}
	if target == nil || target.faction != me.faction {
		raidError(me, partyErrNoTarget, id)
		return
	}
	if partyOf(target) != nil || (target.inviterID != 0 && time.Now().Before(target.inviteDeadline)) {
		code := uint32(partyErrInParty)
		if partyOf(target) != nil && partyOf(target) == partyOf(me) {
			code = partyErrSame
		}
		raidError(me, code, id)
		return
	}
	target.inviterID, target.inviteDeadline = me.CharacterID, time.Now().Add(partyInviteWindow)
	target.inviteAnyMap = false
	w := packet.New(op)
	if op == packet.RaidInvite {
		w.U32(me.CharacterID)
	} else {
		w.FixedString(me.CharacterName, 21)
	}
	target.Send(w.MustFinish(), "raid invite")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:140</summary>

[Source branch](../../server/internal/world/dispatch.go#L140)

```go
case packet.RaidInvite, packet.RaidInviteName:
		s.handleRaidInvite(op, p)
```

</details>

<details><summary>applyRaid — internal/game/raid.go:194</summary>

[Source branch](../../internal/game/raid.go#L194)

```go
case proto.RaidInvite, proto.RaidInviteName:
		if op == proto.RaidInvite {
			id, err := proto.DecodeU32(p)
			if err != nil {
				return true, err
			}
			party.InviteID, party.InviteName = id, ""
			if e := s.Entities[id]; e != nil && e.Shape != nil {
				party.InviteName = e.Shape.Name
			}
		} else {
			name, err := proto.DecodePartyInviteName(p)
			if err != nil {
				return true, err
			}
			party.InviteID, party.InviteName = 0, name
			for id, e := range s.Entities {
				if e.Shape != nil && e.Shape.Name == name {
					party.InviteID = id
					break
				}
			}
		}
		party.RaidInvite = true
		party.InviteSerial++
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b15

**`0x0B15` — RaidAnswer**

Answers a raid invitation.

Declarations: [packet.RaidAnswer](../../server/internal/packet/packet.go#L61), [proto.RaidAnswer](../../internal/proto/opcodes.go#L45).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L142)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L220), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidAnswerPacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L88)

**Field operations in source order** — `w.U8(0)` → `w.U8(1)` → `w.U32(id)`.

```go
func RaidAnswerPacket(accept bool, id uint32) []byte {
	w := NewWriter(RaidAnswer)
	if accept {
		w.U8(0)
	} else {
		w.U8(1)
	}
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodePartyReply — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L68)

**Field operations in source order** — `r.U8()` → `r.U32()`.

```go
func DecodePartyReply(p []byte) (PartyReply, error) {
	r := NewReader(p)
	m := PartyReply{r.U8(), r.U32()}
	return m, r.Err()
}
```

```go
type PartyReply struct {
	Result uint8
	ID     uint32
}
```

</details>

<details><summary>handleRaidAnswer — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L303)

```go
func (s *Session) handleRaidAnswer(p []byte) {
	me := s.player
	if me == nil || len(p) < 3 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	inviterID, deadline := me.inviterID, me.inviteDeadline
	me.inviterID = 0
	if inviterID == 0 || !time.Now().Before(deadline) || partyOf(me) != nil {
		return
	}
	inviter := FindPlayerByID(inviterID)
	if inviter == nil || inviter.MapID() != me.MapID() {
		return
	}
	if p[2] != 0 {
		raidError(inviter, partyErrDeclined, me.CharacterID)
		return
	}
	pt := partyOf(inviter)
	switch {
	case pt == nil:
		// /raid <name>: accepting starts the raid itself, no party first.
		nextPartyID++
		pt = &party{id: nextPartyID, itemDivision: 1, kind: raidKindRaid}
		enterParty(pt, inviter)
	case !pt.mayInvite(inviter):
		raidError(inviter, partyErrBusy, me.CharacterID)
		return
	}
	if !enterParty(pt, me) {
		raidError(inviter, partyErrBusy, me.CharacterID)
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:142</summary>

[Source branch](../../server/internal/world/dispatch.go#L142)

```go
case packet.RaidAnswer:
		s.handleRaidAnswer(p)
```

</details>

<details><summary>applyRaid — internal/game/raid.go:220</summary>

[Source branch](../../internal/game/raid.go#L220)

```go
case proto.RaidAnswer:
		reply, err := proto.DecodePartyReply(p)
		if err != nil {
			return true, err
		}
		party.Reply = reply
		party.ReplySerial++
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b16

**`0x0B16` — RaidDisband**

Requests disbanding the raid.

Declarations: [packet.RaidDisband](../../server/internal/packet/packet.go#L62), [proto.RaidDisband](../../internal/proto/opcodes.go#L46).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L138), [handleRaidSettings (server/internal/world/raid.go)](../../server/internal/world/raid.go#L231)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L237), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidDisbandPacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L87)

```go
func RaidDisbandPacket() []byte            { return NewWriter(RaidDisband).Bytes() }
```

</details>

<details><summary>handleRaidSettings — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L172)

**Field operations in source order** — `packet.U32(p[4:])` → `w.U8(pt.kind)` → `w.Bool(pt.autoJoin)` → `w.U32(div)` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))` → `packet.U32(p[2:])` → `w.U32(div)` → `w.Bool(pt.autoJoin)`.

```go
func (s *Session) handleRaidSettings(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || pt.leaderPlayer() != me {
		return
	}
	switch op {
	case packet.RaidConvert:
		if len(p) < 8 || p[2] == 0 {
			return
		}
		pt.kind = raidKindRaid
		pt.slots = pt.slots[:0]
		for i := range pt.members {
			pt.slots = append(pt.slots, uint16(i))
		}
		for i := range pt.members {
			if i != pt.leader {
				pt.subLeader = i
				break
			}
		}
		pt.kind, pt.autoJoin = p[2], p[3] != 0
		div, _ := packet.U32(p[4:])
		pt.itemDivision = int32(div)
		w := packet.New(op)
		w.U8(pt.kind)
		w.Bool(pt.autoJoin)
		w.U32(div)
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B0E raid converted")
		return
	}
	if pt.kind == raidKindNormal {
		return
	}
	w := packet.New(op)
	switch op {
	case packet.RaidDivision:
		if len(p) < 6 {
			return
		}
		div, _ := packet.U32(p[2:])
		pt.itemDivision = int32(div)
		w.U32(div)
		pt.send(w.MustFinish(), "0x0B0F raid item division")
	case packet.RaidAutoJoin:
		if len(p) < 3 {
			return
		}
		pt.autoJoin = p[2] != 0
		w.Bool(pt.autoJoin)
		pt.send(w.MustFinish(), "0x0B10 raid auto-join")
	case packet.RaidDisband:
		pt.send(w.MustFinish(), "0x0B16 raid disbanded")
		for len(pt.members) > 0 {
			removeRaid(pt, pt.members[len(pt.members)-1], false)
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:138</summary>

[Source branch](../../server/internal/world/dispatch.go#L138)

```go
case packet.RaidConvert, packet.RaidDivision, packet.RaidAutoJoin, packet.RaidDisband:
		s.handleRaidSettings(op, p)
```

</details>

<details><summary>handleRaidSettings — server/internal/world/raid.go:231</summary>

[Source branch](../../server/internal/world/raid.go#L231)

```go
case packet.RaidDisband:
		pt.send(w.MustFinish(), "0x0B16 raid disbanded")
		for len(pt.members) > 0 {
			removeRaid(pt, pt.members[len(pt.members)-1], false)
		}
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>applyRaid — internal/game/raid.go:237</summary>

[Source branch](../../internal/game/raid.go#L237)

```go
case proto.RaidDisband:
		party.notify(6531, "") // 0x574080 with its message flag
		party.Members, party.Leader, party.RaidSlots, party.RaidSubLeader, party.Raid, party.raidPending = nil, 0, nil, 0, false, nil
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b17

**`0x0B17` — RaidLeader**

Transfers raid leadership and updates the raid leader.

Declarations: [packet.RaidLeader](../../server/internal/packet/packet.go#L63), [proto.RaidLeader](../../internal/proto/opcodes.go#L47).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L146), [handleRaidRoles (server/internal/world/raid.go)](../../server/internal/world/raid.go#L393)

**S→C serializers:** [partyIDPacket (server/internal/world/party.go)](../../server/internal/world/party.go#L201)

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L170), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyIDPacket — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L201)

**Field operations in source order** — `w.U32(id)`.

```go
func partyIDPacket(op packet.Opcode, id uint32) []byte {
	w := packet.New(op)
	w.U32(id)
	return w.MustFinish()
}
```

</details>

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handleRaidRoles — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L369)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U32(p[6:])` → `w.U32(uint32(first))` → `w.U32(uint32(second))` → `w.U32(uint32(pt.slots[pt.leader]))` → `w.U32(uint32(pt.slots[pt.subLeader]))`.

```go
func (s *Session) handleRaidRoles(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil || len(p) < 6 {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || !pt.isRaid() {
		return
	}
	leader := pt.leaderPlayer() == me
	if !leader && (op != packet.RaidSwap || pt.subLeaderPlayer() != me) {
		return
	}
	id, _ := packet.U32(p[2:])
	switch op {
	case packet.RaidSubLeader:
		for i, m := range pt.members {
			if m.CharacterID == id && i != pt.leader {
				pt.subLeader = i
			}
		}
		pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
	case packet.RaidLeader:
		for i, m := range pt.members {
			if m.CharacterID != id || i == pt.leader {
				continue
			}
			old := pt.leaderPlayer()
			pt.leader = i
			pt.send(partyIDPacket(packet.RaidLeader, id), "0x0B17 raid leader")
			if i == pt.subLeader {
				for j := range pt.members {
					if j != pt.leader {
						pt.subLeader = j
						break
					}
				}
				pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
			}
			partyBadge(m)
			partyBadge(old)
			return
		}
	case packet.RaidSwap:
		if len(p) < 10 {
			return
		}
		first, second := uint16(id), uint16(0)
		v, _ := packet.U32(p[6:])
		if id >= raidMax || v >= raidMax {
			return
		}
		second = uint16(v)
		for i, sl := range pt.slots {
			switch sl {
			case first:
				pt.slots[i] = second
			case second:
				pt.slots[i] = first
			}
		}
		w := packet.New(op)
		w.U32(uint32(first))
		w.U32(uint32(second))
		w.U32(uint32(pt.slots[pt.leader]))
		w.U32(uint32(pt.slots[pt.subLeader]))
		pt.send(w.MustFinish(), "0x0B12 raid slots swapped")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:146</summary>

[Source branch](../../server/internal/world/dispatch.go#L146)

```go
case packet.RaidSwap, packet.RaidSubLeader, packet.RaidLeader:
		s.handleRaidRoles(op, p)
```

</details>

<details><summary>handleRaidRoles — server/internal/world/raid.go:393</summary>

[Source branch](../../server/internal/world/raid.go#L393)

```go
case packet.RaidLeader:
		for i, m := range pt.members {
			if m.CharacterID != id || i == pt.leader {
				continue
			}
			old := pt.leaderPlayer()
			pt.leader = i
			pt.send(partyIDPacket(packet.RaidLeader, id), "0x0B17 raid leader")
			if i == pt.subLeader {
				for j := range pt.members {
					if j != pt.leader {
						pt.subLeader = j
						break
					}
				}
				pt.send(partyIDPacket(packet.RaidSubLeader, pt.members[pt.subLeader].CharacterID), "0x0B13 raid sub-leader")
			}
			partyBadge(m)
			partyBadge(old)
			return
		}
```

</details>

<details><summary>applyRaid — internal/game/raid.go:170</summary>

[Source branch](../../internal/game/raid.go#L170)

```go
case proto.RaidSubLeader, proto.RaidLeader:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return true, err
		}
		if m := party.Member(id); m != nil {
			self := id == s.SelfID
			if op == proto.RaidLeader { // 0x572f90
				party.Leader = id
				if self {
					party.notify(307, "")
				} else {
					party.notify(308, m.Name)
				}
			} else { // 0x573000
				party.RaidSubLeader = id
				if self {
					party.notify(6514, "")
				} else {
					party.notify(6515, m.Name)
				}
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b18

**`0x0B18` — RaidInviteName**

Requests a raid invitation by character name.

Declarations: [packet.RaidInviteName](../../server/internal/packet/packet.go#L64), [proto.RaidInviteName](../../internal/proto/opcodes.go#L48).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L140)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L194), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>RaidNamePacket — internal/proto/raid.go</summary>

[Source definition](../../internal/proto/raid.go#L98)

**Field operations in source order** — `w.Fixed(name, 21, true)`.

```go
func RaidNamePacket(op Opcode, name string) []byte {
	w := NewWriter(op)
	w.Fixed(name, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>DecodePartyInviteName — internal/proto/party.go</summary>

[Source definition](../../internal/proto/party.go#L73)

**Field operations in source order** — `r.Fixed(21)`.

```go
func DecodePartyInviteName(p []byte) (string, error) {
	r := NewReader(p)
	s := r.Fixed(21)
	return s, r.Err()
}
```

</details>

<details><summary>handleRaidInvite — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L245)

**Field operations in source order** — `packet.U32(p[2:])` → `w.U32(me.CharacterID)` → `w.FixedString(me.CharacterName, 21)`.

```go
func (s *Session) handleRaidInvite(op packet.Opcode, p []byte) {
	me := s.player
	if me == nil {
		return
	}
	var target *ConnectedPlayer
	var id uint32
	if op == packet.RaidInvite {
		if len(p) < 6 {
			return
		}
		id, _ = packet.U32(p[2:])
		if id == me.CharacterID {
			raidError(me, partyErrNoTarget, id)
			return
		}
		if t := FindPlayerByID(id); t != nil && t.MapID() == me.MapID() {
			target = t
		}
	} else {
		if len(p) < 23 {
			return
		}
		if t := FindPlayerByName(strings.TrimRight(packet.FixedText(p[2:23]), " ")); t != nil && t != me && t.MapID() == me.MapID() {
			target, id = t, t.CharacterID
		}
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(me); pt != nil && !pt.mayInvite(me) {
		raidError(me, partyErrNotLead, id)
		return
	}
	if target == nil || target.faction != me.faction {
		raidError(me, partyErrNoTarget, id)
		return
	}
	if partyOf(target) != nil || (target.inviterID != 0 && time.Now().Before(target.inviteDeadline)) {
		code := uint32(partyErrInParty)
		if partyOf(target) != nil && partyOf(target) == partyOf(me) {
			code = partyErrSame
		}
		raidError(me, code, id)
		return
	}
	target.inviterID, target.inviteDeadline = me.CharacterID, time.Now().Add(partyInviteWindow)
	target.inviteAnyMap = false
	w := packet.New(op)
	if op == packet.RaidInvite {
		w.U32(me.CharacterID)
	} else {
		w.FixedString(me.CharacterName, 21)
	}
	target.Send(w.MustFinish(), "raid invite")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:140</summary>

[Source branch](../../server/internal/world/dispatch.go#L140)

```go
case packet.RaidInvite, packet.RaidInviteName:
		s.handleRaidInvite(op, p)
```

</details>

<details><summary>applyRaid — internal/game/raid.go:194</summary>

[Source branch](../../internal/game/raid.go#L194)

```go
case proto.RaidInvite, proto.RaidInviteName:
		if op == proto.RaidInvite {
			id, err := proto.DecodeU32(p)
			if err != nil {
				return true, err
			}
			party.InviteID, party.InviteName = id, ""
			if e := s.Entities[id]; e != nil && e.Shape != nil {
				party.InviteName = e.Shape.Name
			}
		} else {
			name, err := proto.DecodePartyInviteName(p)
			if err != nil {
				return true, err
			}
			party.InviteID, party.InviteName = 0, name
			for id, e := range s.Entities {
				if e.Shape != nil && e.Shape.Name == name {
					party.InviteID = id
					break
				}
			}
		}
		party.RaidInvite = true
		party.InviteSerial++
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b19

**`0x0B19` — RaidError**

Reports a group or raid error to the client.

Declarations: [packet.RaidError](../../server/internal/packet/packet.go#L65), [proto.RaidError](../../internal/proto/opcodes.go#L49).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [raidError (server/internal/world/raid.go)](../../server/internal/world/raid.go#L57)

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L228), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>raidError — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L57)

**Field operations in source order** — `w.U32(reason)` → `w.U32(id)`.

```go
func raidError(to *ConnectedPlayer, reason, id uint32) {
	w := packet.New(packet.RaidError)
	w.U32(reason)
	w.U32(id)
	to.Send(w.MustFinish(), "0x0B19 raid error")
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

<details><summary>applyRaid — internal/game/raid.go:228</summary>

[Source branch](../../internal/game/raid.go#L228)

```go
case proto.RaidError:
		r := proto.NewReader(p)
		code := r.U32()
		if err := r.Err(); err != nil {
			return true, err
		}
		party.RaidError = code
		party.RaidErrorSerial++
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0b1a

**`0x0B1A` — RaidExpel**

Requests raid member expulsion and announces the removal.

Declarations: [packet.RaidExpel](../../server/internal/packet/packet.go#L66), [proto.RaidExpel](../../internal/proto/opcodes.go#L50).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L148)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L241), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>idPacket — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L39)

**Field operations in source order** — `w.U32(id)`.

```go
func idPacket(op Opcode, id uint32) []byte {
	w := NewWriter(op)
	w.U32(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeU32 — internal/proto/world.go</summary>

[Source definition](../../internal/proto/world.go#L197)

**Field operations in source order** — `r.U32()`.

```go
func DecodeU32(p []byte) (uint32, error) { r := NewReader(p); v := r.U32(); return v, r.Err() }
```

</details>

<details><summary>handleRaidExpel — server/internal/world/raid.go</summary>

[Source definition](../../server/internal/world/raid.go#L442)

**Field operations in source order** — `packet.U32(p[2:])`.

```go
func (s *Session) handleRaidExpel(p []byte) {
	me := s.player
	if me == nil || len(p) < 6 {
		return
	}
	id, _ := packet.U32(p[2:])
	partyMu.Lock()
	defer partyMu.Unlock()
	pt := partyOf(me)
	if pt == nil || !pt.isRaid() || pt.leaderPlayer() != me {
		return
	}
	for _, m := range pt.members {
		if m.CharacterID == id && m != me {
			removeRaid(pt, m, true)
			return
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:148</summary>

[Source branch](../../server/internal/world/dispatch.go#L148)

```go
case packet.RaidExpel:
		s.handleRaidExpel(p)
```

</details>

<details><summary>questMapStateChanged — internal/game/quest_map.go:13</summary>

[Source branch](../../internal/game/quest_map.go#L13)

```go
case proto.CharacterList, proto.CharacterDetails, proto.LevelUpSelf, proto.CharacterMapTeleport,
		proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd,
		proto.PartyRoster, proto.PartyJoined, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeaveAlt,
		proto.RaidRoster, proto.RaidJoined, proto.RaidDisband, proto.RaidExpel:
		return true
```

</details>

<details><summary>applyRaid — internal/game/raid.go:241</summary>

[Source branch](../../internal/game/raid.go#L241)

```go
case proto.PartyLeaveAlt, proto.RaidExpel:
		id, err := proto.DecodeU32(p)
		if err != nil {
			return true, err
		}
		if id == s.SelfID {
			if op == proto.RaidExpel {
				party.notify(6533, "") // 0x5741a0: kicked by the leader
			}
			party.Members, party.Leader, party.RaidSlots, party.RaidSubLeader, party.Raid, party.raidPending = nil, 0, nil, 0, false, nil
			return true, nil
		}
		if m := party.Member(id); m != nil && op == proto.RaidExpel {
			party.notify(6534, m.Name)
		}
		for i, m := range party.Members {
			if m.ID == id {
				party.Members = append(party.Members[:i], party.Members[i+1:]...)
				break
			}
		}
		for slot, member := range party.RaidSlots {
			if member == id {
				delete(party.RaidSlots, slot)
			}
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c03

**`0x0C03` — PartyPools**

Updates the party display with a member's current HP, SP and MP.

Declarations: [packet.PartyPools](../../server/internal/packet/packet.go#L68), [proto.PartyPools](../../internal/proto/opcodes.go#L52).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyPools (server/internal/world/party.go)](../../server/internal/world/party.go#L494)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L173), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyPools — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L494)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U32(st.CurrentHP)` → `w.U32(st.CurrentSP)` → `w.U32(st.CurrentMP)`.

```go
func (s *Session) partyPools() {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyPools
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidPools
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	st := s.stats()
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U32(st.CurrentHP)
	w.U32(st.CurrentSP)
	w.U32(st.CurrentMP)
	broadcast(members, w.MustFinish(), "0x0C03 party member pools", s.logger)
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

<details><summary>applyParty — internal/game/party.go:173</summary>

[Source branch](../../internal/game/party.go#L173)

```go
case proto.PartyPools:
		r := proto.NewReader(p)
		id, hp, sp, mp := r.U32(), r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			m.HP, m.SP, m.MP = hp, sp, mp
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c04

**`0x0C04` — PartyEffectAdd**

Adds an effect to the party display for the specified member.

Declarations: [packet.PartyEffectAdd](../../server/internal/packet/packet.go#L72), [proto.PartyEffectAdd](../../internal/proto/opcodes.go#L56).

Source notes: handlers 0x5929a0 / 0x5747b0

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyEffect (server/internal/world/party.go)](../../server/internal/world/party.go#L170)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L182), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyEffect — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L170)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func (s *Session) partyEffect(add bool, skillID uint16, level uint8) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyEffectRemove
	if add {
		op = packet.PartyEffectAdd
	}
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidEffectRemove
			if add {
				op = packet.RaidEffectAdd
			}
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(skillID)
	w.U8(level)
	broadcast(members, w.MustFinish(), "0x0C04 party member effect", s.logger)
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

<details><summary>applyParty — internal/game/party.go:182</summary>

[Source branch](../../internal/game/party.go#L182)

```go
case proto.PartyEffectAdd, proto.RaidEffectAdd, proto.PartyEffectRemove, proto.RaidEffectRemove:
		r := proto.NewReader(p)
		id, skill, level := r.U32(), r.U16(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			if op := proto.Op(p); op == proto.PartyEffectAdd || op == proto.RaidEffectAdd {
				m.AddEffect(skill, level)
			} else {
				m.RemoveEffect(skill, level)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c05

**`0x0C05` — PartyEffectRemove**

Removes an effect from the party display for the specified member.

Declarations: [packet.PartyEffectRemove](../../server/internal/packet/packet.go#L73), [proto.PartyEffectRemove](../../internal/proto/opcodes.go#L57).

Source notes: handlers 0x592a00 / 0x573b50

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyEffect (server/internal/world/party.go)](../../server/internal/world/party.go#L170)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L182), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyEffect — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L170)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func (s *Session) partyEffect(add bool, skillID uint16, level uint8) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyEffectRemove
	if add {
		op = packet.PartyEffectAdd
	}
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidEffectRemove
			if add {
				op = packet.RaidEffectAdd
			}
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(skillID)
	w.U8(level)
	broadcast(members, w.MustFinish(), "0x0C04 party member effect", s.logger)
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

<details><summary>applyParty — internal/game/party.go:182</summary>

[Source branch](../../internal/game/party.go#L182)

```go
case proto.PartyEffectAdd, proto.RaidEffectAdd, proto.PartyEffectRemove, proto.RaidEffectRemove:
		r := proto.NewReader(p)
		id, skill, level := r.U32(), r.U16(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			if op := proto.Op(p); op == proto.PartyEffectAdd || op == proto.RaidEffectAdd {
				m.AddEffect(skill, level)
			} else {
				m.RemoveEffect(skill, level)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c07

**`0x0C07` — PartyMove**

Updates a party member's position information.

Declarations: [packet.PartyMove](../../server/internal/packet/packet.go#L70), [proto.PartyMove](../../internal/proto/opcodes.go#L54).

Source notes: 0x592a90 -> 0x573670: id, map, x, y, z

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyMove (server/internal/world/party.go)](../../server/internal/world/party.go#L136)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L195), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyMove — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L136)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(s.char.MapID)` → `w.F32(s.char.PosX)` → `w.F32(s.char.PosY)` → `w.F32(s.char.PosZ)`.

```go
func (s *Session) partyMove(everyone ...bool) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyMove
	if pt != nil {
		for _, m := range pt.members {
			if m != s.player && (m.MapID() == s.char.MapID || len(everyone) > 0 && everyone[0]) {
				members = append(members, m)
			}
		}
		if pt.isRaid() {
			op = packet.RaidMove
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(s.char.MapID)
	w.F32(s.char.PosX)
	w.F32(s.char.PosY)
	w.F32(s.char.PosZ)
	broadcast(members, w.MustFinish(), "0x0C07 party member position", s.logger)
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

<details><summary>applyParty — internal/game/party.go:195</summary>

[Source branch](../../internal/game/party.go#L195)

```go
case proto.PartyMove, proto.RaidMove:
		r := proto.NewReader(p)
		id, instance, x, y, z := r.U32(), r.U16(), r.F32(), r.F32(), r.F32()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			m.Instance, m.X, m.Y, m.Z = instance, x, y, z
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c09

**`0x0C09` — PartyLevel**

Updates a party member's level.

Declarations: [packet.PartyLevel](../../server/internal/packet/packet.go#L69), [proto.PartyLevel](../../internal/proto/opcodes.go#L53).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyLevel (server/internal/world/party.go)](../../server/internal/world/party.go#L522)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L204), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyLevel — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L522)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(s.char.Level)`.

```go
func (s *Session) partyLevel() {
	if s.player == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(s.player); pt != nil {
		pt.refreshLevel()
		op, label := packet.PartyLevel, "0x0C09 party member level"
		if pt.isRaid() {
			op, label = packet.RaidLevel, "0x0C13 raid member level"
		}
		w := packet.New(op)
		w.U32(s.char.ID)
		w.U16(s.char.Level)
		pt.send(w.MustFinish(), label)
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

<details><summary>applyParty — internal/game/party.go:204</summary>

[Source branch](../../internal/game/party.go#L204)

```go
case proto.PartyLevel, proto.RaidLevel:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			m.Level = level
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c0c

**`0x0C0C` — RaidPools**

Updates the raid display with a member's current HP, SP and MP.

Declarations: [packet.RaidPools](../../server/internal/packet/packet.go#L67), [proto.RaidPools](../../internal/proto/opcodes.go#L51).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyPools (server/internal/world/party.go)](../../server/internal/world/party.go#L494)

**Client receive paths:** [applyRaid (internal/game/raid.go)](../../internal/game/raid.go#L268), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyPools — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L494)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U32(st.CurrentHP)` → `w.U32(st.CurrentSP)` → `w.U32(st.CurrentMP)`.

```go
func (s *Session) partyPools() {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyPools
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidPools
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	st := s.stats()
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U32(st.CurrentHP)
	w.U32(st.CurrentSP)
	w.U32(st.CurrentMP)
	broadcast(members, w.MustFinish(), "0x0C03 party member pools", s.logger)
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

<details><summary>applyRaid — internal/game/raid.go:268</summary>

[Source branch](../../internal/game/raid.go#L268)

```go
case proto.RaidPools:
		r := proto.NewReader(p)
		id, hp, sp, mp := r.U32(), r.U32(), r.U32(), r.U32()
		if err := r.Err(); err != nil {
			return true, err
		}
		if m := party.Member(id); m != nil {
			m.HP, m.SP, m.MP = hp, sp, mp
		}
		return true, nil
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c0e

**`0x0C0E` — RaidEffectAdd**

Adds an effect to the raid display for the specified member.

Declarations: [packet.RaidEffectAdd](../../server/internal/packet/packet.go#L74), [proto.RaidEffectAdd](../../internal/proto/opcodes.go#L58).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyEffect (server/internal/world/party.go)](../../server/internal/world/party.go#L170)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L182), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyEffect — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L170)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func (s *Session) partyEffect(add bool, skillID uint16, level uint8) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyEffectRemove
	if add {
		op = packet.PartyEffectAdd
	}
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidEffectRemove
			if add {
				op = packet.RaidEffectAdd
			}
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(skillID)
	w.U8(level)
	broadcast(members, w.MustFinish(), "0x0C04 party member effect", s.logger)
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

<details><summary>applyParty — internal/game/party.go:182</summary>

[Source branch](../../internal/game/party.go#L182)

```go
case proto.PartyEffectAdd, proto.RaidEffectAdd, proto.PartyEffectRemove, proto.RaidEffectRemove:
		r := proto.NewReader(p)
		id, skill, level := r.U32(), r.U16(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			if op := proto.Op(p); op == proto.PartyEffectAdd || op == proto.RaidEffectAdd {
				m.AddEffect(skill, level)
			} else {
				m.RemoveEffect(skill, level)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c10

**`0x0C10` — RaidEffectRemove**

Removes an effect from the raid display for the specified member.

Declarations: [packet.RaidEffectRemove](../../server/internal/packet/packet.go#L75), [proto.RaidEffectRemove](../../internal/proto/opcodes.go#L59).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyEffect (server/internal/world/party.go)](../../server/internal/world/party.go#L170)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L182), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyEffect — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L170)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(skillID)` → `w.U8(level)`.

```go
func (s *Session) partyEffect(add bool, skillID uint16, level uint8) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyEffectRemove
	if add {
		op = packet.PartyEffectAdd
	}
	if pt != nil {
		members = append(members, pt.members...)
		if pt.isRaid() {
			op = packet.RaidEffectRemove
			if add {
				op = packet.RaidEffectAdd
			}
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(skillID)
	w.U8(level)
	broadcast(members, w.MustFinish(), "0x0C04 party member effect", s.logger)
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

<details><summary>applyParty — internal/game/party.go:182</summary>

[Source branch](../../internal/game/party.go#L182)

```go
case proto.PartyEffectAdd, proto.RaidEffectAdd, proto.PartyEffectRemove, proto.RaidEffectRemove:
		r := proto.NewReader(p)
		id, skill, level := r.U32(), r.U16(), r.U8()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			if op := proto.Op(p); op == proto.PartyEffectAdd || op == proto.RaidEffectAdd {
				m.AddEffect(skill, level)
			} else {
				m.RemoveEffect(skill, level)
			}
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c12

**`0x0C12` — RaidMove**

Updates a raid member's position information.

Declarations: [packet.RaidMove](../../server/internal/packet/packet.go#L71), [proto.RaidMove](../../internal/proto/opcodes.go#L55).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyMove (server/internal/world/party.go)](../../server/internal/world/party.go#L136)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L195), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyMove — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L136)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(s.char.MapID)` → `w.F32(s.char.PosX)` → `w.F32(s.char.PosY)` → `w.F32(s.char.PosZ)`.

```go
func (s *Session) partyMove(everyone ...bool) {
	if s.player == nil || s.char == nil {
		return
	}
	partyMu.Lock()
	pt := partyOf(s.player)
	var members []*ConnectedPlayer
	op := packet.PartyMove
	if pt != nil {
		for _, m := range pt.members {
			if m != s.player && (m.MapID() == s.char.MapID || len(everyone) > 0 && everyone[0]) {
				members = append(members, m)
			}
		}
		if pt.isRaid() {
			op = packet.RaidMove
		}
	}
	partyMu.Unlock()
	if len(members) == 0 {
		return
	}
	w := packet.New(op)
	w.U32(s.char.ID)
	w.U16(s.char.MapID)
	w.F32(s.char.PosX)
	w.F32(s.char.PosY)
	w.F32(s.char.PosZ)
	broadcast(members, w.MustFinish(), "0x0C07 party member position", s.logger)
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

<details><summary>applyParty — internal/game/party.go:195</summary>

[Source branch](../../internal/game/party.go#L195)

```go
case proto.PartyMove, proto.RaidMove:
		r := proto.NewReader(p)
		id, instance, x, y, z := r.U32(), r.U16(), r.F32(), r.F32(), r.F32()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			m.Instance, m.X, m.Y, m.Z = instance, x, y, z
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>

## Opcode 0c13

**`0x0C13` — RaidLevel**

Updates a raid member's level.

Declarations: [packet.RaidLevel](../../server/internal/packet/packet.go#L347), [proto.RaidLevel](../../internal/proto/raid.go#L105).

Source notes: RaidLevel is the original member level notice, parallel to PartyLevel. RaidLevel updates a raid member's level (0x592b80).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [partyLevel (server/internal/world/party.go)](../../server/internal/world/party.go#L522)

**Client receive paths:** [applyParty (internal/game/party.go)](../../internal/game/party.go#L204), [Apply (internal/game/state.go)](../../internal/game/state.go#L653)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>partyLevel — server/internal/world/party.go</summary>

[Source definition](../../server/internal/world/party.go#L522)

**Field operations in source order** — `w.U32(s.char.ID)` → `w.U16(s.char.Level)`.

```go
func (s *Session) partyLevel() {
	if s.player == nil {
		return
	}
	partyMu.Lock()
	defer partyMu.Unlock()
	if pt := partyOf(s.player); pt != nil {
		pt.refreshLevel()
		op, label := packet.PartyLevel, "0x0C09 party member level"
		if pt.isRaid() {
			op, label = packet.RaidLevel, "0x0C13 raid member level"
		}
		w := packet.New(op)
		w.U32(s.char.ID)
		w.U16(s.char.Level)
		pt.send(w.MustFinish(), label)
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

<details><summary>applyParty — internal/game/party.go:204</summary>

[Source branch](../../internal/game/party.go#L204)

```go
case proto.PartyLevel, proto.RaidLevel:
		r := proto.NewReader(p)
		id, level := r.U32(), r.U16()
		if err := r.Err(); err != nil {
			return err
		}
		if m := s.Party.Member(id); m != nil {
			m.Level = level
		}
```

</details>

<details><summary>Apply — internal/game/state.go:653</summary>

[Source branch](../../internal/game/state.go#L653)

```go
case proto.PartyRoster, proto.PartyJoined, proto.PartyInvite, proto.PartyInviteName, proto.PartyAnswer, proto.PartyLeft, proto.PartyExpelled, proto.PartyLeader, proto.PartyBadge, proto.PartyPools, proto.PartyLevel, proto.RaidLevel, proto.PartyMove, proto.RaidMove, proto.PartyEffectAdd, proto.PartyEffectRemove, proto.RaidEffectAdd, proto.RaidEffectRemove, proto.RaidRoster, proto.RaidJoined, proto.PartyLeaveAlt, proto.RaidConvert, proto.RaidDivision, proto.RaidAutoJoin, proto.RaidSwap, proto.RaidSubLeader, proto.RaidInvite, proto.RaidAnswer, proto.RaidDisband, proto.RaidLeader, proto.RaidInviteName, proto.RaidError, proto.RaidExpel, proto.RaidPools:
		if err := s.applyParty(p); err != nil {
			return fail(err)
		}
```

</details>
