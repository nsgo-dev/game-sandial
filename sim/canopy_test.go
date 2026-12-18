package sim

import (
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// canopyRun starts a run of the canopy's arena alone, the canopy repeating pattern soon after the hero settles.
func canopyRun(t *testing.T, pattern ...string) *Run {
	t.Helper()
	return zoneBossRun(t, 3, func(b *content.Boss) { b.Pattern, b.Opening = pattern, StepDuration*10 })
}

// clawsOf returns the claws the canopy's split sent off.
func clawsOf(r *Run) []*enemy { return r.boss.claws }

func TestEveryCanopyMoveSignalsItsWindupThenStrikes(t *testing.T) {
	for _, move := range []string{content.MoveSweep, content.MoveRoots, content.MoveScatter} {
		t.Run(move, func(t *testing.T) {
			r := canopyRun(t, move)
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

func TestJumpingTheSweepPassesIt(t *testing.T) {
	r := canopyRun(t, content.MoveSweep)
	standOn(r, 10, 16)
	held := 0
	for range 10 * StepRate {
		for _, h := range r.Hazards() {
			if d := h.Box.X - r.Hero().Box.Right(); h.VX < 0 && d > 0 && d < 150 && r.Hero().Grounded && held == 0 {
				held = 20
			}
		}
		in := Input{Jump: held > 0}
		held = max(0, held-1)
		r.Step(in)
		if e, ok := eventOf(r.Events(), EventHurt); ok {
			t.Fatalf("hit by %q jumping the sweep", e.Source)
		}
		if r.boss.phase == EnemyRecover && len(r.boss.hazards) == 0 {
			return
		}
	}
	t.Fatal("the sweep never ran out")
}

func TestRunningOutOfTheShadowsAvoidsTheRoots(t *testing.T) {
	r := canopyRun(t, content.MoveRoots)
	standOn(r, 10, 16)
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return r.boss.phase == EnemyWindup })
	for range 3 * StepRate {
		in := Input{}
		for _, s := range r.Signals() {
			if overlaps(s.Zone, r.Hero().Box) {
				// Out by the side away from the trunk, where the other roots are least likely to be in the way.
				in.MoveX = -1
				if hx, _ := r.Hero().Box.Center(); s.Zone.X+s.Zone.W/2 < hx {
					in.MoveX = 1
				}
			}
		}
		r.Step(in)
		if e, ok := eventOf(r.Events(), EventHurt); ok {
			t.Fatalf("hit by %q running out of the shadows", e.Source)
		}
	}
}

func TestTheCrownDroopsOpenToHitsAfterTheSweep(t *testing.T) {
	r := canopyRun(t, content.MoveSweep)
	standOn(r, 4, 16)
	stepUntil(t, r, Input{Dodge: true}, 10*StepRate, func() bool { return r.boss.phase == EnemyRecover })
	r.boss.hazards = nil
	c := r.boss.core.box()
	b := r.body.Bounds()
	r.body.Translate(c.X-8-b.Right(), 0)
	r.facing = 1
	landed := 0
	for i := range steps(r.boss.row.Droop) + StepRate {
		r.Step(Input{Attack: i%2 == 0})
		boss, _ := r.Boss()
		for _, e := range r.Events() {
			if e.Kind == EventHit && e.Target == boss.ID {
				landed++
				if !boss.Open {
					t.Fatal("a hit landed on the crown aloft")
				}
			}
		}
	}
	if landed == 0 {
		t.Fatalf("no hit landed while the crown drooped; hero %+v crown %+v", r.Hero().Box, r.boss.core.box())
	}
}

func TestTheScatterDropsItsMachinesOnceAtATime(t *testing.T) {
	r := canopyRun(t, content.MoveScatter)
	row := r.boss.row
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return len(r.enemies) > 1 })
	if n := len(r.enemies) - 1; n != row.ScatterCount || r.enemies[1].row.ID != row.Scatter {
		t.Fatalf("the canopy dropped %d %s, want %d %s", n, r.enemies[1].row.ID, row.ScatterCount, row.Scatter)
	}
	for range 4 * steps(row.ScatterWindup+row.Rest) {
		r.Step(Input{Dodge: true})
	}
	if n := len(r.enemies) - 1; n != row.ScatterCount {
		t.Fatalf("with its machines standing it dropped %d in all, want %d", n, row.ScatterCount)
	}
}

func TestTheSplitShowsTheWeakPointOnlyOnceBothClawsAreDown(t *testing.T) {
	r := canopyRun(t, content.MoveSweep)
	standOn(r, 4, 16)
	row := r.boss.row
	r.boss.core.health = int(row.SecondPhase * float64(row.Health))
	r.Step(Input{})
	if _, ok := eventOf(r.Events(), EventPhase); !ok || !r.boss.second {
		t.Fatal("half health did not split the canopy")
	}
	claws := clawsOf(r)
	if len(claws) != 2 || claws[0].row.ID != row.Claw {
		t.Fatalf("the split sent off %d claws, want 2 %s", len(claws), row.Claw)
	}
	for _, c := range claws {
		if c.box().Bottom() >= r.boss.floor {
			t.Fatalf("a claw stands on the ground at %+v, want it flying", c.box())
		}
	}
	// With the claws up the sweep leaves the crown aloft, and the trunk walks after the hero.
	x := r.boss.x
	for range 2 * steps(row.SweepWindup+row.Rest+row.Droop) {
		r.vitals.health = 100
		r.Step(Input{})
		if !r.boss.core.aloft {
			t.Fatal("the crown came down with both claws flying")
		}
	}
	if r.boss.x >= x {
		t.Fatalf("the trunk stood at %v, then %v; want it walking toward the hero on its left", x, r.boss.x)
	}
	claws[0].dead = true
	r.Step(Input{})
	if !r.boss.core.aloft {
		t.Fatal("the crown came down with a claw still flying")
	}
	claws[1].dead = true
	r.Step(Input{})
	if r.boss.core.aloft || !r.boss.exposed {
		t.Fatal("the crown stayed aloft with both claws down")
	}
	// After that window the sweep droops it again.
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { r.vitals.health = 100; return r.boss.phase == EnemyWindup })
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { r.vitals.health = 100; return r.boss.phase == EnemyRecover })
	if r.boss.core.aloft {
		t.Fatal("the sweep left the crown aloft once its weak point showed")
	}
}

func TestAtTheEchoOfBossMovesTheSplitSendsAThirdClaw(t *testing.T) {
	r := zoneBossRun(t, 3, func(b *content.Boss) {
		b.Pattern, b.Opening, b.Claws = []string{content.MoveRoots}, StepDuration*10, b.ExtraClaws
	})
	standOn(r, 4, 16)
	row := r.boss.row
	r.boss.core.health = int(row.SecondPhase * float64(row.Health))
	r.Step(Input{})
	claws := clawsOf(r)
	if len(claws) != 3 {
		t.Fatalf("the split sent off %d claws, want extraClaws' 3", len(claws))
	}
	rw, _ := r.Size()
	for i, c := range claws {
		if b := c.box(); b.X < r.tile || b.Right() > rw-r.tile || b.Bottom() >= r.boss.floor {
			t.Fatalf("claw %d stands at %+v, want it flying inside the room", i, b)
		}
		for _, o := range claws[:i] {
			if overlaps(c.box(), o.box()) {
				t.Errorf("claws at %+v and %+v overlap", c.box(), o.box())
			}
		}
	}
	for i, c := range claws {
		r.vitals.health = 100
		r.Step(Input{})
		if !r.boss.core.aloft {
			t.Fatalf("the crown came down with %d claws still flying", len(claws)-i)
		}
		c.dead = true
	}
	r.Step(Input{})
	if r.boss.core.aloft || !r.boss.exposed {
		t.Fatal("the crown stayed aloft with every claw down")
	}
}

func TestTheCanopyReplaysExactly(t *testing.T) {
	play := func() (Hero, Boss, []Hazard) {
		r := zoneBossRun(t, 3, nil)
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
