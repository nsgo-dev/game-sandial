package bots

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// sundialArena returns a run on the route cut to the center's camp and the sundial, edit changing the sundial's row.
func sundialArena(t *testing.T, seed uint64, edit func(*content.Boss)) *sim.Run {
	t.Helper()
	c := *content.Default()
	c.Bosses = slices.Clone(c.Bosses)
	if edit != nil {
		edit(c.Boss("giant_sundial"))
	}
	c.Zones = slices.Clone(c.Zones[4:])
	// The center is played as rooms, none of them before the camp.
	c.Zones[0].CombatRooms, c.Zones[0].EliteRooms, c.Zones[0].ShopRooms, c.Zones[0].Segments = 0, 0, 0, 0
	run, err := sim.Start(&c, seed)
	if err != nil {
		t.Fatal(err)
	}
	return run
}

// fightSundial lets the skilled bot play run until it ends or limit steps pass, and returns the steps spent in the sundial's arena.
func fightSundial(t *testing.T, run *sim.Run, limit int, log func(step int, b sim.Boss)) int {
	t.Helper()
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile, ReactionMin: 180e6, ReactionMax: 260e6, Params: map[string]any{"dodgeAccuracy": 0.9, "dodgeLeadMs": 60, "mistimeMs": 250}})
	if err != nil {
		t.Fatal(err)
	}
	rng := random.NewStreams(1).Stream("bot")
	eyes := &observer{run: run}
	fight := 0
	for step := range limit {
		if run.State() != sim.Playing {
			break
		}
		in := bot.Decide(step, sim.StepDuration, eyes.observe(), rng)
		run.Step(sim.Input{MoveX: float32(in.Axes[sim.AxisMoveX]), MoveY: float32(in.Axes[sim.AxisMoveY]),
			Jump: in.Actions[sim.ActionJump], Attack: in.Actions[sim.ActionAttack], Dodge: in.Actions[sim.ActionDodge], Skill: in.Actions[sim.ActionSkill]})
		if b, ok := run.Boss(); ok {
			fight++
			if log != nil {
				log(step, b)
			}
		}
	}
	return fight
}

// TestIloBeatsTheSundialThroughItsHours lets the skilled bot fight a sundial of a quarter of its health, whose moves hit two fifths softer, with the starting knife and no relics: it should pass every hour and clear the run. The test checks the bot reads each hour, so it softens the sundial for the relics a run would hold rather than follow its tuning.
func TestIloBeatsTheSundialThroughItsHours(t *testing.T) {
	run := sundialArena(t, 1, func(b *content.Boss) {
		b.Health /= 4
		for _, d := range []*int{&b.GnomonDamage, &b.LightDamage, &b.MarkDamage} {
			*d = *d * 3 / 5
		}
	})
	hours := map[sim.Hour]bool{}
	fightSundial(t, run, 10*60*sim.StepRate, func(_ int, b sim.Boss) { hours[b.Hour] = true })
	if run.State() != sim.Cleared || len(hours) != 3 {
		t.Fatalf("the bot fought through hours %v and left the run %v with %d health; want all three and the run cleared", hours, run.State(), run.Hero().Health)
	}
}
