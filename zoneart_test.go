package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/replay"
	"github.com/nsgo-dev/game/pkg/tooling/playtest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/bots"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

func TestTheAnimationTableMatchesTheZonesFrames(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	c := content.Default()
	for id, e := range art.enemies {
		if c.Enemy(id) == nil {
			t.Errorf("data/%s frames %s, which is no enemy", animationsFile, id)
		}
		dir := filepath.Join("art/zones", e.Zone, "enemies", e.Dir)
		files, err := filepath.Glob(filepath.Join(dir, "*.png"))
		if err != nil {
			t.Fatal(err)
		}
		listed := map[string]bool{}
		for _, cl := range e.clips {
			for i := range cl.MS {
				name := cl.frameName(i)
				listed[name] = true
				f, err := os.Open(filepath.Join(dir, name))
				if err != nil {
					t.Errorf("%s/%s has no file for frame %d: %v", id, cl.Name, i+1, err)
					continue
				}
				cfg, err := png.DecodeConfig(f)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
				if float32(cfg.Width) != cl.Canvas[0] || float32(cfg.Height) != cl.Canvas[1] {
					t.Errorf("%s/%s is %d × %d, want the canvas %v", e.Dir, name, cfg.Width, cfg.Height, cl.Canvas)
				}
			}
			holds := 0
			for _, ms := range cl.MS[:len(cl.MS)-1] {
				if ms == 0 {
					holds++
				}
			}
			if len(cl.Cues) != holds {
				t.Errorf("%s/%s names %d cues for its %d holds before the last", id, cl.Name, len(cl.Cues), holds)
			}
		}
		for _, f := range files {
			if !listed[filepath.Base(f)] {
				t.Errorf("%s is in no animation of data/%s", f, animationsFile)
			}
		}
	}
	for _, z := range c.Zones {
		if art.scenes[z.ID] == nil {
			continue
		}
		for _, id := range z.Enemies {
			if art.enemies[id] == nil {
				t.Errorf("%s has a scene but its enemy %s has no frames in data/%s", z.ID, id, animationsFile)
			}
		}
	}
}

func TestHoldsLetGoOnTheirCuesInTurn(t *testing.T) {
	// 100 ms, held until the first cue, held until the second, 100 ms, held for good: at 60 steps a second.
	c := &clip{MS: []int{100, 0, 0, 100, 0}}
	for _, tc := range []struct {
		age  int
		cues []int
		want int
	}{
		{0, nil, 0}, {5, nil, 0}, {6, nil, 1}, {100, nil, 1},
		{20, []int{10}, 2}, {100, []int{10}, 2},
		{30, []int{10, 25}, 3}, {31, []int{10, 25}, 4}, {200, []int{10, 25}, 4},
	} {
		if got, _ := c.frameCued(tc.age, tc.cues); got != tc.want {
			t.Errorf("%d steps in with cues %v shows frame %d, want %d", tc.age, tc.cues, got, tc.want)
		}
	}
}

func TestAnEnemyPlaysItsAttackFromItsPhases(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	bird := sim.Enemy{ID: "scavenger_bird", Box: physics.Box{X: 100, Y: 100, W: 70, H: 44}, Facing: 1, SinceHit: -1}
	a := z.newEnemyAnim(bird)
	show := func(e sim.Enemy) (string, int) {
		a.step(e)
		c, i := a.pose()
		return c.Name, i
	}
	bird.Phase = sim.EnemyWindup
	if c, _ := show(bird); c != clipWindup {
		t.Fatalf("winding up it plays %s", c)
	}
	bird.Phase, bird.Age = sim.EnemyAttack, 0
	for range 5 {
		bird.Box.Y += 20
		if c, i := show(bird); c != clipAttack || i != 0 {
			t.Fatalf("diving it shows %s %d, want attack 1", c, i+1)
		}
	}
	bird.Box.X += 20
	if c, i := show(bird); c != clipAttack || i != 1 {
		t.Fatalf("skimming it shows %s %d, want attack 2", c, i+1)
	}
	bird.Phase = sim.EnemyRecover
	if c, i := show(bird); c != clipAttack || i != 2 {
		t.Fatalf("recovering it shows %s %d, want attack 3", c, i+1)
	}
	bird.SinceHit = 0
	if c, _ := show(bird); c != clipHurt {
		t.Fatalf("hit while recovering it plays %s, want hurt", c)
	}
	bird.Phase, bird.SinceHit = sim.EnemyWindup, 1
	if c, _ := show(bird); c != clipWindup {
		t.Fatalf("hit while winding up it plays %s, want the windup it signals", c)
	}
}

func TestABeatenEnemyLeavesItsBodyWhereItFell(t *testing.T) {
	run, err := sim.Start(content.Default(), 3)
	if err != nil {
		t.Fatal(err)
	}
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	for range 3 * sim.StepRate {
		n := len(run.Enemies())
		run.Step(sim.Input{})
		z.step(run)
		if len(z.enemies) != len(run.Enemies()) {
			t.Fatalf("following %d enemies, want the %d standing", len(z.enemies), len(run.Enemies()))
		}
		if len(run.Enemies()) < n && len(z.corpses) == 0 {
			t.Fatal("an enemy fell and left no body")
		}
	}
	// Taken away from the list, the second of two alike leaves its body where it stood, not where the first did.
	a := z.newEnemyAnim(sim.Enemy{ID: "sand_flea", Box: physics.Box{X: 100, Y: 900, W: 44, H: 34}, SinceHit: -1})
	b := z.newEnemyAnim(sim.Enemy{ID: "sand_flea", Box: physics.Box{X: 600, Y: 900, W: 44, H: 34}, SinceHit: -1})
	cur := []sim.Enemy{{ID: "sand_flea", Box: physics.Box{X: 101, Y: 900, W: 44, H: 34}, SinceHit: -1}}
	if got := follow([]enemyAnim{a, b}, cur); !slices.Equal(got, []int{0, -1}) {
		t.Errorf("the first flea stands at %v, want the first still standing and the second fallen", got)
	}
	cur[0].Box.X = 599
	if got := follow([]enemyAnim{a, b}, cur); !slices.Equal(got, []int{-1, 0}) {
		t.Errorf("the second flea stands at %v, want the first fallen and the second still standing", got)
	}
}

func TestTilesPickByTheirOpenSides(t *testing.T) {
	room := []string{
		"#....#",
		"#.##.#",
		"#.##.#",
		"######",
		"######",
	}
	solid := func(c, r int) bool {
		if r < 0 || r >= len(room) || c < 0 || c >= len(room[r]) {
			return true
		}
		return room[r][c] == '#'
	}
	for _, tc := range []struct {
		c, r int
		want string
	}{
		{0, 0, "ground-right"},
		{2, 1, "ground-top-left"},
		{3, 1, "ground-top-right"},
		{2, 2, "ground-left"},
		{0, 3, "ground-inner-top-right"},
		{1, 3, "ground-top"},
		{2, 3, "ground-inner-top-left"},
		{2, 4, "ground-fill"},
		{5, 3, "ground-inner-top-left"},
	} {
		got := tileAt(solid, tc.c, tc.r)
		if tc.want == "ground-top" || tc.want == "ground-fill" {
			if !strings.HasPrefix(got, tc.want) {
				t.Errorf("tile %d, %d is %s, want a %s", tc.c, tc.r, got, tc.want)
			}
			continue
		}
		if got != tc.want {
			t.Errorf("tile %d, %d is %s, want %s", tc.c, tc.r, got, tc.want)
		}
	}
	pillar := func(c, r int) bool { return c == 0 && r >= 0 && r < 3 }
	for r, want := range []string{"ground-column-top", "ground-column", "ground-column-bottom"} {
		if got := tileAt(pillar, 0, r); got != want {
			t.Errorf("pillar tile %d is %s, want %s", r, got, want)
		}
	}
}

func TestTheTideBellTakesThePoseOfItsMove(t *testing.T) {
	b := sim.Boss{ID: "tide_bell", Behavior: content.BossTideBell}
	for _, tc := range []struct {
		move    string
		phase   sim.EnemyPhase
		open    bool
		hazards []sim.Hazard
		want    bellPose
	}{
		{"", sim.EnemyIdle, false, nil, bellPose{"lamp", "bell", tideBellArmIdle}},
		{content.MoveStrike, sim.EnemyWindup, false, nil, bellPose{"lamp", "bell-strike", tideBellArmStrike}},
		{content.MoveEcho, sim.EnemyWindup, false, nil, bellPose{"lamp", "bell-echo", tideBellArmEcho}},
		{content.MovePeal, sim.EnemyAttack, false, nil, bellPose{"lamp", "bell-echo", tideBellArmEcho}},
		{content.MoveEcho, sim.EnemyAttack, false, []sim.Hazard{{VX: 640, Source: "tide_bell/echo", Age: 2}}, bellPose{"lamp", "bell", tideBellArmHit}},
		{content.MoveBackflow, sim.EnemyWindup, false, nil, bellPose{"lamp-backflow", "bell", tideBellArmIdle}},
		{"", sim.EnemyIdle, true, nil, bellPose{"lamp", "bell-sunk", tideBellArmIdle}},
		{"", sim.EnemyIdle, true, []sim.Hazard{{VX: -640, Source: "tide_bell/strike", Age: 1}}, bellPose{"lamp", "bell-sunk", tideBellArmHit}},
	} {
		b.Move, b.Phase, b.Open = tc.move, tc.phase, tc.open
		if got := tideBellPose(b, tc.hazards); got != tc.want {
			t.Errorf("%q in phase %d, open %v, poses %+v, want %+v", tc.move, tc.phase, tc.open, got, tc.want)
		}
	}
}

// coastShots are the moments TestScreenshotsOfTheCoast looks for in a bot's run, each the first step it is seen.
var coastShots = []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}{
	{"room", func(run *sim.Run, z *zoneAnim) bool {
		return run.Location().Room == 0 && run.Location().ZoneSteps == 30
	}},
	{"ledges", func(run *sim.Run, z *zoneAnim) bool { return run.Room().Name == "Ledges" && len(run.Enemies()) > 1 }},
	{"sand-flea-windup", enemyIn("sand_flea", sim.EnemyWindup, 10)},
	{"sand-flea-attack", enemyIn("sand_flea", sim.EnemyAttack, 8)},
	{"rust-crab-guard-windup", enemyIn("rust_crab_guard", sim.EnemyWindup, 3)},
	{"rust-crab-guard-attack", enemyIn("rust_crab_guard", sim.EnemyAttack, 8)},
	{"scavenger-bird-windup", enemyIn("scavenger_bird", sim.EnemyWindup, 20)},
	{"scavenger-bird-attack", enemyIn("scavenger_bird", sim.EnemyAttack, 12)},
	{"sand-ray-move", enemyIn("sand_ray", sim.EnemyIdle, 30)},
	{"sand-ray-windup", enemyIn("sand_ray", sim.EnemyWindup, 40)},
	{"sand-ray-attack", enemyIn("sand_ray", sim.EnemyAttack, 10)},
	{"hurt", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.frames != nil && a.hurt == 3 && a.phase == sim.EnemyIdle })
	}},
	{"death", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.corpses, func(a enemyAnim) bool { return a.age == 12 })
	}},
	{"tide-bell-idle", bellIn("", sim.EnemyIdle, false, 40)},
	{"tide-bell-strike-windup", bellIn(content.MoveStrike, sim.EnemyWindup, false, 30)},
	{"tide-bell-strike", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Hazards(), func(h sim.Hazard) bool { return h.Source == "tide_bell/strike" && h.Age == 3 })
	}},
	{"tide-bell-echo-windup", bellIn(content.MoveEcho, sim.EnemyWindup, false, 8)},
	{"tide-bell-backflow-windup", bellIn(content.MoveBackflow, sim.EnemyWindup, false, 40)},
	{"tide-bell-sunk", bellIn("", sim.EnemyIdle, true, 30)},
}

func enemyIn(id string, phase sim.EnemyPhase, age int) func(*sim.Run, *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool { return e.ID == id && e.Phase == phase && e.Age == age })
	}
}

func bellIn(move string, phase sim.EnemyPhase, open bool, age int) func(*sim.Run, *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		if !ok || b.Behavior != content.BossTideBell || b.Open != open {
			return false
		}
		if open {
			return z.bell.moved == age
		}
		return b.Move == move && (move == "" || b.Phase == phase) && b.Age == age
	}
}

// TestScreenshotsOfTheCoast plays the skilled bot's run through the coast and saves the screen at a key moment of each enemy and of the Tide Bell, under the coast's dawn and dusk grades in turn, for review; nsgo test -target keeps the pictures.
func TestScreenshotsOfTheCoast(t *testing.T) {
	if testing.Short() {
		t.Skip("plays a bot's run")
	}
	cfg, err := playtest.ParseConfig(playtestYAML)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Runs.Count, cfg.Runs.MaxDuration = 1, 8*time.Minute
	res, err := playtest.Run(cfg, bots.NewSim, playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rec := res.Recordings[0]
	ilo, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	zones, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	run, err := sim.Start(content.Default(), rec.Seed)
	if err != nil {
		t.Fatal(err)
	}
	hero, z := newHeroAnim(ilo), newZoneAnim(zones)
	p := replay.NewPlayer(rec)
	viewport, _ := Project.Viewport()
	pal := newPalettes(run.Content())
	g := neutral
	taken := map[string]bool{}
	// next plays the run on to the first moment of a shot not yet taken, and returns its name, or "" once the coast is behind.
	next := func() string {
		for !p.Done() && run.State() == sim.Playing && run.Zone().ID == tideBellZone {
			p.Step()
			run.Step(sim.ReadInput(p))
			hero.step(run)
			z.step(run)
			for _, shot := range coastShots {
				if !taken[shot.name] && shot.at(run, z) {
					taken[shot.name] = true
					g = pal.gradeOfRun(run)
					return shot.name
				}
			}
		}
		return ""
	}
	// One app shows every shot, as a phone runs one app a test.
	var scope *core.Scope
	var frame *core.Signal[int]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope, frame = cx, core.NewSignal(cx, 0)
		return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, size core.Size) {
			_ = frame.Get()
			scale := viewport.Layout(size).ScaleX
			hero.tier = hero.art.tier(scale*cx.Env().PixelRatio(), false)
			z.tier, z.scale = tierIndex(scale*cx.Env().PixelRatio(), false), scale
			viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) { drawRun(d, run, virtual, g, hero, z) })
		}}
	}, nsgotest.Size(1280, 720))
	for {
		var name string
		done := make(chan struct{})
		scope.Post(func() {
			name = next()
			frame.Update(func(n int) int { return n + 1 })
			close(done)
		})
		app.Advance(time.Second)
		<-done
		if name == "" {
			break
		}
		app.Screenshot("coast/" + name)
	}
	var missed []string
	for _, shot := range coastShots {
		if !taken[shot.name] {
			missed = append(missed, shot.name)
		}
	}
	if len(missed) > 0 {
		t.Logf("the bot's run never shows %v", missed)
	}
}
