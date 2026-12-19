package bots

import (
	"container/heap"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// A room taller than the view is climbed rather than walked: the bot plans a path over the tiles it can stand on, from the room's layout it has seen, to what it is after on another level, to the exit, or around the room to look for what is left.

// node is a tile the hero stands in, its feet on the tile below.
type node struct{ x, y int }

// The ways from one node to the next.
const (
	edgeWalk = iota
	edgeDrop
	edgeJump
	edgeRide
	// edgeFall drops through the one-way floor the hero stands on.
	edgeFall
)

type edge struct {
	to   node
	kind int
	cost int
}

// navMap is the graph of a room's nodes, built once per room.
type navMap struct {
	grid       physics.TileGrid
	cols, rows int
	tile       float32
	shafts     []physics.Box
	edges      map[node][]edge
	// air is that the hero jumps again in the air, which carries its plans higher.
	air bool
	// last is the path last planned and the nodes along it, from its start, which a plan to the same goal from a node along it takes up again; nearest keeps what near found for each tile.
	last      []edge
	lastNodes []node
	nearest   map[node]node
}

// lingerSteps is how long the bot waits where it last saw what it went after.
const lingerSteps = 4 * sim.StepRate

// giveUpSteps is how long the bot keeps heading for one corner of the room, where it last saw something or an enemy it climbs after without getting nearer, or waits there, before it looks elsewhere.
const giveUpSteps = 20 * sim.StepRate

// maxRise and maxReach bound the jumps the bot plans: up to three tiles up, and fewer across the higher it climbs; maxAirRise bounds those that jump again in the air, which cross a tile less for every tile they rise past maxRise.
const (
	maxRise    = 3
	maxReach   = 4
	maxAirRise = 6
)

func newNavMap(grid physics.TileGrid, baskets []sim.Basket, air bool) *navMap {
	tile, _ := grid.TileSize()
	cols, rows := grid.GridSize()
	m := &navMap{grid: grid, cols: cols, rows: rows, tile: tile, edges: map[node][]edge{}, air: air}
	for _, b := range baskets {
		m.shafts = append(m.shafts, b.Shaft)
	}
	for y := range rows {
		for x := range cols {
			if n := (node{x, y}); m.stand(n) {
				m.edges[n] = m.link(n)
			}
		}
	}
	return m
}

func (m *navMap) flags(x, y int) physics.TileFlags {
	if x < 0 || x >= m.cols || y >= m.rows {
		return physics.TileSolid
	}
	if y < 0 {
		return 0
	}
	return m.grid.TileFlagsAt(x, y)
}

func (m *navMap) solid(x, y int) bool { return m.flags(x, y)&physics.TileSolid != 0 }

// shaftAt returns the shaft whose column x and row y lie in, as its top and bottom rows, or false.
func (m *navMap) shaftAt(x, y int) (top, bottom int, ok bool) {
	for _, s := range m.shafts {
		c0, r0 := int(s.X/m.tile), int(s.Y/m.tile)
		c1, r1 := c0+int(s.W/m.tile)-1, r0+int(s.H/m.tile)-1
		if x >= c0 && x <= c1 && y >= r0 && y <= r1 {
			return r0, r1, true
		}
	}
	return 0, 0, false
}

// stand reports whether the hero may stand at n: two open tiles over ground, a ledge or a bridge, or at either end of a basket's shaft.
func (m *navMap) stand(n node) bool {
	if n.x < 0 || n.x >= m.cols || n.y < 1 || n.y >= m.rows || m.solid(n.x, n.y) || m.solid(n.x, n.y-1) {
		return false
	}
	if top, bottom, ok := m.shaftAt(n.x, n.y); ok {
		return n.y == top || n.y == bottom
	}
	return m.flags(n.x, n.y+1)&(physics.TileSolid|physics.TileOneWay) != 0
}

// clear reports whether the hero's two tiles could pass through every tile from column x0 to x1 and row y0 to y1.
func (m *navMap) clear(x0, x1, y0, y1 int) bool {
	for y := y0 - 1; y <= y1; y++ {
		for x := min(x0, x1); x <= max(x0, x1); x++ {
			if m.solid(x, y) {
				return false
			}
		}
	}
	return true
}

func (m *navMap) link(n node) []edge {
	var out []edge
	for _, d := range []int{-1, 1} {
		side := node{n.x + d, n.y}
		switch {
		case m.stand(side):
			out = append(out, edge{side, edgeWalk, 1})
		case !m.solid(side.x, side.y) && !m.solid(side.x, side.y-1):
			// Off the edge it falls to the first floor below.
			for y := n.y + 1; y < m.rows; y++ {
				if m.solid(side.x, y) {
					break
				}
				if f := (node{side.x, y}); m.stand(f) {
					out = append(out, edge{f, edgeDrop, 1 + (y-n.y)/2})
					break
				}
			}
		}
	}
	if m.flags(n.x, n.y+1) == physics.TileOneWay {
		// Through a one-way floor it falls to the first floor below.
		for y := n.y + 1; y < m.rows; y++ {
			if m.solid(n.x, y) {
				break
			}
			if f := (node{n.x, y}); m.stand(f) {
				out = append(out, edge{f, edgeFall, 2 + (y-n.y)/2})
				break
			}
		}
	}
	top := maxRise
	if m.air {
		top = maxAirRise
	}
	for rise := 0; rise <= top; rise++ {
		reach, cost := maxReach-rise, 2+rise
		if rise > maxRise {
			// The jump in the air rises further but carries the hero less far across.
			reach, cost = maxReach-maxRise-(rise-maxRise)/2, 4+rise
		}
		for dx := -reach; dx <= reach; dx++ {
			if rise == 0 && abs32(dx) < 2 {
				// A step to the side is a walk or a drop.
				continue
			}
			to := node{n.x + dx, n.y - rise}
			if !m.stand(to) || !m.clear(n.x, to.x, to.y-1, n.y) && !m.arc(n, to, top) {
				continue
			}
			if _, _, shaft := m.shaftAt(to.x, to.y); shaft {
				continue
			}
			out = append(out, edge{to, edgeJump, cost + abs32(dx)})
		}
	}
	if top, bottom, ok := m.shaftAt(n.x, n.y); ok {
		other := node{n.x, top}
		if n.y == top {
			other.y = bottom
		}
		out = append(out, edge{other, edgeRide, 4 + bottom - top})
	}
	return out
}

// arc reports whether a jump from a to b clears what stands between them by rising a tile above the higher of the two, or to it when that is as high as the jump goes: the hero's two tiles pass up a's column, across at the top and down b's.
func (m *navMap) arc(a, b node, top int) bool {
	apex := min(a.y, b.y) - 1
	if a.y-apex > top {
		apex++
	}
	return m.clear(a.x, a.x, apex, a.y) && m.clear(a.x, b.x, apex, apex) && m.clear(b.x, b.x, apex, b.y)
}

// pitReach is how many tiles ahead walled looks for the wall of a pit.
const pitReach = 10

// walled reports whether a wall stands within pitReach tiles toward dir of column x on row y, before the floor under row y ends, and returns its column and the row of the floor on top of it.
func (m *navMap) walled(x, y, dir int) (col, top int, ok bool) {
	for c := x + dir; abs32(c-x) <= pitReach; c += dir {
		if m.solid(c, y) {
			top = y
			for top > 0 && m.solid(c, top-1) {
				top--
			}
			return c, top, true
		}
		if m.flags(c, y+1)&(physics.TileSolid|physics.TileOneWay) == 0 {
			return 0, 0, false
		}
	}
	return 0, 0, false
}

func abs32(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// at returns the node the hero of box stands in: the tile under its middle, or else under the edge of it that stands on the floor; ok is false off every node, such as riding a basket between the ends of its shaft.
func (m *navMap) at(box physics.Box) (n node, ok bool) {
	cx, _ := box.Center()
	y := int(box.Bottom()/m.tile+0.5) - 1
	for _, x := range []float32{cx, box.X + 1, box.Right() - 1} {
		n = node{int(x / m.tile), y}
		if _, ok = m.edges[n]; ok {
			return n, true
		}
	}
	return node{int(cx / m.tile), y}, false
}

// near returns the node nearest the point x, y that the hero may stand at, weighing height more, or false when the room has none.
func (m *navMap) near(x, y float32) (node, bool) {
	tx, ty := int(x/m.tile), int(y/m.tile)
	if n, ok := m.nearest[node{tx, ty}]; ok {
		return n, true
	}
	best, found := node{}, false
	score := 0
	for n := range m.edges {
		s := abs32(n.x-tx) + 3*abs32(n.y-ty)
		if !found || s < score || s == score && (n.y < best.y || n.y == best.y && n.x < best.x) {
			best, score, found = n, s, true
		}
	}
	if found {
		if m.nearest == nil {
			m.nearest = map[node]node{}
		}
		m.nearest[node{tx, ty}] = best
	}
	return best, found
}

// path returns the cheapest path from a to b, a first, or nil when there is none. Ties go to the node first in reading order, so a plan replays exactly. A path to the goal last planned for, from a node along it, is the rest of that path, which saves planning across a level every step.
func (m *navMap) path(a, b node) []edge {
	if n := len(m.lastNodes); n > 0 && m.lastNodes[n-1] == b {
		if i := slices.Index(m.lastNodes, a); i >= 0 {
			return m.last[i:]
		}
	}
	p := m.plan(a, b)
	m.last, m.lastNodes = p, nil
	if p != nil {
		m.lastNodes = append(m.lastNodes, a)
		for _, e := range p {
			m.lastNodes = append(m.lastNodes, e.to)
		}
	}
	return p
}

// plan is path without taking up the path last planned.
func (m *navMap) plan(a, b node) []edge {
	type entry struct {
		cost int
		from node
		via  edge
	}
	seen := map[node]entry{a: {}}
	done := map[node]bool{}
	q := &nodeQueue{{a, 0}}
	for q.Len() > 0 {
		cur := heap.Pop(q).(queued)
		if done[cur.n] {
			continue
		}
		done[cur.n] = true
		if cur.n == b {
			var out []edge
			for n := b; n != a; n = seen[n].from {
				out = append(out, seen[n].via)
			}
			slices.Reverse(out)
			return out
		}
		for _, e := range m.edges[cur.n] {
			c := cur.cost + e.cost
			if old, ok := seen[e.to]; !done[e.to] && (!ok || c < old.cost) {
				seen[e.to] = entry{cost: c, from: cur.n, via: e}
				heap.Push(q, queued{e.to, c})
			}
		}
	}
	return nil
}

type queued struct {
	n    node
	cost int
}

// nodeQueue is a heap of nodes by cost, then reading order.
type nodeQueue []queued

func (q nodeQueue) Len() int { return len(q) }
func (q nodeQueue) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.cost != b.cost {
		return a.cost < b.cost
	}
	if a.n.y != b.n.y {
		return a.n.y < b.n.y
	}
	return a.n.x < b.n.x
}
func (q nodeQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *nodeQueue) Push(v any)   { *q = append(*q, v.(queued)) }
func (q *nodeQueue) Pop() any {
	old := *q
	v := old[len(old)-1]
	*q = old[:len(old)-1]
	return v
}

// climbHeight is the height of game points above which a room is a climb the bot plans its way up, rather than an arena it fights across by sight, however much of it the view shows.
const climbHeight = 1080

// tall reports a room the bot climbs by its plan.
func tall(obs *Observation) bool {
	if obs.Grid == nil {
		return false
	}
	_, th := obs.Grid.TileSize()
	_, rows := obs.Grid.GridSize()
	return float32(rows)*th > climbHeight
}

// flies reports an enemy that comes to the hero through the air, whatever level the hero stands on.
func flies(e sim.Enemy) bool {
	switch e.Behavior {
	case content.BehaviorSwoop, content.BehaviorDive, content.BehaviorShoot:
		return true
	}
	return false
}

// climb picks the way toward what the bot is after in a tall room: an enemy on another level, else the open exit, else the far corners of the room in turn while its waves have not shown. It reports false when the bot should fight where it stands instead.
func (b *Ilo) climb(obs *Observation, target *track) (move float32, jump, drop, ok bool) {
	h := obs.Hero
	if b.nav == nil || b.nav.grid != obs.Grid || b.gates != obs.Gates {
		if b.nav == nil || b.nav.grid != obs.Grid {
			b.skipped = map[int]bool{}
		}
		b.nav, b.explored, b.plan = newNavMap(obs.Grid, obs.Baskets, obs.AirJumps > 0), nil, nil
		b.goal, b.chase, b.gates = nil, nil, obs.Gates
	}
	m := b.nav
	if !h.Grounded {
		if b.landX == 0 {
			return 0, false, false, target == nil
		}
		move, jump := b.fly(h)
		return move, jump, false, true
	}
	b.landX, b.landY = 0, 0
	if b.riding(obs) {
		// On a basket between the ends of its shaft it rides on, whatever comes.
		return 0, false, false, true
	}
	level := func(box physics.Box) bool { return abs(box.Bottom()-h.Box.Bottom()) < m.tile*1.5 }
	var goal *node
	// seeking is heading for a corner of the room or where something went out of sight, which the bot gives up on after a while.
	seeking := false
	// chased is the enemy in sight it climbs after, which it leaves be for a while once it gives up on reaching it.
	var chased *track
	switch {
	case target != nil && (level(target.box) || flies(target.view)):
		return 0, false, false, false
	case target != nil:
		chased, goal = target, b.chaseTo(target, h.Box)
	default:
		if t := b.farEnemy(obs); t != nil {
			chased, goal = t, b.chaseTo(t, h.Box)
			break
		}
		seeking = true
		if b.chase != nil {
			// What it was after went out of sight: it goes where it saw it last.
			goal = b.chase
			break
		}
		if b.step < b.linger {
			// Where it last saw something hide, it waits a while for it to show again.
			return 0, false, false, true
		}
		if obs.ExitOpen {
			// In a level the bot heads for its places in turn before the boss door, giving up on one it cannot get to.
			to, at := b.waypoint(obs)
			seeking, b.heads = at >= 0, at
			ex, _ := to.Center()
			if n, found := m.near(ex, to.Bottom()-m.tile/2); found {
				goal = &n
			}
			break
		}
		here, _ := m.at(h.Box)
		goal = b.explore(m, here)
	}
	if goal == nil {
		return 0, false, false, false
	}
	if (seeking || chased != nil) && b.heading == *goal && b.step-b.headingAt > giveUpSteps {
		// A corner it cannot get to, the spot it last saw something, or an enemy it cannot get at or that does not come, it gives up on as a player would and looks elsewhere.
		if goal == b.goal {
			b.explored = append(b.explored, *b.goal)
		}
		if b.heads >= 0 && chased == nil {
			b.skipped[b.heads] = true
		}
		if chased != nil {
			chased.ignoreUntil = b.step + giveUpSteps/2
		}
		b.goal, b.chase = nil, nil
		b.heading = node{-1, -1}
		return 0, false, false, true
	}
	from, on := m.at(h.Box)
	if !on {
		cx, _ := h.Box.Center()
		if _, _, riding := m.shaftAt(int(cx/m.tile), from.y); riding {
			// Riding a basket between the ends of its shaft: hold still.
			return 0, false, false, true
		}
		hx, _ := h.Box.Center()
		to := goal.x
		if len(b.plan) > 0 && b.plan[0].kind != edgeRide {
			to = b.plan[0].to.x
		}
		dir := sign((float32(to)+0.5)*m.tile - hx)
		if c, top, ok := m.walled(int(hx/m.tile), int((h.Box.Bottom()-1)/m.tile), dir); ok {
			// Down where the map has no floor, such as the pit of crust that gave way, with a wall ahead: it jumps out onto the wall toward where it was going.
			b.landX, b.landY = (float32(c)+0.5)*m.tile, float32(top)*m.tile
			return float32(dir), true, false, true
		}
		if len(b.plan) > 0 && b.plan[0].kind != edgeRide {
			// Standing on the very end of a ledge, off every node, it keeps on to where its plan led.
			e := b.plan[0]
			return float32(dir), false, e.kind == edgeDrop, true
		}
		return 0, false, false, false
	}
	if from == *goal {
		b.progress(*goal, 0)
		if target == nil && !obs.ExitOpen {
			b.goal = nil
		}
		if b.chase != nil && *goal == *b.chase {
			b.linger = b.step + lingerSteps
		}
		b.chase = nil
		return 0, false, false, target == nil
	}
	p := m.path(from, *goal)
	if len(p) == 0 {
		if target == nil && !obs.ExitOpen {
			b.goal = nil
		}
		b.chase = nil
		return 0, false, false, false
	}
	b.plan = p
	b.progress(*goal, len(p))
	return b.take(obs, from, p)
}

// progress notes that the bot heads for goal with left edges of its path to go, restarting the time it gives itself whenever the goal changes or it gets nearer.
func (b *Ilo) progress(goal node, left int) {
	if b.heading != goal || left < b.headingLeft {
		b.heading, b.headingLeft, b.headingAt = goal, left, b.step
	}
}

// fly returns how to steer the hero in the air toward where the plan's jump or drop lands, jumping again at the top of a jump that falls short of its floor.
func (b *Ilo) fly(h sim.Hero) (move float32, jump bool) {
	if b.landY != 0 && h.AirJumps > 0 && h.VY > -airJumpAt && h.Box.Bottom() > b.landY {
		b.airPress = true
		return b.steer(h.Box), true
	}
	return b.steer(h.Box), false
}

// airJumpAt is how slow the hero must rise, near the top of its jump, for the bot to jump again in the air.
const airJumpAt = 150

// steer returns the way to steer the hero in the air for where the plan's jump or drop lands.
func (b *Ilo) steer(hero physics.Box) float32 {
	hx, _ := hero.Center()
	if abs(b.landX-hx) > 6 {
		return float32(sign(b.landX - hx))
	}
	return 0
}

// take returns how to move along the first edge of path p from node from.
func (b *Ilo) take(obs *Observation, from node, p []edge) (move float32, jump, drop, ok bool) {
	m := b.nav
	hx, _ := obs.Hero.Box.Center()
	e := p[0]
	tx := (float32(e.to.x) + 0.5) * m.tile
	dir := sign(tx - hx)
	switch e.kind {
	case edgeWalk:
		if _, here := b.basketAt(obs, e.to); len(p) > 1 && p[1].kind == edgeRide && !here {
			// Step into a basket's shaft only while the basket waits at this end.
			return 0, false, false, true
		}
		return float32(dir), false, false, true
	case edgeDrop:
		b.landX = tx
		return float32(dir), false, true, true
	case edgeFall:
		// Over the middle of its tile, clear of the floor beside, it drops through.
		if !content.OnOneWay(m.grid, obs.Hero.Box) || abs(tx-hx) > 8 {
			return float32(dir) * turnNudge, false, false, true
		}
		b.landX, b.through = tx, true
		return 0, true, true, true
	case edgeJump:
		b.landX, b.landY = tx, float32(e.to.y+1)*m.tile
		b.fullJump = true
		if e.to.x == from.x {
			return 0, true, false, true
		}
		return float32(dir), true, false, true
	case edgeRide:
		// Once the basket waits here, step onto the middle of it and ride.
		if shaft, here := b.basketAt(obs, from); here {
			if sx, _ := shaft.Center(); abs(sx-hx) > 8 {
				return float32(sign(sx-hx)) * turnNudge, false, false, true
			}
		}
		return 0, false, false, true
	}
	return 0, false, false, false
}

// basketAt returns the shaft whose end n stands in, and whether its basket, in sight, waits at that end.
func (b *Ilo) basketAt(obs *Observation, n node) (shaft physics.Box, here bool) {
	floor := float32(n.y+1) * b.nav.tile
	x := (float32(n.x) + 0.5) * b.nav.tile
	for _, k := range obs.Baskets {
		if x >= k.Shaft.X && x <= k.Shaft.Right() {
			return k.Shaft, !k.Box.Empty() && abs(k.Box.Y-floor) < 3
		}
	}
	return physics.Box{}, false
}

// chaseTo returns the node nearest t, which the bot keeps going to after t goes out of sight: under it, or for a worm a spot in front of its wall, where it bursts out.
func (b *Ilo) chaseTo(t *track, hero physics.Box) *node {
	if t.view.Wall != 0 {
		if n := b.wallSpot(t, hero); n != nil {
			b.chase = n
			return n
		}
	}
	x, _ := t.box.Center()
	y := t.box.Bottom() - b.nav.tile/2
	n, found := b.nav.near(x, y)
	if !found {
		return nil
	}
	b.chase = &n
	return b.chase
}

// wallSpot returns where to wait for the worm of t: a node right in front of its wall, nearest the hero's level, since the worm creeps along inside its wall to the hero's height and bursts out there. It keeps the spot it chose while that still stands in front of the wall, or returns nil when none does.
func (b *Ilo) wallSpot(t *track, hero physics.Box) *node {
	m := b.nav
	w := t.view.Wall
	cx, cy := t.box.Center()
	front := m.wallFront(cx, cy, w)
	// The worm creeps only along the stretch of its wall that runs unbroken from where it is, open in front.
	face := func(y int) bool { return m.solid(front-w, y) && !m.solid(front, y) }
	top, bottom := int(cy/m.tile), int(cy/m.tile)
	for face(top - 1) {
		top--
	}
	for face(bottom + 1) {
		bottom++
	}
	spot := func(n node) bool {
		return (n.x == front || n.x == front+w) && n.y-1 >= top && n.y <= bottom
	}
	if b.chase != nil && spot(*b.chase) {
		return b.chase
	}
	row := int(hero.Bottom()/m.tile+0.5) - 1
	var best node
	found, score := false, 0
	for n := range m.edges {
		if !spot(n) {
			continue
		}
		s := 3*abs32(n.y-row) + abs32(n.x-front)
		if !found || s < score || s == score && (n.y < best.y || n.y == best.y && n.x < best.x) {
			best, score, found = n, s, true
		}
	}
	if !found {
		return nil
	}
	return &best
}

// wallFront returns the column of open tiles just in front of the face of the wall a worm at x, y bursts out of toward dir: back along its row into the wall when it stands out of it, then out of the wall.
func (m *navMap) wallFront(x, y float32, dir int) int {
	col, row := int(x/m.tile), int(y/m.tile)
	for !m.solid(col, row) {
		col -= dir
	}
	for m.solid(col, row) && col >= 0 && col < m.cols {
		col += dir
	}
	return col
}

// riding reports whether the hero stands on a basket on its way between the ends of its shaft.
func (b *Ilo) riding(obs *Observation) bool {
	h := obs.Hero.Box
	for _, k := range obs.Baskets {
		if k.Box.Empty() || abs(k.Box.Y-h.Bottom()) > 3 || h.Right() <= k.Box.X || k.Box.Right() <= h.X {
			continue
		}
		return abs(k.Box.Y-(k.Shaft.Y+b.nav.tile)) > 3 && abs(k.Box.Y-k.Shaft.Bottom()) > 3
	}
	return false
}

// farEnemy returns the nearest enemy in sight that the bot may fight but stands on another level, or nil.
func (b *Ilo) farEnemy(obs *Observation) *track {
	hx, hy := obs.Hero.Box.Center()
	var best *track
	bd := float32(0)
	for i := range b.tracks {
		t := &b.tracks[i]
		// A worm inside its wall shows by the cracks in the wall's face, once its group is awake; asleep it shows nothing to wait for.
		if !t.enemy || t.view.Hidden && (t.view.Wall == 0 || t.view.Asleep) || t.view.Aloft || t.view.Reflected || b.step < t.ignoreUntil || flies(t.view) {
			continue
		}
		cx, cy := t.box.Center()
		if d := abs(cx-hx) + 2*abs(cy-hy); best == nil || d < bd {
			best, bd = t, d
		}
	}
	return best
}

// explore returns the node the bot walks to while it looks for what is left to fight: the one farthest from where it stands and from the corners it has already been to, which it keeps until it gets there.
func (b *Ilo) explore(m *navMap, from node) *node {
	if b.goal != nil && *b.goal != from {
		return b.goal
	}
	if b.goal != nil {
		b.explored = append(b.explored, *b.goal)
	}
	far := func(n node) int {
		d := abs32(n.x-from.x) + 2*abs32(n.y-from.y)
		for _, e := range b.explored {
			d = min(d, 2*(abs32(n.x-e.x)+2*abs32(n.y-e.y)))
		}
		return d
	}
	var best node
	found, score := false, 0
	for n := range m.edges {
		if s := far(n); !found || s > score || s == score && (n.y < best.y || n.y == best.y && n.x < best.x) {
			best, score, found = n, s, true
		}
	}
	if !found || score < 8 {
		b.explored = nil
		return nil
	}
	b.goal = &best
	return b.goal
}

// waypoint returns where the bot heads with nothing in sight to fight and the exit open: in a level, the first of its places along the way that it has not used, found shut or given up on, and the index of that place; else the exit, and -1.
func (b *Ilo) waypoint(obs *Observation) (physics.Box, int) {
	for i, p := range obs.Places {
		if !p.Used && !p.Sealed && !p.Shut && !b.skipped[i] {
			return p.Box, i
		}
	}
	return obs.Exit, -1
}
