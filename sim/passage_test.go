package sim

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// leaveBoss leaves the beaten boss's room of r into the rest passage and walks on through it into the next zone.
func leaveBoss(t *testing.T, r *Run) {
	t.Helper()
	leave(r)
	if l := r.Location(); l.Kind != RoomPassage {
		t.Fatalf("leaving the boss's room led to %+v, want the rest passage", l)
	}
	leave(r)
}

func TestARestPassageLeadsFromEachBossButTheLastToTheNextZone(t *testing.T) {
	c := content.Default()
	route, err := Route(c, 5)
	if err != nil {
		t.Fatal(err)
	}
	passages := 0
	for i, s := range route {
		if s.Kind != RoomPassage {
			continue
		}
		passages++
		if route[i-1].Kind != RoomBoss || route[i-1].Zone != s.Zone || i+1 >= len(route) || route[i+1].Zone != s.Zone+1 {
			t.Errorf("the passage at %d of %v does not lead from its zone's boss to the next zone", i, roomKinds(route))
		}
		if s.Layout != c.Layouts[content.LayoutPassage] || c.Passage(c.Zones[s.Zone].ID) == nil {
			t.Errorf("the passage after %s has no layout or story", c.Zones[s.Zone].ID)
		}
	}
	if passages != len(c.Zones)-1 {
		t.Fatalf("the route crosses %d passages, want one between each of the %d zones", passages, len(c.Zones))
	}
}

func TestTheRestPassageIsASafeCheckpointWhereTheKeeperTakesMemories(t *testing.T) {
	c := content.Default()
	r := advanceTo(t, 2, 0, RoomPassage)
	if !r.ExitOpen() || len(r.Enemies()) != 0 || r.Practising() {
		t.Fatalf("the passage has exit open %v and %d enemies, practising %v; want an open way with no enemies", r.ExitOpen(), len(r.Enemies()), r.Practising())
	}
	if s, ok := r.Save(); !ok || s.Room != r.Location().Room {
		t.Fatalf("the passage saved %+v (%v), want a checkpoint at room %d", s, ok, r.Location().Room)
	}
	if len(r.Stations()) != 1 || r.Stations()[0].Kind != StationKeeper {
		t.Fatalf("the passage has stations %+v, want the memory keeper alone", r.Stations())
	}

	r.remember(6)
	carried := r.Memories()
	standAt(t, r, StationKeeper)
	r.Step(Input{MoveY: 1})
	if e, ok := eventOf(r.Events(), EventHandIn); !ok || e.Memories != carried {
		t.Fatalf("the keeper in the passage took %+v, want the %d carried", r.Events(), carried)
	}
	var p Profile
	if n := p.Bank(r); n != carried || p.Memories != carried {
		t.Fatalf("the profile banked %d, holding %d; want the %d handed in to spend at once", n, p.Memories, carried)
	}

	// Quitting at the passage resumes with the memories still handed in and already banked.
	s, _ := r.Save()
	again, err := Resume(c, s)
	if err != nil {
		t.Fatal(err)
	}
	if again.Memories() != 0 || again.Handed() != carried || p.Bank(again) != 0 {
		t.Fatalf("the resumed run carries %d and handed %d, want 0 and %d already banked", again.Memories(), again.Handed(), carried)
	}

	r.remember(3)
	r.end(Dead)
	p.Record(c, r)
	if p.Memories != carried || p.Earned != carried || p.Lost != 3 {
		t.Fatalf("after the death the profile holds %d, earned %d and lost %d; want %d, %d and 3", p.Memories, p.Earned, p.Lost, carried, carried)
	}
}
