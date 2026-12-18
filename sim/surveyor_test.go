package sim

import (
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// surveyorRun starts a run of the surveyor's arena alone, the surveyor repeating pattern soon after the hero settles, with the hero moved to x.
func surveyorRun(t *testing.T, x float32, pattern ...string) *Run {
	t.Helper()
	r := zoneBossRun(t, 1, func(b *content.Boss) { b.Pattern, b.Opening = pattern, StepDuration*10 })
	b := r.body.Bounds()
	r.body.Translate(x-b.X-b.W/2, 0)
	for range 3 {
		r.Step(Input{})
	}
	return r
}

// pillarX returns the middle of the room's i-th pillar from the left.
func pillarX(r *Run, i int) float32 {
	p := r.pillars[i].box
	return p.X + p.W/2
}

// hits returns the sources of the hits the hero took while the run stepped with in until the boss has made moves moves, each struck and settled.
func hits(t *testing.T, r *Run, moves int, in func(*Run) Input) []string {
	t.Helper()
	var got []string
	made := 0
	for range 30 * StepRate {
		before := r.boss.move
		r.Step(in(r))
		for _, e := range r.Events() {
			if e.Kind == EventHurt {
				got = append(got, e.Source)
			}
		}
		if before != "" && r.boss.move == "" {
			if made++; made == moves {
				return got
			}
		}
	}
	t.Fatalf("the surveyor made %d moves of %d", made, moves)
	return nil
}

func TestEverySurveyorMoveSignalsItsWindupThenStrikes(t *testing.T) {
	for _, move := range []string{content.MoveScan, content.MoveCross, content.MoveTriangulate, content.MoveStomp} {
		t.Run(move, func(t *testing.T) {
			// Between the left wall and the first pillar, in the scan's way.
			r := surveyorRun(t, 4*60, move)
			row := r.boss.row
			src := row.ID + "/" + move
			signalled := 0
			for range 10 * StepRate {
				r.Step(Input{})
				if slices.ContainsFunc(r.Signals(), func(s Signal) bool { return s.Source == src }) {
					signalled++
				}
				for _, s := range r.Signals() {
					if s.Source == src {
						// The cross's laser from the right wall sweeps the other end of the room.
						if s.Windup != steps(row.Windup(move)) || s.Zone.Empty() || !overlaps(s.Zone, r.Hero().Box) && s.Zone.X == r.tile {
							t.Fatalf("signal %+v, want %d steps over a zone holding the hero %+v", s, steps(row.Windup(move)), r.Hero().Box)
						}
					}
				}
				if e, ok := eventOf(r.Events(), EventHurt); ok {
					if e.Source != src || signalled != steps(row.Windup(move)) {
						t.Fatalf("hit by %q after %d steps of signal, want %q after its windup's %d", e.Source, signalled, src, steps(row.Windup(move)))
					}
					return
				}
			}
			t.Fatalf("the %s never struck the hero standing still", move)
		})
	}
}

func TestHidingBehindAPillarAvoidsTheScan(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveScan)
	r.body.Translate(pillarX(r, 0)+45-r.body.Bounds().X, 0)
	if got := hits(t, r, 1, func(*Run) Input { return Input{} }); len(got) != 0 {
		t.Fatalf("behind the first pillar the scan did %v, want it stopped", got)
	}
	if p := r.pillars[0]; p.health != r.content.Terrain.PillarHealth-1 {
		t.Errorf("the pillar that stopped the scan has %d health, want one hit taken", p.health)
	}
}

func TestADodgeCannotPassTheScan(t *testing.T) {
	r := surveyorRun(t, 4*60, content.MoveScan)
	got := hits(t, r, 1, func(r *Run) Input {
		for _, h := range r.Hazards() {
			// Dash into the laser as its front arrives.
			if gap := r.Hero().Box.X - h.Box.Right(); gap >= 0 && gap < 10 {
				return Input{Dodge: true, MoveX: -1}
			}
		}
		return Input{}
	})
	if !slices.Equal(got, []string{"surveyor/scan"}) {
		t.Fatalf("dodging into the scan took %v, want one hit of it", got)
	}
}

func TestTheCrossSweepsFromBothWallsLeavingOnlyTheGroundBetweenItsPillars(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveCross)
	n := len(r.pillars)
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return len(r.Signals()) > 0 })
	sg := r.Signals()
	rw, _ := r.Size()
	if len(sg) != 2 || sg[0].Zone.X != r.tile || sg[0].Zone.Right() != r.pillars[0].box.X || sg[1].Zone.X != r.pillars[n-1].box.Right() || sg[1].Zone.Right() != rw-r.tile {
		t.Fatalf("signals %+v, want one from the left wall to the first pillar and one from the last pillar to the right wall", sg)
	}
	for _, tc := range []struct {
		name string
		x    float32
		hit  bool
	}{
		{"between the pillars", 12.5 * 60, false},
		{"by the left wall", 4 * 60, true},
		{"by the right wall", rw - 3.5*60, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := surveyorRun(t, tc.x, content.MoveCross)
			got := hits(t, r, 1, func(*Run) Input { return Input{} })
			if want := tc.hit; (len(got) > 0) != want || want && !slices.Equal(got, []string{"surveyor/cross"}) {
				t.Fatalf("the cross did %v, want a hit %v", got, want)
			}
			if !tc.hit {
				for _, i := range []int{0, n - 1} {
					if h := r.pillars[i].health; h != r.content.Terrain.PillarHealth-1 {
						t.Errorf("pillar %d has %d health, want one hit taken from the laser it stopped", i, h)
					}
				}
			}
		})
	}
}

func TestTheSurveyorSkipsTheCrossWithoutTwoPillarsToStopIt(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveCross, content.MoveTriangulate)
	// Out past the last pillar, under the triangulation alone.
	r.body.Translate(pillarX(r, len(r.pillars)-1)+120-r.body.Bounds().X, 0)
	for i := range r.pillars {
		if i != 1 {
			r.pillars[i].health = 1
		}
	}
	for range 4 {
		hits(t, r, 1, func(*Run) Input { return Input{} })
		r.vitals.health = r.vitals.maxHealth
		if r.boss.next == 1 && r.boss.move == content.MoveCross {
			t.Fatal("the surveyor crossed with one pillar to stop both lasers")
		}
	}
	for _, e := range r.Signals() {
		if e.Source == "surveyor/cross" {
			t.Fatal("the cross signalled with one pillar to stop both lasers")
		}
	}
}

func TestScansShatterThePillarsInTurnThenStop(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveScan, content.MoveTriangulate)
	n := len(r.pillars)
	// Out past the last pillar, but under the triangulation, which only hits the hero there.
	r.body.Translate(pillarX(r, n-1)+120-r.body.Bounds().X, 0)
	health := r.content.Terrain.PillarHealth
	for range 4 * n * health {
		hits(t, r, 1, func(*Run) Input { return Input{} })
		r.vitals.health = r.vitals.maxHealth
	}
	if standing := len(r.Pillars()); standing > 1 {
		t.Errorf("%d pillars stand after the scans, want the arena emptied to at most the one no scan can shatter", standing)
	}
	if r.scanStop() >= 0 {
		t.Fatalf("a scan could still stop at pillar %d", r.scanStop())
	}
	for range 6 {
		hits(t, r, 1, func(*Run) Input { return Input{} })
		if r.boss.move == content.MoveScan {
			t.Fatal("the surveyor scanned with nowhere left to hide")
		}
	}
}

func TestTheTriangulationShattersThePillarBesideTheHero(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveTriangulate)
	r.body.Translate(pillarX(r, 1)+60-r.body.Bounds().X, 0)
	p := &r.pillars[1]
	for range r.content.Terrain.PillarHealth {
		hits(t, r, 1, func(*Run) Input { return Input{} })
	}
	if p.health != 0 || r.grid.TileFlagsAt(p.col, p.row1) != 0 {
		t.Fatalf("after %d lasers the pillar has %d health and its tiles stand %v, want it shattered open", r.content.Terrain.PillarHealth, p.health, r.grid.TileFlagsAt(p.col, p.row1))
	}
}

func TestTheStompCollapsesTheCrustAndKneelsTheHeadOpenToHits(t *testing.T) {
	r := surveyorRun(t, 0, content.MoveStomp)
	// On the crust past the third pillar, away from where the tripod stands.
	var slab *slab
	for i := range r.slabs {
		if r.slabs[i].box.X > pillarX(r, 2) {
			slab = &r.slabs[i]
			break
		}
	}
	r.body.Translate(slab.box.X+slab.box.W/2-heroX(r), 0)
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return r.boss.phase == EnemyRecover })
	boss, _ := r.Boss()
	if !boss.Open || slab.age < 0 {
		t.Fatalf("after the stomp the head is open %v and the crust under the foot cracks %v, want both", boss.Open, slab.age >= 0)
	}
	if fx := boss.Foot.X + boss.Foot.W/2; abs(fx-(boss.Frame.X+boss.Frame.W/2)) > 1 || abs(fx-(slab.box.X+slab.box.W/2)) > 1 {
		t.Errorf("the tripod stands at %+v with its foot at %v, want it stepped over to where the foot came down by the hero", boss.Frame, fx)
	}
	// Strike the kneeling head from beside it, clear of the pillar to its left.
	c := r.boss.core.box()
	b := r.body.Bounds()
	r.body.Translate(c.X-8-b.Right(), 0)
	r.facing = 1
	landed, open := 0, 0
	for i := range steps(r.boss.row.Kneel) + StepRate {
		r.Step(Input{Attack: i%2 == 0})
		boss, _ := r.Boss()
		if boss.Open {
			open++
		}
		for _, e := range r.Events() {
			if e.Kind == EventHit && e.Target == boss.ID {
				landed++
				if !boss.Open {
					t.Fatal("a hit landed on the head aloft")
				}
			}
		}
	}
	if landed == 0 || open == 0 {
		t.Fatalf("%d hits landed in %d steps open, want the kneel open to hits; hero %+v head %+v", landed, open, r.Hero().Box, r.boss.core.box())
	}
}

func TestTheSurveyorReplaysExactly(t *testing.T) {
	play := func() (Hero, Boss, []Hazard, []Pillar) {
		r := zoneBossRun(t, 1, nil)
		for i := range 40 * StepRate {
			r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Dodge: i%61 == 0, Jump: i%45 < 10})
		}
		boss, _ := r.Boss()
		return r.Hero(), boss, r.Hazards(), r.Pillars()
	}
	a, ba, ha, pa := play()
	b, bb, hb, pb := play()
	if a != b || !reflect.DeepEqual(ba, bb) || !slices.Equal(ha, hb) || !slices.Equal(pa, pb) {
		t.Fatalf("two runs of the same inputs ended apart: %+v %+v and %+v %+v", a, ba, b, bb)
	}
}

func heroX(r *Run) float32 {
	x, _ := r.body.Bounds().Center()
	return x
}
