<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset=".github/banner/zh-dark.webp">
    <img alt="沙晷" src=".github/banner/zh-light.webp">
  </picture>
</p>

<p align="center">
  <a href="README.md">English</a> |
  <strong>简体中文</strong>
</p>

<p align="center">
  <a href="https://github.com/oneo-me"><img alt="GitHub" src="https://img.shields.io/badge/GitHub-oneo--me-181717?logo=github&logoColor=white"></a>
  <a href="https://oneo.me"><img alt="博客" src="https://img.shields.io/badge/%E5%8D%9A%E5%AE%A2-oneo.me-0969da"></a>
  <a href="https://x.com/oneo666"><img alt="X" src="https://img.shields.io/badge/X-%40oneo666-000000?logo=x&logoColor=white"></a>
  <a href="https://github.com/sponsors/oneo-me"><img alt="GitHub 赞助" src="https://img.shields.io/badge/GitHub%20%E8%B5%9E%E5%8A%A9-ea4aaa?logo=githubsponsors&logoColor=white"></a>
</p>

<p align="center">
  横版肉鸽动作游戏：一名被时间残响困住的拾遗者，一遍遍横穿干涸的大陆，用古代武器和遗物构筑自己的打法。支持电脑和手机。
</p>

## 功能

- 全手动战斗：移动、跳跃、攻击、闪避和武器技能。
- 6 把武器，各带专属技能，同时只拿一把。
- 60 个遗物分属 6 个标签，凑齐 2、4、6 件激活套装效果。
- 5 个区域从清晨走到黄昏，每区尽头一个 Boss，一局 35 到 40 分钟。
- 局外只解锁内容、不加数值；首次通关后开放 10 档回响难度。
- 支持键盘、手柄和触屏，随时能退出、从最近的检查点续玩，随时能暂停，触屏按键的位置和大小可调。
- 中文和英文。

## 运行

需要 Go 1.27+；NSGo 和 NSGo Game 以 Go 工具引入。在存储库根目录执行：

```sh
go tool nsgo dev                  # desktop, with hot reload
go tool nsgo dev -target web      # browser
go tool nsgo dev -target android
```

## 操作

| | 键盘 | 手柄 | 触屏 |
| --- | --- | --- | --- |
| 移动 | 方向键、WASD | 左摇杆、十字键 | 左侧摇杆 |
| 攻击 | J | 西键（X / □） | ATK |
| 跳跃 | 空格、K | 南键（A / ×） | JUMP |
| 闪避 | L、左 Shift | 东键（B / ○） | DODGE |
| 技能 | I | 北键（Y / △） | SKILL |
| 暂停 | Esc、P | Start 键 | 顶部的暂停键 |

在空中再按跳跃是二段跳；跳到平台边缘会自动攀上去，在单向平台上按下加跳跃可以落下去。攻击和技能都朝主角面对的方向。按住上再攻击是上劈，在空中按住下再攻击是下劈；下劈打中会让主角弹起，并恢复空中闪避。闪避朝按住的方向冲刺，没按方向就朝前冲，能穿过敌人；只有敌人的招式会伤人，碰到身体不受伤。

## 开发

在存储库根目录执行：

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

游戏设计见 [design.md](design.md)，代码结构见 [ARCHITECTURE.md](ARCHITECTURE.md)，美术清单见 [docs/art-assets.md](docs/art-assets.md)。

## 许可证

采用 [Apache License 2.0](LICENSE) 许可。
