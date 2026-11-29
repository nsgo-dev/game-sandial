package main

import (
	"time"

	"github.com/nsgo-dev/game"
	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// app is the running game: the current run, the input it is played with, the on-screen controls and the canvas it is drawn on.
type app struct {
	content  *content.Content
	run      *sim.Run
	actions  *input.Actions
	touch    *input.TouchControls
	viewport screen.Viewport
	env      *core.Env
	viewSize core.Size
	// cleared and died count the rooms left and the deaths since launch; a death or the end of the route starts a new run.
	cleared, died int
	// seed is the seed of the next run.
	seed  uint64
	frame *core.Signal[uint64]
}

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
		seed: uint64(time.Now().UnixNano()),
	}
	a.newRun()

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

// newRun starts a run of the content along the route of the next seed.
func (a *app) newRun() {
	r, err := sim.Start(a.content, a.seed)
	a.seed++
	if err != nil {
		// The tests build the embedded content, so this only happens after an edit they would have caught.
		panic(err)
	}
	a.run = r
}

// update runs one fixed step: it samples the input and steps the run, starting a new one once the route is cleared or the hero dies.
func (a *app) update(dt time.Duration) {
	a.actions.Step()
	a.touch.Update(dt)
	a.run.Step(sim.ReadInput(a.actions))
	for _, e := range a.run.Events() {
		if e.Kind == sim.EventEnter {
			a.cleared++
		}
	}
	switch a.run.State() {
	case sim.Cleared:
		a.cleared++
		a.newRun()
	case sim.Dead:
		a.died++
		a.newRun()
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
				Draw: func(d *core.Drawing, size core.Size) {
					_ = a.frame.Get()
					a.viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) {
						drawRun(d, a.run, virtual)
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
