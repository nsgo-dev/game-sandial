package content

import (
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// The moves the platformer controller lacks, which the run and the reach check share so that what the check finds reachable the hero can reach.

// Ledge returns where the hero of box, airborne from a jump and pushing toward dir, climbs to: standing on the top of the ledge in front of it, when that top lies between ledgeReach above its head and its feet and the room above the top and over the hero is open. ok is false when no ledge is in reach.
func (p *Player) Ledge(grid physics.TileGrid, box physics.Box, dir int) (x, y float32, ok bool) {
	if dir == 0 || grid == nil {
		return 0, 0, false
	}
	tw, th := grid.TileSize()
	cols, rows := grid.GridSize()
	front := box.Right() + 1
	if dir < 0 {
		front = box.X - 1
	}
	col := int(math.Floor(float64(front / tw)))
	if col < 0 || col >= cols {
		return 0, 0, false
	}
	floor := func(c, r int) bool {
		return r >= 0 && r < rows && grid.TileFlagsAt(c, r)&(physics.TileSolid|physics.TileOneWay) != 0
	}
	top := box.Y - float32(p.LedgeReach)
	for row := max(0, int(math.Floor(float64(top/th)))); row < rows; row++ {
		y = float32(row) * th
		if y >= box.Bottom() {
			break
		}
		// A ledge is the end of a floor: the tile on the hero's side of it, level with it, is open.
		if y < top || !floor(col, row) || floor(col, row-1) || floor(col-dir, row) {
			continue
		}
		x = float32(col)*tw + (tw-box.W)/2
		to := physics.Box{X: x, Y: y - box.H, W: box.W, H: box.H}
		// The hero rises in its own column to the ledge's height, then steps over onto it.
		lift := physics.Box{X: box.X, Y: to.Y, W: box.W, H: box.Bottom() - to.Y}
		if blocked(grid, to) || blocked(grid, lift) {
			return 0, 0, false
		}
		return x, to.Y, true
	}
	return 0, 0, false
}

// OnOneWay reports whether the hero of box stands on one-way tiles alone, which down and jump drop it through.
func OnOneWay(grid physics.TileGrid, box physics.Box) bool {
	if grid == nil {
		return false
	}
	tw, th := grid.TileSize()
	row := int(math.Floor(float64(box.Bottom()/th + 0.5)))
	oneWay := false
	for col := int(box.X / tw); float32(col)*tw < box.Right(); col++ {
		switch f := grid.TileFlagsAt(col, row); {
		case f&physics.TileSolid != 0:
			return false
		case f&physics.TileOneWay != 0:
			oneWay = true
		}
	}
	return oneWay
}

// blocked reports whether a solid tile overlaps box.
func blocked(grid physics.TileGrid, box physics.Box) bool {
	tw, th := grid.TileSize()
	cols, rows := grid.GridSize()
	x0, x1 := int(math.Floor(float64(box.X/tw))), int(math.Ceil(float64(box.Right()/tw)))-1
	y0, y1 := int(math.Floor(float64(box.Y/th))), int(math.Ceil(float64(box.Bottom()/th)))-1
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if x < 0 || x >= cols || y >= rows {
				return true
			}
			if y >= 0 && grid.TileFlagsAt(x, y)&physics.TileSolid != 0 {
				return true
			}
		}
	}
	return false
}
