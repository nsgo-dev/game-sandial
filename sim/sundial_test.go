package sim

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
)

// sundialRun starts a run of the sundial's arena alone, the sundial repeating pattern at dawn soon after the hero settles, its shadow kept from draining unless shade is set.
func sundialRun(t *testing.T, shade bool, edit func(*content.Boss)) *Run {
	t.Helper()
	return zoneBossRun(t, 4, func(b *content.Boss) {
		b.Opening = StepDuration * 10
		if !shade {
			b.ShadeTick = time.Hour
		}
		if edit != nil {
			edit(b)
		}
	})
}

// atHour drops the sundial's health to the share where hour starts and steps once for it to begin.
func atHour(r *Run, h Hour) {
	b := r.boss
	share := b.row.NoonAt
	if h == HourDusk {
		share = b.row.DuskAt
	}
	b.core.health = int(share * float64(b.row.Health))
	r.Step(Input{})
}

func TestEverySundialMoveSignalsItsWindupThenStrikes(t *testing.T) {
	for _, tc := range []struct {
		move string
		hour Hour
	}{{content.MoveGnomon, HourDawn}, {content.MoveLight, HourNoon}, {content.MoveMarks, HourNoon}, {content.MoveStop, HourDusk}} {
		t.Run(tc.move, func(t *testing.T) {
			r := sundialRun(t, false, func(b *content.Boss) {
				b.Pattern, b.NoonPattern, b.DuskPattern = []string{tc.move}, []string{tc.move}, []string{tc.move}
			})
			if tc.hour != HourDawn {
				atHour(r, tc.hour)
			}
			row := r.boss.row
			src := row.ID + "/" + tc.move
			signalled, placed := 0, false
			for range 10 * StepRate {
				r.Step(Input{})
				for _, s := range r.Signals() {
					if s.Source != src || s.Zone.Empty() {
						t.Fatalf("signal %+v, want %s over a zone", s, src)
					}
					if overlaps(s.Zone, r.Hero().Box) {
						signalled++
						continue
					}
					if tc.move != content.MoveLight && tc.move != content.MoveMarks {
						t.Fatalf("signal %+v leaves out the hero, which the %s strikes wherever it stands", s, tc.move)
					}
					if !placed {
						// Stand in the first lane marked, so the move strikes.
						standOn(r, int((s.Zone.X+s.Zone.W/2)/r.tile), 16)
						placed = true
					}
				}
				hurt, ok := eventOf(r.Events(), EventHurt)
				if !ok {
					hurt, ok = eventOf(r.Events(), EventHeld)
				}
				if ok {
					if hurt.Source != src || signalled < steps(row.Windup(tc.move))/2 {
						t.Fatalf("struck by %q after %d steps of signal, want %q after its windup", hurt.Source, signalled, src)
					}
					return
				}
			}
			t.Fatalf("the %s never struck the hero", tc.move)
		})
	}
}

func TestJumpingTheGnomonPassesItAndOpensTheHeart(t *testing.T) {
	r := sundialRun(t, false, func(b *content.Boss) { b.Pattern = []string{content.MoveGnomon} })
	standOn(r, 10, 16)
	held, opened := 0, -1
	for i := range 15 * StepRate {
		for _, h := range r.Hazards() {
			if d := h.Box.X - r.Hero().Box.Right(); h.VX < 0 && d > 0 && d < 120 && r.Hero().Grounded && held == 0 {
				held = 20
			}
			if d := r.Hero().Box.X - h.Box.Right(); h.VX > 0 && d > 0 && d < 120 && r.Hero().Grounded && held == 0 {
				held = 20
			}
		}
		in := Input{Jump: held > 0}
		held = max(0, held-1)
		r.Step(in)
		if e, ok := eventOf(r.Events(), EventHurt); ok {
			t.Fatalf("hit by %q jumping the gnomon", e.Source)
		}
		b, _ := r.Boss()
		switch {
		case b.Open && opened < 0:
			opened = i
		case !b.Open && opened >= 0:
			if open := i - opened; open != steps(r.boss.row.HeartOpen) {
				t.Fatalf("the heart stayed open %d steps, want %d", open, steps(r.boss.row.HeartOpen))
			}
			return
		}
	}
	t.Fatal("the heart never opened and closed after the sweep")
}

func TestTheDawnShadowMovesRightAndDrainsWhoeverStandsInIt(t *testing.T) {
	r := sundialRun(t, true, func(b *content.Boss) { b.Pattern, b.Opening = []string{content.MoveGnomon}, time.Hour })
	shadeAt := func() float32 {
		for _, h := range r.Hazards() {
			if h.Source == "giant_sundial/"+Shade {
				return h.Box.X + h.Box.W/2
			}
		}
		return -1
	}
	// Out of its way, behind it, the hero is safe.
	standOn(r, 2, 16)
	stepUntil(t, r, Input{}, 10*StepRate, func() bool { return shadeAt() > 8*r.tile })
	x := shadeAt()
	for range StepRate {
		r.Step(Input{})
		if _, ok := eventOf(r.Events(), EventHurt); ok {
			t.Fatal("the shadow drained a hero out of it")
		}
	}
	if shadeAt() <= x {
		t.Fatalf("the shadow stood at %v and then %v, want it moving right", x, shadeAt())
	}
	ahead := int(shadeAt()/r.tile) + 1
	drained := 0
	for range 2 * StepRate {
		standOn(r, ahead, 16)
		r.Step(Input{})
		if e, ok := eventOf(r.Events(), EventHurt); ok && e.Source == "giant_sundial/"+Shade {
			drained++
		}
	}
	if want := int(2 * time.Second / r.boss.row.ShadeTick); drained < want-1 {
		t.Fatalf("the shadow drained %d times in 2s, want about %d", drained, want)
	}
}

func TestTheHoursFollowTheHealthAndTurnTheDialOnlyAtNoon(t *testing.T) {
	r := sundialRun(t, false, nil)
	if b, _ := r.Boss(); b.Hour != HourDawn || len(b.Platforms) != 0 {
		t.Fatalf("the fight starts at %v with %d platforms, want dawn without any", b.Hour, len(b.Platforms))
	}
	atHour(r, HourNoon)
	e, ok := eventOf(r.Events(), EventPhase)
	b, _ := r.Boss()
	if !ok || e.Target != "noon" || b.Hour != HourNoon || len(b.Platforms) != r.boss.row.Platforms {
		t.Fatalf("at noon's share the sundial is at %v with %d platforms, event %+v; want noon with %d", b.Hour, len(b.Platforms), e, r.boss.row.Platforms)
	}
	before := b.Platforms[0]
	r.Step(Input{})
	b, _ = r.Boss()
	if b.Platforms[0] == before {
		t.Fatal("the dial's platforms stand still at noon")
	}
	lo, hi := r.floorSpan()
	short := 0.0
	for _, h := range r.Hazards() {
		if h.Source == "giant_sundial/"+Shade {
			short += float64(h.Box.W)
		}
	}
	atHour(r, HourDusk)
	b, _ = r.Boss()
	if b.Hour != HourDusk || len(b.Platforms) != 0 || len(r.platforms) != 0 {
		t.Fatalf("at dusk's share the sundial is at %v with %d platforms, want dusk without any", b.Hour, len(b.Platforms))
	}
	long := 0.0
	for _, h := range r.Hazards() {
		if h.Source == "giant_sundial/"+Shade {
			long += float64(h.Box.W)
		}
	}
	if short*3 > float64(hi-lo) || long*2 < float64(hi-lo) {
		t.Fatalf("the shadow covers %v at noon and %v at dusk of %v, want it short at noon and over half at dusk", short, long, hi-lo)
	}
}

func TestTheDialCarriesTheHeroRidingIt(t *testing.T) {
	r := sundialRun(t, false, func(b *content.Boss) { b.NoonPattern, b.Opening = []string{content.MoveMarks}, time.Hour })
	atHour(r, HourNoon)
	p := r.boss.dial[0].Body.Bounds()
	h := r.body.Bounds()
	r.body.Translate(p.X+p.W/2-h.X-h.W/2, p.Y-h.Bottom())
	r.body.VX, r.body.VY = 0, 0
	for range 10 {
		r.Step(Input{})
	}
	if r.ctrl.Body.Riding == nil {
		t.Fatal("the hero set on a platform of the dial does not ride it")
	}
	x0, y0 := r.Hero().Box.Center()
	for range StepRate {
		r.Step(Input{})
	}
	x1, y1 := r.Hero().Box.Center()
	if x0 == x1 && y0 == y1 {
		t.Fatal("the hero on the turning dial stands still")
	}
}

func TestEachRowOfLightLiesHalfAGapOffTheLast(t *testing.T) {
	r := sundialRun(t, false, func(b *content.Boss) { b.NoonPattern = []string{content.MoveLight} })
	atHour(r, HourNoon)
	var rows [][]float32
	last := -1
	for range 10 * StepRate {
		r.Step(Input{})
		if len(r.Signals()) == 0 || r.Signals()[0].Age != 0 {
			continue
		}
		var xs []float32
		for _, s := range r.Signals() {
			xs = append(xs, s.Zone.X)
		}
		rows = append(rows, xs)
		if last = len(rows); last == r.boss.row.LightRows {
			break
		}
	}
	if len(rows) != r.boss.row.LightRows {
		t.Fatalf("%d rows of light, want %d", len(rows), r.boss.row.LightRows)
	}
	half := float32(r.boss.row.LightSpacing) / 2
	for i := 1; i < len(rows); i++ {
		if d := mod32(rows[i][0]-rows[i-1][0], 2*half); d != half {
			t.Fatalf("row %d lies %v off the last, want %v", i, d, half)
		}
	}
}

func TestDuskSweepsTheGnomonThereAndBackFaster(t *testing.T) {
	r := sundialRun(t, false, func(b *content.Boss) { b.DuskPattern = []string{content.MoveGnomon} })
	atHour(r, HourDusk)
	standOn(r, 2, 16)
	var ways []float32
	for range 15 * StepRate {
		// Held up out of reach, the hero lets the sweeps pass.
		standOn(r, 2, 10)
		r.Step(Input{})
		for _, h := range r.Hazards() {
			if h.Source == "giant_sundial/gnomon" && (len(ways) == 0 || (ways[len(ways)-1] > 0) != (h.VX > 0)) {
				ways = append(ways, h.VX)
			}
		}
		if b, _ := r.Boss(); b.Open {
			break
		}
	}
	row := r.boss.row
	if len(ways) != row.DuskSweeps || ways[0] <= 0 || ways[1] >= 0 || ways[0] != row.DuskGnomonSpeed || row.DuskGnomonSpeed <= row.GnomonSpeed {
		t.Fatalf("dusk sweeps %v, want %d sweeps there and back at %v, faster than dawn's %v", ways, row.DuskSweeps, row.DuskGnomonSpeed, row.GnomonSpeed)
	}
}

func TestStoppedTimeHoldsTheHeroUnlessADodgeCarriesItThrough(t *testing.T) {
	for _, dodge := range []bool{false, true} {
		r := sundialRun(t, false, func(b *content.Boss) { b.DuskPattern = []string{content.MoveStop} })
		atHour(r, HourDusk)
		standOn(r, 4, 16)
		held := 0
		for range 5 * StepRate {
			in := Input{MoveX: 1}
			for _, s := range r.Signals() {
				in.Dodge = dodge && s.Windup-s.Age == 3
			}
			x := r.Hero().Box.X
			r.Step(in)
			if r.Hero().Held {
				held++
				if held > 1 && r.Hero().Box.X != x {
					t.Fatal("the held hero moved")
				}
			} else if held > 0 {
				break
			}
		}
		switch {
		case dodge && held > 0:
			t.Fatal("a dodge on the signal did not carry the hero through stopped time")
		case !dodge && held != steps(r.boss.row.Hold):
			t.Fatalf("stopped time held the hero %d steps, want %d", held, steps(r.boss.row.Hold))
		}
	}
}

func TestBeatingTheSundialClearsTheRun(t *testing.T) {
	r := sundialRun(t, false, nil)
	r.boss.core.health = 0
	r.boss.core.dead = true
	r.Step(Input{})
	if r.State() != Cleared || r.Memories() != r.content.Economy.FinaleMemories {
		t.Fatalf("beating the sundial left the run %v with %d memories, want it cleared with %d", r.State(), r.Memories(), r.content.Economy.FinaleMemories)
	}
	if _, ok := eventOf(r.Events(), EventClear); !ok {
		t.Fatal("beating the sundial sent no clear")
	}
}

func TestTheSundialReplaysExactly(t *testing.T) {
	play := func() (Hero, Boss, []Hazard) {
		r := sundialRun(t, true, nil)
		for i := range 40 * StepRate {
			if i == 15*StepRate {
				atHour(r, HourNoon)
			}
			if i == 28*StepRate {
				atHour(r, HourDusk)
			}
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
