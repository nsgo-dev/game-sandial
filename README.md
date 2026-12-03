<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/en-dark.webp">
    <img alt="Sandial" src=".github/banner/en-light.webp">
  </picture>
</p>

<p align="center">
  <strong>English</strong> |
  <a href="README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="Blog" src="https://img.shields.io/badge/Blog-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub Sponsors" src="https://img.shields.io/badge/GitHub%20Sponsors-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  A side-scrolling action roguelike: a salvager trapped in an echo of time crosses a dried-up continent again and again, building a play style from ancient weapons and relics. For desktop and phone.
</p>

## Features

- Fully manual combat: move, jump, attack, dodge and a weapon skill.
- Six weapons, each with its own skill; one carried at a time.
- 60 relics across six tags, with set bonuses at 2, 4 and 6.
- Five zones from dawn to dusk, each ending in a boss; a run takes 35 to 40 minutes.
- Unlocks carry over between runs, but stats never do; ten echo tiers after the first clear.
- Keyboard, controller and touch, with quit-and-resume from the last checkpoint, pause at any time and touch controls you can move and resize.
- Chinese and English.

## Run

Requires Go 1.27+; NSGo and NSGo Game come in as Go tools. From the repository root:

```sh
go tool nsgo dev                  # desktop, with hot reload
go tool nsgo dev -target web      # browser
go tool nsgo dev -target android
```

## Controls

| | Keyboard | Controller | Touch |
| --- | --- | --- | --- |
| Move | Arrows, WASD | Left stick, d-pad | Stick on the left |
| Attack | J | West (X / □) | ATK |
| Jump | Space, K | South (A / ×) | JUMP |
| Dodge | L, Left Shift | East (B / ○) | DODGE |
| Skill | I | North (Y / △) | SKILL |
| Pause | Esc, P | Start | Pause button at the top |

Jump again in the air for a double jump; a jump that reaches a ledge's edge pulls the hero up onto it, and down with jump drops through a one-way platform. Attacks and skills go where the hero faces. Hold up while attacking to strike upward, or down in the air to strike downward; a down strike that lands bounces the hero up and gives back a dodge in the air. The dodge dashes toward the held direction, or ahead, through enemies; only their moves hurt, never their bodies.

## Development

From the repository root:

```sh
go tool nsgo test ./...           # headless tests
go tool game playtest             # bot playtest report, skilled player
go tool game playtest -config playtest.quick.yaml -out playtest.quick.report.yaml -recordings playtest-recordings/quick  # the quick everyday check, skilled
go tool game playtest -config playtest.novice.yaml -out playtest.novice.report.yaml -recordings playtest-recordings/novice  # the same as a novice
go tool game playtest -config playtest.random.yaml -out playtest.random.report.yaml -recordings playtest-recordings/random  # skilled, taking relics at random
go tool game playtest -config playtest.all-unlocked.yaml -out playtest.all-unlocked.report.yaml -recordings playtest-recordings/all-unlocked  # skilled, with everything unlocked
go tool game playtest -config playtest.echo.yaml -out playtest.echo.report.yaml -recordings playtest-recordings/echo  # skilled, with everything unlocked, at each echo tier in turn
GAME_REPLAY=playtest-recordings/run_001_seed_1.replay.yaml go tool nsgo dev  # watch a recorded run
```

The game design is in [design.md](design.md), the code layout in [ARCHITECTURE.md](ARCHITECTURE.md) and the art list in [docs/art-assets.md](docs/art-assets.md).

## License

Licensed under the [Apache License 2.0](LICENSE).
