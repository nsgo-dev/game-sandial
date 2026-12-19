package main

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/bots"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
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
		for _, p := range e.Parts {
			listed[p+".png"] = true
		}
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
		// A zone of a kit alone keeps its enemies in placeholders until its own art is wired.
		if s := art.scenes[z.ID]; s == nil || s.KitOnly {
			continue
		}
		for _, id := range z.Enemies {
			// An enhanced enemy wears its parts over the frames of the enemy it enhances, once that one's zone has art of its own.
			if base, ok := strings.CutSuffix(id, content.EnhancedSuffix); ok {
				if s := art.scenes[zoneOfEnemy(c, base)]; art.framesOf(id) == nil && s != nil && !s.KitOnly {
					t.Errorf("%s's enhanced %s has no frames of %s in data/%s", z.ID, id, base, animationsFile)
				}
				continue
			}
			if art.enemies[id] == nil {
				t.Errorf("%s has a scene but its enemy %s has no frames in data/%s", z.ID, id, animationsFile)
			}
		}
	}
}

// zoneOfEnemy returns the zone that sends enemy id among its own, or "".
func zoneOfEnemy(c *content.Content, id string) string {
	for _, z := range c.Zones {
		if slices.Contains(z.Enemies, id) {
			return z.ID
		}
	}
	return ""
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
	if got := follow([]enemyAnim{a, b}, cur, ""); !slices.Equal(got, []int{0, -1}) {
		t.Errorf("the first flea stands at %v, want the first still standing and the second fallen", got)
	}
	cur[0].Box.X = 599
	if got := follow([]enemyAnim{a, b}, cur, ""); !slices.Equal(got, []int{-1, 0}) {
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

func TestTheShellBeastWearsItsShellUntilItBreaks(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	beast := sim.Enemy{ID: "salt_shell_beast", Box: physics.Box{X: 100, Y: 100, W: 150, H: 100}, Facing: 1, SinceHit: -1, Shell: 120, MaxShell: 120}
	a := z.newEnemyAnim(beast)
	show := func(e sim.Enemy) (string, int) {
		a.step(e)
		c, i := a.pose()
		return c.Name, i
	}
	beast.Box.X += 5
	if c, _ := show(beast); c != "shell-move" {
		t.Fatalf("shelled and moving it plays %s, want shell-move", c)
	}
	beast.SinceHit = 0
	if c, _ := show(beast); c != "shell-hurt" {
		t.Fatalf("hit on the shell it plays %s, want shell-hurt", c)
	}
	beast.Phase, beast.Age, beast.SinceHit = sim.EnemyWindup, 20, -1
	if c, i := show(beast); c != "shell-windup" || i != 1 {
		t.Fatalf("shelled and winding up it shows %s %d, want shell-windup 2", c, i+1)
	}
	beast.Shell, beast.Age = 0, 21
	if c, i := show(beast); c != clipWindup || i != 1 {
		t.Fatalf("its shell broken mid-windup it shows %s %d, want the plain windup 2", c, i+1)
	}
	if c := a.corpse().clip.Name; c != clipDeath {
		t.Errorf("beaten it plays %s, want death", c)
	}
}

func TestTheSentinelWatchesAboutStandingStill(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "salt_pillar_sentinel", Box: physics.Box{X: 100, Y: 100, W: 70, H: 170}, Facing: 1, SinceHit: -1}
	a := z.newEnemyAnim(e)
	seen := map[int]bool{}
	for range 2 * sim.StepRate {
		a.step(e)
		_, i := a.pose()
		seen[i] = true
	}
	if len(seen) != 4 {
		t.Errorf("standing two seconds it shows frames %v of its watch, want all 4", seen)
	}
}

func TestTheSurveyorTakesThePoseOfItsMove(t *testing.T) {
	b := sim.Boss{ID: "surveyor", Behavior: content.BossSurveyor}
	for _, tc := range []struct {
		move  string
		phase sim.EnemyPhase
		open  bool
		want  tripodPose
	}{
		{"", sim.EnemyIdle, false, tripodPose{"hub", "head", "emitter"}},
		{content.MoveScan, sim.EnemyWindup, false, tripodPose{"hub", "head-scan", "emitter-charge"}},
		{content.MoveScan, sim.EnemyAttack, false, tripodPose{"hub", "head-scan", "emitter-charge"}},
		{content.MoveTriangulate, sim.EnemyWindup, false, tripodPose{"hub-aim", "head", "emitter-triangulate"}},
		{content.MoveStomp, sim.EnemyWindup, false, tripodPose{"hub", "head", "emitter"}},
		{content.MoveStomp, sim.EnemyRecover, true, tripodPose{"hub", "head-kneel", "emitter"}},
	} {
		b.Move, b.Phase, b.Open = tc.move, tc.phase, tc.open
		if got := surveyorPose(b); got != tc.want {
			t.Errorf("%q in phase %d, open %v, poses %+v, want %+v", tc.move, tc.phase, tc.open, got, tc.want)
		}
	}
}

func TestTheSurveyorsKneesBowOutAndSplayAsItKneels(t *testing.T) {
	dist := func(x0, y0, x1, y1 float32) float32 { return float32(math.Hypot(float64(x1-x0), float64(y1-y0))) }
	for _, tc := range []struct {
		name           string
		hx, hy, ax, ay float32
		bow            int
		wantX          float32
	}{
		// In 4K pixels, y down from the hinges: the README's left leg standing and kneeling, and the middle leg standing.
		{"left standing", -176, 0, -420, 1145, -1, 0},
		{"left kneeling", -176, 0, -420, 665, -1, -730},
		{"middle standing", 0, 0, 0, 1145, 1, 0},
	} {
		kx, ky, s := knee(tc.hx, tc.hy, tc.ax, tc.ay, surveyorUpper, surveyorLower, tc.bow)
		if s != 1 {
			t.Errorf("%s: stretched by %v, want the struts at length", tc.name, s)
		}
		if u, l := dist(tc.hx, tc.hy, kx, ky), dist(kx, ky, tc.ax, tc.ay); abs(u-surveyorUpper) > 0.5 || abs(l-surveyorLower) > 0.5 {
			t.Errorf("%s: struts %v and %v long, want %d and %d", tc.name, u, l, surveyorUpper, surveyorLower)
		}
		if side := kx - (tc.hx+tc.ax)/2; side*float32(tc.bow) <= 0 {
			t.Errorf("%s: the knee at %v bows the wrong way", tc.name, kx)
		}
		if tc.wantX != 0 && abs(kx-tc.wantX) > 15 {
			t.Errorf("%s: the knee splays to %v, want about %v", tc.name, kx, tc.wantX)
		}
	}
	// A foot raised out of reach straightens the leg and stretches it.
	if _, _, s := knee(0, 0, 900, 900, surveyorUpper, surveyorLower, 1); s <= 1 {
		t.Errorf("out of reach the leg stretches by %v, want more than 1", s)
	}
}

func TestCrustCracksFallsAndLiesOpen(t *testing.T) {
	z := &zoneAnim{fell: []int{-1}}
	const ts, windup = 60, 42
	box := physics.Box{X: 120, Y: 600, W: 180, H: 60}
	draw := func(k sim.Crust) (base []string, over [][3]int) {
		add := func(name string, c, r int) bool { base = append(base, name); return true }
		z.addCrust(add, &over, []sim.Crust{k}, windup, ts, 3, 10, "")
		return base, over
	}
	if base, over := draw(sim.Crust{Box: box}); !slices.Equal(base, []string{"crust"}) || len(over) != 0 {
		t.Errorf("whole it draws %v under %v", base, over)
	}
	if _, over := draw(sim.Crust{Box: box, Cracking: true, Age: 5}); len(over) != 1 || over[0][0] != 0 {
		t.Errorf("early in its windup it lays %v over, want the first crack", over)
	}
	if _, over := draw(sim.Crust{Box: box, Cracking: true, Age: 30}); len(over) != 1 || over[0][0] != 1 {
		t.Errorf("late in its windup it lays %v over, want the second crack", over)
	}
	z.fell[0] = crustFall - 1
	if base, over := draw(sim.Crust{Box: box, Gone: true}); !slices.Equal(base, []string{"crust-gone"}) || len(over) != 1 || over[0][0] != 4 {
		t.Errorf("falling it draws %v under %v, want the open hollow under the last frame of the fall", base, over)
	}
	z.fell[0] = crustFall
	if _, over := draw(sim.Crust{Box: box, Gone: true}); len(over) != 0 {
		t.Errorf("fallen it still lays %v over", over)
	}
}

func TestPillarsStandWhereTheRoomPutsThem(t *testing.T) {
	room := content.Default().Layouts["surveyor"]
	cols := pillarColumns(room)
	if len(cols) != 4 {
		t.Fatalf("the surveyor's room has %d pillars, want 4", len(cols))
	}
	for _, b := range cols {
		if b.H != 3*float32(room.TileSize) {
			t.Errorf("a pillar is %v tall, want three tiles", b.H)
		}
	}
}

func TestTheCliffWormCracksItsWallAndBurstsFromItsFace(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	worm := sim.Enemy{ID: "cliff_worm", Box: physics.Box{X: 460, Y: 600, W: 140, H: 50}, Facing: 1, Wall: 1, Hidden: true, SinceHit: -1}
	a := z.newEnemyAnim(worm)
	if a.face != 600 {
		t.Fatalf("hidden in a wall it bursts rightward from, its face is at %v, want 600", a.face)
	}
	worm.Phase = sim.EnemyWindup
	a.step(worm)
	if c, _ := a.pose(); c.Name != clipWindup {
		t.Fatalf("winding up it plays %s", c.Name)
	}
	worm.Phase, worm.Hidden = sim.EnemyAttack, false
	for range 8 {
		worm.Box.X += 20
		a.step(worm)
	}
	if c, _ := a.pose(); c.Name != clipAttack || a.face != 600 {
		t.Errorf("out of its wall it plays %s from %v, want its attack from the face at 600", c.Name, a.face)
	}
	if !art.enemies["cliff_worm"].Fall || a.corpse().falling != true {
		t.Error("a worm beaten out of its wall does not drop to the ground")
	}
}

func TestACutBasketFallsAndBreaksWhereItLands(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	basket := sim.Enemy{ID: "runaway_gondola", Box: physics.Box{X: 400, Y: 300, W: 100, H: 70}, Facing: 1, SinceHit: -1, Rope: physics.Box{X: 448, Y: 60, W: 4, H: 240}}
	a := z.newEnemyAnim(basket)
	basket.Rope, basket.Cut, basket.SinceHit = physics.Box{}, true, 0
	for range 30 {
		basket.Box.Y += 10
		a.step(basket)
	}
	if c, i := a.pose(); c.Name != clipDeath || i != 1 {
		t.Fatalf("falling it shows %s %d, want death 2, held while it falls", c.Name, i+1)
	}
	body := a.corpse()
	if body.age != a.age || !body.falling {
		t.Fatalf("broken on landing its body starts its death anew at %d or stops falling: %v", body.age, body.falling)
	}
	body.cue(cueLand)
	body.age += 7
	if i, _ := body.clip.frameCued(body.age, body.cues); i != 3 {
		t.Errorf("landed it shows death %d, want the broken basket", i+1)
	}
}

func TestTheCaptainBlowsItsHornAsItCalls(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	captain := sim.Enemy{ID: "city_guard_captain", Box: physics.Box{X: 400, Y: 300, W: 100, H: 130}, Facing: 1, SinceHit: -1}
	a := z.newEnemyAnim(captain)
	a.summon = 0
	var seen []int
	for range 2 * sim.StepRate {
		a.step(captain)
		if c, i := a.pose(); c.Name == clipSummon && !slices.Contains(seen, i) {
			seen = append(seen, i)
		}
	}
	if !slices.Equal(seen, []int{0, 1, 2}) {
		t.Errorf("calling it shows frames %v of its summon, want all 3 in turn", seen)
	}
	a.step(captain)
	if c, _ := a.pose(); c.Name != clipMove {
		t.Errorf("its call over, it plays %s, want move", c.Name)
	}
}

func TestTheFloodgateTakesThePoseOfItsMove(t *testing.T) {
	frame := physics.Box{X: 660, Y: 120, W: 600, H: 840}
	rest := [2]physics.Box{{X: 552, Y: 498, W: 180, H: 108}, {X: 1188, Y: 498, W: 180, H: 108}}
	raised, down := physics.Box{X: 300, Y: 30, W: 180, H: 108}, physics.Box{X: 300, Y: 852, W: 180, H: 108}
	for _, tc := range []struct {
		name  string
		move  string
		phase sim.EnemyPhase
		open  bool
		arms  [2]physics.Box
		arm   int
		want  gatePose
	}{
		{"idle", "", sim.EnemyIdle, false, rest, 0, gatePose{"head", [2]string{"fist", "fist"}}},
		{"slam windup", content.MoveSlam, sim.EnemyWindup, false, [2]physics.Box{raised, rest[1]}, 0, gatePose{"head", [2]string{"fist-raised", "fist"}}},
		{"slam", content.MoveSlam, sim.EnemyWindup, false, [2]physics.Box{down, raised}, 1, gatePose{"head", [2]string{"fist-slam", "fist-raised"}}},
		{"stuck", content.MoveSlam, sim.EnemyRecover, true, [2]physics.Box{down, down}, 0, gatePose{"head-stuck", [2]string{"fist-slam", "fist-slam"}}},
		{"gates windup", content.MoveGates, sim.EnemyWindup, false, rest, 0, gatePose{"head-gates", [2]string{"fist", "fist"}}},
		{"gates", content.MoveGates, sim.EnemyAttack, false, rest, 0, gatePose{"head", [2]string{"fist", "fist"}}},
		{"summon windup", content.MoveSummon, sim.EnemyWindup, false, rest, 0, gatePose{"head-summon", [2]string{"fist-raised", "fist-raised"}}},
		{"clap windup", content.MoveClap, sim.EnemyWindup, false, [2]physics.Box{raised, raised}, 0, gatePose{"head", [2]string{"fist-raised", "fist-raised"}}},
		{"clap", content.MoveClap, sim.EnemyWindup, false, [2]physics.Box{down, down}, 0, gatePose{"head", [2]string{"fist-slam", "fist-slam"}}},
	} {
		b := sim.Boss{Behavior: content.BossFloodgate, Frame: frame, Move: tc.move, Phase: tc.phase, Open: tc.open, Arms: tc.arms, Arm: tc.arm}
		if got := floodgatePose(b); got != tc.want {
			t.Errorf("%s poses %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

func TestCliffDwellingsStandInTheWalls(t *testing.T) {
	room := content.Default().Layouts["canyon_dwellings"]
	z := &zoneAnim{}
	ws := z.roomDwellings(room)
	if len(ws) == 0 {
		t.Fatal("the dwellings room has no dwelling")
	}
	rows := room.Rows()
	ts := float32(room.TileSize)
	for _, w := range ws {
		c, r := int(w.x/ts)-dwellingSize/2, int(w.y/ts)-dwellingSize
		for y := r; y < r+dwellingSize; y++ {
			for x := c; x < c+dwellingSize; x++ {
				if rows[y][x] != content.GlyphGround {
					t.Errorf("a %s at %v, %v covers %q at %d, %d, not the wall", w.look, w.x, w.y, rows[y][x], x, y)
				}
			}
		}
	}
	if again := z.roomDwellings(room); !slices.Equal(again, ws) {
		t.Error("the dwellings move between frames")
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
func TestScreenshotsOfTheCoast(t *testing.T) { screenshotZone(t, tideBellZone, coastShots) }

// saltShots are the moments TestScreenshotsOfTheSaltFlats looks for in a bot's run, each the first step it is seen.
var saltShots = []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}{
	{"room", func(run *sim.Run, z *zoneAnim) bool { return run.Location().ZoneSteps == 30 }},
	{"saltworks", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "saltworks") && run.Location().ZoneSteps%300 == 0
	}},
	{"crust", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "crust") && run.Location().ZoneSteps > 600 && run.Location().ZoneSteps%300 == 0
	}},
	{"sub-biomes-blend", func(run *sim.Run, z *zoneAnim) bool {
		k := biomeShare(run, "saltworks", run.Hero().Box.X-640, 1280)
		return k > 0.4 && k < 0.6
	}},
	{"breakable-broken", func(run *sim.Run, z *zoneAnim) bool { return z.decor != nil && slices.Contains(z.decor.broken, true) }},
	{"foreground", func(run *sim.Run, z *zoneAnim) bool {
		return z.decor != nil && slices.ContainsFunc(z.decor.pieces, func(p placedPiece) bool {
			return p.piece.Kind == kindForeground && abs(p.x-run.Hero().Box.X) < 120
		})
	}},
	{"crust-cracking", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Crusts(), func(k sim.Crust) bool { return k.Cracking && k.Age == 30 })
	}},
	{"crust-falling", func(run *sim.Run, z *zoneAnim) bool { return slices.Contains(z.fell, 6) }},
	{"crust-open", func(run *sim.Run, z *zoneAnim) bool { return slices.Contains(z.fell, 60) }},
	{"salt-lizard-windup", enemyIn("salt_lizard", sim.EnemyWindup, 10)},
	{"salt-lizard-attack", enemyIn("salt_lizard", sim.EnemyAttack, 8)},
	{"survey-drone-windup", enemyIn("survey_drone", sim.EnemyWindup, 20)},
	{"survey-drone-attack", enemyIn("survey_drone", sim.EnemyAttack, 6)},
	{"salt-pillar-sentinel-windup", enemyIn("salt_pillar_sentinel", sim.EnemyWindup, 20)},
	{"salt-pillar-sentinel-attack", enemyIn("salt_pillar_sentinel", sim.EnemyAttack, 8)},
	{"mirror-shade-reflected", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool { return e.ID == "mirror_shade" && e.Reflected })
	}},
	{"mirror-shade-windup", enemyIn("mirror_shade", sim.EnemyWindup, 20)},
	{"mirror-shade-attack", enemyIn("mirror_shade", sim.EnemyAttack, 6)},
	{"salt-shell-beast-shell-windup", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.ID == "salt_shell_beast" && e.Shell > 0 && e.Phase == sim.EnemyWindup && e.Age == 20
		})
	}},
	{"salt-shell-beast-broken", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool { return e.ID == "salt_shell_beast" && e.Shell == 0 && e.Age == 10 })
	}},
	{"hurt", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.frames != nil && a.hurt == 3 && a.phase == sim.EnemyIdle })
	}},
	{"death", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.corpses, func(a enemyAnim) bool { return a.age == 12 })
	}},
	{"surveyor-idle", surveyorIn("", sim.EnemyIdle, false, 40)},
	{"surveyor-scan-windup", surveyorIn(content.MoveScan, sim.EnemyWindup, false, 50)},
	{"surveyor-scan", surveyorIn(content.MoveScan, sim.EnemyAttack, false, 40)},
	{"surveyor-triangulate-windup", surveyorIn(content.MoveTriangulate, sim.EnemyWindup, false, 40)},
	{"surveyor-stomp-windup", surveyorIn(content.MoveStomp, sim.EnemyWindup, false, 40)},
	{"surveyor-kneel", surveyorIn(content.MoveStomp, sim.EnemyRecover, true, 30)},
	{"pillar-damaged", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Pillars(), func(p sim.Pillar) bool { return p.Health < p.MaxHealth })
	}},
	{"pillar-shattered", func(run *sim.Run, z *zoneAnim) bool {
		return run.Location().Kind == sim.RoomBoss && len(run.Pillars()) < len(pillarColumns(run.Room()))
	}},
}

// heroIn reports whether the hero of run stands in a stretch of sub-biome biome of its level.
func heroIn(run *sim.Run, biome string) bool {
	lv := run.Level()
	if lv == nil {
		return false
	}
	h := run.Hero().Box
	return biomeAt(lv, int(h.X/60), int(h.Bottom()/60)-1) == biome
}

func surveyorIn(move string, phase sim.EnemyPhase, open bool, age int) func(*sim.Run, *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossSurveyor && b.Open == open && b.Move == move && b.Phase == phase && b.Age == age
	}
}

// TestScreenshotsOfTheSaltFlats plays the skilled bot's run through the salt flats and saves the screen at a key moment of each enemy, the terrain and the Surveyor, for review; nsgo test -target keeps the pictures.
func TestScreenshotsOfTheSaltFlats(t *testing.T) { screenshotZone(t, surveyorZone, saltShots) }

// canyonShots are the moments TestScreenshotsOfTheCanyon looks for in a bot's run, each the first step it is seen.
var canyonShots = []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}{
	{"room", func(run *sim.Run, z *zoneAnim) bool { return run.Location().ZoneSteps == 30 }},
	{"basket", func(run *sim.Run, z *zoneAnim) bool {
		h := run.Hero().Box
		return slices.ContainsFunc(run.Baskets(), func(b sim.Basket) bool {
			return h.X < b.Box.Right() && h.Right() > b.Box.X && abs(h.Bottom()-b.Box.Y) < 2
		})
	}},
	{"bridge", func(run *sim.Run, z *zoneAnim) bool {
		h := run.Hero().Box
		ts := float32(run.Room().TileSize)
		c, r := int((h.X+h.W/2)/ts), int(h.Bottom()/ts)
		rows := run.Room().Rows()
		return run.Hero().Grounded && r < len(rows) && rows[r][c] == content.GlyphBridge
	}},
	{"dwellings", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "dwellings") && run.Location().ZoneSteps > 600 && run.Location().ZoneSteps%300 == 0
	}},
	{"waterworks", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "waterworks") && run.Location().ZoneSteps%300 == 0
	}},
	{"sub-biomes-blend", func(run *sim.Run, z *zoneAnim) bool {
		k := biomeShare(run, "waterworks", run.Hero().Box.X-640, 1280)
		return k > 0.4 && k < 0.6
	}},
	{"breakable-broken", func(run *sim.Run, z *zoneAnim) bool { return z.decor != nil && slices.Contains(z.decor.broken, true) }},
	{"city-defense-mech-windup", enemyIn("city_defense_mech", sim.EnemyWindup, 30)},
	{"city-defense-mech-attack", enemyIn("city_defense_mech", sim.EnemyAttack, 8)},
	{"canyon-vulture-windup", enemyIn("canyon_vulture", sim.EnemyWindup, 20)},
	{"canyon-vulture-attack", enemyIn("canyon_vulture", sim.EnemyAttack, 6)},
	{"cliff-worm-move", enemyIn("cliff_worm", sim.EnemyIdle, 30)},
	{"cliff-worm-windup", enemyIn("cliff_worm", sim.EnemyWindup, 30)},
	{"cliff-worm-attack", enemyIn("cliff_worm", sim.EnemyAttack, 6)},
	{"cliff-worm-recover", enemyIn("cliff_worm", sim.EnemyRecover, 30)},
	{"runaway-gondola-windup", enemyIn("runaway_gondola", sim.EnemyWindup, 30)},
	{"runaway-gondola-attack", enemyIn("runaway_gondola", sim.EnemyAttack, 10)},
	{"runaway-gondola-cut", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool { return e.ID == "runaway_gondola" && e.Cut })
	}},
	{"city-guard-captain-windup", enemyIn("city_guard_captain", sim.EnemyWindup, 20)},
	{"city-guard-captain-summon", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.id == "city_guard_captain" && a.summon == 30 })
	}},
	{"hurt", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.frames != nil && a.hurt == 3 && a.phase == sim.EnemyIdle })
	}},
	{"death", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.corpses, func(a enemyAnim) bool { return a.age == 12 })
	}},
	{"floodgate-idle", floodgateIn("", sim.EnemyIdle, false, 40)},
	{"floodgate-slam-windup", floodgateIn(content.MoveSlam, sim.EnemyWindup, false, 40)},
	{"floodgate-slam", func(run *sim.Run, z *zoneAnim) bool {
		return slices.Contains(z.ledgeSince, 6) && slices.Contains(z.ledgeGone, true)
	}},
	{"floodgate-stuck", floodgateIn(content.MoveSlam, sim.EnemyRecover, true, 40)},
	{"floodgate-gates-windup", floodgateIn(content.MoveGates, sim.EnemyWindup, false, 60)},
	{"floodgate-gates", floodgateIn(content.MoveGates, sim.EnemyAttack, false, 30)},
	{"floodgate-summon-windup", floodgateIn(content.MoveSummon, sim.EnemyWindup, false, 50)},
	{"floodgate-clap-windup", floodgateIn(content.MoveClap, sim.EnemyWindup, false, 50)},
	{"floodgate-clap", func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossFloodgate && b.Move == content.MoveClap && b.Phase == sim.EnemyWindup && b.Age == 5 && b.Arms[0].Bottom() >= b.Frame.Bottom()-1
	}},
	{"floodgate-second-phase", func(run *sim.Run, z *zoneAnim) bool { return z.gate.phased == 4 }},
	{"ledge-growing", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.ledgeSince, func(k int) bool { return k == 4 }) && run.Location().Kind == sim.RoomBoss &&
			slices.ContainsFunc(z.ledgeGone, func(g bool) bool { return !g })
	}},
}

func floodgateIn(move string, phase sim.EnemyPhase, open bool, age int) func(*sim.Run, *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossFloodgate && b.Open == open && b.Move == move && b.Phase == phase && b.Age == age
	}
}

// TestScreenshotsOfTheCanyon plays the skilled bot's run through the canyon city and saves the screen at a key moment of each enemy, the terrain and the Floodgate, for review; nsgo test -target keeps the pictures.
func TestScreenshotsOfTheCanyon(t *testing.T) { screenshotZone(t, canyonZone, canyonShots) }

// screenshotZone plays the skilled bot's run and saves the screen at each of shots in zone, under the zone's grade at that moment.
func screenshotZone(t *testing.T, zone string, shots []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}) {
	if testing.Short() {
		t.Skip("plays a bot's run")
	}
	cfg, err := playtest.ParseConfig(playtestYAML)
	if err != nil {
		t.Fatal(err)
	}
	// Long enough for the bot to reach the salt flats' boss.
	cfg.Runs.Count, cfg.Runs.MaxDuration = 1, 20*time.Minute
	c := content.Default()
	i := slices.IndexFunc(c.Zones, func(z content.Zone) bool { return z.ID == zone })
	tries := 1
	if i >= 3 {
		// Long enough to reach the last zones, on the first of a few seeds whose run reaches the zone's boss.
		cfg.Runs.MaxDuration, tries = 45*time.Minute, 12
	}
	var rec *replay.Recording
	for try := range tries {
		cfg.Runs.SeedStart = uint64(1 + try)
		res, err := playtest.Run(cfg, bots.NewSim, playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if rec == nil {
			rec = res.Recordings[0]
		}
		if i >= 0 && slices.ContainsFunc(res.Report.Runs[0].Events, func(e playtest.Event) bool { return e.Kind == bots.EventBossReached && e.Tag == c.Zones[i].Boss }) {
			rec = res.Recordings[0]
			break
		}
	}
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
	reached := false
	// next plays the run on to the first moment in zone of a shot not yet taken, and returns its name, or "" once the zone is behind.
	next := func() string {
		for !p.Done() && run.State() == sim.Playing && (!reached || run.Zone().ID == zone) {
			p.Step()
			run.Step(sim.ReadInput(p))
			hero.step(run)
			z.step(run)
			if run.Zone().ID != zone {
				continue
			}
			reached = true
			for _, shot := range shots {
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
			layout := viewport.Layout(size)
			scale := layout.ScaleX * worldZoom(&run.Content().Camera, layout, size)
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
		app.Screenshot(zone + "/" + name)
	}
	var missed []string
	for _, shot := range shots {
		if !taken[shot.name] {
			missed = append(missed, shot.name)
		}
	}
	if len(missed) > 0 {
		t.Logf("the bot's run never shows %v", missed)
	}
}

// zoneLevelRun returns a run standing in the level of zone: the route cut to start there, walked out of the starting place.
func zoneLevelRun(t *testing.T, zone int) *sim.Run {
	t.Helper()
	c := *content.Default()
	c.Zones = slices.Clone(c.Zones[zone:])
	run, err := sim.Start(&c, 3)
	if err != nil {
		t.Fatal(err)
	}
	held := 0
	for range 60 * sim.StepRate {
		if run.Level() != nil {
			return run
		}
		in := sim.Input{MoveX: 1, Jump: held > 0}
		if held--; held < -20 && run.Hero().Grounded && wallAhead(run) {
			held = 18
		}
		run.Step(in)
	}
	t.Fatalf("the hero never reached the level of zone %d, at %+v", zone, run.Location())
	return nil
}

func TestTheCanyonLevelIsDressedByTheSubBiomeOfEachStretch(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	run := zoneLevelRun(t, 2)
	s := art.scenes[canyonZone]
	if s == nil || s.Decor == nil {
		t.Fatal("the canyon city has no decoration kit")
	}
	lv := run.Level()
	layout := layoutDecor(s.Decor, s, lv, float32(run.Room().TileSize), run.Content().Camera.Width)
	seen := map[string]int{}
	for _, p := range layout.pieces {
		if p.piece.Kind == kindLandmarks || p.piece.Kind == kindForeground {
			continue
		}
		b := biomeAt(lv, int(p.x/60), int(p.y/60)-1)
		if p.piece.Biome != "" && p.piece.Biome != b {
			t.Errorf("%s of %s stands in the %s stretch", p.piece.Name, p.piece.Biome, b)
		}
		seen[b+"/"+p.piece.Kind]++
	}
	for _, b := range []string{"dwellings", "waterworks"} {
		if seen[b+"/"+kindProps] == 0 || seen[b+"/"+kindBreakables] == 0 {
			t.Errorf("the %s stretch stands %v, want props and breakables", b, seen)
		}
	}
}

func TestTheForestLevelStandsItsKitsPiecesByTheSubBiomeOfEachStretch(t *testing.T) {
	testKitLevel(t, 3, "wreck-grove", "fungal-hollow")
}

func TestTheCenterLevelStandsItsKitsPiecesByTheSubBiomeOfEachStretch(t *testing.T) {
	testKitLevel(t, 4, "ring-ruins", "gear-halls")
}

// testKitLevel checks that the level of zone, numbered from 0, stands its kit's props and breakables by the sub-biome of each stretch of biomes, and landmarks and foreground pieces.
func testKitLevel(t *testing.T, zone int, biomes ...string) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	run := zoneLevelRun(t, zone)
	s := art.scenes[run.Zone().ID]
	if s == nil || s.Decor == nil {
		t.Fatalf("%s has no decoration kit", run.Zone().ID)
	}
	lv := run.Level()
	layout := layoutDecor(s.Decor, s, lv, float32(run.Room().TileSize), run.Content().Camera.Width)
	seen := map[string]int{}
	for _, p := range layout.pieces {
		b := biomeAt(lv, int(p.x/60), int(p.y/60)-1)
		if p.piece.Kind == kindLandmarks || p.piece.Kind == kindForeground {
			b = ""
		} else if p.piece.Biome != "" && p.piece.Biome != b {
			t.Errorf("%s of %s stands in the %s stretch", p.piece.Name, p.piece.Biome, b)
		}
		seen[b+"/"+p.piece.Kind]++
	}
	for _, b := range biomes {
		if seen[b+"/"+kindProps] == 0 || seen[b+"/"+kindBreakables] == 0 {
			t.Errorf("the %s stretch stands %v, want props and breakables", b, seen)
		}
	}
	if seen["/"+kindLandmarks] == 0 || seen["/"+kindForeground] == 0 {
		t.Errorf("the level of %s stands %v, want landmarks and foreground pieces", run.Zone().ID, seen)
	}
}

func TestAZoneOfAKitAloneDrawsTheKitsTilesInItsStretchOverPlaceholders(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	for _, zc := range []struct {
		zone        int
		plain, kits string
	}{{3, "wreck-grove", "fungal-hollow"}} {
		run := zoneLevelRun(t, zc.zone)
		z := newZoneAnim(art)
		lv := run.Level()
		ts := float32(run.Room().TileSize)
		vw, vh := run.Content().Camera.Width, run.Content().Camera.Height
		for _, biome := range []string{zc.plain, zc.kits} {
			seg := lv.Segments[slices.IndexFunc(lv.Segments, func(s sim.Segment) bool {
				return s.Biome == biome && s.Kind == content.ChunkPath
			})]
			camX, camY := float32(seg.X0+2)*ts, run.Horizon()-vh
			d := &core.Drawing{}
			if !z.drawArtTiles(d, run, camX, camY, vw, vh) {
				t.Fatalf("the %s stretch draws no tiles from the zone's art", biome)
			}
			if kit := len(z.decorSprites) > 0; kit != (biome == zc.kits) {
				t.Errorf("the %s stretch draws %d tiles of the kit", biome, len(z.decorSprites))
			}
			// Every tile the placeholders leave to the kit, the kit draws.
			c0, c1 := int(camX/ts), int((camX+vw)/ts)
			r0, r1 := int(camY/ts), int((camY+vh)/ts)
			left := 0
			for r := r0; r <= r1; r++ {
				for c := c0; c <= c1; c++ {
					if kitTile(run, lv, zc.kits, c, r) {
						left++
					}
				}
			}
			if biome == zc.kits && len(z.decorSprites) < left {
				t.Errorf("the %s stretch leaves %d tiles to the kit, which draws %d", biome, left, len(z.decorSprites))
			}
			z.drawBackdrop(d, run, camX, camY, vw, vh)
			z.drawForeground(d, run, camX, camY, vw)
		}
	}
}

// centerShots are the moments TestScreenshotsOfTheCenter looks for in a bot's run, each the first step it is seen.
var centerShots = []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}{
	{"ring-ruins", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "ring-ruins") && run.Location().ZoneSteps > 300 && run.Location().ZoneSteps%300 == 0
	}},
	{"gear-halls", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "gear-halls") && run.Location().ZoneSteps > 300 && run.Location().ZoneSteps%300 == 0
	}},
	{"sub-biomes-blend", func(run *sim.Run, z *zoneAnim) bool {
		k := biomeShare(run, "gear-halls", run.Hero().Box.X-640, 1280)
		return k > 0.4 && k < 0.6
	}},
	{"time-stalled-figure", func(run *sim.Run, z *zoneAnim) bool {
		return run.Level() != nil && slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.Behavior == content.BehaviorStalled && abs(e.Box.X-run.Hero().Box.X) < 400
		})
	}},
	{"gatekeeper", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.Behavior == content.BehaviorCopy && abs(e.Box.X-run.Hero().Box.X) < 400
		})
	}},
	{"breakable-broken", func(run *sim.Run, z *zoneAnim) bool { return z.decor != nil && slices.Contains(z.decor.broken, true) }},
	{"enhanced", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.Enhanced && !e.Hidden && abs(e.Box.X-run.Hero().Box.X) < 300
		})
	}},
	{"enhanced-windup", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.Enhanced && e.Phase == sim.EnemyWindup && abs(e.Box.X-run.Hero().Box.X) < 400
		})
	}},
	{"halo-burst", func(run *sim.Run, z *zoneAnim) bool { return len(z.halos) > 0 && z.halos[0].age == haloBurst/3 }},
	{"fountain", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.roomFountains(run.Room()), func(f fountain) bool { return abs(f.x-run.Hero().Box.X) < 200 })
	}},
	{"time-stalled-figure-windup", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool { return e.Behavior == content.BehaviorStalled && e.Phase == sim.EnemyWindup })
	}},
	{"sundial-dawn", sundialAt(func(b sim.Boss) bool { return b.Hour == sim.HourDawn && b.Move == "" && b.HourAge > 2*sim.StepRate })},
	{"sundial-figures", sundialAt(func(b sim.Boss) bool { return b.Hour > sim.HourDawn && b.HourAge == figureTime/3 })},
	{"sundial-gnomon-windup", sundialAt(func(b sim.Boss) bool { return b.Move == content.MoveGnomon && b.Phase == sim.EnemyWindup && b.Age > 30 })},
	{"sundial-sweep", sundialAt(func(b sim.Boss) bool {
		return b.Move == content.MoveGnomon && b.Phase == sim.EnemyAttack && b.Age == 20
	})},
	{"sundial-heart-open", sundialAt(func(b sim.Boss) bool { return b.Open && b.Age > 20 })},
	{"sundial-noon", sundialAt(func(b sim.Boss) bool { return b.Hour == sim.HourNoon && len(b.Platforms) > 0 && b.Move == "" })},
	{"sundial-light-windup", sundialAt(func(b sim.Boss) bool { return b.Move == content.MoveLight && b.Phase == sim.EnemyWindup && b.Age > 30 })},
	{"sundial-marks-windup", sundialAt(func(b sim.Boss) bool { return b.Move == content.MoveMarks && b.Phase == sim.EnemyWindup && b.Age > 30 })},
	{"sundial-marks", sundialAt(func(b sim.Boss) bool { return b.Move == content.MoveMarks && b.Phase == sim.EnemyAttack })},
	{"sundial-dusk", sundialAt(func(b sim.Boss) bool { return b.Hour == sim.HourDusk && b.Move == "" && b.HourAge > 2*sim.StepRate })},
	{"sundial-stop-windup", sundialAt(func(b sim.Boss) bool { return b.Move == content.MoveStop && b.Phase == sim.EnemyWindup && b.Age > 40 })},
}

// sundialAt returns a shot of the Great Sundial's fight, taken when it stands as at says.
func sundialAt(at func(b sim.Boss) bool) func(run *sim.Run, z *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossSundial && at(b)
	}
}

func init() {
	// A shot of the gatekeeper winding up each move it copies.
	for _, m := range copyMoves {
		centerShots = append(centerShots, struct {
			name string
			at   func(run *sim.Run, z *zoneAnim) bool
		}{"gatekeeper-" + m + "-windup", func(run *sim.Run, z *zoneAnim) bool {
			return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
				return e.Behavior == content.BehaviorCopy && e.Move == m && e.Phase == sim.EnemyWindup && e.Age > 8
			})
		}})
	}
}

func TestScreenshotsOfTheCenter(t *testing.T) { screenshotZone(t, centerZone, centerShots) }
