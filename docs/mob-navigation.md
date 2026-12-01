# Ground navigation and locomotion authority

World holds no map geometry. Players own their collision, obstacles, floors
and ladders on the client; World accepts the reported position within general
limits and keeps the rules that use it (fall damage, drowning, Stinger).
Mobs and guards move over the original `.svmap` walk mask, as `ps_game.exe`
does.

## Original mask navigation

`ps_game.exe` never loads map geometry. `CMap` keeps the `.svmap` mask: one
bit per world unit, index `z * size + x`, least significant bit first, `1`
blocked (`CMap::IsBlock` 0042ab40; outside tiles are blocked). GX reproduces
its movement for mobs and guards:

- `CMap::EnableLine` 0042ab80/0042ade0 samples the tiles after the start with
  the original float accumulator. A clear line moves straight to the target.
- A blocked line runs `AStar::FindPath` 0048eda0: eight neighbors in the
  original order, squared step and heuristic costs, a search window of half
  the span (at most 20 tiles) around both ends, and collinear compression.
  A target out of the window ends the chase. A target on a blocked tile is
  approached through the last free tile of the line toward it when the target
  is within size + attack range + 0.3 of that tile; otherwise, or when the mob
  already stands there, the chase ends (blocked-target arm of `CMob::Chase`
  0x4a6de0).
- `ChasePathList::AddPath` 0048f660 records the chase trail; returning home
  retraces it while home is out of line.
- Spawns keep the svmap X/Z and are rejected on blocked tiles.

The open list is indexed by tile key instead of scanned; each key is open at
most once, so results are unchanged. Vectors produced by executing the
original instructions (4096 line and 1536 A* cases) are in
`server/internal/world/testdata/svnav/`.

X/Z obey only the mask. Heights follow the original client (Game.exe
`0x44ea80`, `0x4312a0`, `0x44e9e0`): it computes every monster height itself,
on appearance and on each movement step, with the terrain heightfield on field
maps (`0x5a2c30`) or, on dungeons, a vertical ray from Y = 200 downward that
takes the first surface hit (`0x5a4d20`); a spawn below -0.4 stays at -0.4.
GX does the same; the Y in GX mob packets (kept for their segment durations)
is ignored. Monster drops are sent with Y = 0, as `CMob::GetDropPosRand` does,
and the client places them on the same native ground; any other item Y is
kept.

## Player locomotion

The client predicts and resolves all movement against its own map data and
sends positions at 10 Hz. World checks each sample against limits that need
no geometry and answers a violation with a `0x7F08` correction to the last
accepted position:

- finite coordinates inside the map's `.svmap` size and a height between
  -256 and 2048 (outside it, the character returns to its birth position);
- horizontal travel within the server movement speed, using server time,
  with the existing short banking and one-sample grace;
- vertical rise: none while standing, up to 1.5 per unit of horizontal travel
  plus a step of at most 0.5 while walking, the jump impulse (about 1.41 units,
  1.8 allowed) once per jump, and the ladder speed table (0.8 to 2.8 units per
  second) while climbing beside a native ladder placement; descent is free;
- under water (below Y = -1.6, the surface is Y = 0 on every map) vertical
  travel of at most 2.8 units per second, never above the swimming height.

GM speed mode lifts the speed and rise limits only.

Server rules on accepted positions:

- **Fall damage.** A descent steeper than 1.2 units per unit of horizontal
  travel, or a jump, starts a fall at the previous height; the peak is kept
  until the descent stops, and the drop applies the GX damage curve. Walking
  down slopes, ladders and water landings do not count.
- **Drowning.** Oxygen drains below Y = -1.6 on any map.
- **Stinger.** World fixes the segment, duration and contact from the skill
  data and announces it; the client stops on its own walls. The first sample
  after the dash is accepted anywhere on the segment without spending walking
  budget.
- **Ladders.** The client attaches and climbs; World relays the state to
  viewers and checks the climber stays beside the ladder placement from the
  native ladder catalog.

Teleports and relocations keep the destination as given; the client places
the character on its floor.

## Native spell sight ray and monster effects

World does not test line of sight; the client applies it. The client query follows native `00438010`: raise both logical
actor origins by 0.5. GX stores feet, 0.9 below those origins, so its ray passes
1.4 units above each endpoint. Low decorations can be shot over; tall walls,
intervening floors, terrain and animated colliders still block skills. This is
not a blanket exclusion of small meshes and does not change movement collision.

MON bone and attack effects follow the actor's visibility. Native `00432890`
creates attachments with the monster; `0044f2f0` / `00432bc0` use actor/frustum
visibility rather than a separate effect-distance cutoff. GX's former camera
radius of 50 units (55 after creation) has been removed. The shared per-frame
uncached emitter creation budget remains; it does not impose a view radius.


Stationary/native mob spawns can omit Y. Client skill reach, sight and approach
therefore resolve that unknown height from the displayed ground (or terrain
before a model is prepared). An absent Y must not become a target at world Y=0.
Confirmed XYZ positions retain their authoritative floor, including a different
floor; this does not bypass line of sight or faction eligibility.
