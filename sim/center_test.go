package sim

import (
	"strings"
	"testing"

	"github.com/oneo-me/game-test-02/content"
)

func TestZoneFiveSendsEnhancedEnemiesTwoGatekeepersAndEndsInTheSundialPlaceholder(t *testing.T) {
	c := content.Default()
	route, err := Route(c, 3)
	if err != nil {
		t.Fatal(err)
	}
	combats, shops := 0, 0
	var elites []string
	for _, s := range route {
		if s.Zone != 4 {
			continue
		}
		switch s.Kind {
		case RoomCombat:
			combats++
			for _, wave := range s.Encounter.Waves() {
				for _, id := range wave {
					if e := c.Enemy(id); !e.Enhanced && e.Behavior != content.BehaviorStalled {
						t.Errorf("%s sends %s, neither enhanced nor a time-stalled figure", s.Encounter.ID, id)
					}
				}
			}
		case RoomShop:
			shops++
		case RoomElite:
			waves := s.Encounter.Waves()
			if last := waves[len(waves)-1]; len(last) != 1 || last[0] != "gatekeeper" {
				t.Fatalf("the center's elite room %s ends with %v, want the gatekeeper", s.Encounter.ID, last)
			}
			elites = append(elites, s.Encounter.ID)
		}
	}
	if combats != 3 || len(elites) != 2 || elites[0] == elites[1] || shops != 1 {
		t.Fatalf("the center has %d combat rooms, elite rooms %v and %d shops, want 3, two different and 1", combats, elites, shops)
	}
	r := advanceTo(t, 6, 4, RoomBoss)
	if _, ok := r.Boss(); ok || !r.ExitOpen() || r.Zone().Boss != "giant_sundial" {
		t.Fatal("the center's boss room has a boss or a closed exit; want the great sundial's placeholder standing open")
	}
	leave(r)
	if r.State() != Cleared {
		t.Fatalf("leaving the last boss room left the run %v, want it cleared", r.State())
	}
}

func TestATimeStalledFigureStandsStillUntilAHitWakesItToBlinkBehindTheHero(t *testing.T) {
	r, row := lone(t, content.GlyphStalled, nil)
	r.enemies[0].provoked = false
	start := r.Enemies()[0].Box
	for range 5 * StepRate {
		r.Step(Input{})
		if len(r.Signals()) > 0 {
			t.Fatal("an unwoken figure wound up an attack")
		}
	}
	if e := r.Enemies()[0]; e.Box != start || !e.Still {
		t.Fatalf("the figure moved from %v to %v or woke (still %v) with no hit on it", start, e.Box, e.Still)
	}
	// Stand left of it, facing it, and strike.
	b := r.body.Bounds()
	r.body.Translate(start.X-b.W-20-b.X, 0)
	r.facing = 1
	var blinked bool
	for i := range StepRate {
		r.Step(Input{Attack: i == 0})
		for _, e := range r.Events() {
			blinked = blinked || e.Kind == EventBlink && e.Source == row.ID
		}
		if blinked {
			break
		}
	}
	if !blinked {
		t.Fatal("a hit on the figure did not blink it")
	}
	hero, e := r.Hero().Box, r.Enemies()[0]
	if e.Box.Right() > hero.X || e.Facing != 1 {
		t.Fatalf("the figure blinked to %v facing %d, want it behind the hero at %v and facing it", e.Box, e.Facing, hero)
	}
	sg := r.Signals()
	if len(sg) != 1 || sg[0].Source != row.ID+"/counter" || !overlaps(sg[0].Zone, hero) {
		t.Fatalf("signals %+v, want the figure's counter winding up over the hero", sg)
	}
}

func TestTheGatekeeperCopiesTheMoveTheHeroUsedLast(t *testing.T) {
	for _, tc := range []struct {
		want  string
		moves []Input
	}{
		{CopySlash, nil},
		{CopySlash, []Input{{Attack: true}}},
		{CopyRise, []Input{{Attack: true, MoveY: 1}}},
		{CopyDash, []Input{{Attack: true}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {}, {Dodge: true}}},
		{CopyThrow, []Input{{Skill: true}}},
		{CopyPlunge, []Input{{Jump: true}, {Jump: true}, {Jump: true}, {Jump: true}, {Jump: true}, {Jump: true, Attack: true, MoveY: -1}}},
	} {
		t.Run(tc.want, func(t *testing.T) {
			r := tableRun(t, "#..............................................#\n#..............................................#\n#..............................................#\n#..............................................#\n#..P.........................................E.#\n################################################\n", nil)
			r.facing = -1
			for _, in := range tc.moves {
				r.Step(in)
			}
			row := r.content.Enemy("gatekeeper")
			before := len(r.enemies)
			r.placeEnemies(row, 40, 4)
			r.growFoes(len(r.enemies) - before)
			for range 10 * StepRate {
				r.Step(Input{})
				if sg := r.Signals(); len(sg) > 0 {
					if got, _ := strings.CutPrefix(sg[0].Source, row.ID+"/"); got != tc.want || sg[0].Zone.Empty() {
						t.Fatalf("the gatekeeper wound up %s over %v, want a %s", sg[0].Source, sg[0].Zone, tc.want)
					}
					return
				}
			}
			t.Fatal("the gatekeeper never wound up")
		})
	}
}
