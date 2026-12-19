package bots

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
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
		m := newNavMap(grid, baskets, true)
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
			b.nav = newNavMap(grid, baskets, true)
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

// shelfRoom is a room taller than the view with its exit on a one-way shelf five tiles over the floor, out of a single jump's reach, and the hero on the floor at column 1.
func shelfRoom() (physics.TileGrid, physics.Box) {
	g := physics.NewGrid(20, 20, 60, 60)
	g.FillRect(0, 19, 20, 1, physics.TileSolid)
	g.FillRect(0, 0, 1, 20, physics.TileSolid)
	g.FillRect(19, 0, 1, 20, physics.TileSolid)
	g.FillRect(4, 14, 4, 1, physics.TileOneWay)
	return g, box(6*60, 12*60, 60, 120)
}

func TestIloPlansAJumpInTheAirOnlyWhenItHasOne(t *testing.T) {
	g, _ := shelfRoom()
	if p := newNavMap(g, nil, false).path(node{1, 18}, node{6, 13}); len(p) != 0 {
		t.Fatalf("without an air jump the bot plans %v to a shelf five tiles up, want no plan", p)
	}
	p := newNavMap(g, nil, true).path(node{1, 18}, node{6, 13})
	if len(p) == 0 || p[len(p)-1].kind != edgeJump {
		t.Fatalf("with an air jump the bot plans %v, want a jump up to the shelf", p)
	}
}

func TestIloJumpsAgainAtTheTopOfAJumpThatFallsShort(t *testing.T) {
	g, exit := shelfRoom()
	// The hero stands where the plan jumps from.
	p := newNavMap(g, nil, true).path(node{1, 18}, node{6, 13})
	from := node{1, 18}
	if len(p) > 1 {
		from = p[len(p)-2].to
	}
	w := content.Default().Weapon("dagger")
	obs := &Observation{
		Grid: g, Exit: exit, ExitOpen: true, AirJumps: 1, Weapon: w, Reach: float32(w.Reach), View: box(0, 60, viewW, viewH),
		Hero: sim.Hero{Box: box(float32(from.x)*60+8, 19*60-84, 44, 84), Facing: 1, Grounded: true, DodgeReady: true, AirJumps: 1},
	}
	b := newBot(t, "").(*Ilo)
	if in := b.Decide(0, sim.StepDuration, obs, newStream()); !in.Actions[sim.ActionJump] {
		t.Fatalf("under the shelf the bot pressed %v, want a jump", in)
	}
	// Near the top of the jump, still below the shelf.
	obs.Hero.Grounded, obs.Hero.VY = false, -40
	obs.Hero.Box.Y -= 200
	pressed := false
	for step := 1; step < 4 && !pressed; step++ {
		pressed = b.Decide(step, sim.StepDuration, obs, newStream()).Actions[sim.ActionJump]
	}
	if !pressed {
		t.Fatal("at the top of a jump short of the shelf the bot did not press jump again")
	}
	obs.Hero.AirJumps = 0
	b.Decide(5, sim.StepDuration, obs, newStream())
	if in := b.Decide(6, sim.StepDuration, obs, newStream()); in.Actions[sim.ActionJump] && !b.jumpHeld {
		t.Fatalf("with no air jump left the bot pressed %v", in)
	}
}

func TestIloDropsThroughALedgeToTheExitBelow(t *testing.T) {
	g := physics.NewGrid(20, 20, 60, 60)
	g.FillRect(0, 19, 20, 1, physics.TileSolid)
	g.FillRect(0, 0, 1, 20, physics.TileSolid)
	g.FillRect(19, 0, 1, 20, physics.TileSolid)
	// A one-way floor from wall to wall: the way down is through it.
	g.FillRect(1, 10, 18, 1, physics.TileOneWay)
	w := content.Default().Weapon("dagger")
	obs := &Observation{
		Grid: g, Exit: box(10*60, 17*60, 60, 120), ExitOpen: true, AirJumps: 1, Weapon: w, Reach: float32(w.Reach), View: box(0, 0, viewW, viewH),
		Hero: sim.Hero{Box: box(10*60+8, 10*60-84, 44, 84), Facing: 1, Grounded: true, DodgeReady: true, AirJumps: 1},
	}
	in := newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	if !in.Actions[sim.ActionJump] || in.Axes[sim.AxisMoveY] >= 0 {
		t.Fatalf("on a one-way floor over the exit the bot pressed %v, want down and jump", in)
	}
}

// pitRoom is 12 tiles of 60 wide: ground on rows 4 and 5 but for a pit over columns 4 to 6 on row 4, as crust leaves when it gives way, and a gap in the ground at column 10 past the pit's wall.
func pitRoom() *physics.Grid {
	g := physics.NewGrid(12, 6, 60, 60)
	g.FillRect(0, 4, 12, 2, physics.TileSolid)
	g.FillRect(4, 4, 3, 1, 0)
	g.FillRect(10, 4, 1, 2, 0)
	return g
}

func TestIloStepsOffNoEndPastThePitItIsIn(t *testing.T) {
	if got := dropSide(pitRoom(), box(5*60+8, 5*60-84, 44, 84)); got != 0 {
		t.Fatalf("down in a pit, dropSide = %d, want 0: the gap past the pit's wall is no end to step off", got)
	}
}

func TestIloJumpsOutOfAPitOntoItsWall(t *testing.T) {
	m := newNavMap(pitRoom(), nil, true)
	col, top, ok := m.walled(5, 4, 1)
	if !ok || col != 7 || top != 4 {
		t.Fatalf("from the pit's floor the wall ahead is %d with its top on row %d (%v), want column 7 topped on row 4", col, top, ok)
	}
	if _, _, ok := m.walled(1, 3, 1); ok {
		t.Fatal("on the ground before the pit a wall is seen ahead, want the floor's end first")
	}
}

// TestIloPlansAWayThroughEveryChunk plans, for every main path chunk of each zone built as a level, joined as the generator joins it and each fork over each branch, a way from its entry to every group, place and its exit, back from its exit to its entry, and back from the end of each branch to the exit: the bot's plans jump less far than the reach check's, so a chunk the hero can cross may still stall the bot.
func TestIloPlansAWayThroughEveryChunk(t *testing.T) {
	c := content.Default()
	for zi := range c.Zones {
		z := &c.Zones[zi]
		if !z.Level() {
			continue
		}
		branches := c.ZoneChunks(z.ID, content.ChunkBranch)
		bandH := 0
		if len(branches) > 0 {
			bandH = len(c.Chunks[branches[0]].Rows())
		}
		for name, ch := range c.Chunks {
			if ch.Zone != z.ID || !ch.Main() {
				continue
			}
			belows := []string{""}
			if ch.Kind == content.ChunkFork {
				belows = branches
			}
			for _, below := range belows {
				room := c.ChunkRoom(name, below, bandH)
				// A tutorial's gate opens once its lesson is done.
				room.Tiles = strings.ReplaceAll(room.Tiles, string(content.GlyphGate), string(content.GlyphEmpty))
				tile := float32(room.TileSize)
				var baskets []sim.Basket
				for _, s := range room.Shafts() {
					shaft := box(float32(s.Col0)*tile, float32(s.Row0)*tile, float32(s.Col1-s.Col0+1)*tile, float32(s.Row1-s.Row0+1)*tile)
					baskets = append(baskets, sim.Basket{Shaft: shaft, Box: box(shaft.X, shaft.Bottom(), shaft.W, tile/4)})
				}
				m := newNavMap(room.Grid(), baskets, true)
				sx, sy, _ := room.Find(content.GlyphStart)
				ex, ey, _ := room.Find(content.GlyphExit)
				start, exit := node{sx, sy}, node{ex, ey}
				label := name
				if below != "" {
					label += " over " + below
				}
				// The bot goes back for a place it passed, so the way runs both ways.
				if ch.Kind != content.ChunkEntrance && ch.Kind != content.ChunkDoor && m.plan(exit, start) == nil {
					t.Errorf("%s: no plan back from the exit to the entry", label)
				}
				mainH := len(ch.Rows())
				for y, row := range room.Rows() {
					for x := range len(row) {
						if row[x] != content.GlyphGroup && row[x] != content.GlyphPlace && row[x] != content.GlyphExit {
							continue
						}
						if m.plan(start, node{x, y}) == nil && start != (node{x, y}) {
							t.Errorf("%s: no plan from the entry to %q at %d, %d", label, row[x], x, y)
						}
						if row[x] == content.GlyphPlace && y >= mainH && m.plan(node{x, y}, exit) == nil {
							t.Errorf("%s: no plan back from the place at %d, %d to the exit", label, x, y)
						}
					}
				}
			}
		}
	}
}
