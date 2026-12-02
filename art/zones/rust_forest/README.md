# Rust Forest

Zone 4's art, from the zone in [design.md](../../../design.md) and the list in [docs/art-assets.md](../../../docs/art-assets.md), in [the style](../../style/README.md) and at the game size of [Ilo's frames](../../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line. Colors are the neutral base colors; the game grades the screen by time of day.

- `contact.png`: everything side by side, 1:1 unless marked.
- `phone.png`: a key frame of every enemy animation and every Canopy pose on the scene beside Ilo, at 4K, phone and quarter-tier size, in color and as silhouettes.

## Enemies

`enemies/<enemy>/<animation>-<frame>.png`. They face right; the game mirrors them. All frames of an animation share one canvas and one pivot, given in pixels from the top left at the line they stand on. Windups are signalled by code, so the frames show only the pose.

- The swarm machine is the smallest enemy and comes in packs; the brood mother and the Canopy's scatter call the same machine.
- The ambusher lies disguised as a heap of wreck in `hide-01`; `hide-02` opens its eye just before it rises, and `emerge` bursts it up out of the heap into its stance.
- The spore cap's `attack` puffs its spores out round the cap. The fog it leaves when it dies is `props/spore-fog-*`.
- The vine mech's `attack` lashes its vines out. `hold` leans back pulling on them while it holds the hero, whom the game draws inside them with the vines over it; `break` is the vines torn apart when the hero breaks free.
- The brood mother never walks: its `move` breathes in place. Its `attack` heaves up and slams the ground; `summon` opens its hatches for its swarm to crawl out.

Times follow `windup` and `recover` in `data/enemies.yaml`; "hold" keeps the frame until the state ends.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `swarm-mech/move` | 137 × 95 | 62, 93 | 80 each of 4, looping |
| `swarm-mech/windup` | 136 × 100 | 63, 98 | 200, hold |
| `swarm-mech/attack` | 201 × 97 | 61, 95 | 60, 120, hold through recover |
| `swarm-mech/hurt` | 165 × 107 | 60, 105 | 60, 100 |
| `swarm-mech/death` | 174 × 107 | 70, 105 | 80, 100, 120, hold |
| `ambusher/hide` | 250 × 104 | 118, 102 | hold while hidden, 200 before it rises |
| `ambusher/emerge` | 265 × 170 | 105, 168 | 80, 100, 120 |
| `ambusher/move` | 239 × 154 | 103, 152 | 120 each of 4, looping |
| `ambusher/windup` | 257 × 175 | 71, 173 | 350, hold |
| `ambusher/attack` | 323 × 158 | 166, 156 | 60, 140, hold through recover |
| `ambusher/hurt` | 316 × 166 | 110, 164 | 80, 120 |
| `ambusher/death` | 271 × 175 | 134, 173 | 120, 140, 160, hold |
| `spore-cap/move` | 197 × 185 | 93, 183 | 180 each of 4, looping |
| `spore-cap/windup` | 217 × 201 | 96, 199 | 400, hold |
| `spore-cap/attack` | 228 × 184 | 104, 182 | 100, 300, hold through recover |
| `spore-cap/hurt` | 213 × 179 | 122, 177 | 80, 140 |
| `spore-cap/death` | 212 × 182 | 105, 180 | 140, 160, 180, hold |
| `vine-mech/move` | 409 × 279 | 156, 277 | 160 each of 4, looping |
| `vine-mech/windup` | 339 × 286 | 215, 284 | 500, hold |
| `vine-mech/attack` | 460 × 279 | 102, 277 | 80, 200, hold through recover |
| `vine-mech/hold` | 428 × 279 | 163, 277 | 250 each of 2, looping while it holds |
| `vine-mech/break` | 313 × 279 | 134, 277 | 120, hold through recover |
| `vine-mech/hurt` | 334 × 280 | 100, 278 | 80, 140 |
| `vine-mech/death` | 304 × 282 | 147, 280 | 120, 140, 160, hold |
| `brood-mother/move` | 411 × 269 | 207, 267 | 250 each of 4, looping |
| `brood-mother/windup` | 424 × 274 | 203, 272 | 600, hold |
| `brood-mother/attack` | 466 × 289 | 229, 287 | 80, 200, hold through recover |
| `brood-mother/hurt` | 409 × 229 | 204, 227 | 80, 140 |
| `brood-mother/death` | 444 × 284 | 202, 282 | 140, 160, 200, hold |
| `brood-mother/summon` | 410 × 232 | 204, 230 | 200, 400, 300 |

## Canopy

`boss/` holds the parts, which code moves, seen from the front. Each part is drawn with the middle of its bottom on a point given in px from the trunk's middle, y up from the ground. The roots stand on the ground and the trunk on them, its bottom 220 px up; the canopy spreads over the trunk with its bottom 900 px up, and the crown, the hurtbox, hangs in the gap under it with its bottom `aloft` (960 px) up.

| Part | What it is |
| --- | --- |
| `trunk.png` | Five wrecks stacked into the trunk, cut flat under the canopy |
| `roots.png` | The roots at rest |
| `roots-windup.png` | Dug in and heaving: the windup of the roots |
| `canopy.png` | The crown of pipe limbs and plate leaves at rest |
| `canopy-sweep.png` | Both sides of limbs swung up high: the windup of the sweep |
| `canopy-scatter.png` | Leaf plates lifted on swarm machines clinging under them: the windup of the scatter |
| `crown.png` | The knot of plate round its heart, shut |
| `crown-droop.png` | Sagged open on its glowing heart: the window after a sweep |
| `trunk-split.png` | The trunk with its canopy torn off, after the split |
| `roots-walk-01`, `-02` | The split trunk's roots stepping, one half lifted then the other |
| `claw.png`, `claw-windup.png`, `claw-swoop.png`, `claw-broken.png` | A claw in flight, rearing to swoop, swooping and fallen; they face right and the game mirrors them |
| `crown-fallen.png` | The crown dropped and broken open, its heart showing: exposed once both claws are down |
| `branch.png` | The branch the sweep lashes along the ground, facing right |
| `root-spike-rising.png`, `root-spike.png` | A root breaking through, then stabbing up to its full 440 px |

| Pose | Roots | Trunk | Canopy | Crown |
| --- | --- | --- | --- | --- |
| Idle | `roots` | `trunk` | `canopy` | `crown`, aloft |
| Sweep windup | `roots` | `trunk` | `canopy-sweep` | `crown`, aloft |
| Scatter windup | `roots` | `trunk` | `canopy-scatter` | `crown`, aloft |
| Roots windup | `roots-windup` | `trunk` | `canopy` | `crown`, aloft |
| Droop | `roots` | `trunk` | `canopy` | `crown-droop` on the ground |
| Split | `roots-walk-*` while it walks, 400 each | `trunk-split` | none | `crown`, aloft |
| Exposed | `roots` | `trunk-split` | none | `crown-fallen` on the ground |

The roots, the scatter's landing spots and the branch's path are marked by code, not drawn here.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160 and transparent above the land, over the flat sky `#B9F5E1` of [the scene sample](../../style/coast-scene/). Each wraps left to right, so it repeats across a room; the far layer is a band and its mirror image. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles, one 60-point room tile each.
  - `ground-*` are the rusty earth and the moss on it, and pick by which sides face open air, as on the [coast](../coast/README.md#scene). `ground-fill`, `ground-top` and their `-2`, `-3` variants join in any order, as `ground-top-tuft` does.
  - `platform-left`, `platform`, `platform-2`, `platform-3` and `platform-right` are a wreck tree's branch, a one-way girder with its walking surface at the tile's top; the middle three join in any order. `platform-joint` goes over the trunk and carries the branch on its collar.
  - `wreck-*` are a wreck tree's trunk, solid like ground: `wreck-top` under the branch, `wreck-foot` on the ground, and `wreck`, `wreck-2` and `wreck-3` between in any order.
  - `vine-top` hangs under the branch, `vine` and `vine-2` repeat down, and `vine-end` is the lowest tile.
- `props/spore-fog-01.png` to `03`: the spore fog over its 600 px wide box, bottom on the ground, looping about 400 ms each as it drifts; the game fades it as it thins.
- `decor/`: the zone's second sub-biome and its decoration kit, described in [its README](decor/README.md).
