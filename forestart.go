package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The rust forest's terrain is drawn from art/zones/rust_forest as its README lays it out: the wreck trees' trunks, the joints that carry their branches and the vines hanging from them among the tiles, and the spore fog among the props.
const forestZone = "rust_forest"

var (
	forestTiles = []string{
		"platform-2", "platform-3", "platform-joint",
		"wreck-top", "wreck", "wreck-2", "wreck-3", "wreck-foot",
		"vine-top", "vine", "vine-2", "vine-end",
	}
	forestFogs = []string{"spore-fog-01", "spore-fog-02", "spore-fog-03"}
)

// Variants that join in any order, the plain one weighted to show most.
var (
	platformTiles = []string{"platform", "platform", "platform-2", "platform-3"}
	wreckTiles    = []string{"wreck", "wreck", "wreck-2", "wreck-3"}
	vineTiles     = []string{"vine", "vine-2"}
)

// kitStandIns are the tiles a decoration kit draws in place of a variant its zone's set has and it lacks.
var kitStandIns = map[string]string{"platform-2": "platform", "platform-3": "platform"}

// fogFrame is how long the spore fog shows each of its frames, in steps.
const fogFrame = 400 * sim.StepRate / 1000

// varyTile picks one of names for the tile at c, r by a hash of its place.
func varyTile(names []string, c, r int) string {
	h := uint32(c)*2654435761 ^ uint32(r)*40503
	h ^= h >> 13
	return names[h%uint32(len(names))]
}

// wreckTile returns the tile of a wreck tree's trunk at c, r, as at reports the room's glyphs: its cut top under a branch or open air, its foot on the ground, and the trunk between.
func wreckTile(at func(c, r int) byte, c, r int) string {
	switch {
	case at(c, r-1) != content.GlyphWreck:
		return "wreck-top"
	case at(c, r+1) == content.GlyphGround:
		return "wreck-foot"
	}
	return varyTile(wreckTiles, c, r)
}

// vineTile returns the tile of a vine at c, r, as at reports the room's glyphs: its top hanging from the branch, its end the lowest, and the strand between.
func vineTile(at func(c, r int) byte, c, r int) string {
	switch {
	case at(c, r-1) != content.GlyphVine:
		return "vine-top"
	case at(c, r+1) != content.GlyphVine:
		return "vine-end"
	}
	return varyTile(vineTiles, c, r)
}

// ledgeTile returns the tile of a ledge in the middle of its run at c, r: the joint over a wreck tree's trunk, which carries the branch on its collar, or the plank.
func ledgeTile(at func(c, r int) byte, c, r int) string {
	if at(c, r+1) == content.GlyphWreck {
		return "platform-joint"
	}
	return varyTile(platformTiles, c, r)
}

// forestArt reports whether run's zone draws its wreck trees and vines from its tiles.
func (z *zoneAnim) forestArt(run *sim.Run) bool {
	t := z.atlas(tilesOf(run), partTiles)
	if t == nil {
		return false
	}
	_, ok := t.atlas.Frames["wreck.png"]
	return ok
}

// drawSporeFog draws spore fog f drifting through its frames over its box, fading as it thins, step being the run's, and reports whether the art is there to draw it.
func (z *zoneAnim) drawSporeFog(d *core.Drawing, f sim.Fog, step int) bool {
	t := z.atlas(forestZone, partProps)
	if t == nil {
		return false
	}
	fr, ok := t.atlas.Frames[forestFogs[step/fogFrame%len(forestFogs)]+".png"]
	if !ok {
		return false
	}
	w, h := fr.Width/t.density, fr.Height/t.density
	d.Save()
	defer d.Restore()
	d.SetAlpha(min(1, float32(f.Left)/sim.StepRate))
	d.Translate(f.Box.X+f.Box.W/2, f.Box.Bottom()).Scale(f.Box.W/w, f.Box.W/w)
	z.drawSprite(d, t, fr, 0, 0, w/2, h, 1, nil, false)
	return true
}

// frontOf returns the edge of box that a faces.
func frontOf(a *enemyAnim, box physics.Box) float32 {
	if a.facing < 0 {
		return box.X
	}
	return box.Right()
}

// gripFar is far enough past a vine mech's front to take in all of it, in game points.
const gripFar = 4000

// clipBehind clips d to the side of box behind a's front, where a vine mech's body stands while its vines hold the hero.
func clipBehind(d *core.Drawing, a *enemyAnim, box physics.Box) {
	x := frontOf(a, box) - gripFar
	if a.facing < 0 {
		x = frontOf(a, box)
	}
	d.BeginPath().Rect(x, box.Y-gripFar, gripFar, 2*gripFar).Clip()
}

// drawGripArt draws the vines of each vine mech holding the hero over the hero, reaching from the mech's front to past the hero's middle, and reports whether it drew any.
func (z *zoneAnim) drawGripArt(d *core.Drawing, run *sim.Run) bool {
	if z == nil {
		return false
	}
	hero := run.Hero()
	if !hero.Grabbed {
		return false
	}
	hx, _ := hero.Box.Center()
	drew := false
	for i, e := range run.Enemies() {
		a := z.anim(i, e)
		if !e.Holding || a == nil || a.frames == nil || a.playing() != clipHold {
			continue
		}
		c, frame := a.pose()
		front := frontOf(a, e.Box)
		cx := e.Box.X + e.Box.W/2
		span := (c.Canvas[0]-c.Pivot[0])/2 - abs(front-cx)
		s := max(1, (abs(hx-front)+hero.Box.W/2)/max(span, 1))
		d.Save()
		x := front
		if a.facing < 0 {
			x -= gripFar
		}
		d.BeginPath().Rect(x, e.Box.Y-gripFar, gripFar, 2*gripFar).Clip()
		d.Translate(front, 0).Scale(s, 1).Translate(-front, 0)
		z.drawEnemyFrame(d, a, e.Box, false, c, frame, nil, e.SinceHit >= 0 && e.SinceHit < 4)
		d.Restore()
		drew = true
	}
	return drew
}

// wakeShare is how much farther than its reach a hidden ambusher opens its eye at the hero, just before it rises.
const wakeShare = 1.25

// wakeAmbushers opens the eye of each hidden ambusher the hero has come near.
func (z *zoneAnim) wakeAmbushers(run *sim.Run) {
	hx, hy := run.Hero().Box.Center()
	for i := range z.enemies {
		a := &z.enemies[i]
		if a.frames == nil || a.clip == nil || a.playing() != clipHide {
			continue
		}
		row := run.Content().Enemy(a.id)
		if row == nil {
			continue
		}
		ex, ey := a.box.Center()
		dx, dy := hx-ex, hy-ey
		if r := float32(row.Reach) * wakeShare; dx*dx+dy*dy <= r*r {
			a.cue(cueWake)
		}
	}
}
