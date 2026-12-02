# Ilo

The protagonist's look, chosen through #30 from three options: a young salvager of about seventeen with an older sister's calm. Every frame of her in [docs/art-assets.md](../../../docs/art-assets.md) follows it.

## Look

- Short brown bob with one longer lock, and brass goggles pushed up on her head.
- Terracotta cropped jacket over a cream high-collar top, olive cargo trousers and tall laced boots.
- A salvaged brass gauntlet with a large round pauldron on her left arm only; the right hand wears a fingerless glove.
- A rope coil over the right shoulder and a tool-frame backpack with two grey-teal canisters.
- The salvage knife, a notched fragment of an ancient machine blade, sheathed on the right hip.
- A brass ring sundial on a cord: the echo of time she carries.

The pauldron, the goggles and the backpack are what make her small silhouette hers. Facing right, the gauntlet is on her far side, so poses should bring that arm forward where they can, as the knife stance does.

## Files

- `look.png`: the chosen option sheet.
- `sample.png`: front, side, back and idle at 1:1 on a 3840 × 2160 sheet, with the base-palette colors she uses.
- `knife-sample.png`: the stance with the drawn salvage knife, and both poses on the coast scene at 4K, phone and quarter-tier size, in color and as silhouettes.
- `front.png`, `side.png`, `back.png`, `idle.png`, `knife-ready.png`: the same figures as transparent PNG.
- `frames/`: the animation frames at game size, one transparent PNG per frame named `<animation>-<frame>.png`.
- `frames.png`: every animation side by side at 1:1; `frames-phone.png`: a key frame of each on the coast scene at 4K, phone and quarter-tier size, in color and as silhouettes.

## Drawing her in game

In game she stands about 176 px tall at 4K: an 84-point body plus hair and goggles. The samples are reference drawings about eight times that size, so scaling them down thins their lines to under 1 px. Animation frames are drawn at game size with the 3 to 4 px line of [the style](../../style/README.md), dropping detail that size cannot carry, such as boot laces, rope strands and rivets, and keeping the bob, goggles, pauldron, backpack and knife.

## Animation frames

She faces right in every frame; the game mirrors her to face left. The movement frames show her empty-handed with the knife sheathed, and each weapon appears only in its own attack and skill frames. Thrown blades, arrows, sparks and dust are separate assets, and wind-ups are signalled by code, so the frames carry none of them.

All frames of an animation share one canvas and one pivot, given in pixels from the top left: at the line her feet stand on for grounded animations, and at her hips for the air strikes. Timings follow the windup, active and interval times in `data/weapons.yaml` and `data/player.yaml`; "hold" keeps the frame until the state ends, such as the fall of a jump. The game reads this table from `data/animations.yaml`, so a change here goes there too.

| Animation | Canvas | Pivot | Frame times (ms) |
| --- | --- | --- | --- |
| `idle` | 66 × 180 | 33, 178 | 200, 200, 200, 200, looping |
| `run` | 106 × 174 | 55, 171 | 80 each of 6, looping |
| `jump-takeoff` | 98 × 202 | 47, 198 | 50, 50 |
| `jump-air` | 98 × 202 | 47, 198 | hold while rising, hold while falling |
| `jump-land` | 98 × 202 | 47, 198 | 60, 80 |
| `dash` | 158 × 144 | 80, 140 | 30, 40, 40, 90 |
| `hurt` | 96 × 166 | 55, 162 | 60, 100, 100 |
| `death` | 146 × 164 | 85, 161 | 80, 100, 120, 120, 150, hold |
| `knife-attack1` | 144 × 154 | 57, 151 | 70, 70, 110 |
| `knife-attack2` | 140 × 162 | 64, 159 | 70, 70, 110 |
| `knife-attack3` | 164 × 174 | 78, 170 | 70, 70, 110, 200 |
| `knife-up` | 118 × 200 | 59, 197 | 70, 70, 110 |
| `knife-down` | 112 × 158 | 57, 87 | 70, 70, 110 |
| `knife-boomerang` | 124 × 174 | 61, 169 | 60, 80, hold until landing, 120 |
| `pole-attack` | 194 × 170 | 71, 166 | 75, 75, 80, 220 |
| `pole-up` | 96 × 232 | 42, 229 | 150, 80, 220 |
| `pole-down` | 94 × 224 | 40, 113 | 150, 80, 220 |
| `pole-vault` | 150 × 228 | 71, 224 | 80, 100, 120, 150, hold until landing, 200 |
| `bow-attack` | 122 × 192 | 40, 187 | 60, 60, 180 |
| `bow-up` | 120 × 204 | 49, 202 | 60, 60, 180 |
| `bow-down` | 104 × 156 | 36, 80 | 60, 60, 180 |
| `bow-charge` | 120 × 184 | 47, 179 | 150, 200, hold until release |
| `bow-release` | 120 × 184 | 47, 179 | 50, 200 |
