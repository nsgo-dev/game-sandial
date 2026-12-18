# Sandial

A side-scrolling action roguelike built with NSGo Game. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding, and [design.md](design.md) for the game design.

## Principles

- Keep the simulation in `sim/` free of drawing and devices, and deterministic from its seed and inputs.
- Put every tunable number in `data/`; never hard-code balance in Go.
- Keep the headless bot playtest working with every change, and extend its metrics when a change adds content it should measure.
- Treat every number in `design.md` as a draft that bots verify; do not change the design itself without the user.
- Keep the keyboard, controller and touch bindings one to one: an action added to `game.yaml` gets a touch control in `data/touch.yaml`.
- After editing `game.yaml`, run `go tool game project fmt` and `go tool game project sync` so `nsgo.yaml` agrees with it.
- Use code-drawn placeholder art until real art arrives; follow [docs/art-assets.md](docs/art-assets.md) for asset specs.
- After changing art the game draws, run `go run ./tools/arttiers` and `go tool game assets` and commit the tiers and atlases they write.
- Put new animations in `data/animations.yaml` and a zone's scene in `data/scenes.yaml`; a new zone's art adds its parts to `tools/arttiers` and `game.yaml`.

## Working with the user

- Confirm with the user before choosing an answer to any item under Open questions in ARCHITECTURE.md.
- Planned work lives in GitHub Issues; a change that departs from an issue's acceptance criteria needs the user's confirmation.

## Verification

- Run checks through the toolchain from the repository root: `go tool nsgo check`, `go tool nsgo test ./...`, `go tool game check` and `go tool game playtest`. Do not substitute `go vet` or `go test`.
- Feel and readability on small screens need manual play on desktop and phone.

## Documentation

- Update a document only when a fact its reader needs changes.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Keep each document within its budget; check its size after editing it and trim it before handing off when it is over.
- Record completed user-visible outcomes as one-sentence bullets of at most 120 characters, plain player impact with no internals, crediting each pull request's author, such as `(#12 by @alice)`, in a fragment under `changelog.d/`, never directly in `CHANGELOG.md`.
- Group related pull requests into one fragment per capability instead of adding one per pull request.
- At release time, rewrite `CHANGELOG.md` from `changelog.d/` as one flat, scannable section for that release and delete the fragments.
- Do not write or maintain roadmap files in the repository; track planned work and gaps in GitHub Issues.
- Repair documents you touch instead of only appending to them.
- Keep `README.md` at the root and its translation `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
- Keep documentation on the code branch and reconcile it during merges.
