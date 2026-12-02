# Rust Forest decoration kit

Dressing that keeps the zone's continuous level from repeating, in [the style](../../../style/README.md) at the game size of [the zone's art](../README.md): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. The zone has two sub-biomes:

- `wreck-grove`: the grove of wreck trees and vines, the scene and tiles in [`../scene`](../scene) and [`../tiles`](../tiles).
- `fungal-hollow`: a damp hollow of giant mushrooms, roots and mossy pipes, the scene and tiles in this folder.

Every piece below names the sub-biome it belongs to; `both` fits either. `contact.png` shows the second sub-biome's scene and tiles with Ilo, then every piece.

## Second sub-biome

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers of `fungal-hollow`, 3840 × 2160, transparent above the land and repeating left to right. Each lines its land up with the same layer of the zone's first scene, so it takes the same `scroll` and `drop` in `scenes.yaml`; below its drawing the land carries on in a flat fill.
- `tiles/`: the 120 px tile set, named and joined like [the first set](../README.md#scene). `ground-top-mushrooms` joins the `ground-top` variants in any order. `platform-left`, `platform` and `platform-right` are the one-way platform, its walking surface at the tile's top.

## Pieces

Each piece is cropped to its drawing. Its pivot, in pixels from the top left, is the middle of its foot on the line it stands on, or the top of its rope or root for one hanging.

### Small props

Stand on the walking surface of the tiles.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `props/bolts.png` | `wreck-grove` | 94 × 63 | 44, 57 |
| `props/fern.png` | `both` | 132 × 95 | 62, 89 |
| `props/gear.png` | `wreck-grove` | 140 × 94 | 64, 88 |
| `props/mushrooms.png` | `fungal-hollow` | 108 × 110 | 56, 104 |
| `props/robot-head.png` | `wreck-grove` | 140 × 111 | 73, 106 |
| `props/root-pipe.png` | `fungal-hollow` | 178 × 150 | 84, 144 |
| `props/toadstool.png` | `fungal-hollow` | 173 × 178 | 82, 172 |
| `props/valve.png` | `wreck-grove` | 150 × 135 | 75, 129 |

### Breakables

Each `<name>-broken.png` is the heap the piece leaves where it stood, at the same scale.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `breakables/drum-broken.png` | `wreck-grove` | 162 × 90 | 88, 85 |
| `breakables/drum.png` | `wreck-grove` | 112 × 150 | 56, 144 |
| `breakables/pod-broken.png` | `fungal-hollow` | 167 × 97 | 80, 92 |
| `breakables/pod.png` | `fungal-hollow` | 130 × 151 | 64, 145 |
| `breakables/vine-crate-broken.png` | `wreck-grove` | 180 × 91 | 88, 85 |
| `breakables/vine-crate.png` | `wreck-grove` | 150 × 137 | 74, 131 |

### Foreground

Drawn in front of the play, larger than life, so they pass between the camera and Ilo. Most rise from the bottom of the screen; those marked hanging come down from its top.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `foreground/girder.png` | `wreck-grove` | 229 × 1276 | 122, 1270 |
| `foreground/mushroom-stalk.png` | `fungal-hollow` | 667 × 1274 | 317, 1269 |
| `foreground/root-curtain.png` | `fungal-hollow` | 389 × 982 | 302, 5 (hanging) |
| `foreground/vine-curtain.png` | `wreck-grove` | 386 × 982 | 113, 5 (hanging) |

### Landmarks

For the far and middle layers, in pale haze fills with lighter lines, standing on their base line like the props of `scenes.yaml`.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `landmarks/fallen-giant.png` | `wreck-grove` | 1460 × 651 | 730, 645 |
| `landmarks/mushroom-tree.png` | `fungal-hollow` | 1150 × 1036 | 581, 1030 |
| `landmarks/root-arch.png` | `fungal-hollow` | 1363 × 754 | 680, 748 |
| `landmarks/smokestack.png` | `wreck-grove` | 1080 × 1142 | 540, 1136 |
