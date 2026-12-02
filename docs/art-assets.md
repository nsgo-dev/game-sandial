# Art assets

What the art team delivers for the first release, in the order development needs it. The world, zones, enemies and bosses are described in [design.md](../design.md). Development uses placeholder art drawn by code until each asset arrives, so no asset blocks code.

## Style and format

- Clean-line style: every object has a thin black outline of one uniform width, large flat color fills, at most one shadow band, and detail drawn as lines. Line width, base palette and time-of-day cards are fixed in [art/style](../art/style/README.md).
- Draw in neutral base colors. The game tints the whole screen by time of day, so never paint dawn or dusk into an asset.
- Draw at two pixels per game point, a 3840 × 2160 image for the 1920 × 1080 canvas; the camera shows 1280 × 720 game points, so in play a game point covers 1.5 times the pixels it would on the canvas. Lower-resolution tiers are built from these sources, so every line must hold up when scaled down to a quarter.
- Deliver transparent PNG, one file per animation frame or per part. Bosses come in separate parts so moves can be animated in code.
- Every character's attack wind-up and every danger zone are signalled by code (outline color flash, hatched fill), not drawn into frames.

## 1. Style sign-off

| Asset | Notes |
| --- | --- |
| Outline width spec | One width for characters and props, shown at 4K and at a quarter size |
| Base palette | The neutral colors all assets use |
| Time-of-day color cards | Dawn to dusk for each of the five zones, dusk to night for the center |
| Protagonist sample | Ilo's chosen look, three views, idle and the salvage knife, in [art/characters/ilo](../art/characters/ilo/README.md) |
| Scene sample | One wind-sand coast screen with all three parallax layers |

## 2. Protagonist

- Ilo, in the look of [art/characters/ilo](../art/characters/ilo/README.md), drawn at game size: idle, run, jump (take-off, air, landing), dash, hurt, death.
- Attack, up strike, air down strike and skill animations for each of the six weapons: salvage knife, survey pole, longbow, wreck hammer, hook chain, gnomon blade. They are in [art/characters/ilo/frames](../art/characters/ilo/README.md#animation-frames).

## 3. Weapons and projectiles

- Six weapon icons.
- Boomerang knife, arrow, piercing arrow, shockwave, flying hook and chain, gnomon afterimage.

The icons are in [art/ui](../art/ui/README.md#icons), the projectiles and afterimage in [art/common](../art/common/README.md).

## 4. Enemies

- 21 enemies, each with move, wind-up, attack, hurt and death. The design lists them by zone; zone 1's are in [art/zones/coast](../art/zones/coast/README.md), zone 2's in [art/zones/salt_flats](../art/zones/salt_flats/README.md), zone 3's in [art/zones/canyon_city](../art/zones/canyon_city/README.md), zone 4's in [art/zones/rust_forest](../art/zones/rust_forest/README.md) and zone 5's in [art/zones/center](../art/zones/center/README.md).
- Enhanced versions for the continent's center: parts laid over the earlier frames, in [art/zones/center](../art/zones/center/README.md#enhanced-enemies).
- Time-stalled figures and the gatekeeper elite.

## 5. Bosses

- Tide Bell, Surveyor, Gate, Canopy (including its split form), Great Sundial (dawn, noon and dusk phases).
- Delivered in parts, with the wind-up pose of each move. The Tide Bell is in [art/zones/coast](../art/zones/coast/README.md#tide-bell), the Surveyor in [art/zones/salt_flats](../art/zones/salt_flats/README.md#surveyor), the Gate (Floodgate) in [art/zones/canyon_city](../art/zones/canyon_city/README.md#floodgate), the Canopy in [art/zones/rust_forest](../art/zones/rust_forest/README.md#canopy) and the Great Sundial in [art/zones/center](../art/zones/center/README.md#great-sundial).

## 6. Scenes, per zone

The wind-sand coast's are in [art/zones/coast](../art/zones/coast/README.md#scene), the white salt flats' in [art/zones/salt_flats](../art/zones/salt_flats/README.md#scene), the canyon city's in [art/zones/canyon_city](../art/zones/canyon_city/README.md#scene), the rust forest's in [art/zones/rust_forest](../art/zones/rust_forest/README.md#scene) and the continent center's in [art/zones/center](../art/zones/center/README.md#scene).

- Far, middle and near parallax layers.
- Tile set for ground, walls and one-way platforms.
- Signature props: ship wrecks; salt pillars and water mirrors; rope bridges and baskets; wreck trees and vines; the ring city.
- Hazards: collapsing ground, quicksand, spore fog.
- A decoration kit per zone in its `decor/` folder: a second sub-biome (tiles and parallax layers), foreground pieces, background landmarks, small props and breakables, so a continuous level never repeats.

## 7. Rooms and characters

- Shop, camp, chest, challenge gate, branch markers on the route.
- Event characters and the faint figures of the old civilization.

The faint figures are with the [Great Sundial](../art/zones/center/README.md#great-sundial), the rest in [art/common](../art/common/README.md#rooms), the route markers in [art/ui](../art/ui/README.md#icons).

## 8. Status effects

- Hit spark, slow, rust stacks, salt shell, quicksand, sandstorm, poison fog.

They are in [art/common](../art/common/README.md#effects).

## 9. Interface

- Health bar, skill cooldown, six tag icons with progress, 60 relic icons, parts and memories icons.
- Touch stick and four buttons (attack, jump, dodge, skill).
- Relic choice cards, shop, route map, results and death review, codex, main menu, pause and settings.

They are in [art/ui](../art/ui/README.md).

## 10. Starting place, passages and logo

- The starting place at dawn: parallax layers, tiles, the fire, the pack, the sundial, the memory keeper, and Ilo asleep and waking, in [art/hub](../art/hub/README.md).
- A rest passage at each zone boundary, showing the next zone in the distance, in [art/passages](../art/passages/README.md).
- The 沙晷 / Sandial logo, in [art/ui](../art/ui/README.md#logo).

## 11. Store

- App icon and store screenshots, made near release.
