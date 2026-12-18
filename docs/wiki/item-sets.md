# Item sets

Wearing several pieces of a set grants bonuses, as in Episode 6. `Synergy.ini`
defines them, in the dialect of the original server. GX World reads
`data/game/Synergy.ini` and the client reads `data/Item/Synergy.ini`, once at
startup; keep both copies identical.

`Items` in `[SetItem_N]` lists the pieces of set `N`, as item ids
(`type * 1000 + typeid`). A piece belongs to one set. Two worn copies of a
piece count twice.

```ini
[SetItem_1]
Name = Synergy Jewelry
Items = 23200,22200,22201,40200,40201

[SetItem_1_Effect_2]
STR = 20

[SetItem_1_Effect_4]
STR = 20
AtkFL = 5
```

`Effect_N` applies with `N` pieces equipped. Only the highest defined effect
that the worn count reaches applies, so each one states the total. The columns
are `STR DEX REC INT WIS LUC HP MP SP AtkFL AtkSH AtkMG DefFL DefSH DefMG`
(melee, ranged and magic). `Name` and `Items` are GX keys.

Hovering a set item opens a compact window beside the tooltip, with the same
frame: the set name and worn count, each piece's name (grey when not worn) and
one line per effect (yellow for the one applying). It is no larger than the
item tooltip (or a full tooltip beside a short one): if the effects do not fit, only the applying and the next remain.

GX Studio edits the file under **Server Data → Synergy.ini** and writes the
server and client copies together. Pieces are added and removed there too. Restart GX World and the client after saving.
