package sim

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// bounceGap is how far over the dummy aloftOver lifts the hero for a down strike or a down shot from close above.
const bounceGap = 20

// downUntilBounce attacks down once from where the hero hangs and steps until the strike bounces it, returning the bounce event, or false when none came within a second.
func downUntilBounce(r *Run) (Event, bool) {
	for i := range StepRate {
		r.Step(Input{MoveY: -1, Attack: i == 0})
		if e, ok := eventOf(r.Events(), EventBounce); ok {
			return e, true
		}
	}
	return Event{}, false
}

func TestEveryWeaponsDownStrikeBouncesTheHeroUp(t *testing.T) {
	for _, w := range content.Default().Weapons {
		t.Run(w.ID, func(t *testing.T) {
			r := armed(t, w.ID, dummyBelow)
			aloftOver(r, bounceGap)
			e, ok := downUntilBounce(r)
			if !ok || e.Source != w.ID {
				t.Fatalf("the down strike bounced %+v, %v, want a bounce off the dummy by %s", e, ok, w.ID)
			}
			if h := r.Hero(); h.VY != -r.content.Player.BounceSpeed {
				t.Fatalf("the bounce left the hero at %v, want %v up", h.VY, r.content.Player.BounceSpeed)
			}
			// A heavy hit holds the run for its hit stop before the hero rises.
			top := r.Hero().Box.Y
			for range StepRate / 2 {
				r.Step(Input{})
			}
			if h := r.Hero(); h.Box.Y >= top {
				t.Fatalf("half a second after the bounce the hero stands at %v, want above %v", h.Box.Y, top)
			}
		})
	}
}

func TestADownShotBouncesOnlyFromCloseAbove(t *testing.T) {
	// A tall room, for the shot to fly beyond the bounce's reach.
	const dummyFarBelow = "#.........#\n#.........#\n#.........#\n#.........#\n#.........#\n#.........#\n#.P..D...E#\n###########\n"
	r := armed(t, "longbow", dummyFarBelow)
	reach := float32(r.content.Player.BounceShotReach)
	// The arrow leaves the hero's middle, half its height above its feet.
	aloftOver(r, reach+r.body.Bounds().H)
	hits, _, _ := strikeAimed(r, -1)
	if len(hits) != 1 {
		t.Fatalf("the down shot from high above landed %+v, want one hit", hits)
	}
	r = armed(t, "longbow", dummyFarBelow)
	aloftOver(r, reach+r.body.Bounds().H)
	if e, ok := downUntilBounce(r); ok {
		t.Fatalf("a down shot landing beyond bounceShotReach bounced %+v", e)
	}
}

func TestABounceGivesBackTheAirDodge(t *testing.T) {
	r := testRun(t, dummyBelow)
	aloftOver(r, 300)
	r.Step(Input{Dodge: true})
	for r.Hero().Invulnerable {
		r.Step(Input{})
	}
	if r.Hero().DodgeReady {
		t.Fatal("the dodge is ready again right after the dash, so the test cannot tell a restored one")
	}
	aloftOver(r, bounceGap)
	if _, ok := downUntilBounce(r); !ok {
		t.Fatal("the down strike did not bounce")
	}
	if !r.Hero().DodgeReady {
		t.Fatal("the bounce did not give back the dodge in the air")
	}
	// The press waits out the hit stop.
	dashed := false
	for i := range StepRate / 4 {
		r.Step(Input{Dodge: i == 0})
		if dashed = r.Hero().Dashing; dashed {
			break
		}
	}
	if !dashed {
		t.Fatal("dodging after the bounce did not dash")
	}
	for r.Hero().Invulnerable {
		r.Step(Input{})
	}
	if r.Hero().DodgeReady {
		t.Fatal("a bounce gave back more than one dodge")
	}
}

func TestDownStrikesChainOffTheSameFoe(t *testing.T) {
	r := testRun(t, dummyBelow)
	aloftOver(r, bounceGap)
	bounces := 0
	for i := range 3 * StepRate {
		// Attacking down on every other step strikes again as soon as the last strike ends.
		r.Step(Input{MoveY: -1, Attack: i%2 == 0})
		if _, ok := eventOf(r.Events(), EventBounce); ok {
			bounces++
		}
		if r.Hero().Grounded {
			break
		}
	}
	if bounces < 2 {
		t.Fatalf("down strikes bounced %d times off the dummy before landing, want a chain", bounces)
	}
}

func TestTouchingABodyNeverHurts(t *testing.T) {
	for _, g := range enemyGlyphs {
		id, _ := content.EnemyFor(g)
		t.Run(id, func(t *testing.T) {
			r, _ := lone(t, g, nil)
			e := r.enemies[0]
			// Show what hides, wake what stands still and bring the mirror shade within reach, between its attacks.
			e.disguised, e.provoked, e.reflected, e.phase = false, true, false, EnemyRecover
			box, h := e.box(), r.body.Bounds()
			r.body.Translate(box.X-h.X, box.Bottom()-h.Bottom())
			r.Step(Input{})
			if hurt, ok := eventOf(r.Events(), EventHurt); ok {
				t.Fatalf("standing in its body reported %+v, want no hurt", hurt)
			}
		})
	}
}
func TestAHitLeavesTheHeroInvulnerableForAWhile(t *testing.T) {
	r := testRun(t, emptyFloor)
	full := r.Hero().Health
	r.strike(Attack{Damage: 10, Source: "test"})
	r.Step(Input{})
	n := steps(r.content.Player.HurtInvulnerable)
	for i := range n - 1 {
		if h := r.Hero(); h.Recover == 0 {
			t.Fatalf("step %d after the hit: the hero no longer recovers", i)
		}
		r.strike(Attack{Damage: 10, Source: "test"})
		r.Step(Input{})
		if slices.ContainsFunc(r.Events(), func(e Event) bool { return e.Kind == EventHurt || e.Kind == EventDodged }) {
			t.Fatalf("step %d after the hit reported %v, want the hit ignored", i, kinds(r.Events()))
		}
	}
	if h := r.Hero(); h.Health != full-10 {
		t.Fatalf("health %d during the recovery, want one hit taken from %d", h.Health, full)
	}
	r.Step(Input{})
	r.strike(Attack{Damage: 10, Source: "test"})
	r.Step(Input{})
	if !slices.Contains(kinds(r.Events()), EventHurt) {
		t.Fatalf("a hit after the recovery reported %v, want it to land", kinds(r.Events()))
	}
}

func TestTheDashPassesThroughBodiesUnharmed(t *testing.T) {
	r, _ := lone(t, content.GlyphSaltShellBeast, nil)
	e := r.enemies[0]
	r.Step(Input{Dodge: true})
	for r.vitals.dodgeAge+1 < r.vitals.invulnerable {
		box := e.box()
		h := r.body.Bounds()
		r.body.Translate(box.X-h.X, 0)
		r.Step(Input{})
		for _, ev := range r.Events() {
			if ev.Kind == EventHurt || ev.Kind == EventDodged || ev.Kind == EventPerfectDodge {
				t.Fatalf("the dash through its body reported %v, want nothing", kinds(r.Events()))
			}
		}
	}
	if h := r.Hero(); h.Health != h.MaxHealth {
		t.Fatalf("health %d after the dash, want %d", h.Health, h.MaxHealth)
	}
}
