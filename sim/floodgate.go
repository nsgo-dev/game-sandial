package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// fallen is a ledge tile a slam broke, which grows back once left counts down and nothing stands where it was.
type fallen struct{ col, row, left int }

// restArms hangs the floodgate's arms at the sides of its frame; the other bosses have none.
func (b *boss) restArms() {
	if b.row.Behavior != content.BossFloodgate {
		return
	}
	w := float32(b.row.SlamWidth)
	t := b.tower
	y := t.Y + t.H*0.45
	b.arms = [2]physics.Box{{X: t.X - w*0.6, Y: y, W: w, H: w * 0.6}, {X: t.Right() - w*0.4, Y: y, W: w, H: w * 0.6}}
}

// guard advances the floodgate's moves by a step: each slam raises an arm over where the hero stands and brings it down when its windup ends, the arms taking turns, or a clap both arms at once, and after the last the head drops between them for stuck, open to hits; the gates mark the ground they will close over, then close; the summon lets its machines out by the walls.
func (r *Run) guard() {
	b := r.boss
	b.age++
	row := b.row
	switch b.phase {
	case EnemyIdle:
		if b.age < b.wait {
			return
		}
		if b.move = r.nextGuard(); b.move == "" {
			b.rest()
			return
		}
		b.setPhase(EnemyWindup)
		switch b.move {
		case content.MoveSlam:
			b.slamsLeft = row.Slams
			r.aimArm()
		case content.MoveClap:
			b.slamsLeft = row.Claps
			r.aimClap()
			r.raiseClap()
		case content.MoveGates:
			b.spots = r.gateZones()
		}
	case EnemyWindup:
		if b.move == content.MoveClap && b.age == b.windup(b.move)/3 {
			// The arms rest where they came down for a third of the windup before rising for the next clap, as content checks.
			r.raiseClap()
		}
		if b.age < b.windup(b.move) {
			return
		}
		switch b.move {
		case content.MoveSlam:
			r.slam(b.arm, b.spots[0])
			b.spots = nil
			b.arm = 1 - b.arm
			if b.slamsLeft--; b.slamsLeft > 0 {
				r.aimArm()
				b.age = 0
				return
			}
			b.sink()
			b.setPhase(EnemyRecover)
		case content.MoveClap:
			r.slam(0, b.spots[0])
			r.slam(1, b.spots[1])
			b.spots = nil
			if b.slamsLeft--; b.slamsLeft > 0 {
				r.aimClap()
				b.age = 0
				return
			}
			b.sink()
			b.setPhase(EnemyRecover)
		case content.MoveGates:
			r.closeGates()
			b.spots = nil
			b.setPhase(EnemyAttack)
		case content.MoveSummon:
			r.letOut()
			b.rest()
		}
	case EnemyAttack:
		if len(b.hazards) == 0 {
			b.rest()
		}
	case EnemyRecover:
		if b.age >= steps(row.Stuck) {
			b.raise()
			b.restArms()
			b.rest()
		}
	}
}

// nextGuard returns the next move of the pattern, passing over a summon while machines of its last call still stand, or "" for a pattern of nothing else.
func (r *Run) nextGuard() string {
	b := r.boss
	for range b.row.Pattern {
		move := b.row.Pattern[b.next]
		b.next = (b.next + 1) % len(b.row.Pattern)
		if move != content.MoveSummon || !b.calling() {
			return move
		}
	}
	return ""
}

// calling reports whether a machine the floodgate let out still stands.
func (b *boss) calling() bool {
	for _, e := range b.called {
		if !e.dead {
			return true
		}
	}
	return false
}

// aimArm raises the arm whose turn it is over the hero and marks the column it will come down on, from the top of the room to the ground, kept inside the room's walls.
func (r *Run) aimArm() {
	b := r.boss
	w := float32(b.row.SlamWidth)
	rw, _ := r.Size()
	hx, _ := r.body.Bounds().Center()
	x := max(r.tile+w/2, min(hx, rw-r.tile-w/2))
	zone := physics.Box{X: x - w/2, Y: 0, W: w, H: b.floor}
	b.spots = []physics.Box{zone}
	a := &b.arms[b.arm]
	a.X, a.Y = zone.X, r.tile/2
}

// aimClap marks the columns the clap will bring the arms down on, ClapApart apart: one over the hero and the other toward the farther wall, the pair kept inside the room's walls.
func (r *Run) aimClap() {
	b := r.boss
	w, apart := float32(b.row.SlamWidth), float32(b.row.ClapApart)
	rw, _ := r.Size()
	lo, hi := r.tile+w/2, rw-r.tile-w/2
	hx, _ := r.body.Bounds().Center()
	left := hx
	if hx-lo > hi-hx {
		left = hx - apart
	}
	left = max(lo, min(left, hi-apart))
	b.spots = nil
	for _, x := range []float32{left, left + apart} {
		b.spots = append(b.spots, physics.Box{X: x - w/2, Y: 0, W: w, H: b.floor})
	}
}

// raiseClap raises each arm over the clap's column on its side.
func (r *Run) raiseClap() {
	b := r.boss
	for i, z := range b.spots {
		b.arms[i].X, b.arms[i].Y = z.X, r.tile/2
	}
}

// slam brings arm down on its column zone, striking the hero in it and breaking every ledge it passes.
func (r *Run) slam(arm int, zone physics.Box) {
	b := r.boss
	if overlaps(r.body.Bounds(), zone) {
		r.hurt(Attack{Damage: b.row.SlamDamage, Source: b.source(b.move)})
	}
	a := &b.arms[arm]
	a.Y = b.floor - a.H
	for col := int(zone.X / r.tile); float32(col)*r.tile < zone.Right(); col++ {
		for row := 0; float32(row)*r.tile < b.floor; row++ {
			if r.grid.TileFlagsAt(col, row)&physics.TileOneWay != 0 {
				r.grid.Set(col, row, 0)
				b.fallen = append(b.fallen, fallen{col: col, row: row, left: steps(b.row.Rebuild)})
			}
		}
	}
}

// gateZones returns the ground each gate will close over: from its wall to the middle of the room, as tall as the gates.
func (r *Run) gateZones() []physics.Box {
	b := r.boss
	h := float32(b.row.GateHeight)
	rw, _ := r.Size()
	mid := rw / 2
	return []physics.Box{
		{X: r.tile, Y: b.floor - h, W: mid - r.tile, H: h},
		{X: mid, Y: b.floor - h, W: rw - r.tile - mid, H: h},
	}
}

// closeGates sets the gates closing from both walls toward the middle.
func (r *Run) closeGates() {
	b := r.boss
	src := b.source(content.MoveGates)
	for i, z := range b.spots {
		g := hazard{box: physics.Box{X: z.X, Y: z.Y, H: z.H}, dir: 1, speed: b.row.GateSpeed, damage: b.row.GateDamage, lingers: true, grows: true, stop: z.Right(), source: src}
		if i == 1 {
			g.box.X, g.dir, g.stop = z.Right(), -1, z.X
		}
		b.hazards = append(b.hazards, g)
	}
}

// letOut lets the summon's machines out by the walls, taking turns between the two doors.
func (r *Run) letOut() {
	b := r.boss
	row := r.content.Enemy(b.row.Summon)
	rw, _ := r.Size()
	w := float32(row.Width)
	b.called = nil
	for i := range b.row.SummonCount {
		x := r.tile + w*(0.6+float32(i/2)*1.2)
		if i%2 == 1 {
			x = rw - x
		}
		e := newEnemy(row, x, b.floor, steps(row.AttackInterval)/2)
		e.grid = r.grid
		r.unstick(e)
		b.called = append(b.called, e)
		r.enemies = append(r.enemies, e)
	}
	r.growFoes(b.row.SummonCount)
	r.events = append(r.events, Event{Kind: EventSummon, Source: b.row.ID, Target: row.ID})
}

// stepLedges grows back each ledge a slam broke once its time is up and nothing stands where it was, and starts the second phase once the head's health falls to its share, dropping the room's highest ledges for good.
func (r *Run) stepLedges() {
	b := r.boss
	if !b.second && float64(b.core.health) <= b.row.SecondPhase*float64(b.row.Health) {
		b.second = true
		top := r.room.LedgeRows()[0]
		for col := range r.cols {
			if r.grid.TileFlagsAt(col, top)&physics.TileOneWay != 0 {
				r.grid.Set(col, top, 0)
			}
		}
		r.events = append(r.events, Event{Kind: EventPhase, Source: b.row.ID})
		b.dropped = top
	}
	kept := b.fallen[:0]
	for _, f := range b.fallen {
		if f.row == b.dropped && b.second {
			continue
		}
		if f.left > 0 {
			f.left--
		}
		if f.left == 0 && !r.occupied(physics.Box{X: float32(f.col) * r.tile, Y: float32(f.row) * r.tile, W: r.tile, H: r.tile}) {
			r.grid.Set(f.col, f.row, physics.TileOneWay)
			continue
		}
		kept = append(kept, f)
	}
	b.fallen = kept
}

// growGate closes a gate a step toward where it stops, and reports whether it got there.
func (h *hazard) growGate() bool {
	d := h.speed * float32(StepDuration.Seconds())
	if h.dir > 0 {
		h.box.W = min(h.box.W+d, h.stop-h.box.X)
		return h.box.Right() >= h.stop
	}
	right := h.box.Right()
	h.box.X = max(h.box.X-d, h.stop)
	h.box.W = right - h.box.X
	return h.box.X <= h.stop
}

// gateDoors returns where the gates wait in their walls during the windup, the attackers of their signals.
func (r *Run) gateDoors() [2]physics.Box {
	b := r.boss
	h := float32(b.row.GateHeight)
	rw, _ := r.Size()
	w := r.tile / 3
	return [2]physics.Box{{X: r.tile, Y: b.floor - h, W: w, H: h}, {X: rw - r.tile - w, Y: b.floor - h, W: w, H: h}}
}
