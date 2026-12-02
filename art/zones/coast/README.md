# Wind-sand Coast

Zone 1's art, from the zone in [design.md](../../../design.md) and the list in [docs/art-assets.md](../../../docs/art-assets.md), in [the style](../../style/README.md) and at the game size of [Ilo's frames](../../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line. Colors are the neutral base colors; the game grades the screen by time of day.

- `contact.png`: everything side by side, 1:1 unless marked.
- `phone.png`: a key frame of every enemy animation and every Tide Bell pose on the scene beside Ilo, at 4K, phone and quarter-tier size, in color and as silhouettes.

## Enemies

`enemies/<enemy>/<animation>-<frame>.png`. They face right; the game mirrors them. All frames of an animation share one canvas and one pivot, given in pixels from the top left at the line they stand on. The scavenger bird's pivot is that line too: the game lifts it to its altitude. Windups are signalled by code, so the frames show only the pose.

The sand ray stays under the sand while it moves and winds up, so those frames are the sand over it: a ridge with its back bumps showing, then the bulge rising before it bursts out. The bulge is the zone's sand-ray bulge prop as well.

Times follow `windup` and `recover` in `data/enemies.yaml`; "hold" keeps the frame until the state ends.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `sand-flea/move` | 124 × 94 | 62, 92 | 90 each of 4, looping |
| `sand-flea/windup` | 115 × 64 | 54, 62 | 200, hold |
| `sand-flea/attack` | 146 × 97 | 74, 95 | 60, hold while leaping, hold through recover |
| `sand-flea/hurt` | 119 × 111 | 59, 109 | 80, 120 |
| `sand-flea/death` | 116 × 90 | 60, 88 | 80, 100, 120, hold |
| `rust-crab-guard/move` | 261 × 210 | 4, 208 | 160 each of 4, looping |
| `rust-crab-guard/windup` | 277 × 235 | 4, 233 | 300, hold |
| `rust-crab-guard/attack` | 325 × 208 | 5, 206 | 80, 200, hold through recover |
| `rust-crab-guard/hurt` | 293 × 209 | 4, 207 | 80, 140 |
| `rust-crab-guard/death` | 305 × 218 | 5, 216 | 120, 140, 160, hold |
| `scavenger-bird/move` | 269 × 228 | 121, 226 | 110 each of 4, looping |
| `scavenger-bird/windup` | 195 × 208 | 89, 206 | 250, hold |
| `scavenger-bird/attack` | 275 × 211 | 127, 209 | hold while diving, hold while skimming, hold through recover |
| `scavenger-bird/hurt` | 169 × 193 | 73, 191 | 80, 120 |
| `scavenger-bird/death` | 239 × 225 | 114, 223 | 100, hold while falling, 120, hold |
| `sand-ray/move` | 313 × 60 | 163, 57 | 120 each of 4, looping |
| `sand-ray/windup` | 314 × 103 | 155, 100 | 300, 300, 300 |
| `sand-ray/attack` | 343 × 204 | 186, 202 | 100, hold in the air, hold through recover |
| `sand-ray/hurt` | 339 × 147 | 192, 145 | 80, 120 |
| `sand-ray/death` | 341 × 164 | 186, 162 | 100, 120, 150, hold |

The rust crab guard's pivot is at its back, so its shield and claw reach forward without moving it.

## Tide Bell

`boss/` holds the parts, which code moves. The bell hangs on a chain on the lighthouse's face, 640 px (320 points) above the ground as `aloft` sets, and drops into the arch when it sinks after a strike. The hammer swings on its wheel to strike the bell's shoulder.

| Part | What it is |
| --- | --- |
| `tower.png` | The lighthouse without its lamp room; its foot line is at y 1523 |
| `lamp.png`, `lamp-backflow.png` | The lamp room, drawn at 0, 0 over the tower; the second is the windup of the backflow, shutters open and sand heaving out |
| `bell.png` | Hanging still |
| `bell-strike.png` | Swung back, the windup of a strike |
| `bell-echo.png` | Tilted and ringing, the windup of the echo |
| `bell-sunk.png` | Sunk on the ground in a heap of sand, open to hits |
| `chain.png` | A chain segment that repeats every 48 px |
| `hammer-bracket.png` | The wall bracket and wheel |
| `hammer-arm.png` | The arm and hammer head, lying pointing right; it turns on its hub at 19, 43 |

Assembled in `tower.png`'s pixels: the bell's yoke hangs from 238, 460, at its top-middle point (154, 2 in `bell.png` and `bell-echo.png`, 240, 2 in `bell-strike.png`); `bell-sunk.png` stands centred on the foot line. The chain runs from 238, 310 down to the yoke. The bracket's top left is at 306, 714, which puts its wheel's centre at 452, 850, where the arm's hub turns. Arm angles, clockwise from pointing right:

| Pose | Lamp | Bell | Arm |
| --- | --- | --- | --- |
| Idle | `lamp` | `bell` | 90° |
| Strike windup | `lamp` | `bell-strike` | −15° |
| Strike, and each echo hit | `lamp` | `bell` | −118° |
| Echo windup | `lamp` | `bell-echo` | 30° |
| Backflow windup | `lamp-backflow` | `bell` | 90° |
| Sunk | `lamp` | `bell-sunk` | 90° |

The shockwaves and pours of sand are effects, not part of these.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160 and transparent above the land, over the flat sky `#B9F5E1` of [the scene sample](../../style/coast-scene/). Each wraps left to right, so it repeats across a room. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles, one 60-point room tile each. `ground-*` pick by which sides face open air: `top`, `left`, `right`, `bottom` and their corners; `inner-*` for a solid tile whose diagonal neighbour is open; `column-*` for a one-tile-wide pillar. `ground-fill`, `ground-top` and their `-2`, `-3` variants join in any order, as `ground-top-tuft` does, so the game can mix them. `platform-left`, `platform` and `platform-right` are the one-way plank, its walking surface at the tile's top.
- `props/`: the stranded hull, the broken-off bow and the fallen mast, cut flat where they sink into the sand, and the far lighthouse, sized for the middle and far layers.
- `decor/`: the zone's second sub-biome and its decoration kit, described in [its README](decor/README.md).
