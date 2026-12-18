package main

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// fleaRun starts a run of one flat room with the hero holding weapon and a swarm of sand fleas just ahead of her.
func fleaRun(t *testing.T, weapon string) *sim.Run {
	t.Helper()
	c := *content.Default()
	c.Player.StartWeapon = weapon
	c.Room = &content.Room{Version: 1, Name: "Flat", TileSize: 60, Tiles: "" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#.Pf.........................E.#\n" +
		"################################\n"}
	run, err := sim.New(&c)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

// firstHit attacks until a hit lands and returns the feedback, the hits landed, the hold it asked for and the shake it started.
func firstHit(t *testing.T, weapon string) (*feedback, int, int, float32) {
	t.Helper()
	run := fleaRun(t, weapon)
	f := newFeedback(&content.Default().Feedback)
	for i := range 240 {
		run.Step(sim.Input{Attack: i%2 == 0})
		f.age()
		hold := f.observe(run, 1)
		hits := 0
		for _, e := range run.Events() {
			if e.Kind == sim.EventHit {
				hits++
			}
		}
		if hits > 0 {
			return f, hits, hold, f.shake
		}
	}
	t.Fatalf("the %s never hit the fleas", weapon)
	return nil, 0, 0, 0
}

func TestAHitShowsItsDamageAndShakesByItsWeight(t *testing.T) {
	f, hits, lightHold, light := firstHit(t, "dagger")
	shown := 0
	for _, n := range f.numbers {
		if n.age == 0 && n.text != "" {
			shown++
		}
	}
	if shown != hits {
		t.Errorf("%d hits show %d damage numbers, want one each", hits, shown)
	}
	_, _, heavyHold, heavy := firstHit(t, "hammer")
	if light <= 0 || heavy <= light {
		t.Errorf("a dagger hit shakes %v and a hammer hit %v, want the heavier hit to shake more", light, heavy)
	}
	if lightHold != 0 || heavyHold <= 0 {
		t.Errorf("a dagger hit holds the world %d steps more and a hammer hit %d, want only the heavy hit held", lightHold, heavyHold)
	}
}

func TestShakeOffKeepsTheScreenStill(t *testing.T) {
	run := fleaRun(t, "hammer")
	f := newFeedback(&content.Default().Feedback)
	for i := range 240 {
		run.Step(sim.Input{Attack: i%2 == 0})
		f.age()
		f.observe(run, 0)
		if x, y := f.shakeOffset(); x != 0 || y != 0 {
			t.Fatalf("with shake off the screen moves by %v,%v", x, y)
		}
	}
}

func TestABeatenEnemyBurstsAndAHurtHeroFlashesTheEdge(t *testing.T) {
	run := fleaRun(t, "hammer")
	f := newFeedback(&content.Default().Feedback)
	burst, hurt := false, false
	for i := 0; i < 1200 && !(burst && hurt); i++ {
		// Stand still to be hurt first, then fight.
		in := sim.Input{}
		if hurt {
			in.Attack = i%2 == 0
		}
		run.Step(in)
		f.age()
		f.observe(run, 1)
		for _, e := range run.Events() {
			switch e.Kind {
			case sim.EventDefeat:
				for _, s := range f.sparks {
					burst = burst || s.age == 0
				}
				if !burst {
					t.Fatal("the beaten flea did not burst")
				}
			case sim.EventHurt:
				hurt = true
				if f.hurt != 0 || f.shake == 0 {
					t.Fatalf("a hit on the hero flashed the edge %d steps ago and shakes %v, want a fresh flash and a shake", f.hurt, f.shake)
				}
			}
		}
	}
	if !burst || !hurt {
		t.Fatalf("the flea was beaten %v and the hero hurt %v, want both", burst, hurt)
	}
	// Everything showing draws.
	f.addNumber(100, 100, 42, true)
	f.addFlash(100, 100, false)
	f.drawWorld(&core.Drawing{})
	f.drawEdge(&core.Drawing{}, 1920, 1080)
}
