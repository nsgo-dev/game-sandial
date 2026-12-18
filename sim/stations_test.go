package sim

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// standAt puts the hero of r on the floor at the station of kind.
func standAt(t *testing.T, r *Run, kind string) {
	t.Helper()
	for _, s := range r.Stations() {
		if s.Kind == kind {
			b := r.body.Bounds()
			r.body.Translate(s.Tile.X+(s.Tile.W-b.W)/2-b.X, s.Tile.Bottom()-b.Bottom())
			r.Step(Input{})
			return
		}
	}
	t.Fatalf("the room has no %s", kind)
}

func TestTheStartingPlaceHasAStationOfEachKindThatPressingUpActsAt(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !r.Practising() || r.Location().Kind != RoomStart || r.Room() != c.Layouts[content.LayoutHub] {
		t.Fatalf("the run sets out from %v, want the starting place", r.Location().Kind)
	}
	if len(r.Stations()) != 4 {
		t.Fatalf("the starting place has %d stations, want 4", len(r.Stations()))
	}
	for _, kind := range []string{StationKeeper, StationFire, StationSundial, StationPack} {
		standAt(t, r, kind)
		if s, ok := r.AtStation(); !ok || s.Kind != kind {
			t.Fatalf("standing at the %s the hero is at %+v", kind, s)
		}
		r.Step(Input{MoveY: 1, Attack: true})
		if _, ok := eventOf(r.Events(), EventStation); ok {
			t.Fatalf("an up strike at the %s acted at it", kind)
		}
		r.Step(Input{})
		r.Step(Input{MoveY: 1})
		if e, ok := eventOf(r.Events(), EventStation); !ok || e.Target != kind {
			t.Fatalf("pressing up at the %s gave %+v", kind, r.Events())
		}
		r.Step(Input{MoveY: 1})
		if _, ok := eventOf(r.Events(), EventStation); ok {
			t.Fatalf("holding up at the %s acted again", kind)
		}
		r.Step(Input{})
	}
}

func TestMemoriesCarriedAreLostOnDeathUnlessHandedInAndKeptOnAClear(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 4)
	if err != nil {
		t.Fatal(err)
	}
	r.remember(7)
	standAt(t, r, StationKeeper)
	r.Step(Input{MoveY: 1})
	if e, ok := eventOf(r.Events(), EventHandIn); !ok || e.Memories != 7 || r.Handed() != 7 || r.Memories() != 0 {
		t.Fatalf("the keeper took %+v, leaving %d carried and %d handed in", e, r.Memories(), r.Handed())
	}
	r.remember(4)
	r.end(Dead)
	if r.Handed() != 7 || r.Lost() != 4 {
		t.Fatalf("a death kept %d and lost %d, want 7 and 4", r.Handed(), r.Lost())
	}

	won, err := Start(c, 4)
	if err != nil {
		t.Fatal(err)
	}
	won.remember(9)
	won.end(Cleared)
	if won.Lost() != 0 || won.Memories() != 9 {
		t.Fatalf("a clear lost %d and carries %d, want none lost and 9", won.Lost(), won.Memories())
	}
}

func TestARunStartedAgainStandsWhereTheHeroStood(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 4)
	if err != nil {
		t.Fatal(err)
	}
	standAt(t, r, StationPack)
	for range 30 {
		r.Step(Input{MoveX: 1})
	}
	again, err := StartWith(c, 4, Unlocks{Echo: 0})
	if err != nil {
		t.Fatal(err)
	}
	again.Stand(r)
	if again.Hero().Box != r.Hero().Box || again.Hero().Facing != r.Hero().Facing {
		t.Fatalf("started again at %+v, want %+v", again.Hero().Box, r.Hero().Box)
	}
}
