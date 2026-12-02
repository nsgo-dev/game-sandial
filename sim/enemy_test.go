package sim

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
)

// lone is a test room of one enemy, the hero standing well clear of it with room to run left, and with packs of one.
func lone(t *testing.T, g byte, edit func(*content.Enemy)) (*Run, *content.Enemy) {
	t.Helper()
	// A pulse reaches only what stands close, and a mirror shade lives in water the hero wades in.
	line, floor := "#..........P......"+string(g)+"............E#\n", "#################################\n"
	switch g {
	case content.GlyphSaltPillar:
		line = "#..........P.." + string(g) + "................E#\n"
	case content.GlyphMirrorShade:
		floor = "#~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~##\n"
	}
	tiles := line + floor
	tiles = "#...............................#\n#...............................#\n#...............................#\n#...............................#\n#...............................#\n" + tiles
	id, _ := content.EnemyFor(g)
	var row *content.Enemy
	r := tableRun(t, tiles, func(c *content.Content) {
		row = c.Enemy(id)
		row.Pack = 1
		if edit != nil {
			edit(row)
		}
	})
	for _, e := range r.enemies {
		// A time-stalled figure is woken, as a hit would wake it.
		e.provoked = e.row.Behavior == content.BehaviorStalled
	}
	return r, row
}

// noContact leaves the enemy's body harmless to touch, for tests of its attack alone.
func noContact(e *content.Enemy) { e.ContactDamage = 0 }

// enemyGlyphs are the enemies rooms place, by glyph.
var enemyGlyphs = content.EnemyGlyphs()

func TestEveryAttackShowsTheSignalForItsWindupAndReportsItsMove(t *testing.T) {
	for _, g := range enemyGlyphs {
		id, _ := content.EnemyFor(g)
		t.Run(id, func(t *testing.T) {
			r, row := lone(t, g, noContact)
			move := id + "/" + content.MainMove(row.Behavior)
			signalled, hurt := 0, ""
			for range 20 * StepRate {
				r.Step(Input{})
				for _, s := range r.Signals() {
					if s.Source != move || s.Windup != steps(row.Windup) || s.Zone.Empty() {
						t.Fatalf("signal %+v, want %s winding up %d steps over a zone", s, move, steps(row.Windup))
					}
					if signalled == 0 {
						// An enemy in reach from the start winds up while the test room settles.
						signalled = s.Age
					}
					signalled++
				}
				for _, e := range r.Events() {
					if e.Kind == EventHurt {
						hurt = e.Source
					}
				}
				if hurt != "" {
					break
				}
			}
			if hurt != move {
				t.Fatalf("the first hit came from %q, want %q", hurt, move)
			}
			if signalled != steps(row.Windup) {
				t.Fatalf("signalled for %d steps before the hit, want the windup's %d", signalled, steps(row.Windup))
			}
			if h := r.Hero(); h.MaxHealth-h.Health != row.Damage {
				t.Fatalf("the hit took %d health, want the table's %d", h.MaxHealth-h.Health, row.Damage)
			}
		})
	}
}

// avoid plays until the first attack of the room's lone enemy has ended, steering the hero with dodge on each step once its signal shows, and returns what the attack did to the hero.
func avoid(t *testing.T, g byte, dodge func(r *Run) Input) []EventKind {
	t.Helper()
	r, _ := lone(t, g, noContact)
	var got []EventKind
	seen := false
	for range 20 * StepRate {
		in := Input{}
		if seen = seen || len(r.Signals()) > 0; seen {
			in = dodge(r)
		}
		r.Step(in)
		for _, e := range r.Events() {
			if e.Kind == EventHurt || e.Kind == EventDodged || e.Kind == EventPerfectDodge {
				got = append(got, e.Kind)
			}
		}
		if es := r.Enemies(); seen && len(es) == 1 && es[0].Phase == EnemyRecover {
			return got
		}
	}
	t.Fatal("the attack never ended")
	return nil
}

func TestRunningOutOfTheHatchedZoneAvoidsEveryAttack(t *testing.T) {
	for _, g := range enemyGlyphs {
		id, _ := content.EnemyFor(g)
		t.Run(id, func(t *testing.T) {
			if got := avoid(t, g, func(*Run) Input { return Input{MoveX: -1} }); len(got) != 0 {
				t.Fatalf("running from the zone, the attack did %v", got)
			}
		})
	}
}

func TestDodgingAsTheAttackArrivesAvoidsEveryAttack(t *testing.T) {
	for _, g := range enemyGlyphs {
		id, _ := content.EnemyFor(g)
		t.Run(id, func(t *testing.T) {
			got := avoid(t, g, func(r *Run) Input {
				// Dodge as the windup ends for a strike, or as a lunge closes in on the hero.
				for _, s := range r.Signals() {
					if s.Age >= s.Windup-2 && strikesAtOnce[r.Enemies()[0].Behavior] {
						return Input{Dodge: true}
					}
				}
				near := grow(r.Hero().Box, 40)
				for _, e := range r.Enemies() {
					if e.Phase == EnemyAttack && overlaps(near, e.Box) {
						return Input{Dodge: true}
					}
				}
				return Input{}
			})
			if slices.Contains(got, EventHurt) || len(got) == 0 {
				t.Fatalf("dodging the attack did %v, want it dodged", got)
			}
		})
	}
}

// strikesAtOnce are the behaviors that strike their zone as the windup ends, rather than flying into the hero.
var strikesAtOnce = map[string]bool{
	content.BehaviorGuard: true, content.BehaviorShoot: true, content.BehaviorPulse: true,
	content.BehaviorMirror: true, content.BehaviorShell: true, content.BehaviorStalled: true,
}

func grow(b physics.Box, by float32) physics.Box {
	return physics.Box{X: b.X - by, Y: b.Y - by, W: b.W + 2*by, H: b.H + 2*by}
}

// swingAt attacks once and returns the events of the hit's steps.
func swingAt(r *Run) []Event {
	var out []Event
	for i := range 20 {
		r.Step(Input{Attack: i == 0})
		out = append(out, r.Events()...)
	}
	return out
}

func eventOf(events []Event, k EventKind) (Event, bool) {
	for _, e := range events {
		if e.Kind == k {
			return e, true
		}
	}
	return Event{}, false
}

func TestTheCrabsShieldBlocksHitsFromItsFrontOnly(t *testing.T) {
	front := testRun(t, "#..........#\n#P.c......E#\n############\n")
	if _, ok := eventOf(swingAt(front), EventBlocked); !ok {
		t.Fatal("a hit on the crab's shield was not blocked")
	}
	if e := front.Enemies()[0]; e.Health != e.MaxHealth {
		t.Fatalf("the shield let through %d damage", e.MaxHealth-e.Health)
	}
	// It faces left when placed; a hero to its right is behind it until it turns.
	behind := testRun(t, "#..........#\n#.c.P.....E#\n############\n")
	behind.facing = -1
	events := swingAt(behind)
	if _, ok := eventOf(events, EventHit); !ok {
		t.Fatalf("a hit on the crab's back did not land: %v", kinds(events))
	}
}

func TestAHitFromAboveTheCrabGetsPastItsShield(t *testing.T) {
	row := content.Default().Enemy("rust_crab_guard")
	e := newEnemy(row, 300, 600, 0)
	b := e.box()
	inFront := b.X - 40
	if !e.blocks(inFront, b.Y+10) {
		t.Fatal("a hit from in front was not blocked")
	}
	if e.blocks(inFront, b.Y-10) {
		t.Fatal("a hit from above the shield was blocked")
	}
}

func TestTheCrabTurnsItsShieldToAHeroBehindItAfterItsDelay(t *testing.T) {
	r := testRun(t, "#..........#\n#.c.P.....E#\n############\n")
	row := content.Default().Enemy("rust_crab_guard")
	for range steps(row.TurnDelay) {
		r.Step(Input{})
	}
	if f := r.Enemies()[0].Facing; f != 1 {
		t.Fatalf("after its turn delay the crab faces %d, want the hero's side", f)
	}
}

func TestTheSandRayIsOutOfReachUntilItBursts(t *testing.T) {
	r, _ := lone(t, content.GlyphSandRay, nil)
	sawWindup := false
	stepUntil(t, r, Input{}, 20*StepRate, func() bool {
		e := r.Enemies()[0]
		if e.Phase == EnemyWindup {
			sawWindup = true
			if !e.Hidden || len(r.Signals()) != 1 {
				t.Fatalf("winding up, the ray is %+v with signals %v; want it hidden under its bulge", e, r.Signals())
			}
		}
		if e.Phase == EnemyIdle && (!e.Hidden || r.enemies[0].hittable()) {
			t.Fatalf("between attacks the ray is %+v, want it hidden out of reach", e)
		}
		return e.Phase == EnemyRecover
	})
	if e := r.Enemies()[0]; !sawWindup || e.Hidden || !r.enemies[0].hittable() {
		t.Fatalf("after bursting the ray is %+v, want it out on the ground", e)
	}
}

func TestAGlyphPlacesAPackOfFleasThatLeapInTurn(t *testing.T) {
	row := content.Default().Enemy("sand_flea")
	r := testRun(t, "#......................#\n#P...........f........E#\n########################\n")
	if n := len(r.Enemies()); n != row.Pack {
		t.Fatalf("the glyph placed %d fleas, want the table's pack of %d", n, row.Pack)
	}
	var starts []int
	for i := range 6 * StepRate {
		r.Step(Input{})
		for _, e := range r.Enemies() {
			if e.Phase == EnemyWindup && e.Age == 0 {
				starts = append(starts, i)
			}
		}
	}
	if len(starts) < row.Pack || len(slices.Compact(slices.Clone(starts[:row.Pack]))) != row.Pack {
		t.Fatalf("the pack started leaps on steps %v, want each flea on its own step", starts)
	}
}

func TestBeatingAnEnemyDropsItsParts(t *testing.T) {
	r := tableRun(t, "#..........#\n#P.f......E#\n############\n", func(c *content.Content) {
		row := c.Enemy("sand_flea")
		row.Health, row.Pack = 1, 1
	})
	e, ok := eventOf(swingAt(r), EventDefeat)
	parts := content.Default().Enemy("sand_flea").Parts
	if !ok || e.Target != "sand_flea" || e.Parts != parts || r.Parts() != parts {
		t.Fatalf("beating the flea reported %+v, %v and %d parts; want its %d parts", e, ok, r.Parts(), parts)
	}
	if n := len(r.Enemies()); n != 0 {
		t.Fatalf("%d enemies stand after the last was beaten", n)
	}
}

func TestADeathNamesTheEnemyAndMoveThatKilled(t *testing.T) {
	r := tableRun(t, "#..........#\n#P.c......E#\n############\n", func(c *content.Content) { c.Player.Health = 1 })
	stepUntil(t, r, Input{}, 20*StepRate, func() bool { return r.State() == Dead })
	if got := r.KilledBy(); got != "rust_crab_guard/snap" {
		t.Fatalf("KilledBy() = %q, want rust_crab_guard/snap", got)
	}
}

func TestEnemiesReplayExactly(t *testing.T) {
	play := func() (Hero, []Enemy) {
		r := testRun(t, "#..............................#\n#P....f...c.....b......r......E#\n################################\n")
		for i := range 12 * StepRate {
			r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Skill: i%200 == 3, Dodge: i%61 == 0, Jump: i%45 < 10})
		}
		return r.Hero(), slices.Clone(r.Enemies())
	}
	a, ea := play()
	b, eb := play()
	if a != b || !slices.Equal(ea, eb) {
		t.Fatalf("two runs of the same inputs ended apart: %+v %+v and %+v %+v", a, ea, b, eb)
	}
}
