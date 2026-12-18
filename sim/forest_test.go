package sim

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// forestFloor is a wide floor with a spawn point well away from the hero.
const forestFloor = "#..........................#\n#..........................#\n#.P..............x........E#\n############################\n"

func TestASwarmFansOutAroundTheHero(t *testing.T) {
	r := testRun(t, forestFloor)
	first := place(t, r, "swarm_mech", 17, 2)
	row := first.row
	if len(r.enemies) != row.Pack {
		t.Fatalf("a swarm glyph placed %d machines, want its pack of %d", len(r.enemies), row.Pack)
	}
	r.vitals.health, r.vitals.maxHealth = 1_000_000, 1_000_000
	for range 4 * StepRate {
		r.Step(Input{})
	}
	var spreads []float32
	for _, e := range r.enemies {
		spreads = append(spreads, e.spread)
	}
	slices.Sort(spreads)
	if len(slices.Compact(spreads)) != row.Pack {
		t.Fatalf("the swarm holds off at %v of its reach, want each member at its own distance", spreads)
	}
	if _, ok := eventOf(swingAt(r), EventHit); !ok {
		t.Fatal("the swarm did not come within the knife's reach")
	}
}

func TestTheAmbusherPosesAsWreckageUntilTheHeroComesNear(t *testing.T) {
	r := testRun(t, forestFloor)
	e := place(t, r, "ambusher", 17, 2)
	if v := r.Enemies()[0]; !v.Hidden || e.hittable() {
		t.Fatal("the ambusher arrived out in the open, want it posing as wreckage out of reach of hits")
	}
	x := e.box().X
	for range 2 * StepRate {
		r.Step(Input{})
	}
	if e.box().X != x || e.phase != EnemyIdle {
		t.Fatal("the ambusher moved or struck while the hero stood far off")
	}
	stepUntil(t, r, Input{MoveX: 1}, 4*StepRate, func() bool { return e.phase == EnemyWindup })
	if e.disguised || !e.hittable() || len(r.Signals()) != 1 || r.Signals()[0].Source != "ambusher/lunge" {
		t.Fatalf("the ambusher sprang without showing itself and its lunge's signal: %+v", r.Signals())
	}
}

func TestASporeCapLeavesFogThatHurtsTheHeroWhoStaysInIt(t *testing.T) {
	r := testRun(t, forestFloor)
	e := place(t, r, "spore_cap", 3, 2)
	row := e.row
	e.health = 1
	if _, ok := eventOf(swingAt(r), EventDefeat); !ok {
		t.Fatal("the knife did not beat the spore cap")
	}
	fogs := r.Fogs()
	if len(fogs) != 1 || !overlaps(fogs[0].Box, r.body.Bounds()) {
		t.Fatalf("the spore cap left %+v, want one fog over the hero beside it", fogs)
	}
	var hurt []Event
	for range steps(row.FogInterval) + 2 {
		r.Step(Input{})
		for _, ev := range r.Events() {
			if ev.Kind == EventHurt {
				hurt = append(hurt, ev)
			}
		}
	}
	if len(hurt) != 1 || hurt[0].Source != "spore_cap/fog" || hurt[0].Damage != row.FogDamage {
		t.Fatalf("standing in the fog for its interval hurt the hero by %+v, want one hit of %d from spore_cap/fog", hurt, row.FogDamage)
	}
	stepUntil(t, r, Input{}, steps(row.FogDuration), func() bool { return len(r.Fogs()) == 0 })
}

// grabbed places a vine mech beside the hero and lets its lash land.
func grabbed(t *testing.T) (*Run, *enemy) {
	t.Helper()
	r := testRun(t, forestFloor)
	e := place(t, r, "vine_mech", 5, 2)
	r.vitals.health, r.vitals.maxHealth = 1_000, 1_000
	stepUntil(t, r, Input{}, 6*StepRate, func() bool { return r.Hero().Grabbed })
	if ev, ok := eventOf(r.Events(), EventGrab); !ok || ev.Source != "vine_mech/grab" {
		t.Fatalf("the hold began with %v, want a grab from vine_mech/grab", kinds(r.Events()))
	}
	return r, e
}

func TestMashingDodgeBreaksFreeOfTheVineMechsHold(t *testing.T) {
	r, e := grabbed(t)
	x := r.Hero().Box.X
	freed := false
	for i := range 2 * e.row.BreakFree {
		r.Step(Input{MoveX: 1, Dodge: i%2 == 0, Attack: true, Jump: true})
		if _, ok := eventOf(r.Events(), EventBreakFree); ok {
			freed = true
			break
		}
		if h := r.Hero(); h.Box.X != x || h.Struggle != (i+2)/2 || h.Phase != PhaseNone {
			t.Fatalf("held, the hero moved, swung or miscounted its struggle: %+v", h)
		}
	}
	if !freed || r.Hero().Grabbed || !r.Hero().Invulnerable || !r.Hero().Dashing || e.holding {
		t.Fatalf("after %d presses of dodge the hero is %+v, want it free and dashing away invulnerable", e.row.BreakFree, r.Hero())
	}
}

func TestTheVineMechSqueezesUntilItsHoldRunsOut(t *testing.T) {
	r, e := grabbed(t)
	row := e.row
	squeezes := 0
	stepUntil(t, r, Input{}, steps(row.GrabHold)+1, func() bool {
		for _, ev := range r.Events() {
			if ev.Kind == EventHurt && ev.Source == "vine_mech/squeeze" {
				squeezes++
			}
		}
		return !r.Hero().Grabbed
	})
	if want := (steps(row.GrabHold) - 1) / steps(row.SqueezeInterval); squeezes != want {
		t.Fatalf("the hold squeezed %d times, want %d", squeezes, want)
	}
	if _, ok := eventOf(r.Events(), EventBreakFree); ok || r.Hero().Invulnerable {
		t.Fatal("running out the hold freed the hero as if it had struggled free")
	}
}

func TestADodgedLashHoldsNoOne(t *testing.T) {
	r := testRun(t, forestFloor)
	e := place(t, r, "vine_mech", 5, 2)
	stepUntil(t, r, Input{}, 6*StepRate, func() bool { return e.phase == EnemyWindup && e.age == e.windup-2 })
	r.Step(Input{Dodge: true})
	for range 4 {
		r.Step(Input{})
	}
	if r.Hero().Grabbed || e.holding {
		t.Fatal("a lash met by a dodge held the hero")
	}
}

func TestTheBroodMotherKeepsCallingSwarmUpToItsCap(t *testing.T) {
	r := testRun(t, forestFloor)
	mother := place(t, r, "brood_mother", 17, 2)
	row := mother.row
	r.vitals.health, r.vitals.maxHealth = 1_000_000, 1_000_000
	x := mother.box().X
	brood := func() int {
		return len(slices.DeleteFunc(slices.Clone(r.enemies), func(e *enemy) bool { return e == mother || e.dead }))
	}
	stepUntil(t, r, Input{}, steps(row.SummonInterval)+StepRate, func() bool { return brood() > 0 })
	if ev, ok := eventOf(r.Events(), EventSummon); !ok || ev.Target != "swarm_mech" || brood() != row.SummonCount {
		t.Fatalf("the brood mother's call reported %v with %d called, want %d swarm machines", kinds(r.Events()), brood(), row.SummonCount)
	}
	for range 4 * steps(row.SummonInterval) {
		r.Step(Input{})
	}
	if brood() != row.SummonCap {
		t.Fatalf("the brood mother keeps %d of its brood, want its cap of %d", brood(), row.SummonCap)
	}
	for _, e := range r.enemies {
		if e != mother {
			e.dead = true
		}
	}
	stepUntil(t, r, Input{}, steps(row.SummonInterval)+1, func() bool { return brood() > 0 })
	mother.hurt(1, 1000, 1)
	r.Step(Input{})
	if mother.box().X != x {
		t.Fatal("the brood mother moved")
	}
}

func TestForestWalkersHopOverWreckInTheirWay(t *testing.T) {
	r := testRun(t, "#..........................#\n#..........................#\n#.........T................#\n#.P.......T......x........E#\n############################\n")
	e := place(t, r, "spore_cap", 17, 3)
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return e.box().Right() < 10*60 })
}

func TestTheReachCheckClimbsWreckTreesAndPassesVines(t *testing.T) {
	room := &content.Room{Version: 1, Name: "Test", TileSize: 60, Tiles: "#..........#\n#..====....#\n#..v.......#\n#..v.T.....#\n#.P..T...E.#\n############\n"}
	if err := room.Validate(); err != nil {
		t.Fatal(err)
	}
	c := content.Default()
	reached, err := room.Reach(&c.Player, c.Movement)
	if err != nil {
		t.Fatal(err)
	}
	if !reached[2][5] || !reached[0][4] || !reached[4][9] {
		t.Fatal("the hero cannot stand on the wreck tree, its branch or past it")
	}
}

func TestZoneFourEndsInAnOpenPlaceholderForTheCanopy(t *testing.T) {
	r := advanceTo(t, 6, 3, RoomBoss)
	if boss, ok := r.Boss(); !ok || boss.ID != "canopy" || r.ExitOpen() {
		t.Fatalf("the rust forest boss room has boss %+v (%v) and exit open %v; want the canopy behind a closed exit", boss, ok, r.ExitOpen())
	}
	beatWaves(t, r)
	leaveBoss(t, r)
	if r.State() != Playing || r.Zone().ID != "center" {
		t.Fatalf("leaving the rust forest's boss room left the run %v in %s, want it playing on in the continent center", r.State(), r.Zone().ID)
	}
}

func TestZoneFourIsALevelOfWreckTreesAndAmbushesThroughTwoSubBiomes(t *testing.T) {
	c := content.Default()
	const zone = 3
	if c.Zones[zone].ID != "rust_forest" || !c.Zones[zone].Level() {
		t.Fatalf("zone 4 is %s, built as a level %v; want the rust forest as a level", c.Zones[zone].ID, c.Zones[zone].Level())
	}
	looks := map[string]bool{}
	ambushes := 0
	for seed := range uint64(60) {
		lv := zoneLevel(t, c, seed, zone, false)
		shops, elites, sides := 0, 0, 0
		for _, p := range lv.Places {
			switch {
			case p.Kind == PlaceShop:
				shops++
			case p.Rank > 0 && p.Rank <= c.Zones[zone].Branches:
				sides++
			}
		}
		for _, g := range lv.Groups {
			if g.Elite {
				elites++
				if !slices.Contains(g.Enemies, "brood_mother") {
					t.Fatalf("seed %d: the forest's elite group sends %v, want the brood mother", seed, g.Enemies)
				}
			}
			if slices.Contains(g.Enemies, "ambusher") {
				ambushes++
			}
		}
		if shops != 1 || elites != 1 || sides != 3 {
			t.Fatalf("seed %d: the rust forest has %d shops, %d elite groups and %d side paths, want 1, 1 and 3", seed, shops, elites, sides)
		}
		if !strings.ContainsRune(lv.Room.Tiles, content.GlyphWreck) || !strings.ContainsRune(lv.Room.Tiles, content.GlyphVine) {
			t.Fatalf("seed %d: the rust forest's level has no wreck trees or no vines", seed)
		}
		// The segments run through one sub-biome, then the other, each chunk of its stretch's sub-biome.
		var order []string
		for _, s := range lv.Segments {
			if b := c.Chunks[s.Chunk].Biome; b == "" || b != s.Biome {
				t.Fatalf("seed %d: chunk %s of %q stands in the %q stretch", seed, s.Chunk, b, s.Biome)
			}
			if s.Kind != content.ChunkBranch && (len(order) == 0 || order[len(order)-1] != s.Biome) {
				order = append(order, s.Biome)
			}
		}
		if len(order) != 2 {
			t.Fatalf("seed %d: the main path runs through sub-biomes %v, want two stretches", seed, order)
		}
		looks[strings.Join(order, ",")] = true
	}
	if len(looks) != 2 {
		t.Fatalf("the forest's levels open in %v, want either sub-biome first", looks)
	}
	if ambushes == 0 {
		t.Fatal("no group of 60 forest levels lies in ambush, want ambushers among the groups")
	}
	a, b := zoneLevel(t, c, 1, zone, false), zoneLevel(t, c, 2, zone, false)
	if a.Key() == b.Key() {
		t.Fatal("two seeds join the same forest level")
	}
}

// BenchmarkACrowdedForestRoom measures a step of a rust forest room at its most crowded: a brood mother with its full brood, four swarm packs, spore caps and vine mechs, which a phone steps within its 60 fps budget alongside drawing.
func BenchmarkACrowdedForestRoom(b *testing.B) {
	c := *content.Default()
	c.Room = c.Layouts["forest_nest"]
	r, err := New(&c)
	if err != nil {
		b.Fatal(err)
	}
	r.vitals.health, r.vitals.maxHealth = 1<<30, 1<<30
	for i, id := range []string{"brood_mother", "swarm_mech", "swarm_mech", "swarm_mech", "swarm_mech", "spore_cap", "spore_cap", "vine_mech", "vine_mech"} {
		before := len(r.enemies)
		r.placeEnemies(c.Enemy(id), 10+i*3, 15)
		r.growFoes(len(r.enemies) - before)
	}
	for range 20 * StepRate {
		r.Step(Input{})
	}
	b.ReportMetric(float64(len(r.Enemies())), "enemies")
	for i := 0; b.Loop(); i++ {
		r.Step(Input{MoveX: float32(i/StepRate%2*2 - 1), Attack: i%8 == 0})
	}
}
