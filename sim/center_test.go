package sim

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

func TestZoneFiveIsALevelOfEnhancedGroupsTimeStalledFiguresAndTwoGatekeepers(t *testing.T) {
	c := content.Default()
	const zone = 4
	if c.Zones[zone].ID != "center" || !c.Zones[zone].Level() {
		t.Fatalf("zone 5 is %s, built as a level %v; want the continent center as a level", c.Zones[zone].ID, c.Zones[zone].Level())
	}
	looks := map[string]bool{}
	for seed := range uint64(60) {
		lv := zoneLevel(t, c, seed, zone, false)
		shops, sides, stalled := 0, 0, 0
		for _, p := range lv.Places {
			switch {
			case p.Kind == PlaceShop:
				shops++
			case p.Rank > 0 && p.Rank <= c.Zones[zone].Branches:
				sides++
			}
		}
		var elites []string
		mixed := map[string]bool{}
		for _, g := range lv.Groups {
			for _, id := range g.Enemies {
				e := c.Enemy(id)
				switch {
				case e.Behavior == content.BehaviorStalled:
					stalled++
				case e.Enhanced:
					mixed[strings.TrimSuffix(id, content.EnhancedSuffix)] = true
				case id != "gatekeeper":
					t.Fatalf("seed %d: group %s sends %s, neither enhanced, a time-stalled figure nor the gatekeeper", seed, g.Encounter, id)
				}
			}
			if g.Elite {
				if !strings.Contains(strings.Join(g.Enemies, ","), "gatekeeper") {
					t.Fatalf("seed %d: the center's elite group sends %v, want the gatekeeper", seed, g.Enemies)
				}
				elites = append(elites, g.Encounter)
			}
		}
		if shops != 1 || sides != 2 || len(elites) != 2 || elites[0] == elites[1] {
			t.Fatalf("seed %d: the center has %d shops, %d side paths and elite groups %v, want 1, 2 and two different", seed, shops, sides, elites)
		}
		if stalled == 0 || len(mixed) < 8 {
			t.Fatalf("seed %d: the center's groups hold %d time-stalled figures and enhanced enemies of %d kinds, want some and a mix of at least 8", seed, stalled, len(mixed))
		}
		if last := lv.Segments[len(lv.Segments)-1]; last.Kind != content.ChunkDoor {
			t.Fatalf("seed %d: the center's level ends in %s, want the sundial's door", seed, last.Chunk)
		}
		var order []string
		for _, s := range lv.Segments {
			if b := c.Chunks[s.Chunk].Biome; b != s.Biome || b == "" {
				t.Fatalf("seed %d: chunk %s of %s stands in the %q stretch", seed, s.Chunk, b, s.Biome)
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
		t.Fatalf("the center's levels open in %v, want either sub-biome first", looks)
	}
	if a, b := zoneLevel(t, c, 1, zone, false), zoneLevel(t, c, 2, zone, false); a.Key() == b.Key() {
		t.Fatal("two seeds join the same center level")
	}
	r := advanceTo(t, 6, zone, RoomBoss)
	if b, ok := r.Boss(); !ok || b.ID != "giant_sundial" || r.ExitOpen() || r.Location().Room != len(r.Route())-1 {
		t.Fatal("the center's boss room has no sundial or an open exit, or is not the route's last room; want the great sundial ending the route")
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
