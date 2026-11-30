package sim

import (
	"math"
	"slices"
	"testing"
)

// dashBy dodges with in held and returns how far the dash carried the hero over its steps.
func dashBy(t *testing.T, r *Run, in Input) (dx, dy float32) {
	t.Helper()
	n, _ := r.content.Player.Dash()
	start := r.Hero().Box
	in.Dodge = true
	r.Step(in)
	in.Dodge = false
	for range n - 1 {
		if !r.Hero().Dashing {
			t.Fatal("the dash ended early")
		}
		r.Step(in)
	}
	end := r.Hero().Box
	return end.X - start.X, end.Y - start.Y
}

func TestTheDodgeDashesItsDistance(t *testing.T) {
	want := float32(testRun(t, emptyFloor).content.Player.DashDistance)
	near := func(v, w float32) bool { return math.Abs(float64(v-w)) < 0.5 }
	for _, tc := range []struct {
		name   string
		facing int
		in     Input
		dx, dy float32
	}{
		{"with the stick at rest, where the hero faces", 1, Input{}, want, 0},
		{"with the stick at rest facing left", -1, Input{}, -want, 0},
		{"toward the stick", 1, Input{MoveX: -1}, -want, 0},
		{"up toward the stick", 1, Input{MoveY: 1}, 0, -want},
		{"not down into the ground", 1, Input{MoveX: 1, MoveY: -1}, want, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := testRun(t, "#..............#\n#..............#\n#..............#\n#......P......E#\n################\n")
			r.facing = tc.facing
			dx, dy := dashBy(t, r, tc.in)
			if !near(dx, tc.dx) || !near(dy, tc.dy) {
				t.Fatalf("the dash moved the hero %v, %v, want %v, %v", dx, dy, tc.dx, tc.dy)
			}
		})
	}
}

func TestTheDashIsAboutTwoHeroWidths(t *testing.T) {
	p := testRun(t, emptyFloor).content.Player
	if w := float32(p.DashDistance) / float32(p.Width); w < 1.75 || w > 2.25 {
		t.Fatalf("the dash covers %v hero widths, want about two", w)
	}
}

func TestADashIsInvulnerableAndDodgesPerfectly(t *testing.T) {
	r := testRun(t, emptyFloor)
	n, _ := r.content.Player.Dash()
	r.Step(Input{Dodge: true})
	for i := range n - 1 {
		if h := r.Hero(); !h.Dashing || !h.Invulnerable {
			t.Fatalf("step %d of the dash: dashing %v, invulnerable %v", i+1, h.Dashing, h.Invulnerable)
		}
		r.strike(Attack{Damage: 10, Source: "test"})
		r.Step(Input{})
		want := EventDodged
		if r.vitals.dodgeAge < r.vitals.perfect {
			want = EventPerfectDodge
		}
		if !slices.Contains(kinds(r.Events()), want) || r.Hero().Health != r.Hero().MaxHealth {
			t.Fatalf("a hit during the dash reported %v, want %v and no damage", kinds(r.Events()), want)
		}
	}
	if r.vitals.dodgeAge >= r.vitals.perfect {
		t.Fatal("the dash outlasted the perfect-dodge window, so the test missed the perfect dodge")
	}
}

func TestADashInTheAirHoldsItsHeight(t *testing.T) {
	r := testRun(t, "#..............#\n#..............#\n#..............#\n#......P......E#\n################\n")
	stepUntil(t, r, Input{Jump: true}, 30, func() bool { return r.Hero().VY >= 0 && !r.Hero().Grounded })
	_, dy := dashBy(t, r, Input{MoveX: 1})
	if dy != 0 {
		t.Fatalf("a dash ahead in the air moved the hero %v up or down, want level", dy)
	}
}
