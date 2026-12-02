# Wind-sand Coast decoration kit

Dressing that keeps the zone's continuous level from repeating, in [the style](../../../style/README.md) at the game size of [the zone's art](../README.md): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. The zone has two sub-biomes:

- `dunes`: the sand dunes with their stranded ships, the scene and tiles in [`../scene`](../scene) and [`../tiles`](../tiles).
- `seabed`: a dried seabed of cracked grey mud, bleached coral and lost anchors, the scene and tiles in this folder.

Every piece below names the sub-biome it belongs to; `both` fits either. `contact.png` shows the second sub-biome's scene and tiles with Ilo, then every piece.

## Second sub-biome

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers of `seabed`, 3840 × 2160, transparent above the land and repeating left to right. Each lines its land up with the same layer of the zone's first scene, so it takes the same `scroll` and `drop` in `scenes.yaml`; below its drawing the land carries on in a flat fill.
- `tiles/`: the 120 px tile set, named and joined like [the first set](../README.md#scene). `ground-top-coral` joins the `ground-top` variants in any order. `platform-left`, `platform` and `platform-right` are the one-way platform, its walking surface at the tile's top.

## Pieces

Each piece is cropped to its drawing. Its pivot, in pixels from the top left, is the middle of its foot on the line it stands on, or the top of its rope or root for one hanging.

### Small props

Stand on the walking surface of the tiles.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `props/amphora.png` | `dunes` | 122 × 89 | 60, 83 |
| `props/anchor.png` | `seabed` | 161 × 168 | 80, 162 |
| `props/barnacle-rock.png` | `seabed` | 150 × 116 | 72, 110 |
| `props/chain-coil.png` | `seabed` | 150 × 84 | 82, 78 |
| `props/conch.png` | `both` | 84 × 56 | 50, 50 |
| `props/coral.png` | `seabed` | 150 × 125 | 66, 119 |
| `props/dune-grass.png` | `dunes` | 106 × 85 | 53, 79 |
| `props/oar.png` | `dunes` | 179 × 79 | 28, 74 |

### Breakables

Each `<name>-broken.png` is the heap the piece leaves where it stood, at the same scale.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `breakables/coral-heap-broken.png` | `seabed` | 167 × 74 | 82, 68 |
| `breakables/coral-heap.png` | `seabed` | 152 × 107 | 76, 101 |
| `breakables/crate-broken.png` | `dunes` | 185 × 88 | 92, 82 |
| `breakables/crate.png` | `dunes` | 150 × 144 | 69, 138 |
| `breakables/urn-broken.png` | `both` | 137 × 74 | 62, 68 |
| `breakables/urn.png` | `both` | 84 × 132 | 42, 126 |

### Foreground

Drawn in front of the play, larger than life, so they pass between the camera and Ilo. Most rise from the bottom of the screen; those marked hanging come down from its top.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `foreground/coral-arch.png` | `seabed` | 458 × 1178 | 197, 1172 |
| `foreground/grass-clump.png` | `dunes` | 318 × 684 | 145, 679 |
| `foreground/jawbone.png` | `seabed` | 591 × 1178 | 294, 1172 |
| `foreground/wreck-rib.png` | `dunes` | 520 × 1274 | 160, 1269 |

### Landmarks

For the far and middle layers, in pale haze fills with lighter lines, standing on their base line like the props of `scenes.yaml`.

| File | Sub-biome | Canvas | Pivot |
| --- | --- | --- | --- |
| `landmarks/breakwater.png` | `dunes` | 1151 × 361 | 575, 355 |
| `landmarks/galleon.png` | `dunes` | 1350 × 597 | 674, 591 |
| `landmarks/reef-mesa.png` | `seabed` | 1360 × 266 | 680, 261 |
| `landmarks/sea-stack.png` | `seabed` | 1062 × 589 | 530, 583 |
