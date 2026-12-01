package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

func TestTheGradeFollowsTheCardsFormula(t *testing.T) {
	c := core.RGB(0x8d8474)
	if got := neutral.of(c); got != c {
		t.Errorf("the neutral grade turns %08x into %08x, want it kept", uint32(c), uint32(got))
	}
	// Salt flats at noon: saturation 0.7, then multiply by white and add #2C2C2E.
	g := gradeOf(content.PaletteStop{Multiply: "#FFFFFF", Add: "#2C2C2E", Saturation: 0.7})
	l := 0.2126*0x8d + 0.7152*0x84 + 0.0722*0x74
	want := func(v, add float64) uint32 { return uint32(l + (v-l)*0.7 + add + 0.5) }
	wantC := core.RGB(want(0x8d, 0x2c)<<16 | want(0x84, 0x2c)<<8 | want(0x74, 0x2e))
	if got := g.of(c); got != wantC {
		t.Errorf("salt flats noon grades %08x to %08x, want %08x", uint32(c), uint32(got), uint32(wantC))
	}
	if _, _, _, a := g.of(core.RGBA(0x8d8474, 0.5)).Components(); a < 0.49 || a > 0.51 {
		t.Errorf("the grade changes alpha 0.5 to %v", a)
	}
	if got := g.of(core.RGB(0xffffff)); got != core.RGB(0xffffff) {
		t.Errorf("the grade turns white into %08x, want it clamped to white", uint32(got))
	}
}

func TestEachZonePassesFromItsFirstStopToItsLast(t *testing.T) {
	c := content.Default()
	p := newPalettes(c)
	for _, z := range c.Zones {
		stops := c.Palette(z.ID)
		first, last := gradeOf(stops[0]), gradeOf(stops[len(stops)-1])
		if got := p.at(z.ID, 0); got != first {
			t.Errorf("%s at day 0 is %+v, want its first stop %s", z.ID, got, stops[0].ID)
		}
		if got := p.at(z.ID, 1); got != last {
			t.Errorf("%s at day 1 is %+v, want its last stop %s", z.ID, got, stops[len(stops)-1].ID)
		}
	}
	// A quarter of the way between coast dawn and morning, the saturation is a quarter of the way from 0.85 to 0.95.
	if got := p.at("coast", 0.0625).sat; got < 0.874 || got > 0.876 {
		t.Errorf("coast at day 0.0625 has saturation %v, want 0.875", got)
	}
	if got := p.at("nowhere", 0.5); got != neutral {
		t.Errorf("a zone without stops grades %+v, want neutral", got)
	}
}

func TestADaysPassesAsAZonesRoomsAreCleared(t *testing.T) {
	route := []sim.Stop{{Zone: 0}, {Zone: 0}, {Zone: 0}, {Zone: 0}, {Zone: 0}, {Zone: 1}, {Zone: 1}, {Zone: 1}}
	for _, tc := range []struct {
		at   int
		want float32
	}{{0, 0}, {1, 0.25}, {4, 1}, {5, 0}, {6, 0.5}, {7, 1}} {
		if got := dayOf(route, tc.at); got != tc.want {
			t.Errorf("room %d is at day %v, want %v", tc.at, got, tc.want)
		}
	}
	if got := dayOf(route[:1], 0); got != 0 {
		t.Errorf("a zone of one room is at day %v, want 0", got)
	}
}

func TestTheGradeTintsTheWorldButNotTheHUD(t *testing.T) {
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	g := newPalettes(c).at("center", 1)
	d := &core.Drawing{}
	drawRun(d, run, core.Size{Width: 1920, Height: 1080}, g)
	// The world ends with the Restore of the camera, and the HUD follows it.
	end := 0
	for i, op := range d.Ops {
		if op.Kind == core.DrawRestore {
			end = i
		}
	}
	var world, hud []core.Color
	for i, op := range d.Ops {
		if op.Kind != core.DrawFillColor && op.Kind != core.DrawStrokeColor {
			continue
		}
		if i < end {
			world = append(world, op.Color)
		} else {
			hud = append(hud, op.Color)
		}
	}
	if len(world) == 0 || world[0] != g.of(colSky) {
		t.Fatalf("the sky is filled with %v, want the graded %08x", world, uint32(g.of(colSky)))
	}
	for _, col := range world {
		if col == colInk {
			t.Fatalf("the world draws the ungraded ink %08x", uint32(colInk))
		}
	}
	if len(hud) == 0 || hud[0] != colCloak {
		t.Fatalf("the HUD starts with %v, want the health bar's ungraded %08x", hud, uint32(colCloak))
	}
}

// TestScreenshotsOfEachZonesDawnAndDusk saves a run's first room under each zone's first and last stop, for review on placeholder art; nsgo test -target keeps the pictures.
func TestScreenshotsOfEachZonesDawnAndDusk(t *testing.T) {
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := newPalettes(c)
	viewport, _ := Project.Viewport()
	for _, z := range c.Zones {
		for _, day := range []struct {
			name string
			at   float32
		}{{"first", 0}, {"last", 1}} {
			name := z.ID + "-" + day.name
			t.Run(name, func(t *testing.T) {
				g := p.at(z.ID, day.at)
				app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
					return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, size core.Size) {
						viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) { drawRun(d, run, virtual, g) })
					}}
				}, nsgotest.Size(1280, 720))
				app.Screenshot("palettes/" + name)
			})
		}
	}
}

// BenchmarkDrawRunGraded measures a frame's drawing under a zone's grade, which the phone's 60 fps budget holds.
func BenchmarkDrawRunGraded(b *testing.B) {
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		b.Fatal(err)
	}
	g := newPalettes(c).at("center", 0.5)
	size := core.Size{Width: 1920, Height: 1080}
	for b.Loop() {
		drawRun(&core.Drawing{}, run, size, g)
	}
}

// BenchmarkGrade measures grading one color.
func BenchmarkGrade(b *testing.B) {
	g := newPalettes(content.Default()).at("center", 0.5)
	for b.Loop() {
		_ = g.of(colGround)
	}
}

// BenchmarkDrawACrowdedRoom measures a frame's drawing with a crowd in view, as the rust forest's swarms bring, which the phone's 60 fps budget holds.
func BenchmarkDrawACrowdedRoom(b *testing.B) {
	c := *content.Default()
	c.Room = &content.Room{Version: 1, Name: "Crowd", TileSize: 60, Tiles: "" +
		"#..............................#\n" +
		"#..............................#\n" +
		"#...vv....=====.......=====....#\n" +
		"#...vv.....v...........v.......#\n" +
		"#.P.f.a.f.a.f.a.f.a.f.a.f.a..E.#\n" +
		"#######T#########T#######T######\n" +
		"################################\n"}
	run, err := sim.New(&c)
	if err != nil {
		b.Fatal(err)
	}
	g := newPalettes(&c).at("rust_forest", 0.5)
	size := core.Size{Width: 1920, Height: 1080}
	b.ReportMetric(float64(len(run.Enemies())), "enemies")
	for b.Loop() {
		drawRun(&core.Drawing{}, run, size, g)
	}
}
