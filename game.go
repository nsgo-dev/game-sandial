package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/nsgo-dev/game-sandial/camera"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/gameloop"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/quality"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
)

// app is the running game: the current run, the input it is played with, the on-screen controls and the canvas it is drawn on.
type app struct {
	content  *content.Content
	palettes palettes
	run      *sim.Run
	actions  *input.Actions
	// devices tracks the input device the player last used, which the prompts name.
	devices *input.DeviceTracker
	touch   *input.TouchControls
	// touchDevice says the device's pointer is a finger, so the stage leaves room for the touch controls.
	touchDevice bool
	viewport    screen.Viewport
	env         *core.Env
	viewSize    core.Size
	// cleared and died count the rooms left and the deaths since launch; a death or the end of the route leads back to the starting place.
	cleared, died int
	// seed is the seed of the next run.
	seed  uint64
	frame *core.Signal[uint64]
	// playback plays a recorded run instead of the player's input, and ended counts the steps its end has been shown before it starts over.
	playback *replay.Player
	ended    int
	// endingOn shows the ending after the run beat the sundial, ending counts the steps it has shown, and endHeld that a button was held on the last of them, so only a new press leaves it for the results.
	endingOn bool
	ending   int
	endHeld  bool
	// saves keeps the run in progress between rooms; saved is the run a save holds for the title to continue, and savedNote why a save cannot be continued.
	saves     *save.Store
	saved     *sim.Run
	savedNote string
	// profile is the progress kept across runs in profiles; profileLocked keeps a profile this version could not read from being saved over, and profileNote says why.
	profile       sim.Profile
	profiles      *save.Store
	profileLocked bool
	profileNote   string
	// virtual is the game's size in points as last drawn, ui the interface's size in interface points and uiK the game points an interface point covers, which taps are placed in.
	virtual core.Size
	ui      core.Size
	uiK     float32
	// cam follows the hero, showing a view zoom canvas points to a game point; seen is the part of the world it showed last.
	cam  *camera.Camera
	zoom float32
	seen physics.Box
	// tapUp pushes the stick up for the next step, as a tap on a station's prompt acts at it.
	tapUp bool
	// side is how wide, in canvas points, each margin beside the game stands, and lift says the touch controls stand over the world instead, as the stage last drawn had them.
	side float32
	lift bool
	// codexRun and codexSeen are the run whose codex entries the profile last took and how many it had then.
	codexRun  *sim.Run
	codexSeen int
	// hero plays Ilo's animations and zone the zones' art, dying counts the steps her death has shown before the results open, low says the art keeps to the lower tiers and lowDevice that the device is of the low quality preset.
	hero      *heroAnim
	zone      *zoneAnim
	dying     int
	low       bool
	lowDevice bool
	// stack holds the menu screens open, the top one taking the input; results waits for the ending to show before it opens.
	stack   []menuScreen
	results *resultsScreen
	// heldPause is whether pause was held on the step before.
	heldPause bool
	// settings are the player's settings, kept in settingsStore; video puts the display settings into effect on a desktop.
	settings      settings
	settingsStore *save.SettingsStore[settings]
	video         *screen.Video
	// fx shows how hits land; hold counts the steps a heavy hit holds the world beyond the run's own hit stop, and holdIn the presses made meanwhile, which reach the run once it ends.
	fx     *feedback
	hold   int
	holdIn sim.Input
	scope  *core.Scope
	// logo holds the logo's tiers, drawn in the interface's tier as the kit's art is.
	logo []atlasTier
}

// deathWait is how many steps the hero's death shows before the results open.
const deathWait = 3 * sim.StepRate / 2

// endingWait is how many steps the ending shows before a press opens the results.
const endingWait = 2 * sim.StepRate

// ReplayEnv names a recording to watch instead of playing, such as a playtest run's playtest-recordings/run_001_seed_1.replay.yaml.
const ReplayEnv = "GAME_REPLAY"

// replayPause is how many steps the end of a watched recording stays on screen before it plays again.
const replayPause = 2 * sim.StepRate

// Root is the game's root NSGo component: the run drawn on a full-window Canvas by a fixed-step gameloop.Loop, with the touch controls over it.
func Root(cx *core.Scope) core.Node {
	return newRoot(cx, nil)
}

// newRoot builds the root component and passes the app to hook, which the tests use to watch the run.
func newRoot(cx *core.Scope, hook func(*app)) core.Node {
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
		scope:    cx,
		uiK:      1,
	}
	a.settingsStore = settingsStore(cx.Storage())
	a.palettes = newPalettes(a.content)
	art, err := loadIlo()
	if err != nil {
		// The tests load the embedded table and atlases, so this only happens after an edit they would have caught.
		panic(err)
	}
	a.hero = newHeroAnim(art)
	zones, err := loadZoneArt()
	if err != nil {
		panic(err)
	}
	a.zone = newZoneAnim(zones)
	if a.logo, err = loadTiers(logoAtlas); err != nil {
		panic(err)
	}
	a.fx = newFeedback(&a.content.Feedback)
	a.touchDevice = firstDevice(cx.Env()) == input.DeviceTouch
	a.lowDevice = quality.Classify(quality.DeviceFromEnv(cx.Env())) == quality.Low
	if screen.CanFullScreen(cx.Env()) {
		w, h := Project.WindowSize()
		a.video = &screen.Video{NativeWindowSize: core.Size{Width: w, Height: h}}
		a.video.Run(cx)
	}
	a.loadSettings()
	if path := os.Getenv(ReplayEnv); path != "" {
		rec, err := replay.LoadFile(path)
		if err != nil {
			panic(fmt.Sprintf("%s: %v", ReplayEnv, err))
		}
		a.watch(rec)
	} else {
		a.loadProfile()
		a.openTitle()
	}

	a.devices = input.NewDeviceTracker(nil, firstDevice(cx.Env()))
	Project.BindInput(a.actions)
	a.actions.WatchKeys(cx)
	// Keys held anywhere on the window tell of the keyboard, as WatchKeys hears them.
	cx.Effect(func() {
		if len(core.KeysDown(cx)) > 0 || len(core.KeyCodesDown(cx)) > 0 {
			cx.Untrack(func() { a.devices.SetDevice(input.DeviceKeyboard) })
		}
	})
	a.actions.WatchGamepads(cx)
	touch, err := input.NewTouchControls(cx, loadTouchLayout())
	if err != nil {
		panic(err)
	}
	touch.BindActions(a.actions)
	a.touch = touch
	a.layTouch()
	// A run pauses when the app leaves the foreground, as a phone call or switching apps takes it, at once, since the loop stops stepping in the background.
	cx.Effect(func() {
		if cx.Env().Lifecycle() != core.LifecycleActive && a.playing() {
			a.pause()
		}
	})

	loop := &gameloop.Loop{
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
	if a.zone != nil {
		a.zone.reset()
	}
	a.fx.reset()
	a.hold, a.holdIn = 0, sim.Input{}
}

// watch plays rec from its start, on the route of its seed, instead of the player's input.
func (a *app) watch(rec *replay.Recording) {
	a.playback = replay.NewPlayer(rec)
	a.ended = 0
	a.seed = rec.Seed
	a.newRun(sim.Unlocks{})
}

// update runs one fixed step: it samples the input and steps the open menu screen, or the run, saving it on entering each room, pausing it on a press of pause, and summing it up once the route is cleared or the hero dies.
func (a *app) update(dt time.Duration) {
	a.actions.Step()
	watchPads(a.devices, a.actions.Gamepads())
	inputDevice = a.devices.LastDeviceUntracked()
	a.touch.Update(dt)
	a.layTouch()
	if a.playback != nil {
		a.replayStep()
		return
	}
	in := sim.ReadInput(a.actions)
	held := a.actions.Pressed(ActionPause)
	pause := held && !a.heldPause
	a.heldPause = held
	a.fx.age()
	if len(a.stack) > 0 {
		t, title := a.titleScene()
		if title {
			a.stepTitleScene()
		}
		if title && a.top() == t && !t.begun {
			t.age++
			a.stepTitle(t, in, held)
		} else {
			a.stepMenu(in, held)
		}
		return
	}
	if a.endingOn {
		a.ending++
		pressed := in.Attack || in.Jump
		if a.ending > endingWait && pressed && !a.endHeld {
			a.ending, a.endingOn = 0, false
			if a.results != nil {
				a.openScreen(a.results)
				a.results = nil
			}
		}
		a.endHeld = pressed
		return
	}
	if a.dying > 0 {
		a.hero.step(a.run)
		a.zone.step(a.run)
		if a.dying++; a.dying > deathWait {
			a.dying = 0
			a.openScreen(a.bringBack(a.run, outcomeDied))
		}
		return
	}
	if pause {
		a.pause()
		return
	}
	if a.tapUp {
		in.MoveY, a.tapUp = 1, false
	}
	if a.zone != nil {
		a.zone.sleep.step(in)
	}
	if a.zone.sleeping() {
		// Ilo sleeps or wakes, and the starting place goes on around her.
		in = sim.Input{}
	}
	if a.hold > 0 {
		a.hold--
		a.holdIn = withPresses(a.holdIn, in)
		return
	}
	a.run.Step(withPresses(in, a.holdIn))
	a.holdIn = sim.Input{}
	a.hold = a.fx.observe(a.run, float32(a.settings.Shake))
	a.hero.step(a.run)
	a.zone.step(a.run)
	a.keep()
	a.noteCodex()
	for _, e := range a.run.Events() {
		switch e.Kind {
		case sim.EventEnter:
			a.cleared++
		case sim.EventStation:
			a.openStation(e.Target)
		}
	}
	switch a.run.State() {
	case sim.Cleared:
		a.cleared++
		res := a.bringBack(a.run, outcomeCleared)
		if a.endingOn = finale(a.run); a.endingOn {
			a.results = res
		} else {
			a.openScreen(res)
		}
	case sim.Dead:
		a.died++
		// Her death plays out before the results.
		a.dying = 1
	}
}

// playing reports whether a run is being played: no screen open over it, and neither the ending nor a recording showing.
func (a *app) playing() bool {
	return len(a.stack) == 0 && !a.endingOn && a.dying == 0 && a.playback == nil && a.run.State() == sim.Playing
}

// withPresses returns in with the buttons of held pressed too, so a press made while a heavy hit held the world still reaches the run.
func withPresses(in, held sim.Input) sim.Input {
	in.Jump, in.Attack = in.Jump || held.Jump, in.Attack || held.Attack
	in.Dodge, in.Skill = in.Dodge || held.Dodge, in.Skill || held.Skill
	return in
}

// replayStep steps the watched run by its recorded input and, once it ends or the recording runs out, holds the end on screen and plays it again.
func (a *app) replayStep() {
	if a.run.State() == sim.Playing && !a.playback.Done() {
		if a.hold > 0 {
			a.hold--
			return
		}
		a.playback.Step()
		a.run.Step(sim.ReadInput(a.playback))
		a.hold = a.fx.observe(a.run, float32(a.settings.Shake))
		a.hero.step(a.run)
		a.zone.step(a.run)
		return
	}
	if a.run.State() == sim.Dead {
		a.hero.step(a.run)
		a.zone.step(a.run)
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
	if a.env == nil {
		return core.Size{}
	}
	return a.env.Window()
}

// worldZoom returns how many canvas points a game point of the world covers in a window of size placed by layout, closer on a compact screen.
func worldZoom(c *content.Camera, layout screen.Placement, size core.Size) float32 {
	return camera.Zoom(c, float32(layout.VirtualSize.Width), float32(layout.VirtualSize.Height), float32(size.Height) < c.CompactBelow)
}

func fill() core.Style {
	return core.Style{Position: core.Absolute, Top: core.Pt(0), Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
}

// view lays out the game view, which hears the input and draws the run, the HUD and the screens over it, and the touch controls.
func (a *app) view() core.Node {
	gameView := core.View{
		TestID:    "game-view",
		Style:     fill(),
		Focusable: func() bool { return true },
		OnLayout: func(b core.Bounds) {
			a.viewSize = b.Size
			a.layTouch()
		},
		OnPan: a.panEditor,
		Children: []core.Node{
			core.Canvas{
				TestID:              "game-canvas",
				Label:               "Game",
				Style:               fill(),
				OnPress:             a.press,
				ResolutionScaleFunc: a.worldResolution,
				Draw: func(d *core.Drawing, size core.Size) {
					_ = a.frame.Get()
					a.paint(d, size, a.env.PixelRatio()*a.worldResolution(), layerWorld)
				},
			},
			// The HUD, screens and touch controls keep the screen's density, so their text stays sharp, and leave the pointer to the world's canvas under them.
			core.Canvas{
				TestID: "face-canvas",
				Style:  faceStyle(),
				Draw: func(d *core.Drawing, size core.Size) {
					_ = a.frame.Get()
					a.paint(d, size, a.env.PixelRatio(), layerFace)
					a.drawTouch(d)
					if t, ok := a.top().(*touchEditor); ok {
						drawTouchEditor(d, a, t)
					}
				},
			},
		},
	}
	a.actions.Attach(&gameView)
	a.touch.Attach(&gameView)
	a.devices.Attach(&gameView)
	// TouchControls.Attach claims the fingers on its controls to hold scroll views around the view still, and NSGo cancels every press under a claim, such as a tap on a station's prompt while a thumb holds the stick. No scroll view lies around this one, so it drops the claim; this can go once NSGo lets a claim keep the press.
	gameView.Responder = nil
	return core.View{
		Style:    core.Style{FlexGrow: 1, Background: core.RGB(0x10162b)},
		Children: []core.Node{gameView},
	}
}

// layer is a part of the game paint draws, each on a canvas of its own.
type layer int

const (
	// layerWorld is the world, graded and shaken, with the margins beside it.
	layerWorld layer = 1 << iota
	// layerFace is what stands over the world: the HUD and the screens.
	layerFace
	layerAll = layerWorld | layerFace
)

// worldDensity is how many canvas pixels the world's canvas draws a game point with at most where the canvas is filled on the CPU: the density of the 1080 tier of the art. NSGo's Apple backends fill a canvas's pixels on the CPU, and at a Retina screen's density the world, its scenery and the palette's full-screen blends held a level to a few frames a second; the other backends draw on the GPU.
const worldDensity = 1

// cpuCanvas reports whether NSGo fills canvases on the CPU here, as its Apple backends do.
var cpuCanvas = runtime.GOOS == "darwin" || runtime.GOOS == "ios"

// worldResolution is the world canvas's ResolutionScale: where the canvas is filled on the CPU, the fraction of the screen's density that draws a game point of the world with worldDensity pixels once zoomed, and 1 elsewhere or where the screen has no more pixels than that.
func (a *app) worldResolution() float32 {
	if a.env == nil || !cpuCanvas {
		return 1
	}
	box := a.stage().box
	layout := a.viewport.Layout(box.Size)
	pixels := layout.ScaleX * worldZoom(&a.content.Camera, layout, box.Size) * a.env.PixelRatio()
	if pixels <= worldDensity {
		return 1
	}
	return worldDensity / pixels
}

// faceStyle fills the game view with the face's canvas, which takes no pointer events.
func faceStyle() core.Style {
	s := fill()
	s.PointerEvents = core.PointerEventsNone
	return s
}

// paint draws the layers l of the game in the box of the stage in a view of size: the canvas in the middle and the margins beside it when the touch controls stand there. The art's tier is picked for the pixels a game point covers once zoomed, at ratio pixels to a view point.
func (a *app) paint(d *core.Drawing, size core.Size, ratio float32, l layer) {
	a.viewSize = size
	st := a.stage()
	box := st.box
	layout := a.viewport.Layout(box.Size)
	scale := layout.ScaleX
	a.zoom = worldZoom(&a.content.Camera, layout, box.Size)
	pixels := scale * a.zoom * ratio
	a.uiK = uiScale(scale)
	// The common art draws in the world's tier, and the interface's art in the tier of the pixels an interface point covers, each at its canvas's density.
	if l&layerWorld != 0 {
		if a.hero != nil {
			a.hero.tier = a.hero.art.tier(pixels, a.low)
		}
		if a.zone != nil {
			a.zone.tier, a.zone.scale = tierIndex(pixels, a.low), scale*a.zoom
		}
		kit.world = tierIndex(pixels, a.low)
	}
	if l&layerFace != 0 {
		kit.face = tierIndex(scale*a.uiK*ratio, a.low)
	}
	a.side, a.lift = 0, st.lift
	if scale > 0 {
		a.side = float32(box.Origin.X) / scale
	}
	d.Save()
	defer d.Restore()
	d.Translate(float32(box.Origin.X), float32(box.Origin.Y))
	a.viewport.Draw(d, box.Size, func(d *core.Drawing, virtual core.Size) {
		a.virtual = virtual
		a.ui = core.Size{Width: virtual.Width / core.Points(a.uiK), Height: virtual.Height / core.Points(a.uiK)}
		a.draw(d, virtual, l)
	})
}

// viewToGame converts a point of the game view to the game's canvas, ok false off the canvas, as in a margin beside it.
func (a *app) viewToGame(p core.Point) (core.Point, bool) {
	box := a.stage().box
	return a.viewport.ViewToGame(box.Size, core.Point{X: p.X - box.Origin.X, Y: p.Y - box.Origin.Y})
}

// gameToView converts a point of the game's canvas to the game view.
func (a *app) gameToView(p core.Point) core.Point {
	box := a.stage().box
	v := a.viewport.GameToView(box.Size, p)
	return core.Point{X: v.X + box.Origin.X, Y: v.Y + box.Origin.Y}
}

// draw draws the layers l of the game on the virtual canvas of size: the margins beside it and the world, shaken, then in interface points the HUD and the screen open over it.
func (a *app) draw(d *core.Drawing, size core.Size, l layer) {
	top := a.top()
	d.Save()
	defer d.Restore()
	solid := a.solid()
	if !solid && l&layerWorld != 0 {
		a.drawWorld(d, size)
	}
	if l&layerFace == 0 {
		return
	}
	d.Scale(a.uiK, a.uiK)
	if !solid {
		switch {
		case top == nil && inHub(a.run):
			a.drawHub(d, a.ui)
		case inHub(a.run):
			// The stations' screens hold the profile, not the run, so the run's bars stand down under them.
		case top == nil:
			drawHUD(d, a.run, a.ui, a.detail())
			a.drawStationPrompt(d)
		default:
			// A screen over the run leaves the HUD's bars, without the notices, choices and shops it would cover.
			drawBars(d, a.run, a.ui, a.detail())
		}
		if a.endingOn {
			drawEnding(d, a.ui)
		}
		if p := a.playback; p != nil {
			drawPlayback(d, a.ui, p.StepIndex(), p.TotalSteps())
		}
	}
	if top != nil {
		a.drawMenu(d, top, a.ui)
	}
}

// drawWorld draws the margins beside the virtual canvas of size and the world, shaken, with the hits' effects over it.
func (a *app) drawWorld(d *core.Drawing, size core.Size) {
	d.Save()
	defer d.Restore()
	sx, sy := a.fx.shakeOffset()
	cfg := &a.content.Camera
	if a.zoom == 0 {
		a.zoom = camera.Zoom(cfg, float32(size.Width), float32(size.Height), false)
	}
	w, h := float32(size.Width)/a.zoom, float32(size.Height)/a.zoom
	if a.cam == nil {
		a.cam = camera.New(cfg, w, h)
	}
	a.cam.Resize(w, h)
	var clear float32
	if a.lift {
		clear = cfg.TouchFloor * h
		a.cam.Lift(cfg.TouchLift*h, clear)
	} else {
		a.cam.Lift(0, 0)
	}
	a.cam.Follow(a.run)
	view := a.cam.View(a.run)
	view.X, view.Y = view.X+sx, view.Y+sy
	a.seen = view
	g := a.palettes.gradeOfRun(a.run)
	if a.side > 0 {
		drawMargins(d, a.run, view, a.zoom, a.side, g, a.zone)
		d.BeginPath().Rect(0, 0, float32(size.Width), float32(size.Height)).Clip().BeginPath()
	}
	drawWorld(d, a.run, view, a.zoom, g, a.hero, a.zone, clear)
	d.Save()
	d.Scale(a.zoom, a.zoom)
	d.Translate(-view.X, -view.Y)
	a.fx.drawWorld(d)
	d.Restore()
	a.fx.drawEdge(d, float32(size.Width), float32(size.Height))
}

// solid reports whether a screen open hides the world, as the title and the screens opened from it do.
func (a *app) solid() bool {
	for _, s := range a.stack {
		if s.page(a).solid {
			return true
		}
	}
	return false
}

// press acts on a tap or click on the canvas: the editor picks the control under it, the menu screen acts on what is under it, and a station's prompt acts at the station.
func (a *app) press(ev core.PressEvent) {
	if _, ok := a.top().(*touchEditor); ok {
		if i := a.controlAt(ev.Position); i >= 0 {
			a.top().(*touchEditor).sel = i
			return
		}
	}
	pt, ok := a.viewToGame(ev.Position)
	if !ok {
		return
	}
	pt = core.Point{X: pt.X / core.Points(a.uiK), Y: pt.Y / core.Points(a.uiK)}
	switch {
	case a.top() != nil:
		a.tapMenu(pt)
	case a.playing():
		if r, ok := a.stationPrompt(); ok && r.has(pt) {
			a.tapUp = true
		}
	}
}
