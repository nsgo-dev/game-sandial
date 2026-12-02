# White Salt Flats decoration kit

Dressing that keeps the zone's continuous level from repeating, in [the style](../../../style/README.md) at the game size of [the zone's art](../README.md): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. The zone has two sub-biomes:

- `crust`: the bare salt crust with its mirror pools, the scene and tiles in [`../scene`](../scene) and [`../tiles`](../tiles).
- `saltworks`: an abandoned salt works of cut salt blocks, evaporation pans, sheds and wind pumps, the scene and tiles in this folder.

Every piece below names the sub-biome it belongs to; `both` fits either. `contact.png` shows the second sub-biome's scene and tiles with Ilo, then every piece.

## Second sub-biome

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers of `saltworks`, 3840 × 2160, transparent above the land and repeating left to right. Each lines its land up with the same layer of the zone's first scene, so it takes the same `scroll` and `drop` in `scenes.yaml`; below its drawing the land carries on in a flat fill.
- `tiles/`: the 120 px tile set, named and joined like [the first set](../README.md#scene). `ground-top-crystals` joins the `ground-top` variants in any order. `platform-left`, `platform` and `platform-right` are the one-way platform, its walking surface at the tile's top.

## Pieces

Each piece is cropped to its drawing. Its pivot, in pixels from the top left, is the middle of its foot on the line it stands on, or the top of its rope or root for one hanging.

### Small props

Stand on the walking surface of the tiles.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `props/brine-bucket.png` | `saltworks` | 87 × 110 | 44, 104 |
| `props/marker-cairn.png` | `both` | 146 × 129 | 76, 123 |
| `props/salt-blocks.png` | `saltworks` | 149 × 91 | 72, 85 |
| `props/salt-crystals.png` | `crust` | 122 × 128 | 54, 122 |
| `props/salt-rake.png` | `saltworks` | 122 × 216 | 60, 210 |
| `props/salt-sacks.png` | `saltworks` | 148 × 130 | 69, 125 |
| `props/skull.png` | `crust` | 102 × 72 | 23, 66 |
| `props/survey-stake.png` | `crust` | 86 × 196 | 10, 190 |

### Breakables

Each `<name>-broken.png` is the heap the piece leaves where it stood, at the same scale.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `breakables/barrel-broken.png` | `saltworks` | 170 × 82 | 82, 77 |
| `breakables/barrel.png` | `saltworks` | 107 × 140 | 53, 134 |
| `breakables/cart-broken.png` | `saltworks` | 205 × 85 | 104, 80 |
| `breakables/cart.png` | `saltworks` | 200 × 132 | 41, 126 |
| `breakables/crystal-broken.png` | `crust` | 179 × 94 | 64, 89 |
| `breakables/crystal.png` | `crust` | 114 × 176 | 56, 170 |

### Foreground

Drawn in front of the play, larger than life, so they pass between the camera and Ilo. Most rise from the bottom of the screen; those marked hanging come down from its top.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `foreground/crystal-spire.png` | `crust` | 468 × 1273 | 234, 1267 |
| `foreground/dead-tree.png` | `crust` | 466 × 1078 | 190, 1072 |
| `foreground/pulley-rope.png` | `saltworks` | 142 × 889 | 64, 5 (hanging) |
| `foreground/sluice-post.png` | `saltworks` | 512 × 1274 | 256, 1269 |

### Landmarks

For the far and middle layers, in pale haze fills with lighter lines, standing on their base line like the props of `scenes.yaml`.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `landmarks/beacon.png` | `crust` | 1058 × 566 | 528, 560 |
| `landmarks/mirage-mesa.png` | `crust` | 1352 × 158 | 580, 152 |
| `landmarks/salt-shed.png` | `saltworks` | 1260 × 352 | 630, 347 |
| `landmarks/windpump.png` | `saltworks` | 960 × 553 | 480, 547 |
