package bots

import (
	"bytes"
	"os"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/replay"
	"github.com/nsgo-dev/game/pkg/tooling/playtest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The playtest files at the repository root, where go tool game playtest reads them: the skilled bot by default, and the novice with -config.
const (
	skilledPath = "../" + playtest.FileName
	novicePath  = "../playtest.novice.yaml"
)

// TestPlaytest runs playtest.yaml, or the file go tool game playtest names, through the room.
func TestPlaytest(t *testing.T) {
	if _, err := os.Stat(skilledPath); err != nil && os.Getenv(playtest.EnvConfig) == "" {
		t.Skipf("playtest.yaml is not readable here: %v", err)
	}
	playtest.RunTest(t, skilledPath, NewSim)
}

// load reads a playtest file and trims it to count runs, skipping the test where the file is not readable.
func load(t *testing.T, path string, count int) (*playtest.Config, []byte) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("%s is not readable here: %v", path, err)
	}
	cfg, err := playtest.ParseConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := playtest.EncodeConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Runs.Count = count
	return cfg, encoded
}

// TestBotReportsAreCanonicalAndDeterministic checks that both playtest files are canonical and that repeated runs on the same seeds write byte-identical reports.
func TestBotReportsAreCanonicalAndDeterministic(t *testing.T) {
	for _, path := range []string{skilledPath, novicePath} {
		raw, _ := os.ReadFile(path)
		cfg, encoded := load(t, path, 4)
		if !bytes.Equal(raw, encoded) {
			t.Fatalf("%s is not canonical;\n%s", path, encoded)
		}
		var reports [2][]byte
		for i := range reports {
			res, err := playtest.Run(cfg, NewSim, playtest.RunOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if reports[i], err = playtest.EncodeReport(res.Report); err != nil {
				t.Fatal(err)
			}
		}
		if !bytes.Equal(reports[0], reports[1]) {
			t.Fatalf("%s: reports differ for identical seeds:\n--- 1 ---\n%s\n--- 2 ---\n%s", path, reports[0], reports[1])
		}
	}
}

// tally counts events of kind over every run of a report.
func tally(rep *playtest.Report, kind string) int {
	n := 0
	for _, r := range rep.Runs {
		for _, e := range r.Events {
			if e.Kind == kind {
				n++
			}
		}
	}
	return n
}

// TestSkilledBotOutplaysTheNovice checks that the two skill levels play apart: the skilled bot fights through the rooms and the boss, dodges and takes fewer hits than the novice.
func TestSkilledBotOutplaysTheNovice(t *testing.T) {
	var reps [2]*playtest.Report
	for i, path := range []string{novicePath, skilledPath} {
		cfg, _ := load(t, path, 30)
		res, err := playtest.Run(cfg, NewSim, playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		reps[i] = res.Report
	}
	novice, skilled := reps[0], reps[1]
	if n := tally(skilled, sim.EventDefeat.String()); n == 0 {
		t.Fatal("the skilled bot beat no enemy")
	}
	if n := tally(skilled, sim.EventPerfectDodge.String()); n == 0 {
		t.Fatal("the skilled bot made no perfect dodge")
	}
	// Every clear passes the boss, which the skilled bot beats more often than it dies to it.
	clears, beaten := 0, 0
	for _, r := range skilled.Runs {
		if r.Outcome == playtest.OutcomeFinished {
			clears++
		}
		if _, ok := r.Timers[TimerBossFight]; ok {
			beaten++
		}
	}
	if clears == 0 || beaten != clears || tally(skilled, EventBossDeath) >= beaten {
		t.Fatalf("the skilled bot cleared %d runs, beat the boss in %d and died to it %d times; want it to beat the boss in every clear and more often than it dies to it", clears, beaten, tally(skilled, EventBossDeath))
	}
	nh, sh := tally(novice, sim.EventHurt.String()), tally(skilled, sim.EventHurt.String())
	np, sp := tally(novice, sim.EventPerfectDodge.String()), tally(skilled, sim.EventPerfectDodge.String())
	if sh > nh || sp <= np {
		t.Fatalf("the skilled bot took %d hits and made %d perfect dodges, the novice %d and %d; want fewer hits and more perfect dodges", sh, sp, nh, np)
	}
}

// TestIloTimesTheDodgeOfAReadWindup checks the dodge against a strike the bot can only know from its signal, the sparring dummy's slam with the hero in its zone: an accurate bot dodges within the perfect window before it, and a bot that always mistimes by far never does.
func TestIloTimesTheDodgeOfAReadWindup(t *testing.T) {
	const windup, perfect = 48, 9
	for _, accuracy := range []float64{1, 0} {
		bot, err := NewIlo(playtest.BotConfig{Profile: Profile, ReactionMin: 200 * time.Millisecond, ReactionMax: 200 * time.Millisecond, Params: map[string]any{"dodgeAccuracy": accuracy, "mistimeMs": 1000}})
		if err != nil {
			t.Fatal(err)
		}
		dummy := box(160, -26, 56, 110)
		obs := &Observation{Hero: sim.Hero{Box: box(100, 0, 44, 84), Grounded: true, DodgeReady: true}, Reach: 90, Dummies: []sim.Dummy{{ID: "sparring_dummy", Box: dummy}}}
		rng := newStream()
		inWindow := false
		for age := 0; age < windup; age++ {
			obs.Signals = []sim.Signal{{Attacker: dummy, Zone: box(40, 24, 300, 60), Age: age, Windup: windup, Source: "sparring_dummy"}}
			if bot.Decide(age, sim.StepDuration, obs, rng).Actions[sim.ActionDodge] && windup-age <= perfect {
				inWindow = true
			}
		}
		if inWindow != (accuracy == 1) {
			t.Fatalf("accuracy %v: dodged within the perfect window %v, want %v", accuracy, inWindow, accuracy == 1)
		}
	}
}

// TestRecordingsReplayTheRun checks that a run's recording played back through sim alone ends where the playtest run ended.
func TestRecordingsReplayTheRun(t *testing.T) {
	cfg, _ := load(t, novicePath, 3)
	res, err := playtest.Run(cfg, NewSim, playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	for i, rec := range res.Recordings {
		run, err := sim.Start(content.Default(), rec.Seed)
		if err != nil {
			t.Fatal(err)
		}
		p := replay.NewPlayer(rec)
		for !p.Done() && run.State() == sim.Playing {
			p.Step()
			run.Step(sim.ReadInput(p))
		}
		want := res.Report.Runs[i]
		if run.Steps() != want.Steps || outcome(run.State()) != want.Outcome {
			t.Fatalf("seed %d replays to %v after %d steps, want %s after %d", want.Seed, run.State(), run.Steps(), want.Outcome, want.Steps)
		}
	}
}

func outcome(s sim.State) string {
	switch s {
	case sim.Cleared:
		return playtest.OutcomeFinished
	case sim.Dead:
		return playtest.OutcomeFailed
	}
	return playtest.OutcomeTimeout
}

// ledgeRoom is 10 tiles of 60 wide: ground on row 5 and a ledge over columns 2 to 4 on row 3.
func ledgeRoom() *physics.Grid {
	g := physics.NewGrid(10, 6, 60, 60)
	g.FillRect(0, 5, 10, 1, physics.TileSolid)
	g.FillRect(2, 3, 3, 1, physics.TileOneWay)
	return g
}

func TestIloStepsOffTheNearerEndOfALedge(t *testing.T) {
	g := ledgeRoom()
	for _, tc := range []struct {
		x    float32
		want int
	}{{130, -1}, {250, 1}} {
		if got := dropSide(g, box(tc.x, 96, 44, 84)); got != tc.want {
			t.Errorf("on the ledge at %v: dropSide = %d, want %d", tc.x, got, tc.want)
		}
	}
	if got := dropSide(g, box(400, 216, 44, 84)); got != 0 {
		t.Errorf("on the ground from wall to wall: dropSide = %d, want 0", got)
	}
}

func TestIloSeesALedgeOverAShield(t *testing.T) {
	g := ledgeRoom()
	if !overhead(g, box(60, 216, 44, 84), box(150, 220, 120, 80)) {
		t.Error("a ledge over the crab was not seen")
	}
	if overhead(g, box(360, 216, 44, 84), box(450, 220, 120, 80)) {
		t.Error("open sky over the crab was taken for a ledge")
	}
}

// shopPick plays the bot on a shop until it presses attack, stepping the cursor on each new push as sim does, and returns the cursor it pressed at.
func shopPick(t *testing.T, s sim.Shop, parts, health int) int {
	t.Helper()
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile})
	if err != nil {
		t.Fatal(err)
	}
	obs := &Observation{Hero: sim.Hero{Health: health, MaxHealth: 100}, Shop: &s, Parts: parts}
	rng := newStream()
	pushed := false
	for step := range 60 {
		in := bot.Decide(step, sim.StepDuration, obs, rng)
		if in.Actions[sim.ActionAttack] {
			return s.Cursor
		}
		push := in.Axes[sim.AxisMoveX] >= 0.5
		if push && !pushed {
			s.Cursor = (s.Cursor + 1) % (len(s.Shelves) + 2)
		}
		pushed = push
	}
	t.Fatal("the bot never pressed in the shop")
	return -1
}

func TestIloBuysWhatItAffordsAndThenLeaves(t *testing.T) {
	c := content.Default()
	s := sim.Shop{Shelves: []sim.Shelf{
		{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100, Sold: true},
		{Kind: content.ShelfRelic, Relic: c.Relic("hourglass_shard"), Price: 100},
		{Kind: content.ShelfHeal, Heal: 25, Price: 60},
	}, Ready: true}
	if got := shopPick(t, s, 120, 100); got != 1 {
		t.Errorf("with 120 parts at full health the bot pressed at %d, want the unsold relic at 1", got)
	}
	if got := shopPick(t, s, 120, 40); got != 2 {
		t.Errorf("hurt, the bot pressed at %d, want the heal at 2", got)
	}
	if got := shopPick(t, s, 50, 40); got != s.Leave() {
		t.Errorf("with 50 parts the bot pressed at %d, want leave at %d", got, s.Leave())
	}
}
