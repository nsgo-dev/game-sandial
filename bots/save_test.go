package bots

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// TestResumingAtEveryRoomPlaysOnIdentically plays a bot run, saving it on entering every room, then resumes each save from JSON and plays the recorded input on from there: every step must show what the unbroken run showed, up to the next room's save, which must match the one the unbroken run made, and the last save must end the run the same way.
func TestResumingAtEveryRoomPlaysOnIdentically(t *testing.T) {
	t.Parallel()
	for _, path := range []string{skilledPath, allPath, weaponPaths["hammer"]} {
		cfg, _ := load(t, path, 1)
		u, err := unlocksOf(content.Default(), cfg)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			// A run lost early tests too few saves; the file's next seeds stand in for it.
			for seed := cfg.Runs.SeedStart; seed < cfg.Runs.SeedStart+5; seed++ {
				if resumeEveryRoom(t, cfg, seed, u) {
					return
				}
			}
			t.Fatal("no run of the file's first seeds entered enough rooms to test resuming")
		})
	}
}

// mark is a save the unbroken run made after step inputs.
type mark struct {
	step int
	save sim.Save
}

// resumeEveryRoom plays seed and resumes each of its saves, reporting false when the run entered too few rooms to test.
func resumeEveryRoom(t *testing.T, cfg *playtest.Config, seed uint64, u sim.Unlocks) bool {
	c := content.Default()
	run, err := sim.StartWith(c, seed, u)
	if err != nil {
		t.Fatal(err)
	}
	bot, err := NewIlo(cfg.Bot)
	if err != nil {
		t.Fatal(err)
	}
	eyes, rng := &observer{run: run}, newStream()
	first, _ := run.Save()
	marks := []mark{{0, first}}
	var inputs []sim.Input
	var trace []string
	for step := 0; run.State() == sim.Playing && step < cfg.Runs.MaxSteps(); step++ {
		in := bot.Decide(step, sim.StepDuration, eyes.observe(), rng)
		input := sim.Input{
			MoveX: float32(in.Axes[sim.AxisMoveX]), MoveY: float32(in.Axes[sim.AxisMoveY]),
			Jump: in.Actions[sim.ActionJump], Attack: in.Actions[sim.ActionAttack], Dodge: in.Actions[sim.ActionDodge], Skill: in.Actions[sim.ActionSkill],
		}
		run.Step(input)
		inputs = append(inputs, input)
		trace = append(trace, look(run))
		for _, e := range run.Events() {
			if s, ok := run.Save(); ok && e.Kind == sim.EventEnter {
				marks = append(marks, mark{len(inputs), s})
			}
		}
	}
	// A zone built as a level is one room, so a run through the first zones enters few.
	if len(marks) < 8 {
		t.Logf("seed %d entered %d rooms, too few to test resuming", seed, len(marks))
		return false
	}
	for k, m := range marks {
		data, err := json.Marshal(m.save)
		if err != nil {
			t.Fatal(err)
		}
		var s sim.Save
		if err := json.Unmarshal(data, &s); err != nil {
			t.Fatal(err)
		}
		back, err := sim.Resume(c, s)
		if err != nil {
			t.Fatalf("save %d: %v", k, err)
		}
		end := len(inputs)
		if k+1 < len(marks) {
			end = marks[k+1].step
		}
		for i := m.step; i < end; i++ {
			back.Step(inputs[i])
			if got := look(back); got != trace[i] {
				t.Fatalf("resumed at room %d (step %d), the run drifted on step %d:\n%s\nwant\n%s", m.save.Room, m.step, i, got, trace[i])
			}
		}
		if k+1 < len(marks) {
			if got, _ := back.Save(); !reflect.DeepEqual(got, marks[k+1].save) {
				t.Fatalf("resumed at room %d, the next room saved\n%+v\nwant\n%+v", m.save.Room, got, marks[k+1].save)
			}
		} else if back.State() != run.State() || back.Memories() != run.Memories() || back.KilledBy() != run.KilledBy() {
			t.Fatalf("resumed at the last room, the run ended %v with %d memories by %q, want %v with %d by %q",
				back.State(), back.Memories(), back.KilledBy(), run.State(), run.Memories(), run.KilledBy())
		}
	}
	t.Logf("resumed %d rooms over %d steps; the run ended %v in %s", len(marks), len(inputs), run.State(), place(run.Location()))
	return true
}

// look is what a player sees of run after a step, to tell two runs apart.
func look(run *sim.Run) string {
	ch, _ := run.Choice()
	sh, _ := run.Shop()
	return fmt.Sprintf("%v\n%+v\n%+v\n%+v %+v\n%d %d %v", run.Location(), run.Hero(), run.Enemies(), ch, sh, run.Parts(), run.Memories(), run.Events())
}
