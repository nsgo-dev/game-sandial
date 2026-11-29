# Art style

The clean-line style every asset follows: ligne claire as in European comic albums (Hergé, Moebius). Signed off through #14; the protagonist sample waits until Ilo's look is decided.

## Look

- Thin black ink lines of one weight on every object, with large flat fills and at most one hard-edged shadow shape per object. No gradients, airbrush or painted texture.
- Detail is drawn as lines in the same weight: rock strata, plank seams, cracks, rivets, folds.
- Distance is shown by color, not by line weight: far things take pale haze fills and lighter lines.
- Big vistas with lots of empty sky. Objects are drawn with realistic proportions, not as cartoons.

## Line

One weight: 3 to 4 px at 3840 × 2160, which becomes 1 px at a quarter ([outline-spec.png](outline-spec.png)).

## Color

- Paint at neutral midday light with the colors in [base-palette.png](base-palette.png), which come from the five zone samples in [zones/](zones/).
- The game tints the whole screen per zone and time of day, so assets never carry dawn or dusk. Each card in [time/](time/) gives its stops as `c' = (l + (c − l) × sat) × multiply + add`, with `l` the Rec. 709 luminance, and shows where every base color lands.

## Scene sample

[coast-scene/](coast-scene/) holds one wind-sand coast screen at 3840 × 2160: the flat sky as `backdrop.png`, then the `far`, `middle` and `near` parallax layers as transparent PNG. `composite.png` stacks them and `times.png` runs them through the coast card.
