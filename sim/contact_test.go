package sim

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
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

// touchOf places the hero inside the first enemy's body and runs the contact check, returning the hurt it reported.
func touchOf(r *Run) (Event, bool) {
	e := r.enemies[0].box()
	h := r.body.Bounds()
	r.body.Translate(e.X-h.X, e.Bottom()-h.Bottom())
	r.events = r.events[:0]
	r.touchHero()
	return eventOf(r.events, EventHurt)
}

func TestTouchingAnEnemyHurtsForLessThanItsMove(t *testing.T) {
	for _, g := range enemyGlyphs {
		id, _ := content.EnemyFor(g)
		t.Run(id, func(t *testing.T) {
			r, row := lone(t, g, nil)
			e := r.enemies[0]
			// Show what hides, wake what stands still and bring the mirror shade within reach, for its body to touch.
			e.disguised, e.provoked, e.reflected, e.phase = false, true, false, EnemyRecover
			if row.ContactDamage <= 0 || row.ContactDamage >= row.Damage {
				t.Fatalf("contact damage %d, want above 0 and below the move's %d", row.ContactDamage, row.Damage)
			}
			hurt, ok := touchOf(r)
			if !ok || hurt.Damage != row.ContactDamage || hurt.Source != id+"/contact" {
				t.Fatalf("touching %s reported %+v, %v, want %d from %s/contact", id, hurt, ok, row.ContactDamage, id)
			}
		})
	}
}

func TestHiddenAndHarmlessBodiesDealNoContact(t *testing.T) {
	for _, tc := range []struct {
		name  string
		glyph byte
		set   func(e *enemy)
	}{
		{"a buried sand ray", content.GlyphSandRay, func(e *enemy) { e.phase = EnemyIdle }},
		{"a mirror shade out of water", content.GlyphMirrorShade, func(e *enemy) { e.reflected = true }},
		{"a time-stalled figure before it wakes", content.GlyphStalled, func(e *enemy) { e.provoked, e.phase = false, EnemyIdle }},
		{"an ambusher posing as wreckage", content.GlyphAmbusher, func(e *enemy) { e.disguised = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, _ := lone(t, tc.glyph, nil)
			tc.set(r.enemies[0])
			if hurt, ok := touchOf(r); ok {
				t.Fatalf("touching it reported %+v, want no hurt", hurt)
			}
		})
	}
}

func TestTouchingABossHurtsOnlyWhereItsPartsAreWithinReach(t *testing.T) {
	r := bossRun(t, nil)
	b := r.boss
	if b.core.aloft {
		if hurt, ok := touchOf(r); ok {
			t.Fatalf("touching the bell aloft reported %+v, want no hurt", hurt)
		}
	}
	b.sink()
	hurt, ok := touchOf(r)
	if want := b.row.ContactDamage; !ok || hurt.Damage != want || hurt.Source != b.row.ID+"/contact" {
		t.Fatalf("touching the sunk bell reported %+v, %v, want %d from %s/contact", hurt, ok, want, b.row.ID)
	}
	for _, tc := range []struct {
		name string
		zone int
		// set puts the part where the test touches it and returns it, and hurts whether touching it there hurts.
		set   func(b *boss) physics.Box
		hurts bool
		dmg   func(row *content.Boss) int
	}{
		{"the surveyor's foot at rest", 1, func(b *boss) physics.Box { return b.foot }, true, func(row *content.Boss) int { return row.FootContactDamage }},
		{"the surveyor's foot raised for a stomp", 1, func(b *boss) physics.Box {
			b.move, b.phase = content.MoveStomp, EnemyWindup
			return b.foot
		}, false, nil},
		{"a floodgate arm slammed down", 2, func(b *boss) physics.Box {
			b.arms[0].Y = b.floor - b.arms[0].H
			return b.arms[0]
		}, true, func(row *content.Boss) int { return row.ArmContactDamage }},
		{"a floodgate arm hung at the frame", 2, func(b *boss) physics.Box { return b.arms[0] }, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := zoneBossRun(t, tc.zone, nil)
			at := tc.set(r.boss)
			h := r.body.Bounds()
			r.body.Translate(at.X-h.X, at.Bottom()-h.Bottom())
			r.events = r.events[:0]
			r.touchHero()
			hurt, ok := eventOf(r.events, EventHurt)
			if !tc.hurts {
				if ok {
					t.Fatalf("touching it reported %+v, want no hurt", hurt)
				}
				return
			}
			if want := tc.dmg(r.boss.row); !ok || hurt.Damage != want || hurt.Source != r.boss.row.ID+"/contact" {
				t.Fatalf("touching it reported %+v, %v, want %d from %s/contact", hurt, ok, want, r.boss.row.ID)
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

func TestContactCannotHitEveryStep(t *testing.T) {
	r, row := lone(t, content.GlyphSaltShellBeast, nil)
	e := r.enemies[0]
	hits := 0
	for range StepRate {
		box := e.box()
		h := r.body.Bounds()
		r.body.Translate(box.X-h.X, 0)
		r.Step(Input{})
		for _, ev := range r.Events() {
			if ev.Kind == EventHurt && ev.Source == row.ID+"/contact" {
				hits++
			}
		}
	}
	if most := StepRate/steps(r.content.Player.HurtInvulnerable) + 1; hits == 0 || hits > most {
		t.Fatalf("standing in its body for a second took %d contact hits, want 1 to %d", hits, most)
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
