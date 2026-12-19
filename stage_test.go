package main

import (
	"bytes"
	"io/fs"
	"testing"

	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
)

// gameAspect is the shape of the game's canvas, width to height.
func gameAspect(t *testing.T) float64 {
	t.Helper()
	v, _ := Project.Viewport()
	return float64(v.Width / v.Height)
}

// The screens the stage is checked on, in landscape points with their safe insets.
var stageScreens = []struct {
	name string
	size core.Size
	safe core.Edges
	wide bool
}{
	{"19.5:9 phone", core.Size{Width: 844, Height: 390}, core.Edges{}, true},
	{"19.5:9 phone with a notch", core.Size{Width: 852, Height: 393}, core.Edges{Left: 59, Right: 59, Bottom: 21}, true},
	{"20:9 phone", core.Size{Width: 915, Height: 412}, core.Edges{Left: 24}, true},
	{"18:9 phone", core.Size{Width: 780, Height: 360}, core.Edges{}, true},
	{"16:9 phone", core.Size{Width: 667, Height: 375}, core.Edges{}, false},
	{"tablet", core.Size{Width: 1180, Height: 820}, core.Edges{Bottom: 20}, false},
}

func TestWideScreensPutTheControlsInTheMarginsBesideTheGame(t *testing.T) {
	aspect := gameAspect(t)
	for _, sc := range stageScreens {
		for _, s := range []settings{{}, {Mirrored: true}, {Mirrored: true, WideTouch: map[string]touchEdit{"jump": {X: 300, Y: -40, Scale: 1.6}, "move": {X: -30}}}} {
			st := stageOf(sc.size, sc.safe, aspect, true)
			if st.set.wide != sc.wide || st.lift == sc.wide {
				t.Errorf("%s: the controls stand in the margins %v and over a lifted world %v, want margins %v", sc.name, st.set.wide, st.lift, sc.wide)
				continue
			}
			box := st.box
			if !sc.wide {
				if box != (core.Bounds{Size: sc.size}) {
					t.Errorf("%s: the game stands in %+v, want the whole screen", sc.name, box)
				}
				continue
			}
			if got := float64(box.Size.Width / box.Size.Height); got < aspect-0.001 || got > aspect+0.001 || box.Size.Height != sc.size.Height || box.Origin.X*2+box.Size.Width != sc.size.Width {
				t.Errorf("%s: the game stands in %+v, want the middle of the screen at its own aspect %v", sc.name, box, aspect)
			}
			l := editedLayout(st.set, s)
			tc, err := input.NewTouchControls(nil, l)
			if err != nil {
				t.Fatal(err)
			}
			tc.Resize(sc.size, st.safe)
			for _, c := range tc.Controls() {
				f := c.Frame
				if f.Origin.X+f.Size.Width > box.Origin.X+0.01 && f.Origin.X < box.Origin.X+box.Size.Width-0.01 {
					t.Errorf("%s with %+v: %s stands at %+v, over the game in %+v", sc.name, s, c.ID, f, box)
				}
				if f.Origin.Y < sc.safe.Top || f.Origin.Y+f.Size.Height > sc.size.Height-sc.safe.Bottom {
					t.Errorf("%s with %+v: %s stands at %+v, past the safe top or bottom", sc.name, s, c.ID, f)
				}
			}
		}
	}
	if st := stageOf(core.Size{Width: 844, Height: 390}, core.Edges{}, aspect, false); st.set.wide || st.lift || st.box.Origin.X != 0 {
		t.Errorf("without touch controls the stage is %+v, want the whole screen unlifted", st)
	}
}

func TestTheMarginLayoutMatchesTheLayoutOverTheWorld(t *testing.T) {
	if len(wideTouch.Controls) != len(baseTouch.Controls) {
		t.Fatalf("data/%s has %d controls, data/%s %d", wideTouchFile, len(wideTouch.Controls), touchFile, len(baseTouch.Controls))
	}
	for i, c := range wideTouch.Controls {
		b := baseTouch.Controls[i]
		if c.ID != b.ID || c.Kind != b.Kind || c.Action != b.Action || c.AxisX != b.AxisX || c.AxisY != b.AxisY {
			t.Errorf("control %d of data/%s is %s driving %q, want %s driving %q as data/%s has it", i, wideTouchFile, c.ID, c.Action, b.ID, b.Action, touchFile)
		}
		if hs, _ := anchorSides(c.Anchor); hs == 0 {
			t.Errorf("%s in data/%s is anchored %s, want it against a side so it stays in a margin", c.ID, wideTouchFile, c.Anchor)
		}
	}
	raw, err := fs.ReadFile(data.FS, wideTouchFile)
	if err != nil {
		t.Fatal(err)
	}
	enc, err := input.EncodeTouchLayout(wideTouch)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, enc) {
		t.Fatalf("data/%s is not canonical; want:\n%s", wideTouchFile, enc)
	}
}

func TestTheEditorMovesControlsWithinTheMargins(t *testing.T) {
	app, a := startGame(t)
	a.touchDevice = true
	a.touch.SetVisible(true)
	app.Advance(2 * frame)
	st := a.stage()
	if !st.set.wide {
		t.Fatalf("a 19.5:9 phone with touch controls shows the stage %+v, want the controls in the margins", st)
	}
	before := frameOf(a, sim.ActionJump)
	if before.Origin.X < st.box.Origin.X+st.box.Size.Width {
		t.Fatalf("the jump button stands at %+v, over the game in %+v", before, st.box)
	}
	a.pause()
	a.openScreen(&settingsScreen{tab: 2})
	tapItem(t, app, a, "调整触屏按键")
	if _, ok := a.top().(*touchEditor); !ok {
		t.Fatalf("the touch settings opened %T", a.top())
	}
	jump := len(a.editedFrames())
	for i, c := range wideTouch.Controls {
		if c.ID == sim.ActionJump {
			jump = i
		}
	}
	center := core.Point{X: before.Origin.X + before.Size.Width/2, Y: before.Origin.Y + before.Size.Height/2}
	app.DragAt("game-view", center, core.Point{X: -100, Y: -30}, core.Point{X: -300, Y: -60})
	app.Advance(2 * frame)
	moved := a.editedFrames()[jump]
	if moved.Origin.Y > before.Origin.Y-50 {
		t.Fatalf("dragging the jump button 60 up moved it from %+v to %+v", before.Origin, moved.Origin)
	}
	if moved.Origin.X < st.box.Origin.X+st.box.Size.Width-0.01 {
		t.Fatalf("dragging the jump button far left took it to %+v, over the game in %+v", moved, st.box)
	}
	if _, ok := a.settings.WideTouch[sim.ActionJump]; !ok || len(a.settings.Touch) != 0 {
		t.Fatalf("the edit was kept as %+v over the world and %+v in the margins, want it in the margins only", a.settings.Touch, a.settings.WideTouch)
	}
	tapItem(t, app, a, "完成")
	tapItem(t, app, a, "返回")
	a.resume()
	app.Advance(2 * frame)
	if f := frameOf(a, sim.ActionJump); f != moved {
		t.Fatalf("back in the run the jump button stands at %+v, want the edited %+v", f, moved)
	}
}
