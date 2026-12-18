package main

import (
	"fmt"
	"hash/fnv"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The canyon city's terrain is drawn from art/zones/canyon_city as its README lays it out: the rope bridges, the basket shafts and the ledges' fall and regrowth among the tiles, the baskets and the cliff dwellings as props.
const canyonZone = "canyon_city"

var canyonTiles = []string{
	"ground-top-tuft", "platform-fall-01", "platform-fall-02", "platform-fall-03", "platform-grow-01", "platform-grow-02",
	"bridge-left", "bridge", "bridge-right", "bridge-rail-left", "bridge-rail", "bridge-rail-right",
	"shaft-left", "shaft-right", "shaft-top-left", "shaft-top-right",
}

var (
	liftPieces    = []string{"lift-left", "lift-middle", "lift-right"}
	dwellingLooks = []string{"dwelling-door", "dwelling-balcony", "dwelling-niche"}
	canyonProps   = append(append([]string{"lift-hanger"}, liftPieces...), dwellingLooks...)
)

const (
	// liftFloor is how far below the top of a basket's pieces their floor lies, and liftRim the rim the hanger's ropes tie on to, in 4K pixels.
	liftFloor = 84
	liftRim   = 24
	// liftPulley is how far below the shaft's top the pulley's middle lies, and liftRing how far below the hanger's top its ring's, in 4K pixels.
	liftPulley = 57
	liftRing   = 12
	liftRope   = 6
	// A dwelling stands in a block of dwellingSize solid tiles beside open air, at most one in each dwellingSpan columns of a room.
	dwellingSize = 4
	dwellingSpan = 12
)

// dwelling is a cliff dwelling of a room: its look, and the middle of its foot in game points.
type dwelling struct {
	look string
	x, y float32
}

// canyonArt returns the props of run's zone where it draws its bridges and baskets from art, or nil.
func (z *zoneAnim) canyonArt(run *sim.Run) *atlasTier {
	t := z.atlas(run.Zone().ID, partProps)
	if t == nil {
		return nil
	}
	if _, ok := t.atlas.Frames["lift-hanger.png"]; !ok {
		return nil
	}
	return t
}

// drawCanyonArt draws what of the canyon city stands behind the play beyond its tiles: the dwellings carved into the walls and each basket's hanger with its rope up to the pulley. It reports whether the zone draws its bridges and baskets from art.
func (z *zoneAnim) drawCanyonArt(d *core.Drawing, run *sim.Run) bool {
	t := z.canyonArt(run)
	if t == nil {
		return false
	}
	for _, w := range z.roomDwellings(run.Room()) {
		fr := t.atlas.Frames[w.look+".png"]
		z.drawSprite(d, t, fr, w.x, w.y, fr.Width/t.density/2, fr.Height/t.density, 1, nil, false)
	}
	const k = 0.5
	tile := float32(run.Room().TileSize)
	hanger := t.atlas.Frames["lift-hanger.png"]
	hw, hh := hanger.Width/t.density, hanger.Height/t.density
	for _, b := range run.Baskets() {
		cx := b.Shaft.X + b.Shaft.W/2
		top := b.Box.Y - liftFloor*k + liftRim*k - hh
		d.SetStrokeColor(colInk).SetLineWidth(liftRope * k)
		d.BeginPath().MoveTo(cx, b.Shaft.Y+liftPulley*k).LineTo(cx, top+liftRing*k).Stroke()
		d.Save()
		d.Translate(cx, top).Scale(b.Shaft.W/(2*tile), 1)
		z.drawSprite(d, t, hanger, 0, 0, hw/2, 0, 1, nil, false)
		d.Restore()
	}
	return true
}

// drawLifts draws the baskets' pieces in front of the hero who rides in them.
func (z *zoneAnim) drawLifts(d *core.Drawing, run *sim.Run) {
	t := z.canyonArt(run)
	if t == nil {
		return
	}
	const k = 0.5
	tile := float32(run.Room().TileSize)
	for _, b := range run.Baskets() {
		cols := max(int(b.Box.W/tile+0.5), 1)
		for i := range cols {
			piece := liftPieces[1]
			switch {
			case i == 0:
				piece = liftPieces[0]
			case i == cols-1:
				piece = liftPieces[2]
			}
			z.drawSprite(d, t, t.atlas.Frames[piece+".png"], b.Box.X+float32(i)*tile, b.Box.Y-liftFloor*k, 0, 0, 1, nil, false)
		}
	}
}

// roomDwellings returns the dwellings of room, found once per room: blocks of solid tiles under more of it, open to the air on a side at their foot, picked by a hash of the place so that each room shows its own.
func (z *zoneAnim) roomDwellings(room *content.Room) []dwelling {
	if z.dwellingsOf == room {
		return z.dwellings
	}
	z.dwellingsOf, z.dwellings = room, z.dwellings[:0]
	rows := room.Rows()
	ts := float32(room.TileSize)
	solid := func(c, r int) bool {
		return r >= 0 && r < len(rows) && c >= 0 && c < len(rows[r]) && rows[r][c] == content.GlyphGround
	}
	open := func(c, r int) bool {
		return r >= 0 && r < len(rows) && c >= 0 && c < len(rows[r]) && !content.Floor(rows[r][c])
	}
	var taken []int
	for r := 1; r+dwellingSize <= len(rows); r++ {
		for c := 0; c+dwellingSize <= len(rows[r]); c++ {
			ok := open(c-1, r+dwellingSize-1) || open(c+dwellingSize, r+dwellingSize-1)
			for y := r - 1; ok && y < r+dwellingSize; y++ {
				for x := c; ok && x < c+dwellingSize; x++ {
					ok = solid(x, y)
				}
			}
			if !ok || slices.ContainsFunc(taken, func(t int) bool { return abs(float32(t-c)) < dwellingSpan }) {
				continue
			}
			h := fnv.New32a()
			fmt.Fprintf(h, "%s/%d/%d", room.Name, c, r)
			pick := h.Sum32()
			if pick%3 == 0 {
				continue
			}
			taken = append(taken, c)
			z.dwellings = append(z.dwellings, dwelling{
				look: dwellingLooks[pick>>4%uint32(len(dwellingLooks))],
				x:    (float32(c) + dwellingSize/2.0) * ts,
				y:    float32(r+dwellingSize) * ts,
			})
		}
	}
	return z.dwellings
}
