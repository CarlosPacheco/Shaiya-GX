# Protocol: Item Mall and account points

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x2601`](#opcode-2601) | AccountPoints |
| [`0x2602`](#opcode-2602) | PointBuy |
| [`0x2603`](#opcode-2603) | PointGiftSend |
| [`0x2605`](#opcode-2605) | CashPoint |
| [`0x2606`](#opcode-2606) | PointStoredItemList |
| [`0x2607`](#opcode-2607) | PointStoredItemGet |

## Opcode 2601

**`0x2601` — AccountPoints**

Sends a uint32 account points balance as part of initial world state. The Item Mall points request and reply use [0x2605](protocol-mall.md#opcode-2605).

Declarations: [packet.AccountPoints](../../server/internal/packet/packet.go#L204), [proto.AccountPoints](../../internal/proto/opcodes.go#L190).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildAccountPoints (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L96)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildAccountPoints — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L96)

**Field operations in source order** — `w.U32(points)` → `w.U8(0)`.

```go
func buildAccountPoints(points uint32) []byte {
	w := packet.New(packet.AccountPoints)
	w.U32(points)
	w.U8(0)
	return w.MustFinish()
}
```

</details>

## Opcode 2602

**`0x2602` — PointBuy**

Purchases an Item Mall product with account points and returns the purchase result.

Declarations: [packet.PointBuy](../../server/internal/packet/packet.go#L205), [proto.PointBuy](../../internal/proto/opcodes.go#L191).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L295)

**S→C serializers:** [buildPointBuyResult (server/internal/world/itemmall.go)](../../server/internal/world/itemmall.go#L29)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L39), [Apply (internal/game/state.go)](../../internal/game/state.go#L691), [confirmedMall (internal/app/mall.go)](../../internal/app/mall.go#L21)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildPointBuyResult — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L29)

**Field operations in source order** — `w.U8(result)` → `w.U32(points)` → `w.FixedString(code, 21)` → `w.U32(time32())` → `w.U32(cost)` → `w.U8(uint8(len(items)))` → `w.Bytes([]byte{g.Bag, g.Slot, g.Type, g.TypeID})` → `w.Count(g.Count)`.

```go
func buildPointBuyResult(result uint8, points uint32, code string, cost uint32, items []grantedItem) []byte {
	w := packet.New(packet.PointBuy)
	w.U8(result)
	w.U32(points)
	w.FixedString(code, 21)
	w.U32(time32())
	w.U32(cost)
	w.U8(uint8(len(items)))
	for _, g := range items {
		w.Bytes([]byte{g.Bag, g.Slot, g.Type, g.TypeID})
		w.Count(g.Count)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>MallBuyPacket — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L130)

**Field operations in source order** — `w.Fixed(code, 21, true)`.

```go
func MallBuyPacket(code string) []byte {
	w := NewWriter(PointBuy)
	w.Fixed(code, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeMallPurchase — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L44)

**Field operations in source order** — `r.U8()` → `r.U32()` → `r.Fixed(21)` → `r.U32()` → `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()`.

```go
func DecodeMallPurchase(p []byte) (MallPurchase, error) {
	r := NewReader(p)
	result := MallPurchase{Result: r.U8()}
	if err := r.Err(); err != nil {
		return result, err
	}
	if result.Result != 0 && r.Remaining() == 0 {
		return result, nil
	}
	result.Points, result.Code, result.Timestamp, result.Cost = r.U32(), r.Fixed(21), r.U32(), r.U32()
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return result, err
	}
	if n > r.Remaining()/5 {
		return result, ErrShort
	}
	result.Items = make([]MallItem, n)
	for i := range result.Items {
		result.Items[i] = MallItem{r.U8(), r.U8(), r.U8(), r.U8(), r.Count()}
	}
	result.HasDetails = true
	return result, r.Err()
}
```

```go
type MallItem struct {
	Bag, Slot, Type, TypeID uint8
	Count                   uint16
}
```

```go
type MallPurchase struct {
	Result          uint8
	HasDetails      bool
	Points          uint32
	Code            string
	Timestamp, Cost uint32
	Items           []MallItem
}
```

</details>

<details><summary>handlePointBuy — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L107)

```go
func (s *Session) handlePointBuy(p []byte) {
	if s.char == nil {
		return
	}
	code := ""
	if len(p) > 2 {
		code = packet.FixedText(p[2:])
	}
	prod := db.MustDefs().Products[code]
	if prod == nil {
		s.log.Printf("GX Server World point buy: unknown ProductList product %q", code)
		s.send(buildPointBuyResult(pointBuyNoProduct, s.points, code, 0, nil), "0x2602 point buy result")
		return
	}
	if s.points < prod.BuyCost {
		s.send(buildPointBuyResult(pointBuyNotEnoughPoints, s.points, code, prod.BuyCost, nil), "0x2602 point buy result")
		return
	}
	free := freeInventorySlots(s.items)
	var delivery []db.Item
	defs := db.MustDefs()
	for _, pi := range prod.Items {
		def := defs.Item(pi.Type, pi.TypeID)
		if def == nil || pi.Count == 0 {
			s.send(buildPointBuyResult(pointBuyNoProduct, s.points, code, 0, nil), "invalid mall definition")
			return
		}
		for remaining := pi.Count; remaining > 0; {
			if len(delivery) >= len(free) {
				s.send(buildPointBuyResult(pointBuyNotEnoughSlots, s.points, code, prod.BuyCost, nil), "0x2602 point buy result")
				return
			}
			n := min(remaining, def.MaxStack())
			slot := free[len(delivery)]
			delivery = append(delivery, db.Item{Bag: slot[0], Slot: slot[1], Type: pi.Type, TypeID: pi.TypeID, Quality: def.Quality, Count: n, MakeType: "B"})
			remaining -= n
		}
	}
	if len(delivery) == 0 {
		s.send(buildPointBuyResult(pointBuyNoProduct, s.points, code, 0, nil), "empty mall definition")
		return
	}
	left, err := db.PurchaseMallItems(s.accountID, s.char.ID, prod, delivery)
	if err != nil {
		s.log.Printf("GX Server World point buy transaction failed: %v", err)
		result := uint8(pointBuyNoProduct)
		if errors.Is(err, db.ErrNotEnoughPoints) {
			result = pointBuyNotEnoughPoints
			if balance, e := db.Points(s.accountID); e == nil {
				s.points = balance
			}
		}
		s.send(buildPointBuyResult(result, s.points, code, prod.BuyCost, nil), "0x2602 point buy result")
		return
	}
	s.points = left
	var granted []grantedItem
	for _, it := range delivery {
		s.items = append(s.items, it)
		s.send(buildAddItem(&it), "0x0205 point buy add item")
		granted = append(granted, grantedItem{it.Bag, it.Slot, it.Type, it.TypeID, it.Count})
	}

	s.log.Printf("GX Server World point buy product=%s cost=%d items=%d points_left=%d", code, prod.BuyCost, len(granted), s.points)
	s.send(buildPointBuyResult(pointBuyOK, s.points, code, prod.BuyCost, granted), "0x2602 point buy result")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:295</summary>

[Source branch](../../server/internal/world/dispatch.go#L295)

```go
case packet.PointBuy:
		s.handlePointBuy(p)
```

</details>

<details><summary>applyMall — internal/game/mall.go:39</summary>

[Source branch](../../internal/game/mall.go#L39)

```go
case proto.PointBuy:
		result, err := proto.DecodeMallPurchase(p)
		if err != nil {
			return err
		}
		if result.HasDetails {
			s.Mall.Points, s.Mall.PointsReady = result.Points, true
		}
		s.Mall.LastPurchase = result
		s.Mall.PurchaseSerial++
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

<details><summary>confirmedMall — internal/app/mall.go:21</summary>

[Source branch](../../internal/app/mall.go#L21)

```go
case proto.PointBuy:
		result := s.Mall.LastPurchase
		messages := [...]string{a.tr(12349), a.tr(12350), a.tr(12351), a.tr(12352)}
		message := a.tr(12353)
		if int(result.Result) < len(messages) {
			message = messages[result.Result]
		}
		a.questMessage(message)
```

</details>

## Opcode 2603

**`0x2603` — PointGiftSend**

Sends an Item Mall gift to a recipient and reports the outcome.

Declarations: [packet.PointGiftSend](../../server/internal/packet/packet.go#L206), [proto.PointGiftSend](../../internal/proto/opcodes.go#L192).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L297)

**S→C serializers:** [buildGiftSendResult (server/internal/world/itemmall.go)](../../server/internal/world/itemmall.go#L44)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L49), [Apply (internal/game/state.go)](../../internal/game/state.go#L691), [confirmedMall (internal/app/mall.go)](../../internal/app/mall.go#L29)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildGiftSendResult — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L44)

**Field operations in source order** — `w.U8(result)` → `w.FixedString(target, 21)` → `w.U32(points)` → `w.FixedString(code, 21)` → `w.U32(time32())` → `w.U32(cost)`.

```go
func buildGiftSendResult(result uint8, target string, points uint32, code string, cost uint32) []byte {
	w := packet.New(packet.PointGiftSend)
	w.U8(result)
	w.FixedString(target, 21)
	w.U32(points)
	w.FixedString(code, 21)
	w.U32(time32())
	w.U32(cost)
	return w.MustFinish()
}
```

</details>

<details><summary>MallGiftPacket — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L135)

**Field operations in source order** — `w.Fixed(code, 21, true)` → `w.Fixed(target, 21, true)`.

```go
func MallGiftPacket(code, target string) []byte {
	w := NewWriter(PointGiftSend)
	w.Fixed(code, 21, true)
	w.Fixed(target, 21, true)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeMallGiftResult — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L68)

**Field operations in source order** — `r.U8()` → `r.Fixed(21)` → `r.U32()` → `r.Fixed(21)` → `r.U32()` → `r.U32()`.

```go
func DecodeMallGiftResult(p []byte) (MallGiftResult, error) {
	r := NewReader(p)
	result := MallGiftResult{Result: r.U8()}
	if err := r.Err(); err != nil {
		return result, err
	}
	if result.Result != 0 && r.Remaining() == 0 {
		return result, nil
	}
	result.Target, result.Points, result.Code, result.Timestamp, result.Cost = r.Fixed(21), r.U32(), r.Fixed(21), r.U32(), r.U32()
	if err := r.Err(); err != nil {
		return result, err
	}
	result.HasDetails = true
	return result, nil
}
```

```go
type MallGiftResult struct {
	Result          uint8
	HasDetails      bool
	Target          string
	Points          uint32
	Code            string
	Timestamp, Cost uint32
}
```

</details>

<details><summary>handleGiftSend — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L175)

```go
func (s *Session) handleGiftSend(p []byte) {
	if len(p) < 44 || s.char == nil {
		return
	}
	code, target := packet.FixedText(p[2:23]), packet.FixedText(p[23:44])
	reply := func(result uint8, cost uint32) {
		s.send(buildGiftSendResult(result, target, s.points, code, cost), "0x2603 gift send result")
	}
	prod := db.MustDefs().Products[code]
	if prod == nil {
		reply(giftProductNotFound, 0)
		return
	}
	if s.points < prod.BuyCost {
		reply(giftNotEnoughPoints, prod.BuyCost)
		return
	}
	result, targetUID, left, err := db.PurchaseGift(target, s.accountID, s.char.ID, prod)
	if err != nil {
		s.log.Printf("GX Server World gift transaction failed: %v", err)
		if errors.Is(err, db.ErrNotEnoughPoints) {
			result = giftNotEnoughPoints
			if balance, e := db.Points(s.accountID); e == nil {
				s.points = balance
			}
		}
	}
	if result != db.GiftOK {
		reply(result, prod.BuyCost)
		return
	}

	s.points = left
	s.log.Printf("GX Server World gift sent product=%s to=%q account=%d", code, target, targetUID)
	reply(db.GiftOK, prod.BuyCost)
	// An online recipient sees the gift without relogging.
	if rp := FindPlayerByName(target); rp != nil {
		if list, err := buildGiftBoxList(targetUID); err == nil {
			rp.Send(list, "0x2606 gift box push")
		}
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:297</summary>

[Source branch](../../server/internal/world/dispatch.go#L297)

```go
case packet.PointGiftSend:
		s.handleGiftSend(p)
```

</details>

<details><summary>applyMall — internal/game/mall.go:49</summary>

[Source branch](../../internal/game/mall.go#L49)

```go
case proto.PointGiftSend:
		result, err := proto.DecodeMallGiftResult(p)
		if err != nil {
			return err
		}
		if result.HasDetails {
			s.Mall.Points, s.Mall.PointsReady = result.Points, true
		}
		s.Mall.LastGift = result
		s.Mall.GiftSerial++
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

<details><summary>confirmedMall — internal/app/mall.go:29</summary>

[Source branch](../../internal/app/mall.go#L29)

```go
case proto.PointGiftSend:
		result := s.Mall.LastGift
		messages := map[uint8]string{0: a.tr(12354), 1: a.tr(12355), 2: a.tr(12356), 3: a.tr(12357), 4: a.tr(12358), 5: a.tr(12359), 6: a.tr(12360), 10: a.tr(12351)}
		message := messages[result.Result]
		if message == "" {
			message = a.tr(12361)
		}
		a.questMessage(message)
```

</details>

## Opcode 2605

**`0x2605` — CashPoint**

Queries or updates the Item Mall account points display.

Declarations: [packet.CashPoint](../../server/internal/packet/packet.go#L209), [proto.CashPoint](../../internal/proto/opcodes.go#L195).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L307)

**S→C serializers:** [buildCashPoints (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L103)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L33), [Apply (internal/game/state.go)](../../internal/game/state.go#L691)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildCashPoints — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L103)

**Field operations in source order** — `w.U32(points)`.

```go
func buildCashPoints(points uint32) []byte {
	w := packet.New(packet.CashPoint)
	w.U32(points)
	return w.MustFinish()
}
```

</details>

<details><summary>MallPointsPacket — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L129)

```go
func MallPointsPacket() []byte { return NewWriter(CashPoint).Bytes() }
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

<details><summary>dispatch — server/internal/world/dispatch.go:307</summary>

[Source branch](../../server/internal/world/dispatch.go#L307)

```go
case packet.CashPoint:
		s.send(buildCashPoints(s.points), "0x2605 cash points")
```

</details>

<details><summary>applyMall — internal/game/mall.go:33</summary>

[Source branch](../../internal/game/mall.go#L33)

```go
case proto.CashPoint:
		points, err := proto.DecodeU32(p)
		if err != nil {
			return err
		}
		s.Mall.Points, s.Mall.PointsReady = points, true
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

## Opcode 2606

**`0x2606` — PointStoredItemList**

Sends the account's stored Item Mall items.

Declarations: [packet.PointStoredItemList](../../server/internal/packet/packet.go#L207), [proto.PointStoredItemList](../../internal/proto/opcodes.go#L193).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildGiftBoxList (server/internal/world/itemmall.go)](../../server/internal/world/itemmall.go#L56)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L59), [Apply (internal/game/state.go)](../../internal/game/state.go#L691)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildGiftBoxList — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L56)

**Field operations in source order** — `w.U8(uint8(min(len(gifts), db.GiftBoxSlots)))` → `w.Bytes([]byte{g.Slot, g.Type, g.TypeID})` → `w.Count(g.Count)`.

```go
func buildGiftBoxList(userUID uint32) ([]byte, error) {
	gifts, err := db.GiftBox(userUID)
	if err != nil {
		return nil, err
	}
	w := packet.New(packet.PointStoredItemList)
	w.U8(uint8(min(len(gifts), db.GiftBoxSlots)))
	for _, g := range gifts {
		w.Bytes([]byte{g.Slot, g.Type, g.TypeID})
		w.Count(g.Count)
	}
	return w.MustFinish(), nil
}
```

</details>

<details><summary>DecodeMallStored — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L84)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()`.

```go
func DecodeMallStored(p []byte) ([]MallStoredItem, error) {
	r := NewReader(p)
	n := int(r.U8())
	if err := r.Err(); err != nil {
		return nil, err
	}
	if n > 240 || n > r.Remaining()/4 {
		return nil, ErrShort
	}
	items := make([]MallStoredItem, n)
	var seen [240]bool
	for i := range items {
		it := MallStoredItem{r.U8(), r.U8(), r.U8(), r.Count()}
		if it.Slot >= 240 || it.Type == 0 || it.Count == 0 || seen[it.Slot] {
			return nil, fmt.Errorf("mall: invalid stored item %d", it.Slot)
		}
		seen[it.Slot] = true
		items[i] = it
	}
	return items, r.Err()
}
```

```go
type MallStoredItem struct {
	Slot, Type, TypeID uint8
	Count              uint16
}
```

</details>

### Dispatch and client processing

<details><summary>applyMall — internal/game/mall.go:59</summary>

[Source branch](../../internal/game/mall.go#L59)

```go
case proto.PointStoredItemList:
		items, err := proto.DecodeMallStored(p)
		if err != nil {
			return err
		}
		stored := make(map[uint8]proto.MallStoredItem, len(items))
		for _, it := range items {
			stored[it.Slot] = it
		}
		s.Mall.Stored, s.Mall.StoredReady = stored, true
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

## Opcode 2607

**`0x2607` — PointStoredItemGet**

Requests claiming a stored Item Mall item and returns the claim result.

Declarations: [packet.PointStoredItemGet](../../server/internal/packet/packet.go#L208), [proto.PointStoredItemGet](../../internal/proto/opcodes.go#L194).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L299)

**S→C serializers:** [tradePacket (server/internal/world/trade.go)](../../server/internal/world/trade.go#L117)

**Client receive paths:** [applyMall (internal/game/mall.go)](../../internal/game/mall.go#L69), [Apply (internal/game/state.go)](../../internal/game/state.go#L691), [confirmedMall (internal/app/mall.go)](../../internal/app/mall.go#L48)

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

<details><summary>MallClaimPacket — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L141)

**Field operations in source order** — `w.U8(slot)`.

```go
func MallClaimPacket(slot uint8) []byte {
	w := NewWriter(PointStoredItemGet)
	w.U8(slot)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeMallClaim — internal/proto/mall.go</summary>

[Source definition](../../internal/proto/mall.go#L105)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()`.

```go
func DecodeMallClaim(p []byte) (MallClaim, error) {
	r := NewReader(p)
	m := MallClaim{r.U8(), r.U8(), r.U8()}
	if err := r.Err(); err != nil {
		return m, err
	}
	if m.Slot >= 240 || m.Bag < 1 || m.Bag > 5 || m.InventorySlot >= 24 {
		return m, fmt.Errorf("mall: invalid claim location")
	}
	return m, nil
}
```

```go
type MallClaim struct{ Slot, Bag, InventorySlot uint8 }
```

</details>

<details><summary>handleGiftClaim — server/internal/world/itemmall.go</summary>

[Source definition](../../server/internal/world/itemmall.go#L219)

```go
func (s *Session) handleGiftClaim(p []byte) {
	if len(p) < 3 || s.char == nil || p[2] >= db.GiftBoxSlots {
		return
	}
	slot := p[2]
	refuse := func(reason uint8) {
		s.send(tradePacket(packet.Opcode(proto.GXGiftClaimRefusal), slot, reason), "0x7F2F gift claim refused")
	}
	gifts, err := db.GiftBox(s.accountID)
	if err != nil {
		s.logErr("load gift box for claim", err)
		refuse(proto.GiftClaimUnavailable)
		return
	}
	var entry *db.GiftEntry
	for i := range gifts {
		if gifts[i].Slot == slot {
			entry = &gifts[i]
		}
	}
	if entry == nil {
		refuse(proto.GiftClaimUnavailable)
		return
	}
	def := db.MustDefs().Item(entry.Type, entry.TypeID)
	if def == nil {
		refuse(proto.GiftClaimUnavailable)
		return
	}
	free := freeInventorySlots(s.items)
	if len(free) == 0 {
		refuse(proto.GiftClaimInventoryFull)
		return
	}
	it := db.Item{Bag: free[0][0], Slot: free[0][1], Type: entry.Type, TypeID: entry.TypeID, Quality: def.Quality,
		Count: min(entry.Count, def.MaxStack()), MakeType: "B"}
	ok, err := db.ClaimGift(s.accountID, s.char.ID, slot, &it)
	if err != nil || !ok {
		s.log.Printf("GX Server World gift claim failed slot=%d: %v", slot, err)
		refuse(proto.GiftClaimUnavailable)
		return
	}
	s.items = append(s.items, it)
	s.log.Printf("GX Server World gift claimed slot=%d item=%d/%d", slot, it.Type, it.TypeID)
	s.send(tradePacket(packet.PointStoredItemGet, slot, it.Bag, it.Slot), "0x2607 gift claim result")
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:299</summary>

[Source branch](../../server/internal/world/dispatch.go#L299)

```go
case packet.PointStoredItemGet:
		s.handleGiftClaim(p)
```

</details>

<details><summary>applyMall — internal/game/mall.go:69</summary>

[Source branch](../../internal/game/mall.go#L69)

```go
case proto.PointStoredItemGet:
		claim, err := proto.DecodeMallClaim(p)
		if err != nil {
			return err
		}
		gift, ok := s.Mall.Stored[claim.Slot]
		if !ok {
			return fmt.Errorf("mall: claim for unknown gift slot %d", claim.Slot)
		}
		if s.Mall.PendingClaim != nil {
			return fmt.Errorf("mall: unresolved previous claim")
		}
		delete(s.Mall.Stored, claim.Slot)
		s.Mall.PendingClaim = &MallPendingClaim{Gift: gift, Destination: claim}
		s.Mall.ClaimSerial++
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

<details><summary>confirmedMall — internal/app/mall.go:48</summary>

[Source branch](../../internal/app/mall.go#L48)

```go
case proto.PointStoredItemGet:
		claim := s.Mall.PendingClaim
		if claim == nil {
			return
		}
		def := a.itemsItem(claim.Gift.Type, claim.Gift.TypeID)
		if def == nil {
			log.Printf("mall: missing item definition %d/%d after confirmed gift claim", claim.Gift.Type, claim.Gift.TypeID)
			a.questMessageID(12137)
			return
		}
		if s.ResolveMallClaim(min(def.Quality, 4999), max(def.Count, 1)) {
			a.questMessageID(12138)
		}
```

</details>
