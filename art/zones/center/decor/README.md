# Continent Center decoration kit

Dressing that keeps the zone's continuous level from repeating, in [the style](../../../style/README.md) at the game size of [the zone's art](../README.md): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. The zone has two sub-biomes:

- `ring-ruins`: the white and gold ruins of the ring city, the scene and tiles in [`../scene`](../scene) and [`../tiles`](../tiles).
- `gear-halls`: the halls of stopped brass clockwork under the ring city, the scene and tiles in this folder.

Every piece below names the sub-biome it belongs to; `both` fits either. `contact.png` shows the second sub-biome's scene and tiles with Ilo, then every piece.

## Second sub-biome

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers of `gear-halls`, 3840 × 2160, transparent above the land and repeating left to right. Each lines its land up with the same layer of the zone's first scene, so it takes the same `scroll` and `drop` in `scenes.yaml`; below its drawing the land carries on in a flat fill.
- `tiles/`: the 120 px tile set, named and joined like [the first set](../README.md#scene). `ground-top-gear` joins the `ground-top` variants in any order. `platform-left`, `platform` and `platform-right` are the one-way platform, its walking surface at the tile's top.

## Pieces

Each piece is cropped to its drawing. Its pivot, in pixels from the top left, is the middle of its foot on the line it stands on, or the top of its rope or root for one hanging.

### Small props

Stand on the walking surface of the tiles.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `props/bench.png` | `ring-ruins` | 178 × 109 | 88, 104 |
| `props/column-drum.png` | `ring-ruins` | 148 × 125 | 73, 120 |
| `props/gear-stack.png` | `gear-halls` | 140 × 108 | 72, 103 |
| `props/hourglass.png` | `gear-halls` | 95 × 150 | 47, 144 |
| `props/lamp.png` | `gear-halls` | 100 × 178 | 50, 172 |
| `props/pendulum-weight.png` | `gear-halls` | 123 × 130 | 38, 124 |
| `props/statue-head.png` | `ring-ruins` | 140 × 120 | 56, 114 |
| `props/sun-disc.png` | `ring-ruins` | 117 × 130 | 64, 124 |

### Breakables

Each `<name>-broken.png` is the heap the piece leaves where it stood, at the same scale.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `breakables/clock-case-broken.png` | `gear-halls` | 153 × 82 | 76, 76 |
| `breakables/clock-case.png` | `gear-halls` | 78 × 202 | 38, 196 |
| `breakables/pedestal-broken.png` | `gear-halls` | 131 × 69 | 65, 63 |
| `breakables/pedestal.png` | `gear-halls` | 85 × 162 | 43, 157 |
| `breakables/urn-broken.png` | `ring-ruins` | 136 × 69 | 68, 64 |
| `breakables/urn.png` | `ring-ruins` | 86 × 152 | 44, 146 |

### Foreground

Drawn in front of the play, larger than life, so they pass between the camera and Ilo. Most rise from the bottom of the screen; those marked hanging come down from its top.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `foreground/arch-fragment.png` | `ring-ruins` | 464 × 1078 | 198, 1072 |
| `foreground/column.png` | `ring-ruins` | 334 × 1276 | 166, 1270 |
| `foreground/great-gear.png` | `gear-halls` | 1158 × 661 | 578, 656 |
| `foreground/pendulum.png` | `gear-halls` | 253 × 1082 | 129, 5 (hanging) |

### Landmarks

For the far and middle layers, in pale haze fills with lighter lines, standing on their base line like the props of `scenes.yaml`.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `landmarks/clock-tower.png` | `ring-ruins` | 1155 × 1043 | 578, 1037 |
| `landmarks/gear-wall.png` | `gear-halls` | 1359 × 628 | 678, 622 |
| `landmarks/obelisk.png` | `ring-ruins` | 1064 × 844 | 532, 839 |
| `landmarks/orrery.png` | `gear-halls` | 1160 × 777 | 580, 772 |
