# Protocol: Quest lifecycle

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0901`](#opcode-0901) | QuestList |
| [`0x0902`](#opcode-0902) | QuestStart |
| [`0x0903`](#opcode-0903) | QuestEnd |
| [`0x0904`](#opcode-0904) | QuestStartAlt |
| [`0x0905`](#opcode-0905) | QuestCounter |
| [`0x0906`](#opcode-0906) | QuestFinishedList |
| [`0x0907`](#opcode-0907) | QuestChoose |
| [`0x0908`](#opcode-0908) | QuestAbandon |

## Opcode 0901

**`0x0901` — QuestList**

Sends the active quest log from the world.

Declarations: [packet.QuestList](../../server/internal/packet/packet.go#L135), [proto.QuestList](../../internal/proto/opcodes.go#L118).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [questListPackets (server/internal/world/quests.go)](../../server/internal/world/quests.go#L254)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L11), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L112)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>questListPackets — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L254)

**Field operations in source order** — `w.U8(uint8(end - start))` → `w.U16(q.ID)` → `w.U16(left)` → `w.Bytes(q.counters[:])` → `w.U8(uint8(end - start))` → `w.U16(f.QuestID)` → `w.U8(f.Success)`.

```go
func (s *Session) questListPackets() [][]byte {
	var out [][]byte
	for start := 0; start == 0 || start < len(s.quests); start += 255 {
		end := min(start+255, len(s.quests))
		w := packet.New(packet.QuestList)
		w.U8(uint8(end - start))
		for _, q := range s.quests[start:end] {
			w.U16(q.ID)
			left := uint16(0)
			if !q.endAt.IsZero() {
				left = uint16(min(max(time.Until(q.endAt), 0)/time.Minute, 65535))
			}
			w.U16(left)
			w.Bytes(q.counters[:])
		}
		out = append(out, w.MustFinish())
	}
	for start := 0; start == 0 || start < len(s.finishedQuests); start += 255 {
		end := min(start+255, len(s.finishedQuests))
		w := packet.New(packet.QuestFinishedList)
		w.U8(uint8(end - start))
		for _, f := range s.finishedQuests[start:end] {
			w.U16(f.QuestID)
			w.U8(f.Success)
		}
		out = append(out, w.MustFinish())
	}
	return out
}
```

</details>

<details><summary>DecodeQuestList — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L20)

**Field operations in source order** — `r.U8()` → `r.U16()` → `r.U16()` → `r.U8()`.

```go
func DecodeQuestList(p []byte) ([]ActiveQuest, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/7 {
		return nil, ErrShort
	}
	out := make([]ActiveQuest, n)
	for i := range out {
		q := &out[i]
		q.ID = r.U16()
		q.MinutesLeft = r.U16()
		for j := range q.Counters {
			q.Counters[j] = r.U8()
		}
	}
	return out, r.Err()
}
```

```go
type ActiveQuest struct {
	ID, MinutesLeft uint16
	Counters        [3]uint8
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:11</summary>

[Source branch](../../internal/game/state_quests_packets.go#L11)

```go
case proto.QuestList:
		quests, err := proto.DecodeQuestList(p)
		if err != nil {
			return ev.packetError(err)
		}
		if s.Quests == nil {
			s.Quests = make(map[uint16]proto.ActiveQuest)
		}
		for _, q := range quests {
			s.Quests[q.ID] = q
		}
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:112</summary>

[Source branch](../../internal/app/quests.go#L112)

```go
case proto.QuestList:
		if quests, err := proto.DecodeQuestList(p); err == nil {
			if a.questSnapshotAt == nil {
				a.questSnapshotAt = make(map[uint16]time.Time)
			}
			at := time.Now()
			for _, q := range quests {
				a.questSnapshotAt[q.ID] = at
			}
		}
```

</details>

## Opcode 0902

**`0x0902` — QuestStart**

Requests quest acceptance and reports the start of the quest.

Declarations: [packet.QuestStart](../../server/internal/packet/packet.go#L136), [proto.QuestStart](../../internal/proto/opcodes.go#L119).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L120)

**S→C serializers:** [startQuest (server/internal/world/quests.go)](../../server/internal/world/quests.go#L446)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L33), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L122)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>startQuest — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L446)

**Field operations in source order** — `w.U32(npcID)` → `w.U16(id)`.

```go
func (s *Session) startQuest(q *questDef, id uint16, npcID uint32) {
	now := time.Now()
	aq := &activeQuest{ID: id, def: q, startAt: now}
	limit := npcquest.Deadline(q.MaxMinutes, q.TickKeep)
	if limit > 0 {
		aq.endAt = now.Add(limit)
	}
	if q.MinMinutes != 0 {
		aq.successAt = now.Add(npcquest.Deadline(q.MinMinutes, 0))
	}
	after := slices.Clone(s.items)
	var removed *db.Item
	pendingUID := int64(0)
	if q.StartType == 4 {
		pendingUID = s.lastQuestItem.pendingUID
	}
	if q.StartType == 2 || q.StartType == 3 || pendingUID != 0 {
		i := slices.IndexFunc(after, func(it db.Item) bool {
			return it.Bag >= InventoryFirstBag && it.Bag <= InventoryLastBag && it.Count > 0 &&
				it.Type == q.StartItemType && it.TypeID == q.StartItemID && (pendingUID == 0 || it.UID == pendingUID)
		})
		if i < 0 {
			return
		}
		if q.StartType == 2 || pendingUID != 0 {
			after[i].Count--
			item := after[i]
			removed = &item
			if item.Count == 0 {
				after = slices.Delete(after, i, i+1)
			}
		}
	}
	var grants [][]byte
	for _, it := range q.StartItems {
		if it.Type == 0 {
			continue
		}
		def := db.MustDefs().Item(it.Type, it.TypeID)
		if def == nil {
			return
		}
		tpl := db.Item{Type: it.Type, TypeID: it.TypeID, Quality: def.Quality, MakeType: "Q"}
		adds, left := planGiveItem(&after, &tpl, uint16(max(it.Count, 1)), def.MaxStack())
		if left != 0 {
			s.send(buildAddItemError(1), "quest start inventory full")
			return
		}
		grants = append(grants, adds...)
	}
	row := aq.row()
	row.Delay = int16(min(limit/time.Minute, 32767))
	if err := db.CommitQuestStart(s.char.ID, row, s.items, after, time.Duration(q.TickStart)*time.Second); err != nil {
		if errors.Is(err, db.ErrQuestStartTerm) {
			s.questFeedback("This quest's start interval has not elapsed.")
		} else {
			s.logErr("quest start transaction", err)
		}
		return
	}
	s.items = after
	s.quests = append(s.quests, aq)
	s.syncQuestIDs(s.player)
	if s.player != nil {
		s.player.UpdateItems(s.items)
	}
	if removed != nil {
		s.send(buildRemoveItem(removed, removed.Count == 0), "quest start cost")
	}
	if pendingUID != 0 {
		s.lastQuestItem = questItemUse{}
		s.broadcastNear(buildUseItemResult(s.char.ID, removed), "0x050A quest item used", false)
	}
	w := packet.New(packet.QuestStart)
	w.U32(npcID)
	w.U16(id)
	s.send(w.MustFinish(), "0x0902 quest start")
	for _, frame := range grants {
		s.send(frame, "quest start item")
	}
	s.log.Printf("GX Server World quest %d %q started", id, q.Name)
}
```

</details>

<details><summary>QuestStartPacket — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L80)

**Field operations in source order** — `w.U32(npc)` → `w.U16(id)`.

```go
func QuestStartPacket(npc uint32, id uint16) []byte {
	w := NewWriter(QuestStart)
	w.U32(npc)
	w.U16(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeQuestStart — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L49)

**Field operations in source order** — `r.U32()` → `r.U16()`.

```go
func DecodeQuestStart(p []byte) (npc uint32, id uint16, err error) {
	r := NewReader(p)
	npc = r.U32()
	id = r.U16()
	return npc, id, r.Err()
}
```

</details>

<details><summary>handleQuestStart — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L403)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U16(p[6:])`.

```go
func (s *Session) handleQuestStart(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	npcID, _ := packet.U32(p[2:])
	id, _ := packet.U16(p[6:])
	q := findQuestDef(id)
	if q == nil || q.StartType > 4 {
		return
	}
	if q.StartType <= 2 {
		npc, ok := npcOnMap(s.char.MapID, npcID)
		if !ok || !s.questNPCInReach(npc) {
			return
		}
		if (q.StartType != 0 || q.StartNpcType != 0) && (npc.Type != q.StartNpcType || npc.TypeID != q.StartNpcID) {
			return
		}
		if q.StartType == 0 && !s.questPrerequisites(q) {
			return
		}
	} else if npcID != uint32(q.StartItemID) {
		return
	}
	if q.StartType == 4 && (s.lastQuestItem.item != [2]uint8{q.StartItemType, q.StartItemID} || !time.Now().Before(s.lastQuestItem.deadline)) {
		return
	}
	if s.findQuest(id) != nil || s.questFinished(id, false) || !s.questEnableStart(q) {
		s.log.Printf("GX Server World quest %d refused (active, finished or requirements)", id)
		return
	}
	if reason := s.questStartRestriction(q); reason != "" {
		s.questFeedback(reason)
		return
	}
	// The native acknowledgement carries an NPC only for types 1 and 2.
	context := npcID
	if q.StartType == 0 || q.StartType >= 3 {
		context = 0
	}
	s.startQuest(q, id, context)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:120</summary>

[Source branch](../../server/internal/world/dispatch.go#L120)

```go
case packet.QuestStart, packet.QuestStartAlt:
		s.handleQuestStart(p)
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:33</summary>

[Source branch](../../internal/game/state_quests_packets.go#L33)

```go
case proto.QuestStart:
		_, id, err := proto.DecodeQuestStart(p)
		if err != nil {
			return ev.packetError(err)
		}
		if s.Quests == nil {
			s.Quests = make(map[uint16]proto.ActiveQuest)
		}
		s.Quests[id] = proto.ActiveQuest{ID: id}
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:122</summary>

[Source branch](../../internal/app/quests.go#L122)

```go
case proto.QuestStart:
		_, id, err := proto.DecodeQuestStart(p)
		if err == nil {
			if a.questStartedAt == nil {
				a.questStartedAt = make(map[uint16]time.Time)
			}
			a.questStartedAt[id] = time.Now()
			delete(a.questSnapshotAt, id)
			if a.wv != nil {
				a.playUISound("bgm_quest01.wav") // 0x575bc0
			}
			if a.msg.Get(219) != "" {
				a.systemMessage(3, 219, nil)
			} else {
				a.questMessage(a.msg.Format(12382, map[string]string{"v": a.questName(id)}))
			}
		}
```

</details>

## Opcode 0903

**`0x0903` — QuestEnd**

Requests quest completion and returns the outcome.

Declarations: [packet.QuestEnd](../../server/internal/packet/packet.go#L137), [proto.QuestEnd](../../internal/proto/opcodes.go#L120).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L122)

**S→C serializers:** [completeQuest (server/internal/world/quests.go)](../../server/internal/world/quests.go#L618), [awardQuest (server/internal/world/quests.go)](../../server/internal/world/quests.go#L720)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L60), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L153)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>completeQuest — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L618)

**Field operations in source order** — `w.U32(ctx)` → `w.U16(q.ID)` → `w.Bytes(make([]byte, 14))` → `w.U16(q.ID)`.

```go
func (s *Session) completeQuest(q *activeQuest, ctx uint32, success, requested bool) {
	d := q.def
	if !success {
		if !s.removeQuest(q, 0) {
			return
		}
		w := packet.New(packet.QuestEnd)
		w.U32(ctx)
		w.U16(q.ID)
		w.Bytes(make([]byte, 14))
		s.send(w.MustFinish(), "0x0903 quest failed")
		s.log.Printf("GX Server World quest %d failed", q.ID)
		return
	}
	now := time.Now()
	if q.expired(now) {
		s.completeQuest(q, ctx, false, requested)
		return
	}
	totals, ready := s.questObjectives(q)
	if !ready {
		return
	}
	if now.Before(q.successAt) {
		if requested {
			s.questFeedback("The minimum quest time has not elapsed.")
		}
		return
	}
	eligible := func(i int) bool {
		return s.questRewardEligible(q, d.Results[i], totals, now)
	}
	switch {
	case d.ResultType == 1:
		if eligible(0) {
			s.awardQuest(q, 0, ctx)
			return
		}
	case d.UserSelect != 0:
		for i := 0; i < min(int(d.UserSelect), len(d.Results)); i++ {
			if eligible(i) {
				q.success = 1
				w := packet.New(packet.QuestChoose)
				w.U16(q.ID)
				s.send(w.MustFinish(), "0x0907 quest reward choice")
				return
			}
		}
	default:
		for i := len(d.Results) - 1; i >= 0; i-- {
			if (i == 0 || d.Results[i].hasRequirements()) && eligible(i) {
				s.awardQuest(q, uint8(i), ctx)
				return
			}
		}
	}
	if requested {
		s.questFeedback("No quest reward is available yet. Check the reward requirements.")
	}
}
```

</details>

<details><summary>awardQuest — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L720)

**Field operations in source order** — `w.U32(ctx)` → `w.U16(q.ID)` → `w.U8(1)` → `w.U8(variant)` → `w.U32(credited.base)` → `w.U32(res.Money)` → `w.Bytes([]byte{reward.Bag, reward.Slot, reward.Type, reward.TypeID})` → `w.Bytes(make([]byte, 4))`.

```go
func (s *Session) awardQuest(q *activeQuest, variant uint8, ctx uint32) {
	if s.char == nil || q == nil || s.findQuest(q.ID) != q || variant >= 3 {
		return
	}
	res := q.def.Results[variant]
	exp := res.Exp
	change := db.CharacterChange{Before: *s.char, After: *s.char, ItemsBefore: s.items, ItemsAfter: append([]db.Item(nil), s.items...)}
	var packets [][]byte
	if q.def.EndType == 1 {
		var ok bool
		change.ItemsAfter, packets, ok = planQuestItems(q.def, res, s.items)
		if !ok {
			return
		}
	}
	var reward *db.Item
	if res.ItemType != 0 {
		def := db.MustDefs().Item(res.ItemType, res.ItemTypeID)
		if def == nil {
			s.log.Printf("GX Server World quest %d has invalid reward definition", q.ID)
			return
		}
		tpl := db.Item{Type: res.ItemType, TypeID: res.ItemTypeID, Quality: def.Quality, MakeType: "Q"}
		adds, left := planGiveItem(&change.ItemsAfter, &tpl, 1, def.MaxStack())
		if left != 0 {
			s.send(buildAddItemError(1), "quest reward inventory full")
			return
		}
		packets = append(packets, adds...)
		for i := len(change.ItemsAfter) - 1; i >= 0; i-- {
			it := &change.ItemsAfter[i]
			if it.Type == tpl.Type && it.TypeID == tpl.TypeID {
				reward = it
				break
			}
		}
	}
	change.After.Money = uint32(min(uint64(change.After.Money)+uint64(res.Money), db.MoneyCap))
	credited := applyExperienceAward(&change.After, exp, s.perfectParty())
	levels := change.After.Level - change.Before.Level
	if levels > 0 {
		st := StatsFor(&change.After, s.equipment())
		change.After.CurrentHP, change.After.CurrentMP, change.After.CurrentSP = st.MaxHP, st.MaxMP, st.MaxSP
	}
	completion := db.QuestCompletion{CharacterID: s.char.ID, QuestID: q.ID, Repeatable: q.def.TickReceive != 0}
	if err := db.CommitGameplay([]db.CharacterChange{change}, &completion); err != nil {
		s.log.Printf("GX Server World quest %d transaction failed: %v", q.ID, err)
		return
	}
	// Publishing is deliberately after commit: failures retain the active quest,
	// required items, character stats, gold and reward-choice state unchanged.
	*s.char = change.After
	s.items = change.ItemsAfter
	s.removeQuestFromMemory(q, 1)
	s.syncPlayer()
	s.partyPools()
	if s.player != nil {
		s.player.UpdateItems(s.items)
	}
	for _, p := range packets {
		s.send(p, "quest committed item")
	}
	if res.Money != 0 {
		s.send(buildSetMoney(s.char.Money), "0x0213 quest gold")
	}
	w := packet.New(packet.QuestEnd)
	w.U32(ctx)
	w.U16(q.ID)
	w.U8(1)
	w.U8(variant)
	w.U32(credited.base)
	w.U32(res.Money)
	if reward != nil {
		w.Bytes([]byte{reward.Bag, reward.Slot, reward.Type, reward.TypeID})
	} else {
		w.Bytes(make([]byte, 4))
	}
	s.send(w.MustFinish(), "0x0903 quest completed")
	s.notifyExpGain(credited, levels)
	s.log.Printf("GX Server World quest %d committed variant %d exp %d money %d", q.ID, variant, credited.base+credited.perfect, res.Money)
}
```

</details>

<details><summary>QuestEndPacket — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L86)

**Field operations in source order** — `w.U32(npc)` → `w.U16(id)`.

```go
func QuestEndPacket(npc uint32, id uint16) []byte {
	w := NewWriter(QuestEnd)
	w.U32(npc)
	w.U16(id)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeQuestEnd — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L62)

**Field operations in source order** — `r.U32()` → `r.U16()` → `r.U8()` → `r.U8()` → `r.U32()` → `r.U32()` → `r.U8()`.

```go
func DecodeQuestEnd(p []byte) (q QuestEndResult, err error) {
	r := NewReader(p)
	q.NPC = r.U32()
	q.ID = r.U16()
	q.Success = r.U8()
	q.Variant = r.U8()
	q.Experience = r.U32()
	q.Money = r.U32()
	for i := range q.Item {
		q.Item[i] = r.U8()
	}
	return q, r.Err()
}
```

```go
type QuestEndResult struct {
	NPC               uint32
	ID                uint16
	Success, Variant  uint8
	Experience, Money uint32
	Item              [4]uint8
}
```

</details>

<details><summary>handleQuestEnd — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L590)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U16(p[6:])`.

```go
func (s *Session) handleQuestEnd(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	npcID, _ := packet.U32(p[2:])
	id, _ := packet.U16(p[6:])
	q := s.findQuest(id)
	if q == nil {
		return
	}
	d := q.def
	if d.EndType > 3 || (d.EndType == 0 && d.EndNpcType == 0) {
		return
	}
	if d.EndNpcType != 0 || npcID != 0 {
		if _, ok := s.npcMatches(npcID, d.EndNpcType, d.EndNpcID); !ok {
			return
		}
	}
	ctx := npcID
	if d.EndType >= 2 {
		ctx = 0
	}
	q.rewardNPC = npcID
	s.completeQuest(q, ctx, true, true)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:122</summary>

[Source branch](../../server/internal/world/dispatch.go#L122)

```go
case packet.QuestEnd:
		s.handleQuestEnd(p)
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:60</summary>

[Source branch](../../internal/game/state_quests_packets.go#L60)

```go
case proto.QuestEnd:
		result, err := proto.DecodeQuestEnd(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.LastQuestEnd = result
		delete(s.Quests, result.ID)
		if s.QuestChoosing && s.QuestChoice == result.ID {
			s.QuestChoosing = false
		}
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:153</summary>

[Source branch](../../internal/app/quests.go#L153)

```go
case proto.QuestEnd:
		result, err := proto.DecodeQuestEnd(p)
		if err == nil {
			if result.Success != 0 && a.wv != nil && a.assets != nil {
				a.startSkillImpact(a.state.SelfID, a.state.SelfID, "Effect/up.EFT", 1)
				a.playSound("bgm_quest02.wav", a.wv.pos[0], a.wv.pos[2])
			}
			delete(a.questTracker.expanded, result.ID)
			delete(a.questStartedAt, result.ID)
			delete(a.questSnapshotAt, result.ID)
			// A timed or automatic quest can end before the quest UI has ever
			// loaded definitions. Its repeatability still determines whether
			// Rapture records it as finished.
			if !a.questDataLoaded && a.arc != nil {
				_ = a.loadQuests()
			}
			if result.ID > 0 && int(result.ID) <= len(a.questDefs) {
				if a.state.FinishedQuests == nil {
					a.state.FinishedQuests = make(map[uint16]uint8)
				}
				if a.questDefs[result.ID-1].TickReceive == 0 {
					a.state.FinishedQuests[result.ID] = result.Success
				} else {
					delete(a.state.FinishedQuests, result.ID)
				}
			}
			dialogue := result.Success != 0 && a.shop.npcID != 0 && a.npcQuest.selected == result.ID && a.npcQuest.ending
			if dialogue {
				copy := result
				a.npcQuest.result = &copy
				if a.npcQuestUI != nil {
					a.npcQuestUI.ResetDescriptionScroll()
				}
			}
			status := "ended"
			if result.Success != 0 {
				status = "completed"
			}
			if a.msg.Get(243) != "" {
				id := 244
				if result.Success != 0 {
					id = 243
				}
				a.systemMessage(3, id, nil)
			} else {
				a.questMessage(a.msg.Format(12316, map[string]string{"v": status, "v2": a.questName(result.ID)}))
			}
			if result.Success != 0 && !dialogue {
				var def sdata.Quest
				if result.ID > 0 && int(result.ID) <= len(a.questDefs) {
					def = a.questDefs[result.ID-1]
				}
				a.questMessage(a.questResultText(def, &result))
			} else if result.Success == 0 && result.ID > 0 && int(result.ID) <= len(a.questDefs) {
				if text := questText(a.questDefs[result.ID-1].Descriptions[3]); text != "" {
					a.questMessage(text)
				}
			}
		}
```

</details>

## Opcode 0904

**`0x0904` — QuestStartAlt**

Accepts the alternate quest-start request form.

Declarations: [packet.QuestStartAlt](../../server/internal/packet/packet.go#L138), [proto.QuestStartAlt](../../internal/proto/opcodes.go#L121).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L120)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleQuestStart — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L403)

**Field operations in source order** — `packet.U32(p[2:])` → `packet.U16(p[6:])`.

```go
func (s *Session) handleQuestStart(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	npcID, _ := packet.U32(p[2:])
	id, _ := packet.U16(p[6:])
	q := findQuestDef(id)
	if q == nil || q.StartType > 4 {
		return
	}
	if q.StartType <= 2 {
		npc, ok := npcOnMap(s.char.MapID, npcID)
		if !ok || !s.questNPCInReach(npc) {
			return
		}
		if (q.StartType != 0 || q.StartNpcType != 0) && (npc.Type != q.StartNpcType || npc.TypeID != q.StartNpcID) {
			return
		}
		if q.StartType == 0 && !s.questPrerequisites(q) {
			return
		}
	} else if npcID != uint32(q.StartItemID) {
		return
	}
	if q.StartType == 4 && (s.lastQuestItem.item != [2]uint8{q.StartItemType, q.StartItemID} || !time.Now().Before(s.lastQuestItem.deadline)) {
		return
	}
	if s.findQuest(id) != nil || s.questFinished(id, false) || !s.questEnableStart(q) {
		s.log.Printf("GX Server World quest %d refused (active, finished or requirements)", id)
		return
	}
	if reason := s.questStartRestriction(q); reason != "" {
		s.questFeedback(reason)
		return
	}
	// The native acknowledgement carries an NPC only for types 1 and 2.
	context := npcID
	if q.StartType == 0 || q.StartType >= 3 {
		context = 0
	}
	s.startQuest(q, id, context)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:120</summary>

[Source branch](../../server/internal/world/dispatch.go#L120)

```go
case packet.QuestStart, packet.QuestStartAlt:
		s.handleQuestStart(p)
```

</details>

## Opcode 0905

**`0x0905` — QuestCounter**

Sends progress counters for an active quest.

Declarations: [packet.QuestCounter](../../server/internal/packet/packet.go#L139), [proto.QuestCounter](../../internal/proto/opcodes.go#L122).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [bumpQuestCounter (server/internal/world/quests.go)](../../server/internal/world/quests.go#L832), [questKillCount (server/internal/world/quests.go)](../../server/internal/world/quests.go#L851)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L42), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L143)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>bumpQuestCounter — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L832)

**Field operations in source order** — `w.U16(q.ID)` → `w.U8(uint8(slot))` → `w.U8(q.counters[slot])`.

```go
func (s *Session) bumpQuestCounter(q *activeQuest, slot int) {
	if q.counters[slot] == 255 {
		return
	}
	q.counters[slot]++
	if err := db.SaveCharacterQuest(s.char.ID, q.row()); err != nil {
		q.counters[slot]--
		s.logErr("save quest counter", err)
		return
	}
	w := packet.New(packet.QuestCounter)
	w.U16(q.ID)
	w.U8(uint8(slot))
	w.U8(q.counters[slot])
	s.send(w.MustFinish(), "0x0905 quest counter")
}
```

</details>

<details><summary>questKillCount — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L851)

**Field operations in source order** — `w.U16(q.ID)` → `w.U8(uint8(slot))` → `w.U8(value)`.

```go
func (s *Session) questKillCount(mobID uint16, count uint8) bool {
	if s.char == nil {
		return true
	}
	type update struct {
		quest    *activeQuest
		counters [3]uint8
	}
	var changes []update
	var rows []db.CharQuest
	var packets [][]byte
	now := time.Now()
	for _, id := range mobQuestLinks[mobID] {
		q := s.findQuest(id)
		if q == nil || q.def.EndType != 2 || (q.def.MinMinutes != 0 && now.After(q.successAt)) {
			continue
		}
		planned := *q
		changed := false
		for slot := 0; slot < 2; slot++ {
			if q.def.MobIDs[slot] != mobID {
				continue
			}
			value := uint8(min(uint16(planned.counters[slot])+uint16(count), 255))
			if value == planned.counters[slot] {
				continue
			}
			planned.counters[slot] = value
			changed = true
			w := packet.New(packet.QuestCounter)
			w.U16(q.ID)
			w.U8(uint8(slot))
			w.U8(value)
			packets = append(packets, w.MustFinish())
		}
		if changed {
			rows = append(rows, planned.row())
			changes = append(changes, update{q, planned.counters})
		}
	}
	if err := db.SaveCharacterQuests(s.char.ID, rows); err != nil {
		s.logErr("quest kill transaction", err)
		return false
	}
	for _, change := range changes {
		change.quest.counters = change.counters
	}
	for _, frame := range packets {
		s.send(frame, "0x0905 committed quest counter")
	}
	for _, change := range changes {
		q := change.quest
		if s.findQuest(q.ID) == q && q.def.EndNpcType == 0 && q.counters[0] >= q.def.MobCounts[0] && q.counters[1] >= q.def.MobCounts[1] {
			s.completeQuest(q, 0, true, false)
		}
	}
	return true
}
```

</details>

<details><summary>DecodeQuestCounter — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L55)

**Field operations in source order** — `r.U16()` → `r.U8()` → `r.U8()`.

```go
func DecodeQuestCounter(p []byte) (id uint16, slot, value uint8, err error) {
	r := NewReader(p)
	id = r.U16()
	slot = r.U8()
	value = r.U8()
	return id, slot, value, r.Err()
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:42</summary>

[Source branch](../../internal/game/state_quests_packets.go#L42)

```go
case proto.QuestCounter:
		id, slot, value, err := proto.DecodeQuestCounter(p)
		if err != nil {
			return ev.packetError(err)
		}
		if slot >= 3 {
			return ev.packetError(fmt.Errorf("invalid quest counter slot %d", slot))
		}
		if q, ok := s.Quests[id]; ok {
			q.Counters[slot] = value
			s.Quests[id] = q
		}
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:143</summary>

[Source branch](../../internal/app/quests.go#L143)

```go
case proto.QuestCounter:
		id, slot, _, err := proto.DecodeQuestCounter(p)
		if err == nil {
			a.confirmedQuestProgress(id, slot)
		}
```

</details>

## Opcode 0906

**`0x0906` — QuestFinishedList**

Sends the completed quest history.

Declarations: [packet.QuestFinishedList](../../server/internal/packet/packet.go#L143), [proto.QuestFinishedList](../../internal/proto/opcodes.go#L126).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [questListPackets (server/internal/world/quests.go)](../../server/internal/world/quests.go#L254)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L22)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>questListPackets — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L254)

**Field operations in source order** — `w.U8(uint8(end - start))` → `w.U16(q.ID)` → `w.U16(left)` → `w.Bytes(q.counters[:])` → `w.U8(uint8(end - start))` → `w.U16(f.QuestID)` → `w.U8(f.Success)`.

```go
func (s *Session) questListPackets() [][]byte {
	var out [][]byte
	for start := 0; start == 0 || start < len(s.quests); start += 255 {
		end := min(start+255, len(s.quests))
		w := packet.New(packet.QuestList)
		w.U8(uint8(end - start))
		for _, q := range s.quests[start:end] {
			w.U16(q.ID)
			left := uint16(0)
			if !q.endAt.IsZero() {
				left = uint16(min(max(time.Until(q.endAt), 0)/time.Minute, 65535))
			}
			w.U16(left)
			w.Bytes(q.counters[:])
		}
		out = append(out, w.MustFinish())
	}
	for start := 0; start == 0 || start < len(s.finishedQuests); start += 255 {
		end := min(start+255, len(s.finishedQuests))
		w := packet.New(packet.QuestFinishedList)
		w.U8(uint8(end - start))
		for _, f := range s.finishedQuests[start:end] {
			w.U16(f.QuestID)
			w.U8(f.Success)
		}
		out = append(out, w.MustFinish())
	}
	return out
}
```

</details>

<details><summary>DecodeFinishedQuests — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L37)

**Field operations in source order** — `r.U8()` → `r.U16()` → `r.U8()`.

```go
func DecodeFinishedQuests(p []byte) ([]FinishedQuest, error) {
	r := NewReader(p)
	n := int(r.U8())
	if n > r.Remaining()/3 {
		return nil, ErrShort
	}
	out := make([]FinishedQuest, n)
	for i := range out {
		out[i] = FinishedQuest{r.U16(), r.U8()}
	}
	return out, r.Err()
}
```

```go
type FinishedQuest struct {
	ID      uint16
	Success uint8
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:22</summary>

[Source branch](../../internal/game/state_quests_packets.go#L22)

```go
case proto.QuestFinishedList:
		quests, err := proto.DecodeFinishedQuests(p)
		if err != nil {
			return ev.packetError(err)
		}
		if s.FinishedQuests == nil {
			s.FinishedQuests = make(map[uint16]uint8)
		}
		for _, q := range quests {
			s.FinishedQuests[q.ID] = q.Success
		}
```

</details>

## Opcode 0907

**`0x0907` — QuestChoose**

Requests selection of a quest reward option and handles the corresponding result.

Declarations: [packet.QuestChoose](../../server/internal/packet/packet.go#L140), [proto.QuestChoose](../../internal/proto/opcodes.go#L123).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L124)

**S→C serializers:** [completeQuest (server/internal/world/quests.go)](../../server/internal/world/quests.go#L618)

**Client receive paths:** [questMapStateChanged (internal/game/quest_map.go)](../../internal/game/quest_map.go#L13), [Apply (internal/game/state.go)](../../internal/game/state.go#L685), [applyQuestsPacket (internal/game/state_quests_packets.go)](../../internal/game/state_quests_packets.go#L54), [confirmedQuest (internal/app/quests.go)](../../internal/app/quests.go#L148)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>completeQuest — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L618)

**Field operations in source order** — `w.U32(ctx)` → `w.U16(q.ID)` → `w.Bytes(make([]byte, 14))` → `w.U16(q.ID)`.

```go
func (s *Session) completeQuest(q *activeQuest, ctx uint32, success, requested bool) {
	d := q.def
	if !success {
		if !s.removeQuest(q, 0) {
			return
		}
		w := packet.New(packet.QuestEnd)
		w.U32(ctx)
		w.U16(q.ID)
		w.Bytes(make([]byte, 14))
		s.send(w.MustFinish(), "0x0903 quest failed")
		s.log.Printf("GX Server World quest %d failed", q.ID)
		return
	}
	now := time.Now()
	if q.expired(now) {
		s.completeQuest(q, ctx, false, requested)
		return
	}
	totals, ready := s.questObjectives(q)
	if !ready {
		return
	}
	if now.Before(q.successAt) {
		if requested {
			s.questFeedback("The minimum quest time has not elapsed.")
		}
		return
	}
	eligible := func(i int) bool {
		return s.questRewardEligible(q, d.Results[i], totals, now)
	}
	switch {
	case d.ResultType == 1:
		if eligible(0) {
			s.awardQuest(q, 0, ctx)
			return
		}
	case d.UserSelect != 0:
		for i := 0; i < min(int(d.UserSelect), len(d.Results)); i++ {
			if eligible(i) {
				q.success = 1
				w := packet.New(packet.QuestChoose)
				w.U16(q.ID)
				s.send(w.MustFinish(), "0x0907 quest reward choice")
				return
			}
		}
	default:
		for i := len(d.Results) - 1; i >= 0; i-- {
			if (i == 0 || d.Results[i].hasRequirements()) && eligible(i) {
				s.awardQuest(q, uint8(i), ctx)
				return
			}
		}
	}
	if requested {
		s.questFeedback("No quest reward is available yet. Check the reward requirements.")
	}
}
```

</details>

<details><summary>QuestChoosePacket — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L92)

**Field operations in source order** — `w.U16(id)` → `w.U8(choice)`.

```go
func QuestChoosePacket(id uint16, choice uint8) []byte {
	w := NewWriter(QuestChoose)
	w.U16(id)
	w.U8(choice)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeQuestChoice — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L75)

**Field operations in source order** — `r.U16()`.

```go
func DecodeQuestChoice(p []byte) (uint16, error) {
	r := NewReader(p)
	id := r.U16()
	return id, r.Err()
}
```

</details>

<details><summary>handleQuestChoose — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L680)

**Field operations in source order** — `packet.U16(p[2:])`.

```go
func (s *Session) handleQuestChoose(p []byte) {
	if len(p) < 5 || s.char == nil {
		return
	}
	id, _ := packet.U16(p[2:])
	choice := p[4]
	q := s.findQuest(id)
	if q == nil || q.success == 0 || choice >= q.def.UserSelect || choice >= 3 {
		return
	}
	if q.rewardNPC != 0 {
		if _, ok := s.npcMatches(q.rewardNPC, q.def.EndNpcType, q.def.EndNpcID); !ok {
			return
		}
	}
	now := time.Now()
	if q.expired(now) {
		s.completeQuest(q, 0, false, true)
		return
	}
	totals, ready := s.questObjectives(q)
	if !ready || !s.questRewardEligible(q, q.def.Results[choice], totals, now) {
		s.questFeedback("You do not meet the requirements for this reward.")
		return
	}
	s.awardQuest(q, choice, 0)
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:124</summary>

[Source branch](../../server/internal/world/dispatch.go#L124)

```go
case packet.QuestChoose:
		s.handleQuestChoose(p)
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

<details><summary>Apply — internal/game/state.go:685</summary>

[Source branch](../../internal/game/state.go#L685)

```go
case proto.QuestList, proto.QuestFinishedList, proto.QuestStart, proto.QuestCounter, proto.QuestChoose, proto.QuestEnd:
		return s.applyQuestsPacket(p, ev)
```

</details>

<details><summary>applyQuestsPacket — internal/game/state_quests_packets.go:54</summary>

[Source branch](../../internal/game/state_quests_packets.go#L54)

```go
case proto.QuestChoose:
		id, err := proto.DecodeQuestChoice(p)
		if err != nil {
			return ev.packetError(err)
		}
		s.QuestChoice, s.QuestChoosing = id, true
```

</details>

<details><summary>confirmedQuest — internal/app/quests.go:148</summary>

[Source branch](../../internal/app/quests.go#L148)

```go
case proto.QuestChoose:
		id, err := proto.DecodeQuestChoice(p)
		if err == nil {
			a.questMessage(a.msg.Format(12315, map[string]string{"v": fmt.Sprint(id)}))
		}
```

</details>

## Opcode 0908

**`0x0908` — QuestAbandon**

Requests abandonment of an active quest.

Declarations: [packet.QuestAbandon](../../server/internal/packet/packet.go#L141), [proto.QuestAbandon](../../internal/proto/opcodes.go#L124).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L126)

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>QuestAbandonPacket — internal/proto/quest.go</summary>

[Source definition](../../internal/proto/quest.go#L98)

**Field operations in source order** — `w.U16(id)`.

```go
func QuestAbandonPacket(id uint16) []byte { w := NewWriter(QuestAbandon); w.U16(id); return w.Bytes() }
```

</details>

<details><summary>handleQuestAbandon — server/internal/world/quests.go</summary>

[Source definition](../../server/internal/world/quests.go#L709)

**Field operations in source order** — `packet.U16(p[2:])`.

```go
func (s *Session) handleQuestAbandon(p []byte) {
	if len(p) < 4 || s.char == nil {
		return
	}
	id, _ := packet.U16(p[2:])
	if q := s.findQuest(id); q != nil {
		s.completeQuest(q, 0, false, true)
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:126</summary>

[Source branch](../../server/internal/world/dispatch.go#L126)

```go
case packet.QuestAbandon:
		s.handleQuestAbandon(p)
```

</details>
