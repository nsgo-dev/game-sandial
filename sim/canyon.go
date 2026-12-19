package sim

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Basket is what presentation and bots may see of a hanging basket: its floor, and the shaft it rides.
type Basket struct {
	Box, Shaft physics.Box
}

// basket is a hanging basket: a one-way floor riding its shaft from end to end, waiting at each.
type basket struct {
	plat  *physics.MovingPlatform
	shaft physics.Box
	// top and bottom are the highest and lowest its floor rides to; dir is the way it rides, -1 up and 1 down, and wait the steps left at an end.
	top, bottom float32
	dir, wait   int
}

// buildBaskets hangs a basket at the bottom of each of the room's shafts.
func (r *Run) buildBaskets(room *content.Room) {
	r.baskets, r.platforms = nil, nil
	for _, s := range room.Shafts() {
		x, w := float32(s.Col0)*r.tile, float32(s.Col1-s.Col0+1)*r.tile
		top, bottom := float32(s.Row0+1)*r.tile, float32(s.Row1+1)*r.tile
		plat := &physics.MovingPlatform{Body: physics.NewBoxBody(x, bottom, w, r.tile/4), OneWay: true}
		r.baskets = append(r.baskets, basket{
			plat: plat, top: top, bottom: bottom, dir: -1, wait: steps(r.content.Terrain.BasketPause),
			shaft: physics.Box{X: x, Y: float32(s.Row0) * r.tile, W: w, H: float32(s.Row1-s.Row0+1) * r.tile},
		})
		r.platforms = append(r.platforms, plat)
	}
}

// stepBaskets rides each basket a step along its shaft, or waits out its pause at an end, and turns the sundial's dial.
func (r *Run) stepBaskets() {
	r.turnDial()
	t := &r.content.Terrain
	for i := range r.baskets {
		b := &r.baskets[i]
		if b.wait > 0 {
			b.wait--
			b.plat.Move(0, 0)
			continue
		}
		y := b.plat.Body.Bounds().Y
		to := y + float32(b.dir)*t.BasketSpeed*float32(StepDuration.Seconds())
		if to <= b.top || to >= b.bottom {
			to = max(b.top, min(to, b.bottom))
			b.dir, b.wait = -b.dir, steps(t.BasketPause)
		}
		b.plat.Move(0, to-y)
	}
}

// Baskets returns the room's hanging baskets. The slice is new on every call.
func (r *Run) Baskets() []Basket {
	out := make([]Basket, len(r.baskets))
	for i, b := range r.baskets {
		out[i] = Basket{Box: b.plat.Body.Bounds(), Shaft: b.shaft}
	}
	return out
}

// free reports whether box overlaps no solid tile of grid.
func free(grid physics.TileGrid, box physics.Box) bool {
	tw, th := grid.TileSize()
	for y := int(math.Floor(float64(box.Y / th))); float32(y)*th < box.Bottom(); y++ {
		for x := int(math.Floor(float64(box.X / tw))); float32(x)*tw < box.Right(); x++ {
			if grid.TileFlagsAt(x, y)&physics.TileSolid != 0 {
				return false
			}
		}
	}
	return true
}

// unstick slides an enemy placed against a wall out of it, to the nearest open place along its floor within its own width.
func (r *Run) unstick(e *enemy) {
	b := e.body.Body
	box := b.Bounds()
	if free(r.grid, box) {
		return
	}
	for d := float32(1); d <= box.W; d++ {
		for _, dx := range []float32{-d, d} {
			if free(r.grid, box.Translated(dx, 0)) {
				b.Translate(dx, 0)
				return
			}
		}
	}
}

// idleSwoop flies a vulture toward reach beside and altitude above the hero, keeping out of solid ground, and starts its windup once it is there; it returns how far to slide this step.
func (e *enemy) idleSwoop(hero physics.Box, side int, step float32, ready bool) float32 {
	r := e.row
	b := e.body.Body
	box := b.Bounds()
	cx, cy := box.Center()
	hx, hy := hero.Center()
	e.facing = side
	ty := hero.Bottom() - float32(r.Altitude) - box.H
	// It hovers reach away on its side of the hero, or else on the other side, or else right above, wherever is open.
	tx := hx
	for _, x := range []float32{hx - float32(side)*float32(r.Reach), hx + float32(side)*float32(r.Reach)} {
		if e.grid == nil || free(e.grid, physics.Box{X: x - box.W/2, Y: ty, W: box.W, H: box.H}) {
			tx = x
			break
		}
	}
	if tx != hx {
		e.facing = sideOf(hx - tx)
	}
	dy := clampAbs(ty-box.Y, step)
	if e.grid != nil && !free(e.grid, box.Translated(0, dy)) {
		dy = 0
	}
	b.Translate(0, dy)
	if ready && abs(tx-cx) <= step*2 && abs(ty-box.Y) <= step*2 {
		// It aims through the middle of the hero and on along that line for zoneWidth.
		vx, vy := hx-cx, hy-cy
		l := float32(math.Hypot(float64(vx), float64(vy)))
		if l == 0 {
			vx, l = float32(e.facing), 1
		}
		e.lungeX, e.lungeY = vx/l, vy/l
		end := box.Translated(e.lungeX*float32(r.ZoneWidth), e.lungeY*float32(r.ZoneWidth))
		x0, y0 := min(box.X, end.X), min(box.Y, end.Y)
		e.startWindup(e.facing, physics.Box{X: x0, Y: y0, W: max(box.Right(), end.Right()) - x0, H: max(box.Bottom(), end.Bottom()) - y0})
		return 0
	}
	return clampAbs(tx-cx, step)
}

// idleWall creeps a worm along the inside of its wall toward the hero's height and starts its windup once the hero stands level with it and within reach of the wall.
func (e *enemy) idleWall(hero physics.Box, step float32, ready bool) {
	r := e.row
	b := e.body.Body
	box := b.Bounds()
	_, cy := box.Center()
	hx, hy := hero.Center()
	e.facing = e.wallDir
	if dy := clampAbs(hy-cy, step); dy != 0 && e.inWall(box.Translated(0, dy)) {
		b.Translate(0, dy)
		cy += dy
	}
	zh := float32(r.ZoneHeight)
	if ready && abs(hy-cy) <= zh/2 && (hx-e.face)*float32(e.wallDir) >= 0 && abs(hx-e.face) <= float32(r.Reach) {
		x := e.face
		if e.wallDir < 0 {
			x -= float32(r.ZoneWidth)
		}
		e.startWindup(e.wallDir, physics.Box{X: x, Y: cy - zh/2, W: float32(r.ZoneWidth), H: zh})
	}
}

// inWall reports whether box lies inside the worm's wall where it can burst out: all along it the column just behind its face is solid and the one in front of it open, inside the room.
func (e *enemy) inWall(box physics.Box) bool {
	if e.grid == nil {
		return true
	}
	tw, th := e.grid.TileSize()
	_, rows := e.grid.GridSize()
	behind := int(math.Floor(float64((e.face - float32(e.wallDir)*tw/2) / tw)))
	front := int(math.Floor(float64((e.face + float32(e.wallDir)*tw/2) / tw)))
	if box.Y < 0 || box.Bottom() > float32(rows)*th {
		return false
	}
	for y := int(math.Floor(float64(box.Y / th))); float32(y)*th < box.Bottom(); y++ {
		if e.grid.TileFlagsAt(behind, y)&physics.TileSolid == 0 || e.grid.TileFlagsAt(front, y)&physics.TileSolid != 0 {
			return false
		}
	}
	return true
}

// flying carries a swoop, a burst out of a wall or a ram one step of step along its attack, until it has covered its zone or, but for the worm leaving its wall, meets solid ground.
func (e *enemy) flying(grid physics.TileGrid, step float32) {
	r := e.row
	b := e.body.Body
	step = min(step, float32(r.ZoneWidth)-e.travel)
	var dx, dy float32
	switch r.Behavior {
	case content.BehaviorSwoop:
		dx, dy = e.lungeX*step, e.lungeY*step
	default:
		dx = float32(e.dir) * step
	}
	stop := false
	if r.Behavior == content.BehaviorWall {
		b.Translate(dx, dy)
	} else if free(grid, b.Bounds().Translated(dx, dy)) {
		b.Translate(dx, dy)
	} else {
		stop = true
	}
	if e.travel += step; stop || e.travel >= float32(r.ZoneWidth) {
		e.setPhase(EnemyRecover)
	}
}

// anchorWall sets a worm arriving at x on the row above floor into the wall nearest it along that row, facing out of it, its feet at floor.
func (r *Run) anchorWall(e *enemy, x, floor float32) {
	row := int(floor/r.tile) - 1
	col := int(x / r.tile)
	solid := func(c int) bool { return c < 0 || c >= r.cols || r.grid.TileFlagsAt(c, row)&physics.TileSolid != 0 }
	left, right := col, col
	for !solid(left) {
		left--
	}
	for !solid(right) {
		right++
	}
	b := e.body.Body
	w := b.Bounds().W
	if col-left <= right-col {
		e.face, e.wallDir, e.home = float32(left+1)*r.tile, 1, float32(left+1)*r.tile-w
	} else {
		e.face, e.wallDir, e.home = float32(right)*r.tile, -1, float32(right)*r.tile
	}
	e.facing = e.wallDir
	b.Translate(e.home-b.Bounds().X, 0)
}

// cutRope cuts a ram's rope, struck by source, so its basket falls.
func (r *Run) cutRope(e *enemy, source string) {
	e.cut, e.cutBy = true, source
	e.setPhase(EnemyIdle)
	e.body.Body.VY = 0
	r.events = append(r.events, Event{Kind: EventRopeCut, Source: source, Target: e.row.ID})
}

// stepFalling drops a basket whose rope is cut until it meets ground or a ledge, where it breaks.
func (r *Run) stepFalling(e *enemy) {
	b := e.body.Body
	secs := float32(StepDuration.Seconds())
	b.VY = min(b.VY+r.gravity*secs, r.maxFall)
	box := b.Bounds()
	dy := b.VY * secs
	cx, _ := box.Center()
	col := int(cx / r.tile)
	for row := int(box.Bottom() / r.tile); float32(row)*r.tile <= box.Bottom()+dy; row++ {
		if row >= r.rows || r.grid.TileFlagsAt(col, row)&(physics.TileSolid|physics.TileOneWay) != 0 {
			b.Translate(0, float32(row)*r.tile-box.Bottom())
			e.health, e.dead = 0, true
			r.defeat(e, e.cutBy)
			return
		}
	}
	b.Translate(0, dy)
}

// stepCaptain calls the captain's summons to its sides once none of its last call stand and its interval has passed.
func (r *Run) stepCaptain(e *enemy) {
	row := e.row
	for _, c := range e.called {
		if !c.dead {
			e.sinceCall = 0
			return
		}
	}
	if e.sinceCall++; e.sinceCall < steps(row.SummonInterval) {
		return
	}
	e.called, e.sinceCall = nil, 0
	r.call(e, row.SummonCount)
}

// call calls n of e's summons to its sides, standing on its floor, and adds them to those it called.
func (r *Run) call(e *enemy, n int) {
	row := e.row
	summon := r.content.Enemy(row.Summon)
	box := e.box()
	cx, _ := box.Center()
	floor := box.Bottom()
	for i := range n {
		side := float32(1 - 2*(i%2))
		x := cx + side*(box.W/2+float32(summon.Width)*(0.7+float32(i/2)))
		w, h := float32(summon.Width), float32(summon.Height)
		if !free(r.grid, physics.Box{X: x - w/2, Y: floor - h, W: w, H: h}) {
			x = cx
		}
		c := newEnemy(summon, x, floor, steps(summon.AttackInterval)/2)
		c.grid, c.spread, c.group = r.grid, spread(i, n), e.group
		if summon.Behavior == content.BehaviorSwarm {
			c.hop = r.climbHop()
		}
		r.unstick(c)
		e.called = append(e.called, c)
		r.enemies = append(r.enemies, c)
	}
	r.growFoes(n)
	r.events = append(r.events, Event{Kind: EventSummon, Source: row.ID, Target: summon.ID})
}
