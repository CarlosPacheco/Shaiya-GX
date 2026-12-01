# Cape physics

GX simulates capes with the EP5.4 client's own cloth solver, ported to Go
operation by operation (`internal/scene/cloth_native.go`). Mode 0 preserves the
original step. Mode 1 uses smaller integration substeps to keep the cloth
stable.

## What is reproduced

| Part | Original | Notes |
| --- | --- | --- |
| Frame step | `0x584ba0` | 0.0005 s substeps while a float counter stays below `frame time × 200`, at least one. |
| Mode-0 substep | `0x5849a0` / `0x5847c0` | Forces, semi-implicit Euler, body contacts, then the drawn copy is taken before the per-column vertical limit. |
| Mode-1 substep | `0x5843e0` | GX splits each of the three original substeps in two while keeping the same simulated time. The soft vertical limit and contact responses still run in each substep. |
| Forces | `0x582d90` | Gravity, quadratic drag, wind along the chest's back axis and the directed spring graph; modes 0 and 1 use separate spring loops. |
| Body contacts | `0x583370` | Ground clamp, then four bone spheres per body type. Inside and near contacts share one 1000-slot table. |
| Responses | `0x5847c0`, `0x581890` | Inside points are pushed along the back axis by their depth; near points halve tangential velocity and reflect the normal component. |
| Reset | `0x5819d0` | The cape returns to its rest shape at the actor origin when its top rows drift 20 units apart. |

The actor preparation before each step (`0x415fe7`–`0x416313`) is also
reproduced: anchors use D3DX's SSE2 matrix product (pairwise sums), the push
and wind direction is the negated, normalized Z axis of the chest bone, and
the wind strength is `rand() / 32767 × 0.1`. The ground is the terrain height
under the actor.

The client runs on x87 with 24-bit precision. Every `float32` operation in the
port rounds the same way, and sums keep the association order of the original
instructions, which is not always the order a decompiler prints.

## Steps per frame

The original advances a cape inside the actor draw (`0x414fb0`). With the
water option enabled on a map with water, the client draws actors twice per
frame (its water pass `0x5403b0`), so capes advance twice, each time with the
full frame time. GX follows the same rule: two steps per frame with the water
option on a map with water, otherwise one. The rule does not depend on water
being visible.

## Verification

Captures from the live EP5.4 client, recorded with a private instrumentation
build, were replayed through the port: every recorded step matched
bit for bit, step by step and chained from the first state. Anchors matched
exactly. The push vector differs by at most 3×10⁻⁷ because the client
normalizes it with `rsqrtss`, an approximation whose result varies between
CPU vendors. Wind uses an independent random stream.

The original 0.5 ms mode-1 substep can overshoot under spring and drag forces
on the light hem corners of the Vail male caster's cape (fit 4, model 23).
With 0.25 ms substeps, the original asset stays attached and the hem continues
to move as the character turns. The mode-1 path has yet to be compared with
a live EP5.4 capture.

## Level of detail

Distant capes in crowds run the native solver on fewer cloth nodes. Their
refresh cadence and per-pass step budget still limit the amount of work, and
the rendered mesh keeps its original vertices and textures. The full and
reduced grids keep separate solver state so camera passes can alternate
without rebuilding their scratch buffers. Setting `GX_CLOTH=legacy` uses the
previous GX approximation at both detail levels for comparison.
