# Canyon City decoration kit

Dressing that keeps the zone's continuous level from repeating, in [the style](../../../style/README.md) at the game size of [the zone's art](../README.md): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. The zone has two sub-biomes:

- `dwellings`: the cliff dwellings with their rope bridges, the scene and tiles in [`../scene`](../scene) and [`../tiles`](../tiles).
- `waterworks`: the old waterworks: dressed stone, aqueducts, cisterns and waterwheels, the scene and tiles in this folder.

Every piece below names the sub-biome it belongs to; `both` fits either. `contact.png` shows the second sub-biome's scene and tiles with Ilo, then every piece.

## Second sub-biome

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers of `waterworks`, 3840 × 2160, transparent above the land and repeating left to right. Each lines its land up with the same layer of the zone's first scene, so it takes the same `scroll` and `drop` in `scenes.yaml`; below its drawing the land carries on in a flat fill.
- `tiles/`: the 120 px tile set, named and joined like [the first set](../README.md#scene). `ground-top-moss` joins the `ground-top` variants in any order. `platform-left`, `platform` and `platform-right` are the one-way platform, its walking surface at the tile's top.

## Pieces

Each piece is cropped to its drawing. Its pivot, in pixels from the top left, is the middle of its foot on the line it stands on, or the top of its rope or root for one hanging.

### Small props

Stand on the walking surface of the tiles.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `props/bollard.png` | `waterworks` | 76 × 112 | 38, 106 |
| `props/cactus-pot.png` | `dwellings` | 77 × 129 | 38, 123 |
| `props/fruit-basket.png` | `dwellings` | 102 × 78 | 48, 73 |
| `props/lantern-post.png` | `dwellings` | 146 × 214 | 25, 208 |
| `props/rope-hook.png` | `both` | 122 × 92 | 102, 86 |
| `props/spout.png` | `waterworks` | 116 × 130 | 58, 124 |
| `props/valve-wheel.png` | `waterworks` | 107 × 130 | 53, 124 |
| `props/water-jar.png` | `both` | 101 × 110 | 50, 104 |

### Breakables

Each `<name>-broken.png` is the heap the piece leaves where it stood, at the same scale.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `breakables/barrel-broken.png` | `waterworks` | 154 × 70 | 74, 64 |
| `breakables/barrel.png` | `waterworks` | 113 × 140 | 56, 134 |
| `breakables/crates-broken.png` | `dwellings` | 200 × 90 | 93, 85 |
| `breakables/crates.png` | `dwellings` | 159 × 168 | 75, 162 |
| `breakables/jar-broken.png` | `dwellings` | 164 × 85 | 84, 80 |
| `breakables/jar.png` | `dwellings` | 117 × 150 | 58, 144 |

### Foreground

Drawn in front of the play, larger than life, so they pass between the camera and Ilo. Most rise from the bottom of the screen; those marked hanging come down from its top.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `foreground/aqueduct-pier.png` | `waterworks` | 819 × 1264 | 247, 1258 |
| `foreground/banners.png` | `dwellings` | 866 × 702 | 426, 5 (hanging) |
| `foreground/rock-edge.png` | `both` | 795 × 1264 | 397, 1258 |
| `foreground/waterwheel.png` | `waterworks` | 1064 × 636 | 536, 630 |

### Landmarks

For the far and middle layers, in pale haze fills with lighter lines, standing on their base line like the props of `scenes.yaml`.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `landmarks/aqueduct.png` | `waterworks` | 1462 × 580 | 720, 574 |
| `landmarks/bell-tower.png` | `dwellings` | 1073 × 413 | 536, 408 |
| `landmarks/cliff-stair.png` | `dwellings` | 1267 × 640 | 632, 634 |
| `landmarks/dam.png` | `waterworks` | 1268 × 514 | 634, 509 |
