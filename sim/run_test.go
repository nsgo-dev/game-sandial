package sim

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// testRun starts a run of tiles with the embedded hero and movement tables and lets the hero settle onto the ground.
func testRun(t *testing.T, tiles string) *Run {
	t.Helper()
	c := *content.Default()
	c.Room = &content.Room{Version: 1, Name: "Test", TileSize: 60, Tiles: tiles}
	if err := c.Room.Validate(); err != nil {
		t.Fatal(err)
	}
	r, err := New(&c)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		r.Step(Input{})
	}
	return r
}

// stepUntil steps r with in until done, failing after limit steps.
func stepUntil(t *testing.T, r *Run, in Input, limit int, done func() bool) {
	t.Helper()
	for range limit {
		if done() {
			return
		}
		r.Step(in)
	}
	if !done() {
		t.Fatalf("not done after %d steps: hero %+v, state %v", limit, r.Hero(), r.State())
	}
}

func TestTheHeroStartsStandingOnTheGround(t *testing.T) {
	r, err := New(content.Default())
	if err != nil {
		t.Fatal(err)
	}
	r.Step(Input{})
	h := r.Hero()
	if !h.Grounded || h.VX != 0 {
		t.Fatalf("hero at the start = %+v, want grounded at rest", h)
	}
}

func TestRunningRightReachesTheExit(t *testing.T) {
	r := testRun(t, "#........#\n#P.....E.#\n##########\n")
	stepUntil(t, r, Input{MoveX: 1}, 4*StepRate, func() bool { return r.State() == Cleared })
	if r.Hero().Facing != 1 {
		t.Error("the hero does not face right after running right")
	}
	x := r.Hero().Box.X
	r.Step(Input{MoveX: -1})
	if r.Hero().Box.X != x {
		t.Error("the hero still moves after clearing the room")
	}
}

func TestRunningLeftFacesLeft(t *testing.T) {
	r := testRun(t, "#........#\n#E....P..#\n##########\n")
	x := r.Hero().Box.X
	for range 20 {
		r.Step(Input{MoveX: -1})
	}
	if h := r.Hero(); h.Box.X >= x || h.Facing != -1 {
		t.Fatalf("after running left the hero is at %v facing %d, want left of %v facing -1", h.Box.X, h.Facing, x)
	}
}

func TestHoldingJumpJumpsHigherThanTappingIt(t *testing.T) {
	rise := func(held int) float32 {
		r := testRun(t, "#........#\n#........#\n#........#\n#........#\n#P.....E.#\n##########\n")
		y := r.Hero().Box.Y
		top := y
		for i := range 60 {
			r.Step(Input{Jump: i < held})
			top = min(top, r.Hero().Box.Y)
		}
		return y - top
	}
	tap, hold := rise(2), rise(40)
	if tap < 30 {
		t.Fatalf("a tapped jump rose %.1f points, want a visible hop", tap)
	}
	if hold <= tap*1.3 {
		t.Fatalf("a held jump rose %.1f points against a tap's %.1f, want clearly higher", hold, tap)
	}
}

func TestHoldingJumpDoesNotJumpAgainOnLanding(t *testing.T) {
	r := testRun(t, "#........#\n#........#\n#........#\n#P.....E.#\n##########\n")
	stepUntil(t, r, Input{Jump: true}, 30, func() bool { return !r.Hero().Grounded })
	stepUntil(t, r, Input{Jump: true}, 3*StepRate, func() bool { return r.Hero().Grounded })
	for range 30 {
		r.Step(Input{Jump: true})
		if !r.Hero().Grounded {
			t.Fatal("holding jump after landing jumped again")
		}
	}
}

func TestTheHeroJumpsUpThroughALedgeAndStandsOnIt(t *testing.T) {
	r := testRun(t, "#........#\n#........#\n#........#\n#..====..#\n#........#\n#P.....E.#\n##########\n")
	stepUntil(t, r, Input{MoveX: 1}, StepRate, func() bool { return r.Hero().Box.X > 3*60+10 })
	ledgeTop := float32(3 * 60)
	stepUntil(t, r, Input{Jump: true}, 2*StepRate, func() bool {
		h := r.Hero()
		return h.Grounded && h.Box.Bottom() <= ledgeTop+0.5
	})
}

func TestARunReplaysExactlyFromItsInputs(t *testing.T) {
	play := func() Hero {
		r, err := New(content.Default())
		if err != nil {
			t.Fatal(err)
		}
		for i := range 10 * StepRate {
			r.Step(Input{MoveX: 1, Jump: i%37 < 14})
		}
		return r.Hero()
	}
	if a, b := play(), play(); a != b {
		t.Fatalf("two runs of the same inputs ended apart: %+v and %+v", a, b)
	}
}

type fakeSource map[string]float64

func (s fakeSource) Pressed(name string) bool { return s[name] != 0 }
func (s fakeSource) Axis(name string) float64 { return s[name] }

func TestReadInputReadsEveryActionByName(t *testing.T) {
	got := ReadInput(fakeSource{AxisMoveX: -1, AxisMoveY: 0.5, ActionJump: 1, ActionAttack: 1, ActionDodge: 1, ActionSkill: 1})
	want := Input{MoveX: -1, MoveY: 0.5, Jump: true, Attack: true, Dodge: true, Skill: true}
	if got != want {
		t.Fatalf("ReadInput = %+v, want %+v", got, want)
	}
}

// fallOffLedge walks the hero off the right end of a raised floor and returns the run on the step it leaves the ground, with no air jumps left, so a press in the air jumps only from the ground.
func fallOffLedge(t *testing.T) *Run {
	t.Helper()
	r := testRun(t, "#..........#\n#..........#\n#..........#\n#P.........#\n####.......#\n#.........E#\n############\n")
	stepUntil(t, r, Input{MoveX: 1}, 2*StepRate, func() bool { return !r.Hero().Grounded })
	r.airJumps = 0
	return r
}

func TestJumpingJustAfterLeavingALedgeStillJumps(t *testing.T) {
	coyote := steps(content.Default().Player.CoyoteTime)
	for _, tc := range []struct {
		late  int
		jumps bool
	}{{0, true}, {coyote - 2, true}, {coyote + 2, false}} {
		r := fallOffLedge(t)
		for range tc.late {
			r.Step(Input{MoveX: 1})
		}
		r.Step(Input{MoveX: 1, Jump: true})
		if jumped := r.Hero().VY < 0; jumped != tc.jumps {
			t.Errorf("jumping %d steps after leaving the ledge (coyote time %d steps): jumped %v, want %v", tc.late, coyote, jumped, tc.jumps)
		}
	}
}

func TestJumpPressedJustBeforeLandingJumpsOnLanding(t *testing.T) {
	buffer := steps(content.Default().Player.JumpBuffer)
	for _, tc := range []struct {
		early int
		jumps bool
	}{{buffer - 2, true}, {buffer + 4, false}} {
		r := fallOffLedge(t)
		// Find how many steps the fall lasts, then replay it pressing jump tc.early steps before landing.
		probe := fallOffLedge(t)
		fall := 0
		for ; !probe.Hero().Grounded; fall++ {
			probe.Step(Input{})
		}
		jumped := false
		for i := range fall + 2 {
			r.Step(Input{Jump: i == fall-tc.early})
			if i >= fall-1 && r.Hero().VY < 0 {
				jumped = true
			}
		}
		if jumped != tc.jumps {
			t.Errorf("pressing jump %d steps before landing (jump buffer %d steps): jumped %v, want %v", tc.early, buffer, jumped, tc.jumps)
		}
	}
}
