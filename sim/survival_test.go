package sim

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
)

const flat = "#........#\n#P.....E.#\n##########\n"

// testAttack is the attack source the tests strike with until enemies exist.
var testAttack = Attack{Damage: 10, Source: "test"}

// strikeAfterDodge dodges, then lands testAttack age steps after the dodge started, and returns the kinds of what happened on the step it landed.
func strikeAfterDodge(r *Run, age int) []EventKind {
	for i := 0; i <= age; i++ {
		if i == age {
			r.strike(testAttack)
		}
		r.Step(Input{Dodge: i == 0})
	}
	return kinds(r.Events())
}

func kinds(events []Event) []EventKind {
	var out []EventKind
	for _, e := range events {
		out = append(out, e.Kind)
	}
	return out
}

func TestDodgeTimingsCountStepsFromThePlayerTable(t *testing.T) {
	r := testRun(t, flat)
	v := r.vitals
	if v.cooldown != StepRate || v.invulnerable != StepRate*3/10 || v.perfect != StepRate*15/100 {
		t.Fatalf("dodge timings are cooldown %d, invulnerable %d, perfect %d steps; want 1 s, 0.3 s and 0.15 s at %d steps a second", v.cooldown, v.invulnerable, v.perfect, StepRate)
	}

	c := *content.Default()
	c.Player.DodgeCooldown, c.Player.DodgeInvulnerable, c.Player.PerfectDodgeWindow = 2*time.Second, 500*time.Millisecond, 100*time.Millisecond
	tuned, err := New(&c)
	if err != nil {
		t.Fatal(err)
	}
	if v := tuned.vitals; v.cooldown != 120 || v.invulnerable != 30 || v.perfect != 6 {
		t.Fatalf("after editing the table the timings are %d, %d and %d steps, want 120, 30 and 6", v.cooldown, v.invulnerable, v.perfect)
	}
}

func TestADodgeIsInvulnerableForItsWholeWindowAndNoLonger(t *testing.T) {
	inv := testRun(t, flat).vitals.invulnerable
	for age := range inv + 3 {
		r := testRun(t, flat)
		got := strikeAfterDodge(r, age)
		hurt := slices.Contains(got, EventHurt)
		if want := age >= inv; hurt != want {
			t.Errorf("a hit %d steps into a dodge: events %v, hurt %v, want hurt %v", age, got, hurt, want)
		}
		if hurt && r.Hero().Health != r.Hero().MaxHealth-testAttack.Damage {
			t.Errorf("a hit %d steps into a dodge left %d health", age, r.Hero().Health)
		}
	}
}

func TestAPerfectDodgeIsOneStartedWithinTheWindowBeforeTheHit(t *testing.T) {
	v := testRun(t, flat).vitals
	for age := range v.invulnerable {
		r := testRun(t, flat)
		got := strikeAfterDodge(r, age)
		want := EventDodged
		if age < v.perfect {
			want = EventPerfectDodge
		}
		if len(got) == 0 || got[len(got)-1] != want || slices.Contains(got, EventHurt) {
			t.Errorf("a hit %d steps (%v) after the dodge reported %v, want %v", age, time.Duration(age)*StepDuration, got, want)
		}
		if r.Hero().Health != r.Hero().MaxHealth {
			t.Errorf("a dodged hit %d steps in took health", age)
		}
	}
}

func TestADodgeOnTheStepOfTheHitIsPerfect(t *testing.T) {
	r := testRun(t, flat)
	if got := strikeAfterDodge(r, 0); !slices.Equal(got, []EventKind{EventDodge, EventPerfectDodge}) {
		t.Fatalf("dodging on the step a hit lands reported %v", got)
	}
}

func TestDodgeWaitsOutItsCooldown(t *testing.T) {
	r := testRun(t, flat)
	cd := r.vitals.cooldown
	r.Step(Input{Dodge: true})
	if !slices.Equal(kinds(r.Events()), []EventKind{EventDodge}) || r.Hero().DodgeReady {
		t.Fatalf("pressing dodge reported %v, ready %v", kinds(r.Events()), r.Hero().DodgeReady)
	}
	// Tap dodge on every other step through the cooldown: none starts until it is over.
	for age := 1; age < cd; age++ {
		r.Step(Input{Dodge: age%2 == 0})
		if len(r.Events()) != 0 {
			t.Fatalf("dodge started again %d steps into a %d-step cooldown", age, cd)
		}
	}
	if r.Step(Input{}); !r.Hero().DodgeReady {
		t.Fatalf("dodge is not ready %d steps after the last", cd)
	}
	r.Step(Input{Dodge: true})
	if !slices.Equal(kinds(r.Events()), []EventKind{EventDodge}) {
		t.Fatalf("pressing dodge after the cooldown reported %v", kinds(r.Events()))
	}
}

func TestHoldingDodgeDodgesOnce(t *testing.T) {
	r := testRun(t, flat)
	dodges := 0
	for range 3 * r.vitals.cooldown {
		r.Step(Input{Dodge: true})
		if slices.Contains(kinds(r.Events()), EventDodge) {
			dodges++
		}
	}
	if dodges != 1 {
		t.Fatalf("holding dodge dodged %d times, want once", dodges)
	}
}

func TestTheHeroStartsAtFullHealthFromTheTable(t *testing.T) {
	h := testRun(t, flat).Hero()
	if h.Health != content.Default().Player.Health || h.Health != h.MaxHealth || h.Health != 100 {
		t.Fatalf("the hero starts with %d of %d health, want 100", h.Health, h.MaxHealth)
	}
	if h.Invulnerable || !h.DodgeReady {
		t.Fatalf("the hero starts %+v, want vulnerable with dodge ready", h)
	}
}

func TestRunningOutOfHealthEndsTheRun(t *testing.T) {
	r := testRun(t, flat)
	for r.Hero().Health > 30 {
		for r.Hero().Recover > 0 {
			r.Step(Input{})
		}
		r.strike(Attack{Damage: 35, Source: "test"})
		r.Step(Input{})
		if r.State() != Playing {
			t.Fatalf("the run ended at %d health", r.Hero().Health)
		}
	}
	for r.Hero().Recover > 0 {
		r.Step(Input{})
	}
	r.strike(Attack{Damage: 35, Source: "test"})
	r.Step(Input{})
	if got := r.Events(); !slices.Equal(kinds(got), []EventKind{EventHurt, EventDeath}) || got[0].Damage != 30 || got[1].Source != "test" {
		t.Fatalf("the killing hit reported %+v, want hurt for the last 30 health and a death", got)
	}
	if r.State() != Dead || r.Hero().Health != 0 {
		t.Fatalf("after the killing hit the run is %v with %d health", r.State(), r.Hero().Health)
	}
	x := r.Hero().Box.X
	r.strike(testAttack)
	r.Step(Input{MoveX: 1, Dodge: true})
	if len(r.Events()) != 0 || r.Hero().Box.X != x {
		t.Fatalf("a dead hero still acts: events %v, x %v from %v", r.Events(), r.Hero().Box.X, x)
	}
}

func TestDodgingAndHitsReplayExactly(t *testing.T) {
	play := func() (Hero, int) {
		r := testRun(t, flat)
		hits := 0
		for i := range 5 * StepRate {
			if i%23 == 0 {
				r.strike(testAttack)
			}
			r.Step(Input{MoveX: 1, Dodge: i%41 < 3})
			hits += len(r.Events())
		}
		return r.Hero(), hits
	}
	a, na := play()
	b, nb := play()
	if a != b || na != nb {
		t.Fatalf("two runs of the same inputs and hits ended apart: %+v (%d) and %+v (%d)", a, na, b, nb)
	}
}
