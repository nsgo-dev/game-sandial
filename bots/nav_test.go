package bots

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// tallRoom returns the grid and baskets of a canyon layout as a bot sees them, each basket waiting at the bottom of its shaft.
func tallRoom(t *testing.T, name string) (*content.Room, physics.TileGrid, []sim.Basket) {
	t.Helper()
	room := content.Default().Layouts[name]
	if room == nil {
		t.Fatalf("no layout %s", name)
	}
	tile := float32(room.TileSize)
	var baskets []sim.Basket
	for _, s := range room.Shafts() {
		shaft := box(float32(s.Col0)*tile, float32(s.Row0)*tile, float32(s.Col1-s.Col0+1)*tile, float32(s.Row1-s.Row0+1)*tile)
		baskets = append(baskets, sim.Basket{Shaft: shaft, Box: box(shaft.X, shaft.Bottom(), shaft.W, tile/4)})
	}
	return room, room.Grid(), baskets
}

func TestIloPlansAClimbFromTheStartToTheExitOfEveryCanyonRoom(t *testing.T) {
	for _, name := range []string{"canyon_terraces", "canyon_dwellings", "canyon_square"} {
		room, grid, baskets := tallRoom(t, name)
		m := newNavMap(grid, baskets)
		sx, sy, _ := room.Find(content.GlyphStart)
		ex, ey, _ := room.Find(content.GlyphExit)
		p := m.path(node{sx, sy}, node{ex, ey})
		if len(p) == 0 {
			t.Fatalf("%s: no plan from the start to the exit", name)
		}
		if p[len(p)-1].to != (node{ex, ey}) {
			t.Fatalf("%s: the plan ends at %v, want the exit", name, p[len(p)-1].to)
		}
	}
}

func TestIloClimbsTowardAnEnemyOnAnotherLevelAndKeepsAfterItOutOfSight(t *testing.T) {
	_, grid, baskets := tallRoom(t, "canyon_terraces")
	w := content.Default().Weapon("dagger")
	hero := box(2*60+8, 28*60-84, 44, 84)
	obs := &Observation{
		Grid: grid, Baskets: baskets, Hero: sim.Hero{Box: hero, Facing: 1, Grounded: true, DodgeReady: true},
		Weapon: w, Reach: float32(w.Reach), View: box(0, 18*60, viewW, viewH),
		Enemies: []sim.Enemy{{ID: "city_defense_mech", Behavior: content.BehaviorHeavy, Box: box(5*60, 18*60-120, 110, 120), SinceHit: 1}},
	}
	b := newBot(t, "").(*Ilo)
	in := b.Decide(0, sim.StepDuration, obs, newStream())
	if in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] == 0 && !in.Actions[sim.ActionJump] {
		t.Fatalf("under a machine on a terrace above, the bot pressed %v, want it to climb", in)
	}
	if b.chase == nil {
		t.Fatal("the bot did not mark where it saw the machine")
	}
	obs.Enemies = nil
	b.Decide(1, sim.StepDuration, obs, newStream())
	if b.chase == nil || b.plan == nil || b.plan[len(b.plan)-1].to != *b.chase {
		t.Fatalf("with the machine out of sight the bot plans %v, want it still after where it saw it", b.plan)
	}
}

func TestIloRidesABasketToItsEndWhateverFliesBy(t *testing.T) {
	_, grid, baskets := tallRoom(t, "canyon_terraces")
	k := &baskets[0]
	k.Box.Y = k.Shaft.Y + k.Shaft.H/2
	w := content.Default().Weapon("dagger")
	hero := box(k.Shaft.X+20, k.Box.Y-84, 44, 84)
	obs := &Observation{
		Grid: grid, Baskets: baskets, Hero: sim.Hero{Box: hero, Facing: 1, Grounded: true, DodgeReady: true},
		Weapon: w, Reach: float32(w.Reach), View: box(k.Shaft.X-960, k.Box.Y-540, viewW, viewH),
		Enemies: []sim.Enemy{{ID: "canyon_vulture", Behavior: content.BehaviorSwoop, Box: box(hero.X-300, hero.Y-60, 80, 50), SinceHit: 1}},
	}
	in := newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	if in.Axes[sim.AxisMoveX] != 0 || in.Actions[sim.ActionJump] {
		t.Fatalf("riding a basket the bot pressed %v, want it to hold still", in)
	}
}

func TestIloDashesThroughASwoopAndARam(t *testing.T) {
	for _, s := range []string{"canyon_vulture/swoop", "runaway_gondola/ram"} {
		if !travels(s) {
			t.Fatalf("the bot reads %s as striking where its windup ends, not as flying into the hero", s)
		}
	}
}

func TestIloLetsGoOfAJumpWhenItLandsForTheNextJump(t *testing.T) {
	b := newBot(t, "").(*Ilo)
	b.fullJump = true
	if !b.holdJump(true, true) {
		t.Fatal("the bot did not press jump")
	}
	for range 10 {
		if !b.holdJump(false, false) {
			t.Fatal("the bot let go of a full jump in the air")
		}
	}
	if b.holdJump(true, true) {
		t.Fatal("landed with the hold left, the bot kept jump held, which swallows the next jump")
	}
	if !b.holdJump(true, true) {
		t.Fatal("after letting go on landing the bot did not press the next jump")
	}
}

func TestIloStepsOffTheEndOfTheLedgeItHangsPast(t *testing.T) {
	// The grove's right ledge runs from column 39 to 43 on row 10, open below its right end down to the exit.
	grid := content.Default().Layouts["forest_grove"].Grid()
	past := box(44.2*60-22, 600-84, 44, 84)
	if d := dropSide(grid, past); d != 1 {
		t.Fatalf("with its middle past the ledge's right end the bot steps off toward %d, want 1", d)
	}
	if !edgeToward(grid, past, 1) || edgeToward(grid, past, -1) {
		t.Fatal("with its middle past the ledge's right end the bot does not see that end as the one it hangs toward")
	}
	if d := dropSide(grid, box(43.2*60-22, 600-84, 44, 84)); d != 1 {
		t.Fatalf("on the ledge by its right end the bot steps off toward %d, want 1", d)
	}
}

func TestIloWaitsForAWormInFrontOfTheStretchOfWallItCreepsAlong(t *testing.T) {
	// The terraces' left wall is open in front from row 1 to 12 and from row 14 to 27, with ground between.
	_, grid, baskets := tallRoom(t, "canyon_terraces")
	hero := box(2*60+8, 28*60-84, 44, 84)
	for _, tc := range []struct {
		name     string
		worm     physics.Box
		top, bot int
	}{
		{"below", box(-80, 15*60, 140, 50), 15, 27},
		{"above", box(-80, 6*60, 140, 50), 2, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := newBot(t, "").(*Ilo)
			b.nav = newNavMap(grid, baskets)
			n := b.wallSpot(&track{enemy: true, box: tc.worm, view: sim.Enemy{Wall: 1, Hidden: true}}, hero)
			if n == nil || n.x < 1 || n.x > 2 || n.y < tc.top || n.y > tc.bot {
				t.Fatalf("the bot waits at %v for a worm in the wall %s, want in front of its stretch of wall, rows %d to %d", n, tc.name, tc.top, tc.bot)
			}
		})
	}
}

func TestIloClimbsToWhatWalksALedgeAboveIt(t *testing.T) {
	// A swarm mech on the grove's ledge over columns 33 to 39 cannot step off toward the hero standing under it.
	grid := content.Default().Layouts["forest_grove"].Grid()
	w := content.Default().Weapon("dagger")
	obs := &Observation{
		Grid: grid, Hero: sim.Hero{Box: box(35*60, 16*60-84, 44, 84), Facing: 1, Grounded: true, DodgeReady: true},
		Weapon: w, Reach: float32(w.Reach), View: box(0, 0, viewW, viewH),
		Enemies: []sim.Enemy{{ID: "swarm_mech", Behavior: content.BehaviorSwarm, Box: box(36*60, 13*60-28, 40, 28), SinceHit: 1}},
	}
	b := newBot(t, "").(*Ilo)
	in := b.Decide(0, sim.StepDuration, obs, newStream())
	if in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] == 0 && !in.Actions[sim.ActionJump] {
		t.Fatalf("under a swarm mech on a ledge the bot pressed %v, want it to climb", in)
	}
	if b.chase == nil || b.chase.y != 12 {
		t.Fatalf("the bot heads for %v, want the ledge the swarm mech walks", b.chase)
	}
}
