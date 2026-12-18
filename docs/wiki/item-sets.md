# Item sets

Wearing several pieces of a set grants bonuses, as in Episode 6. `SetItem.ini`
defines them, in the dialect of the original server. GX World reads
`data/game/SetItem.ini` and the client reads `data/Item/SetItem.ini`, once at
startup; keep both copies identical.

An item belongs to set `N` when its **Drop** field is `N`, both in `Item.SData`
and in the server database. A set number defined in the file is not treated as
a drop time limit.

```ini
[SetItem_97]
Name = Dread Chryssis

[SetItem_97_Effect_2]
STR = 20

[SetItem_97_Effect_4]
STR = 20
AtkFL = 5
```

`Effect_N` applies with `N` pieces equipped. Only the highest defined effect
that the worn count reaches applies, so each one states the total. The columns
are `STR DEX REC INT WIS LUC HP MP SP AtkFL AtkSH AtkMG DefFL DefSH DefMG`
(melee, ranged and magic). `Name` is a GX key shown in the tooltip.

Hovering a set item opens a second window beside the tooltip with the pieces
(highlighted when worn) and the effects (highlighted when reached).

GX Studio edits the file under **Server Data → SetItem.ini** and writes the
server and client copies together. Pieces are assigned with the item's
**Item set** field. Restart GX World and the client after saving.
