package main

import (
	"bytes"
	"io/fs"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/bots"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/screen"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
// TestMain bounds the tests, which play bots' runs and scale art, to half the cores, so a test run leaves the machine usable.
func TestMain(m *testing.M) {
	runtime.GOMAXPROCS(content.HalfTheCores())
	nsgotest.Main(m)
}

const frame = sim.StepDuration

// chinese starts the app on a phone set to Chinese, the language the tests read the screens in.
var chinese = nsgotest.Environment(core.Environment{Locale: "zh-Hans-CN", Lifecycle: core.LifecycleActive})

// startGame starts the app in a landscape phone-sized window, starts from the title as its first item does, and returns it with its app playing a run that sets out from the warm-up room, whose exit holding right reaches.
func startGame(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *app) {
	t.Helper()
	app, a := startFirstRun(t, opts...)
	a.newRun(sim.Unlocks{})
	app.Advance(2 * frame)
	return app, a
}

// startFirstRun starts the app as startGame does, playing the first run of a new profile, which opens with the tutorial.
func startFirstRun(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *app) {
	t.Helper()
	app, a := launch(t, opts...)
	if _, ok := a.top().(*titleScreen); !ok {
		t.Fatalf("the game opened on %T, want the title", a.top())
	}
	a.leaveTitle(false)
	app.Advance(2 * frame)
	return app, a
}

// launch starts the app in a landscape phone-sized window and returns it with its app, on the screen it opens on.
func launch(t *testing.T, opts ...nsgotest.Option) (*nsgotest.App, *app) {
	t.Helper()
	var a *app
	tapp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return newRoot(cx, func(g *app) { a = g })
	}, append([]nsgotest.Option{nsgotest.Size(844, 390), nsgotest.ManualFrames(), chinese}, opts...)...)
	tapp.Advance(3 * frame)
	if a == nil {
		t.Fatal("the game did not start")
	}
	return tapp, a
}

// controls is one way to play: a device that can hold right and hold jump.
type controls interface {
	right(down bool)
	jump(down bool)
}

type keyboard struct{ app *nsgotest.App }

func (k keyboard) right(down bool) {
	hold(down, func() { k.app.KeyDown("right") }, func() { k.app.KeyUp("right") })
}
func (k keyboard) jump(down bool) {
	hold(down, func() { k.app.KeyDown("space") }, func() { k.app.KeyUp("space") })
}

func hold(down bool, press, release func()) {
	if down {
		press()
	} else {
		release()
	}
}

type controller struct{ app *nsgotest.App }

func (c controller) right(down bool) { c.app.SetGamepadAxis(1, gamepad.AxisLeftX, value(down)) }
func (c controller) jump(down bool)  { c.app.SetGamepadButton(1, gamepad.ButtonSouth, value(down)) }

func value(down bool) float32 {
	if down {
		return 1
	}
	return 0
}

// touchscreen holds fingers on the on-screen controls, one finger per control as a player's two thumbs do. It reports touches with App.Report, since App.Touch gives every finger the same ID.
type touchscreen struct {
	app  *nsgotest.App
	a    *app
	down map[int]core.Point
	// at is where each button was pressed, where its finger lifts even if the button has gone since.
	at map[string]core.Point
}

func newTouchscreen(app *nsgotest.App, a *app) *touchscreen {
	return &touchscreen{app: app, a: a, down: map[int]core.Point{}, at: map[string]core.Point{}}
}

// frame returns where control id is on screen.
func (s *touchscreen) frame(id string) core.Bounds {
	for _, c := range s.a.touch.Controls() {
		if c.ID == id {
			return c.Frame
		}
	}
	panic("data/touch.yaml has no control " + id)
}

// push holds the stick pushed by dx, as a fraction of its size, or lets it go at 0.
func (s *touchscreen) push(dx float32) {
	f := s.frame("move")
	center := core.Point{X: f.Origin.X + f.Size.Width/2, Y: f.Origin.Y + f.Size.Height/2}
	if dx == 0 {
		s.finger(1, center, core.GestureEnded)
		return
	}
	s.finger(1, center, core.GestureBegan)
	s.app.Advance(frame)
	s.finger(1, core.Point{X: center.X + core.Points(dx)*f.Size.Width/2, Y: center.Y}, core.GestureChanged)
}

// press holds the finger on button id, or lifts it.
func (s *touchscreen) press(id string, down bool) {
	if down {
		f := s.frame(id)
		s.at[id] = core.Point{X: f.Origin.X + f.Size.Width/2, Y: f.Origin.Y + f.Size.Height/2}
		s.finger(2, s.at[id], core.GestureBegan)
	} else {
		s.finger(2, s.at[id], core.GestureEnded)
	}
}

func (s *touchscreen) right(down bool) { s.push(value(down)) }
func (s *touchscreen) jump(down bool)  { s.press(sim.ActionJump, down) }

// finger moves finger id to at in phase and reports every finger that is down, as a touch screen does.
func (s *touchscreen) finger(id int, at core.Point, phase core.GesturePhase) {
	if _, held := s.down[id]; !held && phase != core.GestureBegan {
		return
	}
	if phase == core.GestureEnded {
		delete(s.down, id)
	} else {
		s.down[id] = at
	}
	touches := []core.Touch{{ID: id, PagePosition: at, Changed: true}}
	for fid, p := range s.down {
		if fid != id {
			touches = append(touches, core.Touch{ID: fid, PagePosition: p})
		}
	}
	s.app.Report(nsgotest.Event{Kind: nsgotest.EventTouch, ID: s.app.Find("game-view").ID, Phase: phase, Touches: touches})
}

// play holds right until the room is cleared or limit passes, jumping whenever ground blocks the way.
func play(app *nsgotest.App, a *app, c controls, limit time.Duration) {
	c.right(true)
	held := 0
	for elapsed := time.Duration(0); elapsed < limit && a.cleared == 0; elapsed += frame {
		switch h := a.run.Hero(); {
		case held > 0:
			held--
			if held == 0 {
				c.jump(false)
			}
		case h.Grounded && wallAhead(a.run):
			c.jump(true)
			held = 18
		}
		app.Advance(frame)
	}
	c.right(false)
	if held > 0 {
		c.jump(false)
	}
	app.Advance(2 * frame)
}

// wallAhead reports whether ground stands just ahead of the hero's feet.
func wallAhead(run *sim.Run) bool {
	b := run.Hero().Box
	room := run.Room()
	rows := room.Rows()
	t := float32(room.TileSize)
	col, foot := int((b.Right()+t/3)/t), int((b.Bottom()-1)/t)
	return col < len(rows[foot]) && rows[foot][col] == content.GlyphGround
}

func TestKeyboardPlaythroughClearsTheRoom(t *testing.T) {
	app, a := startGame(t)
	play(app, a, keyboard{app}, 30*time.Second)
	if a.cleared != 1 {
		t.Fatalf("the keyboard run cleared %d rooms, the hero ending at %+v", a.cleared, a.run.Hero())
	}
}

func TestControllerPlaythroughClearsTheRoom(t *testing.T) {
	app, a := startGame(t)
	app.ConnectGamepad(1, "Test Controller")
	app.Advance(2 * frame)
	play(app, a, controller{app}, 30*time.Second)
	if a.cleared != 1 {
		t.Fatalf("the controller run cleared %d rooms, the hero ending at %+v", a.cleared, a.run.Hero())
	}
}

func TestTouchPlaythroughClearsTheRoom(t *testing.T) {
	app, a := startGame(t)
	play(app, a, newTouchscreen(app, a), 30*time.Second)
	if a.cleared != 1 {
		t.Fatalf("the touch run cleared %d rooms, the hero ending at %+v", a.cleared, a.run.Hero())
	}
}

func TestLeavingTheRoomEntersTheNextOnTheRoute(t *testing.T) {
	app, a := startGame(t)
	play(app, a, keyboard{app}, 30*time.Second)
	loc := a.run.Location()
	sx, _, _ := a.run.Room().Find(content.GlyphStart)
	start := float32((sx + 2) * a.run.Room().TileSize)
	if a.run.State() != sim.Playing || loc.Room != 1 || a.run.Hero().Box.X > start {
		t.Fatalf("after the first room, the run is %v in room %d with the hero at %+v, want playing from the start of room 1", a.run.State(), loc.Room, a.run.Hero().Box)
	}
}

type device struct {
	hold, release func(app *nsgotest.App, a *app)
}

func key(name string) device {
	return device{func(app *nsgotest.App, _ *app) { app.KeyDown(name) }, func(app *nsgotest.App, _ *app) { app.KeyUp(name) }}
}

func code(name string) device {
	return device{func(app *nsgotest.App, _ *app) { app.KeyCodeDown(name) }, func(app *nsgotest.App, _ *app) { app.KeyCodeUp(name) }}
}

func button(b gamepad.Button) device {
	return device{func(app *nsgotest.App, _ *app) {
		app.ConnectGamepad(1, "Test Controller")
		app.SetGamepadButton(1, b, 1)
	}, func(app *nsgotest.App, _ *app) { app.SetGamepadButton(1, b, 0) }}
}

func stick(axis gamepad.Axis, v float32) device {
	return device{func(app *nsgotest.App, _ *app) {
		app.ConnectGamepad(1, "Test Controller")
		app.SetGamepadAxis(1, axis, v)
	}, func(app *nsgotest.App, _ *app) { app.SetGamepadAxis(1, axis, 0) }}
}

func touchButton(id string) device {
	var s *touchscreen
	return device{func(app *nsgotest.App, a *app) {
		s = newTouchscreen(app, a)
		s.press(id, true)
	}, func(*nsgotest.App, *app) { s.press(id, false) }}
}

func touchStick(dx float32) device {
	var s *touchscreen
	return device{func(app *nsgotest.App, a *app) {
		s = newTouchscreen(app, a)
		s.push(dx)
	}, func(*nsgotest.App, *app) { s.push(0) }}
}

func TestEachMoveBindingMovesTheHero(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
		dir  float32
	}{
		{"left arrow", key("left"), -1},
		{"right arrow", key("right"), 1},
		{"A", code("KeyA"), -1},
		{"D", code("KeyD"), 1},
		{"dpad left", button(gamepad.ButtonDPadLeft), -1},
		{"dpad right", button(gamepad.ButtonDPadRight), 1},
		{"left stick left", stick(gamepad.AxisLeftX, -1), -1},
		{"left stick right", stick(gamepad.AxisLeftX, 1), 1},
		{"touch stick left", touchStick(-1), -1},
		{"touch stick right", touchStick(1), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			x := a.run.Hero().Box.X
			tc.dev.hold(app, a)
			app.Advance(200 * time.Millisecond)
			// The start is next to the left wall, so going left can only be seen in the hero turning.
			h := a.run.Hero()
			if tc.dir > 0 && h.Box.X-x < 20 {
				t.Fatalf("holding %s moved the hero %.1f points, want at least 20 right", tc.name, h.Box.X-x)
			}
			if h.Facing != int(tc.dir) {
				t.Fatalf("holding %s left the hero facing %d", tc.name, h.Facing)
			}
			tc.dev.release(app, a)
		})
	}
}

func TestEachVerticalBindingDrivesMoveY(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
		dir  float64
	}{
		{"up arrow", key("up"), 1},
		{"down arrow", key("down"), -1},
		{"W", code("KeyW"), 1},
		{"S", code("KeyS"), -1},
		{"dpad up", button(gamepad.ButtonDPadUp), 1},
		{"dpad down", button(gamepad.ButtonDPadDown), -1},
		{"left stick up", stick(gamepad.AxisLeftY, -1), 1},
		{"left stick down", stick(gamepad.AxisLeftY, 1), -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			tc.dev.hold(app, a)
			app.Advance(2 * frame)
			if got := a.actions.Axis(sim.AxisMoveY); got*tc.dir < 0.5 {
				t.Fatalf("holding %s reads move_y %v, want %v", tc.name, got, tc.dir)
			}
		})
	}
}

func TestEachJumpBindingJumps(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
	}{
		{"space", key("space")},
		{"K", code("KeyK")},
		{"south button", button(gamepad.ButtonSouth)},
		{"touch", touchButton(sim.ActionJump)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			if !a.run.Hero().Grounded {
				t.Fatal("the hero is not standing at the start")
			}
			y := a.run.Hero().Box.Y
			tc.dev.hold(app, a)
			top := y
			for range 20 {
				app.Advance(frame)
				top = min(top, a.run.Hero().Box.Y)
			}
			if rose := y - top; rose < 60 {
				t.Fatalf("holding %s raised the hero %.1f points, want at least a tile", tc.name, rose)
			}
		})
	}
}

func TestEachDodgeBindingDodges(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
	}{
		{"L", code("KeyL")},
		{"left shift", code("ShiftLeft")},
		{"east button", button(gamepad.ButtonEast)},
		{"touch", touchButton(sim.ActionDodge)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			if h := a.run.Hero(); h.Invulnerable || !h.DodgeReady {
				t.Fatalf("the hero starts %+v, want dodge ready", h)
			}
			tc.dev.hold(app, a)
			app.Advance(2 * frame)
			if h := a.run.Hero(); !h.Invulnerable || h.DodgeReady {
				t.Fatalf("pressing %s left the hero %+v, want dodging", tc.name, h)
			}
			tc.dev.release(app, a)
		})
	}
}

func TestEachAttackBindingSwingsTheKnife(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
	}{
		{"J", code("KeyJ")},
		{"west button", button(gamepad.ButtonWest)},
		{"touch", touchButton(sim.ActionAttack)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			tc.dev.hold(app, a)
			app.Advance(2 * frame)
			if h := a.run.Hero(); h.Hit != 1 {
				t.Fatalf("pressing %s left the hero %+v, want the first hit of the combo", tc.name, h)
			}
			tc.dev.release(app, a)
		})
	}
}

func TestEachSkillBindingThrowsTheBoomerang(t *testing.T) {
	for _, tc := range []struct {
		name string
		dev  device
	}{
		{"I", code("KeyI")},
		{"north button", button(gamepad.ButtonNorth)},
		{"touch", touchButton(sim.ActionSkill)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, a := startGame(t)
			tc.dev.hold(app, a)
			app.Advance(2 * frame)
			if flying := len(a.run.Blades()) > 0; !flying || a.run.Hero().SkillReady {
				t.Fatalf("pressing %s left the blade flying %v and the skill ready %v, want it thrown", tc.name, flying, a.run.Hero().SkillReady)
			}
			tc.dev.release(app, a)
		})
	}
}

// TestEachButtonActionHasAKeyAControllerButtonAndATouchButton checks that every button action presses from all three devices.
func TestEachButtonActionHasAKeyAControllerButtonAndATouchButton(t *testing.T) {
	for _, tc := range []struct {
		action string
		devs   map[string]device
	}{
		{sim.ActionAttack, map[string]device{"J": code("KeyJ"), "west": button(gamepad.ButtonWest), "touch": touchButton(sim.ActionAttack)}},
		{sim.ActionDodge, map[string]device{"L": code("KeyL"), "left shift": code("ShiftLeft"), "east": button(gamepad.ButtonEast), "touch": touchButton(sim.ActionDodge)}},
		{sim.ActionSkill, map[string]device{"I": code("KeyI"), "north": button(gamepad.ButtonNorth), "touch": touchButton(sim.ActionSkill)}},
		{sim.ActionJump, map[string]device{"touch": touchButton(sim.ActionJump)}},
	} {
		for name, dev := range tc.devs {
			t.Run(tc.action+"/"+name, func(t *testing.T) {
				app, a := startGame(t)
				dev.hold(app, a)
				app.Advance(2 * frame)
				if !a.actions.Pressed(tc.action) {
					t.Fatalf("holding %s does not press %s", name, tc.action)
				}
				dev.release(app, a)
				app.Advance(2 * frame)
				if a.actions.Pressed(tc.action) {
					t.Fatalf("releasing %s leaves %s pressed", name, tc.action)
				}
			})
		}
	}
}

func TestTouchLayoutPutsTheStickLeftFourButtonsRightAndPauseOnTop(t *testing.T) {
	// A 16:9 phone has no margins, so the controls stand over the world.
	_, a := startGame(t, nsgotest.Size(667, 375))
	view := a.currentViewSize()
	half := view.Width / 2
	buttons := map[string]bool{}
	for _, c := range a.touch.Controls() {
		right := c.Frame.Origin.X >= half
		switch {
		case c.Kind == input.TouchKindStick:
			if right {
				t.Errorf("the stick is on the right at %+v", c.Frame)
			}
		case c.Kind == input.TouchKindButton && a.touch.Button(c.ID).Action == ActionPause:
			if c.Frame.Origin.Y > view.Height/4 || c.Frame.Origin.X > half || c.Frame.Origin.X+c.Frame.Size.Width < half {
				t.Errorf("the pause button is at %+v, want it in the middle of the top", c.Frame)
			}
			buttons[ActionPause] = true
		case c.Kind == input.TouchKindButton:
			if !right {
				t.Errorf("button %s is on the left at %+v", c.ID, c.Frame)
			}
			buttons[a.touch.Button(c.ID).Action] = true
		}
	}
	for _, action := range []string{sim.ActionAttack, sim.ActionJump, sim.ActionDodge, sim.ActionSkill, ActionPause} {
		if !buttons[action] {
			t.Errorf("no touch button presses %s", action)
		}
	}
	if len(buttons) != 5 {
		t.Errorf("the touch buttons press %v, want exactly the four actions and pause", buttons)
	}
	if s := a.touch.Stick("move"); s == nil || s.AxisXName != sim.AxisMoveX || s.AxisYName != sim.AxisMoveY {
		t.Errorf("the stick drives %+v, want the move and move_y axes", s)
	}
}

func TestTouchLayoutIsCanonical(t *testing.T) {
	raw, err := fs.ReadFile(data.FS, touchFile)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := input.EncodeTouchLayout(loadTouchLayout())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, enc) {
		t.Fatalf("data/%s is not canonical; want:\n%s", touchFile, enc)
	}
}

// TestCanvasExpandsWithoutPixelScaling checks the 1920x1080 expand canvas: a wider screen shows more of the world instead of bars, at any scale.
func TestCanvasExpandsWithoutPixelScaling(t *testing.T) {
	v, ok := Project.Viewport()
	if !ok {
		t.Fatal("game.yaml declares no display")
	}
	if v.Width != 1920 || v.Height != 1080 || v.Mode != screen.ModeExpand || v.IntegerScale || v.PixelSnap {
		t.Fatalf("viewport = %+v, want 1920x1080 expand without integer scaling or pixel snapping", v)
	}
	p := v.Layout(core.Size{Width: 844, Height: 390})
	if p.VirtualSize.Height != 1080 || p.VirtualSize.Width <= 1920 || len(p.Bars) != 0 {
		t.Fatalf("a 844x390 phone gets %+v, want 1080 high, wider than 1920 and no bars", p)
	}
}

func TestRequestsLandscape(t *testing.T) {
	app := nsgotest.Start(t, Root, nsgotest.Size(844, 390), nsgotest.ManualFrames())
	if app.Orientation != core.OrientationLandscape {
		t.Fatalf("orientation = %v, want landscape", app.Orientation)
	}
}

func TestWatchingARecordingReplaysTheRun(t *testing.T) {
	raw, err := os.ReadFile(playtest.FileName)
	if err != nil {
		t.Skipf("playtest.yaml is not readable here: %v", err)
	}
	cfg, err := playtest.ParseConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Runs.Count, cfg.Runs.MaxDuration = 1, 20*time.Second
	res, err := playtest.Run(cfg, bots.NewSim, playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := res.Report.Runs[0]
	headless, err := sim.Start(content.Default(), want.Seed)
	if err != nil {
		t.Fatal(err)
	}
	for p := replay.NewPlayer(res.Recordings[0]); !p.Done() && headless.State() == sim.Playing; {
		p.Step()
		headless.Step(sim.ReadInput(p))
	}

	app, a := startGame(t)
	a.watch(res.Recordings[0])
	// The player's input does nothing while a recording plays.
	app.KeyDown("left")
	for i := 0; i < want.Steps+10 && a.run.State() == sim.Playing && !a.playback.Done(); i++ {
		app.Advance(frame)
	}
	app.KeyUp("left")
	if a.run.Steps() != want.Steps || a.run.Location() != headless.Location() || a.run.Hero().Box != headless.Hero().Box {
		t.Fatalf("the watched run is %v at %+v with the hero at %+v after %d steps, want %s at %+v with the hero at %+v after %d",
			a.run.State(), a.run.Location(), a.run.Hero().Box, a.run.Steps(), want.Outcome, headless.Location(), headless.Hero().Box, want.Steps)
	}
	app.Advance((replayPause + 2) * frame)
	if a.run.State() != sim.Playing || a.run.Steps() > 4 {
		t.Fatalf("after the pause the watched run is %v at step %d, want it playing again from the start", a.run.State(), a.run.Steps())
	}
}

// drawnText returns the text d fills, in order.
func drawnText(d *core.Drawing) []string {
	var out []string
	for _, op := range d.Ops {
		if op.Kind == core.DrawFillText {
			out = append(out, d.OpText(&op))
		}
	}
	return out
}

func TestTheChoiceShowsEachOptionsNameKindAndEffect(t *testing.T) {
	setLanguage(langZh)
	c := content.Default()
	ch := sim.Choice{Options: []sim.Option{{Kind: sim.OptionRelic, Relic: c.Relic("quicksand_bell")}, {Kind: sim.OptionParts, Amount: 30}, {Kind: sim.OptionWeapon, Weapon: c.Weapon("pole")}}, Ready: true}
	d := &core.Drawing{}
	drawChoice(d, ch, c.Tags, 1920, 1080)
	text := strings.Join(drawnText(d), "|")
	for _, want := range []string{"流沙铃", "普通 · 沙", "获得 30 个零件", "测杆", "武器", "撑杆跳", "左右选择"} {
		if !strings.Contains(text, want) {
			t.Errorf("the choice shows %q, want %q in it", text, want)
		}
	}
}

func TestTheShopShowsEachShelfsPriceAndTheButtons(t *testing.T) {
	setLanguage(langZh)
	c := content.Default()
	s := sim.Shop{Shelves: []sim.Shelf{
		{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100},
		{Kind: content.ShelfRelic, Relic: c.Relic("hourglass_shard"), Price: 100, Sold: true},
		{Kind: content.ShelfWeaponOrRare, Weapon: c.Weapon("longbow"), Price: 150},
		{Kind: content.ShelfHeal, Heal: 25, Price: 60},
	}, RerollPrice: 45, Ready: true}
	d := &core.Drawing{}
	drawShop(d, s, 80, c.Tags, 1920, 1080)
	text := strings.Join(drawnText(d), "|")
	for _, want := range []string{"零件 80", "流沙铃", "100 零件", "已售出", "长弓", "150 零件", "回复 25 点生命", "60 零件", "刷新 45 零件", "离开", "左右选择"} {
		if !strings.Contains(text, want) {
			t.Errorf("the shop shows %q, want %q in it", text, want)
		}
	}
}

func TestTheFirstRunTeachesWithTheKeysOfTheDeviceInUse(t *testing.T) {
	app, a := startFirstRun(t)
	l, ok := a.run.Lesson()
	if !a.run.Tutorial() || !ok || l.ID != "move" {
		t.Fatalf("the first run opens in lesson %+v, %v, want the tutorial's first", l, ok)
	}
	prompt := func() string {
		lines, _ := lessonLines(a.run, l)
		return strings.Join(lines, "\n")
	}
	app.KeyDown("right")
	app.Advance(2 * frame)
	app.KeyUp("right")
	app.Advance(frame)
	if p := prompt(); !strings.Contains(p, "空格") || !strings.Contains(p, "J") {
		t.Errorf("with the keyboard the prompts read %q, want the jump and attack keys", p)
	}
	app.ConnectGamepad(1, "Xbox Wireless Controller")
	app.Advance(2 * frame)
	controller{app}.jump(true)
	app.Advance(2 * frame)
	controller{app}.jump(false)
	app.Advance(frame)
	if p := prompt(); !strings.Contains(p, "按 A 跳跃") {
		t.Errorf("with a controller the prompts read %q, want its A button", p)
	}
	s := newTouchscreen(app, a)
	s.jump(true)
	app.Advance(frame)
	s.jump(false)
	app.Advance(frame)
	if p := prompt(); !strings.Contains(p, "「跳跃」键") {
		t.Errorf("with touch the prompts read %q, want the jump button", p)
	}
}

// TestTheWorldCanvasDrawsNoMorePixelsThanTheArtWhereCanvasesFillOnTheCPU checks a Retina desktop window: on macOS and iOS the world's canvas draws a game point with the 1080 tier's one pixel, and elsewhere at the screen's density.
func TestTheWorldCanvasDrawsNoMorePixelsThanTheArtWhereCanvasesFillOnTheCPU(t *testing.T) {
	_, a := launch(t, nsgotest.Size(1280, 720), nsgotest.Environment(core.Environment{Locale: "zh-Hans-CN", Lifecycle: core.LifecycleActive, PixelRatio: 2}))
	box := a.stage().box
	layout := a.viewport.Layout(box.Size)
	pixels := layout.ScaleX * worldZoom(&a.content.Camera, layout, box.Size) * 2 * a.worldResolution()
	want := float32(2)
	if cpuCanvas {
		want = worldDensity
	}
	if math.Abs(float64(pixels-want)) > 0.01 {
		t.Fatalf("the world's canvas draws %.2f pixels a game point, want %v", pixels, want)
	}
}
