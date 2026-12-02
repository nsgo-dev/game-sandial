package main

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// of returns c graded by the cards' formula, keeping its alpha.
func (g grade) of(c core.Color) [3]float64 {
	r, gr, b, _ := c.Components()
	in := [3]float64{r, gr, b}
	l := 0.2126*in[0] + 0.7152*in[1] + 0.0722*in[2]
	var out [3]float64
	for i, v := range in {
		out[i] = min(max((l+(v-l)*float64(g.sat))*float64(g.mul[i])+float64(g.add[i]), 0), 1)
	}
	return out
}

// blended returns c as the blends of apply leave it: the saturation blend toward its luminance, then the multiply and the additive fill.
func (g grade) blended(c core.Color) [3]float64 {
	r, gr, b, _ := c.Components()
	in := [3]float64{r, gr, b}
	l := 0.3*in[0] + 0.59*in[1] + 0.11*in[2]
	s := float64(min(g.sat, 1))
	var out [3]float64
	for i, v := range in {
		out[i] = min((v*s+l*(1-s))*float64(g.mul[i])+float64(g.add[i]), 1)
	}
	return out
}

func TestTheGradesBlendsFollowTheCards(t *testing.T) {
	c := content.Default()
	base := []core.Color{colSky, colFar, colNear, colGround, colLedge, colInk, colCloak, colHealth, colRust, core.RGB(0xb5543c), core.RGB(0x6b7b4a)}
	for _, z := range c.Zones {
		for _, s := range c.Palette(z.ID) {
			g := gradeOf(s)
			for _, col := range base {
				want, got := g.of(col), g.blended(col)
				// The blend's luminance and a saturation above 1 move a channel by at most a few levels.
				for i := range 3 {
					if d := got[i] - want[i]; d > 0.035 || d < -0.035 {
						t.Errorf("%s turns %08x into %v by the blends, want the card's %v", s.ID, uint32(col), got, want)
						break
					}
				}
			}
		}
	}
}

func TestTheGradeDrawsOnlyTheBlendsItNeeds(t *testing.T) {
	d := &core.Drawing{}
	neutral.apply(d, 1920, 1080)
	for _, op := range d.Ops {
		if op.Kind == core.DrawFillColor {
			t.Fatalf("the neutral grade fills %08x, want nothing drawn", uint32(op.Color))
		}
	}
	d = &core.Drawing{}
	gradeOf(content.PaletteStop{Multiply: "#FFFFFF", Add: "#2C2C2E", Saturation: 0.7}).apply(d, 1920, 1080)
	var fills []core.Color
	for _, op := range d.Ops {
		if op.Kind == core.DrawFillColor {
			fills = append(fills, op.Color)
		}
	}
	if len(fills) != 2 || fills[0] != gradeGray || fills[1] != core.RGB(0x2c2c2e) {
		t.Errorf("salt flats noon fills %v, want the desaturating gray and the additive #2C2C2E", fills)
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
	drawRun(d, run, core.Size{Width: 1920, Height: 1080}, g, nil, nil)
	// The world ends with the Restore of the camera, the grade's blends follow it and the HUD follows them.
	end := 0
	for i, op := range d.Ops {
		if op.Kind == core.DrawRestore && end == 0 && i > 0 && d.Ops[i+1].Kind == core.DrawSave {
			end = i
		}
	}
	var first core.Color
	blends := 0
	for i, op := range d.Ops {
		switch {
		case op.Kind == core.DrawFillColor && first == 0:
			first = op.Color
		case op.Kind == core.DrawComposite && i < end:
			if op.Composite == core.CompositeMultiply || op.Composite == core.CompositeLighter {
				t.Fatalf("the world blends with %v before the grade", op.Composite)
			}
		case op.Kind == core.DrawComposite:
			blends++
		}
	}
	if first != colSky {
		t.Fatalf("the sky is filled with %08x, want the neutral %08x", uint32(first), uint32(colSky))
	}
	if blends == 0 {
		t.Fatal("no blend grades the world")
	}
	last := 0
	for i, op := range d.Ops {
		if op.Kind == core.DrawComposite {
			last = i
		}
	}
	for _, op := range d.Ops[last:] {
		if op.Kind == core.DrawRestore {
			break
		}
		if op.Kind == core.DrawFillColor && op.Color == colCloak {
			t.Fatal("the HUD is drawn before the grade ends")
		}
	}
	hud := slices.IndexFunc(d.Ops[last:], func(op core.DrawOp) bool { return op.Kind == core.DrawRestore })
	for _, op := range d.Ops[last+hud:] {
		if op.Kind == core.DrawFillColor {
			if op.Color != colCloak {
				t.Fatalf("the HUD starts with %08x, want the health bar's %08x", uint32(op.Color), uint32(colCloak))
			}
			break
		}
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
						viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) { drawRun(d, run, virtual, g, nil, nil) })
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
		drawRun(&core.Drawing{}, run, size, g, nil, nil)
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
		drawRun(&core.Drawing{}, run, size, g, nil, nil)
	}
}
