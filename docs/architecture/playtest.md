# Bot playtest

`go tool game playtest` runs `sim/` without drawing, faster than real time, for many seeds, so every number in design.md is checked by bots rather than taken on trust.

## Players

One bot profile, `ilo`, plays each seed's route from what is on screen and a level's map, visiting its places in turn before the boss door. Its params set the skill level, how it builds, its unlocks and start weapon, so one report holds one kind of player and every replay stays exact.

Each `playtest*.yaml` file describes one such player: skilled, novice on first runs through the tutorial, random builds, everything unlocked, each echo tier, and one file per other weapon, whose clear rate must land within 10 points of the knife's.

## Measuring

- Every report measures from where the run leaves the starting place or the tutorial.
- A file's runs build up one profile in seed order. Each bot hands in at the keeper before it sets out and buys the cheapest unlock, so the report measures how many runs unlocking everything takes.
- Every bot reads each reward, event and shop for a few seconds before acting, so run lengths compare with design.md's.
- The design targets are playtest goals that fail the build, each on the file whose runs it describes.
- A target of one outcome, such as the memories of a clear, is a timer the bot records only on such runs, since the playtest tool averages a counter over every run.
- Every run is recorded as a replay that the game plays back when `GAME_REPLAY` names it.

## Which files gate a change

A rate goal, such as a clear rate, moves about 5 points between sets of 100 seeds, so only files with enough runs judge it.

| Change | Files | Time |
| --- | --- | --- |
| Balance, bots, routes or content | `playtest.yaml` (500 runs), `playtest.novice.yaml` (1000) and each weapon's file (400) | 2 to 5 minutes each |
| Anything else | `playtest.quick.yaml`: skilled, 200 runs, judged only on goals that hold steady at that count | About 2 minutes |

`go test` stops a file after 10 minutes, so under it `TestPlaytest` plays the quick file, and the full files run through `go tool game playtest` one or two at a time. The test binaries that play runs or check reach bound themselves to half the cores, so a test run leaves the machine usable.
