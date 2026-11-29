package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
)

// EnemyPhase is where an enemy stands in its attack cycle.
type EnemyPhase uint8

const (
	// EnemyIdle is moving into reach and waiting out the attack interval.
	EnemyIdle EnemyPhase = iota
	// EnemyWindup is showing the attack signal before the attack.
	EnemyWindup
	// EnemyAttack is while the attack strikes.
	EnemyAttack
	// EnemyRecover is standing still after the attack, open to hits.
	EnemyRecover
)

// Enemy is what presentation and bots may see of an enemy.
type Enemy struct {
	ID, Behavior string
	// Box is its hurtbox in game points; a hidden enemy's lies just under the ground.
	Box               physics.Box
	Facing            int
	Health, MaxHealth int
	Phase             EnemyPhase
	// Age is how many steps the phase has run.
	Age int
	// Hidden reports an enemy under the ground, which hits cannot reach.
	Hidden bool
	// Shielded reports a front shield, on its Facing side.
	Shielded bool
	// SinceHit is how many steps ago a hit last landed on it, or -1 before the first.
	SinceHit int
}

// The move each behavior attacks with, which hits on the hero report after the enemy's id.
var moves = map[string]string{
	content.BehaviorLeap:   "leap",
	content.BehaviorGuard:  "snap",
	content.BehaviorDive:   "dive",
	content.BehaviorBurrow: "burst",
}

// enemy is one enemy of a room, moved and attacking by its behavior.
type enemy struct {
	row  *content.Enemy
	body *physics.CharacterBody
	// floor is the top of the ground it was placed on, which a diver and a burrower keep to.
	floor  float32
	facing int
	health int
	dead   bool
	// sinceHit counts the steps since a hit last landed, or -1 before the first.
	sinceHit int
	phase    EnemyPhase
	age      int
	// ready counts the steps since the last attack started; the next may start once it reaches interval.
	ready int
	// push is knockback speed, which slides to a stop by the row's friction.
	push float32
	// zone is the danger zone of the attack under way, fixed when its windup starts; dir is the way it goes.
	zone physics.Box
	dir  int
	// lungeX and lungeY are the attack's speeds; struck reports that it has landed on the hero.
	lungeX, lungeY float32
	struck         bool
	// behind counts the steps a guard's hero has stood behind it.
	behind int
	// travel is how far a dive has flown.
	travel                               float32
	interval, windup, recover, turnDelay int
}

func newEnemy(row *content.Enemy, x, floor float32, ready int) *enemy {
	w, h := float32(row.Width), float32(row.Height)
	y := floor - h
	switch row.Behavior {
	case content.BehaviorDive:
		y -= float32(row.Altitude)
	case content.BehaviorBurrow:
		y = floor
	}
	return &enemy{
		row:       row,
		body:      physics.NewCharacterBody(physics.NewBoxBody(x-w/2, y, w, h)),
		floor:     floor,
		facing:    -1,
		health:    row.Health,
		sinceHit:  -1,
		interval:  steps(row.AttackInterval),
		windup:    steps(row.Windup),
		recover:   steps(row.Recover),
		turnDelay: stepsOrZero(row.TurnDelay),
		ready:     ready,
	}
}

func (e *enemy) box() physics.Box { return e.body.Body.Bounds() }

// hidden reports a burrower under the ground: between attacks, and while its bulge winds up.
func (e *enemy) hidden() bool {
	return e.row.Behavior == content.BehaviorBurrow && (e.phase == EnemyIdle || e.phase == EnemyWindup)
}

func (e *enemy) hittable() bool { return !e.dead && !e.hidden() }

// source names the enemy and its move, as hits on the hero report them.
func (e *enemy) source() string { return e.row.ID + "/" + moves[e.row.Behavior] }

func (e *enemy) setPhase(p EnemyPhase) { e.phase, e.age = p, 0 }

// step moves the enemy one step toward or at hero and returns true on the step its attack lands on hero.
func (e *enemy) step(hero physics.Box, grid physics.TileGrid, gravity, maxFall float32) (hit bool) {
	if e.dead {
		return false
	}
	secs := float32(StepDuration.Seconds())
	if e.sinceHit >= 0 {
		e.sinceHit++
	}
	e.ready++
	e.age++
	e.push = approach(e.push, 0, e.row.Friction*secs)
	hx, _ := hero.Center()
	cx, _ := e.box().Center()
	side := 1
	if hx < cx {
		side = -1
	}
	b := e.body.Body
	walk := float32(0)
	switch e.phase {
	case EnemyIdle:
		walk = e.idle(hero, side, gravity)
	case EnemyWindup:
		if e.age >= e.windup {
			e.setPhase(EnemyAttack)
			e.struck = false
			hit = e.attack(hero)
		}
	case EnemyAttack:
		hit = e.attacking(hero, grid, gravity, maxFall)
	case EnemyRecover:
		if e.age >= e.recover {
			e.setPhase(EnemyIdle)
			if e.row.Behavior == content.BehaviorBurrow {
				b.Translate(0, e.floor-b.Bounds().Y)
			}
		}
	}
	if e.phase == EnemyAttack && e.row.Behavior != content.BehaviorGuard {
		return hit
	}
	switch e.row.Behavior {
	case content.BehaviorLeap, content.BehaviorGuard:
		b.VX = walk + e.push
		b.VY = min(b.VY+gravity*secs, maxFall)
		e.body.Move(grid, nil, nil, StepDuration)
	default:
		e.slide(grid, (walk+e.push)*secs)
	}
	return hit
}

// slide moves a diver or burrower, which ignore the ground, dx to the side unless a wall stands in the way, and reports whether one did.
func (e *enemy) slide(grid physics.TileGrid, dx float32) (walled bool) {
	if dx == 0 {
		return false
	}
	box := e.box()
	x := box.X + dx
	if dx > 0 {
		x = box.Right() + dx
	}
	_, y := box.Center()
	if e.row.Behavior == content.BehaviorBurrow {
		// Under the ground it meets the walls that rise from it.
		y = e.floor - 1
	}
	tw, th := grid.TileSize()
	if grid.TileFlagsAt(int(math.Floor(float64(x/tw))), int(math.Floor(float64(y/th))))&physics.TileSolid != 0 {
		return true
	}
	e.body.Body.Translate(dx, 0)
	return false
}

// idle moves the enemy into reach of the hero, who stands on side of it, starts the windup when the attack interval has run, and returns the walking speed.
func (e *enemy) idle(hero physics.Box, side int, gravity float32) (walk float32) {
	r := e.row
	b := e.body.Body
	box := b.Bounds()
	cx, _ := box.Center()
	hx, _ := hero.Center()
	dx := hx - cx
	dist := abs(dx)
	speed := float32(r.Speed)
	secs := float32(StepDuration.Seconds())
	ready := e.ready >= e.interval
	switch r.Behavior {
	case content.BehaviorLeap:
		e.facing = side
		// It leaps from within its reach, or as far as its leap carries if that is shorter, aiming to land where the hero stands.
		air := 2 * r.LungeY / gravity
		reach := min(float32(r.Reach), r.LungeX*air)
		if ready && dist <= reach && b.Grounded {
			e.lungeX = float32(side) * min(r.LungeX, dist/air)
			land := cx + e.lungeX*air
			e.startWindup(side, physics.Box{X: land - float32(r.ZoneWidth)/2, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		if dist > reach*0.8 {
			return float32(side) * speed
		}
	case content.BehaviorGuard:
		if side != e.facing {
			if e.behind++; e.behind >= e.turnDelay {
				e.facing, e.behind = side, 0
			}
			return 0
		}
		e.behind = 0
		if ready && dist <= float32(r.Reach) {
			x := box.Right()
			if side < 0 {
				x = box.X - float32(r.ZoneWidth)
			}
			e.startWindup(side, physics.Box{X: x, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		if dist > float32(r.Reach)*0.7 {
			return float32(side) * speed
		}
	case content.BehaviorDive:
		// It hovers reach away on its side of the hero, at its altitude, then dives across the zone toward the hero.
		e.facing = side
		tx, ty := hx-float32(side)*float32(r.Reach), e.floor-float32(r.Altitude)-box.H
		step := speed * secs
		dy := ty - box.Y
		b.Translate(0, clampAbs(dy, step))
		if ready && abs(tx-cx) <= step*2 && abs(dy) <= step {
			x := cx
			if side < 0 {
				x = cx - float32(r.ZoneWidth)
			}
			e.startWindup(side, physics.Box{X: x, Y: e.floor - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		return clampAbs(tx-cx, step) / secs
	case content.BehaviorBurrow:
		e.facing = side
		if ready && dist <= float32(r.Reach) {
			e.startWindup(side, physics.Box{X: cx - float32(r.ZoneWidth)/2, Y: e.floor - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		return clampAbs(dx, speed*secs) / secs
	}
	return 0
}

func (e *enemy) startWindup(dir int, zone physics.Box) {
	e.setPhase(EnemyWindup)
	e.dir, e.zone, e.ready = dir, zone, 0
	e.facing = dir
}

// attack starts the attack as its windup ends, and returns true when it lands at once.
func (e *enemy) attack(hero physics.Box) bool {
	r := e.row
	b := e.body.Body
	switch r.Behavior {
	case content.BehaviorLeap:
		b.VX, b.VY = e.lungeX, -r.LungeY
	case content.BehaviorGuard:
		e.setPhase(EnemyRecover)
		e.struck = overlaps(hero, e.zone)
		return e.struck
	case content.BehaviorDive:
		e.travel = 0
	case content.BehaviorBurrow:
		b.Translate(0, e.floor-b.Bounds().Bottom())
		b.VY = -r.LungeY
	}
	return false
}

// attacking flies the leap, dive or burst one step and returns true on the step it first touches hero.
func (e *enemy) attacking(hero physics.Box, grid physics.TileGrid, gravity, maxFall float32) bool {
	r := e.row
	b := e.body.Body
	secs := float32(StepDuration.Seconds())
	switch r.Behavior {
	case content.BehaviorLeap:
		b.VY = min(b.VY+gravity*secs, maxFall)
		e.body.Move(grid, nil, nil, StepDuration)
		if e.age > 1 && b.Grounded {
			e.setPhase(EnemyRecover)
		}
	case content.BehaviorDive:
		// It drops to the ground over the first half of the zone and skims it for the rest.
		half := float32(r.ZoneWidth) / 2
		step := r.LungeX * secs
		dy := float32(0)
		if e.travel < half {
			dy = float32(r.Altitude) * min(step, half-e.travel) / half
		}
		walled := e.slide(grid, float32(e.dir)*step)
		b.Translate(0, dy)
		if e.travel += step; walled || e.travel >= float32(r.ZoneWidth) {
			b.Translate(0, e.floor-b.Bounds().Bottom())
			e.setPhase(EnemyRecover)
		}
	case content.BehaviorBurrow:
		b.VY = min(b.VY+gravity*secs, maxFall)
		b.Translate(0, b.VY*secs)
		if b.VY > 0 && b.Bounds().Bottom() >= e.floor {
			b.Translate(0, e.floor-b.Bounds().Bottom())
			b.VY = 0
			e.setPhase(EnemyRecover)
		}
	}
	if !e.struck && overlaps(hero, e.box()) {
		e.struck = true
		return true
	}
	return false
}

// winding reports whether the enemy is winding up an attack, and how far in.
func (e *enemy) winding() (age int, ok bool) {
	return e.age, !e.dead && e.phase == EnemyWindup
}

// blocks reports whether a guard's shield stops a hit struck from x, y: from its front and not from above it.
func (e *enemy) blocks(x, y float32) bool {
	if !e.row.Shielded || e.row.Behavior != content.BehaviorGuard {
		return false
	}
	box := e.box()
	cx, _ := box.Center()
	return (x-cx)*float32(e.facing) > 0 && y >= box.Y
}

// hurt lands a hit of dmg struck from x, y, sending the enemy off at knockback toward dir, unless its shield blocks it.
func (e *enemy) hurt(dmg int, knockback float32, dir int, x, y float32) (blocked, defeated bool) {
	if e.blocks(x, y) {
		return true, false
	}
	e.sinceHit = 0
	if e.phase != EnemyAttack {
		e.push = float32(dir) * knockback
	}
	if e.health -= dmg; e.health <= 0 {
		e.health, e.dead = 0, true
		return false, true
	}
	return false, false
}

func (e *enemy) view() Enemy {
	return Enemy{
		ID: e.row.ID, Behavior: e.row.Behavior, Box: e.box(), Facing: e.facing,
		Health: e.health, MaxHealth: e.row.Health, Phase: e.phase, Age: e.age,
		Hidden: e.hidden(), Shielded: e.row.Shielded && e.row.Behavior == content.BehaviorGuard, SinceHit: e.sinceHit,
	}
}

// clampAbs limits v to between -limit and limit.
func clampAbs(v, limit float32) float32 { return max(-limit, min(v, limit)) }

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
