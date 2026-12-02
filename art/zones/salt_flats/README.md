# White Salt Flats

Zone 2's art, from the zone in [design.md](../../../design.md) and the list in [docs/art-assets.md](../../../docs/art-assets.md), in [the style](../../style/README.md) and at the game size of [Ilo's frames](../../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line. Colors are the neutral base colors; the game grades the screen by time of day.

- `contact.png`: everything side by side, 1:1 unless marked.
- `phone.png`: a key frame of every enemy animation and every Surveyor pose on the scene beside Ilo, at 4K, phone and quarter-tier size, in color and as silhouettes.

## Enemies

`enemies/<enemy>/<animation>-<frame>.png`. They face right; the game mirrors them. All frames of an animation share one canvas and one pivot, given in pixels from the top left at the line they stand on. The survey drone's pivot is that line too: the game lifts it to its altitude. Windups are signalled by code, so the frames show only the pose.

- The salt pillar sentinel never moves, so its `move` is the idle watch: its eye looks about.
- The mirror shade is drawn upright, standing on its pivot. It lives in a pool's reflection, so the game draws it flipped about the water line, faint, and solid only while the hero wades in that pool; `contact.png` shows it that way.
- The salt shell beast has two looks: `shell-*` while its salt shell holds, where `shell-hurt` is a blow on the shell, and the plain names once the shell is broken, with only stumps of salt left on its back. It dies only without the shell.

Times follow `windup` and `recover` in `data/enemies.yaml`; "hold" keeps the frame until the state ends.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `salt-crystal-lizard/move` | 277 × 115 | 150, 113 | 80 each of 4, looping |
| `salt-crystal-lizard/windup` | 296 × 106 | 160, 104 | 300, hold |
| `salt-crystal-lizard/attack` | 304 × 123 | 168, 121 | 60, hold while charging, hold through recover |
| `salt-crystal-lizard/hurt` | 263 × 123 | 144, 121 | 80, 120 |
| `salt-crystal-lizard/death` | 298 × 184 | 161, 182 | 100, 120, 150, hold |
| `survey-drone/move` | 180 × 182 | 90, 180 | 110 each of 4, looping |
| `survey-drone/windup` | 167 × 167 | 76, 165 | 250, hold |
| `survey-drone/attack` | 185 × 160 | 96, 158 | 80, 120, hold through recover |
| `survey-drone/hurt` | 176 × 169 | 84, 167 | 80, 120 |
| `survey-drone/death` | 197 × 178 | 97, 176 | 100, hold while falling, 120, hold |
| `salt-pillar-sentinel/move` | 179 × 359 | 90, 357 | 400 each of 4, looping |
| `salt-pillar-sentinel/windup` | 253 × 359 | 122, 357 | 300, hold |
| `salt-pillar-sentinel/attack` | 298 × 359 | 144, 357 | 80, 200, hold through recover |
| `salt-pillar-sentinel/hurt` | 200 × 359 | 111, 357 | 80, 120 |
| `salt-pillar-sentinel/death` | 244 × 359 | 111, 357 | 120, 140, 160, hold |
| `mirror-shade/move` | 136 × 209 | 71, 207 | 110 each of 4, looping |
| `mirror-shade/windup` | 175 × 185 | 79, 183 | 250, hold |
| `mirror-shade/attack` | 216 × 199 | 81, 197 | 60, 120, hold through recover |
| `mirror-shade/hurt` | 141 × 184 | 64, 182 | 80, 120 |
| `mirror-shade/death` | 126 × 209 | 61, 207 | 80, 100, 120, hold |
| `salt-shell-beast/shell-move` | 330 × 223 | 157, 221 | 160 each of 4, looping |
| `salt-shell-beast/shell-windup` | 326 × 223 | 159, 221 | 300, hold |
| `salt-shell-beast/shell-attack` | 355 × 227 | 168, 225 | 80, hold while ramming, hold through recover |
| `salt-shell-beast/shell-hurt` | 336 × 222 | 157, 220 | 80, 140 |
| `salt-shell-beast/move` | 310 × 198 | 151, 196 | 140 each of 4, looping |
| `salt-shell-beast/windup` | 363 × 218 | 179, 216 | 300, hold |
| `salt-shell-beast/attack` | 389 × 230 | 190, 228 | 80, hold while ramming, hold through recover |
| `salt-shell-beast/hurt` | 333 × 261 | 166, 259 | 80, 140 |
| `salt-shell-beast/death` | 320 × 219 | 156, 217 | 120, 140, 160, hold |

## Surveyor

`boss/` holds the parts, which code moves: a hub on top, three legs from it to the ground, and under the hub the instrument head on a cable with the laser emitter beneath it. The head is the hurtbox, `aloft` (760 px) above the ground; the hub's hinges sit at the top of the 840 × 1240 px frame `towerWidth` and `towerHeight` set, so the hub and its telescope rise above the frame.

| Part | What it is |
| --- | --- |
| `hub.png`, `hub-aim.png` | The hub with its telescope level, and swung down to sight a spot, the windup of the triangulation; both are drawn at one point |
| `head.png` | The instrument head, three slit vents on its face |
| `head-scan.png` | The slits opened into one slot, the windup of the scan |
| `head-kneel.png` | Its panels folded open on the core, the weak point while it kneels |
| `emitter.png` | The laser emitter, closed |
| `emitter-charge.png` | Extended with its lens open, the windup of the scan |
| `emitter-triangulate.png` | With three sighting prongs out, the windup of the triangulation |
| `leg-upper.png`, `leg-lower.png` | A leg's two struts, standing upright; each leg uses one of each |
| `foot.png` | The foot pad, kept level |

Anchors, in each part's pixels: the hub's hinges are at 53, 310 (left), 229, 310 (middle) and 404, 310 (right), and the cable leaves it at 229, 341. The upper strut's hip hinge is at 35, 35 and its knee 560 px straight below; the lower strut's knee is at 35, 33 and its ankle 640 px below. The foot's ankle socket is at 111, 14. The head hangs by its lug at 173, 6, and the emitter's top at 88, 6 sits on the head's socket at 173, 197. The cable is a line drawn by code, 18 px wide.

A leg runs from its hinge to its ankle, with the knee where the two struts meet: the left leg's knee bows out to the left, the middle and right legs' to the right. The middle leg is drawn behind the head, then the left and right legs, then the hub. Positions are in px from the frame's middle, y up from the ground; a standing ankle is 95 px up.

| Pose | Hinges at | Ankles: left, middle, right | Head's bottom | Parts |
| --- | --- | --- | --- | --- |
| Idle | 1240 | −420, 0, 420 | 760 | `hub`, `head`, `emitter` |
| Scan windup | 1240 | −420, 0, 420 | 760 | `hub`, `head-scan`, `emitter-charge` |
| Triangulation windup | 1240 | −420, 0, 420 | 760 | `hub-aim`, `head`, `emitter-triangulate` |
| Stomp windup | 1240 | −420; 200, 380 up; 420 | 760 | `hub`, `head`, `emitter` |
| Kneel | 760 | −420, 0, 420 | 58 | `hub`, `head-kneel`, `emitter` |

Kneeling, the knees splay out past the frame, to about ±730 px. The lasers, the triangle mark and the falling ground are effects, not part of these.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160 and transparent above the land, over the flat sky `#B9F5E1` of [the scene sample](../../style/coast-scene/). Each wraps left to right, so it repeats across a room. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles, one 60-point room tile each.
  - `ground-*` are the salt crust and the ground under it, and pick by which sides face open air, as on the [coast](../coast/README.md#scene): `top`, `left`, `right`, `bottom` and their corners, `inner-*` and `column-*`. `ground-fill`, `ground-top` and their `-2`, `-3` variants join in any order.
  - `platform-left`, `platform` and `platform-right` are the one-way steel girder, its walking surface at the tile's top.
  - `crust-left`, `crust` and `crust-right` are a run of salt crust over a hollow. While it is about to give way, `crust-crack-1` and then `crust-crack-2` lie over every tile of the run, each for half of `crustWindup`; it then falls through `crust-fall-01` to `03`, about 80 ms each, over the `crust-gone-*` tiles of the open hollow, and stays open until it grows back.
  - `water-left`, `water`, `water-2` and `water-right` are a pool of still brine level with the ground, its surface at the tile's top. The mirror's reflection is drawn by code.
- `props/pillar.png`, `pillar-damaged.png` and `pillar-broken.png`: a salt pillar whole, after the first laser hit and shattered. All three share a 219 × 407 canvas; stand the point 110, 404 on the middle of the pillar column's foot. The pillar sentinel has the same look.
- `decor/`: the zone's second sub-biome and its decoration kit, described in [its README](decor/README.md).
