package sim

import (
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// coastLevel returns the coast's level of seed, opening with the tutorial when tutorial is set.
func coastLevel(t *testing.T, c *content.Content, seed uint64, tutorial bool) *Level {
	t.Helper()
	return zoneLevel(t, c, seed, 0, tutorial)
}

// zoneLevel returns the level of zone of seed's route, opening with the tutorial when tutorial is set.
func zoneLevel(t *testing.T, c *content.Content, seed uint64, zone int, tutorial bool) *Level {
	t.Helper()
	route, err := RouteFor(c, seed, tutorial)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range route {
		if s.Kind == RoomLevel && s.Zone == zone {
			return s.Level
		}
	}
	t.Fatalf("seed %d: the route holds no level of zone %s", seed, c.Zones[zone].ID)
	return nil
}

// levelZones returns the zones built as levels.
func levelZones(c *content.Content) []int {
	var out []int
	for i := range c.Zones {
		if c.Zones[i].Level() {
			out = append(out, i)
		}
	}
	return out
}

func TestALevelJoinsItsZonesChunksFromEntranceToBossDoor(t *testing.T) {
	c := content.Default()
	for _, zone := range levelZones(c) {
		t.Run(c.Zones[zone].ID, func(t *testing.T) { testLevelJoins(t, c, zone) })
	}
}

func testLevelJoins(t *testing.T, c *content.Content, zone int) {
	z := &c.Zones[zone]
	const seeds = 600
	ends := map[PlaceKind]int{}
	for seed := range uint64(seeds) {
		lv := zoneLevel(t, c, seed, zone, false)
		var main, kinds []string
		forks, branches := 0, 0
		for _, s := range lv.Segments {
			if s.Kind == content.ChunkBranch {
				branches++
				continue
			}
			main, kinds = append(main, s.Chunk), append(kinds, s.Kind)
			if s.Kind == content.ChunkFork {
				forks++
			}
		}
		n := len(kinds)
		if kinds[0] != content.ChunkEntrance || kinds[n-2] != content.ChunkCamp || kinds[n-1] != content.ChunkDoor {
			t.Fatalf("seed %d: the main path runs %v, want the entrance first and the camp and boss door last", seed, kinds)
		}
		counts := map[string]int{}
		for _, k := range kinds[1 : n-2] {
			counts[k]++
		}
		if counts[content.ChunkPath]+counts[content.ChunkFork] != z.Segments || counts[content.ChunkShop] != z.ShopRooms || forks != z.Branches+1 || branches != forks {
			t.Fatalf("seed %d: the main path holds %v, want %d segments, %d of them forks each over a branch, and %d shops", seed, counts, z.Segments, z.Branches+1, z.ShopRooms)
		}
		var groups, altars, sides, sealed, elites int
		for _, p := range lv.Places {
			switch {
			case p.Kind == PlaceAltar:
				altars++
			case p.Rank > 0:
				sides++
				if p.Rank > z.Branches {
					sealed++
				} else {
					ends[p.Kind]++
				}
			}
		}
		for _, g := range lv.Groups {
			if g.Row < len(c.Chunks[main[0]].Rows()) {
				groups++
			}
			if g.Elite {
				elites++
			}
			if len(g.Enemies) == 0 {
				t.Fatalf("seed %d: group %+v sends no one", seed, g)
			}
		}
		if groups != z.Groups || altars != z.Altars || sides != forks || sealed != 1 || elites != z.EliteRooms {
			t.Fatalf("seed %d: %d groups on the main path, %d of them elite, %d altars and %d side paths, %d sealed; want %d, %d, %d, %d and 1", seed, groups, elites, altars, sides, sealed, z.Groups, z.EliteRooms, z.Altars, forks)
		}
	}
	total := float64(ends[PlaceEvent] + ends[PlaceChest] + ends[PlaceTimedDoor])
	w := z.EventWeight + z.ChestWeight + z.ChallengeWeight
	for k, want := range map[PlaceKind]float64{PlaceEvent: z.EventWeight / w, PlaceChest: z.ChestWeight / w, PlaceTimedDoor: z.ChallengeWeight / w} {
		if got := float64(ends[k]) / total; math.Abs(got-want) > 0.04 {
			t.Errorf("%v ends %.3f of the side paths, want %.3f", k, got, want)
		}
	}
}

func TestALevelRunsThroughItsSubBiomesInStretchesWithShadesOnWater(t *testing.T) {
	c := content.Default()
	zone := slices.IndexFunc(c.Zones, func(z content.Zone) bool { return z.ID == "salt_flats" })
	biomes := c.ZoneBiomes(c.Zones[zone].ID)
	if len(biomes) != 2 {
		t.Fatalf("the salt flats' chunks name sub-biomes %v, want two", biomes)
	}
	const seeds = 300
	looks := map[string]bool{}
	firsts := map[string]int{}
	for seed := range uint64(seeds) {
		lv := zoneLevel(t, c, seed, zone, false)
		var stretches []string
		var main strings.Builder
		for i, s := range lv.Segments {
			if s.Kind == content.ChunkBranch {
				if fork := lv.Segments[i-1]; s.Biome != fork.Biome {
					t.Fatalf("seed %d: branch %s of sub-biome %s hangs under fork %s of %s", seed, s.Chunk, s.Biome, fork.Chunk, fork.Biome)
				}
				continue
			}
			main.WriteString(s.Chunk + ",")
			if n := len(stretches); n == 0 || stretches[n-1] != s.Biome {
				stretches = append(stretches, s.Biome)
			}
		}
		if len(stretches) != 2 {
			t.Fatalf("seed %d: the main path runs through sub-biomes %v, want each in one stretch", seed, stretches)
		}
		firsts[stretches[0]]++
		looks[main.String()] = true
		rows := lv.Room.Rows()
		for _, g := range lv.Groups {
			if mirrors(c, g.Enemies) && rows[g.Row+1][g.Col] != content.GlyphWater {
				t.Fatalf("seed %d: group %v with a mirror shade stands off water at %d, %d", seed, g.Enemies, g.Col, g.Row)
			}
		}
	}
	for _, b := range biomes {
		if firsts[b] < seeds/3 {
			t.Errorf("sub-biome %s opens %d of %d levels, want either to open about half", b, firsts[b], seeds)
		}
	}
	if len(looks) < seeds*95/100 {
		t.Errorf("%d levels of %d run through the same chunks as another, want few alike", seeds-len(looks), seeds)
	}
}

// TestEveryGeneratedLevelIsReachable plays the hero's every run and jump over whole levels: from the entrance it must get to every group, place and the boss door, and back up to the door from the end of every side path.
func TestEveryGeneratedLevelIsReachable(t *testing.T) {
	c := content.Default()
	var wg sync.WaitGroup
	type level struct {
		zone     int
		seed     uint64
		tutorial bool
	}
	cases := []level{{0, 1, true}}
	for _, zone := range levelZones(c) {
		cases = append(cases, level{zone, 2, false}, level{zone, 3, false})
	}
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	for _, tc := range cases {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			lv := zoneLevel(t, c, tc.seed, tc.zone, tc.tutorial)
			room := openLevel(lv)
			reached, err := room.Reach(&c.Player, c.Movement)
			if err != nil {
				t.Error(err)
				return
			}
			ex, ey, _ := room.Find(content.GlyphExit)
			if !reached[ey][ex] {
				t.Errorf("zone %d seed %d: the boss door is out of reach", tc.zone, tc.seed)
			}
			for _, g := range lv.Groups {
				if !reached[g.Row][g.Col] {
					t.Errorf("zone %d seed %d: the group at %d, %d is out of reach", tc.zone, tc.seed, g.Col, g.Row)
				}
			}
			for _, p := range lv.Places {
				if !reached[p.Row][p.Col] {
					t.Errorf("zone %d seed %d: the %v at %d, %d is out of reach", tc.zone, tc.seed, p.Kind, p.Col, p.Row)
				}
			}
		}()
	}
	wg.Wait()
}

// openLevel returns lv's room with every gate open, as the run opens them.
func openLevel(lv *Level) *content.Room {
	out := *lv.Room
	out.Tiles = strings.ReplaceAll(out.Tiles, string(content.GlyphGate), string(content.GlyphEmpty))
	return &out
}

// levelRun starts a run of seed on c and enters its coast level.
func levelRun(t *testing.T, c *content.Content, seed uint64) *Run {
	t.Helper()
	r, err := StartWith(c, seed, weaponsUnlocked(c))
	if err != nil {
		t.Fatal(err)
	}
	leave(r)
	if r.Level() == nil {
		t.Fatalf("seed %d: past the warm-up the hero is in a %v, want the coast's level", seed, r.Location().Kind)
	}
	return r
}

// standBy stands the hero on the floor col columns from tile x, y.
func standBy(r *Run, x, y, col int) { r.standAt(x+col, y) }

func TestAGroupSleepsUntilItSeesTheHeroAndItsDefeatEndsAFight(t *testing.T) {
	c := *content.Default()
	c.Zones = slices.Clone(c.Zones)
	c.Zones[0].IncomeScale = 1.5
	c.Economy.CombatParts = 12
	r := levelRun(t, &c, 3)
	give(t, r, "salt_charm", "salt_pauldron")
	g := r.Level().Groups[0]
	members := r.lvl.groups[0].members
	for range StepRate {
		r.Step(Input{})
	}
	for _, e := range members {
		if !e.asleep || e.phase != EnemyIdle {
			t.Fatal("a group far from the hero woke")
		}
		if e.hittable() {
			t.Fatal("a sleeping enemy can be struck, which would wake groups out of sight")
		}
	}
	shells := r.Hero().Shells
	standBy(r, g.Col, g.Row, -6)
	r.Step(Input{})
	if _, ok := eventOf(r.Events(), EventWake); !ok || members[0].asleep {
		t.Fatal("the group did not wake with the hero in sight")
	}
	if r.Hero().Shells != shells+1 {
		t.Fatalf("waking the group grew %d shells, want the fight's one", r.Hero().Shells-shells)
	}
	if !r.ExitOpen() {
		t.Fatal("a fight shut the boss door")
	}
	got := 0
	for _, e := range r.enemies {
		if e.group == 1 {
			e.dead = true
		}
	}
	r.Step(Input{})
	for _, e := range r.Events() {
		if e.Kind == EventParts {
			got += e.Parts
		}
	}
	if _, ok := eventOf(r.Events(), EventClear); !ok || got != 18 {
		t.Fatalf("beating the group cleared %v and paid %d parts, want a cleared fight paying combatParts 12 × 1.5 = 18", ok, got)
	}
}

// touch stands the hero on place i of the level and steps once.
func touch(r *Run, i int) {
	p := r.Level().Places[i]
	r.standAt(p.Col, p.Row)
	r.Step(Input{})
}

// placeOf returns the first place of kind in the level, or -1.
func placeOf(r *Run, kind PlaceKind) int {
	return slices.IndexFunc(r.Level().Places, func(p PlaceSpot) bool { return p.Kind == kind })
}

func TestTheLevelsPlacesOfferTheirRewardsOnce(t *testing.T) {
	c := content.Default()
	r := levelRun(t, c, 5)
	a := placeOf(r, PlaceAltar)
	touch(r, a)
	if _, ok := r.Choice(); !ok {
		t.Fatal("the altar offered nothing")
	}
	r.pick(0)
	touch(r, a)
	if _, ok := r.Choice(); ok || !r.Places()[a].Used {
		t.Fatal("the altar offered its reward again")
	}
	r.vitals.health = 10
	touch(r, placeOf(r, PlaceCamp))
	if want := 10 + int(math.Round(c.Economy.CampHeal*float64(r.vitals.maxHealth))); r.Hero().Health != want || !r.AtCamp() {
		t.Fatalf("the camp healed to %d, at camp %v; want %d and its hint shown", r.Hero().Health, r.AtCamp(), want)
	}
	if _, ok := eventOf(r.Events(), EventCheckpoint); !ok {
		t.Fatal("the camp saved no checkpoint")
	}
}

func TestATimedDoorOpensOnlyWhileTheZoneIsYoung(t *testing.T) {
	c := content.Default()
	for seed := uint64(1); seed < 60; seed++ {
		r := levelRun(t, c, seed)
		d := placeOf(r, PlaceTimedDoor)
		if d < 0 || r.Level().Places[d].Rank > c.Zones[0].Branches {
			continue
		}
		late := levelRun(t, c, seed)
		late.zoneSteps = steps(c.Zones[0].TimedDoor) + 1
		touch(late, d)
		if _, ok := late.Choice(); ok || !late.Places()[d].Shut || late.TimedDoorLeft() != 0 {
			t.Fatal("a timed door opened past its time")
		}
		if r.TimedDoorLeft() == 0 {
			t.Fatal("a young zone shows no time left on its timed door")
		}
		touch(r, d)
		if ch, ok := r.Choice(); !ok || ch.Options[len(ch.Options)-1].Kind != OptionMemory {
			t.Fatalf("a timed door in time offered %+v, want the challenge's reward", ch)
		}
		return
	}
	t.Fatal("no seed's level holds an open side path to a timed door")
}

func TestASealedSidePathOpensWithTheOldMap(t *testing.T) {
	c := content.Default()
	r := levelRun(t, c, 7)
	s := slices.IndexFunc(r.Level().Places, func(p PlaceSpot) bool { return p.Rank > c.Zones[0].Branches })
	gate := slices.IndexFunc(r.Level().Gates, func(g Gate) bool { return g.Rank > 0 })
	g := r.Level().Gates[gate]
	if !r.Places()[s].Sealed || r.GateOpen(g.Cols[0], g.Rows[0]) || r.grid.TileFlagsAt(g.Cols[0], g.Rows[0]) == 0 {
		t.Fatal("the side path past the zone's branches is open without the old map")
	}
	touch(r, s)
	if _, ok := r.Choice(); ok || r.shop != nil {
		t.Fatal("a sealed side path's place was used")
	}
	give(t, r, "old_map")
	if r.Places()[s].Sealed || !r.GateOpen(g.Cols[0], g.Rows[0]) || r.grid.TileFlagsAt(g.Cols[0], g.Rows[0]) != 0 {
		t.Fatal("the old map left the extra side path sealed")
	}
}

func TestAResumedLevelStartsAtItsLastCheckpointWithWhatWasDone(t *testing.T) {
	c := content.Default()
	r := levelRun(t, c, 11)
	r.take(c.Relic("rust_nail"))
	touch(r, placeOf(r, PlaceAltar))
	r.pick(0)
	for _, e := range r.enemies {
		if e.group == 1 {
			e.dead = true
		}
	}
	r.wake(0)
	r.Step(Input{})
	shop := placeOf(r, PlaceShop)
	touch(r, shop)
	want, ok := r.Shop()
	if !ok {
		t.Fatal("the shop did not open")
	}
	s, _ := r.Save()
	back, err := Resume(c, roundTrip(t, s))
	if err != nil {
		t.Fatal(err)
	}
	if got := back.Places()[shop].Box; !overlaps(back.Hero().Box, got) {
		t.Fatalf("the resumed run stands at %+v, want at the shop %+v", back.Hero().Box, got)
	}
	back.Step(Input{})
	got, ok := back.Shop()
	if !ok || len(got.Shelves) != len(want.Shelves) {
		t.Fatal("the resumed run did not open the shop again")
	}
	for i := range got.Shelves {
		if got.Shelves[i].Relic != want.Shelves[i].Relic || got.Shelves[i].Price != want.Shelves[i].Price {
			t.Fatalf("shelf %d holds %+v resumed, want %+v", i, got.Shelves[i], want.Shelves[i])
		}
	}
	if !back.Places()[placeOf(back, PlaceAltar)].Used || !back.lvl.groups[0].beaten {
		t.Fatal("the resumed run forgot the altar used or the group beaten")
	}
	for _, e := range back.enemies {
		if e.group == 1 && !e.dead {
			t.Fatal("a beaten group stands again in the resumed run")
		}
	}
}

func TestEchoTiersAddElitesToALevelOfAZoneWithElites(t *testing.T) {
	base := *content.Default()
	base.Zones = slices.Clone(base.Zones)
	base.Zones[0].Elites = []string{"salt_shell_beast"}
	base.Encounters = append(slices.Clone(base.Encounters), content.Encounter{ID: "coast_test_elite", Zone: "coast", Wave1: []string{"sand_flea", "salt_shell_beast"}})
	count := func(echo int) (elites, mixed int) {
		c, err := base.AtEcho(echo)
		if err != nil {
			t.Fatal(err)
		}
		for seed := range uint64(40) {
			lv := coastLevel(t, c, seed, false)
			for _, g := range lv.Groups {
				switch {
				case g.Elite:
					elites++
				case slices.Contains(g.Enemies, "salt_shell_beast"):
					mixed++
				}
			}
		}
		return elites, mixed
	}
	if e, m := count(0); e != 0 || m != 0 {
		t.Fatalf("standard sends %d elite groups and %d mixed, want none", e, m)
	}
	if e, m := count(3); e != 40 || m != 0 {
		t.Fatalf("echo 3 sends %d elite groups and %d mixed in 40 levels, want one a level and none mixed", e, m)
	}
	if _, m := count(8); m == 0 {
		t.Fatal("echo 8 mixes no elites into the level's groups")
	}
}
