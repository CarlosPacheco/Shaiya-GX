This release includes Shaiya GX and GX Server for Linux, Windows and, for the first time, macOS (Apple Silicon and Intel). The client now renders with OpenGL 3.3 Core.

**Graphics and performance**

- OpenGL 3.3 Core replaces OpenGL 4.5, with batching paths for older and constrained drivers.
- Crowded scenes are much lighter: text borders are pre-rendered, nameplate icons are batched, per-frame allocations were removed and remote capes outside the 16 nearest use a reduced simulation. In a 400-actor benchmark, CPU time per frame fell by about a third.
- Details now sets the 3D render resolution (100%, 75% or 50%). The interface stays sharp.
- Graphics options separate your own character from other players for shadows, capes, helmets, skill effects and enchant effects.
- Nameplates layer by distance like the original client, so the nearest one stays on top.
- The performance overlay shows the OS, CPU, GPU and RAM.

**Gameplay**

- Evolution and Degeneration creatures turn toward their direction of travel.
- GM test bots are placed on the client's floor.
- Item Mall gift claims with full bags are refused immediately instead of timing out (#55).
- Distant capes keep the original solver on a reduced grid (#58).

Update the client and server together. Preserve your existing client data and server runtime database. On macOS, place your loose `data/` beside `Shaiya GX.app`. The apps are ad hoc signed, not notarized: if macOS blocks the first launch, allow it in System Settings → Privacy & Security.
