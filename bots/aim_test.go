package bots

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/tooling/playtest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// fightOne returns the bot's first input against one sand flea at foe, the hero standing at hero facing facing with the dagger.
func fightOne(t *testing.T, hero, foe physics.Box, facing int, grounded bool) playtest.InputState {
	t.Helper()
	w := content.Default().Weapon("dagger")
	obs := &Observation{
		Hero:    sim.Hero{Box: hero, Facing: facing, Grounded: grounded, DodgeReady: true},
		Weapon:  w,
		Reach:   float32(w.Reach),
		View:    box(-960, -540, viewW, viewH),
		Enemies: []sim.Enemy{{ID: "sand_flea", Box: foe, SinceHit: 1}},
	}
	return newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
}

func TestIloTurnsToFaceItsTargetBeforeAttacking(t *testing.T) {
	hero, foe := box(100, 0, 44, 84), box(170, 50, 44, 34)
	if in := fightOne(t, hero, foe, -1, true); in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] <= 0 {
		t.Fatalf("facing away from a flea in reach the bot pressed %v, want a turn toward it before attacking", in)
	}
	if in := fightOne(t, hero, foe, 1, true); !in.Actions[sim.ActionAttack] {
		t.Fatalf("facing a flea in reach the bot pressed %v, want an attack", in)
	}
}

func TestIloStrikesUpAndDownAtWhatIsAboveAndBelow(t *testing.T) {
	hero := box(100, 0, 44, 84)
	in := fightOne(t, hero, box(100, -60, 44, 34), -1, true)
	if !in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveY] <= 0 {
		t.Fatalf("under a flea the bot pressed %v, want an up strike", in)
	}
	in = fightOne(t, hero, box(100, 120, 44, 34), -1, false)
	if !in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveY] >= 0 {
		t.Fatalf("over a flea in the air the bot pressed %v, want a down strike", in)
	}
}

func TestIloDriftsOverWhatItDownStrikesToChainTheBounce(t *testing.T) {
	// The flea lies below and off to the right of the hero, still within the dagger's down strike.
	in := fightOne(t, box(100, 0, 44, 84), box(130, 120, 44, 34), 1, false)
	if !in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveY] >= 0 || in.Axes[sim.AxisMoveX] <= 0 {
		t.Fatalf("over a flea off to its right the bot pressed %v, want a down strike drifting right", in)
	}
}

func TestIloStepsBackOutOfAnEnemysBody(t *testing.T) {
	// The flea stands inside the hero's front, touching its body.
	in := fightOne(t, box(100, 0, 44, 84), box(130, 50, 44, 34), 1, true)
	if in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] >= 0 {
		t.Fatalf("touching a flea the bot pressed %v, want a step back away from it", in)
	}
}

func TestIloDashesFromAWindupOutByItsZonesNearerEnd(t *testing.T) {
	for _, tc := range []struct {
		name string
		zone physics.Box
		want float64
	}{
		{"a zone running on past the hero, away", box(120, 24, 400, 60), -1},
		{"a zone ending just behind the attacker, through", box(-200, 24, 360, 60), 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bot := newBot(t, "")
			dummy := box(160, -26, 56, 110)
			obs := &Observation{Hero: sim.Hero{Box: box(100, 0, 44, 84), Grounded: true, DodgeReady: true}, Reach: 90, View: box(-960, -540, viewW, viewH), Dummies: []sim.Dummy{{ID: "sparring_dummy", Box: dummy}}}
			rng := newStream()
			for age := range 48 {
				obs.Signals = []sim.Signal{{Attacker: dummy, Zone: tc.zone, Age: age, Windup: 48, Source: "sparring_dummy"}}
				if in := bot.Decide(age, sim.StepDuration, obs, rng); in.Actions[sim.ActionDodge] {
					if got := in.Axes[sim.AxisMoveX]; got != tc.want {
						t.Fatalf("the bot dashed with the stick at %v, want %v", got, tc.want)
					}
					return
				}
			}
			t.Fatal("the bot never dodged")
		})
	}
}

func TestIloWadesIntoTheWaterOfAReflectedShade(t *testing.T) {
	w := content.Default().Weapon("dagger")
	obs := &Observation{
		Hero:    sim.Hero{Box: box(100, 0, 44, 84), Facing: 1, Grounded: true, DodgeReady: true},
		Weapon:  w,
		Reach:   float32(w.Reach),
		View:    box(-960, -540, viewW, viewH),
		Enemies: []sim.Enemy{{ID: "mirror_shade", Behavior: content.BehaviorMirror, Box: box(180, -6, 60, 90), SinceHit: 1, Reflected: true}},
	}
	in := newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	if in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] <= 0 {
		t.Fatalf("by a shade out of reach the bot pressed %v, want it to walk in to the shade's water", in)
	}
}

func TestIloGetsUnderADroneToStrikeUp(t *testing.T) {
	w := content.Default().Weapon("dagger")
	decide := func(drone physics.Box) playtest.InputState {
		obs := &Observation{
			Hero:    sim.Hero{Box: box(100, 0, 44, 84), Facing: 1, Grounded: true, DodgeReady: true},
			Weapon:  w,
			Reach:   float32(w.Reach),
			View:    box(-960, -540, viewW, viewH),
			Enemies: []sim.Enemy{{ID: "survey_drone", Behavior: content.BehaviorShoot, Box: drone, SinceHit: 1}},
		}
		return newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	}
	if in := decide(box(200, -86, 64, 40)); in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveX] <= 0 {
		t.Fatalf("near a drone hovering above the bot pressed %v, want it to walk under it", in)
	}
	if in := decide(box(100, -86, 64, 40)); !in.Actions[sim.ActionAttack] || in.Axes[sim.AxisMoveY] <= 0 {
		t.Fatalf("under a drone the bot pressed %v, want an up strike", in)
	}
}

func TestIloDashesThroughACharge(t *testing.T) {
	if !travels("salt_lizard/charge") {
		t.Fatal("the bot reads a charge as striking where its windup ends, not as flying into the hero")
	}
}

func TestIloHidesFromAScanBehindThePillarItStopsAt(t *testing.T) {
	g := physics.NewGrid(32, 18, 60, 60)
	g.FillRect(0, 16, 32, 2, physics.TileSolid)
	g.FillRect(7, 13, 1, 3, physics.TileSolid)
	scan := sim.Signal{Attacker: box(950, 450, 56, 56), Zone: box(60, 360, 360, 600), Windup: 72, Source: "surveyor/scan"}
	decide := func(x float32) playtest.InputState {
		w := content.Default().Weapon("dagger")
		obs := &Observation{
			Grid:    g,
			Hero:    sim.Hero{Box: box(x, 876, 44, 84), Facing: -1, Grounded: true, DodgeReady: true},
			Weapon:  w,
			Reach:   float32(w.Reach),
			View:    box(0, 0, viewW, viewH),
			Signals: []sim.Signal{scan},
		}
		return newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	}
	if in := decide(200); in.Axes[sim.AxisMoveX] <= 0 {
		t.Errorf("in the scan's way the bot pressed %v, want a run right toward the pillar", in)
	}
	if in := decide(350); in.Axes[sim.AxisMoveX] <= 0 || !in.Actions[sim.ActionJump] {
		t.Errorf("before the pillar in the scan's way the bot pressed %v, want a jump over it to the right", in)
	}
	if in := decide(500); in.Axes[sim.AxisMoveX] < 0 {
		t.Errorf("behind the pillar the bot pressed %v, want it to stay out of the scan's way", in)
	}
}

func TestIloClimbsAboveClosingGatesAndHoldsThere(t *testing.T) {
	room := content.Default().Layouts["floodgate"]
	g := room.Grid()
	gates := []sim.Signal{
		{Attacker: box(60, 660, 20, 300), Zone: box(60, 660, 900, 300), Windup: 90, Source: "floodgate/gates"},
		{Attacker: box(1840, 660, 20, 300), Zone: box(960, 660, 900, 300), Windup: 90, Source: "floodgate/gates"},
	}
	bot := newBot(t, "")
	w := content.Default().Weapon("dagger")
	decide := func(step int, hero physics.Box) playtest.InputState {
		obs := &Observation{
			Grid:    g,
			Hero:    sim.Hero{Box: hero, Facing: 1, Grounded: true, DodgeReady: true},
			Weapon:  w,
			Reach:   float32(w.Reach),
			View:    box(0, 0, viewW, viewH),
			Signals: gates,
		}
		return bot.Decide(step, sim.StepDuration, obs, newStream())
	}
	// On the ground left of the lower ledges it heads for them and jumps.
	moved, jumped := false, false
	for step := range 30 {
		in := decide(step, box(100, 876, 44, 84))
		moved = moved || in.Axes[sim.AxisMoveX] > 0
		jumped = jumped || in.Actions[sim.ActionJump]
	}
	if !moved && !jumped {
		t.Fatal("on the ground under closing gates the bot neither ran for the ledges nor jumped")
	}
	ilo := bot.(*Ilo)
	if p := ilo.plan; len(p) == 0 || float32(p[len(p)-1].to.y+1)*60 > 660 {
		t.Fatalf("the bot plans %v, want a climb ending on a ledge above the gates", p)
	}
	// On an upper ledge it stays put.
	for step := 30; step < 40; step++ {
		if in := decide(step, box(400, 516, 44, 84)); in.Axes[sim.AxisMoveX] != 0 || in.Actions[sim.ActionJump] {
			t.Fatalf("above the gates the bot pressed %v, want it to hold still", in)
		}
	}
}

func TestIloHidesFromACrossBetweenThePillarsItsLasersStopAt(t *testing.T) {
	g := physics.NewGrid(32, 18, 60, 60)
	g.FillRect(0, 16, 32, 2, physics.TileSolid)
	g.FillRect(7, 13, 1, 3, physics.TileSolid)
	g.FillRect(25, 13, 1, 3, physics.TileSolid)
	cross := []sim.Signal{
		{Attacker: box(950, 450, 56, 56), Zone: box(60, 360, 360, 600), Windup: 84, Source: "surveyor/cross"},
		{Attacker: box(950, 450, 56, 56), Zone: box(1560, 360, 300, 600), Windup: 84, Source: "surveyor/cross"},
	}
	decide := func(x float32) playtest.InputState {
		w := content.Default().Weapon("dagger")
		obs := &Observation{
			Grid:    g,
			Hero:    sim.Hero{Box: box(x, 876, 44, 84), Facing: -1, Grounded: true, DodgeReady: true},
			Weapon:  w,
			Reach:   float32(w.Reach),
			View:    box(0, 0, 1920, viewH),
			Signals: cross,
		}
		return newBot(t, "").Decide(0, sim.StepDuration, obs, newStream())
	}
	if in := decide(200); in.Axes[sim.AxisMoveX] <= 0 {
		t.Errorf("in the left laser's way the bot pressed %v, want a run right toward its pillar", in)
	}
	if in := decide(1700); in.Axes[sim.AxisMoveX] >= 0 {
		t.Errorf("in the right laser's way the bot pressed %v, want a run left toward its pillar", in)
	}
	for _, x := range []float32{490, 1450} {
		if in := decide(x); x < 900 && in.Axes[sim.AxisMoveX] < 0 || x > 900 && in.Axes[sim.AxisMoveX] > 0 {
			t.Errorf("between the pillars at %v the bot pressed %v, want it to stay out of both lasers' way", x, in)
		}
	}
}

func TestIloJumpsLowWavesAndDodgesThroughHighOnes(t *testing.T) {
	for _, tc := range []struct {
		name string
		h    float32
		high bool
	}{{"low", 60, false}, {"high", 260, true}} {
		t.Run(tc.name, func(t *testing.T) {
			bot := newBot(t, "")
			w := content.Default().Weapon("dagger")
			hero := box(400, 876, 44, 84)
			jumped, dodged, dash := false, false, 0.0
			for step := range 60 {
				// A wave runs left at the hero from 400 points off.
				x := hero.Right() + 400 - float32(step)*640/sim.StepRate
				if x < hero.X {
					break
				}
				obs := &Observation{
					Hero:    sim.Hero{Box: hero, Facing: 1, Grounded: true, DodgeReady: true},
					Weapon:  w,
					Reach:   float32(w.Reach),
					View:    box(0, 0, viewW, viewH),
					Hazards: []sim.Hazard{{Box: box(x, 960-tc.h, 44, tc.h), VX: -640, Source: "tide_bell/peal"}},
				}
				in := bot.Decide(step, sim.StepDuration, obs, newStream())
				jumped = jumped || in.Actions[sim.ActionJump]
				if in.Actions[sim.ActionDodge] {
					dodged, dash = true, in.Axes[sim.AxisMoveX]
				}
			}
			if tc.high && (!dodged || dash <= 0 || jumped) || !tc.high && !jumped {
				t.Fatalf("against a %v-point wave the bot jumped %v and dodged %v toward %v; want a jump over a low one and a dodge into a high one", tc.h, jumped, dodged, dash)
			}
		})
	}
}

func TestIloRunsOutFromUnderAClapAwayFromAnArmResting(t *testing.T) {
	g := physics.NewGrid(32, 18, 60, 60)
	g.FillRect(0, 16, 32, 2, physics.TileSolid)
	w := content.Default().Weapon("dagger")
	bot := newBot(t, "")
	var in playtest.InputState
	for step := range 30 {
		obs := &Observation{
			Grid:   g,
			Hero:   sim.Hero{Box: box(600, 876, 44, 84), Facing: 1, Grounded: true, DodgeReady: true},
			Weapon: w,
			Reach:  float32(w.Reach),
			View:   box(0, 0, 1920, viewH),
			Signals: []sim.Signal{
				{Attacker: box(530, 30, 180, 108), Zone: box(530, 0, 180, 960), Age: step, Windup: 66, Source: "floodgate/clap"},
				{Attacker: box(1010, 30, 180, 108), Zone: box(1010, 0, 180, 960), Age: step, Windup: 66, Source: "floodgate/clap"},
			},
			// The arm of the last clap rests on the ground just left of the hero.
			BossParts: []physics.Box{box(440, 852, 180, 108)},
		}
		in = bot.Decide(step, sim.StepDuration, obs, newStream())
		if in.Axes[sim.AxisMoveX] < 0 {
			t.Fatalf("step %d: the bot pressed %v, want it kept off the resting arm on its left", step, in)
		}
	}
	if in.Axes[sim.AxisMoveX] <= 0 {
		t.Fatalf("under the clap the bot pressed %v, want a run right, between the arms", in)
	}
}
