package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

func roomKinds(route []Stop) []RoomKind {
	out := make([]RoomKind, len(route))
	for i, s := range route {
		out[i] = s.Kind
	}
	return out
}

func TestTheRouteCrossesEachBuiltZoneLevelOrMainPathThenCampAndBoss(t *testing.T) {
	c := content.Default()
	for seed := range uint64(20) {
		route, err := Route(c, seed)
		if err != nil {
			t.Fatal(err)
		}
		if route[0].Kind != RoomStart {
			t.Fatalf("seed %d: route %v, want the start first", seed, roomKinds(route))
		}
		zones := 0
		for i := 1; i < len(route); {
			zone := route[i].Zone
			if zone != zones {
				t.Fatalf("seed %d: zone %d follows zone %d, want the zones in order", seed, zone, zones-1)
			}
			z := c.Zones[zone]
			j := i
			for j < len(route) && route[j].Zone == zone {
				j++
			}
			end := j
			if route[j-1].Kind == RoomPassage {
				end--
			} else if j < len(route) {
				t.Fatalf("seed %d: zone %s rooms %v, want a rest passage after its boss before the next zone", seed, z.ID, roomKinds(route[i:j]))
			}
			if j == len(route) && end < j {
				t.Fatalf("seed %d: the route ends in a rest passage after %s", seed, z.ID)
			}
			k := roomKinds(route[i:end])
			n := len(k)
			if z.Level() {
				if !slices.Equal(k, []RoomKind{RoomLevel, RoomBoss}) || route[i].Level == nil {
					t.Fatalf("seed %d: zone %s rooms %v, want its level then its boss", seed, z.ID, k)
				}
				zones++
				i = j
				continue
			}
			if n < 2 || k[n-2] != RoomCamp || k[n-1] != RoomBoss {
				t.Fatalf("seed %d: zone %s rooms %v, want camp and boss last", seed, z.ID, k)
			}
			counts := map[RoomKind]int{}
			for _, kind := range k[:n-2] {
				counts[kind]++
			}
			if counts[RoomCombat] != z.CombatRooms || counts[RoomElite] != z.EliteRooms || counts[RoomShop] != z.ShopRooms || n-2 != z.CombatRooms+z.EliteRooms+z.ShopRooms {
				t.Fatalf("seed %d: zone %s main path %v, want %d combat, %d elite and %d shop rooms of zones.yaml", seed, z.ID, k[:n-2], z.CombatRooms, z.EliteRooms, z.ShopRooms)
			}
			seen := map[string]bool{}
			for _, s := range route[i:j] {
				if s.Layout == nil {
					t.Fatalf("seed %d: a %v room has no layout", seed, s.Kind)
				}
				switch s.Kind {
				case RoomCombat:
					if c.Elite(s.Encounter) || seen[s.Encounter.ID] {
						t.Errorf("seed %d: combat room drew %s, an elite one or a repeat", seed, s.Encounter.ID)
					}
					seen[s.Encounter.ID] = true
				case RoomElite:
					if !c.Elite(s.Encounter) {
						t.Errorf("seed %d: elite room drew %s, which sends no elite", seed, s.Encounter.ID)
					}
				}
			}
			zones++
			i = j
		}
		if zones < 2 {
			t.Fatalf("seed %d: the route crosses %d zones, want the coast and the salt flats", seed, zones)
		}
	}
}

func TestTheRouteStopsBeforeTheFirstZoneWithoutEncounters(t *testing.T) {
	c := *content.Default()
	// Take the encounters of the continent center away, as if it were not built yet.
	c.Encounters = slices.DeleteFunc(slices.Clone(c.Encounters), func(e content.Encounter) bool { return e.Zone == "center" })
	route, err := Route(&c, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range route {
		if len(c.ZoneEncounters(c.Zones[s.Zone].ID)) == 0 {
			t.Fatalf("the route enters %s, which has no encounters", c.Zones[s.Zone].ID)
		}
	}
	if last := route[len(route)-1]; c.Zones[last.Zone].ID != "rust_forest" {
		t.Fatalf("the route ends in %s, want the rust forest while later zones are unbuilt", c.Zones[last.Zone].ID)
	}
}

func describe(route []Stop) string {
	s := ""
	for _, st := range route {
		s += st.Kind.String()
		if st.Encounter != nil {
			s += ":" + st.Encounter.ID
		}
		if st.Level != nil {
			s += ":" + st.Level.Key()
		}
		s += " "
	}
	return s
}

func TestTheSameSeedGivesTheSameRoute(t *testing.T) {
	c := content.Default()
	orders := map[string]bool{}
	for seed := range uint64(20) {
		a, _ := Route(c, seed)
		b, _ := Route(c, seed)
		if describe(a) != describe(b) {
			t.Fatalf("seed %d gave %s and %s", seed, describe(a), describe(b))
		}
		orders[describe(a)] = true
	}
	if len(orders) < 5 {
		t.Errorf("20 seeds gave %d routes, want the order to vary with the seed", len(orders))
	}
}

// beatWaves steps r, beating every enemy and boss as it arrives, until the room's exit opens.
func beatWaves(t *testing.T, r *Run) {
	t.Helper()
	stepUntil(t, r, Input{}, 60*StepRate, func() bool {
		for _, e := range r.enemies {
			e.dead = true
		}
		return r.ExitOpen()
	})
}

// leave takes the first option of a choice on offer, walks out of a shop, opens a shut exit as if the room's enemies or boss were beaten, puts the hero on the exit and steps once, taking the main path at any fork; a level's exit is its boss door.
func leave(r *Run) {
	if r.choice != nil {
		r.pick(0)
	}
	r.shop = nil
	if !r.exitOpen {
		for _, e := range r.enemies {
			e.dead = true
		}
		r.wave, r.nextWave, r.exitOpen = len(r.waves), -1, true
	}
	b, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{})
	if r.choice != nil && len(r.choice.options) > 0 && r.choice.options[0].Kind == OptionMainPath {
		r.pick(0)
	}
}

func TestACombatRoomSendsItsWavesInTurnAndOpensItsExitAfterTheLast(t *testing.T) {
	c := roomsContent()
	r, err := Start(c, 7)
	if err != nil {
		t.Fatal(err)
	}
	for r.Location().Kind != RoomCombat {
		leave(r)
	}
	enc := r.Route()[r.Location().Room].Encounter
	if w, n := r.Wave(); w != 1 || n != len(enc.Waves()) || r.ExitOpen() || len(r.Enemies()) == 0 {
		t.Fatalf("entering %s: wave %d of %d, exit open %v, %d enemies; want wave 1 of %d fighting behind a closed exit", enc.ID, w, n, r.ExitOpen(), len(r.Enemies()), len(enc.Waves()))
	}
	room := r.Location().Room
	b, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{})
	if r.Location().Room != room {
		t.Fatal("the hero left a combat room through its closed exit")
	}
	r.body.Translate(-4*r.tile, 0)
	var sent []int
	for !r.ExitOpen() {
		for _, e := range r.enemies {
			e.dead = true
		}
		r.Step(Input{})
		for _, e := range r.Events() {
			if e.Kind == EventWave {
				w, _ := r.Wave()
				sent = append(sent, w)
			}
		}
		if r.Steps() > 60*StepRate {
			t.Fatal("the exit never opened")
		}
	}
	want := []int{}
	for i := 2; i <= len(enc.Waves()); i++ {
		want = append(want, i)
	}
	if fmt.Sprint(sent) != fmt.Sprint(want) {
		t.Errorf("waves sent after the first: %v, want %v", sent, want)
	}
	leave(r)
	if r.Location().Room != room+1 {
		t.Errorf("the open exit led to room %d, want %d", r.Location().Room, room+1)
	}
}

func TestTheCampRestoresHealthAndTheBossRoomEndsTheZone(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 3)
	if err != nil {
		t.Fatal(err)
	}
	var entered []RoomKind
	for r.State() == Playing {
		if k := r.Location().Kind; k == RoomCombat || k == RoomElite || k == RoomBoss {
			beatWaves(t, r)
		}
		if next := r.Location().Room + 1; next < len(r.Route()) && r.Route()[next].Kind == RoomCamp {
			if r.choice != nil {
				r.pick(0)
			}
			// A hit taken before the camp shows what it restores.
			r.vitals.health = 50
		}
		leave(r)
		for _, e := range r.Events() {
			if e.Kind == EventEnter {
				entered = append(entered, r.Location().Kind)
			}
			if e.Kind == EventHeal {
				want := int(math.Round(c.Economy.CampHeal * float64(r.vitals.maxHealth)))
				if e.Heal != want || r.Hero().Health != 50+want {
					t.Errorf("the camp restored %d to %d health, want %d to %d", e.Heal, r.Hero().Health, want, 50+want)
				}
			}
		}
		if r.Location().Kind == RoomCamp && r.Zone().BossHint == "" {
			t.Error("the camp has no boss hint")
		}
	}
	if r.State() != Cleared {
		t.Fatalf("the run ended %v", r.State())
	}
	if want := roomKinds(r.Route())[1:]; !slices.Equal(entered, want) {
		t.Errorf("entered %v, want %v", entered, want)
	}
}

func TestTheCampHealsNoMoreThanFull(t *testing.T) {
	v := vitals{health: 90, maxHealth: 100}
	if n := v.heal(0.35); n != 10 || v.health != 100 {
		t.Errorf("heal at 90 of 100 restored %d to %d, want 10 to 100", n, v.health)
	}
}

func TestARouteRunReplaysExactly(t *testing.T) {
	play := func() string {
		r, err := Start(content.Default(), 11)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 20 * StepRate {
			r.Step(Input{MoveX: 1, Jump: i%40 < 20, Attack: i%10 == 0})
		}
		return fmt.Sprint(r.Hero(), r.Location(), r.Enemies(), r.Steps())
	}
	if a, b := play(), play(); a != b {
		t.Fatalf("two runs of one seed and input differ:\n%s\n%s", a, b)
	}
}
