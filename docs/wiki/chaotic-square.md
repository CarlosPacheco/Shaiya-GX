# Chaotic Square

A Chaotic Square is a consumable item that crafts another item from a recipe.
Right-click it in the inventory to open its window. The inventory opens with it.

## Window

- The list on the left shows the square's products, forty at most. It scrolls
  with its bar or the mouse wheel when they do not fit.
- The 24 cells around the centre show the materials of the selected product.
  A dimmed icon means you do not carry enough of it. Materials are taken from
  the bags, across stacks; equipped items are never used.
- **Hammer slot:** right-click a crafting hammer in the inventory or drag it to
  the slot. Click the slot to empty it.
- **Fortune Money:** click the field and type an amount. Every 100,000,000 gold
  adds 1% success, up to 5%. The mouse wheel over the field steps 1%.
- **Success Rate** adds the recipe, the hammer and the money, up to 100%.

Drag any free part of the window to move it.

**OK** lights the square for two seconds, then spends one square, the hammer, the Fortune Money and the materials, then
rolls. A failure spends them too. A request the server refuses (missing
materials, no room for the product) spends nothing.

## Variants

The square's `ReqVg` (GX Studio's **Variant** field) picks the window art; the
server ignores it, so every square has its own recipes by item id. `0` is the
default window. A value `N` uses `data/interface/chaoticsquare/N/`, with any of
`bg.png`, `list.png`, `ok.png`, `close.png` and `success.png`; missing files and
unknown values fall back to the default.

| `ReqVg` | Window |
| --- | --- |
| 1 | Christmas |
| 2 | Halloween |
| 3 | Dasher |
| 4 | Easter |
| 5 | Lunar New Year |

## Recipes

The server reads `data/game/ChaoticSquare.ini` when it starts. Each section is
one recipe; a square has the recipes whose `ItemID` is its item id
(type × 1000 + typeid).

```ini
[ItemSynthesis_0]
ItemID=102001
SuccessRate=80
MaterialType=30,30,30,30
MaterialTypeID=5,5,5,5
MaterialCount=1,1,1,1
CreateType=30
CreateTypeID=6
CreateCount=1
```

The three material lists are read by position, with up to 24 entries. The client
needs no copy of the file: the server sends the list and each recipe.

## Items

| Item | `Special` | Notes |
| --- | --- | --- |
| Chaotic Square | 99 | Recipes keyed by its item id |
| Crafting hammer | 102 | `ReqVg` is the success bonus in percent |

The messages are `0x0830` (open), `0x0831` (recipe) and `0x0832` (synthesis).
The window art is `data/interface/chaoticsquare/`; without it the window stays
closed.
