package main

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// sundialArena returns a run standing in the sundial's arena: the route cut to the center's camp and boss, walked through.
func sundialArena(t *testing.T) *sim.Run {
	t.Helper()
	c := *content.Default()
	c.Zones = slices.Clone(c.Zones[4:])
	// The center is played as rooms, none of them before the camp.
	c.Zones[0].CombatRooms, c.Zones[0].EliteRooms, c.Zones[0].ShopRooms, c.Zones[0].Segments = 0, 0, 0, 0
	run, err := sim.Start(&c, 1)
	if err != nil {
		t.Fatal(err)
	}
	held := 0
	for range 60 * sim.StepRate {
		if run.Location().Kind == sim.RoomBoss {
			return run
		}
		in := sim.Input{MoveX: 1, Jump: held > 0}
		if held--; held < -20 && run.Hero().Grounded && wallAhead(run) {
			held = 18
		}
		run.Step(in)
	}
	t.Fatalf("the hero never reached the sundial, at %+v", run.Location())
	return nil
}

func TestTheSundialGradesTheScreenByItsHourBlendingFromTheLast(t *testing.T) {
	c := content.Default()
	row := c.Boss("giant_sundial")
	stop := func(i int) grade { return gradeOf(*c.PaletteStop(row.Grades[i])) }
	b := sim.Boss{ID: row.ID, Behavior: content.BossSundial, HourAge: hourBlend}
	for h := sim.HourDawn; h <= sim.HourDusk; h++ {
		b.Hour = h
		if got := sundialGrade(c, b); got != stop(int(h)) {
			t.Fatalf("the %v grade is %+v, want %s's %+v", h, got, row.Grades[h], stop(int(h)))
		}
	}
	b.Hour, b.HourAge = sim.HourNoon, hourBlend/2
	if got, want := sundialGrade(c, b), stop(0).lerp(stop(1), 0.5); got != want {
		t.Fatalf("halfway into noon the grade is %+v, want dawn's and noon's blended %+v", got, want)
	}
}

// TestScreenshotsOfTheSundialsHours saves the sundial's arena at each hour as it begins, figures showing, for review on placeholder art; nsgo test -target keeps the pictures.
func TestScreenshotsOfTheSundialsHours(t *testing.T) {
	run := sundialArena(t)
	for range 30 {
		run.Step(sim.Input{})
	}
	boss, ok := run.Boss()
	if !ok || boss.Behavior != content.BossSundial {
		t.Fatalf("the arena holds %+v, want the sundial", boss)
	}
	viewport, _ := Project.Viewport()
	for h := sim.HourDawn; h <= sim.HourDusk; h++ {
		t.Run(h.String(), func(t *testing.T) {
			b := boss
			b.Hour, b.HourAge = h, figureTime/3
			if h == sim.HourNoon {
				e := b.Emitter
				cx, cy := e.X+e.W/2, e.Y+e.H/2
				b.Platforms = []physics.Box{{X: cx - 90, Y: cy - 300, W: 180, H: 15}, {X: cx + 170, Y: cy + 150, W: 180, H: 15}, {X: cx - 350, Y: cy + 150, W: 180, H: 15}}
			}
			g := sundialGrade(run.Content(), b)
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, size core.Size) {
					viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) {
						// The hour's boss is drawn over the run, so the grade goes over both.
						drawRun(d, run, virtual, neutral, nil, nil)
						drawSundial(d, run, b, nil)
						g.apply(d, float32(virtual.Width), float32(virtual.Height))
					})
				}}
			}, nsgotest.Size(1280, 720))
			app.Screenshot("sundial/" + h.String())
		})
	}
	t.Run("ending", func(t *testing.T) {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, size core.Size) {
				viewport.Draw(d, size, func(d *core.Drawing, virtual core.Size) {
					drawRun(d, run, virtual, neutral, nil, nil)
					drawEnding(d, virtual)
				})
			}}
		}, nsgotest.Size(1280, 720))
		app.Screenshot("sundial/ending")
	})
}
