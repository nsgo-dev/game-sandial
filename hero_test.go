package main

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// iloFrames is where Ilo's 4K frames are.
const iloFrames = "art/characters/ilo/frames"

func TestTheAnimationTableMatchesIlosFrames(t *testing.T) {
	art, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(iloFrames, "*.png"))
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]bool{}
	for _, c := range art.clips {
		for i := range c.MS {
			name := c.frameName(i)
			listed[name] = true
			f, err := os.Open(filepath.Join(iloFrames, name))
			if err != nil {
				t.Errorf("%s has no file for frame %d: %v", c.Name, i+1, err)
				continue
			}
			cfg, err := png.DecodeConfig(f)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			if float32(cfg.Width) != c.Canvas[0] || float32(cfg.Height) != c.Canvas[1] {
				t.Errorf("%s is %d × %d, want the canvas %v of %s", name, cfg.Width, cfg.Height, c.Canvas, c.Name)
			}
		}
		if c.Pivot[0] < 0 || c.Pivot[0] > c.Canvas[0] || c.Pivot[1] < 0 || c.Pivot[1] > c.Canvas[1] {
			t.Errorf("%s's pivot %v is outside its canvas %v", c.Name, c.Pivot, c.Canvas)
		}
	}
	for _, f := range files {
		if !listed[filepath.Base(f)] {
			t.Errorf("%s is in no animation of data/%s", f, animationsFile)
		}
	}
	for id, prefix := range art.weapons {
		w := content.Default().Weapon(id)
		if w == nil {
			t.Fatalf("data/%s frames %s, which is no weapon", animationsFile, id)
		}
		clips := []string{prefix + "-up", prefix + "-down"}
		if s := weaponClip(prefix, w.Skill); s != "" {
			clips = append(clips, s)
		}
		if w.Skill == content.SkillPiercingArrow {
			clips = append(clips, prefix+"-charge")
		}
		for _, name := range clips {
			if art.clips[name] == nil {
				t.Errorf("%s has no animation %s", id, name)
			}
		}
	}
}

func TestTheTierMatchesTheScreen(t *testing.T) {
	art, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		pixels float32
		low    bool
		want   float32
	}{
		{0.4, false, 0.5},
		{0.67, false, 1},
		{1, false, 1},
		{1.33, false, 2},
		{3, false, 2},
		{1.33, true, 1},
		{0.5, true, 0.5},
	} {
		if got := art.tier(tc.pixels, tc.low).density; got != tc.want {
			t.Errorf("%v pixels a point (low %v) loads the tier of %v, want %v", tc.pixels, tc.low, got, tc.want)
		}
	}
}

func TestAClipPlaysItsFramesAndHolds(t *testing.T) {
	c := &clip{MS: []int{50, 50, 0, 100}}
	for _, tc := range []struct {
		age, released, frame int
		done                 bool
	}{
		{0, -1, 0, false}, {3, -1, 1, false}, {6, -1, 2, false}, {60, -1, 2, false},
		{60, 60, 3, false}, {66, 60, 3, true},
	} {
		if f, done := c.frameAt(tc.age, tc.released); f != tc.frame || done != tc.done {
			t.Errorf("at %d released at %d: frame %d done %v, want %d %v", tc.age, tc.released, f, done, tc.frame, tc.done)
		}
	}
	loop := &clip{MS: []int{100, 100}, Loop: true}
	if f, done := loop.frameAt(13, -1); f != 0 || done {
		t.Errorf("a loop 13 steps in shows frame %d done %v, want it back at 0", f, done)
	}
}

// heroRun starts a run of one flat room with the hero holding weapon.
func heroRun(t *testing.T, weapon string) (*sim.Run, *heroAnim) {
	t.Helper()
	c := *content.Default()
	c.Player.StartWeapon = weapon
	c.Room = &content.Room{Version: 1, Name: "Flat", TileSize: 60, Tiles: "" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#.P..........................E.#\n" +
		"################################\n"}
	run, err := sim.New(&c)
	if err != nil {
		t.Fatal(err)
	}
	art, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	a := newHeroAnim(art)
	// Let the hero settle on the floor.
	for range 30 {
		run.Step(sim.Input{})
		a.step(run)
	}
	return run, a
}

// played steps run by in for n steps and returns the animations played, in order, and the facings of the last.
func played(run *sim.Run, a *heroAnim, n int, in func(i int) sim.Input) []string {
	var names []string
	for i := range n {
		run.Step(in(i))
		a.step(run)
		c, _, _ := a.pose()
		if len(names) == 0 || names[len(names)-1] != c.Name {
			names = append(names, c.Name)
		}
	}
	return names
}

func TestEachStateOfTheHeroPlaysItsAnimation(t *testing.T) {
	run, a := heroRun(t, "dagger")
	if c, _, _ := a.pose(); c.Name != "idle" {
		t.Fatalf("standing plays %s, want idle", c.Name)
	}
	if got := played(run, a, 20, func(int) sim.Input { return sim.Input{MoveX: 1} }); !slices.Contains(got, "run") {
		t.Errorf("running plays %v, want run", got)
	}
	played(run, a, 30, func(int) sim.Input { return sim.Input{} })
	got := played(run, a, 90, func(i int) sim.Input { return sim.Input{Jump: i < 20} })
	if want := []string{"jump-takeoff", "jump-air", "jump-land", "idle"}; !slices.Equal(got, want) {
		t.Errorf("a jump plays %v, want %v", got, want)
	}
	got = played(run, a, 30, func(i int) sim.Input { return sim.Input{Dodge: i == 0} })
	if len(got) == 0 || got[0] != "dash" {
		t.Errorf("a dodge plays %v, want dash first", got)
	}
	played(run, a, 60, func(int) sim.Input { return sim.Input{} })
	got = played(run, a, 40, func(i int) sim.Input { return sim.Input{Attack: i == 0} })
	if len(got) == 0 || got[0] != "knife-attack1" {
		t.Errorf("an attack plays %v, want knife-attack1 first", got)
	}
	played(run, a, 60, func(int) sim.Input { return sim.Input{} })
	got = played(run, a, 40, func(i int) sim.Input { return sim.Input{MoveY: 1, Attack: i == 0} })
	if len(got) == 0 || got[0] != "knife-up" {
		t.Errorf("an up strike plays %v, want knife-up first", got)
	}
	played(run, a, 60, func(int) sim.Input { return sim.Input{} })
	got = played(run, a, 40, func(i int) sim.Input { return sim.Input{Jump: i < 15, MoveY: -1, Attack: i == 10} })
	if !slices.Contains(got, "knife-down") {
		t.Errorf("a down strike in the air plays %v, want knife-down", got)
	}
	played(run, a, 90, func(int) sim.Input { return sim.Input{} })
	got = played(run, a, 120, func(i int) sim.Input { return sim.Input{Skill: i == 0} })
	if len(got) < 2 || got[0] != "knife-boomerang" || got[len(got)-1] != "idle" {
		t.Errorf("the boomerang plays %v, want knife-boomerang back to idle", got)
	}
}

func TestTheHeroFacesWhereSheStrikes(t *testing.T) {
	run, a := heroRun(t, "dagger")
	// Run left, then strike while turning back right: the strike keeps facing left.
	played(run, a, 20, func(int) sim.Input { return sim.Input{MoveX: -1} })
	played(run, a, 6, func(i int) sim.Input { return sim.Input{MoveX: -1, Attack: i == 0} })
	if c, _, f := a.pose(); !strings.HasPrefix(c.Name, "knife-attack") || f != -1 {
		t.Errorf("striking left shows %s facing %d, want a knife attack facing -1", c.Name, f)
	}
}

func TestTheWeaponSkillsPlayTheirAnimations(t *testing.T) {
	for _, tc := range []struct {
		weapon string
		want   []string
	}{
		{"pole", []string{"pole-vault"}},
		{"longbow", []string{"bow-charge", "bow-release"}},
	} {
		run, a := heroRun(t, tc.weapon)
		got := played(run, a, 150, func(i int) sim.Input { return sim.Input{Skill: i == 0} })
		for _, w := range tc.want {
			if !slices.Contains(got, w) {
				t.Errorf("the %s's skill plays %v, want %s", tc.weapon, got, w)
			}
		}
		played(run, a, 60, func(int) sim.Input { return sim.Input{} })
		attack := strings.TrimSuffix(tc.want[0], "-vault")
		attack = strings.TrimSuffix(attack, "-charge") + "-attack"
		if got := played(run, a, 40, func(i int) sim.Input { return sim.Input{Attack: i == 0} }); len(got) == 0 || got[0] != attack {
			t.Errorf("the %s's attack plays %v, want %s first", tc.weapon, got, attack)
		}
	}
}

func TestTheLastWeaponsPlayTheirFrames(t *testing.T) {
	for _, tc := range []struct{ weapon, skill, attack string }{
		{"hammer", "hammer-slam", "hammer-attack"},
		{"chain", "chain-hook", "chain-attack"},
		{"gnomon_blade", "gnomon-echo", "gnomon-attack1"},
	} {
		run, a := heroRun(t, tc.weapon)
		if got := played(run, a, 150, func(i int) sim.Input { return sim.Input{Skill: i == 0} }); !slices.Contains(got, tc.skill) {
			t.Errorf("the %s's skill plays %v, want %s", tc.weapon, got, tc.skill)
		}
		played(run, a, 90, func(int) sim.Input { return sim.Input{} })
		if got := played(run, a, 60, func(i int) sim.Input { return sim.Input{Attack: i == 0} }); len(got) == 0 || got[0] != tc.attack {
			t.Errorf("the %s's attack plays %v, want %s first", tc.weapon, got, tc.attack)
		}
	}
}

func TestTheGnomonComboFinishesOnItsThirdSwing(t *testing.T) {
	var got []string
	for hit := 1; hit <= 4; hit++ {
		got = append(got, swingClip("gnomon", sim.Hero{Hit: hit}))
	}
	if want := []string{"gnomon-attack1", "gnomon-attack2", "gnomon-attack1", "gnomon-attack3"}; !slices.Equal(got, want) {
		t.Errorf("the gnomon combo plays %v, want %v", got, want)
	}
}

func TestADownStrikeThatLandsBounces(t *testing.T) {
	for _, weapon := range []string{"hammer", "chain", "gnomon_blade"} {
		c := *content.Default()
		c.Player.StartWeapon = weapon
		c.Room = &content.Room{Version: 1, Name: "Dummy", TileSize: 60, Tiles: "" +
			"#..............................#\n" +
			"#..............................#\n" +
			"#..............................#\n" +
			"#..............................#\n" +
			"#..............................#\n" +
			"#.P..D.......................E.#\n" +
			"################################\n"}
		run, err := sim.New(&c)
		if err != nil {
			t.Fatal(err)
		}
		art, err := loadIlo()
		if err != nil {
			t.Fatal(err)
		}
		a := newHeroAnim(art)
		played(run, a, 30, func(int) sim.Input { return sim.Input{} })
		dx, _ := run.Dummies()[0].Box.Center()
		bounced := false
		for i := range 4 * sim.StepRate {
			h := run.Hero()
			hx, _ := h.Box.Center()
			in := sim.Input{Jump: h.Grounded && i%30 == 0}
			switch {
			case hx < dx-8:
				in.MoveX = 1
			case hx > dx+8:
				in.MoveX = -1
			}
			if !h.Grounded && h.VY > 0 {
				in.MoveY, in.Attack = -1, i%4 == 0
			}
			run.Step(in)
			a.step(run)
			if c, _, _ := a.pose(); c.Name == art.weapons[weapon]+"-bounce" {
				bounced = true
				break
			}
		}
		if !bounced {
			t.Errorf("the %s's down strike on the dummy never played its bounce", weapon)
		}
	}
}

// TestScreenshotsOfIlo saves Ilo idle and mid-strike on the first room under coast dusk, for review; nsgo test -target keeps the pictures.
func TestScreenshotsOfIlo(t *testing.T) {
	viewport, _ := Project.Viewport()
	c := content.Default()
	g := newPalettes(c).at("coast", 1)
	for _, tc := range []struct {
		name string
		in   func(i int) sim.Input
		n    int
	}{
		{"idle", func(int) sim.Input { return sim.Input{} }, 10},
		{"strike", func(i int) sim.Input { return sim.Input{Attack: i == 0} }, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, a := heroRun(t, "dagger")
			played(run, a, tc.n, tc.in)
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, size core.Size) {
					layout := viewport.Layout(size)
					a.tier = a.art.tier(layout.ScaleX*worldZoom(&run.Content().Camera, layout, size)*cx.Env().PixelRatio(), false)
					viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) { drawRun(d, run, virtual, g, a, nil) })
				}}
			}, nsgotest.Size(1280, 720))
			app.Screenshot("ilo/" + tc.name)
		})
	}
}
