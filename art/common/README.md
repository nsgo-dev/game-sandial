# Common art

The world art no single zone owns, from the list in [docs/art-assets.md](../../docs/art-assets.md), in [the style](../style/README.md) and at the game size of [Ilo's frames](../characters/ilo/README.md#animation-frames): 3840 × 2160, two pixels per game point, a 3 to 4 px ink line, neutral base colors. Everything faces or leans right; the game mirrors it.

`contact.png` shows every piece at 1:1 and the rooms beside Ilo on the coast scene.

## Projectiles

| File | Use |
| --- | --- |
| `boomerang-01` … `04` | The thrown salvage knife, a quarter turn apart, played in order for its spin; centred |
| `arrow`, `piercing-arrow` | Pointing right along their middle line, the tip at the right edge |
| `hook` | The hook chain's flying hook, pointing right; the chain joins its ring at 6, 27 |
| `chain` | Two links of the chain from her hand to the hook, repeating every 40 px along x |
| `shockwave-01`, `02` | The wreck hammer's ground slam wave, rising then breaking; it stands on its bottom edge |

## Effects

Centred on what they mark unless noted.

| File | Use |
| --- | --- |
| `hit-spark-01` … `03` | A hit landing, played once |
| `dust-01` … `03` | Dust kicked up on landing or a dash, standing on its bottom edge |
| `afterimage/` | The gnomon blade's afterimage: its attack, up and down frames in pale teal, on the same canvases and pivots as Ilo's; the game fades them |
| `slow` | A slowed enemy's badge, over its health bar |
| `rust-stack` | One rust stack, drawn once per stack in a row over the health bar |
| `salt-shell` | The salt shell around Ilo, over her body, hollow in the middle |
| `quicksand` | A quicksand pit, its oval centred on the ground line |
| `sandstorm` | A sandstorm patch, scrolled and faded by the game |
| `poison-fog` | A cloud of spore fog; the game fades and overlaps several |

## Rooms

Props stand on their bottom edge, cut flat there, and are sized against Ilo's 176 px.

- `shop`: the salvage trader's stall, the trader behind the counter.
- `camp`: the lean-to and campfire.
- `chest`, `chest-open`: the side-branch chest, on one canvas so they swap in place.
- `challenge-gate`, `challenge-gate-open`: the gate barred and raised, on one canvas.
- `events/`: one figure for each event in `data/events.yaml`, named after its id: the wandering tinker, the half-buried stele and the abandoned shed.
