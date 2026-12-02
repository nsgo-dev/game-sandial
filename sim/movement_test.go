package sim

import "testing"

func TestTheHeroJumpsOnceMoreInTheAirUntilItLands(t *testing.T) {
	r := testRun(t, flat)
	floor := r.body.Bounds().Bottom()
	if h := r.Hero(); h.AirJumps != r.content.Player.AirJumps || h.AirJumps < 1 {
		t.Fatalf("standing, the hero has %d air jumps, want player.yaml's %d", h.AirJumps, r.content.Player.AirJumps)
	}
	r.Step(Input{Jump: true})
	r.Step(Input{})
	stepUntil(t, r, Input{}, 2*StepRate, func() bool { return r.body.VY > 0 })
	single := r.body.Bounds().Bottom()
	for range r.content.Player.AirJumps {
		r.Step(Input{Jump: true})
		if _, ok := eventOf(r.Events(), EventAirJump); !ok || r.body.VY >= 0 {
			t.Fatalf("a press in the air reported %v at %v, want an air jump rising", kinds(r.Events()), r.body.VY)
		}
		r.Step(Input{})
	}
	stepUntil(t, r, Input{}, 2*StepRate, func() bool { return r.body.VY > 0 })
	if top := r.body.Bounds().Bottom(); top >= single {
		t.Fatalf("the air jump peaked at %v, want above the single jump's %v", top, single)
	}
	r.Step(Input{Jump: true})
	if _, ok := eventOf(r.Events(), EventAirJump); ok || r.body.VY < 0 {
		t.Fatalf("a press with no air jump left reported %v at %v, want the hero still falling", kinds(r.Events()), r.body.VY)
	}
	r.Step(Input{})
	stepUntil(t, r, Input{}, 3*StepRate, func() bool { return r.body.Grounded })
	if r.body.Bounds().Bottom() != floor {
		t.Fatalf("landed at %v, want the floor at %v", r.body.Bounds().Bottom(), floor)
	}
	if h := r.Hero(); h.AirJumps != r.content.Player.AirJumps {
		t.Fatalf("landing left %d air jumps, want %d back", h.AirJumps, r.content.Player.AirJumps)
	}
}

// wallRoom stands a wall four tiles tall right of the start, out of a single jump's height but within the hero's reach above it.
const wallRoom = "#............#\n" +
	"#............#\n" +
	"#...........E#\n" +
	"#......#######\n" +
	"#......#######\n" +
	"#......#######\n" +
	"#P.....#######\n" +
	"##############\n"

func TestAJumpIntoALedgePullsTheHeroUpOntoIt(t *testing.T) {
	r := testRun(t, wallRoom)
	top := 3 * r.tile
	if rise := r.movement.JumpSpeed * r.movement.JumpSpeed / (2 * r.movement.Gravity); r.body.Bounds().Bottom()-rise <= top {
		t.Fatalf("a single jump of %v clears the wall; the test wants one that falls short", rise)
	}
	right := Input{MoveX: 1}
	stepUntil(t, r, right, 2*StepRate, func() bool { return r.body.OnRightWall })
	climbed := false
	r.Step(Input{MoveX: 1, Jump: true})
	for range 2 * StepRate {
		r.Step(Input{MoveX: 1, Jump: true})
		if _, ok := eventOf(r.Events(), EventLedge); ok {
			climbed = true
			break
		}
	}
	if !climbed {
		t.Fatalf("a jump into the wall never caught its ledge: hero %+v", r.Hero())
	}
	if !r.Hero().Climbing {
		t.Fatal("catching the ledge did not start the climb")
	}
	stepUntil(t, r, Input{}, StepRate, func() bool { return !r.Hero().Climbing })
	r.Step(Input{})
	if b := r.body.Bounds(); !r.body.Grounded || b.Bottom() != top || b.X < 7*r.tile {
		t.Fatalf("the climb left the hero at %+v, grounded %v; want it standing on the wall's top at %v", b, r.body.Grounded, top)
	}
}

func TestTheHeroCatchesNoLedgeWithoutPushingTowardIt(t *testing.T) {
	r := testRun(t, wallRoom)
	stepUntil(t, r, Input{MoveX: 1}, 2*StepRate, func() bool { return r.body.OnRightWall })
	r.Step(Input{Jump: true})
	for range 2 * StepRate {
		r.Step(Input{Jump: true})
		if r.Hero().Climbing {
			t.Fatal("the hero pulled up onto a ledge it did not push toward")
		}
	}
}

// bridgeRoom has the hero start on a one-way ledge over the floor.
const bridgeRoom = "#.........#\n" +
	"#P........#\n" +
	"#===......#\n" +
	"#.........#\n" +
	"#........E#\n" +
	"###########\n"

func TestDownAndJumpDropsThroughAOneWayFloor(t *testing.T) {
	r := testRun(t, bridgeRoom)
	ledge, floor := 2*r.tile, 5*r.tile
	if r.body.Bounds().Bottom() != ledge {
		t.Fatalf("the hero stands at %v, want on the ledge at %v", r.body.Bounds().Bottom(), ledge)
	}
	r.Step(Input{MoveY: -1, Jump: true})
	if _, ok := eventOf(r.Events(), EventDrop); !ok || r.body.VY < 0 {
		t.Fatalf("down and jump on the ledge reported %v at %v, want a drop", kinds(r.Events()), r.body.VY)
	}
	stepUntil(t, r, Input{MoveY: -1}, 2*StepRate, func() bool { return r.body.Grounded })
	if b := r.body.Bounds().Bottom(); b != floor {
		t.Fatalf("the drop landed at %v, want the floor at %v", b, floor)
	}
	if r.body.OneWayDrop {
		t.Fatal("the drop still passes one-way floors once through")
	}
	// On solid ground the same presses jump.
	r.Step(Input{})
	r.Step(Input{MoveY: -1, Jump: true})
	if _, ok := eventOf(r.Events(), EventDrop); ok || r.body.VY >= 0 {
		t.Fatalf("down and jump on the floor reported %v at %v, want a jump", kinds(r.Events()), r.body.VY)
	}
}

func TestAFallCatchesNoLedge(t *testing.T) {
	r := testRun(t, wallRoom)
	// Falling, not jumping, past the wall's top while pushing into it.
	b := r.body.Bounds()
	r.body.Translate(7*r.tile-b.Right(), 3*r.tile+20-b.Bottom())
	r.body.Grounded = false
	for range StepRate {
		r.Step(Input{MoveX: 1})
		if r.Hero().Climbing {
			t.Fatal("a fall past the ledge pulled the hero up onto it")
		}
	}
}
