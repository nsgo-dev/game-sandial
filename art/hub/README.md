# Starting place

The morning Ilo wakes to after every death, from the starting place in [design.md](../../design.md), in [the style](../style/README.md) and at the game size of [Ilo's frames](../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. It lies at the coast's western edge, so the game grades it with the coast's dawn card.

- `contact.png`: every piece at 1:1, and the place staged at dawn.
- `phone.png`: the staged place around the fire at 4K, half and quarter size.

## Scene

- `scene/far.png`, `middle.png` and `near.png`: the parallax layers, 3840 × 2160, transparent above the land, over the flat sky `#B9F5E1`, each wrapping left to right like a zone's. The far layer shows the sand sea with the Great Sundial's needle on the horizon, the journey's end; the middle one the ruins of the old civilisation the place is camped in. The near layer is drawn in front of the play.
- `tiles/`: 120 px tiles named and joined as on the [coast](../zones/coast/README.md#scene): sand over the ashlar paving of the ruins. The paving's joints step 40 px per row so tiles join in any order; `ground-fill-2` and `-3` carry a crack and a carved hour mark. `platform-left`, `platform` and `platform-right` are a one-way timber beam, its walking surface at the tile's top.

## Props and characters

Everything stands on its bottom edge, cut flat there; sink it 8 px into the sand cap. Ilo and the keeper face right and left as drawn.

| Files | Canvas | What |
| --- | --- | --- |
| `props/fire-01` … `04` | 100 × 96 | The campfire where she reads the codex; the stones and logs stay, the flame changes. 120 ms each, looping |
| `props/pack.png` | 93 × 100 | The supply pack for the start options; she sleeps against it |
| `props/sundial.png` | 74 × 152 | The pedestal sundial that sets the echo tier |
| `keeper/idle-01` … `04` | 103 × 230 | The memory keeper, who takes memories for unlocks here and in every [rest passage](../passages/README.md); facing left, breathing. 300 ms each, looping |
| `ilo/asleep-01`, `02` | 125 × 185 | Ilo asleep, sitting with her back to the pack. 900 ms each, looping |
| `ilo/wake-01` … `03` | 125 × 185 | Waking: rubbing her eyes, kneeling, stretching; then her `idle`. 400, 300, 500 ms |

Ilo's frames share the pivot 52, 183, where her feet stand in `idle`, so the last waking frame hands over to `idle` in place. Put the pack's bottom-left corner 62 px left of her canvas's left edge, on the same ground line.
