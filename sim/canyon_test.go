package sim

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// place places one of enemy id standing on the floor under column col of row rowIdx, as a wave would.
func place(t *testing.T, r *Run, id string, col, rowIdx int) *enemy {
	t.Helper()
	row := r.content.Enemy(id)
	if row == nil {
		t.Fatalf("no enemy %s", id)
	}
	before := len(r.enemies)
	r.placeEnemies(row, col, rowIdx)
	r.growFoes(len(r.enemies) - before)
	return r.enemies[before]
}

// basketRoom has a basket shaft from the floor up to a ledge, the hero standing in it.
const basketRoom = "#..........#\n#.....||...#\n#.====||====\n#.....||...#\n#.....||...#\n#.P...||..E#\n############\n"

func TestABasketCarriesTheHeroUpItsShaftAndBack(t *testing.T) {
	r := testRun(t, basketRoom)
	r.body.Translate(6*60+8-r.body.Bounds().X, 0)
	top, bottom := float32(2*60), float32(6*60)
	if b := r.Baskets(); len(b) != 1 || b[0].Box.Y != bottom {
		t.Fatalf("the room hangs %+v, want one basket waiting at the bottom of its shaft", b)
	}
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return r.Hero().Box.Bottom() == top })
	if !r.Hero().Grounded {
		t.Fatal("at the top of its shaft the hero does not stand on the basket")
	}
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return r.Hero().Box.Bottom() == bottom })
}

func TestTheReachCheckRidesABasketBothWays(t *testing.T) {
	room := &content.Room{Version: 1, Name: "Test", TileSize: 60, Tiles: basketRoom}
	if err := room.Validate(); err != nil {
		t.Fatal(err)
	}
	c := content.Default()
	reached, err := room.Reach(&c.Player, c.Movement)
	if err != nil {
		t.Fatal(err)
	}
	if !reached[1][9] || !reached[1][6] || !reached[5][6] {
		t.Fatal("the hero cannot reach the ledge over the basket's shaft, or the shaft's ends")
	}
}

// heavyRoom has a city defense machine in reach of the hero.
const heavyRoom = "#...............#\n#.P.x..........E#\n#################\n"

func TestTheDefenseMachinesArmorTakesItsShareAndShrugsOffKnockback(t *testing.T) {
	r := testRun(t, heavyRoom)
	e := place(t, r, "city_defense_mech", 4, 1)
	x := e.box().X
	hit, ok := eventOf(swingAt(r), EventHit)
	if !ok {
		t.Fatal("the swing did not land on the machine")
	}
	if want := int(math.Round(float64(knife().Damage[0]) * (1 - e.row.Armor))); hit.Damage != want {
		t.Fatalf("a knife hit on the machine dealt %d, want %d after its armor", hit.Damage, want)
	}
	if e.box().X < x-1 {
		t.Fatalf("the hit pushed the machine from %v to %v, want it unmoved", x, e.box().X)
	}
}

// ropeRoom hangs a runaway basket on the hero's floor, a ledge over the hero to strike its rope from.
const ropeRoom = "#...............#\n#...............#\n#...............#\n#...............#\n#.P.x..........E#\n#################\n"

func TestCuttingARunawayBasketsRopeDropsAndBreaksIt(t *testing.T) {
	r := testRun(t, ropeRoom)
	e := place(t, r, "runaway_gondola", 4, 4)
	if rope := r.Enemies()[0].Rope; rope.Empty() || rope.Bottom() != e.box().Y {
		t.Fatalf("the basket hangs from %+v, want a rope down to its top at %v", rope, e.box().Y)
	}
	// A strike at the basket's height lands on the basket; one from above its top cuts the rope.
	cx, cy := e.box().Center()
	r.landOn(len(r.dummies), strike{damage: 5, dir: 1, x: cx - 60, y: cy, source: "dagger"})
	if e.cut || e.health != e.row.Health-5 {
		t.Fatalf("a strike at the basket's height cut %v and left it at %d health", e.cut, e.health)
	}
	r.landOn(len(r.dummies), strike{damage: 5, dir: 1, x: cx - 60, y: e.box().Y - 10, source: "dagger"})
	if !e.cut {
		t.Fatal("a strike above the basket did not cut its rope")
	}
	if ev, ok := eventOf(r.Events(), EventRopeCut); !ok || ev.Target != "runaway_gondola" {
		t.Fatalf("cutting the rope reported %v", kinds(r.Events()))
	}
	var beaten bool
	for range 2 * StepRate {
		r.Step(Input{})
		if ev, ok := eventOf(r.Events(), EventDefeat); ok && ev.Target == "runaway_gondola" {
			beaten = true
			break
		}
	}
	if !beaten || e.box().Bottom() != 5*60 {
		t.Fatalf("the cut basket ended at %v, beaten %v; want it fallen to the floor and broken", e.box().Bottom(), beaten)
	}
}

func TestTheRunawayBasketRamsAlongItsRope(t *testing.T) {
	r := testRun(t, ropeRoom)
	e := place(t, r, "runaway_gondola", 12, 4)
	y := e.box().Y
	stepUntil(t, r, Input{}, 6*StepRate, func() bool { return len(r.Signals()) > 0 })
	if sg := r.Signals()[0]; sg.Source != "runaway_gondola/ram" || !overlaps(r.Hero().Box, sg.Zone) {
		t.Fatalf("the basket signals %+v, want a ram whose zone covers the hero", sg)
	}
	var hurt string
	stepUntil(t, r, Input{}, 3*StepRate, func() bool {
		ev, ok := eventOf(r.Events(), EventHurt)
		hurt = ev.Source
		return ok
	})
	if hurt != "runaway_gondola/ram" || e.box().Y != y {
		t.Fatalf("the ram hit with %q and left the basket at %v, want it rammed along its rope at %v", hurt, e.box().Y, y)
	}
}

// wormRoom has a wall to the right of the hero, a spawn point against it.
const wormRoom = "#...........#\n#...........#\n#...........#\n#.P......xE.#\n#############\n"

func TestTheCliffWormHidesInItsWallAndBurstsOutLevelWithTheHero(t *testing.T) {
	r := testRun(t, wormRoom)
	e := place(t, r, "cliff_worm", 9, 3)
	if !e.hidden() || e.wallDir != -1 || e.box().X != 12*60 {
		t.Fatalf("the worm stands at %+v hidden %v facing %d, want it inside the right wall facing out", e.box(), e.hidden(), e.wallDir)
	}
	r.body.Translate(8*60-r.body.Bounds().X, 0)
	stepUntil(t, r, Input{}, 6*StepRate, func() bool { return len(r.Signals()) > 0 })
	sg := r.Signals()[0]
	if !overlaps(r.Hero().Box, sg.Zone) || sg.Zone.Right() != 12*60 {
		t.Fatalf("the worm signals %+v, want a zone out from its wall over the hero", sg)
	}
	stepUntil(t, r, Input{}, StepRate, func() bool { return !e.hidden() })
	stepUntil(t, r, Input{}, StepRate, func() bool { return e.phase == EnemyRecover })
	if e.box().X >= 12*60 || !e.hittable() {
		t.Fatalf("after its burst the worm is at %+v, want it out of the wall and open to hits", e.box())
	}
}

// openSky is a wide room with a pillar where a vulture would hover on the hero's left.
const openSky = "#.....................#\n#.....................#\n#.....................#\n#.....................#\n#...###...............#\n#...###...............#\n#...###..P...........E#\n#######################\n"

func TestTheVultureHoversWhereItIsOpenAndSwoopsThroughTheHero(t *testing.T) {
	r := testRun(t, openSky)
	e := place(t, r, "canyon_vulture", 14, 6)
	stepUntil(t, r, Input{}, 8*StepRate, func() bool { return len(r.Signals()) > 0 })
	hx, _ := r.Hero().Box.Center()
	if cx, _ := e.box().Center(); !free(r.grid, e.box()) {
		t.Fatalf("the vulture hovers at %v inside the pillar", cx)
	}
	if sg := r.Signals()[0]; sg.Source != "canyon_vulture/swoop" || !overlaps(sg.Zone, r.Hero().Box) {
		t.Fatalf("the vulture signals %+v, want a swoop through the hero at %v", sg, hx)
	}
}

// squareRoom is a floor wide enough for a captain and its call.
const squareRoom = "#.....................#\n#.....................#\n#.P..............x...E#\n#######################\n"

func TestTheGuardCaptainCallsTwoMachinesWheneverNoneOfItsCallStand(t *testing.T) {
	r := testRun(t, squareRoom)
	captain := place(t, r, "city_guard_captain", 17, 2)
	row := captain.row
	r.vitals.health, r.vitals.maxHealth = 1_000_000, 1_000_000
	stepUntil(t, r, Input{}, steps(row.SummonInterval)+StepRate, func() bool { return len(r.enemies) > 1 })
	if ev, ok := eventOf(r.Events(), EventSummon); !ok || ev.Target != row.Summon {
		t.Fatalf("the captain's call reported %v", kinds(r.Events()))
	}
	called := slices.DeleteFunc(slices.Clone(r.enemies), func(e *enemy) bool { return e == captain })
	if len(called) != row.SummonCount || called[0].row.ID != "city_defense_mech" {
		t.Fatalf("the captain called %d enemies, want %d machines", len(called), row.SummonCount)
	}
	for _, c := range called {
		if !free(r.grid, c.box()) {
			t.Fatalf("a called machine stands in the ground at %+v", c.box())
		}
	}
	// While its call stands it calls no more; once beaten, it calls again after its interval.
	for range 2 * steps(row.SummonInterval) {
		r.Step(Input{})
	}
	if n := len(r.enemies); n != 1+row.SummonCount {
		t.Fatalf("with its call standing the captain led %d enemies, want %d", n, 1+row.SummonCount)
	}
	for _, c := range called {
		c.dead = true
	}
	stepUntil(t, r, Input{}, steps(row.SummonInterval)+StepRate, func() bool { return len(r.enemies) > 1+row.SummonCount })
}

func TestTheGuardCaptainsShieldBlocksFromItsFront(t *testing.T) {
	r := testRun(t, squareRoom)
	captain := place(t, r, "city_guard_captain", 4, 2)
	captain.facing = -1
	if !captain.blocks(captain.box().X-40, captain.box().Y+40) || captain.blocks(captain.box().Right()+40, captain.box().Y+40) {
		t.Fatal("the captain's shield does not block from its front only")
	}
	if !r.Enemies()[0].Shielded {
		t.Fatal("the captain does not show its shield")
	}
}

func TestAnEnemyArrivingAgainstAWallStandsOutOfIt(t *testing.T) {
	r := testRun(t, "#.........#\n#.P....Ex.#\n###########\n")
	e := place(t, r, "city_defense_mech", 8, 1)
	if !free(r.grid, e.box()) {
		t.Fatalf("the machine arrived at %+v, inside the wall", e.box())
	}
}

func TestTheCanyonCityEndsInTheFloodgatesArena(t *testing.T) {
	r := advanceTo(t, 6, 2, RoomBoss)
	boss, ok := r.Boss()
	if !ok || boss.ID != "floodgate" || r.ExitOpen() || len(r.room.LedgeRows()) < 3 {
		t.Fatalf("the canyon city boss room has boss %+v (%v), exit open %v and %d rows of ledges; want the floodgate behind a closed exit over three", boss, ok, r.ExitOpen(), len(r.room.LedgeRows()))
	}
	beatWaves(t, r)
	leaveBoss(t, r)
	if r.State() != Playing || r.Location().ZoneID != "rust_forest" {
		t.Fatalf("leaving past the beaten floodgate left the run %v in %s, want it on into the rust forest", r.State(), r.Location().ZoneID)
	}
}

func TestZoneThreeIsALevelThatClimbsThroughTwoSubBiomes(t *testing.T) {
	c := content.Default()
	const zone = 2
	if c.Zones[zone].ID != "canyon_city" || !c.Zones[zone].Level() {
		t.Fatalf("zone 3 is %s, built as a level %v; want the canyon city as a level", c.Zones[zone].ID, c.Zones[zone].Level())
	}
	looks := map[string]bool{}
	for seed := range uint64(60) {
		lv := zoneLevel(t, c, seed, zone, false)
		shops, elites := 0, 0
		for _, p := range lv.Places {
			if p.Kind == PlaceShop {
				shops++
			}
		}
		for _, g := range lv.Groups {
			if g.Elite {
				elites++
				if !slices.Contains(g.Enemies, "city_guard_captain") {
					t.Fatalf("seed %d: the canyon's elite group sends %v, want the guard captain", seed, g.Enemies)
				}
			}
		}
		if shops != 2 || elites != 1 {
			t.Fatalf("seed %d: the canyon city has %d shops and %d elite groups, want 2 and 1", seed, shops, elites)
		}
		if len(lv.Room.Shafts()) == 0 && !strings.ContainsRune(lv.Room.Tiles, content.GlyphBridge) {
			t.Fatalf("seed %d: the canyon city's level has neither a basket nor a rope bridge", seed)
		}
		// The segments run through one sub-biome, then the other, each chunk of its stretch's sub-biome or of either.
		var order []string
		for _, s := range lv.Segments {
			if s.Biome == "" {
				t.Fatalf("seed %d: segment %s stands in no sub-biome", seed, s.Chunk)
			}
			if b := c.Chunks[s.Chunk].Biome; b != "" && b != s.Biome {
				t.Fatalf("seed %d: chunk %s of %s stands in the %s stretch", seed, s.Chunk, b, s.Biome)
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
		t.Fatalf("the canyon's levels open in %v, want either sub-biome first", looks)
	}
	a, b := zoneLevel(t, c, 1, zone, false), zoneLevel(t, c, 2, zone, false)
	if a.Key() == b.Key() {
		t.Fatal("two seeds join the same canyon level")
	}
}
