# Canyon City

Zone 3's art, from the zone in [design.md](../../../design.md) and the list in [docs/art-assets.md](../../../docs/art-assets.md), in [the style](../../style/README.md) and at the game size of [Ilo's frames](../../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line. Colors are the neutral base colors; the game grades the screen by time of day.

- `contact.png`: everything side by side, 1:1 unless marked.
- `phone.png`: a key frame of every enemy animation and every Floodgate pose on the scene beside Ilo, at 4K, phone and quarter-tier size, in color and as silhouettes.

## Enemies

`enemies/<enemy>/<animation>-<frame>.png`. They face right; the game mirrors them. All frames of an animation share one canvas and one pivot, given in pixels from the top left at the line they stand on. The vulture's and the gondola's pivot is that line too: the game lifts them to their altitude. Windups are signalled by code, so the frames show only the pose.

- The cliff worm hides in its wall until it bursts out. Its `move` and `windup` are cracks drawn over the wall tiles where its body lies, the wall's face at the pivot and the body to the left of it; the windup bulges and breaks the face open. Its `attack` bursts out of the wall, the body cut off flat at the face, which is again the pivot, and holds stretched out through recover.
- The runaway gondola's rope ties on at the hook at the top of each frame, within 30 px of the pivot's column. Cut, it plays `death`: the ropes snap, it falls, and it breaks where it lands.
- The city guard captain's `summon` is it blowing its horn to call its two city defense machines.

Times follow `windup` and `recover` in `data/enemies.yaml`; "hold" keeps the frame until the state ends.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `city-defense-mech/move` | 343 × 261 | 147, 259 | 140 each of 4, looping |
| `city-defense-mech/windup` | 337 × 292 | 168, 290 | 500, hold |
| `city-defense-mech/attack` | 334 × 256 | 151, 254 | 80, 200, hold through recover |
| `city-defense-mech/hurt` | 312 × 261 | 139, 259 | 80, 140 |
| `city-defense-mech/death` | 349 × 260 | 159, 258 | 120, 140, 160, hold |
| `canyon-vulture/move` | 310 × 273 | 144, 271 | 100 each of 4, looping |
| `canyon-vulture/windup` | 265 × 202 | 125, 200 | 300, hold |
| `canyon-vulture/attack` | 270 × 202 | 124, 200 | 60, hold while swooping, hold through recover |
| `canyon-vulture/hurt` | 235 × 206 | 112, 204 | 80, 120 |
| `canyon-vulture/death` | 309 × 209 | 148, 207 | 100, hold while falling, 120, hold |
| `cliff-worm/move` | 320 × 150 | 290, 130 | 150 each of 4, looping |
| `cliff-worm/windup` | 320 × 150 | 290, 130 | 400, hold |
| `cliff-worm/attack` | 309 × 139 | 3, 137 | 60, 80, hold through recover |
| `cliff-worm/hurt` | 248 × 105 | 137, 103 | 80, 120 |
| `cliff-worm/death` | 252 × 146 | 138, 144 | 100, 120, 150, hold |
| `runaway-gondola/move` | 240 × 193 | 115, 191 | 160 each of 4, looping |
| `runaway-gondola/windup` | 274 × 182 | 132, 180 | 450, hold |
| `runaway-gondola/attack` | 257 × 192 | 121, 190 | 80, hold while ramming, hold through recover |
| `runaway-gondola/hurt` | 242 × 167 | 116, 165 | 80, 120 |
| `runaway-gondola/death` | 258 × 198 | 131, 196 | 120, hold while falling, 100 on landing, hold |
| `city-guard-captain/move` | 186 × 289 | 106, 287 | 130 each of 4, looping |
| `city-guard-captain/windup` | 269 × 291 | 121, 289 | 400, hold |
| `city-guard-captain/attack` | 322 × 246 | 93, 244 | 60, 160, hold through recover |
| `city-guard-captain/hurt` | 252 × 289 | 104, 287 | 80, 140 |
| `city-guard-captain/death` | 409 × 272 | 245, 270 | 120, 140, 160, hold |
| `city-guard-captain/summon` | 262 × 300 | 91, 298 | 200, 600, 300 |

## Floodgate

`boss/` holds the parts, which code moves, seen from the front. The gatehouse `frame.png` stands on the ground behind the play, centred on the tower; it is wider than the 1200 × 1680 px frame `towerWidth` and `towerHeight` set. The head hangs on its neck in front of the frame's iron lattice and is the hurtbox, its bottom `aloft` (1040 px) above the ground. The fists come down on telescoping pistons from the frame's two round shoulder sockets. Each `-right` part is its `-left` part mirrored.

| Part | What it is |
| --- | --- |
| `frame.png` | The gatehouse; its shoulder sockets are at 256, 444 and 1458, 444 and the neck hangs from x 857 |
| `neck.png` | A neck segment that repeats every 177 px, from the lattice down to the head |
| `head.png` | The head, its portcullis grille shut |
| `head-gates.png` | Brow raised, eye lamps wide, vents open at the sides: the windup of the gates closing |
| `head-summon.png` | Its grille hoisted open on a dark doorway: the windup of the summon |
| `head-stuck.png` | Lowered, eyes dark, the brow split on its teal core: dropped between the stuck arms, open to hits |
| `fist-left.png`, `fist-right.png` | A fist hanging at rest |
| `fist-raised-*.png` | Clenched, knuckles down: the windup of a slam |
| `fist-slam-*.png` | Knuckles bent flat on the ground: a slam landed, and stuck after the last |
| `piston.png` | A piston segment that repeats along its length, from a socket to the middle of a fist |
| `gate-edge-*.png`, `gate-panel-*.png` | A gate's leading post and a section of its leaf that repeats every 511 px |

The head and each fist are drawn with the bottom middle of the image on the bottom middle of its box in `sim`. Positions are in px from the tower's middle, y up from the ground:

| Pose | Head | Head's bottom | Left fist | Right fist |
| --- | --- | --- | --- | --- |
| Idle | `head` | 1040 | `fist` at −636, 708 | `fist` at 636, 708 |
| Slam windup | `head` | 1040 | `fist-raised` over the hero, at the top of the room | `fist` at rest |
| Slam | `head` | 1040 | `fist-slam` on the ground | `fist` at rest |
| Stuck | `head-stuck` | 0 | `fist-slam` beside the head | `fist-slam` beside the head |
| Gates windup | `head-gates` | 1040 | `fist` at rest | `fist` at rest |
| Summon windup | `head-summon` | 1040 | `fist-raised` held out to the side | `fist-raised` held out to the side |

The arms take turns, so either fist plays the slam. In their windup the gates wait in their walls with only the leading post showing; closing, each leaf runs from its wall to its post. The column and ground marks, the falling ledges and the doors the machines come out of are effects, not part of these.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160 and transparent above the land, over the flat sky `#B9F5E1` of [the scene sample](../../style/coast-scene/). Each wraps left to right, so it repeats across a room. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles, one 60-point room tile each.
  - `ground-*` are the sandstone and the packed sand on it, and pick by which sides face open air, as on the [coast](../coast/README.md#scene). `ground-fill`, `ground-top` and their `-2`, `-3` variants join in any order, as `ground-top-tuft` does.
  - `platform-left`, `platform` and `platform-right` are the one-way plank ledge on a beam, its walking surface at the tile's top. When a slam breaks it, `platform-fall-01` to `03` play over the open air, about 80 ms each; when it grows back, `platform-grow-01` (the beam) and `platform-grow-02` (one plank) play for about 120 ms each before the whole tile returns.
  - `bridge-left`, `bridge` and `bridge-right` are the rope bridge's one-way plank walk, and `bridge-rail-*` its hand rope and end posts in the tile above.
  - `shaft-left` and `shaft-right` are the guide rails down the two sides of a basket shaft; `shaft-top-left` and `shaft-top-right` on its top row carry the beam and, where they meet, the pulley.
- `props/lift-left.png`, `lift-middle.png` and `lift-right.png`: the hanging basket, one piece per shaft column, drawn in front of the hero who rides in it; their walking surface is 84 px below their top, on the basket's floor. `lift-hanger.png` is its two ropes to a ring, 240 px wide for a two-column shaft, its bottom on the basket's rim 24 px below the pieces' top, drawn behind the hero; the rope from the ring up to the pulley is a 6 px line drawn by code.
- `props/dwelling-door.png`, `dwelling-balcony.png` and `dwelling-niche.png`: cliff dwellings carved into the sandstone, for the face of the ground tiles. Their walls are the ground's color, so they sit on any wall; the door's threshold is at the bottom.
- `decor/`: the zone's second sub-biome and its decoration kit, described in [its README](decor/README.md).
