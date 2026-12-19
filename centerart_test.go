package main

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

func TestTheGatekeeperPlaysTheMoveItCopies(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "gatekeeper", Box: physics.Box{X: 100, Y: 100, W: 90, H: 150}, Facing: 1, SinceHit: -1, Move: sim.CopySlash}
	a := z.newEnemyAnim(e)
	show := func(e sim.Enemy) (string, int) {
		a.step(e)
		c, i := a.pose()
		return c.Name, i
	}
	for _, m := range copyMoves {
		e.Move, e.Phase, e.Age = m, sim.EnemyWindup, 0
		if c, _ := show(e); c != m+"-windup" {
			t.Fatalf("winding up a %s it plays %s", m, c)
		}
		// The plunge leaps and the dash charges; the other moves strike their zone at once and recover.
		e.Phase = sim.EnemyRecover
		if m == sim.CopyPlunge || m == sim.CopyDash {
			e.Phase = sim.EnemyAttack
		}
		if c, i := show(e); c != m+"-attack" || i != 0 {
			t.Fatalf("striking with a %s it shows %s %d, want its attack from the start", m, c, i+1)
		}
		e.Phase = sim.EnemyIdle
		e.Box.X += 5
		if c, _ := show(e); c != clipMove {
			t.Fatalf("walking after a %s it plays %s", m, c)
		}
	}
}

func TestTheGatekeepersPlungeHoldsItsDropUntilItLands(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "gatekeeper", Box: physics.Box{X: 100, Y: 100, W: 90, H: 150}, Facing: 1, SinceHit: -1, Move: sim.CopyPlunge, Phase: sim.EnemyWindup}
	a := z.newEnemyAnim(e)
	e.Phase = sim.EnemyAttack
	for range sim.StepRate {
		e.Box.Y -= 5
		a.step(e)
		if c, i := a.pose(); c.Name != "plunge-attack" || i != 0 {
			t.Fatalf("in the air it shows %s %d, want plunge-attack 1", c.Name, i+1)
		}
	}
	e.Phase = sim.EnemyRecover
	a.step(e)
	if c, i := a.pose(); c.Name != "plunge-attack" || i != 1 {
		t.Fatalf("landed it shows %s %d, want plunge-attack 2", c.Name, i+1)
	}
}

func TestTheGatekeepersDiscFliesAcrossItsThrow(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "gatekeeper", Box: physics.Box{X: 100, Y: 100, W: 90, H: 150}, Facing: 1, SinceHit: -1, Move: sim.CopyThrow, Phase: sim.EnemyWindup}
	a := z.newEnemyAnim(e)
	z.aimDisc(&a, e, []sim.Signal{{Attacker: e.Box, Zone: physics.Box{X: 190, Y: 160, W: 700, H: 90}}})
	if want := float32(890 - 145 - discHand); a.reach != want {
		t.Fatalf("the disc flies %v ahead, want %v", a.reach, want)
	}
}

func TestTheStalledFigureStandsStillWakesAndBlinks(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "time_lagger", Box: physics.Box{X: 100, Y: 100, W: 60, H: 120}, Facing: 1, SinceHit: -1, Still: true}
	a := z.newEnemyAnim(e)
	for range sim.StepRate {
		a.step(e)
		if c, i := a.pose(); c.Name != clipStill || i != 0 {
			t.Fatalf("still it shows %s %d, want still 1", c.Name, i+1)
		}
	}
	e.Still = false
	for range sim.StepRate {
		a.step(e)
	}
	if c, i := a.pose(); c.Name != clipStill || i != 1 {
		t.Fatalf("woken it shows %s %d, want still 2, its eyes lit", c.Name, i+1)
	}
	// Blinked behind the hero, it is the same figure gathering again, and its shards stay where it stood.
	z.enemies = []enemyAnim{a}
	moved := e
	moved.Box.X += 600
	if got := follow(z.enemies, []sim.Enemy{moved}, e.ID); got[0] != 0 {
		t.Fatalf("blinked it stands at %v, want followed", got)
	}
	if got := follow(z.enemies, []sim.Enemy{moved}, ""); got[0] != -1 {
		t.Fatalf("gone as far without a blink it stands at %v, want fallen", got)
	}
	a.blink = 0
	if c, i := a.pose(); c.Name != clipMove || i != 2 {
		t.Fatalf("just blinked it shows %s %d, want move 3", c.Name, i+1)
	}
	moved.Still = true
	for range sim.StepRate {
		a.step(moved)
	}
	if c, i := a.pose(); c.Name != clipStill || i != 0 {
		t.Fatalf("its strike done it shows %s %d, want still 1 again", c.Name, i+1)
	}
}

func TestEnhancedEnemiesWearTheirPartsOverTheirOwnFrames(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	flea := sim.Enemy{ID: "sand_flea" + content.EnhancedSuffix, Box: physics.Box{X: 100, Y: 100, W: 44, H: 34}, Facing: 1, SinceHit: -1, Enhanced: true}
	a := z.newEnemyAnim(flea)
	if a.frames == nil || a.frames.ID != "sand_flea" {
		t.Fatalf("the enhanced flea plays %v, want the flea's frames", a.frames)
	}
	if s := partsSize(a.frames, flea.Box); s != "small" {
		t.Errorf("the flea wears the %s parts, want small", s)
	}
	if s := partsSize(nil, physics.Box{W: 200}); s != "large" {
		t.Errorf("an enemy 200 points wide wears the %s parts, want large", s)
	}
	z.enemies = []enemyAnim{a}
	z.burstHalo(&z.enemies[0])
	if len(z.halos) != 1 {
		t.Fatalf("its death bursts %d halos, want 1", len(z.halos))
	}
	for range haloBurst {
		z.stepCenter()
	}
	if len(z.halos) != 0 {
		t.Errorf("its halo still bursts after %d steps", haloBurst)
	}
}

func TestColumnsStandAsFlutedPillars(t *testing.T) {
	// A column one tile wide carries a wide roof over a wide floor.
	rows := []string{
		"#####",
		"..#..",
		"..#..",
		"..#..",
		"#####",
	}
	solid := func(c, r int) bool {
		return r >= 0 && r < len(rows) && c >= 0 && c < len(rows[r]) && rows[r][c] == '#'
	}
	if got := pillarAt(solid, 2, 1); got != "pillar-top" {
		t.Errorf("under the roof stands %s, want pillar-top", got)
	}
	if got := pillarAt(solid, 2, 3); got != "pillar-foot" {
		t.Errorf("on the floor stands %s, want pillar-foot", got)
	}
	if got := pillarAt(solid, 2, 2); got != "pillar" && got != "pillar-2" && got != "pillar-3" {
		t.Errorf("between stands %s, want a shaft", got)
	}
}

func TestTheGreatSundialTakesThePoseOfItsHourAndMove(t *testing.T) {
	for _, tc := range []struct {
		name     string
		b        sim.Boss
		sweeping bool
		want     sundialPose
	}{
		{"dawn", sim.Boss{Hour: sim.HourDawn}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon", lean: -sundialLean}},
		{"noon", sim.Boss{Hour: sim.HourNoon}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon"}},
		{"dusk", sim.Boss{Hour: sim.HourDusk}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon", lean: sundialLean}},
		{"sweep windup", sim.Boss{Hour: sim.HourDawn, Move: content.MoveGnomon, Phase: sim.EnemyWindup}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon-windup", lean: -sundialLean}},
		{"sweeping", sim.Boss{Hour: sim.HourDusk, Move: content.MoveGnomon, Phase: sim.EnemyAttack}, true, sundialPose{dial: "dial", marks: "mark", lean: sundialLean}},
		{"between sweeps", sim.Boss{Hour: sim.HourDusk, Move: content.MoveGnomon, Phase: sim.EnemyAttack}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon-windup", lean: sundialLean}},
		{"light windup", sim.Boss{Hour: sim.HourNoon, Move: content.MoveLight, Phase: sim.EnemyWindup}, false, sundialPose{dial: "dial-light", marks: "mark", gnomon: "gnomon"}},
		{"marks windup", sim.Boss{Hour: sim.HourNoon, Move: content.MoveMarks, Phase: sim.EnemyWindup}, false, sundialPose{dial: "dial", marks: "mark-windup", gnomon: "gnomon"}},
		{"stop windup", sim.Boss{Hour: sim.HourDusk, Move: content.MoveStop, Phase: sim.EnemyWindup}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon", lean: sundialLean, hands: true}},
		{"beaten", sim.Boss{Hour: sim.HourDusk, Beaten: true}, false, sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon-broken", lean: sundialLean}},
	} {
		if got := sundialPoseOf(tc.b, tc.sweeping); got != tc.want {
			t.Errorf("%s: the sundial takes %+v, want %+v", tc.name, got, tc.want)
		}
	}
}
