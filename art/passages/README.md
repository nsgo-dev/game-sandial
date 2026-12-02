# Rest passages

The safe walk after each zone boss, from the passages in [design.md](../../design.md), in [the style](../style/README.md) at 3840 × 2160 with neutral base colors. The game moves the grade from the zone's dusk to the next zone's dawn as Ilo walks through.

One folder per zone boundary, each named from the zone left to the zone ahead: `coast-salt-flats`, `salt-flats-canyon-city`, `canyon-city-rust-forest` and `rust-forest-center`. Each holds `far.png`, `middle.png` and `near.png`, parallax layers that wrap left to right, transparent above the land, over the flat sky `#B9F5E1`, set up as a zone's in `data/scenes.yaml`.

- `far` is the zone ahead seen from a distance: the salt pillars and mirror pools, the carved canyon city and its rope bridge, the rust forest's machine trees, and the ring city under the Great Sundial's needle.
- `middle` is the ground between the two: sand thinning into salt crust, salt ending on red rock, the canyon's mouth opening onto the first rust saplings, the last rust trees over broken marble.
- `near` is drawn in front of the play.

Passages walk on the ground tiles of the zone they leave. The memory keeper is the [starting place's](../hub/README.md#props-and-characters).

`contact.png` shows each passage at 1:4, neutral and through its dawn card, with Ilo and the keeper.
