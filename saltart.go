package main

import (
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The salt flats' terrain is drawn from art/zones/salt_flats as its README lays it out: the crust and the water among the tiles, the pillars as props.
var saltTiles = []string{
	"crust-left", "crust", "crust-right", "crust-crack-1", "crust-crack-2", "crust-fall-01", "crust-fall-02", "crust-fall-03",
	"crust-gone-left", "crust-gone", "crust-gone-right", "water-left", "water", "water-2", "water-right",
}

// The pillar's looks share one canvas, stood by pillarFootX, pillarFootY in 4K pixels on the middle of the column's foot.
var pillarLooks = []string{"pillar", "pillar-damaged", "pillar-broken"}

const pillarFootX, pillarFootY = 110, 404

const (
	// mirrorDepth is how deep a pool shows a reflection, in tiles: the brine above the tile's ground.
	mirrorDepth = 0.7
	// mirrorAlpha is how faintly the water reflects the hero, and shadeAlpha a mirror shade living in its reflection.
	mirrorAlpha = 0.3
	shadeAlpha  = 0.35
	// mirrorReach is how far above a pool the hero is still reflected in it, in game points.
	mirrorReach = 240
)

// drawArtTerrain draws the room's terrain that is not among its tiles, the salt pillars, from the props of run's zone: whole, damaged after a laser's first hit, and shattered once they no longer stand. It reports whether the zone draws its terrain from art, its crust and water among the tiles.
func (z *zoneAnim) drawArtTerrain(d *core.Drawing, run *sim.Run) bool {
	t := z.atlas(run.Zone().ID, partProps)
	if t == nil || z.scene(run.Zone().ID) == nil {
		return false
	}
	if _, ok := t.atlas.Frames["pillar.png"]; !ok {
		return false
	}
	standing := run.Pillars()
	for _, box := range pillarColumns(run.Room()) {
		look := pillarLooks[2]
		if i := slices.IndexFunc(standing, func(p sim.Pillar) bool { return p.Box == box }); i >= 0 {
			look = pillarLooks[0]
			if p := standing[i]; p.Health < p.MaxHealth {
				look = pillarLooks[1]
			}
		}
		z.drawSprite(d, t, t.atlas.Frames[look+".png"], box.X+box.W/2, box.Bottom(), pillarFootX/2, pillarFootY/2, 1, nil, false)
	}
	return true
}

// pillarColumns returns the boxes of room's salt pillars, each a column of pillar tiles, as sim/ finds them.
func pillarColumns(room *content.Room) []physics.Box {
	rows := room.Rows()
	ts := float32(room.TileSize)
	var out []physics.Box
	for x := range len(rows[0]) {
		for y := 0; y < len(rows); y++ {
			if rows[y][x] != content.GlyphPillar {
				continue
			}
			end := y
			for end+1 < len(rows) && rows[end+1][x] == content.GlyphPillar {
				end++
			}
			out = append(out, physics.Box{X: float32(x) * ts, Y: float32(y) * ts, W: ts, H: float32(end-y+1) * ts})
			y = end
		}
	}
	return out
}

// drawReflections mirrors the hero, drawn by draw, in the brine of each pool of run it stands over, faintly, where the zone has the water's art.
func (z *zoneAnim) drawReflections(d *core.Drawing, run *sim.Run, draw func()) {
	t := z.atlas(run.Zone().ID, partTiles)
	if t == nil {
		return
	}
	if _, ok := t.atlas.Frames["water.png"]; !ok {
		return
	}
	hero := run.Hero().Box
	cx, _ := hero.Center()
	depth := float32(run.Room().TileSize) * mirrorDepth
	for _, w := range run.Waters() {
		if cx < w.X-hero.W || cx > w.Right()+hero.W || hero.Bottom() > w.Y+1 || hero.Bottom() < w.Y-mirrorReach {
			continue
		}
		d.Save()
		d.BeginPath().Rect(w.X, w.Y, w.W, depth).Clip()
		d.SetAlpha(mirrorAlpha)
		d.Translate(0, 2*w.Y).Scale(1, -1)
		draw()
		d.Restore()
	}
}
