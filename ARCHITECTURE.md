# Sandial architecture

A side-scrolling action roguelike built on [NSGo Game](https://github.com/nsgo-dev/game), starting from its `platformer2d` template. One Go codebase ships to macOS, Windows, Linux, iOS, Android and Web. The game splits into a deterministic simulation of a run, typed data tables that hold every tunable number, a presentation layer that draws and reads devices, and bots that play the simulation headless to check the numbers. The game design lives in [design.md](design.md).

## Code map

| Path | Responsibility |
| --- | --- |
| `sim/` | One run: player, weapons, enemies, bosses, relic and set effects, rooms and routes, economy, run saves. Steps at a fixed rate from a seed and an input state |
| `content/` | Loads the tables in `data/` into typed content and checks rules that span rows and tables |
| `data/` | YAML data tables, embedded into the binary: every number of weapons, relics, tags, the statuses relics put on, enemies and the continent center's enhancements of them, training dummies, bosses, terrain, zones, encounters, rewards, economy, unlocks, difficulty, palettes and events, the tutorial's lessons, how hits look and shake, the name of every move that can hit the hero with a tip on avoiding it, the touch layout, under `rooms/` the room layouts routes are built of, and under `l10n/` the string tables of Chinese and English |
| root package | The NSGo app: drawing, camera, time-of-day palette, input and touch controls, HUD and screens |
| `camera/` | The view onto a run, shared by drawing and the bots |
| `bots/` | Bot profiles that play `sim/` through inputs, and the playtest adapter that reports run metrics |
| `art/` | Source art at 4K and, under `art/tiers/`, the lower tiers scaled from it; the style rules in `art/style/`, Ilo in `art/characters/ilo/`, each zone's enemies, boss and scene in `art/zones/`, what no zone owns in `art/common/` and the interface in `art/ui/` |
| `resources/` | The atlases `go tool game assets` packs from `art/` for each tier, shipped with the app: Ilo's frames, and one per part of each zone with art |
| `tools/arttiers` | Scales the 4K art into the lower tiers |

## Boundaries

- `sim/` never imports drawing, sound, devices or the NSGo UI; of the engine it and `content/` use only the simulation packages `physics`, `platformer` and `random` and the table packages `datatable`, `loot` and `loaderr`, which a test enforces. Presentation reads its state and events; it never changes the simulation, though, as a pause does, it may hold it a few steps after a heavy hit.
- Every attack aimed at the hero reports its windup and danger zone as one attack signal from `sim/`, which presentation draws the same way for every attacker, so the player learns to read it once.
- `sim/` is deterministic: all randomness comes from seeded streams, all timers count fixed steps, and no wall clock is read. A seed plus recorded inputs replays a run exactly.
- Every tunable number lives in `data/`. Code holds the logic of each relic, set, weapon skill and boss move as a kind; the tables name the kind and hold its parameters. Changing balance never needs a code change. Rows marked `placeholder` hold numbers design.md leaves open until bots tune them.
- `content/` refuses tables that break design rules, such as a tag without six commons and two rares or a shop whose shelves do not match the design, so a bad edit fails tests instead of a run. Every error names the file, line and field. The tables are embedded, so under `go tool nsgo dev` saving one rebuilds and restarts the game, and a table it refuses shows its error over the game.
- Bots play through the same input state a player produces. They never read hidden state that a player cannot see, such as future spawns or rolls.
- Persistent progress holds only unlocks and memories, never permanent stat bonuses.

## Core flows

**A run.** A seed and the player's unlocks build the route of five zones: main-path rooms in random order, then camp and boss, with side branches. A run sets out from the starting place, where Ilo wakes among its stations and walks out to the right; a profile's first run opens instead with the tutorial rooms of `lessons.yaml`, each holding its exit shut until its goals are done, and the rest of its route is the one the seed draws either way. Practice rooms never end a run and pay no parts, the start options' relic choice waits until the run sets out past them, and the run leaves them at full health, so practising neither helps nor costs. The route runs through every zone from the first that has encounters, so it grows as zones are built, and a boss without a behavior yet leaves its room open. Beating the Great Sundial, the last boss, ends the run cleared. A run at an echo tier plays a copy of the content that `difficulty.yaml`'s tiers up to it have rewritten, so every table reader sees the harder numbers without knowing about tiers; only what no table holds, such as extra elite rooms and damage taken, `sim/` applies itself, drawing the extra rooms from a random stream of their own so a tier changes nothing else of the route. Each combat or elite room runs waves from `encounters.yaml`, then rolls its reward from `rewards.yaml`; an elite room's encounter is the one sending an elite.

**Quit and resume.** On entering each room `sim/` saves what the run carries between rooms and its random streams, but not the room, so a run quit midway resumes at that room's start, drawing its rewards, shops and choices again as before. The save is versioned: a format change adds a migration, and a save that cannot be migrated, or whose route the content no longer builds, is refused.

**A build.** Each relic counts toward its tags, cross-tag relics toward both, and merge relics count their two tags as the larger of the two. Set tiers at 2, 4 and 6 relics switch effects on. Relic choices lean toward tags the player already holds two of. The pools hold the starting relics and those unlocks add; merge relics join only the rewards of bosses and challenges.

**Between runs.** A run carries the memories it earns until it hands them in to the keeper, whom the hero meets by pushing up at his station; a clear keeps what it still carries, a death or giving up loses it. A run that ends, or is given up at the resume prompt, adds the memories it kept, the zones it reached, a clear and the events it met to the profile, and the milestones grant the unlocks that come by themselves; a clear also unlocks the echo tier above its own. The salvager's codex in the profile takes what a run sees as it sees it: each enemy in sight, by the enemy an enhanced one enhances, each boss move as it winds up, and each relic taken; `content/` refuses a move that can hit the hero without a row of `moves.yaml`, so the death review always has a tip. The next run is built in the starting place, and its stations, which `sim/` finds from glyphs of the room and reports when the hero acts at one, open screens of the presentation: the keeper takes what a clear carried home and spends memories on `unlocks.yaml` rows, the pack picks the start options, the sundial the echo tier and the fire opens the codex. These reach `sim/` as the run's unlocks, so a run only ever sees unlocked weapons, relics and events, and a change starts the run again with the hero where she stood. The profile is versioned like the run save; one this version cannot read is left untouched and the game plays on without saving over it.

**Headless playtest.** `go tool game playtest` runs `sim/` without drawing, faster than real time, for many seeds. One bot profile, `ilo`, plays each seed's route from what is on screen; its params set the skill level, how it builds, its unlocks and start weapon, so one report holds one kind of player and every replay stays exact. Each `playtest*.yaml` file describes one such player: skilled, novice on first runs through the tutorial, random builds, everything unlocked, each echo tier, and one file per other weapon, whose clear rate must land within 10 points of the knife's.

Every report measures from the first room past the practice rooms. A file's runs build up one profile in seed order, each bot handing in at the keeper before it sets out and buying the cheapest unlock, so the report can measure how many runs unlocking everything takes. Every bot reads each reward, event and shop for a few seconds before acting, so run lengths compare with design.md's.

The design targets the bots meet are playtest goals that fail the build, each on the file whose runs it describes; a target of one outcome, such as the memories of a clear, is a timer the bot records only on such runs, since the playtest tool averages a counter over every run. Every run is recorded as a replay that the game plays back when `GAME_REPLAY` names it.

**Resolution.** The canvas is 1920 × 1080 game points in `expand` mode, so wider phone screens show more of the world instead of bars. The HUD and screens fill the canvas; the world is zoomed in to the view `camera.yaml` sets, closer on phones to keep the hero readable. The `camera` package follows the hero, and the bots see through it at a desktop's view. While touch controls show, a screen wider than 16:9 with room for `touch.wide.yaml`'s controls keeps the canvas to the 16:9 middle and puts them in the margins beside it, so they never cover the ground where the fighting is; any other touch screen keeps `touch.yaml` over the world, and the camera lifts the ground above it, letting the view pass below the room's floor.

Art is drawn at two pixels per game point; `tools/arttiers` scales it to the 1080 and 540 tiers and `go tool game assets` packs each tier into an atlas. The game loads the least dense tier still as sharp as the pixels a zoomed game point covers, and never the 4K one on a device of the low quality preset, so phones save memory; a 4K screen magnifies the sharpest tier by half again.

**Zone art.** A zone with a row in `scenes.yaml` draws its scene, tiles and props from art, and every enemy with frames in `animations.yaml` draws them, wherever it appears; the rest keep their code-drawn placeholders, so each zone's art lands without touching the others. `sim/` reports no enemy's identity or death, so presentation follows the enemies from step to step by their order, which holds within a room, and plays a death where one went missing. Frames play from an enemy's phase and age, and the holds a phase cannot time are let go by cues, such as a dive levelling out. Bosses are assembled from parts in code, one file each. The attack signal rings a framed attacker in its outline color, so it reads the same over art as over placeholders.

**Screens and languages.** The game opens on the title; a run pauses on the pause action or when the app leaves the foreground, and ends on a results screen before the starting place. Menu screens stack over the run and stand the touch controls down, so their items take taps. Prompts name the bindings of the device last used, keyboard, controller or touch. The HUD and screens are laid out in interface points that grow on small screens, keeping every target at least a finger wide; a mouse pointer, or the detail setting, adds finer numbers and a side panel. The content tables stay in Chinese: English reads their text through `l10n/content.en.yaml`, keyed by the Chinese itself, so tuning a table never touches the translation, and a test fails a text left untranslated.

**Time of day.** Art is drawn in neutral base colors. A full-screen palette from `palettes.yaml`, blended over the finished world with the HUD left out, shifts each zone from dawn to dusk as rooms are cleared, and holds between dusk and night in the continent's center. In the Great Sundial's arena the grade follows the fight's hour instead, the stops each hour names in `bosses.yaml`, blending in as each hour begins.

## Data and state

| State | Where | Written by |
| --- | --- | --- |
| Balance and content | `data/*.yaml` in the repository | Designers and tuning tasks |
| Run in progress | Device save slot | The game, from `sim/`'s save on entering each room |
| Memories, unlocks, echo tiers, codex | Device save slot | `sim/` when a run ends, the keeper takes memories, or something is seen for the first time |
| Settings, touch layout | Device settings | The settings screens |

## Open questions

- Sound effects and music, which the design does not cover yet.
- The moves of the echo 10 night phase, the 30+ side events and the story text.

## Verification

Unit tests cover data validation, set counting, reward rolls and the economy. Playthrough tests drive `sim/` with keyboard, controller and touch inputs. The playtest bots check balance goals. A rate goal, such as a clear rate, moves about 5 points between sets of 100 seeds, so only files with enough runs judge it: `playtest.yaml` on 500 runs, `playtest.novice.yaml` on 1000 and each weapon's file on 400 gate changes to balance, bots, routes or content, taking about 2 to 5 minutes each on their own. `playtest.quick.yaml`, the skilled file on 200 runs judged only on its goals that hold steady at that count, gates every other change in about 2 minutes. `go test` stops a file after 10 minutes, which holds the skilled bot near 500 runs and the full files to one or two at a time. Feel, readability on small screens and art quality need manual play on desktop and phone.
