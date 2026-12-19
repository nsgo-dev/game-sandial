package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// sway advances the canopy's moves by a step: the sweep marks the ground both ways from the trunk, then lashes a branch along it toward each wall and droops the crown open to hits; the roots and the scatter mark the spots they will strike with shadows. At its share of health it splits, and in the split its trunk walks after the hero between moves.
func (r *Run) sway() {
	b := r.boss
	r.split()
	b.age++
	row := b.row
	switch b.phase {
	case EnemyIdle:
		if b.second {
			r.walkTrunk()
		}
		if b.age < b.wait {
			return
		}
		if b.move = r.nextSway(); b.move == "" {
			b.rest()
			return
		}
		b.setPhase(EnemyWindup)
		switch b.move {
		case content.MoveRoots:
			b.spots = r.groundSpots(row.Roots, float32(row.RootWidth), float32(row.RootHeight))
		case content.MoveScatter:
			b.spots = r.groundSpots(row.ScatterCount, float32(row.ScatterWidth), b.floor)
		}
	case EnemyWindup:
		if b.age < b.windup(b.move) {
			return
		}
		switch b.move {
		case content.MoveSweep:
			r.sweep()
			if !b.second || b.exposed {
				b.sink()
				b.setPhase(EnemyRecover)
				return
			}
		case content.MoveRoots:
			for _, s := range b.spots {
				b.hazards = append(b.hazards, hazard{box: s, left: steps(row.RootTime), damage: row.RootDamage, source: b.source(content.MoveRoots)})
			}
		case content.MoveScatter:
			r.scatter()
		}
		b.rest()
	case EnemyRecover:
		if b.age >= steps(row.Droop) {
			b.raise()
			b.rest()
		}
	}
}

// nextSway returns the next move of the pattern, passing over a scatter while machines of its last still stand, or "" for a pattern of nothing else.
func (r *Run) nextSway() string {
	b := r.boss
	for range b.row.Pattern {
		move := b.row.Pattern[b.next]
		b.next = (b.next + 1) % len(b.row.Pattern)
		if move != content.MoveScatter || !b.calling() {
			return move
		}
	}
	return ""
}

// sweep lashes a branch along the ground from the middle of the trunk toward each wall.
func (r *Run) sweep() {
	b := r.boss
	row := b.row
	w, h := float32(row.SweepWidth), float32(row.SweepHeight)
	for _, dir := range []int{-1, 1} {
		x := b.x
		if dir < 0 {
			x -= w
		}
		b.hazards = append(b.hazards, hazard{box: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, dir: dir, speed: row.SweepSpeed, damage: row.SweepDamage, source: b.source(content.MoveSweep)})
	}
}

// sweepZones returns the ground the sweep's branches will run over, from the middle of the trunk to each wall.
func (r *Run) sweepZones() []physics.Box {
	b := r.boss
	h := float32(b.row.SweepHeight)
	rw, _ := r.Size()
	return []physics.Box{
		{X: r.tile, Y: b.floor - h, W: b.x - r.tile, H: h},
		{X: b.x, Y: b.floor - h, W: rw - r.tile - b.x, H: h},
	}
}

// scatter drops the scatter's machines onto their spots, striking the hero under one.
func (r *Run) scatter() {
	b := r.boss
	row := r.content.Enemy(b.row.Scatter)
	hero := r.body.Bounds()
	struck := false
	b.called = nil
	for i, s := range b.spots {
		if !struck && overlaps(hero, s) {
			struck = true
			r.hurt(Attack{Damage: b.row.ScatterDamage, Source: b.source(content.MoveScatter)})
		}
		e := newEnemy(row, s.X+s.W/2, b.floor, steps(row.AttackInterval)/2)
		e.grid, e.spread = r.grid, spread(i, len(b.spots))
		if row.Behavior == content.BehaviorSwarm {
			e.hop = r.climbHop()
		}
		r.unstick(e)
		b.called = append(b.called, e)
		r.enemies = append(r.enemies, e)
	}
	r.growFoes(len(b.spots))
	r.events = append(r.events, Event{Kind: EventSummon, Source: b.row.ID, Target: row.ID})
}

// split splits the canopy once the crown's health falls to its share: the crown rises out of reach over a slow trunk and its claws fly off its sides, taking turns between them, each one further out than the last on its side. Once every claw is down the crown drops to the ground, its weak point open to hits, and from then on droops after each sweep again.
func (r *Run) split() {
	b := r.boss
	if b.second {
		if b.exposed {
			return
		}
		for _, c := range b.claws {
			if !c.dead {
				return
			}
		}
		b.exposed = true
		b.move, b.spots = "", nil
		b.sink()
		b.setPhase(EnemyRecover)
		return
	}
	if float64(b.core.health) > b.row.SecondPhase*float64(b.row.Health) {
		return
	}
	b.second = true
	b.raise()
	b.rest()
	row := r.content.Enemy(b.row.Claw)
	for i := range b.row.Claws {
		side := float32(2*(i%2) - 1)
		e := newEnemy(row, b.x+side*(b.tower.W/2+float32(row.Width)*(1+1.5*float32(i/2))), b.floor, steps(row.AttackInterval)/2)
		e.grid = r.grid
		r.unstick(e)
		b.claws = append(b.claws, e)
		r.enemies = append(r.enemies, e)
	}
	r.growFoes(len(b.claws))
	r.events = append(r.events, Event{Kind: EventPhase, Source: b.row.ID})
}

// walkTrunk walks the split trunk toward the hero at its speed, kept inside the room's walls, until the hero stands under it.
func (r *Run) walkTrunk() {
	b := r.boss
	hx, _ := r.body.Bounds().Center()
	if abs(hx-b.x) <= b.tower.W/4 {
		return
	}
	rw, _ := r.Size()
	half := b.tower.W / 2
	step := b.row.TrunkSpeed * float32(StepDuration.Seconds())
	x := max(r.tile+half, min(b.x+clampAbs(hx-b.x, step), rw-r.tile-half))
	dx := x - b.x
	b.x = x
	b.tower = b.tower.Translated(dx, 0)
	b.core.body.Body.Translate(dx, 0)
	b.plant()
}
