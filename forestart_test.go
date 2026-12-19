package main

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

func TestForestTilesPickTrunksVinesAndJoints(t *testing.T) {
	room := []string{
		"..=====.",
		"..v.T.v.",
		"..v.T...",
		"....T.T.",
		"########",
	}
	at := func(c, r int) byte {
		if r < 0 || r >= len(room) || c < 0 || c >= len(room[r]) {
			return content.GlyphGround
		}
		return room[r][c]
	}
	for _, tc := range []struct {
		name string
		got  string
		want string
	}{
		{"the trunk under the branch", wreckTile(at, 4, 1), "wreck-top"},
		{"the trunk on the ground", wreckTile(at, 4, 3), "wreck-foot"},
		{"a stump", wreckTile(at, 6, 3), "wreck-top"},
		{"the branch over the trunk", ledgeTile(at, 4, 0), "platform-joint"},
		{"a vine's top", vineTile(at, 2, 1), "vine-top"},
		{"a vine's end", vineTile(at, 2, 2), "vine-end"},
		{"a vine of one tile", vineTile(at, 6, 1), "vine-top"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s is %s, want %s", tc.name, tc.got, tc.want)
		}
	}
	if got := wreckTile(at, 4, 2); !slices.Contains(wreckTiles, got) {
		t.Errorf("the trunk between is %s, want one of %v", got, wreckTiles)
	}
	if got := ledgeTile(at, 3, 0); !slices.Contains(platformTiles, got) {
		t.Errorf("the branch is %s, want one of %v", got, platformTiles)
	}
}

func TestTheForestLevelDrawsItsGroveFromItsTilesAndItsHollowFromTheKit(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	run := zoneLevelRun(t, 3)
	z := newZoneAnim(art)
	if !z.forestArt(run) {
		t.Fatal("the rust forest draws its wreck trees in placeholders")
	}
	lv := run.Level()
	ts := float32(run.Room().TileSize)
	vw, vh := run.Content().Camera.Width, run.Content().Camera.Height
	for _, biome := range []string{"wreck-grove", "fungal-hollow"} {
		seg := lv.Segments[slices.IndexFunc(lv.Segments, func(s sim.Segment) bool {
			return s.Biome == biome && s.Kind == content.ChunkPath
		})]
		camX, camY := float32(seg.X0+2)*ts, run.Horizon()-vh
		d := &core.Drawing{}
		if !z.drawArtTiles(d, run, camX, camY, vw, vh) || len(z.sprites)+len(z.decorSprites) == 0 {
			t.Fatalf("the %s stretch draws no tiles from art", biome)
		}
		if kit := len(z.decorSprites) > 0; kit != (biome == "fungal-hollow") {
			t.Errorf("the %s stretch draws %d tiles of the kit", biome, len(z.decorSprites))
		}
		z.drawBackdrop(d, run, camX, camY, vw, vh)
		z.drawForeground(d, run, camX, camY, vw)
	}
}

func TestTheAmbusherLiesHiddenOpensItsEyeAndRises(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	e := sim.Enemy{ID: "ambusher", Behavior: content.BehaviorAmbush, Box: physics.Box{X: 400, Y: 300, W: 90, H: 110}, Facing: 1, SinceHit: -1, Hidden: true}
	a := z.newEnemyAnim(e)
	show := func(e sim.Enemy) (string, int) {
		a.step(e)
		c, i := a.pose()
		return c.Name, i
	}
	for range 30 {
		if c, i := show(e); c != clipHide || i != 0 {
			t.Fatalf("lying disguised it shows %s %d, want hide 1", c, i+1)
		}
	}
	a.cue(cueWake)
	if c, i := show(e); c != clipHide || i != 1 {
		t.Fatalf("the hero near, it shows %s %d, want hide 2", c, i+1)
	}
	e.Hidden, e.Phase, e.Age = false, sim.EnemyWindup, 0
	var seen []int
	for range sim.StepRate / 2 {
		c, i := show(e)
		if c == clipEmerge && !slices.Contains(seen, i) {
			seen = append(seen, i)
		}
		e.Age++
	}
	if !slices.Equal(seen, []int{0, 1, 2}) {
		t.Errorf("rising it shows frames %v of its emerge, want all 3 in turn", seen)
	}
	if c, _ := show(e); c != clipWindup {
		t.Errorf("risen it plays %s, want its windup", c)
	}
}

func TestTheVineMechHoldsTheHeroAndItsVinesTearAsItBreaksFree(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	for _, free := range []bool{true, false} {
		z := newZoneAnim(art)
		e := sim.Enemy{ID: "vine_mech", Behavior: content.BehaviorGrab, Box: physics.Box{X: 400, Y: 300, W: 110, H: 130}, Facing: 1, SinceHit: -1, Phase: sim.EnemyAttack}
		z.enemies = append(z.enemies, z.newEnemyAnim(e))
		a := &z.enemies[0]
		e.Holding = true
		for range 40 {
			a.step(e)
			if c, _ := a.pose(); c.Name != clipHold {
				t.Fatalf("holding the hero it plays %s, want hold", c.Name)
			}
		}
		e.Holding, e.Phase = false, sim.EnemyRecover
		a.step(e)
		if free {
			z.hear([]sim.Event{{Kind: sim.EventBreakFree, Source: "vine_mech/grab"}})
		}
		want := clipAttack
		if free {
			want = clipBreak
		}
		for range 20 {
			if c, _ := a.pose(); c.Name != want {
				t.Fatalf("let go (broken free %v) it plays %s, want %s", free, c.Name, want)
			}
			a.step(e)
		}
	}
}

func TestTheBroodOpensItsHatchesAsItCalls(t *testing.T) {
	art, err := loadZoneArt()
	if err != nil {
		t.Fatal(err)
	}
	z := newZoneAnim(art)
	brood := sim.Enemy{ID: "brood_mother", Behavior: content.BehaviorBrood, Box: physics.Box{X: 400, Y: 300, W: 180, H: 150}, Facing: 1, SinceHit: -1}
	z.enemies = append(z.enemies, z.newEnemyAnim(brood))
	a := &z.enemies[0]
	z.hear([]sim.Event{{Kind: sim.EventSummon, Source: "brood_mother", Target: "swarm_mech"}})
	var seen []int
	for range sim.StepRate {
		a.step(brood)
		if c, i := a.pose(); c.Name == clipSummon && !slices.Contains(seen, i) {
			seen = append(seen, i)
		}
	}
	if !slices.Equal(seen, []int{0, 1, 2}) {
		t.Errorf("calling it shows frames %v of its summon, want all 3 in turn", seen)
	}
	if c, _ := a.pose(); c.Name != clipMove {
		t.Errorf("its call over, it plays %s, want move", c.Name)
	}
}

func TestTheCanopyTakesThePoseOfItsMove(t *testing.T) {
	for _, tc := range []struct {
		name    string
		move    string
		phase   sim.EnemyPhase
		second  bool
		walking bool
		walked  int
		want    canopyPose
	}{
		{"idle", "", sim.EnemyIdle, false, false, 0, canopyPose{"roots", "trunk", "canopy"}},
		{"sweep windup", content.MoveSweep, sim.EnemyWindup, false, false, 0, canopyPose{"roots", "trunk", "canopy-sweep"}},
		{"scatter windup", content.MoveScatter, sim.EnemyWindup, false, false, 0, canopyPose{"roots", "trunk", "canopy-scatter"}},
		{"roots windup", content.MoveRoots, sim.EnemyWindup, false, false, 0, canopyPose{"roots-windup", "trunk", "canopy"}},
		{"split, standing", "", sim.EnemyIdle, true, false, 0, canopyPose{"roots", "trunk-split", ""}},
		{"split, walking", "", sim.EnemyIdle, true, true, 3, canopyPose{"roots-walk-01", "trunk-split", ""}},
		{"split, the other step", "", sim.EnemyIdle, true, true, canopyStride + 3, canopyPose{"roots-walk-02", "trunk-split", ""}},
		{"split, roots windup", content.MoveRoots, sim.EnemyWindup, true, false, 0, canopyPose{"roots-windup", "trunk-split", ""}},
	} {
		b := sim.Boss{Behavior: content.BossCanopy, Move: tc.move, Phase: tc.phase, Second: tc.second}
		if got := canopyPoseOf(b, tc.walking, tc.walked); got != tc.want {
			t.Errorf("%s poses %+v, want %+v", tc.name, got, tc.want)
		}
	}
	for _, tc := range []struct {
		aloft, second bool
		want          string
	}{{true, false, "crown"}, {false, false, "crown-droop"}, {true, true, "crown"}, {false, true, "crown-fallen"}} {
		if got := crownPose(sim.Enemy{Aloft: tc.aloft}, tc.second); got != tc.want {
			t.Errorf("the crown aloft %v, split %v, is %s, want %s", tc.aloft, tc.second, got, tc.want)
		}
	}
	for phase, want := range map[sim.EnemyPhase]string{sim.EnemyIdle: "claw", sim.EnemyWindup: "claw-windup", sim.EnemyAttack: "claw-swoop", sim.EnemyRecover: "claw"} {
		if got := clawPose(sim.Enemy{Phase: phase}); got != want {
			t.Errorf("a claw in phase %d is %s, want %s", phase, got, want)
		}
	}
}

// forestShots are the moments TestScreenshotsOfTheForest looks for in a bot's run, each the first step it is seen.
var forestShots = []struct {
	name string
	at   func(run *sim.Run, z *zoneAnim) bool
}{
	{"wreck-grove", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "wreck-grove") && run.Location().ZoneSteps > 300 && run.Location().ZoneSteps%300 == 0
	}},
	{"fungal-hollow", func(run *sim.Run, z *zoneAnim) bool {
		return heroIn(run, "fungal-hollow") && run.Location().ZoneSteps > 300 && run.Location().ZoneSteps%300 == 0
	}},
	{"sub-biomes-blend", func(run *sim.Run, z *zoneAnim) bool {
		k := biomeShare(run, "fungal-hollow", run.Hero().Box.X-640, 1280)
		return k > 0.4 && k < 0.6
	}},
	{"crowd", func(run *sim.Run, z *zoneAnim) bool { return len(run.Enemies()) >= 8 }},
	{"swarm-mech-windup", enemyIn("swarm_mech", sim.EnemyWindup, 10)},
	{"ambusher-hidden", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Enemies(), func(e sim.Enemy) bool {
			return e.ID == "ambusher" && e.Hidden && abs(e.Box.X-run.Hero().Box.X) < 500
		})
	}},
	{"ambusher-emerge", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.id == "ambusher" && a.emerge == 8 })
	}},
	{"ambusher-windup", enemyIn("ambusher", sim.EnemyWindup, 30)},
	{"spore-cap-windup", enemyIn("spore_cap", sim.EnemyWindup, 30)},
	{"spore-fog", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Fogs(), func(f sim.Fog) bool { return f.Left == 120 })
	}},
	{"vine-mech-windup", enemyIn("vine_mech", sim.EnemyWindup, 40)},
	{"vine-mech-hold", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.id == "vine_mech" && a.holding && a.age == 20 })
	}},
	{"vine-mech-break", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.id == "vine_mech" && a.playing() == clipBreak && a.age == 4 })
	}},
	{"brood-mother-windup", enemyIn("brood_mother", sim.EnemyWindup, 40)},
	{"brood-mother-summon", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.id == "brood_mother" && a.summon == 20 })
	}},
	{"hurt", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.enemies, func(a enemyAnim) bool { return a.frames != nil && a.hurt == 3 && a.phase == sim.EnemyIdle })
	}},
	{"death", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(z.corpses, func(a enemyAnim) bool { return a.age == 12 })
	}},
	{"canopy-idle", canopyIn("", sim.EnemyIdle, false, 40)},
	{"canopy-sweep-windup", canopyIn(content.MoveSweep, sim.EnemyWindup, false, 40)},
	{"canopy-sweep", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Hazards(), func(h sim.Hazard) bool { return h.Source == "canopy/sweep" && h.Age == 10 })
	}},
	{"canopy-droop", canopyIn(content.MoveSweep, sim.EnemyRecover, true, 30)},
	{"canopy-roots-windup", canopyIn(content.MoveRoots, sim.EnemyWindup, false, 40)},
	{"canopy-roots", func(run *sim.Run, z *zoneAnim) bool {
		return slices.ContainsFunc(run.Hazards(), func(h sim.Hazard) bool { return h.Source == "canopy/roots" && h.Age == 10 })
	}},
	{"canopy-scatter-windup", canopyIn(content.MoveScatter, sim.EnemyWindup, false, 50)},
	{"canopy-split", func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossCanopy && b.Second && z.canopy.walking && z.canopy.walked == 30
	}},
	{"canopy-claw-windup", enemyIn(canopyClaw, sim.EnemyWindup, 20)},
	{"canopy-claw-swoop", enemyIn(canopyClaw, sim.EnemyAttack, 6)},
	{"canopy-claw-fallen", func(run *sim.Run, z *zoneAnim) bool {
		return len(z.canopy.claws) == 1 && z.canopy.claws[0].down
	}},
	{"canopy-exposed", func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossCanopy && b.Second && b.Open && b.Age == 30
	}},
}

func canopyIn(move string, phase sim.EnemyPhase, open bool, age int) func(*sim.Run, *zoneAnim) bool {
	return func(run *sim.Run, z *zoneAnim) bool {
		b, ok := run.Boss()
		return ok && b.Behavior == content.BossCanopy && !b.Second && b.Open == open && b.Move == move && b.Phase == phase && b.Age == age
	}
}

// TestScreenshotsOfTheForest plays the skilled bot's run through the rust forest and saves the screen at a key moment of each enemy, the terrain and the Canopy, for review; nsgo test -target keeps the pictures.
func TestScreenshotsOfTheForest(t *testing.T) { screenshotZone(t, forestZone, forestShots) }
