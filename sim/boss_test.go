package sim

import (
	"reflect"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// bossRun starts a run of zone 1's boss room alone, with the boss's row edited, and lets the hero settle onto the ground.
func bossRun(t *testing.T, edit func(*content.Boss)) *Run {
	t.Helper()
	return zoneBossRun(t, 0, edit)
}

// zoneBossRun starts a run of the boss room of zone alone, with the boss's row edited, and lets the hero settle onto the ground.
func zoneBossRun(t *testing.T, zone int, edit func(*content.Boss)) *Run {
	t.Helper()
	c := *content.Default()
	c.Bosses = slices.Clone(c.Bosses)
	row := c.Boss(c.Zones[zone].Boss)
	if edit != nil {
		edit(row)
	}
	r, err := newRun(&c, 1, []Stop{{Kind: RoomBoss, Zone: zone, Layout: c.Layouts[row.Layout()]}})
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		r.Step(Input{})
	}
	return r
}

// only repeats move alone, starting soon after the hero settles.
func only(move string) func(*content.Boss) {
	return func(b *content.Boss) { b.Pattern, b.Opening = []string{move}, StepDuration*10 }
}

var bossMoves = []string{content.MoveStrike, content.MoveEcho, content.MovePeal, content.MoveBackflow}

func TestEveryBossMoveSignalsItsWindupThenStrikes(t *testing.T) {
	for _, move := range bossMoves {
		t.Run(move, func(t *testing.T) {
			r := bossRun(t, only(move))
			row := r.boss.row
			src := row.ID + "/" + move
			signalled, hurt := 0, ""
			for range 10 * StepRate {
				r.Step(Input{})
				if len(r.Signals()) > 0 {
					signalled++
				}
				for _, s := range r.Signals() {
					if s.Source != src || s.Windup != steps(row.Windup(move)) || s.Zone.Empty() {
						t.Fatalf("signal %+v, want %s winding up %d steps over a zone", s, src, steps(row.Windup(move)))
					}
				}
				if len(r.Hazards()) > 0 && signalled != steps(row.Windup(move)) {
					t.Fatalf("the move struck after %d steps of signal, want its windup's %d", signalled, steps(row.Windup(move)))
				}
				if e, ok := eventOf(r.Events(), EventHurt); ok {
					hurt = e.Source
					break
				}
			}
			if hurt != src {
				t.Fatalf("the first hit came from %q, want %q", hurt, src)
			}
		})
	}
}

func TestTheEchoSendsItsWavesAtShrinkingGaps(t *testing.T) {
	r := bossRun(t, only(content.MoveEcho))
	row := r.boss.row
	var sent []int
	for len(sent) < row.EchoWaves {
		r.Step(Input{})
		for _, h := range r.Hazards() {
			if h.Age == 1 {
				sent = append(sent, r.Steps())
			}
		}
		if r.Steps() > 20*StepRate {
			t.Fatalf("the echo sent %d waves, want %d", len(sent), row.EchoWaves)
		}
	}
	for i := 2; i < len(sent); i++ {
		if a, b := sent[i-1]-sent[i-2], sent[i]-sent[i-1]; b >= a {
			t.Errorf("waves at steps %v: gap %d after %d, want each gap shorter", sent, b, a)
		}
	}
	if gap := sent[1] - sent[0]; gap != steps(row.EchoGap) {
		t.Errorf("the first gap is %d steps, want echoGap's %d", gap, steps(row.EchoGap))
	}
}

func TestThePealSendsLowAndHighWavesInTurnAtItsGap(t *testing.T) {
	r := bossRun(t, only(content.MovePeal))
	row := r.boss.row
	var sent, heights []int
	for len(sent) < row.PealWaves {
		r.Step(Input{Dodge: r.Steps()%61 == 0})
		for _, h := range r.Hazards() {
			if h.Age == 1 {
				sent, heights = append(sent, r.Steps()), append(heights, int(h.Box.H))
			}
		}
		if r.Steps() > 20*StepRate {
			t.Fatalf("the peal sent %d waves, want %d", len(sent), row.PealWaves)
		}
	}
	for i := range sent {
		want := row.WaveHeight
		if i%2 == 1 {
			want = row.HighWaveHeight
		}
		if heights[i] != want {
			t.Errorf("wave %d is %d tall, want %d: heights %v", i, heights[i], want, heights)
		}
		if i > 0 && sent[i]-sent[i-1] != steps(row.PealGap) {
			t.Errorf("waves at steps %v, want them pealGap's %d steps apart", sent, steps(row.PealGap))
		}
	}
}

func TestJumpingTheLowWavesAndDodgingTheHighOnesAvoidsThePeal(t *testing.T) {
	r := bossRun(t, only(content.MovePeal))
	got := fight(t, r, content.MovePeal, func(r *Run) Input {
		k, high := waveEta(r), false
		hero := r.Hero().Box
		for _, h := range r.Hazards() {
			gap := h.Box.X - hero.Right()
			if h.VX > 0 {
				gap = hero.X - h.Box.Right()
			}
			if gap >= 0 && int(gap/(abs(h.VX)/StepRate)) == k {
				high = h.Box.H > float32(r.boss.row.WaveHeight)
			}
		}
		if high {
			return Input{Dodge: k >= 0 && k <= 2}
		}
		return Input{Jump: (k >= 0 && k <= 6) || !r.Hero().Grounded}
	})
	if slices.Contains(got, EventHurt) || !slices.Contains(got, EventDodged) && !slices.Contains(got, EventPerfectDodge) {
		t.Fatalf("jumping and dodging the peal did %v, want it cleared with dodges", got)
	}
}

func TestJumpingAloneDoesNotClearAHighWave(t *testing.T) {
	r := bossRun(t, only(content.MovePeal))
	got := fight(t, r, content.MovePeal, func(r *Run) Input {
		k := waveEta(r)
		return Input{Jump: (k >= 0 && k <= 6) || !r.Hero().Grounded}
	})
	if !slices.Contains(got, EventHurt) {
		t.Fatalf("jumping every wave of the peal did %v, want a high one to strike", got)
	}
}

func TestTheBackflowShadowsOneSpotUnderTheHeroAndTwoApart(t *testing.T) {
	r := bossRun(t, only(content.MoveBackflow))
	stepUntil(t, r, Input{}, 5*StepRate, func() bool { return len(r.Signals()) > 0 })
	sg := r.Signals()
	if len(sg) != r.boss.row.Pours {
		t.Fatalf("%d shadows, want pours' %d", len(sg), r.boss.row.Pours)
	}
	if !overlaps(r.Hero().Box, sg[0].Zone) {
		t.Errorf("the first shadow %+v is not under the hero %+v", sg[0].Zone, r.Hero().Box)
	}
	for i := range sg {
		for j := range i {
			if overlaps(sg[i].Zone, sg[j].Zone) {
				t.Errorf("shadows %+v and %+v overlap", sg[i].Zone, sg[j].Zone)
			}
		}
	}
}

// fight plays the boss with in until the boss has struck with move and its hazards are gone, and returns the events of the hero's side.
func fight(t *testing.T, r *Run, move string, in func(*Run) Input) []EventKind {
	t.Helper()
	var got []EventKind
	struck := false
	for range 12 * StepRate {
		r.Step(in(r))
		for _, e := range r.Events() {
			switch e.Kind {
			case EventHurt, EventDodged, EventPerfectDodge:
				got = append(got, e.Kind)
			}
		}
		if len(r.Hazards()) > 0 {
			struck = true
		} else if struck {
			return got
		}
	}
	t.Fatalf("the %s never ended", move)
	return nil
}

// waveEta returns the steps until the nearest shockwave reaches the hero, or -1 while none runs at it.
func waveEta(r *Run) int {
	hero := r.Hero().Box
	best := -1
	for _, h := range r.Hazards() {
		if h.VX == 0 {
			continue
		}
		gap := h.Box.X - hero.Right()
		if h.VX > 0 {
			gap = hero.X - h.Box.Right()
		}
		if gap < 0 {
			continue
		}
		if k := int(gap / (abs(h.VX) / StepRate)); best < 0 || k < best {
			best = k
		}
	}
	return best
}

func TestJumpingOverTheShockwavesAvoidsThem(t *testing.T) {
	for _, move := range []string{content.MoveStrike, content.MoveEcho} {
		t.Run(move, func(t *testing.T) {
			r := bossRun(t, only(move))
			got := fight(t, r, move, func(r *Run) Input {
				k := waveEta(r)
				// Hold the jump to its full height, and let go on landing to press it anew.
				return Input{Jump: (k >= 0 && k <= 6) || !r.Hero().Grounded}
			})
			if len(got) != 0 {
				t.Fatalf("jumping the shockwaves did %v, want them cleared", got)
			}
		})
	}
}

func TestDodgingAsTheShockwaveArrivesAvoidsIt(t *testing.T) {
	r := bossRun(t, only(content.MoveStrike))
	got := fight(t, r, content.MoveStrike, func(r *Run) Input {
		k := waveEta(r)
		return Input{Dodge: k >= 0 && k <= 2}
	})
	if slices.Contains(got, EventHurt) || len(got) == 0 {
		t.Fatalf("dodging the shockwave did %v, want it dodged", got)
	}
}

func TestRunningOutOfTheShadowAvoidsTheSand(t *testing.T) {
	r := bossRun(t, only(content.MoveBackflow))
	// From the middle of the room there is floor to run to on either side.
	rw, _ := r.Size()
	b := r.body.Bounds()
	r.body.Translate(rw/2-b.X, 0)
	dir := float32(0)
	got := fight(t, r, content.MoveBackflow, func(r *Run) Input {
		sg := r.Signals()
		if len(sg) == 0 {
			return Input{MoveX: dir}
		}
		if dir == 0 {
			// Run out the side whose next stretch of floor no other shadow covers.
			dir = -1
			z := sg[0].Zone
			for _, s := range sg[1:] {
				if s.Zone.Right() <= z.X && s.Zone.Right() > z.X-3*r.Hero().Box.W {
					dir = 1
				}
			}
		}
		for _, s := range sg {
			if overlaps(r.Hero().Box, s.Zone) {
				return Input{MoveX: dir}
			}
		}
		return Input{}
	})
	if len(got) != 0 {
		t.Fatalf("running out of the shadow, the sand did %v", got)
	}
}

func TestTheBellOpensToHitsOnlyWhileSunkAfterAStrike(t *testing.T) {
	r := bossRun(t, only(content.MoveStrike))
	bell := r.boss.core.box()
	b := r.body.Bounds()
	r.body.Translate(bell.X-30-b.Right(), 0)
	var sinks []int
	sunk, hitAloft, hitSunk := 0, 0, 0
	for i := range 3 * steps(r.boss.row.StrikeWindup+r.boss.row.Sink+r.boss.row.Rest) {
		// Hit stop holds the boss like the rest of the run, so only the steps that ran count.
		frozen := r.HitStop() > 0
		r.Step(Input{Attack: i%2 == 0})
		boss, _ := r.Boss()
		if boss.Open {
			if !frozen {
				sunk++
			}
		} else if sunk > 0 {
			sinks, sunk = append(sinks, sunk), 0
		}
		for _, e := range r.Events() {
			if e.Kind == EventHit && e.Target == boss.ID {
				if boss.Open {
					hitSunk++
				} else {
					hitAloft++
				}
			}
		}
		for _, e := range r.Enemies() {
			if e.Boss && e.Aloft == boss.Open {
				t.Fatalf("the bell's view %+v disagrees with the boss sunk %v", e, boss.Open)
			}
		}
	}
	if want := steps(r.boss.row.Sink); len(sinks) < 2 || sinks[0] != want || sinks[1] != want {
		t.Errorf("the bell sank for %v steps, want two strikes of sink's %d", sinks, want)
	}
	if hitAloft != 0 || hitSunk == 0 {
		t.Errorf("%d hits landed on the bell aloft and %d sunk, want none aloft and some sunk", hitAloft, hitSunk)
	}
}

func TestBeatingTheBossOpensTheExitThatEndsTheZone(t *testing.T) {
	r := bossRun(t, func(b *content.Boss) { only(content.MoveStrike)(b); b.Health = 1 })
	b0, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b0.X, x.Bottom()-b0.Bottom())
	r.Step(Input{})
	if r.State() != Playing || r.ExitOpen() {
		t.Fatalf("before the boss is beaten the run is %v with the exit open %v, want it playing behind a closed exit", r.State(), r.ExitOpen())
	}
	bell := r.boss.core.box()
	b := r.body.Bounds()
	r.body.Translate(bell.X-30-b.Right(), bell.Bottom()-b.Bottom())
	cleared := false
	stepUntil(t, r, Input{}, 10*StepRate, func() bool {
		r.Step(Input{Attack: r.Steps()%2 == 0})
		if _, ok := eventOf(r.Events(), EventClear); ok {
			cleared = true
		}
		return r.ExitOpen()
	})
	if boss, _ := r.Boss(); !cleared || !boss.Beaten || len(r.Hazards()) != 0 || len(r.Signals()) != 0 {
		t.Fatalf("after the bell broke: cleared %v, boss %+v, %d hazards, %d signals; want it beaten and quiet", cleared, boss, len(r.Hazards()), len(r.Signals()))
	}
	leave(r)
	if r.State() != Cleared {
		t.Fatalf("leaving past the beaten boss the run is %v, want cleared", r.State())
	}
}

func TestADeathToTheBossNamesItsMove(t *testing.T) {
	r := bossRun(t, func(b *content.Boss) { only(content.MoveBackflow)(b) })
	r.vitals.health = 1
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return r.State() == Dead })
	if got := r.KilledBy(); got != "tide_bell/backflow" {
		t.Fatalf("KilledBy() = %q, want tide_bell/backflow", got)
	}
}

func TestTheBossReplaysExactly(t *testing.T) {
	play := func() (Hero, Boss, []Hazard) {
		r := bossRun(t, nil)
		for i := range 30 * StepRate {
			r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Skill: i%200 == 3, Dodge: i%61 == 0, Jump: i%45 < 10})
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
