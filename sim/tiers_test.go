package sim

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/oneo-me/game-test-02/content"
)

// routeAt returns the route of seed at echo tier n.
func routeAt(t *testing.T, c *content.Content, seed uint64, n int) []Stop {
	t.Helper()
	e, err := c.AtEcho(n)
	if err != nil {
		t.Fatal(err)
	}
	route, err := Route(e, seed)
	if err != nil {
		t.Fatal(err)
	}
	return route
}

// zoneRooms counts the rooms of kind in each zone of route.
func zoneRooms(route []Stop, kind RoomKind) map[int]int {
	out := map[int]int{}
	for _, s := range route {
		if s.Kind == kind {
			out[s.Zone]++
		}
	}
	return out
}

func TestEchoThreeTurnsACombatRoomOfEachZoneWithElitesIntoAnEliteRoom(t *testing.T) {
	c := content.Default()
	for seed := uint64(1); seed <= 5; seed++ {
		std, two, three := routeAt(t, c, seed, 0), routeAt(t, c, seed, 2), routeAt(t, c, seed, 3)
		if !slices.Equal(routeKeys(std), routeKeys(two)) {
			t.Fatalf("seed %d: echo 2 changes the route", seed)
		}
		combat, elite := zoneRooms(three, RoomCombat), zoneRooms(three, RoomElite)
		for i, z := range c.Zones {
			if zoneRooms(std, RoomCombat)[i] == 0 {
				continue
			}
			want := 0
			if len(z.Elites) > 0 {
				want = 1
			}
			if combat[i] != z.CombatRooms-want || elite[i] != z.EliteRooms+want {
				t.Errorf("seed %d: echo 3 sends %d combat and %d elite rooms through %s, want %d and %d", seed, combat[i], elite[i], z.ID, z.CombatRooms-want, z.EliteRooms+want)
			}
		}
	}
}

func TestEchoEightMixesTheZonesElitesIntoSomeCombatRooms(t *testing.T) {
	c := content.Default()
	mixed, rooms := 0, 0
	for seed := uint64(1); seed <= 10; seed++ {
		seven, eight := routeAt(t, c, seed, 7), routeAt(t, c, seed, 8)
		if len(seven) != len(eight) {
			t.Fatalf("seed %d: echo 8 changes the route's length", seed)
		}
		for i, s := range eight {
			if s.Kind != RoomCombat {
				continue
			}
			rooms++
			z := &c.Zones[s.Zone]
			if seven[i].Encounter.ID == s.Encounter.ID {
				continue
			}
			mixed++
			waves := s.Encounter.Waves()
			last := waves[len(waves)-1]
			if len(z.Elites) == 0 || !slices.Contains(z.Elites, last[len(last)-1]) || !strings.HasPrefix(s.Encounter.ID, seven[i].Encounter.ID+"+") {
				t.Fatalf("seed %d: echo 8 makes %s of %s's %s, sending %v", seed, s.Encounter.ID, z.ID, seven[i].Encounter.ID, waves)
			}
		}
	}
	if mixed == 0 || mixed == rooms {
		t.Fatalf("echo 8 mixed an elite into %d of %d combat rooms, want some", mixed, rooms)
	}
	if strings.Contains(strings.Join(routeKeys(routeAt(t, c, 1, 7)), " "), "+") {
		t.Fatal("echo 7 mixes elites into combat rooms")
	}
}

func TestEchoNineMakesEveryHitTakeMore(t *testing.T) {
	c := content.Default()
	for _, tc := range []struct{ echo, want int }{{0, 20}, {8, 20}, {9, 25}} {
		r, err := StartWith(c, 1, Unlocks{Echo: tc.echo})
		if err != nil {
			t.Fatal(err)
		}
		before := r.vitals.health
		r.vitals.hit(Attack{Damage: 20}, nil)
		if got := before - r.vitals.health; got != tc.want {
			t.Errorf("at echo %d a hit of 20 takes %d, want %d", tc.echo, got, tc.want)
		}
		if r.Echo() != tc.echo || r.Unlocks().Echo != tc.echo {
			t.Errorf("a run at echo %d reports echo %d", tc.echo, r.Echo())
		}
	}
	if _, err := StartWith(c, 1, Unlocks{Echo: c.MaxEcho() + 1}); err == nil {
		t.Error("a run started at a tier past the table")
	}
}

func TestEachClearUnlocksTheNextEchoTier(t *testing.T) {
	c := content.Default()
	var p Profile
	clear := func(echo int) {
		t.Helper()
		r, err := StartWith(c, 1, Unlocks{Echo: echo})
		if err != nil {
			t.Fatal(err)
		}
		r.at, r.state = len(r.route)-1, Cleared
		p.Record(c, r)
	}
	p.PickEcho(c, 3)
	if p.TopEcho(c) != 0 || p.Unlocks(c).Echo != 0 {
		t.Fatalf("a fresh profile may pick echo %d, want standard alone", p.TopEcho(c))
	}
	r, _ := StartWith(c, 1, Unlocks{})
	r.state = Dead
	p.Record(c, r)
	if p.TopEcho(c) != 0 {
		t.Fatal("a run lost unlocked an echo tier")
	}
	clear(0)
	if p.TopEcho(c) != 1 {
		t.Fatalf("the first clear unlocks up to echo %d, want 1", p.TopEcho(c))
	}
	clear(1)
	clear(0)
	if p.TopEcho(c) != 2 {
		t.Fatalf("clearing echo 1, then standard, unlocks up to echo %d, want 2", p.TopEcho(c))
	}
	p.PickEcho(c, 5)
	if p.Tier != 2 || p.Unlocks(c).Echo != 2 {
		t.Fatalf("picking echo 5 with echo 2 unlocked picks %d", p.Tier)
	}
	for n := 2; n <= c.MaxEcho()+1; n++ {
		clear(min(n, c.MaxEcho()))
	}
	if p.TopEcho(c) != c.MaxEcho() {
		t.Fatalf("clearing every tier unlocks up to echo %d, want the top, %d", p.TopEcho(c), c.MaxEcho())
	}

	legacy := Profile{Milestones: []string{content.AfterClear}}
	if legacy.TopEcho(c) != 1 {
		t.Fatalf("a profile that cleared before echo tiers came may pick up to %d, want echo 1", legacy.TopEcho(c))
	}
}

// moveCounts plays the boss room of zone at echo tier n with the hero kept alive, its row edited, until the boss has wound up moves moves, and counts them by move.
func moveCounts(t *testing.T, zone, n, moves int, edit func(*content.Boss), setup func(*Run)) map[string]int {
	t.Helper()
	c, err := content.Default().AtEcho(n)
	if err != nil {
		t.Fatal(err)
	}
	c.Bosses = slices.Clone(c.Bosses)
	row := c.Boss(c.Zones[zone].Boss)
	edit(row)
	r, err := newRun(c, 1, []Stop{{Kind: RoomBoss, Zone: zone, Layout: c.Layouts[row.Layout()]}})
	if err != nil {
		t.Fatal(err)
	}
	setup(r)
	out := map[string]int{}
	for made := 0; made < moves; {
		if r.Steps() > 600*StepRate {
			t.Fatalf("echo %d: the boss wound up %d moves of %d", n, made, moves)
		}
		was := r.boss.phase
		r.vitals.health = r.vitals.maxHealth
		r.Step(Input{})
		if was == EnemyIdle && r.boss.phase == EnemyWindup {
			out[r.boss.move]++
			made++
		}
	}
	return out
}

func TestFromEchoSixEachBossPlaysItsExtraMove(t *testing.T) {
	c := content.Default()
	fast := func(b *content.Boss) { b.Opening, b.Health = StepDuration*10, 1<<20 }
	for zone, extra := range []string{content.MovePeal, content.MoveCross, content.MoveClap} {
		for _, n := range []int{5, 6} {
			got := moveCounts(t, zone, n, 12, fast, func(*Run) {})
			if (got[extra] > 0) != (n >= 6) {
				t.Errorf("%s at echo %d made %v, want %s only from echo 6", c.Zones[zone].Boss, n, got, extra)
			}
		}
	}
	dusk := func(r *Run) {
		r.boss.core.health = int(r.boss.row.DuskAt*float64(r.boss.row.Health)) - 1
		r.Step(Input{})
	}
	five := moveCounts(t, 4, 5, 12, func(b *content.Boss) { b.Opening, b.ShadeTick = StepDuration*10, time.Hour }, dusk)
	six := moveCounts(t, 4, 6, 12, func(b *content.Boss) { b.Opening, b.ShadeTick = StepDuration*10, time.Hour }, dusk)
	if five[content.MoveStop] != five[content.MoveGnomon] || six[content.MoveStop] != 2*six[content.MoveGnomon] {
		t.Errorf("at dusk echo 5 made %v and echo 6 %v, want stopped time twice as often from echo 6", five, six)
	}
}
