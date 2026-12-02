# Continent Center

Zone 5's art, from the zone in [design.md](../../../design.md) and the list in [docs/art-assets.md](../../../docs/art-assets.md), in [the style](../../style/README.md) and at the game size of [Ilo's frames](../../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line. Colors are the neutral base colors; the zone's stopped dusk and night come from the game's grade ([time card](../../style/time/center.png)).

- `contact.png`: everything side by side, 1:1 unless marked.
- `phone.png`: a key frame of every enemy animation, enhanced enemies of earlier zones and every sundial pose on the scene beside Ilo, at 4K, phone and quarter-tier size, in color and as silhouettes.

## Enemies

`enemies/<enemy>/<animation>-<frame>.png`. They face right; the game mirrors them. All frames of an animation share one canvas and one pivot, given in pixels from the top left at the line they stand on. Windups are signalled by code, so the frames show only the pose.

- The time-stalled figure stands as `still-01` until a hit wakes it; `still-02` lights its eyes as it wakes. It never walks: `move` is its blink, breaking into shards where it stands and gathering again behind the hero.
- The gatekeeper has a windup and an attack for each move of the hero's it copies: `slash`, `rise` (a leaping upward cut), `plunge` (dropping sword-first from the air), `dash` and `throw`. Its `rise-attack` and `plunge-windup` are in the air, drawn on the same pivot as the ground frames, so the game lifts them by the jump. `disc-01` to `03` are the brass disc it throws, face on, tilted and edge on, about 60 ms each while it spins.

Times follow `windup` and `recover` in `data/enemies.yaml`; "hold" keeps the frame until the state ends.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `time-lagger/still` | 82 × 249 | 43, 247 | hold while still, then 150 as it wakes |
| `time-lagger/move` | 106 × 253 | 55, 251 | 60 each of 4, once per blink |
| `time-lagger/windup` | 309 × 231 | 122, 229 | 400, hold |
| `time-lagger/attack` | 410 × 235 | 125, 233 | 60, 160, hold through recover |
| `time-lagger/hurt` | 246 × 249 | 143, 247 | 80, 140 |
| `time-lagger/death` | 211 × 249 | 99, 247 | 120, 140, 160, hold |
| `gatekeeper/move` | 288 × 341 | 109, 339 | 120 each of 4, looping |
| `gatekeeper/slash-windup` | 309 × 290 | 196, 288 | 300, hold |
| `gatekeeper/slash-attack` | 345 × 291 | 123, 289 | 60, 140, hold through recover |
| `gatekeeper/rise-windup` | 299 × 274 | 140, 272 | 300, hold |
| `gatekeeper/rise-attack` | 308 × 418 | 58, 416 | 80, 140, hold through recover |
| `gatekeeper/plunge-windup` | 252 × 341 | 137, 339 | 300, hold |
| `gatekeeper/plunge-attack` | 213 × 344 | 113, 342 | 80, 160, hold through recover |
| `gatekeeper/dash-windup` | 449 × 245 | 155, 243 | 300, hold |
| `gatekeeper/dash-attack` | 538 × 243 | 166, 241 | 60, 160, hold through recover |
| `gatekeeper/throw-windup` | 296 × 297 | 129, 295 | 300, hold |
| `gatekeeper/throw-attack` | 330 × 297 | 105, 295 | 60, 140, hold through recover |
| `gatekeeper/hurt` | 311 × 308 | 116, 306 | 80, 140 |
| `gatekeeper/death` | 343 × 280 | 148, 278 | 120, 140, 160, hold |

### Enhanced enemies

Earlier zones' enemies keep their own frames in the center; `enhanced/` holds the parts the game lays over them, in brass and the pale teal of stopped time.

- `halo-small`, `-medium` and `-large`: a stopped clock that floats over the enemy's head, its bottom about 24 px above the top of the enemy. Pick by the enemy's width: small up to about 160 px, large from about 360 px.
- `spines-small`, `-medium` and `-large`: brass gnomon blades and glass growing from a collar, drawn behind the enemy with the collar's bottom on its back, sized like the halo.
- `halo-broken`: the halo bursting apart, shown for about 200 ms as the enemy dies.

They hold still while the enemy moves; the game keeps them on its frame's box. `contact.png` and `phone.png` show them worn by a sand flea, a salt crystal lizard, a city defense mech, a vine mech and a brood mother.

## Great Sundial

`boss/` holds the parts, which code moves and turns, seen from the front. Positions are in px from the pedestal's middle, y up from the ground.

| Part | What it is |
| --- | --- |
| `pedestal.png` | The stepped stone pedestal, its bottom on the ground |
| `dial.png` | The dial face at rest, its middle 920 px up, an empty socket in the middle for the heart |
| `dial-light.png` | Its rings turned to open twelve windows of light: the windup of the light |
| `mark.png`, `mark-windup.png` | One of the twelve hour marks, its inner end 330 px out from the dial's middle, turned to face outward; pushed out with its tip lit, the windup of the marks |
| `mark-bullet.png` | A shard the marks fire, pointing up; turn it to its way |
| `gnomon.png` | The gnomon, hinged on its knob at 64, 653 |
| `gnomon-windup.png` | Its side fins spread and edges lit: the windup of the sweep, hinged at 272, 653 |
| `gnomon-broken.png` | Cracked and dull after the fight, hinged at 65, 661 |
| `gnomon-sweep.png` | The gnomon lying flat as it sweeps along the ground, tip to the right |
| `hands-stop.png` | A pair of clock hands that rise over the dial: the windup of stopping time, hinged at 62, 539 on the dial's middle |
| `heart.png`, `heart-open.png` | The heart shut in the dial's socket, and fallen open on the ground, its gem the weak point |
| `platform.png` | A platform the dial turns at noon, its walking surface at its top |
| `figure-dawn-*`, `figure-noon-*`, `figure-dusk-*` | Two faint figures of the old civilization per hour, facing right, standing on the ground: setting out, at the market, watching the sun go down |

Draw the pedestal, the dial, the marks, the hands, the gnomon, then the heart over the gnomon's knob. The gnomon leans 40° back toward the wall it sweeps from at dawn, stands upright at noon and leans 40° forward at dusk. The noon platforms circle the dial's middle 600 px out.

| Pose | Dial | Marks | Gnomon | Other |
| --- | --- | --- | --- | --- |
| Dawn, noon, dusk | `dial` | `mark` | `gnomon` at the hour's lean | platforms at noon |
| Sweep windup | `dial` | `mark` | `gnomon-windup` | |
| Light windup | `dial-light` | `mark` | `gnomon`, upright | |
| Marks windup | `dial` | `mark-windup` | `gnomon`, upright | |
| Stop windup | `dial` | `mark` | `gnomon`, at dusk | `hands-stop` |
| Heart open | `dial` | `mark` | `gnomon` | `heart-open` on the ground |
| Beaten | `dial` | `mark` | `gnomon-broken` | `heart-open` on the ground |

The shadow, the pillars of light, the lit spots and the signals of each move are drawn by code, not here.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160 and transparent above the land, over the flat sky `#B9F5E1` of [the scene sample](../../style/coast-scene/). Each wraps left to right, so it repeats across a room; the far layer is a band and its mirror image. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles, one 60-point room tile each.
  - `ground-*` are the paving and the ashlar under it, and pick by which sides face open air, as on the [coast](../coast/README.md#scene). `ground-fill`, `ground-top` and their `-2`, `-3` variants join in any order.
  - `platform-left`, `platform`, `platform-2`, `platform-3` and `platform-right` are a one-way stone cornice, its walking surface at the tile's top; the middle three join in any order.
  - `pillar-*` are a fluted column, a wall one tile wide and solid like ground: `pillar-top` under what it carries, `pillar-foot` on the ground, and `pillar`, `pillar-2` and `pillar-3` between in any order.
  - `water-left`, `water`, `water-2`, `water-3` and `water-right` are the fountain's pool, level with the ground, its surface at the tile's top. The mirror shade's reflection is drawn by code.
- `props/ring-city.png`: the still ring city, the great ring standing over the city at its foot, for the far layer; its bottom is cut flat on the land.
- `props/fountain.png`: the still fountain, its water stopped in the air; stand the middle of its bottom 40 px below the pool's surface, in the middle of the pool, behind the play.
- `decor/`: the zone's second sub-biome and its decoration kit, described in [its README](decor/README.md).
