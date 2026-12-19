# Sandial architecture

A side-scrolling action roguelike built on [NSGo Game](https://github.com/nsgo-dev/nsgo-game), starting from its `platformer2d` template. One Go codebase ships to macOS, Windows, Linux, iOS, Android and Web. The game splits into a deterministic simulation of a run, typed data tables that hold every tunable number, a presentation layer that draws and reads devices, and bots that play the simulation headless to check the numbers. The game design lives in [design.md](design.md).

## Code map

| Path | Responsibility |
| --- | --- |
| `sim/` | One run: player, weapons, enemies, bosses, relic and set effects, rooms, levels and routes, economy, run saves. Steps at a fixed rate from a seed and an input state |
| `content/` | Loads the tables in `data/` into typed content and checks rules that span rows and tables |
| `data/` | YAML tables embedded into the binary: every tunable number, the room layouts under `rooms/`, the level chunks under `chunks/` and the Chinese and English strings under `l10n/` |
| root package | The NSGo app: drawing, camera, time-of-day palette, input and touch controls, HUD and screens |
| `camera/` | The view onto a run, shared by drawing and the bots |
| `bots/` | Bot profiles that play `sim/` through inputs, and the playtest adapter that reports run metrics |
| `art/` | Source art at 4K, with the lower tiers scaled from it under `art/tiers/`; [docs/art-assets.md](docs/art-assets.md) gives the layout and specs |
| `resources/` | The atlases `go tool game assets` packs from `art/` for each tier, shipped with the app |
| `tools/arttiers` | Scales the 4K art into the lower tiers |

## Boundaries

- `sim/` never imports drawing, sound, devices or the NSGo UI. Of the engine, it and `content/` use only `physics`, `platformer`, `random`, `datatable`, `loot` and `loaderr`, which a test enforces.
- Presentation reads the simulation's state and events and never changes it. Like a pause, it may hold it a few steps after a heavy hit.
- Every attack aimed at the hero reports its windup and danger zone as one attack signal from `sim/`. Presentation draws it the same way for every attacker, so the player learns to read it once.
- `sim/` is deterministic: all randomness comes from seeded streams, all timers count fixed steps, and no wall clock is read. A seed plus recorded inputs replays a run exactly.
- Every tunable number lives in `data/`. Code holds the logic of each relic, set, weapon skill and boss move as a kind; the tables name the kind and hold its parameters, so balance never needs a code change.
- Rows marked `placeholder` hold numbers design.md leaves open until bots tune them.
- `content/` refuses tables that break design rules, such as a tag without six commons and two rares, so a bad edit fails tests instead of a run. Every error names the file, line and field.
- Under `go tool nsgo dev`, saving a table rebuilds and restarts the game, and a table it refuses shows its error over the game.
- The reach checks, which play every move from every tile of each room and chunk for minutes of CPU, run only in the content tests through `content.Check`; the game and bots load tables those tests passed.
- Bots play through the same input state a player produces. They never read state a player cannot see, such as future spawns or rolls.
- Persistent progress holds only unlocks and memories, never permanent stat bonuses.

## Core flows

**A run.** A seed and the player's unlocks build a route of five zones, each a level joined from hand-made chunks or a set of rooms, ending in a boss, with a rest passage before the next zone. `sim/` saves at each room and checkpoint so a quit run resumes there. See [Runs, saves and progress](docs/architecture/runs.md).

**Between runs.** A run hands its memories to the keeper, and a run's end adds its outcome to the profile, which unlocks content and echo tiers. The starting place's stations set up the next run. See [Runs, saves and progress](docs/architecture/runs.md#between-runs).

**Headless playtest.** `go tool game playtest` runs `sim/` without drawing for many seeds, with one bot profile per kind of player, and fails the build when a design target is missed. See [Bot playtest](docs/architecture/playtest.md).

**Presentation.** The world draws on a canvas of its own at the density its art tier allows, under the HUD, screens and touch controls. Zone art lands zone by zone over code-drawn placeholders, and a time-of-day palette blends over the world. See [Presentation](docs/architecture/presentation.md).

## Data and state

| State | Where | Written by |
| --- | --- | --- |
| Balance and content | `data/*.yaml` in the repository | Designers and tuning tasks |
| Run in progress | Device save slot | The game, from `sim/`'s save on entering each room and at each checkpoint |
| Memories, unlocks, echo tiers, codex | Device save slot | `sim/` when a run ends, the keeper takes memories, or something is seen for the first time |
| Settings, touch layout | Device settings | The settings screens |

## Open questions

- Sound effects and music, which the design does not cover yet.
- The moves of the echo 10 night phase, the 30+ side events and the story text.

## Verification

Unit tests cover data validation, set counting, reward rolls and the economy. Playthrough tests drive `sim/` with keyboard, controller and touch inputs. The playtest bots check balance goals; [Bot playtest](docs/architecture/playtest.md#which-files-gate-a-change) says which files gate which change. Feel, readability on small screens and art quality need manual play on desktop and phone.

## Subjects

| Document | When to read |
| --- | --- |
| [Runs, saves and progress](docs/architecture/runs.md) | Changing routes, levels, rooms, saves, relic builds, unlocks or the starting place |
| [Bot playtest](docs/architecture/playtest.md) | Changing bots, playtest files or their goals |
| [Presentation](docs/architecture/presentation.md) | Changing resolution, art tiers, zone art, screens, languages or the palette |
