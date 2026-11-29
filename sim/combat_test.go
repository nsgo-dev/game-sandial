package sim

import (
	"slices"
	"testing"
	"time"

	"github.com/oneo-me/game-test-02/content"
)

// tableRun is testRun with the content edited by edit first.
func tableRun(t *testing.T, tiles string, edit func(*content.Content)) *Run {
	t.Helper()
	c := *content.Default()
	c.Weapons = slices.Clone(c.Weapons)
	c.Dummies = slices.Clone(c.Dummies)
	c.Enemies = slices.Clone(c.Enemies)
	c.Room = &content.Room{Version: 1, Name: "Test", TileSize: 60, Tiles: tiles}
	if err := c.Room.Validate(); err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		edit(&c)
	}
	r, err := New(&c)
	if err != nil {
		t.Fatal(err)
	}
	for range 5 {
		r.Step(Input{})
	}
	return r
}

// knife is the salvage knife of the embedded weapons table.
func knife() *content.Weapon { return content.Default().Weapon("dagger") }

// The test rooms: a dummy just in reach of the hero, and an empty floor.
const (
	dummyInReach = "#..........#\n#P.D......E#\n############\n"
	emptyFloor   = "#..............#\n#P............E#\n################\n"
)

// hitStarts mashes attack, pressing on every other step, and returns the step and number of each hit of the combo that starts.
func hitStarts(r *Run, n int) (at, hits []int) {
	for i := range n {
		r.Step(Input{Attack: i%2 == 0})
		if h := r.Hero(); h.Phase != PhaseNone && h.SwingAge == 0 {
			at, hits = append(at, i), append(hits, h.Hit)
		}
	}
	return at, hits
}

func TestMashingAttackPlaysTheThreeHitComboAtTheTablesPace(t *testing.T) {
	w := knife()
	interval, endLag := steps(w.AttackInterval), steps(w.ComboEndLag)
	if w.Hits() != 3 {
		t.Fatalf("the salvage knife has %d hits, want a three-hit combo", w.Hits())
	}
	at, hits := hitStarts(testRun(t, emptyFloor), 3*interval+endLag+2)
	wantAt := []int{0, interval, 2 * interval, 3*interval + endLag}
	if !slices.Equal(at, wantAt) || !slices.Equal(hits, []int{1, 2, 3, 1}) {
		t.Fatalf("mashing attack started hits %v at steps %v, want 1, 2, 3, 1 at %v", hits, at, wantAt)
	}

	tuned := tableRun(t, emptyFloor, func(c *content.Content) {
		c.Weapons[0].AttackInterval, c.Weapons[0].ComboEndLag = 500*time.Millisecond, 0
	})
	if at, _ := hitStarts(tuned, 100); !slices.Equal(at[:4], []int{0, 30, 60, 90}) {
		t.Fatalf("with a 500 ms attackInterval hits started at %v, want every 30 steps", at)
	}
}

func TestTheComboContinuesWithinItsWindowAndStartsOverAfter(t *testing.T) {
	w := knife()
	window := steps(w.ComboWindow)
	for _, tc := range []struct {
		wait int
		hit  int
	}{{0, 2}, {window - 1, 2}, {window + 1, 1}} {
		r := testRun(t, emptyFloor)
		r.Step(Input{Attack: true})
		stepUntil(t, r, Input{}, 60, func() bool { return r.Hero().Phase == PhaseNone })
		for range tc.wait {
			r.Step(Input{})
		}
		r.Step(Input{Attack: true})
		if h := r.Hero(); h.Hit != tc.hit || h.Phase != PhaseWindup {
			t.Errorf("pressing attack %d steps after a hit (combo window %d steps) started hit %d in %v, want hit %d", tc.wait, window, h.Hit, h.Phase, tc.hit)
		}
	}
}

func TestAHitStrikesOnlyDuringItsActiveStepsAndLandsOnce(t *testing.T) {
	w := knife()
	r := testRun(t, dummyInReach)
	var hitAt []int
	for i := range steps(w.AttackInterval) + 30 {
		r.Step(Input{Attack: i == 0})
		for _, e := range r.Events() {
			if e.Kind == EventHit {
				if e.Damage != w.Damage[0] || e.Source != "dagger" || e.Target != content.DummyTraining {
					t.Fatalf("the first hit reported %+v", e)
				}
				hitAt = append(hitAt, i)
			}
		}
		if h := r.Hero(); (h.Phase == PhaseActive) != !h.Strike.Empty() {
			t.Fatalf("step %d: phase %v with strike box %+v", i, h.Phase, h.Strike)
		}
	}
	if want := []int{steps(w.Windup)}; !slices.Equal(hitAt, want) {
		t.Fatalf("one hit landed on steps %v, want once on step %v when the windup ends", hitAt, want)
	}
	d := r.Dummies()[0]
	if d.Health != d.MaxHealth-w.Damage[0] {
		t.Fatalf("the dummy has %d of %d health after a %d hit", d.Health, d.MaxHealth, w.Damage[0])
	}
}

func TestAHitKnocksTheDummyBackAndHoldsTheRunForItsHitStop(t *testing.T) {
	w := knife()
	r := testRun(t, dummyInReach)
	x := r.Dummies()[0].Box.X
	stepUntil(t, r, Input{Attack: true}, 30, func() bool { return slices.Contains(kinds(r.Events()), EventHit) })
	stop := steps(w.HitStop[0])
	if r.HitStop() != stop {
		t.Fatalf("hit stop after the first hit is %d steps, want %d", r.HitStop(), stop)
	}
	hero := r.Hero()
	for range stop {
		r.Step(Input{MoveX: 1})
		if r.Hero() != hero || r.Dummies()[0].Box.X != x {
			t.Fatal("the run moved during hit stop")
		}
	}
	for range 20 {
		r.Step(Input{})
	}
	if moved := r.Dummies()[0].Box.X - x; moved <= 0 {
		t.Fatalf("the dummy moved %v points after a hit from its left, want pushed right", moved)
	}
}

func TestPressesDuringHitStopActWhenItEnds(t *testing.T) {
	r := testRun(t, dummyInReach)
	stepUntil(t, r, Input{Attack: true}, 30, func() bool { return r.HitStop() > 0 })
	r.Step(Input{Dodge: true})
	for r.HitStop() > 0 {
		r.Step(Input{})
	}
	if !r.Hero().DodgeReady {
		t.Fatal("dodge started during hit stop")
	}
	r.Step(Input{})
	if !slices.Contains(kinds(r.Events()), EventDodge) {
		t.Fatalf("a dodge tapped during hit stop did not start when it ended: %v", kinds(r.Events()))
	}
}

func TestAttacksTurnTowardTheNearestEnemyInRange(t *testing.T) {
	for _, tc := range []struct {
		name        string
		tiles       string
		start, want int
	}{
		{"a dummy behind", "#..........#\n#.D.P.....E#\n############\n", 1, -1},
		{"the nearer of two", "#............#\n#..D.P..D...E#\n##############\n", 1, -1},
		{"the nearer of two ahead", "#............#\n#D...P.D....E#\n##############\n", -1, 1},
		{"no enemy", "#..........#\n#....P....E#\n############\n", -1, -1},
		{"a dummy behind but out of range", "#..............#\n#D...........PE#\n################\n", 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := testRun(t, tc.tiles)
			r.facing = tc.start
			r.Step(Input{Attack: true})
			if f := r.Hero().Facing; f != tc.want {
				t.Fatalf("attacking turned the hero facing %d to %d, want %d", tc.start, f, tc.want)
			}
		})
	}
}

func TestAutoFacingLandsTheHitOnADummyBehind(t *testing.T) {
	r := testRun(t, "#..........#\n#.D.P.....E#\n############\n")
	r.facing = 1
	stepUntil(t, r, Input{Attack: true}, 30, func() bool { return slices.Contains(kinds(r.Events()), EventHit) })
	if r.Dummies()[0].Health == r.Dummies()[0].MaxHealth {
		t.Fatal("the hit on the dummy behind took no health")
	}
}

func TestTheBoomerangFliesOutAndBackHittingOnBothLegs(t *testing.T) {
	w := knife()
	r := testRun(t, "#..............#\n#....P..D.....E#\n################\n")
	start := r.Hero().Box.X
	r.facing = -1
	r.Step(Input{Skill: true})
	if !slices.Contains(kinds(r.Events()), EventSkill) || r.Hero().Facing != 1 {
		t.Fatalf("pressing skill reported %v facing %d, want the skill thrown toward the dummy on the right", kinds(r.Events()), r.Hero().Facing)
	}
	var hits []Event
	flew, returned, hopped := false, false, false
	for range 3 * StepRate {
		r.Step(Input{})
		for _, e := range r.Events() {
			if e.Kind == EventHit {
				hits = append(hits, e)
			}
		}
		h := r.Hero()
		if !h.Grounded {
			hopped = true
		}
		if bs := r.Blades(); len(bs) > 0 {
			flew = true
			returned = returned || bs[0].Returning
		} else if flew {
			break
		}
	}
	if !flew || !returned {
		t.Fatalf("the blade flew %v and returned %v", flew, returned)
	}
	if len(r.Blades()) > 0 {
		t.Fatal("the blade never came back")
	}
	if !hopped || r.Hero().Box.X >= start {
		t.Fatalf("the hero hopped %v and ended at %v from %v, want a hop back to the left", hopped, r.Hero().Box.X, start)
	}
	if len(hits) != 2 || hits[0].Damage != w.SkillDamage || hits[0].Source != "dagger/skill" {
		t.Fatalf("the blade landed %+v, want one %d hit out and one back", hits, w.SkillDamage)
	}
}

func TestTheSkillWaitsOutItsCooldown(t *testing.T) {
	cd := steps(knife().SkillCooldown)
	r := testRun(t, emptyFloor)
	r.Step(Input{Skill: true})
	if !slices.Contains(kinds(r.Events()), EventSkill) || r.Hero().SkillReady {
		t.Fatalf("the first skill reported %v, ready %v", kinds(r.Events()), r.Hero().SkillReady)
	}
	for age := 1; age < cd; age++ {
		r.Step(Input{Skill: age%2 == 0})
		if slices.Contains(kinds(r.Events()), EventSkill) {
			t.Fatalf("the skill started again %d steps into a %d-step cooldown", age, cd)
		}
	}
	r.Step(Input{})
	if h := r.Hero(); !h.SkillReady || h.SkillCharge != 1 {
		t.Fatalf("after %d steps the skill is ready %v with charge %v", cd, h.SkillReady, h.SkillCharge)
	}
	r.Step(Input{Skill: true})
	if !slices.Contains(kinds(r.Events()), EventSkill) {
		t.Fatal("the skill did not start after its cooldown")
	}

	tuned := tableRun(t, emptyFloor, func(c *content.Content) { c.Weapons[0].SkillCooldown = 2 * time.Second })
	if tuned.weapon.cooldown != 2*StepRate {
		t.Fatalf("a 2 s skillCooldown counts %d steps", tuned.weapon.cooldown)
	}
}

func TestADummyBreaksAndStandsUpAgain(t *testing.T) {
	r := tableRun(t, dummyInReach, func(c *content.Content) { c.Dummies[0].Health = 15 })
	broke := false
	for i := range 2 * StepRate {
		r.Step(Input{Attack: i%2 == 0})
		if slices.Contains(kinds(r.Events()), EventBreak) {
			broke = true
			break
		}
	}
	if !broke || !r.Dummies()[0].Broken {
		t.Fatal("two hits did not break a 15-health dummy")
	}
	stand := steps(content.Default().Dummy(content.DummyTraining).Respawn)
	stepUntil(t, r, Input{}, stand+r.HitStop()+1, func() bool { return !r.Dummies()[0].Broken })
	if d := r.Dummies()[0]; d.Health != d.MaxHealth {
		t.Fatalf("the dummy stood up with %d of %d health", d.Health, d.MaxHealth)
	}
}

func TestTheSparringDummySignalsItsSlamThenStrikesItsZone(t *testing.T) {
	row := content.Default().Dummy(content.DummySparring)
	interval, windup := steps(row.AttackInterval), steps(row.Windup)
	r := testRun(t, "#..........#\n#.PS......E#\n############\n")
	// testRun has played 5 steps; n counts the steps played, through the first slam.
	var hurtAt, signalled []int
	for n := 6; n <= interval; n++ {
		r.Step(Input{})
		if len(r.Signals()) == 1 {
			s := r.Signals()[0]
			if s.Zone.Empty() || s.Windup != windup {
				t.Fatalf("the signal is %+v", s)
			}
			signalled = append(signalled, n)
		}
		if slices.Contains(kinds(r.Events()), EventHurt) {
			hurtAt = append(hurtAt, n)
		}
	}
	if len(signalled) != windup || signalled[0] != interval-windup {
		t.Fatalf("signalled on %d steps from %v, want %d steps from %d", len(signalled), signalled, windup, interval-windup)
	}
	if !slices.Equal(hurtAt, []int{interval}) {
		t.Fatalf("the slam hurt the hero on steps %v, want once at %d", hurtAt, interval)
	}
	if h := r.Hero(); h.Health != h.MaxHealth-row.Damage {
		t.Fatalf("the slam left %d health, want %d", h.Health, h.MaxHealth-row.Damage)
	}
}

func TestDodgingTheSlamAtTheLastMomentIsPerfect(t *testing.T) {
	interval := steps(content.Default().Dummy(content.DummySparring).AttackInterval)
	r := testRun(t, "#..........#\n#.PS......E#\n############\n")
	for n := 6; n <= interval; n++ {
		r.Step(Input{Dodge: n == interval-2})
	}
	if !slices.Contains(kinds(r.Events()), EventPerfectDodge) {
		t.Fatalf("dodging two steps before the slam reported %v", kinds(r.Events()))
	}
}

func TestStandingOutsideTheZoneIsSafe(t *testing.T) {
	r := testRun(t, "#..............#\n#P......S.....E#\n################\n")
	for range 2 * steps(content.Default().Dummy(content.DummySparring).AttackInterval) {
		r.Step(Input{})
		if slices.Contains(kinds(r.Events()), EventHurt) {
			t.Fatal("the slam hurt a hero outside its zone")
		}
	}
}

func TestCombatReplaysExactly(t *testing.T) {
	play := func() (Hero, []Dummy) {
		r := testRun(t, "#..............#\n#P..D...S.....E#\n################\n")
		for i := range 8 * StepRate {
			r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Skill: i%200 == 3, Dodge: i%61 == 0})
		}
		return r.Hero(), slices.Clone(r.Dummies())
	}
	a, da := play()
	b, db := play()
	if a != b || !slices.Equal(da, db) {
		t.Fatalf("two runs of the same inputs ended apart: %+v %+v and %+v %+v", a, da, b, db)
	}
}
