# Protocol: Shops, storage and blacksmith

> Generated from Go source by the local server reference tool.

[Game packets](game-packets.md) · [All opcodes](server-opcodes.md) · [Wire conventions](server-protocol.md) · [Server architecture](server-architecture.md)

Client codecs operate on opcode + body; server packet.Writer emits length + opcode + body. Excerpts preserve the respective construction API. Go wire methods specify widths, not host struct alignment. `Count` is special: see the stack-width compatibility rules. Loops, conditions, helper calls and fixed string sizes are significant; do not flatten them into a single fixed-size struct.

## On this page

| Opcode | Source name |
|---|---|
| [`0x0702`](#opcode-0702) | ShopBuy |
| [`0x0703`](#opcode-0703) | ShopSell |
| [`0x0711`](#opcode-0711) | WarehouseItemList |
| [`0x0801`](#opcode-0801) | GemAdd |
| [`0x0802`](#opcode-0802) | GemRemove |
| [`0x0803`](#opcode-0803) | CloakAdd |
| [`0x0804`](#opcode-0804) | CloakRemove |
| [`0x0805`](#opcode-0805) | EnchantAdd |
| [`0x0806`](#opcode-0806) | ItemCompose |
| [`0x0809`](#opcode-0809) | GemAddPossibility |
| [`0x080A`](#opcode-080a) | GemRemovePossibility |
| [`0x0811`](#opcode-0811) | ItemTransfer |
| [`0x0830`](#opcode-0830) | ChaosList |
| [`0x0831`](#opcode-0831) | ChaosRecipe |
| [`0x0832`](#opcode-0832) | ChaosSynthesis |
| [`0xB101`](#opcode-b101) | BankItemList |

## Opcode 0702

**`0x0702` — ShopBuy**

Requests a purchase from an NPC shop and returns the result.

Declarations: [packet.ShopBuy](../../server/internal/packet/packet.go#L79), [proto.ShopBuy](../../internal/proto/opcodes.go#L62).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L118)

**S→C serializers:** [buildShopBuyResult (server/internal/world/npcquest.go)](../../server/internal/world/npcquest.go#L132)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L790), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L159), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L362), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L365)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildShopBuyResult — server/internal/world/npcquest.go</summary>

[Source definition](../../server/internal/world/npcquest.go#L132)

**Field operations in source order** — `w.Bytes([]byte{result, bag, slot, itemType, typeID})` → `w.Count(count)` → `w.U32(money)`.

```go
func buildShopBuyResult(result, bag, slot, itemType, typeID uint8, count uint16, money uint32) []byte {
	w := packet.New(packet.ShopBuy)
	w.Bytes([]byte{result, bag, slot, itemType, typeID})
	w.Count(count)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>ShopBuyPacket — internal/proto/shop.go</summary>

[Source definition](../../internal/proto/shop.go#L4)

**Field operations in source order** — `w.U32(npc)` → `w.U8(index)` → `w.Count(count)`.

```go
func ShopBuyPacket(npc uint32, index uint8, count uint16) []byte {
	w := NewWriter(ShopBuy)
	w.U32(npc)
	w.U8(index)
	w.Count(count)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeShopResult — internal/proto/shop.go</summary>

[Source definition](../../internal/proto/shop.go#L26)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U32()`.

```go
func DecodeShopResult(p []byte) (m ShopResult, err error) {
	r := NewReader(p)
	m.Result, m.Bag, m.Slot, m.Type, m.TypeID, m.Count = r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.Count()
	m.Money = r.U32()
	return m, r.Err()
}
```

```go
type ShopResult struct {
	Result, Bag, Slot, Type, TypeID uint8
	Count                           uint16
	Money                           uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:118</summary>

[Source branch](../../server/internal/world/dispatch.go#L118)

```go
case packet.ShopBuy:
		s.handleShopBuy(p)
```

</details>

<details><summary>Apply — internal/game/state.go:790</summary>

[Source branch](../../internal/game/state.go#L790)

```go
case proto.ShopBuy, proto.ShopSell:
		result, err := proto.DecodeShopResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastShop = result
		if result.Result == 0 {
			s.Details.Money = min(result.Money, proto.MoneyCap)
			it := s.Inventory[[2]uint8{result.Bag, result.Slot}]
			it.Bag, it.Slot, it.Type, it.TypeID, it.Count = result.Bag, result.Slot, result.Type, result.TypeID, result.Count
			s.applyItem(it)
		}
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:159</summary>

[Source branch](../../internal/app/audio.go#L159)

```go
case proto.ShopBuy:
		if r := a.state.LastShop; r.Result == 0 {
			a.playUISound("ui_pay001.ogg")
		} else if r.Result <= 2 {
			a.playUISound("ui_error001.ogg")
		}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:362</summary>

[Source branch](../../internal/app/world_packets.go#L362)

```go
if op == proto.ShopBuy || op == proto.ShopSell {
		a.shop.pending = false
		a.inventory.pending = false
		if op == proto.ShopBuy && a.state.LastShop.Result == 0 {
			r := a.state.LastShop
			key := [2]uint8{r.Bag, r.Slot}
			it := a.state.Inventory[key]
			if def := a.itemsItem(it.Type, it.TypeID); def != nil {
				it.Quality = def.Quality
				a.state.Inventory[key] = it
			}
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:365</summary>

[Source branch](../../internal/app/world_packets.go#L365)

```go
if op == proto.ShopBuy && a.state.LastShop.Result == 0 {
			r := a.state.LastShop
			key := [2]uint8{r.Bag, r.Slot}
			it := a.state.Inventory[key]
			if def := a.itemsItem(it.Type, it.TypeID); def != nil {
				it.Quality = def.Quality
				a.state.Inventory[key] = it
			}
		}
```

</details>

## Opcode 0703

**`0x0703` — ShopSell**

Requests sale of an inventory item to an NPC shop and returns the result.

Declarations: [packet.ShopSell](../../server/internal/packet/packet.go#L150), [proto.ShopSell](../../internal/proto/opcodes.go#L133).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L116)

**S→C serializers:** [buildShopSellResult (server/internal/world/warehouse.go)](../../server/internal/world/warehouse.go#L248)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L790), [confirmedSound (internal/app/audio.go)](../../internal/app/audio.go#L165), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L362)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildShopSellResult — server/internal/world/warehouse.go</summary>

[Source definition](../../server/internal/world/warehouse.go#L248)

**Field operations in source order** — `w.Bytes([]byte{result, bag, slot, itemType, typeID})` → `w.Count(remaining)` → `w.U32(money)`.

```go
func buildShopSellResult(result, bag, slot, itemType, typeID uint8, remaining uint16, money uint32) []byte {
	w := packet.New(packet.ShopSell)
	w.Bytes([]byte{result, bag, slot, itemType, typeID})
	w.Count(remaining)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>ShopSellPacket — internal/proto/shop.go</summary>

[Source definition](../../internal/proto/shop.go#L13)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.Count(count)`.

```go
func ShopSellPacket(bag, slot uint8, count uint16) []byte {
	w := NewWriter(ShopSell)
	w.Raw([]byte{bag, slot})
	w.Count(count)
	return w.Bytes()
}
```

</details>

<details><summary>DecodeShopResult — internal/proto/shop.go</summary>

[Source definition](../../internal/proto/shop.go#L26)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U32()`.

```go
func DecodeShopResult(p []byte) (m ShopResult, err error) {
	r := NewReader(p)
	m.Result, m.Bag, m.Slot, m.Type, m.TypeID, m.Count = r.U8(), r.U8(), r.U8(), r.U8(), r.U8(), r.Count()
	m.Money = r.U32()
	return m, r.Err()
}
```

```go
type ShopResult struct {
	Result, Bag, Slot, Type, TypeID uint8
	Count                           uint16
	Money                           uint32
}
```

</details>

<details><summary>handleShopSell — server/internal/world/warehouse.go</summary>

[Source definition](../../server/internal/world/warehouse.go#L257)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.Count()`.

```go
func (s *Session) handleShopSell(p []byte) {
	if len(p) < 5 || s.char == nil || s.autoAttack || s.auctionContact {
		return
	}
	// npc_shop sell (CUser::PacketShop 0x0703): not from the equipment (bag
	// 0), count 1..stack, else ignored; real type 27 pays nothing and a
	// partial sale of it keeps the stack.
	before := *s.char
	after := before
	ch := &after
	items := append([]db.Item(nil), s.items...)
	r := packet.NewReader(p)
	bag, slot, count := r.U8(), r.U8(), r.Count()
	if r.Err() != nil {
		return
	}
	if bag == 0 || !isValidItemPosition(bag, slot) {
		return
	}
	i := findItem(items, bag, slot)
	if i < 0 || count == 0 || count > items[i].Count {
		return
	}
	it := items[i]
	def := db.MustDefs().Item(it.Type, it.TypeID)
	if def == nil {
		return
	}
	if !s.atMerchant() {
		s.log.Printf("GX Server World refused sale away from a merchant npc=%d", s.usingNpc)
		return
	}
	cardValue, card := apCardValue(def)
	if def.Special == specialAPCard && !card {
		s.log.Printf("GX Server World refused AP card %d/%d with invalid ReqVg %d", it.Type, it.TypeID, def.ReqVg)
		return
	}
	credit := uint64(cardValue) * uint64(count)
	if credit > db.MaxPoints {
		return
	}
	whole := it.Count == count
	quest := realType(it.Type) == 27
	proceeds := uint64(max(def.Sell, 0)) * uint64(count)
	if !quest && (ch.Money >= db.MoneyCap || uint64(ch.Money)+proceeds > db.MoneyCap) {
		s.send(buildShopSellResult(1, bag, slot, it.Type, it.TypeID, it.Count, ch.Money), "0x0703 shop sell (gold limit)")
		return
	}
	remaining := uint16(0)
	if whole {

		items = append(items[:i], items[i+1:]...)
	} else if !quest {
		items[i].Count -= count

		remaining = items[i].Count
	} else {
		remaining = it.Count
	}
	if !quest {
		ch.Money = uint32(uint64(ch.Money) + proceeds)
	}
	change := []db.CharacterChange{{Before: before, After: after, ItemsBefore: s.items, ItemsAfter: items}}
	balance := uint32(0)
	if card {
		var err error
		balance, err = db.CommitGameplayCredit(change, db.PointCredit{UserUID: s.accountID, CharID: ch.ID, Amount: uint32(credit), Code: fmt.Sprintf("APCARD_%d", uint32(it.Type)*1000+uint32(it.TypeID))})
		if errors.Is(err, db.ErrPointLimit) {
			s.log.Printf("GX Server World refused AP card sale: balance limit")
			s.send(buildShopSellResult(1, bag, slot, it.Type, it.TypeID, it.Count, before.Money), "0x0703 shop sell (point limit)")
			return
		}
		if err != nil {
			s.logErr("AP card sale transaction", err)
			return
		}
	} else if err := db.CommitGameplay(change, nil); err != nil {
		s.logErr("shop sale transaction", err)
		return
	}
	*s.char = after
	s.items = items
	s.syncPlayer()
	s.log.Printf("GX Server World sold item %d/%d count=%d proceeds=%d points=%d", it.Type, it.TypeID, count, proceeds, credit)
	s.send(buildShopSellResult(0, bag, slot, it.Type, it.TypeID, remaining, ch.Money), "0x0703 shop sell")
	if card {
		s.points = balance
		s.send(buildCashPoints(balance), "0x2605 cash points (AP card)")
		s.send(buildAPCardCredit(uint32(credit)), "0x7F2E AP card credit")
	}
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:116</summary>

[Source branch](../../server/internal/world/dispatch.go#L116)

```go
case packet.ShopSell:
		s.handleShopSell(p)
```

</details>

<details><summary>Apply — internal/game/state.go:790</summary>

[Source branch](../../internal/game/state.go#L790)

```go
case proto.ShopBuy, proto.ShopSell:
		result, err := proto.DecodeShopResult(p)
		if err != nil {
			return fail(err)
		}
		s.LastShop = result
		if result.Result == 0 {
			s.Details.Money = min(result.Money, proto.MoneyCap)
			it := s.Inventory[[2]uint8{result.Bag, result.Slot}]
			it.Bag, it.Slot, it.Type, it.TypeID, it.Count = result.Bag, result.Slot, result.Type, result.TypeID, result.Count
			s.applyItem(it)
		}
```

</details>

<details><summary>confirmedSound — internal/app/audio.go:165</summary>

[Source branch](../../internal/app/audio.go#L165)

```go
case proto.ShopSell:
		if r := a.state.LastShop; r.Result == 0 {
			a.playUISound("ui_pay001.ogg")
		} else if r.Result == 1 {
			a.playUISound("ui_error001.ogg")
		}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:362</summary>

[Source branch](../../internal/app/world_packets.go#L362)

```go
if op == proto.ShopBuy || op == proto.ShopSell {
		a.shop.pending = false
		a.inventory.pending = false
		if op == proto.ShopBuy && a.state.LastShop.Result == 0 {
			r := a.state.LastShop
			key := [2]uint8{r.Bag, r.Slot}
			it := a.state.Inventory[key]
			if def := a.itemsItem(it.Type, it.TypeID); def != nil {
				it.Quality = def.Quality
				a.state.Inventory[key] = it
			}
		}
	}
```

</details>

## Opcode 0711

**`0x0711` — WarehouseItemList**

Sends the personal warehouse inventory to the client.

Declarations: [packet.WarehouseItemList](../../server/internal/packet/packet.go#L149), [proto.WarehouseItemList](../../internal/proto/opcodes.go#L132).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildWarehouseItemList (server/internal/world/warehouse.go)](../../server/internal/world/warehouse.go#L29)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L1043), [applyInventoryPacket (internal/game/state_inventory_packets.go)](../../internal/game/state_inventory_packets.go#L42)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildWarehouseItemList — server/internal/world/warehouse.go</summary>

[Source definition](../../server/internal/world/warehouse.go#L29)

**Field operations in source order** — `w.U32(0)` → `w.U8(uint8(len(items)))` → `w.U8(it.Slot)` → `w.U8(it.Type)` → `w.U8(it.TypeID)` → `w.U16(it.Quality)` → `w.Bytes(it.Gems[:])` → `w.Count(it.Count)` → `w.FixedString(it.CraftName, 21)`.

```go
func buildWarehouseItemList(items []db.Item) []byte {
	w := packet.New(packet.WarehouseItemList)
	w.U32(0) // warehouse gold is not used
	w.U8(uint8(len(items)))
	for i := range items {
		it := &items[i]
		w.U8(it.Slot)
		w.U8(it.Type)
		w.U8(it.TypeID)
		w.U16(it.Quality)
		w.Bytes(it.Gems[:])
		w.Count(it.Count)
		w.FixedString(it.CraftName, 21)
	}
	return w.MustFinish()
}
```

</details>

<details><summary>DecodeWarehouse — internal/proto/warehouse.go</summary>

[Source definition](../../internal/proto/warehouse.go#L24)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U16()` → `r.U8()` → `r.Count()` → `r.Fixed(21)`.

```go
func DecodeWarehouse(p []byte) (list WarehouseList, err error) {
	r := NewReader(p)
	list.Gold = r.U32()
	n := int(r.U8())
	if n > WarehouseSlots {
		return list, fmt.Errorf("warehouse: too many items %d", n)
	}
	if n > r.Remaining()/33 {
		return list, ErrShort
	}
	list.Items = make([]InventoryItem, n)
	seen := [WarehouseSlots]bool{}
	for i := range list.Items {
		m := &list.Items[i]
		m.Bag = WarehouseBag
		m.Slot, m.Type, m.TypeID = r.U8(), r.U8(), r.U8()
		m.Quality = r.U16()
		for j := range m.Gems {
			m.Gems[j] = r.U8()
		}
		m.Count, m.Craft = r.Count(), r.Fixed(21)
		if int(m.Slot) >= WarehouseSlots || seen[m.Slot] {
			return list, fmt.Errorf("warehouse: invalid/duplicate slot %d", m.Slot)
		}
		seen[m.Slot] = true
	}
	return list, r.Err()
}
```

```go
type WarehouseList struct {
	Gold  uint32
	Items []InventoryItem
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

<details><summary>applyInventoryPacket — internal/game/state_inventory_packets.go:42</summary>

[Source branch](../../internal/game/state_inventory_packets.go#L42)

```go
case proto.WarehouseItemList:
		list, err := proto.DecodeWarehouse(p)
		if err != nil {
			return ev.packetError(err)
		}
		stored := make(map[uint8]proto.InventoryItem, len(list.Items))
		for _, it := range list.Items {
			stored[it.Slot] = it
		}
		s.Warehouse, s.WarehouseGold, s.WarehouseReady = stored, list.Gold, true
```

</details>

## Opcode 0801

**`0x0801` — GemAdd**

Requests lapis insertion into an item and returns the result.

Declarations: [packet.GemAdd](../../server/internal/packet/packet.go#L223), [proto.GemAdd](../../internal/proto/opcodes.go#L209).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L92)

**S→C serializers:** [buildGemAddResult (server/internal/world/crafting.go)](../../server/internal/world/crafting.go#L191)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L645), [confirmedGemLink (internal/app/gem_link.go)](../../internal/app/gem_link.go#L73)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildGemAddResult — server/internal/world/crafting.go</summary>

[Source definition](../../server/internal/world/crafting.go#L191)

**Field operations in source order** — `w.Bytes([]byte{result, gBag, gSlot})` → `w.Count(gCount)` → `w.Bytes([]byte{iBag, iSlot, pos, gemID})` → `w.U32(0)` → `w.U32(money)`.

```go
func buildGemAddResult(result, gBag, gSlot uint8, gCount uint16, iBag, iSlot, pos, gemID uint8, money uint32) []byte {
	w := packet.New(packet.GemAdd)
	w.Bytes([]byte{result, gBag, gSlot})
	w.Count(gCount)
	w.Bytes([]byte{iBag, iSlot, pos, gemID})
	w.U32(0) // four unused bytes (client reader 0x0801: 12 bytes + money)
	w.U32(money)
	return w.MustFinish()
}
```

</details>

<details><summary>GemAddPacket — internal/proto/gem.go</summary>

[Source definition](../../internal/proto/gem.go#L27)

**Field operations in source order** — `w.Raw([]byte{gemBag, gemSlot, itemBag, itemSlot})`.

```go
func GemAddPacket(gemBag, gemSlot, itemBag, itemSlot uint8) []byte {
	w := NewWriter(GemAdd)
	w.Raw([]byte{gemBag, gemSlot, itemBag, itemSlot})
	return w.Bytes()
}
```

</details>

<details><summary>GemAddHammerPacket — internal/proto/gem.go</summary>

[Source definition](../../internal/proto/gem.go#L72)

**Field operations in source order** — `w.Raw([]byte{gemBag, gemSlot, itemBag, itemSlot, hammerBag, hammerSlot})`.

```go
func GemAddHammerPacket(gemBag, gemSlot, itemBag, itemSlot, hammerBag, hammerSlot uint8) []byte {
	w := NewWriter(GemAdd)
	w.Raw([]byte{gemBag, gemSlot, itemBag, itemSlot, hammerBag, hammerSlot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeGemAddResult — internal/proto/gem.go</summary>

[Source definition](../../internal/proto/gem.go#L13)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U32()` → `r.U32()`.

```go
func DecodeGemAddResult(p []byte) (GemAddResult, error) {
	r := NewReader(p)
	v := GemAddResult{Result: r.U8(), GemBag: r.U8(), GemSlot: r.U8(), GemCount: r.Count(), ItemBag: r.U8(), ItemSlot: r.U8(), Position: r.U8(), GemID: r.U8()}
	r.U32()
	v.Money = r.U32()
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.GemBag > 5 || v.GemSlot >= 24 || v.ItemBag > 5 || v.ItemSlot >= 24 || (v.Result == 1 && (v.Position >= 6 || v.GemID == 0)) {
		return v, fmt.Errorf("invalid gem add result")
	}
	return v, nil
}
```

```go
type GemAddResult struct {
	Result, GemBag, GemSlot            uint8
	GemCount                           uint16
	ItemBag, ItemSlot, Position, GemID uint8
	Money                              uint32
}
```

</details>

<details><summary>ItemMovePacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L70)

**Field operations in source order** — `w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})`.

```go
func ItemMovePacket(srcBag, srcSlot, dstBag, dstSlot uint8) []byte {
	w := NewWriter(ItemBagToBag)
	w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:92</summary>

[Source branch](../../server/internal/world/dispatch.go#L92)

```go
case packet.GemAdd:
		s.handleGemAdd(p)
```

</details>

<details><summary>Apply — internal/game/state.go:645</summary>

[Source branch](../../internal/game/state.go#L645)

```go
case proto.GemAdd:
		result, err := proto.DecodeGemAddResult(p)
		if err != nil {
			return fail(err)
		}
		gemKey, itemKey := [2]uint8{result.GemBag, result.GemSlot}, [2]uint8{result.ItemBag, result.ItemSlot}
		gem, gemOK := s.Inventory[gemKey]
		item, itemOK := s.Inventory[itemKey]
		if !gemOK || (result.Result == 1 && !itemOK) {
			return fail(fmt.Errorf("gem result references missing item"))
		}
		if result.Result == 1 {
			item.Gems[result.Position] = result.GemID
			s.Inventory[itemKey] = item
		}
		gem.Count = result.GemCount
		s.applyItem(gem)
		s.Details.Money = min(result.Money, proto.MoneyCap)
		s.LastGemAdd = result
		s.GemAddSerial++
```

</details>

<details><summary>confirmedGemLink — internal/app/gem_link.go:73</summary>

[Source branch](../../internal/app/gem_link.go#L73)

```go
case proto.GemAdd:
		result, err := proto.DecodeGemAddResult(p)
		if err != nil || v.gem != [2]uint8{result.GemBag, result.GemSlot} || v.item != [2]uint8{result.ItemBag, result.ItemSlot} {
			return
		}
		if v.refreshing {
			return
		}
		var slots [][2]uint8
		if v.withHammer {
			slots = append(slots, v.hammer)
		}
		v.noGold = result.Result != 1 && result.Money < v.cost && result.GemCount == v.gemCount
		v.success, v.refreshing = result.Result == 1, true
		v.refresh.start(slots)
		for key := range v.refresh.pending {
			if err := a.world.Send(proto.ItemMovePacket(key[0], key[1], key[0], key[1])); err != nil {
				a.backToLoginID(12090)
				return
			}
		}
		if len(v.refresh.pending) != 0 {
			a.shop.deadline = a.clock + 10
			return
		}
		a.finishGemLink(result.Result == 1)
```

</details>

## Opcode 0802

**`0x0802` — GemRemove**

Requests lapis extraction from an item and returns the result.

Declarations: [packet.GemRemove](../../server/internal/packet/packet.go#L224), [proto.GemRemove](../../internal/proto/opcodes.go#L210).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L94)

**S→C serializers:** [planGemRemove (server/internal/world/crafting.go)](../../server/internal/world/crafting.go#L356)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L596), [confirmedGemRemove (internal/app/gem_remove.go)](../../internal/app/gem_remove.go#L60)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>planGemRemove — server/internal/world/crafting.go</summary>

[Source definition](../../server/internal/world/crafting.go#L356)

**Field operations in source order** — `w.Bool(ok)` → `w.U8(iBag)` → `w.U8(iSlot)` → `w.Bytes(removed[:])` → `w.Bytes(ids[:])` → `w.Bytes(bags[:])` → `w.Bytes(slots[:])` → `w.U32(ch.Money)`.

```go
func (s *Session) planGemRemove(p []byte) {
	if !s.atForge() {
		return
	}
	if len(p) < 4 || s.char == nil {
		return
	}
	ch := s.char
	iBag, iSlot := p[2], p[3]
	if !isValidItemPosition(iBag, iSlot) {
		return
	}
	ii := findItem(s.items, iBag, iSlot)
	if ii < 0 {
		return
	}
	item := s.items[ii]
	var removed, ids, bags, slots [maxGemSlots]uint8
	result := func(ok bool) {
		w := packet.New(packet.GemRemove)
		w.Bool(ok)
		w.U8(iBag)
		w.U8(iSlot)
		w.Bytes(removed[:])
		w.Bytes(ids[:])
		w.Bytes(bags[:])
		w.Bytes(slots[:])
		w.U32(ch.Money)
		s.send(w.MustFinish(), "0x0802 gem remove result")
	}
	defs := db.MustDefs()
	positions := []int{}
	toolUID := int64(0)
	rate := -1
	var cost uint32
	if len(p) == 8 {
		hi := findItem(s.items, p[4], p[5])
		pos := int(p[6])
		if hi < 0 || p[4] == 0 || !isValidItemPosition(p[4], p[5]) || pos >= maxGemSlots || p[7] != 0 || s.items[hi].UID == item.UID {
			result(false)
			return
		}
		tool := s.items[hi]
		hd := defs.Item(tool.Type, tool.TypeID)
		if tool.Count == 0 || !validForgeHammer(hd, specialGemExtract) || item.Gems[pos] == 0 {
			result(false)
			return
		}
		rate = extractionChance(hd)
		toolUID = tool.UID
		positions = append(positions, pos)
	} else {
		result(false)
		return
	}
	for _, pos := range positions {
		d := defs.Item(gemItemType, item.Gems[pos])
		if d == nil {
			result(false)
			return
		}
		cost += gemCost(ch, d)
	}
	mixRate, _ := s.houseMix()
	cost = houseRound(float64(cost) * mixRate)
	if len(positions) == 0 || proto.CosmeticSlot(item.Type) != 0 || item.Count != 1 || realType(item.Type) == 24 || ch.Money < cost || len(freeInventorySlots(s.items)) < len(positions) {
		result(false)
		return
	}
	before := s.maxPools()
	ch.Money -= cost
	if toolUID != 0 {
		hi := findItemByUID(s.items, toolUID)
		s.adjustCount(toolUID, s.items[hi].Count-1)
	}
	extracted := false
	for _, pos := range positions {
		id := item.Gems[pos]
		chance := rate
		if chance < 0 {
			chance = gemChance(ch, s.faction, defs.Item(gemItemType, id), nil)
		}
		i := findItemByUID(s.items, item.UID)
		if rand.IntN(100) < chance {
			free := freeInventorySlots(s.items)
			g := db.Item{Bag: free[0][0], Slot: free[0][1], Type: gemItemType, TypeID: id, Count: 1}
			if err := s.addInventoryItem(&g); err != nil {
				s.log.Printf("gem extraction insert: %v", err)
				continue
			}
			s.items = append(s.items, g)
			s.send(buildAddItem(&g), "0x0205 extracted lapis")
			removed[pos], ids[pos], bags[pos], slots[pos] = 1, id, g.Bag, g.Slot
			extracted = true
		}
		// A failed roll destroys only this lapis; other sockets stay untouched.
		s.items[i].Gems[pos] = 0
	}
	i := findItemByUID(s.items, item.UID)
	s.saveInventoryItem(&s.items[i])
	s.persist()
	result(extracted)
	if iBag == 0 {
		s.sendChangedPools(before, "gem extraction")
	}
	if s.player != nil {
		s.player.UpdateItems(s.items)
	}
}
```

</details>

<details><summary>GemRemoveHammerPacket — internal/proto/gem.go</summary>

[Source definition](../../internal/proto/gem.go#L80)

**Field operations in source order** — `w.Raw([]byte{item[0], item[1], hammer[0], hammer[1], socket, 0})`.

```go
func GemRemoveHammerPacket(item, hammer [2]uint8, socket uint8) []byte {
	w := NewWriter(GemRemove)
	w.Raw([]byte{item[0], item[1], hammer[0], hammer[1], socket, 0})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeGemRemoveResult — internal/proto/gem.go</summary>

[Source definition](../../internal/proto/gem.go#L41)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U32()`.

```go
func DecodeGemRemoveResult(p []byte) (GemRemoveResult, error) {
	r := NewReader(p)
	v := GemRemoveResult{Result: r.U8(), ItemBag: r.U8(), ItemSlot: r.U8()}
	for i := range v.Removed {
		v.Removed[i] = r.U8()
	}
	for i := range v.IDs {
		v.IDs[i] = r.U8()
	}
	for i := range v.Bags {
		v.Bags[i] = r.U8()
	}
	for i := range v.Slots {
		v.Slots[i] = r.U8()
	}
	v.Money = r.U32()
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.ItemBag > 5 || v.ItemSlot >= 24 {
		return v, fmt.Errorf("invalid gem remove result")
	}
	for i, removed := range v.Removed {
		if removed > 1 || (removed != 0 && (v.Result == 0 || v.IDs[i] == 0 || v.Bags[i] < 1 || v.Bags[i] > 5 || v.Slots[i] >= 24)) {
			return v, fmt.Errorf("invalid extracted gem")
		}
	}
	return v, nil
}
```

```go
type GemRemoveResult struct {
	Result, ItemBag, ItemSlot uint8
	Removed, IDs, Bags, Slots [6]uint8
	Money                     uint32
}
```

</details>

<details><summary>ItemMovePacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L70)

**Field operations in source order** — `w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})`.

```go
func ItemMovePacket(srcBag, srcSlot, dstBag, dstSlot uint8) []byte {
	w := NewWriter(ItemBagToBag)
	w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:94</summary>

[Source branch](../../server/internal/world/dispatch.go#L94)

```go
case packet.GemRemove:
		s.handleGemRemove(p)
```

</details>

<details><summary>Apply — internal/game/state.go:596</summary>

[Source branch](../../internal/game/state.go#L596)

```go
case proto.GemRemove:
		result, err := proto.DecodeGemRemoveResult(p)
		if err != nil {
			return fail(err)
		}
		key := [2]uint8{result.ItemBag, result.ItemSlot}
		item, ok := s.Inventory[key]
		if result.Result == 1 && !ok {
			return fail(fmt.Errorf("gem removal references missing item"))
		}
		if ok && result.Result == 1 {
			for i, removed := range result.Removed {
				if removed != 0 {
					item.Gems[i] = 0
				}
			}
			s.Inventory[key] = item
		}
		s.Details.Money = min(result.Money, proto.MoneyCap)
		s.LastGemRemove = result
		s.GemRemoveSerial++
```

</details>

<details><summary>confirmedGemRemove — internal/app/gem_remove.go:60</summary>

[Source branch](../../internal/app/gem_remove.go#L60)

```go
case proto.GemRemove:
		result, err := proto.DecodeGemRemoveResult(p)
		if err != nil || v.refreshing || v.item != [2]uint8{result.ItemBag, result.ItemSlot} {
			return
		}
		// A failure can mean rejection or loss of the selected lapis.
		// Query the source slot even on success to resolve partial extraction.
		v.noGold = result.Result != 1 && result.Money < v.cost
		v.success, v.refreshing = result.Result == 1, true
		keys := [][2]uint8{v.item}
		if v.withHammer {
			keys = append(keys, v.hammer)
		}
		v.refresh.start(keys)
		a.shop.deadline = a.clock + 10
		for _, key := range keys {
			if err := a.world.Send(proto.ItemMovePacket(key[0], key[1], key[0], key[1])); err != nil {
				a.backToLoginID(12092)
				return
			}
		}
```

</details>

## Opcode 0803

**`0x0803` — CloakAdd**

Requests adding a cloak to a chest armor item and returns the result.

Declarations: [packet.CloakAdd](../../server/internal/packet/packet.go#L225), [proto.CloakAdd](../../internal/proto/opcodes.go#L211).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L96)

**S→C serializers:** [buildEmblemAddResult (server/internal/world/emblem.go)](../../server/internal/world/emblem.go#L15)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L617), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L126), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L389)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildEmblemAddResult — server/internal/world/emblem.go</summary>

[Source definition](../../server/internal/world/emblem.go#L15)

**Field operations in source order** — `w.Bytes([]byte{result, bag, slot})` → `w.Bytes(data[:])` → `w.U32(gold)`.

```go
func buildEmblemAddResult(result, bag, slot uint8, data [6]uint8, gold uint32) []byte {
	w := packet.New(packet.CloakAdd)
	w.Bytes([]byte{result, bag, slot})
	w.Bytes(data[:])
	w.U32(gold)
	return w.MustFinish()
}
```

</details>

<details><summary>EmblemApplyPacket — internal/proto/emblem.go</summary>

[Source definition](../../internal/proto/emblem.go#L46)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.Raw(pattern[:])`.

```go
func EmblemApplyPacket(bag, slot uint8, pattern [6]uint8) []byte {
	w := NewWriter(CloakAdd)
	w.Raw([]byte{bag, slot})
	w.Raw(pattern[:])
	return w.Bytes()
}
```

</details>

<details><summary>DecodeEmblemResult — internal/proto/emblem.go</summary>

[Source definition](../../internal/proto/emblem.go#L14)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U32()`.

```go
func DecodeEmblemResult(p []byte) (EmblemResult, error) {
	r := NewReader(p)
	v := EmblemResult{Result: r.U8(), Bag: r.U8(), Slot: r.U8()}
	for i := range v.Pattern {
		v.Pattern[i] = r.U8()
	}
	v.Money = r.U32()
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.Bag > 5 || v.Slot >= 24 {
		return v, fmt.Errorf("invalid emblem result")
	}
	return v, nil
}
```

```go
type EmblemResult struct {
	Result, Bag, Slot uint8
	Pattern           [6]uint8
	Money             uint32
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:96</summary>

[Source branch](../../server/internal/world/dispatch.go#L96)

```go
case packet.CloakAdd:
		s.handleCloakAdd(p)
```

</details>

<details><summary>Apply — internal/game/state.go:617</summary>

[Source branch](../../internal/game/state.go#L617)

```go
case proto.CloakAdd:
		result, err := proto.DecodeEmblemResult(p)
		if err != nil {
			return fail(err)
		}
		key := [2]uint8{result.Bag, result.Slot}
		item, ok := s.Inventory[key]
		if result.Result == 1 && !ok {
			return fail(fmt.Errorf("emblem references missing item"))
		}
		if ok && result.Result == 1 {
			item.Gems = result.Pattern
			s.Inventory[key] = item
		}
		s.Details.Money = min(result.Money, proto.MoneyCap)
		s.LastEmblem = result
		s.EmblemSerial++
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:126</summary>

[Source branch](../../internal/app/world_packets.go#L126)

```go
if proto.Op(p) == proto.ItemBagToBag || proto.Op(p) == proto.ChangeAppearance || proto.Op(p) == proto.EnchantAdd || proto.Op(p) == proto.CloakAdd || proto.Op(p) == proto.CloakRemove {
		if slot, ok := a.selfSlot(); ok {
			previousAppearance = a.appearance(&slot)
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:389</summary>

[Source branch](../../internal/app/world_packets.go#L389)

```go
if (op == proto.ChangeAppearance || op == proto.EnchantAdd || op == proto.CloakAdd || op == proto.CloakRemove) && a.wv != nil {
		if slot, ok := a.selfSlot(); ok && a.appearance(&slot) != previousAppearance {
			a.refreshSelf(a.wv)
		}
	}
```

</details>

## Opcode 0804

**`0x0804` — CloakRemove**

Requests removing a cloak from chest armor and returns the result.

Declarations: [packet.CloakRemove](../../server/internal/packet/packet.go#L226), [proto.CloakRemove](../../internal/proto/opcodes.go#L212).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L98)

**S→C serializers:** [planCloakRemove (server/internal/world/emblem.go)](../../server/internal/world/emblem.go#L64)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L634), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L126), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L389)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>planCloakRemove — server/internal/world/emblem.go</summary>

[Source definition](../../server/internal/world/emblem.go#L64)

**Field operations in source order** — `w.Bytes([]byte{bag, slot})`.

```go
func (s *Session) planCloakRemove(p []byte) {
	if len(p) < 4 || s.char == nil {
		return
	}
	bag, slot := p[2], p[3]
	i := s.emblemTarget(bag, slot)
	if i < 0 {
		return
	}
	s.items[i].Gems = [6]uint8{}
	s.saveInventoryItem(&s.items[i])
	w := packet.New(packet.CloakRemove)
	w.Bytes([]byte{bag, slot})
	s.send(w.MustFinish(), "0x0804 cloak emblem removed")
	if bag == 0 && slot == 7 {
		s.equipmentChanged([]uint8{7})
	}
}
```

</details>

<details><summary>EmblemRemovePacket — internal/proto/emblem.go</summary>

[Source definition](../../internal/proto/emblem.go#L54)

**Field operations in source order** — `w.Raw([]byte{bag, slot})`.

```go
func EmblemRemovePacket(bag, slot uint8) []byte {
	w := NewWriter(CloakRemove)
	w.Raw([]byte{bag, slot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeEmblemRemoved — internal/proto/emblem.go</summary>

[Source definition](../../internal/proto/emblem.go#L33)

**Field operations in source order** — `r.U8()` → `r.U8()`.

```go
func DecodeEmblemRemoved(p []byte) (EmblemRemoved, error) {
	r := NewReader(p)
	v := EmblemRemoved{Bag: r.U8(), Slot: r.U8()}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Bag > 5 || v.Slot >= 24 {
		return v, fmt.Errorf("invalid emblem removal")
	}
	return v, nil
}
```

```go
type EmblemRemoved struct{ Bag, Slot uint8 }
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:98</summary>

[Source branch](../../server/internal/world/dispatch.go#L98)

```go
case packet.CloakRemove:
		s.handleCloakRemove(p)
```

</details>

<details><summary>Apply — internal/game/state.go:634</summary>

[Source branch](../../internal/game/state.go#L634)

```go
case proto.CloakRemove:
		result, err := proto.DecodeEmblemRemoved(p)
		if err != nil {
			return fail(err)
		}
		key := [2]uint8{result.Bag, result.Slot}
		if item, ok := s.Inventory[key]; ok {
			item.Gems = [6]uint8{}
			s.Inventory[key] = item
		}
		s.EmblemRemoveSerial++
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:126</summary>

[Source branch](../../internal/app/world_packets.go#L126)

```go
if proto.Op(p) == proto.ItemBagToBag || proto.Op(p) == proto.ChangeAppearance || proto.Op(p) == proto.EnchantAdd || proto.Op(p) == proto.CloakAdd || proto.Op(p) == proto.CloakRemove {
		if slot, ok := a.selfSlot(); ok {
			previousAppearance = a.appearance(&slot)
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:389</summary>

[Source branch](../../internal/app/world_packets.go#L389)

```go
if (op == proto.ChangeAppearance || op == proto.EnchantAdd || op == proto.CloakAdd || op == proto.CloakRemove) && a.wv != nil {
		if slot, ok := a.selfSlot(); ok && a.appearance(&slot) != previousAppearance {
			a.refreshSelf(a.wv)
		}
	}
```

</details>

## Opcode 0805

**`0x0805` — EnchantAdd**

Requests enchantment and returns the outcome of the server's enchant operation.

Declarations: [packet.EnchantAdd](../../server/internal/packet/packet.go#L221), [proto.EnchantAdd](../../internal/proto/opcodes.go#L207).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L90)

**S→C serializers:** [buildEnchantResult (server/internal/world/crafting.go)](../../server/internal/world/crafting.go#L45)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L569), [confirmedEnchant (internal/app/enchant.go)](../../internal/app/enchant.go#L56), [applyWorldPacket (internal/app/world_packets.go)](../../internal/app/world_packets.go#L126), [applyInventoryFeedback (internal/app/world_packets.go)](../../internal/app/world_packets.go#L389)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildEnchantResult — server/internal/world/crafting.go</summary>

[Source definition](../../server/internal/world/crafting.go#L45)

**Field operations in source order** — `w.Bytes([]byte{result, lBag, lSlot})` → `w.Count(lCount)` → `w.Bytes([]byte{mBag, mSlot})` → `w.Count(mCount)` → `w.Bytes([]byte{iBag, iSlot})` → `w.U32(money)` → `w.FixedString(craft, 21)`.

```go
func buildEnchantResult(result, lBag, lSlot uint8, lCount uint16, mBag, mSlot uint8, mCount uint16, iBag, iSlot uint8, money uint32, craft string) []byte {
	w := packet.New(packet.EnchantAdd)
	w.Bytes([]byte{result, lBag, lSlot})
	w.Count(lCount)
	w.Bytes([]byte{mBag, mSlot})
	w.Count(mCount)
	w.Bytes([]byte{iBag, iSlot})
	w.U32(money)
	w.FixedString(craft, 21)
	return w.MustFinish()
}
```

</details>

<details><summary>EnchantPacket — internal/proto/enchant.go</summary>

[Source definition](../../internal/proto/enchant.go#L32)

**Field operations in source order** — `w.Raw([]byte{lapisiaBag, lapisiaSlot, materialBag, materialSlot})` → `w.Count(materialCount)` → `w.Raw([]byte{itemBag, itemSlot})`.

```go
func EnchantPacket(lapisiaBag, lapisiaSlot, materialBag, materialSlot uint8, materialCount uint16, itemBag, itemSlot uint8) []byte {
	w := NewWriter(EnchantAdd)
	w.Raw([]byte{lapisiaBag, lapisiaSlot, materialBag, materialSlot})
	w.Count(materialCount)
	w.Raw([]byte{itemBag, itemSlot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeEnchantResult — internal/proto/enchant.go</summary>

[Source definition](../../internal/proto/enchant.go#L15)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `r.U8()` → `r.Count()` → `r.U8()` → `r.U8()` → `r.U32()` → `r.Fixed(21)`.

```go
func DecodeEnchantResult(p []byte) (EnchantResult, error) {
	r := NewReader(p)
	v := EnchantResult{Result: r.U8(), LapisiaBag: r.U8(), LapisiaSlot: r.U8(), LapisiaCount: r.Count(),
		MaterialBag: r.U8(), MaterialSlot: r.U8(), MaterialCount: r.Count(), ItemBag: r.U8(), ItemSlot: r.U8(), Money: r.U32(), Craft: r.Fixed(21)}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.LapisiaBag > 5 || v.MaterialBag > 5 || v.ItemBag > 5 || v.LapisiaSlot >= 24 || v.MaterialSlot >= 24 || v.ItemSlot >= 24 {
		return v, fmt.Errorf("invalid enchant result")
	}
	l, m, i := [2]uint8{v.LapisiaBag, v.LapisiaSlot}, [2]uint8{v.MaterialBag, v.MaterialSlot}, [2]uint8{v.ItemBag, v.ItemSlot}
	if l == m || l == i || m == i {
		return v, fmt.Errorf("overlapping enchant positions")
	}
	return v, nil
}
```

```go
type EnchantResult struct {
	Result, LapisiaBag, LapisiaSlot uint8
	LapisiaCount                    uint16
	MaterialBag, MaterialSlot       uint8
	MaterialCount                   uint16
	ItemBag, ItemSlot               uint8
	Money                           uint32
	Craft                           string
}
```

</details>

<details><summary>ItemMovePacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L70)

**Field operations in source order** — `w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})`.

```go
func ItemMovePacket(srcBag, srcSlot, dstBag, dstSlot uint8) []byte {
	w := NewWriter(ItemBagToBag)
	w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:90</summary>

[Source branch](../../server/internal/world/dispatch.go#L90)

```go
case packet.EnchantAdd:
		s.handleEnchantAdd(p)
```

</details>

<details><summary>Apply — internal/game/state.go:569</summary>

[Source branch](../../internal/game/state.go#L569)

```go
case proto.EnchantAdd:
		result, err := proto.DecodeEnchantResult(p)
		if err != nil {
			return fail(err)
		}
		lapKey := [2]uint8{result.LapisiaBag, result.LapisiaSlot}
		matKey := [2]uint8{result.MaterialBag, result.MaterialSlot}
		itemKey := [2]uint8{result.ItemBag, result.ItemSlot}
		lap, lapOK := s.Inventory[lapKey]
		mat, matOK := s.Inventory[matKey]
		item, itemOK := s.Inventory[itemKey]
		if !lapOK || !matOK || !itemOK {
			return fail(fmt.Errorf("enchant response references missing item"))
		}
		lap.Count, mat.Count, item.Craft = result.LapisiaCount, result.MaterialCount, result.Craft
		s.applyItem(lap)
		s.applyItem(mat)
		s.Inventory[itemKey] = item
		s.Details.Money = min(result.Money, proto.MoneyCap)
		s.LastEnchant = result
		s.EnchantSerial++
```

</details>

<details><summary>confirmedEnchant — internal/app/enchant.go:56</summary>

[Source branch](../../internal/app/enchant.go#L56)

```go
case proto.EnchantAdd:
		r, err := proto.DecodeEnchantResult(p)
		if err != nil || v.refreshing || v.lap != [2]uint8{r.LapisiaBag, r.LapisiaSlot} || v.material != [2]uint8{r.MaterialBag, r.MaterialSlot} || v.item != [2]uint8{r.ItemBag, r.ItemSlot} {
			return
		}
		v.noGold = r.Result != 1 && r.Money < v.cost && r.LapisiaCount == v.lapCount && r.MaterialCount == v.materialCount
		v.success, v.refreshing = r.Result == 1, true
		v.refresh.start([][2]uint8{v.item})
		a.shop.deadline = a.clock + 10
		if err := a.world.Send(proto.ItemMovePacket(v.item[0], v.item[1], v.item[0], v.item[1])); err != nil {
			a.backToLoginID(12058)
		}
```

</details>

<details><summary>applyWorldPacket — internal/app/world_packets.go:126</summary>

[Source branch](../../internal/app/world_packets.go#L126)

```go
if proto.Op(p) == proto.ItemBagToBag || proto.Op(p) == proto.ChangeAppearance || proto.Op(p) == proto.EnchantAdd || proto.Op(p) == proto.CloakAdd || proto.Op(p) == proto.CloakRemove {
		if slot, ok := a.selfSlot(); ok {
			previousAppearance = a.appearance(&slot)
		}
	}
```

</details>

<details><summary>applyInventoryFeedback — internal/app/world_packets.go:389</summary>

[Source branch](../../internal/app/world_packets.go#L389)

```go
if (op == proto.ChangeAppearance || op == proto.EnchantAdd || op == proto.CloakAdd || op == proto.CloakRemove) && a.wv != nil {
		if slot, ok := a.selfSlot(); ok && a.appearance(&slot) != previousAppearance {
			a.refreshSelf(a.wv)
		}
	}
```

</details>

## Opcode 0806

**`0x0806` — ItemCompose**

Requests item composition or recreation and reports the result.

Declarations: [packet.ItemCompose](../../server/internal/packet/packet.go#L222), [proto.ItemCompose](../../internal/proto/opcodes.go#L208).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L100)

**S→C serializers:** [buildComposeResult (server/internal/world/crafting.go)](../../server/internal/world/crafting.go#L492)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L553), [confirmedCompose (internal/app/compose.go)](../../internal/app/compose.go#L38)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildComposeResult — server/internal/world/crafting.go</summary>

[Source definition](../../server/internal/world/crafting.go#L492)

**Field operations in source order** — `w.Bytes([]byte{result, bag, slot})` → `w.FixedString(craft, 21)`.

```go
func buildComposeResult(result, bag, slot uint8, craft string) []byte {
	w := packet.New(packet.ItemCompose)
	w.Bytes([]byte{result, bag, slot})
	w.FixedString(craft, 21)
	return w.MustFinish()
}
```

</details>

<details><summary>ComposePacket — internal/proto/compose.go</summary>

[Source definition](../../internal/proto/compose.go#L21)

**Field operations in source order** — `w.Raw([]byte{runeBag, runeSlot, itemBag, itemSlot})`.

```go
func ComposePacket(runeBag, runeSlot, itemBag, itemSlot uint8) []byte {
	w := NewWriter(ItemCompose)
	w.Raw([]byte{runeBag, runeSlot, itemBag, itemSlot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeComposeResult — internal/proto/compose.go</summary>

[Source definition](../../internal/proto/compose.go#L10)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodeComposeResult(p []byte) (ComposeResult, error) {
	r := NewReader(p)
	v := ComposeResult{Result: r.U8(), Bag: r.U8(), Slot: r.U8(), Craft: r.Fixed(21)}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > 1 || v.Bag > 5 || v.Slot >= 24 {
		return v, fmt.Errorf("invalid recreation result")
	}
	return v, nil
}
```

```go
type ComposeResult struct {
	Result, Bag, Slot uint8
	Craft             string
}
```

</details>

<details><summary>ItemMovePacket — internal/proto/inventory.go</summary>

[Source definition](../../internal/proto/inventory.go#L70)

**Field operations in source order** — `w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})`.

```go
func ItemMovePacket(srcBag, srcSlot, dstBag, dstSlot uint8) []byte {
	w := NewWriter(ItemBagToBag)
	w.Raw([]byte{srcBag, srcSlot, dstBag, dstSlot})
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:100</summary>

[Source branch](../../server/internal/world/dispatch.go#L100)

```go
case packet.ItemCompose:
		s.handleItemCompose(p)
```

</details>

<details><summary>Apply — internal/game/state.go:553</summary>

[Source branch](../../internal/game/state.go#L553)

```go
case proto.ItemCompose:
		result, err := proto.DecodeComposeResult(p)
		if err != nil {
			return fail(err)
		}
		key := [2]uint8{result.Bag, result.Slot}
		item, ok := s.Inventory[key]
		if result.Result == 0 && !ok {
			return fail(fmt.Errorf("recreation references missing equipment"))
		}
		if result.Result == 0 {
			item.Craft = result.Craft
			s.Inventory[key] = item
		}
		s.LastCompose = result
		s.ComposeSerial++
```

</details>

<details><summary>confirmedCompose — internal/app/compose.go:38</summary>

[Source branch](../../internal/app/compose.go#L38)

```go
case proto.ItemCompose:
		r, err := proto.DecodeComposeResult(p)
		if err != nil || v.refreshing || v.item != [2]uint8{r.Bag, r.Slot} {
			return
		}
		v.success, v.refreshing = r.Result == 0, true
		v.refresh.start([][2]uint8{v.rune})
		a.shop.deadline = a.clock + 10
		// The rune consumption packet follows 0x0806. Its ordered self-move
		// confirms the final slot on success as well as on refusal.
		if err := a.world.Send(proto.ItemMovePacket(v.rune[0], v.rune[1], v.rune[0], v.rune[1])); err != nil {
			a.backToLoginID(12036)
		}
```

</details>

## Opcode 0809

**`0x0809` — GemAddPossibility**

Legacy declaration for a lapis insertion possibility packet. GX exposes its forge quote through [0x7F03](protocol-extensions.md#opcode-7f03).

Declarations: [packet.GemAddPossibility](../../server/internal/packet/packet.go#L227), [proto.GemAddPossibility](../../internal/proto/opcodes.go#L213).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.

## Opcode 080a

**`0x080A` — GemRemovePossibility**

Legacy declaration for a lapis removal possibility packet. GX exposes its forge quote through [0x7F03](protocol-extensions.md#opcode-7f03).

Declarations: [packet.GemRemovePossibility](../../server/internal/packet/packet.go#L228), [proto.GemRemovePossibility](../../internal/proto/opcodes.go#L214).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** no direct mapping found; inspect source before assuming support or direction.

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

The source inventory contains a declaration without a mapped payload codec or endpoint for this opcode.

## Opcode 0811

**`0x0811` — ItemTransfer**

Transfer Cube: the request names the cube, source, target and catalyst slots. World checks them and either refuses, or consumes the catalyst and cube and rolls the transfer of the source item's craft data to the target.

Declarations: [proto.ItemTransfer](../../internal/proto/transfer.go#L7).

Source notes: ItemTransfer (0x0811) is the Episode 6 Transfer Cube. The request names the cube, source, target and catalyst positions; a catalyst slot of 255 is none.

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L102)

**S→C serializers:** [handleItemTransfer (server/internal/world/transfer.go)](../../server/internal/world/transfer.go#L22), [planItemTransfer (server/internal/world/transfer.go)](../../server/internal/world/transfer.go#L31)

**Client receive paths:** [Apply (internal/game/state.go)](../../internal/game/state.go#L537)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleItemTransfer — server/internal/world/transfer.go</summary>

[Source definition](../../server/internal/world/transfer.go#L22)

**Field operations in source order** — `w.U8(proto.TransferRefused)`.

```go
func (s *Session) handleItemTransfer(p []byte) {
	done := false
	if !s.inventoryOperation(func() { done = s.planItemTransfer(p) }) || !done {
		w := packet.New(packet.Opcode(proto.ItemTransfer))
		w.U8(proto.TransferRefused)
		s.send(w.MustFinish(), "0x0811 transfer refused")
	}
}
```

</details>

<details><summary>planItemTransfer — server/internal/world/transfer.go</summary>

[Source definition](../../server/internal/world/transfer.go#L31)

**Field operations in source order** — `w.U8(proto.TransferFailed)` → `w.U8(proto.TransferSucceeded)` → `w.Bytes([]byte{changed.Bag, changed.Slot})` → `w.Bytes(changed.Gems[:])` → `w.FixedString(changed.CraftName, 21)`.

```go
func (s *Session) planItemTransfer(p []byte) bool {
	if len(p) < 10 || s.char == nil || s.dead || s.char.CurrentHP == 0 {
		return false
	}
	var found []db.Item
	defs := db.MustDefs()
	used := map[int64]bool{}
	held := func(at int) (db.Item, *db.ItemDef) {
		bag, slot := p[at], p[at+1]
		if !isValidItemPosition(bag, slot) {
			return db.Item{}, nil
		}
		i := findItem(s.items, bag, slot)
		if i < 0 || s.items[i].Count == 0 || used[s.items[i].UID] {
			return db.Item{}, nil
		}
		used[s.items[i].UID] = true
		return s.items[i], defs.Item(s.items[i].Type, s.items[i].TypeID)
	}
	cube, cubeDef := held(2)
	source, sourceDef := held(4)
	target, targetDef := held(6)
	if cubeDef == nil || cube.Bag == 0 || cubeDef.Special != transfer.CubeEffect || sourceDef == nil || targetDef == nil ||
		source.Count != 1 || target.Count != 1 {
		return false
	}
	found = append(found, cube)
	bonus := 0
	if p[9] != proto.NoCatalyst {
		catalyst, def := held(8)
		if def == nil || catalyst.Bag == 0 || def.Special != transfer.CatalystEffect {
			return false
		}
		bonus, found = int(def.ReqVg), append(found, catalyst)
	}
	if transfer.Check(transferGear(source, sourceDef), transferGear(target, targetDef)) != transfer.Allowed {
		return false
	}
	before := s.maxPools()
	for _, spent := range found {
		it, err := s.consumeOne(findItemByUID(s.items, spent.UID))
		if err != nil {
			s.operation.err = err
			return false
		}
		s.send(buildUseItemResult(s.char.ID, &it), "0x050A transfer material")
	}
	chance := transfer.Chance(bonus)
	w := packet.New(packet.Opcode(proto.ItemTransfer))
	success := transferRoll() < chance
	s.log.Printf("GX Server World item transfer source=%d/%d target=%d/%d chance=%d success=%t",
		source.Type, source.TypeID, target.Type, target.TypeID, chance, success)
	if !success {
		w.U8(proto.TransferFailed)
		s.send(w.MustFinish(), "0x0811 transfer failed")
		return true
	}
	w.U8(proto.TransferSucceeded)
	target.Gems, target.CraftName = source.Gems, source.CraftName
	source.Gems, source.CraftName = [6]uint8{}, ""
	var worn []uint8
	for _, changed := range []db.Item{source, target} {
		i := findItemByUID(s.items, changed.UID)
		s.items[i] = changed
		if err := s.saveInventoryItem(&s.items[i]); err != nil {
			s.operation.err = err
			return false
		}
		w.Bytes([]byte{changed.Bag, changed.Slot})
		w.Bytes(changed.Gems[:])
		w.FixedString(changed.CraftName, 21)
		if changed.Bag == 0 {
			worn = append(worn, changed.Slot)
		}
	}
	s.persist()
	s.send(w.MustFinish(), "0x0811 transfer result")
	if len(worn) > 0 {
		s.equipmentChanged(worn)
		s.sendChangedPools(before, "item transfer")
	}
	return true
}
```

</details>

<details><summary>TransferPacket — internal/proto/transfer.go</summary>

[Source definition](../../internal/proto/transfer.go#L28)

**Field operations in source order** — `w.Raw(key[:])`.

```go
func TransferPacket(cube, source, target, catalyst [2]uint8) []byte {
	w := NewWriter(ItemTransfer)
	for _, key := range [][2]uint8{cube, source, target, catalyst} {
		w.Raw(key[:])
	}
	return w.Bytes()
}
```

</details>

<details><summary>DecodeTransferResult — internal/proto/transfer.go</summary>

[Source definition](../../internal/proto/transfer.go#L36)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.Fixed(21)`.

```go
func DecodeTransferResult(p []byte) (TransferResult, error) {
	r := NewReader(p)
	v := TransferResult{Result: r.U8()}
	if v.Result == TransferSucceeded {
		for i := range v.Items {
			item := &v.Items[i]
			item.Bag, item.Slot = r.U8(), r.U8()
			for g := range item.Gems {
				item.Gems[g] = r.U8()
			}
			item.Craft = r.Fixed(21)
			if item.Bag > 5 || item.Slot >= 24 {
				return v, fmt.Errorf("invalid transfer position")
			}
		}
	}
	if err := r.Err(); err != nil {
		return v, err
	}
	if v.Result > TransferRefused {
		return v, fmt.Errorf("invalid transfer result")
	}
	return v, nil
}
```

```go
type TransferResult struct {
	Result uint8
	Items  [2]TransferredItem // source and target, on success
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:102</summary>

[Source branch](../../server/internal/world/dispatch.go#L102)

```go
case packet.Opcode(proto.ItemTransfer):
		s.handleItemTransfer(p)
```

</details>

<details><summary>Apply — internal/game/state.go:537</summary>

[Source branch](../../internal/game/state.go#L537)

```go
case proto.ItemTransfer:
		result, err := proto.DecodeTransferResult(p)
		if err != nil {
			return fail(err)
		}
		if result.Result == proto.TransferSucceeded {
			for _, changed := range result.Items {
				key := [2]uint8{changed.Bag, changed.Slot}
				item, ok := s.Inventory[key]
				if !ok {
					return fail(fmt.Errorf("transfer references missing equipment"))
				}
				item.Gems, item.Craft = changed.Gems, changed.Craft
				s.Inventory[key] = item
			}
		}
```

</details>

## Opcode 0830

**`0x0830` — ChaosList**

World opens a Chaotic Square for a carried square item and lists the items it can synthesize.

Declarations: [proto.ChaosList](../../internal/proto/chaos.go#L8).

Source notes: Chaotic Square: 0x0830 opens a square, 0x0831 reads one recipe and 0x0832 synthesizes it (Shaiya Core's messages).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L104)

**S→C serializers:** [handleChaosList (server/internal/world/chaos.go)](../../server/internal/world/chaos.go#L55)

**Client receive paths:** [confirmedChaos (internal/app/chaos.go)](../../internal/app/chaos.go#L86)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleChaosList — server/internal/world/chaos.go</summary>

[Source definition](../../server/internal/world/chaos.go#L55)

**Field operations in source order** — `w.Bytes(types[:])` → `w.Bytes(ids[:])` → `w.U32(chaos.GoldPerPercent)`.

```go
func (s *Session) handleChaosList(p []byte) {
	if len(p) < 4 || s.char == nil {
		return
	}
	recipes := s.chaoticSquare(p[2], p[3])
	if recipes == nil {
		return
	}
	s.chaosSquare = [2]uint8{p[2], p[3]}
	var types, ids [chaos.Results]byte
	for i, r := range recipes {
		types[i], ids[i] = r.Product.Type, r.Product.TypeID
	}
	w := packet.New(packet.Opcode(proto.ChaosList))
	w.Bytes(types[:])
	w.Bytes(ids[:])
	w.U32(chaos.GoldPerPercent)
	s.send(w.MustFinish(), "0x0830 chaotic square")
}
```

</details>

<details><summary>ChaosListPacket — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L16)

**Field operations in source order** — `w.Raw([]byte{bag, slot})`.

```go
func ChaosListPacket(bag, slot uint8) []byte {
	w := NewWriter(ChaosList)
	w.Raw([]byte{bag, slot})
	return w.Bytes()
}
```

</details>

<details><summary>DecodeChaosList — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L41)

**Field operations in source order** — `r.U8()` → `r.U8()` → `r.U32()`.

```go
func DecodeChaosList(p []byte) ([]chaos.Item, error) {
	r := NewReader(p)
	var all [chaos.Results]chaos.Item
	for i := range all {
		all[i].Type = r.U8()
	}
	for i := range all {
		all[i].TypeID = r.U8()
	}
	r.U32() // gold per percent
	n := 0
	for n < len(all) && all[n].Type != 0 {
		n++
	}
	return all[:n], r.Err()
}
```

</details>

<details><summary>ChaosRecipePacket — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L22)

**Field operations in source order** — `w.Raw([]byte{typ, typeID})` → `w.U32(index)`.

```go
func ChaosRecipePacket(typ, typeID uint8, index uint32) []byte {
	w := NewWriter(ChaosRecipe)
	w.Raw([]byte{typ, typeID})
	w.U32(index)
	return w.Bytes()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:104</summary>

[Source branch](../../server/internal/world/dispatch.go#L104)

```go
case packet.Opcode(proto.ChaosList):
		s.handleChaosList(p)
```

</details>

<details><summary>confirmedChaos — internal/app/chaos.go:86</summary>

[Source branch](../../internal/app/chaos.go#L86)

```go
case proto.ChaosList:
		products, err := proto.DecodeChaosList(p)
		if err != nil || v.square == ([2]uint8{}) {
			return
		}
		v.open, v.products = true, products
		if !a.inventory.open {
			a.toggleInventory()
		}
		a.selectChaosRecipe(0)
```

</details>

## Opcode 0831

**`0x0831` — ChaosRecipe**

The client asks for one Chaotic Square recipe; World returns its materials and success rate.

Declarations: [proto.ChaosRecipe](../../internal/proto/chaos.go#L9).

Source notes: Chaotic Square: 0x0830 opens a square, 0x0831 reads one recipe and 0x0832 synthesizes it (Shaiya Core's messages).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L106)

**S→C serializers:** [handleChaosRecipe (server/internal/world/chaos.go)](../../server/internal/world/chaos.go#L76)

**Client receive paths:** [confirmedChaos (internal/app/chaos.go)](../../internal/app/chaos.go#L96)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>handleChaosRecipe — server/internal/world/chaos.go</summary>

[Source definition](../../server/internal/world/chaos.go#L76)

**Field operations in source order** — `req.U8()` → `req.U8()` → `req.U32()` → `w.U32(uint32(r.Rate))` → `w.Bytes(types[:])` → `w.U8(r.Product.Type)` → `w.Bytes(ids[:])` → `w.U8(r.Product.TypeID)` → `w.Bytes(counts[:])` → `w.U8(r.Product.Count)`.

```go
func (s *Session) handleChaosRecipe(p []byte) {
	if len(p) < 8 || s.char == nil {
		return
	}
	recipes := s.chaoticSquare(s.chaosSquare[0], s.chaosSquare[1])
	req := proto.NewReader(p)
	typ, id, n := req.U8(), req.U8(), int(req.U32())
	if req.Err() != nil || n < 0 || n >= len(recipes) || recipes[n].Product.Type != typ || recipes[n].Product.TypeID != id {
		return
	}
	r := recipes[n]
	var types, ids, counts [chaos.Cells]byte
	for i, m := range r.Materials {
		types[i], ids[i], counts[i] = m.Type, m.TypeID, m.Count
	}
	w := packet.New(packet.Opcode(proto.ChaosRecipe))
	w.U32(uint32(r.Rate))
	w.Bytes(types[:])
	w.U8(r.Product.Type)
	w.Bytes(ids[:])
	w.U8(r.Product.TypeID)
	w.Bytes(counts[:])
	w.U8(r.Product.Count)
	s.send(w.MustFinish(), "0x0831 chaotic square recipe")
}
```

</details>

<details><summary>ChaosRecipePacket — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L22)

**Field operations in source order** — `w.Raw([]byte{typ, typeID})` → `w.U32(index)`.

```go
func ChaosRecipePacket(typ, typeID uint8, index uint32) []byte {
	w := NewWriter(ChaosRecipe)
	w.Raw([]byte{typ, typeID})
	w.U32(index)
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

<details><summary>DecodeChaosRecipe — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L58)

**Field operations in source order** — `r.U32()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()` → `r.U8()`.

```go
func DecodeChaosRecipe(p []byte) (chaos.Recipe, error) {
	r := NewReader(p)
	v := chaos.Recipe{Rate: int(r.U32())}
	for i := range v.Materials {
		v.Materials[i].Type = r.U8()
	}
	v.Product.Type = r.U8()
	for i := range v.Materials {
		v.Materials[i].TypeID = r.U8()
	}
	v.Product.TypeID = r.U8()
	for i := range v.Materials {
		v.Materials[i].Count = r.U8()
	}
	v.Product.Count = r.U8()
	return v, r.Err()
}
```

</details>

### Dispatch and client processing

<details><summary>dispatch — server/internal/world/dispatch.go:106</summary>

[Source branch](../../server/internal/world/dispatch.go#L106)

```go
case packet.Opcode(proto.ChaosRecipe):
		s.handleChaosRecipe(p)
```

</details>

<details><summary>confirmedChaos — internal/app/chaos.go:96</summary>

[Source branch](../../internal/app/chaos.go#L96)

```go
case proto.ChaosRecipe:
		if r, err := proto.DecodeChaosRecipe(p); err == nil && v.open && v.selected >= 0 && r.Product == a.chaosProduct(r.Product) {
			v.recipe, v.loaded = r, true
		}
```

</details>

## Opcode 0832

**`0x0832` — ChaosSynthesis**

Chaotic Square synthesis: World validates the materials and optional hammer, consumes them and reports success, failure or refusal.

Declarations: [proto.ChaosSynthesis](../../internal/proto/chaos.go#L10).

Source notes: Chaotic Square: 0x0830 opens a square, 0x0831 reads one recipe and 0x0832 synthesizes it (Shaiya Core's messages).

**C→S receive adapters:** [dispatch (server/internal/world/dispatch.go)](../../server/internal/world/dispatch.go#L108)

**S→C serializers:** [buildChaosResult (server/internal/world/chaos.go)](../../server/internal/world/chaos.go#L102)

**Client receive paths:** [confirmedChaos (internal/app/chaos.go)](../../internal/app/chaos.go#L100)

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildChaosResult — server/internal/world/chaos.go</summary>

[Source definition](../../server/internal/world/chaos.go#L102)

**Field operations in source order** — `w.U8(result)`.

```go
func buildChaosResult(result uint8) []byte {
	w := packet.New(packet.Opcode(proto.ChaosSynthesis))
	w.U8(result)
	return w.MustFinish()
}
```

</details>

<details><summary>ChaosSynthesisPacket — internal/proto/chaos.go</summary>

[Source definition](../../internal/proto/chaos.go#L31)

**Field operations in source order** — `w.Raw([]byte{bag, slot})` → `w.U32(money)` → `w.U32(index)` → `w.Raw([]byte{hammerBag, hammerSlot})`.

```go
func ChaosSynthesisPacket(bag, slot uint8, money, index uint32, hammerBag, hammerSlot uint8) []byte {
	w := NewWriter(ChaosSynthesis)
	w.Raw([]byte{bag, slot})
	w.U32(money)
	w.U32(index)
	w.Raw([]byte{hammerBag, hammerSlot})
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

<details><summary>dispatch — server/internal/world/dispatch.go:108</summary>

[Source branch](../../server/internal/world/dispatch.go#L108)

```go
case packet.Opcode(proto.ChaosSynthesis):
		s.handleChaosSynthesis(p)
```

</details>

<details><summary>confirmedChaos — internal/app/chaos.go:100</summary>

[Source branch](../../internal/app/chaos.go#L100)

```go
case proto.ChaosSynthesis:
		r := proto.NewReader(p)
		result := r.U8()
		if r.Err() != nil || !v.pending {
			return
		}
		v.pending = false
		switch result {
		case proto.ChaosSucceeded:
			a.questMessageID(600)
		case proto.ChaosFailed:
			a.questMessageID(601)
		default:
			a.questMessageID(12600)
			return
		}
		v.result, v.started, v.money, v.hammer = result, a.clock, 0, [2]uint8{}
```

</details>

## Opcode b101

**`0xB101` — BankItemList**

Sends the bank inventory list.

Declarations: [packet.BankItemList](../../server/internal/packet/packet.go#L210), [proto.BankItemList](../../internal/proto/opcodes.go#L196).

**C→S receive adapters:** no direct mapping found; inspect source before assuming support or direction.

**S→C serializers:** [buildZeroCount (server/internal/world/protocol.go)](../../server/internal/world/protocol.go#L82)

**Client receive paths:** no direct mapping found; inspect source before assuming support or direction.

### Wire layouts and validation

These are the exact source serializers/decoders. Parameter names and assignments identify fields; conditions identify optional variants. Referenced helpers and domain validation remain authoritative at the linked source.

<details><summary>buildZeroCount — server/internal/world/protocol.go</summary>

[Source definition](../../server/internal/world/protocol.go#L82)

**Field operations in source order** — `w.U8(0)`.

```go
func buildZeroCount(op packet.Opcode) []byte {
	w := packet.New(op)
	w.U8(0)
	return w.MustFinish()
}
```

</details>
