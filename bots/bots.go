// Package bots plays sim headless through the same input a player produces, for the playtest that checks the game's numbers.
package bots

import (
	"time"

	"github.com/nsgo-dev/game/pkg/replay"
	"github.com/nsgo-dev/game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/game/pkg/tooling/playtest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// NewSim is the playtest.SimFactory for playtest.yaml: one run of the embedded content, played by the bot through src, reporting to metrics.
func NewSim(_ uint64, src replay.ActionSource, metrics *playtest.Collector) (playtest.Sim, error) {
	run, err := sim.New(content.Default())
	if err != nil {
		return playtest.Sim{}, err
	}
	tile, _ := run.Grid().TileSize()
	exitX, exitY := run.Exit().Center()
	stats := &gamedebug.FrameStats{}
	started := false
	metrics.ConfigureSeries("hits_by_move", "Hits taken by enemy move", "hits", "sum", nil)

	observe := func() any {
		h := run.Hero()
		// The bot sees only what is on screen: the room's tiles, the hero and the exit.
		return playtest.ObservePlatformerGrid(run.Grid(), h.Box, h.VX, h.VY, h.Grounded, h.OnWall, exitX, exitY, nil, tile*1.5)
	}
	step := func(time.Duration) {
		src.Step()
		if !started {
			started = true
			metrics.StartTimer("clear_time")
		}
		wasGrounded := run.Hero().Grounded
		run.Step(sim.ReadInput(src))
		if h := run.Hero(); wasGrounded && !h.Grounded && h.VY < 0 {
			x, y := h.Box.Center()
			metrics.Event("jump", float64(x), float64(y), "")
		}
		h := run.Hero()
		x, y := h.Box.Center()
		for _, e := range run.Events() {
			metrics.Event(e.Kind.String(), float64(x), float64(y), e.Source)
			if e.Kind == sim.EventHurt && e.Source != "" {
				metrics.AddSeries("hits_by_move", e.Source, 1)
			}
		}
		// A fixed frame-time readout keeps repeated headless runs byte-identical.
		stats.Record(2400*time.Microsecond, 1800*time.Microsecond, 600*time.Microsecond)
		switch run.State() {
		case sim.Cleared:
			metrics.StopTimer("clear_time")
			metrics.Finish()
		case sim.Dead:
			metrics.Fail("killed by " + run.KilledBy())
		}
	}
	return playtest.Sim{Step: step, Observe: observe, FrameStats: stats}, nil
}
