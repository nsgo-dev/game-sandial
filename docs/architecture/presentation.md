# Presentation

The root package draws what `sim/` reports and turns devices into its input state. It never changes the simulation, so everything here can change without touching balance or replays.

## Resolution

The canvas is 1920 × 1080 game points in `expand` mode, so wider phone screens show more of the world instead of bars. The HUD and screens fill the canvas; the world is zoomed in to the view `camera.yaml` sets, closer on phones to keep the hero readable. The `camera` package follows the hero, and the bots see through it at a desktop's view.

While touch controls show, a screen wider than 16:9 with room for `touch.wide.yaml`'s controls keeps the canvas to the 16:9 middle and puts the controls in the margins, so they never cover the fighting. Any other touch screen keeps `touch.yaml` over the world, and the camera lifts the ground above it, letting the view pass below the room's floor.

## Art tiers and canvases

Art is drawn at two pixels per game point; `tools/arttiers` scales it to the 1080 and 540 tiers and `go tool game assets` packs each tier into an atlas. The world draws on a canvas of its own, and the HUD, screens and touch controls over it on one at the screen's density.

On macOS and iOS, whose NSGo backends fill a canvas's pixels on the CPU, the world's canvas draws no more than one pixel per game point, the 1080 tier's, stretched to the screen. At a Retina density the scenery and the palette's full-screen blends held a level to a few frames a second.

The game loads the least dense tier still as sharp as the world canvas's pixels per game point, and never the 4K one on a device of the low quality preset, so phones save memory. A 4K screen magnifies the sharpest tier by half again. The interface's art picks its tier the same way from the pixels an interface point covers.

## Zone art

A zone with a row in `scenes.yaml` draws its scene, tiles and props from art, and every enemy with frames in `animations.yaml` draws them wherever it appears; an enhanced enemy draws the frames of the enemy it enhances under the parts it wears. The rest keep their code-drawn placeholders, so each zone's art lands without touching the others.

`sim/` reports no enemy's identity or death, so presentation follows enemies from step to step by their order, which holds within a room, and plays a death where one went missing. Frames play from an enemy's phase and age; cues release the holds a phase cannot time, such as a dive levelling out.

A zone's decoration kit in `scenes.yaml` gives its level's stretches of the kit's sub-biome the kit's tiles and scene, blending scenes as the view crosses between stretches. It dresses each segment, from the level alone, with props, a breakable the hero's strikes knock down, landmarks and foreground pieces; breaking one is presentation only. A kit wired before its zone's own art draws over placeholders, which stay outside its sub-biome's stretches.

- Bosses are assembled from parts in code, one file each.
- The attack signal rings a framed attacker in its outline color, so it reads the same over art as over placeholders.
- What no zone owns, the projectiles, effects and props of a level's places, draws from `art/common` in every zone.
- The run reports no event a place holds until the hero reaches it, so an event place stands one of the event figures by its column.

## Screens and input

The game opens on the title, a menu screen over the starting place at dawn, which steps on behind it with Ilo asleep and its scenery drifting by. Any key or tap goes into the starting place, or, when a run is saved, offers to continue it. A run pauses on the pause action or when the app leaves the foreground, and ends on a results screen before the starting place.

- Menu screens stack over the run and stand the touch controls down, so their items take taps.
- Prompts name the bindings of the device last used: keyboard, controller or touch.
- The HUD and screens are laid out in interface points that grow on small screens, keeping every target at least a finger wide. A mouse pointer, or the detail setting, adds finer numbers and a side panel.

## Languages

The content tables stay in Chinese. English reads their text through `l10n/content.en.yaml`, keyed by the Chinese itself, so tuning a table never touches the translation, and a test fails a text left untranslated.

## Time of day

Art is drawn in neutral base colors. A full-screen palette from `palettes.yaml`, blended over the finished world with the HUD left out, shifts each zone from dawn to dusk as the hero crosses its level or clears its rooms. It moves from a zone's dusk to the next zone's dawn across the rest passage after it, and holds between dusk and night in the continent's center. In the Great Sundial's arena the grade follows the fight's hour instead, the stops each hour names in `bosses.yaml`, blending in as each hour begins.
