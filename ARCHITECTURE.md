# game-test-02 architecture

A side-scrolling action roguelike built on [NSGo Game](https://github.com/nsgo-dev/game), starting from its `platformer2d` template. One Go codebase ships to macOS, Windows, Linux, iOS, Android and Web. The game splits into a deterministic simulation of a run, typed data tables that hold every tunable number, a presentation layer that draws and reads devices, and bots that play the simulation headless to check the numbers. The game design lives in [design.md](design.md).

## Code map

| Path | Responsibility |
| --- | --- |
| `sim/` | One run: player, weapons, enemies, bosses, relic and set effects, rooms and routes, economy, run saves. Steps at a fixed rate from a seed and an input state |
| `content/` | Loads the tables in `data/` into typed content and checks rules that span rows and tables |
| `data/` | YAML data tables, embedded into the binary: every number of weapons, relics, tags, the statuses relics put on, enemies and the continent center's enhancements of them, training dummies, bosses, terrain, zones, encounters, rewards, economy, unlocks, difficulty, palettes and events, the touch layout, under `rooms/` the room layouts routes are built of, and under `l10n/` the string tables of Chinese and English |
| root package | The NSGo app: drawing, camera, time-of-day palette, input and touch controls, HUD and screens |
| `bots/` | Bot profiles that play `sim/` through inputs, and the playtest adapter that reports run metrics |
| `art/` | Source art at 4K and, under `art/tiers/`, the lower tiers scaled from it; the style rules in `art/style/`, Ilo in `art/characters/ilo/`, each zone's enemies, boss and scene in `art/zones/`, what no zone owns in `art/common/` and the interface in `art/ui/` |
| `resources/` | The atlases `go tool game assets` packs from `art/` for each tier, shipped with the app |
| `tools/arttiers` | Scales the 4K art into the lower tiers |

## Boundaries

- `sim/` never imports drawing, sound, devices or the NSGo UI; of the engine it and `content/` use only the simulation packages `physics`, `platformer` and `random` and the table packages `datatable`, `loot` and `loaderr`, which a test enforces. Presentation reads its state and events; it never changes the simulation.
- Every attack aimed at the hero reports its windup and danger zone as one attack signal from `sim/`, which presentation draws the same way for every attacker, so the player learns to read it once.
- `sim/` is deterministic: all randomness comes from seeded streams, all timers count fixed steps, and no wall clock is read. A seed plus recorded inputs replays a run exactly.
- Every tunable number lives in `data/`. Code holds the logic of each relic, set, weapon skill and boss move as a kind; the tables name the kind and hold its parameters. Changing balance never needs a code change. Rows marked `placeholder` hold numbers design.md leaves open until bots tune them.
- `content/` refuses tables that break design rules, such as a tag without six commons and two rares or a shop whose shelves do not match the design, so a bad edit fails tests instead of a run. Every error names the file, line and field. The tables are embedded, so under `go tool nsgo dev` saving one rebuilds and restarts the game, and a table it refuses shows its error over the game.
- Bots play through the same input state a player produces. They never read hidden state that a player cannot see, such as future spawns or rolls.
- Persistent progress holds only unlocks and memories, never permanent stat bonuses.

## Core flows

**A run.** A seed and the player's unlocks build the route of five zones: main-path rooms in random order, then camp and boss, with side branches. The route runs through every zone from the first that has encounters, so it grows as zones are built, and a boss without a behavior yet leaves its room open. Beating the Great Sundial, the last boss, ends the run cleared. A run at an echo tier plays a copy of the content that `difficulty.yaml`'s tiers up to it have rewritten, so every table reader sees the harder numbers without knowing about tiers; only what no table holds, such as extra elite rooms and damage taken, `sim/` applies itself, drawing the extra rooms from a random stream of their own so a tier changes nothing else of the route. Each combat or elite room runs waves from `encounters.yaml`, then rolls its reward from `rewards.yaml`; an elite room's encounter is the one sending an elite.

**Quit and resume.** On entering each room `sim/` saves what the run carries between rooms and its random streams, but not the room, so a run quit midway resumes at that room's start, drawing its rewards, shops and choices again as before. The save is versioned: a format change adds a migration, and a save that cannot be migrated, or whose route the content no longer builds, is refused.

**A build.** Each relic counts toward its tags, cross-tag relics toward both, and merge relics count their two tags as the larger of the two. Set tiers at 2, 4 and 6 relics switch effects on. Relic choices lean toward tags the player already holds two of. The pools hold the starting relics and those unlocks add; merge relics join only the rewards of bosses and challenges.

**Between runs.** A run that ends, or is given up at the resume prompt, adds its memories, the zones it reached, a clear and the events it met to the profile, and the milestones grant the unlocks that come by themselves; a clear also unlocks the echo tier above its own. The camp screen then spends memories on `unlocks.yaml` rows and picks the start options and echo tier of the next run, which reach `sim/` as the run's unlocks, so a run only ever sees unlocked weapons, relics and events. The profile is versioned like the run save; one this version cannot read is left untouched and the game plays on without saving over it.

**Headless playtest.** `go tool game playtest` runs `sim/` without drawing, faster than real time, for many seeds. One bot profile, `ilo`, plays each seed's route from what is on screen: it fights what it sees, turning to face it and striking up or down at what is above or below, drifting over what its down strikes bounce it off, stepping back out of enemy bodies and jumping a boss's foot or arms, climbs a room taller than the screen by a plan of the room's layout it has seen, riding its baskets to what it saw on another level or to the exit, dashes away from or through the attacks whose signals it reads, jumps a boss's shockwaves, runs out from under the shadows of falling strikes, hides from a scanning laser behind a pillar, climbs above gates closing along the ground, climbs to what stands still or walks a ledge above it, waits before a wall for the worm inside it, gives up on a spot it cannot get to and looks elsewhere, walks out of spore fog and keeps out of the sundial's shadow while its heart is hidden, dodges as stopped time's signal runs out and as the dial's bullets close in, mashes dodge to break a vine mech's hold and leaves by open exits. It builds as its file's `build` param says: following the tag it holds most of, rerolling shop shelves for it, or taking relics at random. `playtest.yaml` runs it as a skilled player and `playtest.novice.yaml` as a novice, set apart by reaction time and dodge accuracy, both following a tag, `playtest.random.yaml` as the skilled player taking relics at random, `playtest.all-unlocked.yaml` as the skilled player with everything unlocked, and `playtest.echo.yaml` as that player at each echo tier in turn by seed, reporting each tier's clear rate; each file's `unlocks` param holds its runs to a fresh profile or to everything, so every replay stays exact, and one report holds one skill level, build and unlock state, because the playtest tool aggregates every metric over all runs of a file. Apart from that, the runs of a file build up one profile in seed order, spending memories on the cheapest unlock for sale, which measures how many runs unlocking everything takes. The report gives survival time, the zone and room of each death, the enemy and move that killed, clear rate, run length, relics per run and per zone, the runs taking each relic and a merge relic, when and in which zone each set tier filled, weapon swap chances, rerolls, the parts earned on the way to each shop and spent in it, how many runs reach each zone and how long they spend in it, how often runs reach and die to each boss and how long beating each and an elite room takes, the pillars a run shatters, the grabs it takes and breaks free of, the blinks of time-stalled figures, the holds of the sundial's stopped time, the memories a run earns, the unlocks the file's profile holds after each run and the runs it took to hold them all, the side rooms entered by type, the weapons runs swap to and the enemies each weapon beats, and how often runs strike up and down, bounce off down strikes and take contact hits, and for each run that times out the room it stalled in and the enemies still standing there. Every bot reads each reward, event and shop for a few seconds before acting, so run lengths compare with design.md's. The reward goals of design.md are judged per run and flagged in the report when missed; the design targets the bots meet are playtest goals that fail the build, each on the file whose runs it describes, and a target of one outcome, such as the memories of a clear, is a timer the bot records only on such runs, since the playtest tool averages a counter over every run. Every run is recorded as a replay that the game plays back when `GAME_REPLAY` names it.

**Resolution.** The canvas is 1920 × 1080 game points in `expand` mode, so wider phone screens show more of the world instead of bars. Art is drawn for 3840 × 2160; `tools/arttiers` scales it to the 1080 and 540 tiers and `go tool game assets` packs each tier into an atlas. The game loads the least dense tier still as sharp as the output, and never the 4K one on a device of the low quality preset, so 4K screens stay sharp and phones save memory.

**Screens and languages.** The game opens on the title; a run pauses on the pause action or when the app leaves the foreground, and ends on a results screen before the camp. Menu screens stack over the run and stand the touch controls down, so their items take taps. The HUD and screens are laid out in interface points that grow on small screens, keeping every target at least a finger wide; a mouse pointer, or the detail setting, adds finer numbers and a side panel. The content tables stay in Chinese: English reads their text through `l10n/content.en.yaml`, keyed by the Chinese itself, so tuning a table never touches the translation, and a test fails a text left untranslated.

**Time of day.** Art is drawn in neutral base colors. A full-screen palette from `palettes.yaml`, blended over the finished world with the HUD left out, shifts each zone from dawn to dusk as rooms are cleared, and holds between dusk and night in the continent's center. In the Great Sundial's arena the grade follows the fight's hour instead, the stops each hour names in `bosses.yaml`, blending in as each hour begins.

## Data and state

| State | Where | Written by |
| --- | --- | --- |
| Balance and content | `data/*.yaml` in the repository | Designers and tuning tasks |
| Run in progress | Device save slot | The game, from `sim/`'s save on entering each room |
| Memories, unlocks, echo tiers, codex | Device save slot | `sim/` when a run ends or something is seen for the first time |
| Settings, touch layout | Device settings | The settings screens |

## Open questions

- Sound effects and music, which the design does not cover yet.
- The moves of the echo 10 night phase, the 30+ side events and the story text.

## Verification

Unit tests cover data validation, set counting, reward rolls and the economy. Playthrough tests drive `sim/` with keyboard, controller and touch inputs. The playtest bots check balance goals on every content change. Feel, readability on small screens and art quality need manual play on desktop and phone.
