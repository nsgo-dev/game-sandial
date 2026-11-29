# Art style

The clean-line style every asset follows, in the manner of ligne claire comic albums (in games: Sable, Chants of Sennaar). Signed off through #14; the protagonist sample waits until Ilo's look is decided.

## Line

- One width for every line: 2 game points, 4 px at 3840 × 2160, which becomes 1 px at a quarter ([outline-spec.png](outline-spec.png)). Thinner lines fade out at a quarter; thicker ones read as cartoon.
- Lines are `ink`. Everything on the far parallax layer uses `far-ink` instead, so distance reads through line color, never through width.
- Detail is drawn as lines in the same width — rock strata, plank seams, cracks, cloth folds — not as tone.

## Color

- Paint only with [base-palette.png](base-palette.png): one fill per material and at most one hard shadow band, no gradients and no painted light.
- The base colors are the coast at noon. The game tints the whole screen per zone and time of day, so assets never carry dawn or dusk. Each card in [time/](time/) gives its stops as `c' = (l + (c − l) × sat) × multiply + add`, with `l` the Rec. 709 luminance, and shows where every base color lands.

## Scene sample

[coast-scene/](coast-scene/) holds one wind-sand coast screen at 3840 × 2160: the flat sky as `backdrop.png`, then the `far`, `middle` and `near` parallax layers as transparent PNG. `composite.png` stacks them and `times.png` runs them through the coast card.
