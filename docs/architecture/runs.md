# Runs, saves and progress

A run is one crossing of the continent built from a seed and the player's unlocks. `sim/` owns all of it, from the route to the save; presentation only opens screens when `sim/` reports the hero acting at a station.

## The route

A seed and the player's unlocks build the route of five zones. The route runs through every zone from the first that has encounters, so it grows as zones are built, and a boss without a behavior yet leaves its room open. Beating the Great Sundial, the last boss, ends the run cleared.

A zone built as a level is one room the seed joins from its chunks:

- The entrance, segments of path and fork with the shops among them, the camp and the boss door.
- A zone whose chunks name sub-biomes crosses them in stretches, in an order the seed draws.
- A side path hangs under each fork, ending at a chest, event or timed door. One side path more than the zone's branches stays shut until a relic opens it.
- The seed picks which spots of the segments hold sleeping groups of enemies and relic altars.

A zone not built as a level yet keeps a route of main-path rooms in random order, then camp and boss, with side branches.

Between each boss and the next zone lies a rest passage: a checkpoint with no enemies where the keeper waits and a story fragment of `passages.yaml` plays.

## Fights and rewards

A group wakes when it sees the hero, and a group from waking to beaten is the fight relic effects count. Only the boss's room and timed doors close.

Each combat or elite room runs waves from `encounters.yaml`, then rolls its reward from `rewards.yaml`. In a level, a group is one wave of an encounter, an elite group its whole encounter, and the altars roll the reward a combat room did. An elite room's or group's encounter is the one sending an elite.

## Starting place and tutorial

A run sets out from the starting place, where Ilo wakes among its stations and walks out to the right. A profile's first run opens instead with the tutorial segments of `lessons.yaml` at the start of the first level, each holding its gate shut until its goals are done; the rest of the route is the one the seed draws either way.

Practice never ends a run and pays no parts. The relic choice of the start options waits until the run sets out, and the run leaves at full health, so practising neither helps nor costs.

## Echo tiers

A run at an echo tier plays a copy of the content that `difficulty.yaml`'s tiers up to it have rewritten, so every table reader sees the harder numbers without knowing about tiers. Only what no table holds, such as extra elites and damage taken, `sim/` applies itself. It draws the extra elites from a random stream of their own, so a tier changes nothing else of the route.

## Builds

Each relic counts toward its tags, cross-tag relics toward both, and merge relics count their two tags as the larger of the two. Set tiers at 2, 4 and 6 relics switch effects on. Relic choices lean toward tags the player already holds two of. The pools hold the starting relics and those unlocks add; merge relics join only the rewards of bosses and challenges.

## Quit and resume

`sim/` saves on entering each room, rest passages among them, and at a level's checkpoints: its entrance, shops, camp and the end of the tutorial. The save holds what the run carries between rooms and its random streams, but not the room. A run quit midway resumes at that room's start or the level's last checkpoint, drawing its rewards, shops and choices again as before. A level's save also keeps the places used, groups beaten and gates opened.

The save is versioned: a format change adds a migration, and a save that cannot be migrated, or whose route the content no longer builds, is refused.

## Between runs

A run carries the memories it earns until it hands them in to the keeper, whom the hero meets by pushing up at his station in the starting place or a rest passage. A clear keeps what it still carries; a death or giving up loses it. What a passage hands in reaches the profile at once and is marked banked in the run and its save, so the run's end does not add it again. Unlocks bought there apply from the next run, since a run's unlocks hold from its start.

A run that ends, or is given up at the resume prompt, adds to the profile the memories it kept, the zones it reached, a clear and the events it met. The milestones grant the unlocks that come by themselves, and a clear unlocks the echo tier above its own.

The salvager's codex records what a run sees as it sees it: each enemy in sight (an enhanced one under the enemy it enhances), each boss move as it winds up and each relic taken. `content/` refuses a move that can hit the hero without a row of `moves.yaml`, so the death review always has a tip.

The next run is built in the starting place. `sim/` finds its stations from glyphs of the room and reports when the hero acts at one, and presentation opens the matching screen:

| Station | Screen |
| --- | --- |
| Keeper | Takes what a clear carried home and spends memories on `unlocks.yaml` rows |
| Pack | Start options |
| Sundial | Echo tier |
| Fire | Codex |

These reach `sim/` as the run's unlocks, so a run only ever sees unlocked weapons, relics and events, and a change starts the run again with the hero where she stood. The profile is versioned like the run save; one this version cannot read is left untouched, and the game plays on without saving over it.
