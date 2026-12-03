# Interface art

The HUD, touch controls, cards and screens, in [the style](../style/README.md) at 3840 × 2160: two pixels per game point, one 3 to 4 px ink line. Each frame is drawn to the size the code draws its placeholder at now, so it replaces that shape where it stands; text, numbers and fills that change stay with the code. The HUD is drawn over the time-of-day grade, so these colors show as they are.

`contact.png` shows every piece, and `screens.png` puts them together as the code lays out the HUD, a relic choice, the shop, the results, the codex and the title menu, at half size and at a phone's quarter size.

## Icons

| Folder | Size | What |
| --- | --- | --- |
| `relics/` | 192 | One per relic in `data/relics.yaml`, named after its id |
| `weapons/` | 192 | One per weapon in `data/weapons.yaml`, named after its id |
| `tags/` | 128 | One per tag in `data/relictags.yaml`, named after its id |
| `icons/` | 128 | Parts, memories, health, salt shell, lock, reroll, pause, settings, codex, confirm and back |
| `route/` | 192 | Route and fork markers: main path, unknown branch, chest, event, challenge, camp, shop, boss, and a broken goggle lens for the death review |
| `touch/` | 128 | The action icons of the four touch buttons |

## HUD

- `health-frame`: the health bar's brass tube. Its dark inside is the code's 360 × 28-point bar, at 20, 12 of the frame; `health-fill` is clipped to the share of health left and drawn at 23, 15.
- `boss-frame`: the same for a boss, 1200 × 44 inside at 20, 14.
- `skill-dial`: the skill's sundial ring around a 96 px face, the code's 24-point radius. The code fills the face's pie as the skill charges, then draws `skill-gnomon` over it, and `skill-ready` around the dial once the skill is ready; all three share one centre.
- `pip`, `pip-on`: one per piece toward a tag's next set tier, beside its tag icon.

## Touch

`stick-base` is the 220-point move control and `stick-knob` the part that follows the thumb. `button` and `button-pressed` are the 76-point action buttons, with the action icon centred on them at 96 px. The game sets their opacity.

## Cards and panels

- `cards/`: relic cards by rarity, the weapon card and the fork card, all at the code's 400 × 340 points. The icon goes in the round well centred at 400, 184, and the title and text below it. `focus` rings the card under the cursor, drawn 20 px out from it.
- `shop/`: `shelf` and `shelf-sold` at the shop's 320 × 380 points, the item's icon in the well at 320, 170 and its price on the tag along the bottom; `focus` rings the shelf under the cursor. `awning` hangs across the top of the shop screen.
- `panel/`: nine-slice panels for everything that changes size, such as the camp's unlock tiles, menus, dialogs and buttons. The corners, 40 px of `panel` and `panel-dark` and 34 px of the 120 px pieces, stay as drawn; the edges and middle stretch.
- `results/ledger`: the results and death review page, its ribbon for the title; `stamp-cleared` and `stamp-fallen` go over it.
- `codex/notebook`: the codex as an open field notebook with two ruled pages; `unknown` stands for an entry not found yet and `corner` pins a found one.
- `menu/emblem`: the title screen's emblem, without text.

## Logo

`logo/frames/logo.png`, the one the game packs and draws, is 沙晷 over Sandial; `logo-zh.png` and `logo-en.png` beside it carry one name each. A gnomon stands in a bank of sand and casts its shadow across it. The game draws the logo at half size or less on the title scene; `logo/contact.png` shows it there at half and phone size. The lettering is set in Noto Serif SC Black (SIL Open Font License), so the strokes are exact.
