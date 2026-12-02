package main

import (
	"fmt"
	"os"
	"time"

	"github.com/nsgo-dev/game"
	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/game/pkg/quality"
	"github.com/nsgo-dev/game/pkg/replay"
	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// app is the running game: the current run, the input it is played with, the on-screen controls and the canvas it is drawn on.
type app struct {
	content  *content.Content
	palettes palettes
	run      *sim.Run
	actions  *input.Actions
	touch    *input.TouchControls
	viewport screen.Viewport
	env      *core.Env
	viewSize core.Size
	// cleared and died count the rooms left and the deaths since launch; a death or the end of the route opens the camp screen.
	cleared, died int
	// seed is the seed of the next run.
	seed  uint64
	frame *core.Signal[uint64]
	// playback plays a recorded run instead of the player's input, and ended counts the steps its end has been shown before it starts over.
	playback *replay.Player
	ended    int
	// endingOn shows the ending after the run beat the sundial, ending counts the steps it has shown, and endHeld that a button was held on the last of them, so only a new press leaves it for the camp screen.
	endingOn bool
	ending   int
	endHeld  bool
	// saves keeps the run in progress between rooms, and prompt asks at launch whether to continue the run a save holds.
	saves  *save.Store
	prompt *resumePrompt
	// profile is the progress kept across runs in profiles; profileLocked keeps a profile this version could not read from being saved over, and profileNote says why.
	profile       sim.Profile
	profiles      *save.Store
	profileLocked bool
	profileNote   string
	// camp is the screen between runs while it is open, and virtual the game's size in points as last drawn, which taps on it are placed in.
	camp    *camp
	virtual core.Size
	// hero plays Ilo's animations, dying counts the steps her death has shown before the camp opens, and low reports a device of the low quality preset.
	hero  *heroAnim
	dying int
	low   bool
}

// deathWait is how many steps the hero's death shows before the camp opens.
const deathWait = 3 * sim.StepRate / 2

// endingWait is how many steps the ending shows before a press opens the camp screen.
const endingWait = 2 * sim.StepRate

// ReplayEnv names a recording to watch instead of playing, such as a playtest run's playtest-recordings/run_001_seed_1.replay.yaml.
const ReplayEnv = "GAME_REPLAY"

// replayPause is how many steps the end of a watched recording stays on screen before it plays again.
const replayPause = 2 * sim.StepRate

// Root is the game's root NSGo component: the run drawn on a full-window Canvas by a fixed-step game.Loop, with the touch controls over it.
func Root(cx *core.Scope) core.Node {
	return newRoot(cx, nil)
}

// newRoot builds the root component and passes the app to hook, which the tests use to watch the run.
func newRoot(cx *core.Scope, hook func(*app)) core.Node {
	desktop.SetTitle(cx, Project.Title())
	cx.RequestOrientation(core.OrientationLandscape)
	viewport, _ := Project.Viewport()
	a := &app{
		content:  content.Default(),
		actions:  input.NewActions(),
		viewport: viewport,
		env:      cx.Env(),
		frame:    core.NewSignal(cx, uint64(0)),
		// Presentation may read the clock; sim only ever sees the seed it draws.
		seed:     uint64(time.Now().UnixNano()),
		saves:    runSaves(cx.Storage()),
		profiles: profileSaves(cx.Storage()),
	}
	a.palettes = newPalettes(a.content)
	art, err := loadIlo()
	if err != nil {
		// The tests load the embedded table and atlases, so this only happens after an edit they would have caught.
		panic(err)
	}
	a.hero = newHeroAnim(art)
	a.low = quality.Classify(quality.DeviceFromEnv(cx.Env())) == quality.Low
	if path := os.Getenv(ReplayEnv); path != "" {
		rec, err := replay.LoadFile(path)
		if err != nil {
			panic(fmt.Sprintf("%s: %v", ReplayEnv, err))
		}
		a.watch(rec)
	} else {
		a.loadProfile()
		a.newRun(a.profile.Unlocks(a.content))
		a.offerResume()
		if a.prompt == nil && a.profile.Runs > 0 {
			// A player back for another run spends what earlier runs brought back first.
			a.camp = &camp{brought: -1}
		}
	}

	Project.BindInput(a.actions)
	a.actions.WatchKeys(cx)
	a.actions.WatchGamepads(cx)
	touch, err := input.NewTouchControls(cx, loadTouchLayout())
	if err != nil {
		panic(err)
	}
	touch.BindActions(a.actions)
	a.touch = touch

	loop := &game.Loop{
		Rate:   sim.StepRate,
		Update: a.update,
		Draw:   func(float64) { a.frame.Update(func(n uint64) uint64 { return n + 1 }) },
	}
	loop.Run(cx)
	if hook != nil {
		hook(a)
	}
	return a.view()
}

// newRun starts a run of the content along the route of the next seed, with what u adds to it.
func (a *app) newRun(u sim.Unlocks) {
	r, err := sim.StartWith(a.content, a.seed, u)
	a.seed++
	if err != nil {
		// The tests build the embedded content, so this only happens after an edit they would have caught.
		panic(err)
	}
	a.run = r
	if a.hero != nil {
		a.hero.reset()
	}
}

// watch plays rec from its start, on the route of its seed, instead of the player's input.
func (a *app) watch(rec *replay.Recording) {
	a.playback = replay.NewPlayer(rec)
	a.ended = 0
	a.seed = rec.Seed
	a.newRun(sim.Unlocks{})
}

// update runs one fixed step: it samples the input and steps the run, saving it on entering each room and starting a new one once the route is cleared or the hero dies.
func (a *app) update(dt time.Duration) {
	a.actions.Step()
	a.touch.Update(dt)
	if a.playback != nil {
		a.replayStep()
		return
	}
	if a.prompt != nil {
		a.stepPrompt(sim.ReadInput(a.actions))
		return
	}
	if a.endingOn {
		a.ending++
		in := sim.ReadInput(a.actions)
		pressed := in.Attack || in.Jump
		if a.ending > endingWait && pressed && !a.endHeld {
			a.ending, a.endingOn = 0, false
		}
		a.endHeld = pressed
		return
	}
	if a.dying > 0 {
		a.hero.step(a.run)
		if a.dying++; a.dying > deathWait {
			a.dying = 0
			a.bringBack(a.run)
		}
		return
	}
	if a.camp != nil {
		a.stepCamp(sim.ReadInput(a.actions))
		return
	}
	a.run.Step(sim.ReadInput(a.actions))
	a.hero.step(a.run)
	a.keep()
	for _, e := range a.run.Events() {
		if e.Kind == sim.EventEnter {
			a.cleared++
		}
	}
	switch a.run.State() {
	case sim.Cleared:
		a.cleared++
		a.bringBack(a.run)
		a.endingOn = finale(a.run)
	case sim.Dead:
		a.died++
		// Her death plays out before the camp opens.
		a.dying = 1
	}
}

// replayStep steps the watched run by its recorded input and, once it ends or the recording runs out, holds the end on screen and plays it again.
func (a *app) replayStep() {
	if a.run.State() == sim.Playing && !a.playback.Done() {
		a.playback.Step()
		a.run.Step(sim.ReadInput(a.playback))
		a.hero.step(a.run)
		return
	}
	if a.run.State() == sim.Dead {
		a.hero.step(a.run)
	}
	if a.ended++; a.ended >= replayPause {
		a.playback.Reset()
		a.ended = 0
		a.seed = a.playback.Seed()
		a.newRun(sim.Unlocks{})
	}
}

// currentViewSize returns the game view's size, or the window's before the view is laid out.
func (a *app) currentViewSize() core.Size {
	if a.viewSize.Width > 0 && a.viewSize.Height > 0 {
		return a.viewSize
	}
	return a.env.Window()
}

func fill() core.Style {
	return core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
}

// view lays out the game view, which hears the input and draws the run and the touch controls.
func (a *app) view() core.Node {
	gameView := core.View{
		TestID:    "game-view",
		Style:     fill(),
		Focusable: func() bool { return true },
		OnLayout: func(b core.Bounds) {
			a.viewSize = b.Size
			a.touch.Resize(b.Size, a.env.SafeArea())
		},
		Children: []core.Node{
			core.Canvas{
				TestID: "game-canvas",
				Label:  "Game",
				Style:  fill(),
				OnPress: func(ev core.PressEvent) {
					if a.camp == nil || a.endingOn {
						return
					}
					if pt, ok := a.viewport.ViewToGame(a.currentViewSize(), ev.Position); ok {
						a.tapCamp(pt)
					}
				},
				Draw: func(d *core.Drawing, size core.Size) {
					_ = a.frame.Get()
					a.hero.tier = a.hero.art.tier(a.viewport.Layout(size).ScaleX*a.env.PixelRatio(), a.low)
					a.viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) {
						a.virtual = virtual
						if p := a.prompt; p != nil {
							run := a.run
							if p.run != nil {
								run = p.run
							}
							drawRun(d, run, virtual, a.palettes.gradeOfRun(run), a.hero)
							drawPrompt(d, a, virtual)
							return
						}
						drawRun(d, a.run, virtual, a.palettes.gradeOfRun(a.run), a.hero)
						switch {
						case a.endingOn:
							drawEnding(d, virtual)
						case a.camp != nil:
							drawCamp(d, a, virtual)
						}
						if p := a.playback; p != nil {
							drawPlayback(d, virtual, p.StepIndex(), p.TotalSteps())
						}
					})
					a.touch.Draw(d)
				},
			},
		},
	}
	a.actions.Attach(&gameView)
	a.touch.Attach(&gameView)
	return core.View{
		Style:    core.Style{FlexGrow: 1, Background: core.RGB(0x10162b)},
		Children: []core.Node{gameView},
	}
}
