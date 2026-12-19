package bots

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// The playtest files at the repository root, where go tool game playtest reads them: the skilled bot by default, and with -config the skilled bot's quick check, the novice, the skilled bot taking relics at random and the skilled bot with everything unlocked.
const (
	skilledPath = "../" + playtest.FileName
	quickPath   = "../playtest.quick.yaml"
	novicePath  = "../playtest.novice.yaml"
	randomPath  = "../playtest.random.yaml"
	allPath     = "../playtest.all-unlocked.yaml"
	echoPath    = "../playtest.echo.yaml"
)

// weaponPaths are the playtest files of the skilled bot setting out with each weapon but the knife on a fresh profile, keyed by the weapon.
var weaponPaths = map[string]string{
	"pole":         "../playtest.pole.yaml",
	"longbow":      "../playtest.longbow.yaml",
	"hammer":       "../playtest.hammer.yaml",
	"chain":        "../playtest.chain.yaml",
	"gnomon_blade": "../playtest.gnomon-blade.yaml",
}

// TestPlaytest runs the file go tool game playtest names, or under go test playtest.quick.yaml, the file that gates every change, so the tests finish within go test's limit.
func TestPlaytest(t *testing.T) {
	t.Parallel()
	path := os.Getenv(playtest.EnvConfig)
	if path == "" {
		path = quickPath
	}
	cfg, err := playtest.LoadConfigFile(path)
	if err != nil {
		t.Skipf("%s is not readable here: %v", path, err)
	}
	playtest.RunTest(t, quickPath, SimFor(cfg))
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

// TestTheQuickFileIsTheSkilledFileWithFewerRuns checks that the quick check plays the skilled file's bot and measures its metrics, fewer runs judged only on the goals of the skilled file it holds, so the two never drift apart.
func TestTheQuickFileIsTheSkilledFileWithFewerRuns(t *testing.T) {
	t.Parallel()
	full, _ := load(t, skilledPath, 1)
	quick, _ := load(t, quickPath, 1)
	if !reflect.DeepEqual(quick.Scope, full.Scope) || !reflect.DeepEqual(quick.Bot, full.Bot) || len(quick.Metrics) != len(full.Metrics) {
		t.Fatalf("%s plays another bot or measures other metrics than %s", quickPath, skilledPath)
	}
	for i, m := range quick.Metrics {
		f := full.Metrics[i]
		if m.Goal != nil && !reflect.DeepEqual(m.Goal, f.Goal) {
			t.Errorf("%s judges %s on a goal %s does not hold", quickPath, m.Name, skilledPath)
		}
		m.Goal, f.Goal = nil, nil
		if !reflect.DeepEqual(m, f) {
			t.Errorf("%s measures %s unlike %s", quickPath, m.Name, skilledPath)
		}
	}
}

// TestBotReportsAreCanonicalAndDeterministic checks that the playtest files are canonical and that repeated runs on the same seeds write byte-identical reports.
func TestBotReportsAreCanonicalAndDeterministic(t *testing.T) {
	t.Parallel()
	paths := []string{skilledPath, quickPath, novicePath, randomPath, allPath, echoPath}
	for _, id := range slices.Sorted(maps.Keys(weaponPaths)) {
		paths = append(paths, weaponPaths[id])
	}
	for _, path := range paths {
		raw, _ := os.ReadFile(path)
		cfg, encoded := load(t, path, 4)
		if !bytes.Equal(raw, encoded) {
			t.Fatalf("%s is not canonical;\n%s", path, encoded)
		}
		var reports [2][]byte
		for i := range reports {
			res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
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

// TestSkilledBotOutplaysTheNovice checks that the two skill levels play apart: the skilled bot fights through the rooms and the boss, dodges and takes fewer hits a minute than the novice.
func TestSkilledBotOutplaysTheNovice(t *testing.T) {
	t.Parallel()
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
	// Every clear passes the boss, and runs that die in a later zone passed it too; the boss the skilled bot beats more often than it dies to it.
	clears, beaten := 0, 0
	for _, r := range skilled.Runs {
		if r.Outcome == playtest.OutcomeFinished {
			clears++
		}
		if _, ok := r.Timers[TimerBossFight]; ok {
			beaten++
		}
	}
	if clears == 0 || beaten < clears || tally(skilled, EventBossDeath) >= beaten {
		t.Fatalf("the skilled bot cleared %d runs, beat the boss in %d and died to it %d times; want it to beat the boss in every clear and more often than it dies to it", clears, beaten, tally(skilled, EventBossDeath))
	}
	// The skilled bot plays further along the route, into zones that hit harder, so hits are counted per minute of the first zone, which both play.
	perMinute := func(rep *playtest.Report, kind string) float64 {
		secs, n := 0.0, 0
		for _, r := range rep.Runs {
			end := r.DurationSeconds
			for _, e := range r.Events {
				if e.Kind == sim.EventZone.String() {
					end = e.TimeSeconds
					break
				}
			}
			secs += end
			for _, e := range r.Events {
				if e.Kind == kind && e.TimeSeconds <= end {
					n++
				}
			}
		}
		return float64(n) / secs * 60
	}
	nh, sh := perMinute(novice, sim.EventHurt.String()), perMinute(skilled, sim.EventHurt.String())
	np, sp := tally(novice, sim.EventPerfectDodge.String()), tally(skilled, sim.EventPerfectDodge.String())
	if sh > nh || sp <= np {
		t.Fatalf("the skilled bot took %.1f hits a minute and made %d perfect dodges, the novice %.1f and %d; want fewer hits and more perfect dodges", sh, sp, nh, np)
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
	t.Parallel()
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

// newBot builds the bot with the build param, or the default build when build is "".
func newBot(t *testing.T, build string) playtest.Bot {
	t.Helper()
	cfg := playtest.BotConfig{Profile: Profile}
	if build != "" {
		cfg.Params = map[string]any{"build": build}
	}
	bot, err := NewIlo(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return bot
}

// pressAt plays bot on obs until it presses attack, stepping the cursor of n entries on each new push as sim does, and returns the cursor it pressed at.
func pressAt(t *testing.T, bot playtest.Bot, obs *Observation, cursor *int, n int, rng *random.Stream) int {
	t.Helper()
	pushed := false
	for step := range 60 {
		in := bot.Decide(step, sim.StepDuration, obs, rng)
		if in.Actions[sim.ActionAttack] {
			return *cursor
		}
		push := in.Axes[sim.AxisMoveX] >= 0.5
		if push && !pushed {
			*cursor = (*cursor + 1) % n
		}
		pushed = push
	}
	t.Fatal("the bot never pressed")
	return -1
}

// shopPick plays the bot of build on a shop and returns the cursor it pressed at.
func shopPick(t *testing.T, build string, s sim.Shop, parts, health int, tags ...sim.TagProgress) int {
	t.Helper()
	obs := &Observation{Hero: sim.Hero{Health: health, MaxHealth: 100}, Shop: &s, Parts: parts, Tags: tags}
	return pressAt(t, newBot(t, build), obs, &s.Cursor, len(s.Shelves)+2, newStream())
}

// held is the HUD's progress of n relics of tag.
func held(c *content.Content, tag string, n int) sim.TagProgress {
	for i := range c.Tags {
		if c.Tags[i].ID == tag {
			return sim.TagProgress{Tag: &c.Tags[i], Count: n}
		}
	}
	panic("no tag " + tag)
}

func TestIloBuysWhatItAffordsAndThenLeaves(t *testing.T) {
	c := content.Default()
	s := sim.Shop{Shelves: []sim.Shelf{
		{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100, Sold: true},
		{Kind: content.ShelfRelic, Relic: c.Relic("hourglass_shard"), Price: 100},
		{Kind: content.ShelfHeal, Heal: 25, Price: 60},
	}, Ready: true}
	if got := shopPick(t, "", s, 120, 100); got != 1 {
		t.Errorf("with 120 parts at full health the bot pressed at %d, want the unsold relic at 1", got)
	}
	if got := shopPick(t, "", s, 120, 40); got != 2 {
		t.Errorf("hurt, the bot pressed at %d, want the heal at 2", got)
	}
	if got := shopPick(t, "", s, 50, 40); got != s.Leave() {
		t.Errorf("with 50 parts the bot pressed at %d, want leave at %d", got, s.Leave())
	}
}

func TestFocusedIloRerollsForItsMainTag(t *testing.T) {
	c := content.Default()
	s := sim.Shop{Shelves: []sim.Shelf{
		{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100},
		{Kind: content.ShelfRelic, Relic: c.Relic("old_pocket_watch"), Price: 100},
		{Kind: content.ShelfHeal, Heal: 25, Price: 60},
	}, RerollPrice: 30, Ready: true}
	gnomon, other := c.Relic("old_pocket_watch").Tags[0], c.Relic("kite_string").Tags[0]
	if got := shopPick(t, buildFocus, s, 150, 100, held(c, gnomon, 2)); got != 1 {
		t.Errorf("holding %s, the focused bot pressed at %d, want its relic at 1", gnomon, got)
	}
	if got := shopPick(t, buildFocus, s, 150, 100, held(c, other, 2)); got != s.Reroll() {
		t.Errorf("holding %s with 150 parts, the focused bot pressed at %d, want reroll at %d", other, got, s.Reroll())
	}
	if got := shopPick(t, buildFocus, s, 110, 100, held(c, other, 2)); got != 0 {
		t.Errorf("holding %s with 110 parts, too few to reroll and buy, the focused bot pressed at %d, want the first relic at 0", other, got)
	}
	if got := shopPick(t, buildRandom, s, 150, 100, held(c, other, 2)); got != 0 {
		t.Errorf("the random bot pressed at %d, want the first relic at 0", got)
	}
}

// choicePick plays bot on a choice of the relics ids and returns the option it took.
func choicePick(t *testing.T, c *content.Content, bot playtest.Bot, rng *random.Stream, ids []string, tags ...sim.TagProgress) int {
	t.Helper()
	ch := sim.Choice{Ready: true}
	for _, id := range ids {
		ch.Options = append(ch.Options, sim.Option{Kind: sim.OptionRelic, Relic: c.Relic(id)})
	}
	obs := &Observation{Hero: sim.Hero{Health: 100, MaxHealth: 100}, Choice: &ch, Tags: tags}
	got := pressAt(t, bot, obs, &ch.Cursor, len(ch.Options), rng)
	// The choice closes once taken, which lets the bot settle anew on the next.
	bot.Decide(0, sim.StepDuration, &Observation{}, rng)
	return got
}

func TestIloPicksRelicsByItsBuild(t *testing.T) {
	c := content.Default()
	ids := []string{"quicksand_bell", "old_pocket_watch"}
	gnomon := c.Relic("old_pocket_watch").Tags[0]
	if got := choicePick(t, c, newBot(t, buildFocus), newStream(), ids, held(c, gnomon, 1)); got != 1 {
		t.Errorf("holding %s, the focused bot took option %d, want its relic at 1", gnomon, got)
	}
	if got := choicePick(t, c, newBot(t, buildFocus), newStream(), ids); got != 0 {
		t.Errorf("holding nothing, the focused bot took option %d, want the first at 0", got)
	}
	bot, rng := newBot(t, buildRandom), newStream()
	seen := map[int]bool{}
	for range 20 {
		seen[choicePick(t, c, bot, rng, ids, held(c, gnomon, 1))] = true
	}
	if len(seen) != 2 {
		t.Errorf("the random bot took only options %v over 20 choices, want both", seen)
	}
}

func TestIloTakesHealFromSuppliesWhenHurt(t *testing.T) {
	for _, tc := range []struct {
		health int
		want   sim.OptionKind
	}{{100, sim.OptionParts}, {40, sim.OptionHeal}} {
		ch := sim.Choice{Options: []sim.Option{{Kind: sim.OptionParts, Amount: 30}, {Kind: sim.OptionHeal, Amount: 15}}, Ready: true}
		obs := &Observation{Hero: sim.Hero{Health: tc.health, MaxHealth: 100}, Choice: &ch}
		if got := pressAt(t, newBot(t, ""), obs, &ch.Cursor, 2, newStream()); ch.Options[got].Kind != tc.want {
			t.Errorf("at %d health the bot took option %d, want kind %d", tc.health, got, tc.want)
		}
	}
}

func TestIloRefusesAnUnknownBuild(t *testing.T) {
	if _, err := NewIlo(playtest.BotConfig{Profile: Profile, Params: map[string]any{"build": "greedy"}}); err == nil {
		t.Fatal("build greedy was accepted")
	}
}

func TestIloRefusesAnEchoTierPastTheTable(t *testing.T) {
	for _, v := range []any{"hard", -1, 1.5, content.Default().MaxEcho() + 1} {
		if _, err := NewIlo(playtest.BotConfig{Profile: Profile, Params: map[string]any{paramEcho: v}}); err == nil {
			t.Errorf("echo %v was accepted", v)
		}
	}
	for _, v := range []any{echoAll, 0, content.Default().MaxEcho()} {
		if _, err := NewIlo(playtest.BotConfig{Profile: Profile, Params: map[string]any{paramEcho: v}}); err != nil {
			t.Errorf("echo %v: %v", v, err)
		}
	}
}

// TestTheEchoParamPlaysEachTierInTurnAndReportsItsClearRate plays a file's runs at every echo tier in turn: each run plays the tier its seed picks, and records the clear rate of that tier alone.
func TestTheEchoParamPlaysEachTierInTurnAndReportsItsClearRate(t *testing.T) {
	t.Parallel()
	c := content.Default()
	cfg, _ := load(t, echoPath, c.MaxEcho()+1)
	res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]bool{}
	for _, r := range res.Report.Runs {
		var tiers []int
		for n := 0; n <= c.MaxEcho(); n++ {
			if v, ok := r.Timers[echoTally(n)]; ok {
				tiers = append(tiers, n)
				if cleared := r.Outcome == playtest.OutcomeFinished; (v == 100) != cleared {
					t.Errorf("seed %d %s and records %v for echo %d", r.Seed, r.Outcome, v, n)
				}
			}
		}
		if want := echoOf(c, cfg, r.Seed); len(tiers) != 1 || tiers[0] != want {
			t.Fatalf("seed %d records the clear rate of tiers %v, want echo %d alone", r.Seed, tiers, want)
		}
		killed := 0
		for name, v := range r.Timers {
			rest, ok := strings.CutPrefix(name, TallyBossKill)
			if !ok {
				continue
			}
			if !strings.HasPrefix(rest, fmt.Sprintf("%d_", tiers[0])) {
				t.Errorf("seed %d at echo %d records %s", r.Seed, tiers[0], name)
			}
			if v == 100 {
				killed++
			}
		}
		if killed > 1 || killed == 1 && r.Outcome != playtest.OutcomeFailed {
			t.Errorf("seed %d %s and records %d boss kills", r.Seed, r.Outcome, killed)
		}
		seen[tiers[0]] = true
	}
	if len(seen) != c.MaxEcho()+1 {
		t.Fatalf("the runs played tiers %v, want every one", seen)
	}
}

func TestIloRefusesAnUnknownRelicPool(t *testing.T) {
	if _, err := NewIlo(playtest.BotConfig{Profile: Profile, Params: map[string]any{paramUnlocks: "rare"}}); err == nil {
		t.Fatal("unlocks rare was accepted")
	}
}

// TestTheUnlocksParamUnlocksEverything checks that runs of the file with everything unlocked take relics the starting pool lacks and swap weapons, which a fresh profile's runs never do.
func TestTheUnlocksParamUnlocksEverything(t *testing.T) {
	t.Parallel()
	c := content.Default()
	for _, tc := range []struct {
		path     string
		unlocked bool
	}{{skilledPath, false}, {allPath, true}} {
		cfg, _ := load(t, tc.path, 12)
		res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		later, swaps := 0, 0
		for _, r := range res.Report.Runs {
			for _, e := range r.Events {
				if rel := c.Relic(e.Tag); e.Kind == sim.EventRelic.String() && rel != nil && !rel.Initial {
					later++
				}
				if e.Kind == sim.EventWeapon.String() {
					swaps++
				}
			}
		}
		if (later > 0) != tc.unlocked || (swaps > 0) != tc.unlocked {
			t.Errorf("%s: runs took %d relics outside the starting pool and swapped weapons %d times", tc.path, later, swaps)
		}
	}
}

// TestTheReportCountsTheRunsToUnlockEverything plays profiles up from fresh over a file's runs: every run reports the unlocks held, which never fall within a profile, and the run that holds them all reports how many runs it took, after which the next run starts a fresh profile.
func TestTheReportCountsTheRunsToUnlockEverything(t *testing.T) {
	t.Parallel()
	// Enough runs for two profiles even when one takes several runs past the 12 of the goal, as deaths lose the memories not handed in.
	cfg, _ := load(t, allPath, 40)
	res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	total := float64(len(content.Default().Unlocks))
	held, start, profiles := 0.0, 0, 0
	for i, r := range res.Report.Runs {
		n := r.Counters[CounterUnlocks]
		if n < held || n == 0 {
			t.Fatalf("run %d holds %v unlocks after %v", i+1, n, held)
		}
		held = n
		v, done := r.Timers[TallyUnlockRuns]
		if done != (n == total) || done && v != float64(i+1-start) {
			t.Fatalf("run %d holds %v of %v unlocks and reports %v runs to hold them all, %d runs into its profile", i+1, n, total, v, i+1-start)
		}
		if done {
			held, start = 0, i+1
			profiles++
		}
	}
	if profiles < 2 {
		t.Fatalf("%d runs completed %d profiles, want a fresh profile after each", len(res.Report.Runs), profiles)
	}
}

// TestIloFightsWithEveryWeapon starts the skilled bot's runs with each weapon a run may offer: it beats enemies, uses the weapon's skill and gets past the boss with each.
func TestIloFightsWithEveryWeapon(t *testing.T) {
	t.Parallel()
	cfg, _ := load(t, skilledPath, 8)
	for i := range content.Default().Weapons {
		w := &content.Default().Weapons[i]
		if !w.Offered() {
			continue
		}
		c := *content.Default()
		c.Player.StartWeapon = w.ID
		res, err := playtest.Run(cfg, func(seed uint64, src replay.ActionSource, m *playtest.Collector) (playtest.Sim, error) {
			return newSim(&c, seed, src, m, sim.Unlocks{}, 0, nil)
		}, playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		skills, beaten := 0, 0
		for _, r := range res.Report.Runs {
			for _, e := range r.Events {
				if e.Kind == sim.EventSkill.String() && e.Tag == w.ID {
					skills++
				}
			}
			if _, ok := r.Timers[TimerBossFight]; ok {
				beaten++
			}
		}
		defeats := tally(res.Report, sim.EventDefeat.String())
		t.Logf("%s: %d skills, %d enemies beaten, boss beaten in %d of %d runs", w.ID, skills, defeats, beaten, len(res.Report.Runs))
		if skills == 0 || defeats == 0 || beaten == 0 {
			t.Errorf("with the %s the bot used its skill %d times, beat %d enemies and the boss in %d runs; want all three", w.ID, skills, defeats, beaten)
		}
	}
}

func TestIloTakesWeaponsOverRelicsOffItsTag(t *testing.T) {
	c := content.Default()
	gnomon := c.Relic("old_pocket_watch").Tags[0]
	s := sim.Shop{Shelves: []sim.Shelf{
		{Kind: content.ShelfRelic, Relic: c.Relic("quicksand_bell"), Price: 100, Sold: true},
		{Kind: content.ShelfWeaponOrRare, Weapon: c.Weapon("pole"), Price: 150},
		{Kind: content.ShelfHeal, Heal: 25, Price: 60},
	}, RerollPrice: 30, Ready: true}
	if got := shopPick(t, buildFocus, s, 160, 100, held(c, gnomon, 2)); got != 1 {
		t.Errorf("with 160 parts and no relic of its tag for sale, the focused bot pressed at %d, want the pole at 1", got)
	}
	ch := sim.Choice{Options: []sim.Option{
		{Kind: sim.OptionRelic, Relic: c.Relic("quicksand_bell")},
		{Kind: sim.OptionWeapon, Weapon: c.Weapon("longbow")},
		{Kind: sim.OptionRelic, Relic: c.Relic("old_pocket_watch")},
	}, Ready: true}
	obs := &Observation{Hero: sim.Hero{Health: 100, MaxHealth: 100}, Choice: &ch, Tags: []sim.TagProgress{held(c, "rust", 2)}}
	if got := pressAt(t, newBot(t, buildFocus), obs, &ch.Cursor, len(ch.Options), newStream()); got != 1 {
		t.Errorf("holding rust, offered no rust relic, the focused bot took option %d, want the longbow at 1", got)
	}
}

func TestIloReadsARewardOrShopBeforeActingButNotAFork(t *testing.T) {
	c := content.Default()
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile, Params: map[string]any{"readMs": 500}})
	if err != nil {
		t.Fatal(err)
	}
	read := 500 * time.Millisecond / sim.StepDuration
	// firstPress plays bot from step from on obs, whose screen turns ready after the first step as a new screen does, and returns the steps until it presses attack.
	firstPress := func(from int, obs *Observation, ready func(bool)) int {
		t.Helper()
		rng := newStream()
		for i := range 4 * int(read) {
			ready(i > 0)
			if in := bot.Decide(from+i, sim.StepDuration, obs, rng); in.Actions[sim.ActionAttack] {
				return i
			}
		}
		t.Fatal("the bot never pressed")
		return -1
	}
	reward := &sim.Choice{Options: []sim.Option{{Kind: sim.OptionRelic, Relic: c.Relic("quicksand_bell")}}}
	if got := firstPress(0, &Observation{Choice: reward}, func(r bool) { reward.Ready = r }); got < int(read) {
		t.Errorf("the bot took a reward %d steps after it showed, want it read for %d", got, read)
	}
	s := &sim.Shop{Shelves: []sim.Shelf{{Kind: content.ShelfHeal, Heal: 25, Price: 60}}}
	// Hurt, the bot wants the heal on the shelf under the cursor and the main path, first at the fork, so it never has to move the cursor.
	hurt := sim.Hero{Health: 40, MaxHealth: 100}
	if got := firstPress(1000, &Observation{Shop: s, Hero: hurt, Parts: 60}, func(r bool) { s.Ready = r }); got < int(read) {
		t.Errorf("the bot left a shop %d steps after it opened, want it read for %d", got, read)
	}
	fork := &sim.Choice{Options: []sim.Option{{Kind: sim.OptionMainPath}, {Kind: sim.OptionBranch}}}
	if got := firstPress(2000, &Observation{Choice: fork, Hero: hurt}, func(r bool) { fork.Ready = r }); got >= int(read) {
		t.Errorf("the bot took a fork %d steps after it showed, want it taken without reading", got)
	}
}

func TestIloMashesDodgeToBreakAHold(t *testing.T) {
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile, ReactionMin: 200 * time.Millisecond, ReactionMax: 200 * time.Millisecond, Params: map[string]any{"mashPerSecond": 10}})
	if err != nil {
		t.Fatal(err)
	}
	obs := &Observation{Hero: sim.Hero{Box: box(100, 0, 44, 84), Grounded: true, Grabbed: true, BreakFree: 6}, Reach: 90,
		Enemies: []sim.Enemy{{ID: "vine_mech", Behavior: content.BehaviorGrab, Box: box(150, -46, 110, 130), Holding: true}}}
	rng := newStream()
	var presses []int
	for step := range sim.StepRate {
		in := bot.Decide(step, sim.StepDuration, obs, rng)
		if in.Actions[sim.ActionDodge] {
			presses = append(presses, step)
		}
		if in.Actions[sim.ActionAttack] || in.Actions[sim.ActionJump] || in.Axes[sim.AxisMoveX] != 0 {
			t.Fatalf("held, the bot pressed %+v, want only dodge", in)
		}
	}
	if len(presses) < 7 || len(presses) > 9 || presses[0] < 10 {
		t.Fatalf("held for a second, the bot pressed dodge on steps %v, want about 10 presses a second after its reaction", presses)
	}
	for i := 1; i < len(presses); i++ {
		if presses[i]-presses[i-1] < 2 {
			t.Fatalf("presses on steps %v run together into a hold", presses)
		}
	}
}

// TestIloClimbsToTheTimeStalledFiguresOnTheLedges plays a combat room on the continent center's plaza, whose figures stand still on the ground and on the ledges above it, until its exit opens.
func TestIloClimbsToTheTimeStalledFiguresOnTheLedges(t *testing.T) {
	c := *content.Default()
	z := c.Zones[0]
	z.CombatRooms, z.ShopRooms = 1, 0
	c.Zones = []content.Zone{z}
	c.Encounters = []content.Encounter{{ID: "test_plaza", Zone: z.ID, Layout: "center_plaza", Wave1: []string{"time_lagger"}, Wave2: []string{"time_lagger"}}}
	run, err := sim.Start(&c, 1)
	if err != nil {
		t.Fatal(err)
	}
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile, ReactionMin: 200 * time.Millisecond, ReactionMax: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	eyes := &observer{run: run}
	rng := newStream()
	cleared := false
	for step := 0; step < 240*sim.StepRate && run.State() == sim.Playing && !cleared; step++ {
		in := bot.Decide(step, sim.StepDuration, eyes.observe(), rng)
		run.Step(sim.Input{
			MoveX: float32(in.Axes[sim.AxisMoveX]), MoveY: float32(in.Axes[sim.AxisMoveY]),
			Jump: in.Actions[sim.ActionJump], Attack: in.Actions[sim.ActionAttack], Dodge: in.Actions[sim.ActionDodge], Skill: in.Actions[sim.ActionSkill],
		})
		for _, e := range run.Events() {
			cleared = cleared || e.Kind == sim.EventClear
		}
	}
	if !cleared {
		t.Fatalf("the bot left the plaza's figures standing for four minutes (run %v, %d enemies left), want the room cleared", run.State(), len(run.Enemies()))
	}
}

// TestIloStepsOffALedgeToWhatStandsUnderIt stands the hero on a ledge right over a time-stalled figure, which it cannot strike from there: it walks to an end of the ledge and steps off, without turning back as it passes over the figure.
func TestIloStepsOffALedgeToWhatStandsUnderIt(t *testing.T) {
	c := *content.Default()
	c.Room = &content.Room{Version: 1, Name: "Over a figure", TileSize: 60, Tiles: "" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..........P...................#\n" +
		"#.......=========..............#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..........t.................E.#\n" +
		"################################\n"}
	run, err := sim.New(&c)
	if err != nil {
		t.Fatal(err)
	}
	bot, err := NewIlo(playtest.BotConfig{Profile: Profile, ReactionMin: 200 * time.Millisecond, ReactionMax: 200 * time.Millisecond})
	if err != nil {
		t.Fatal(err)
	}
	eyes := &observer{run: run}
	rng := newStream()
	for step := range 20 * sim.StepRate {
		in := bot.Decide(step, sim.StepDuration, eyes.observe(), rng)
		run.Step(sim.Input{
			MoveX: float32(in.Axes[sim.AxisMoveX]), MoveY: float32(in.Axes[sim.AxisMoveY]),
			Jump: in.Actions[sim.ActionJump], Attack: in.Actions[sim.ActionAttack], Dodge: in.Actions[sim.ActionDodge], Skill: in.Actions[sim.ActionSkill],
		})
		for _, e := range run.Events() {
			if e.Kind == sim.EventDefeat {
				return
			}
		}
	}
	t.Fatalf("the hero stood at %v twenty seconds on, the figure under its ledge still standing", run.Hero().Box)
}

// TestPlaytestReportsWhereARunStalls checks that a run still going when its time runs out reports its room and the enemies still standing there.
func TestPlaytestReportsWhereARunStalls(t *testing.T) {
	t.Parallel()
	cfg, _ := load(t, skilledPath, 1)
	cfg.Runs.MaxDuration = 40 * time.Second
	res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	r := res.Report.Runs[0]
	if r.Outcome != playtest.OutcomeTimeout {
		t.Skipf("the run ended as %s before its time ran out", r.Outcome)
	}
	var tags []string
	for _, e := range r.Events {
		if e.Kind == EventStall {
			tags = append(tags, e.Tag)
		}
	}
	if len(tags) != 1 || !strings.Contains(tags[0], "/") || !strings.Contains(tags[0], ":") {
		t.Fatalf("a timed out run reported stalls %q, want one naming its room and what stands in it", tags)
	}
}

// TestTheWeaponParamSetsOutWithTheWeapon checks that the runs of each weapon's file hold that weapon from the first step to the end, passing up every weapon offered, and that the report counts its time, hits and damage under it.
func TestTheWeaponParamSetsOutWithTheWeapon(t *testing.T) {
	t.Parallel()
	for id, path := range weaponPaths {
		cfg, _ := load(t, path, 2)
		res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if n := tally(res.Report, sim.EventWeapon.String()); n > 0 {
			t.Errorf("%s: runs swapped weapons %d times", path, n)
		}
		for _, name := range []string{SeriesEndsByWeapon, SeriesTimeByWeapon, SeriesDamageByWeapon} {
			var labels []string
			for _, ch := range res.Report.Series {
				if ch.Name == name {
					for _, e := range ch.Entries {
						labels = append(labels, e.Label)
					}
				}
			}
			if !slices.Equal(labels, []string{id}) {
				t.Errorf("%s: %s counts %v, want only %s", path, name, labels, id)
			}
		}
	}
}

// TestTheBotHandsInAtTheKeeperAndTheReportCountsMemoriesLost plays a few skilled runs: each pushes up at the keeper of the starting place once before setting out and again in each rest passage, a lost run reports the memories it carried since its last hand-in as lost, and a clear loses none.
func TestTheBotHandsInAtTheKeeperAndTheReportCountsMemoriesLost(t *testing.T) {
	t.Parallel()
	cfg, _ := load(t, skilledPath, 6)
	res, err := playtest.Run(cfg, SimFor(cfg), playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	lost, passed := 0, 0
	for _, r := range res.Report.Runs {
		passages := r.Counters[CounterPassages]
		if n := r.Counters[CounterHandIns]; n != 1+passages {
			t.Errorf("seed %d pushed up at the keeper %v times through %v passages, want once more", r.Seed, n, passages)
		}
		if passages > 0 {
			passed++
		}
		got, earned := r.Counters[CounterMemoriesLost], r.Counters[CounterMemories]-r.Counters[CounterPassageMemories]
		switch r.Outcome {
		case playtest.OutcomeFinished:
			if got != 0 {
				t.Errorf("seed %d cleared and lost %v memories", r.Seed, got)
			}
		default:
			// Only what the memory page hands in at the end is kept.
			if got > earned || got < earned-2 {
				t.Errorf("seed %d %s earning %v memories and lost %v", r.Seed, r.Outcome, earned, got)
			}
			if got > 0 {
				lost++
			}
		}
	}
	if lost == 0 {
		t.Log("no run lost memories in this sample")
	}
	if passed == 0 {
		t.Error("no run reached a rest passage")
	}
}
