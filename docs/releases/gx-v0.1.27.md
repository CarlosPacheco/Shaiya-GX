Shaiya GX gx-v0.1.27 brings the native Vulkan 1.3 client to Linux and Windows.

## Client

- Run crowded PvP with fewer draw calls for characters, capes, equipment, shadows, effects and the interface.
- Keep map assets resident during camera turns to reduce frame-time spikes. Terrain, water and map assets reuse more GPU work.
- Release transient client and Vulkan resources as scenes and maps change.
- Control the visibility of distant capes and other players' effects. Personal effects remain visible when the shared effect budget is full.

## Server

- Batch world traffic and reduce allocations in crowded scenes.
- Revalidate trade participants and offered items at confirmation. Apply economic rate limits to trades and additional persistent actions.
- Validate login frames before processing and tighten the local administration controls.

## Install or upgrade

Update the client and server together. Preserve your existing loose client data
and server runtime database. The client requires a Vulkan 1.3-capable driver and
loads its external fonts from `Client/data/fonts/`.

GitHub archives include platform binaries, fonts, server maps and the
development seed. Supply compatible loose game data separately. Verify downloads
against `SHA256SUMS.txt`.
