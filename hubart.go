package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// hubScene names the starting place's scene in data/scenes.yaml; its art lies under art/hub.
const hubScene = "hub"

// The starting place's own parts beside the tiles, props and scene: the memory keeper and Ilo asleep and waking.
const (
	partKeeper = "keeper"
	partSleep  = "ilo"
)

var hubParts = []string{partTiles, partProps, partScene, partKeeper, partSleep}

// hubFrames are the frames of the starting place every tier packs, by part.
var hubFrames = map[string][]string{
	partProps:  {"fire-01.png", "fire-02.png", "fire-03.png", "fire-04.png", "pack.png", "sundial.png"},
	partKeeper: {"idle-01.png", "idle-02.png", "idle-03.png", "idle-04.png"},
	partSleep:  {"asleep-01.png", "asleep-02.png", "wake-01.png", "wake-02.png", "wake-03.png"},
}

// How long each frame of the starting place's loops shows, in milliseconds, and the waking frames one by one.
const (
	fireMS   = 120
	keeperMS = 300
	asleepMS = 900
)

var wakeMS = []int{400, 300, 500}

// The art's measures in 4K pixels: how deep a standing piece sinks into the sand cap, Ilo's pivot on her sleeping canvas, and how far left of that canvas the pack she sleeps against stands.
const (
	sinkPx     = 8
	sleepPivX  = 52
	sleepPivY  = 183
	packLeftPx = 62
)

// sceneOf returns the scene run is drawn in: the starting place's while the hero is in it, a rest passage's in one, or its zone's.
func sceneOf(run *sim.Run) string {
	switch {
	case inHub(run):
		return hubScene
	case run.Location().Kind == sim.RoomPassage:
		return passageScene(run.Zone().ID)
	}
	return run.Zone().ID
}

// passageScene names the scene in data/scenes.yaml of the rest passage leaving zone; its art lies under art/passages.
func passageScene(zone string) string { return passagePrefix + zone }

// passagePrefix begins the name of every rest passage's scene.
const passagePrefix = "passage-"

// tilesOf returns the scene whose tiles run's room is drawn with: a rest passage walks on the ground of the zone it leaves.
func tilesOf(run *sim.Run) string {
	if inHub(run) {
		return hubScene
	}
	return run.Zone().ID
}

// inHub reports whether run's hero is in the starting place.
func inHub(run *sim.Run) bool {
	return run.Location().Kind == sim.RoomStart && run.Practising()
}

// sleep is Ilo asleep against her pack where a run in the starting place begins, until the player's first input wakes her.
type sleep struct {
	// asleep is that she sleeps; waking counts the steps of her waking, or 0 when she is not; age counts the steps she has slept; and let that the input has been let go since she fell asleep, so the press that closed the results does not wake her.
	asleep bool
	waking int
	age    int
	let    bool
}

// wakeSteps is how many steps her waking plays.
func wakeSteps() int {
	n := 0
	for _, ms := range wakeMS {
		n += msSteps(ms)
	}
	return n
}

// msSteps returns how many steps ms milliseconds last.
func msSteps(ms int) int { return max(1, ms*sim.StepRate/1000) }

// sleeping reports whether Ilo still sleeps or wakes in the starting place, which holds the hero still.
func (z *zoneAnim) sleeping() bool { return z != nil && z.sleep.holding() }

// holding reports whether she is still asleep or waking, which holds the hero still.
func (s *sleep) holding() bool { return s.asleep || s.waking > 0 }

// step moves her sleep on by one step: any new input wakes her, and the waking plays to its end.
func (s *sleep) step(in sim.Input) {
	switch {
	case s.asleep:
		s.age++
		switch {
		case in == (sim.Input{}):
			s.let = true
		case s.let:
			s.asleep, s.waking = false, 1
		}
	case s.waking > 0:
		if s.waking++; s.waking > wakeSteps() {
			s.waking = 0
		}
	}
}

// frame returns the name of her sleeping frame to draw.
func (s *sleep) frame() string {
	if s.asleep {
		return []string{"asleep-01.png", "asleep-02.png"}[s.age/msSteps(asleepMS)%2]
	}
	at := s.waking
	for i, ms := range wakeMS {
		if at -= msSteps(ms); at <= 0 || i == len(wakeMS)-1 {
			return []string{"wake-01.png", "wake-02.png", "wake-03.png"}[i]
		}
	}
	return "wake-03.png"
}

// stand draws the frame name of the starting place's part standing on the ground at x, sunk into the sand cap, mirrored when facing is -1.
func (z *zoneAnim) stand(d *core.Drawing, part, name string, x, ground float32, facing int) bool {
	t := z.atlas(hubScene, part)
	if t == nil {
		return false
	}
	fr, ok := t.atlas.Frames[name]
	if !ok {
		return false
	}
	z.drawSprite(d, t, fr, x, ground+sinkPx/2, fr.Width/t.density/2, fr.Height/t.density, facing, nil, false)
	return true
}

// drawStations draws the stations of run's room standing on their tiles, the fire and the keeper playing their loops, and the pack beside where Ilo wakes; without the art it draws code placeholders.
func (z *zoneAnim) drawStations(d *core.Drawing, run *sim.Run) {
	ms := run.Steps() * 1000 / sim.StepRate
	for _, s := range run.Stations() {
		x, ground := s.Tile.X+s.Tile.W/2, s.Tile.Bottom()
		var drawn bool
		switch s.Kind {
		case sim.StationFire:
			drawn = z.stand(d, partProps, []string{"fire-01.png", "fire-02.png", "fire-03.png", "fire-04.png"}[ms/fireMS%4], x, ground, 1)
		case sim.StationKeeper:
			drawn = z.stand(d, partKeeper, []string{"idle-01.png", "idle-02.png", "idle-03.png", "idle-04.png"}[ms/keeperMS%4], x, ground, 1)
		case sim.StationSundial:
			drawn = z.stand(d, partProps, "sundial.png", x, ground, 1)
		case sim.StationPack:
			drawn = z.drawPack(d, run, x, ground)
		}
		if !drawn {
			drawStationPlaceholder(d, s)
		}
	}
}

// drawPack draws the pack where Ilo sleeps against it, beside the start, or at its station's tile x when the room has no start beside it.
func (z *zoneAnim) drawPack(d *core.Drawing, run *sim.Run, x, ground float32) bool {
	t := z.atlas(hubScene, partProps)
	if t == nil {
		return false
	}
	fr, ok := t.atlas.Frames["pack.png"]
	if !ok {
		return false
	}
	if sx, sy, ok := run.Room().Find(content.GlyphStart); ok {
		ts := float32(run.Room().TileSize)
		feet := (float32(sx) + 0.5) * ts
		if float32(sy+1)*ts == ground {
			// The pack's left edge stands packLeftPx left of her canvas, whose pivot is at her feet.
			x = feet - (sleepPivX+packLeftPx)/2 + fr.Width/t.density/2
		}
	}
	z.drawSprite(d, t, fr, x, ground+sinkPx/2, fr.Width/t.density/2, fr.Height/t.density, 1, nil, false)
	return true
}

// drawSleeper draws Ilo asleep or waking at the hero's feet, and reports false when she is awake or the art is missing, for her usual frames to show.
func (z *zoneAnim) drawSleeper(d *core.Drawing, h sim.Hero) bool {
	if z == nil || !z.sleep.holding() {
		return false
	}
	t := z.atlas(hubScene, partSleep)
	if t == nil {
		return false
	}
	fr, ok := t.atlas.Frames[z.sleep.frame()]
	if !ok {
		return false
	}
	x, _ := h.Box.Center()
	z.drawSprite(d, t, fr, x, h.Box.Bottom(), sleepPivX/2, sleepPivY/2, 1, nil, false)
	return true
}

// drawStationPlaceholder draws a station as a code-drawn shape on its tile.
func drawStationPlaceholder(d *core.Drawing, s sim.Station) {
	t := s.Tile
	x, ground := t.X+t.W/2, t.Bottom()
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	switch s.Kind {
	case sim.StationFire:
		d.SetFillColor(colWood).BeginPath().Rect(x-t.W*0.4, ground-t.H*0.2, t.W*0.8, t.H*0.2).Fill().Stroke()
		d.SetFillColor(colHealth).BeginPath().MoveTo(x-t.W*0.3, ground-t.H*0.2).QuadTo(x, ground-t.H*1.1, x+t.W*0.3, ground-t.H*0.2).ClosePath().Fill().Stroke()
	case sim.StationKeeper:
		d.SetFillColor(colCloak).BeginPath().RoundRect(x-t.W*0.3, ground-t.H*1.9, t.W*0.6, t.H*1.9, 12).Fill().Stroke()
	case sim.StationSundial:
		d.SetFillColor(colSalt).BeginPath().Rect(x-t.W*0.15, ground-t.H, t.W*0.3, t.H).Fill().Stroke()
		d.BeginPath().Rect(x-t.W*0.4, ground-t.H*1.15, t.W*0.8, t.H*0.15).Fill().Stroke()
	default:
		d.SetFillColor(colWood).BeginPath().RoundRect(x-t.W*0.35, ground-t.H*0.8, t.W*0.7, t.H*0.8, 10).Fill().Stroke()
	}
}
