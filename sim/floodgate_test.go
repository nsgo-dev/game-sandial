package sim

import (
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// floodgateRun starts a run of the floodgate's arena alone, the floodgate repeating pattern soon after the hero settles.
func floodgateRun(t *testing.T, pattern ...string) *Run {
	t.Helper()
	return zoneBossRun(t, 2, func(b *content.Boss) { b.Pattern, b.Opening = pattern, StepDuration*10 })
}

// standOn puts the hero on top of the tile at col and row, its middle over the tile's.
func standOn(r *Run, col, row int) {
	b := r.body.Bounds()
	r.body.Translate((float32(col)+0.5)*r.tile-b.X-b.W/2, float32(row)*r.tile-b.Bottom())
	r.body.VX, r.body.VY = 0, 0
}

// ledgeAt returns the column of the first ledge tile of row standing whole from the left, or -1.
func ledgeAt(r *Run, row int) int {
	for col := range r.cols {
		if r.grid.TileFlagsAt(col, row)&physics.TileOneWay != 0 {
			return col
		}
	}
	return -1
}

func TestEveryFloodgateMoveSignalsItsWindupThenStrikes(t *testing.T) {
	for _, move := range []string{content.MoveSlam, content.MoveClap, content.MoveGates} {
		t.Run(move, func(t *testing.T) {
			r := floodgateRun(t, move)
			// On the ground left of the head, away from the wall.
			standOn(r, 10, 16)
			row := r.boss.row
			src := row.ID + "/" + move
			signalled := 0
			for range 10 * StepRate {
				r.Step(Input{})
				for _, s := range r.Signals() {
					if s.Source == src && overlaps(s.Zone, r.Hero().Box) {
						signalled++
						if s.Windup != steps(row.Windup(move)) {
							t.Fatalf("signal %+v, want %d steps", s, steps(row.Windup(move)))
						}
					}
				}
				if e, ok := eventOf(r.Events(), EventHurt); ok {
					if e.Source != src || signalled < steps(row.Windup(move)) {
						t.Fatalf("hit by %q after %d steps of signal, want %q after its windup's %d", e.Source, signalled, src, steps(row.Windup(move)))
					}
					return
				}
			}
			t.Fatalf("the %s never struck the hero standing still", move)
		})
	}
}

func TestTheArmsSlamInTurnAndBreakTheLedgesTheyHit(t *testing.T) {
	r := floodgateRun(t, content.MoveSlam)
	low := r.room.LedgeRows()[2]
	col := ledgeAt(r, low)
	standOn(r, col+1, low)
	var arms []int
	for range 10 * StepRate {
		before := r.boss.arm
		r.Step(Input{})
		if r.boss.arm != before {
			arms = append(arms, before)
		}
		if r.boss.phase == EnemyRecover {
			break
		}
	}
	if want := []int{0, 1, 0, 1}; !slices.Equal(arms, want[:r.boss.row.Slams]) {
		t.Fatalf("the arms slammed in the order %v, want them taking turns from the left", arms)
	}
	if r.grid.TileFlagsAt(col+1, low)&physics.TileOneWay != 0 {
		t.Fatal("the ledge the hero stood on is whole after the arms slammed onto it")
	}
	if r.Hero().Grounded && r.body.Bounds().Bottom() <= float32(low)*r.tile+1 {
		t.Fatal("the hero still stands on the broken ledge")
	}
	// It grows back once its time is up, the hero long gone from it.
	standOn(r, 1, 16)
	for range steps(r.boss.row.Rebuild) + 2 {
		r.Step(Input{})
	}
	if r.grid.TileFlagsAt(col+1, low)&physics.TileOneWay == 0 {
		t.Fatal("the broken ledge did not grow back")
	}
}

func TestTheClapBringsBothArmsDownAtOnceApartThenOpensTheHead(t *testing.T) {
	for _, col := range []int{4, 10, 27} {
		r := floodgateRun(t, content.MoveClap)
		standOn(r, col, 16)
		row := r.boss.row
		stepUntil(t, r, Input{}, 5*StepRate, func() bool { return len(r.Signals()) > 0 })
		sg := r.Signals()
		if len(sg) != 2 || sg[0].Attacker != r.boss.arms[0] || sg[1].Attacker != r.boss.arms[1] {
			t.Fatalf("hero at column %d: signals %+v, want one from each arm", col, sg)
		}
		a, b := sg[0].Zone, sg[1].Zone
		if apart := b.X - a.X; apart != float32(row.ClapApart) || !overlaps(a, r.Hero().Box) && !overlaps(b, r.Hero().Box) {
			t.Fatalf("hero %+v at column %d: arms over %+v and %+v, want them clapApart's %d apart, one over the hero", r.Hero().Box, col, a, b, row.ClapApart)
		}
		var claps []int
		for range 10 * StepRate {
			left := r.boss.slamsLeft
			in := Input{}
			// Run out from under the arm over the hero toward the side with room, waiting while an arm still rests that way.
			if sg := r.Signals(); len(sg) == 2 {
				h := r.Hero().Box
				for _, z := range sg {
					if !overlaps(z.Zone, h) {
						continue
					}
					for _, d := range []float32{-1, 1} {
						to := physics.Box{X: z.Zone.Right() + 1, Y: h.Y, W: h.W, H: h.H}
						if d < 0 {
							to.X = z.Zone.X - h.W - 1
						}
						if to.X > r.tile && to.Right() < float32(r.cols-1)*r.tile && !overlaps(to, r.boss.arms[0]) && !overlaps(to, r.boss.arms[1]) && !overlaps(to, sg[0].Zone) && !overlaps(to, sg[1].Zone) {
							in.MoveX = d
							break
						}
					}
				}
			}
			r.Step(in)
			if _, ok := eventOf(r.Events(), EventHurt); ok {
				t.Fatalf("hero at column %d: running out from under the arm, the clap struck: %+v hero %+v spots %+v age %d", col, r.Events(), r.Hero().Box, r.boss.spots, r.boss.age)
			}
			if r.boss.slamsLeft != left || r.boss.phase == EnemyRecover && left == 1 {
				claps = append(claps, r.Steps())
				if r.boss.arms[0].Bottom() != r.boss.floor || r.boss.arms[1].Bottom() != r.boss.floor {
					t.Fatalf("after a clap the arms stand at %+v, want both down on the ground", r.boss.arms)
				}
			}
			if r.boss.phase == EnemyRecover {
				break
			}
		}
		if boss, _ := r.Boss(); len(claps) != row.Claps || !boss.Open {
			t.Fatalf("hero at column %d: %d claps then the head open %v, want claps' %d then the head down", col, len(claps), boss.Open, row.Claps)
		}
	}
}

func TestOnlyTheUpperLedgesAvoidTheGates(t *testing.T) {
	ledges := floodgateRun(t).room.LedgeRows()
	for _, tc := range []struct {
		name string
		row  int
		hit  bool
	}{
		{"ground", 16, true},
		{"lower ledge", ledges[2], true},
		{"upper ledge", ledges[1], false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := floodgateRun(t, content.MoveGates)
			col := ledgeAt(r, tc.row)
			if tc.row == 16 {
				col = 4
			}
			standOn(r, col+1, tc.row)
			hit := false
			for range 10 * StepRate {
				in := Input{}
				// A dodge as the gate arrives does not pass it.
				for _, h := range r.Hazards() {
					if overlaps(grow(h.Box, 20), r.Hero().Box) {
						in.Dodge = true
					}
				}
				r.Step(in)
				if e, ok := eventOf(r.Events(), EventHurt); ok && e.Source == r.boss.source(content.MoveGates) {
					hit = true
				}
				if r.boss.move == "" && len(r.boss.hazards) == 0 && r.steps > 3*StepRate {
					break
				}
			}
			if hit != tc.hit {
				t.Fatalf("on the %s the gates hit %v, want %v", tc.name, hit, tc.hit)
			}
		})
	}
}

func TestTheSummonLetsOutItsMachinesOnceAtATime(t *testing.T) {
	r := floodgateRun(t, content.MoveSummon)
	row := r.boss.row
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return len(r.enemies) > 1 })
	if n := len(r.enemies) - 1; n != row.SummonCount || r.enemies[1].row.ID != row.Summon {
		t.Fatalf("the floodgate let out %d %s, want %d %s", n, r.enemies[1].row.ID, row.SummonCount, row.Summon)
	}
	for range 4 * steps(row.SummonWindup+row.Rest) {
		r.Step(Input{Dodge: true})
	}
	if n := len(r.enemies) - 1; n != row.SummonCount {
		t.Fatalf("with its machines standing it let out %d in all, want %d", n, row.SummonCount)
	}
}

func TestTheHeadDropsOpenToHitsAfterTheSlams(t *testing.T) {
	r := floodgateRun(t, content.MoveSlam)
	standOn(r, 4, 16)
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return r.boss.phase == EnemyRecover })
	c := r.boss.core.box()
	b := r.body.Bounds()
	r.body.Translate(c.X-8-b.Right(), 0)
	r.facing = 1
	landed := 0
	for i := range steps(r.boss.row.Stuck) + StepRate {
		r.Step(Input{Attack: i%2 == 0})
		boss, _ := r.Boss()
		for _, e := range r.Events() {
			if e.Kind == EventHit && e.Target == boss.ID {
				landed++
				if !boss.Open {
					t.Fatal("a hit landed on the head aloft")
				}
			}
		}
	}
	if landed == 0 {
		t.Fatalf("no hit landed while the arms were stuck; hero %+v head %+v", r.Hero().Box, r.boss.core.box())
	}
}

func TestTheSecondPhaseDropsTheHighestLedgesForGood(t *testing.T) {
	r := floodgateRun(t, content.MoveSlam)
	top := r.room.LedgeRows()[0]
	r.Step(Input{})
	if ledgeAt(r, top) < 0 || r.boss.second {
		t.Fatal("the highest ledges fell before the second phase")
	}
	r.boss.core.health = int(r.boss.row.SecondPhase * float64(r.boss.row.Health))
	r.Step(Input{})
	if _, ok := eventOf(r.Events(), EventPhase); !ok || !r.boss.second {
		t.Fatal("half health did not start the second phase")
	}
	for range 3 * steps(r.boss.row.Rebuild) {
		r.Step(Input{})
	}
	if c := ledgeAt(r, top); c >= 0 {
		t.Fatalf("a ledge of the highest row stands at column %d in the second phase", c)
	}
	if ledgeAt(r, r.room.LedgeRows()[1]) < 0 {
		t.Fatal("the second phase dropped more than the highest row")
	}
}

func TestTheFloodgateReplaysExactly(t *testing.T) {
	play := func() (Hero, Boss, []Hazard) {
		r := zoneBossRun(t, 2, nil)
		for i := range 40 * StepRate {
			r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Dodge: i%61 == 0, Jump: i%45 < 10})
		}
		boss, _ := r.Boss()
		return r.Hero(), boss, r.Hazards()
	}
	a, ba, ha := play()
	b, bb, hb := play()
	if a != b || !reflect.DeepEqual(ba, bb) || !slices.Equal(ha, hb) {
		t.Fatalf("two runs of the same inputs ended apart: %+v %+v and %+v %+v", a, ba, b, bb)
	}
}
