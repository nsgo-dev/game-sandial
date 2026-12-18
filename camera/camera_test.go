package camera

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
)

func newRun(t *testing.T) *sim.Run {
	t.Helper()
	run, err := sim.New(content.Default())
	if err != nil {
		t.Fatal(err)
	}
	return run
}

func TestTheViewBringsTheHeroCloser(t *testing.T) {
	c := content.Default()
	cfg := &c.Camera
	for _, tc := range []struct {
		name         string
		w, h         float32
		compact      bool
		least, most  float32
		wantW, wantH float32
	}{
		{"desktop", 1920, 1080, false, 0.11, 0.13, 1280, 720},
		{"wide desktop", 2560, 1080, false, 0.11, 0.13, 1706, 720},
		{"phone", 2340, 1080, true, 0.13, 0.15, 1300, 600},
	} {
		k := Zoom(cfg, tc.w, tc.h, tc.compact)
		w, h := tc.w/k, tc.h/k
		if int(w) != int(tc.wantW) || int(h) != int(tc.wantH) {
			t.Errorf("a %s canvas of %vx%v shows %vx%v game points, want %vx%v", tc.name, tc.w, tc.h, w, h, tc.wantW, tc.wantH)
		}
		if share := float32(c.Player.Height) / h; share < tc.least || share > tc.most {
			t.Errorf("on a %s the hero is %.3f of the view's height, want %v to %v", tc.name, share, tc.least, tc.most)
		}
	}
}

func TestTheViewStaysInsideTheRoom(t *testing.T) {
	run := newRun(t)
	cfg := &run.Content().Camera
	cam := New(cfg, 1280, 720)
	cam.Follow(run)
	v := cam.View(run)
	_, rh := run.Size()
	if v.X != 0 || v.Bottom() != rh {
		t.Fatalf("at the start the view is %+v, want it at the room's left and bottom", v)
	}
	rw, _ := run.Size()
	cam.Resize(rw+200, 720)
	if v := cam.View(run); v.X != -100 {
		t.Fatalf("a view wider than the room starts at %v, want it centered at -100", v.X)
	}
}

func TestTheViewLeadsTheWayTheHeroTravels(t *testing.T) {
	run := newRun(t)
	cfg := &run.Content().Camera
	cam := New(cfg, 640, 360)
	for range 120 {
		run.Step(sim.Input{MoveX: 1})
		cam.Follow(run)
	}
	hx, _ := run.Hero().Box.Center()
	v := cam.View(run)
	if lead := v.X + v.W/2 - hx; lead != cfg.Lead {
		t.Fatalf("running right the view looks %v ahead, want %v", lead, cfg.Lead)
	}
	run.Step(sim.Input{MoveX: -1})
	cam.Follow(run)
	hx, _ = run.Hero().Box.Center()
	v = cam.View(run)
	step := cfg.LeadSpeed * float32(sim.StepDuration.Seconds())
	if lead := v.X + v.W/2 - hx; lead < cfg.Lead-step-0.01 {
		t.Fatalf("one step after turning the view looks %v ahead, want it to swing over at most %v a step", lead, step)
	}
}

func TestAJumpLeavesTheViewStill(t *testing.T) {
	run := newRun(t)
	cfg := run.Content().Camera
	// A view short enough to leave room above and below the hero shows the dead zone at work.
	cfg.Height = 200
	cam := New(&cfg, 640, 200)
	for range 30 {
		run.Step(sim.Input{})
		cam.Follow(run)
	}
	y := cam.View(run).Y
	_, top := run.Hero().Box.Center()
	run.Step(sim.Input{Jump: true})
	cam.Follow(run)
	for i := 0; i < 200 && !run.Hero().Grounded; i++ {
		run.Step(sim.Input{Jump: true})
		cam.Follow(run)
		_, hy := run.Hero().Box.Center()
		top = min(top, hy)
		if got := cam.View(run).Y; got != y {
			t.Fatalf("%d steps into a jump the view moved from %v to %v", i, y, got)
		}
	}
	if _, hy := run.Hero().Box.Center(); hy-top < 100 {
		t.Fatalf("the hero rose only %v, too little to test the dead zone", hy-top)
	}
}

func TestEnteringARoomCutsToTheHero(t *testing.T) {
	run := newRun(t)
	cam := New(&run.Content().Camera, 640, 360)
	cam.Follow(run)
	other := newRun(t)
	for range 90 {
		other.Step(sim.Input{MoveX: 1})
	}
	cam.Follow(other)
	hx, _ := other.Hero().Box.Center()
	if v := cam.View(other); v.X+v.W/2 < hx {
		t.Fatalf("after the hero moved far the view is at %+v, want it cut to the hero at %v", v, hx)
	}
}

func TestTheLiftKeepsTheGroundAboveTouchControls(t *testing.T) {
	run := newRun(t)
	cfg := &run.Content().Camera
	cam := New(cfg, 1067, 600)
	cam.Follow(run)
	_, rh := run.Size()
	ground := run.Hero().Box.Bottom()
	plain := cam.View(run)
	cam.Lift(cfg.TouchLift*600, cfg.TouchFloor*600)
	v := cam.View(run)
	if v.Bottom() != rh+cfg.TouchFloor*600 {
		t.Fatalf("lifted on the room's floor the view ends at %v, want %v past the room's bottom %v", v.Bottom(), cfg.TouchFloor*600, rh)
	}
	if below, was := (v.Bottom()-ground)/v.H, (plain.Bottom()-ground)/plain.H; below < cfg.TouchFloor || below <= was {
		t.Fatalf("lifted the ground stands %.2f of the view above its bottom, unlifted %.2f; want at least %v", below, was, cfg.TouchFloor)
	}
	cam.Lift(0, 0)
	if v := cam.View(run); v != plain {
		t.Fatalf("lifting nothing leaves the view at %+v, want %+v", v, plain)
	}
}
