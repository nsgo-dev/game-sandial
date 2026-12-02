package sim

import (
	"math"
	"time"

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
	// Slowed and Rooted report the hold of sand on it, and Rust its stacks of rust.
	Slowed, Rooted bool
	Rust           int
	// Boss reports a boss's body, such as the tide bell's bell, and Aloft one out of reach overhead, which hits cannot reach either.
	Boss, Aloft bool
	// Shell is what is left of a shelled enemy's shell, of MaxShell, and 0 once it is broken.
	Shell, MaxShell int
	// Reflected reports a mirror shade while the hero stands out of its water, when hits cannot reach it and it cannot strike.
	Reflected bool
	// Rope is the line a ram's basket hangs from, from its rope down to the basket, and empty for every other enemy or once Cut, when the basket falls.
	Rope physics.Box
	Cut  bool
	// Wall is the side a wall worm bursts out toward, -1 or 1, and 0 for every other enemy.
	Wall int
	// Holding reports a vine mech holding the hero.
	Holding bool
	// Enhanced reports an enemy the continent center enhances, Still a time-stalled figure no hit has woken, and Move the move of the hero's a gatekeeper copies.
	Enhanced, Still bool
	Move            string
}

// The move each behavior attacks with, which hits on the hero report after the enemy's id.
var moves = map[string]string{
	content.BehaviorLeap:    "leap",
	content.BehaviorGuard:   "snap",
	content.BehaviorDive:    "dive",
	content.BehaviorBurrow:  "burst",
	content.BehaviorCharge:  "charge",
	content.BehaviorShoot:   "shot",
	content.BehaviorPulse:   "pulse",
	content.BehaviorMirror:  "rise",
	content.BehaviorShell:   "slam",
	content.BehaviorHeavy:   "smash",
	content.BehaviorSwoop:   "swoop",
	content.BehaviorWall:    "burst",
	content.BehaviorRam:     "ram",
	content.BehaviorCaptain: "strike",
	content.BehaviorSwarm:   "dart",
	content.BehaviorAmbush:  "lunge",
	content.BehaviorSpore:   "puff",
	content.BehaviorGrab:    "grab",
	content.BehaviorBrood:   "slam",
	content.BehaviorStalled: "counter",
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
	// slowBy is the share of its speed a slow takes for slowLeft more steps, and root the steps it stands rooted; clock gathers the fractions of steps a slowed enemy's timers run.
	slowBy   float64
	slowLeft int
	root     int
	clock    float32
	// stacks counts the slows on it since its slow last wore off, toward the relics that root a full stack.
	stacks int
	// rust is its stacks of rust, rustAge the steps since rust last dealt damage, and slowRust the steps it has been slowed toward the rust of the relics that rust the slowed.
	rust, rustAge, slowRust int
	shieldBroken            bool
	// boss marks a boss's body, which its boss moves rather than its behavior, and aloft one hung out of reach.
	boss, aloft bool
	// shell is what is left of a shelled enemy's shell.
	shell int
	// water is the surface a mirror shade lives in, and reflected that the hero stands out of it.
	water     physics.Box
	reflected bool
	// home is the left edge a wall worm hides at inside its wall, face that wall's face and wallDir the way it bursts out.
	home, face float32
	wallDir    int
	// cut reports a ram whose rope is cut, falling, and cutBy what cut it.
	cut   bool
	cutBy string
	// called are the enemies a captain called last, or those of a brood's calls still standing, and sinceCall the steps since that call or its arrival.
	called    []*enemy
	sinceCall int
	// disguised reports an ambusher still posing as wreckage, spread how near a swarm member holds off from the hero as a share of its reach, and holding a vine mech holding the hero.
	disguised bool
	spread    float32
	holding   bool
	// provoked reports a time-stalled figure a hit has woken, which blinks to strike back once it may, and copy the move a gatekeeper copies.
	provoked bool
	copy     string
	// hop is the speed a rust forest walker hops at to climb wreckage in its way, or 0 for one that does not.
	hop float32
	// grid is the room's tiles, which a flyer keeps out of and a worm creeps inside.
	grid physics.TileGrid
}

func newEnemy(row *content.Enemy, x, floor float32, ready int) *enemy {
	w, h := float32(row.Width), float32(row.Height)
	y := floor - h
	switch row.Behavior {
	case content.BehaviorDive, content.BehaviorShoot, content.BehaviorSwoop, content.BehaviorRam:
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
		shell:     row.ShellHealth,
	}
}

func (e *enemy) box() physics.Box { return e.body.Body.Bounds() }

// hidden reports a burrower under the ground or a worm inside its wall, between attacks and while its bulge winds up, and an ambusher posing as wreckage.
func (e *enemy) hidden() bool {
	b := e.row.Behavior
	return e.disguised || (b == content.BehaviorBurrow || b == content.BehaviorWall) && (e.phase == EnemyIdle || e.phase == EnemyWindup)
}

// rope returns the line a ram's basket hangs from, from its rope down to the basket, or an empty box.
func (e *enemy) rope() physics.Box {
	if e.row.Behavior != content.BehaviorRam || e.cut {
		return physics.Box{}
	}
	box := e.box()
	cx, _ := box.Center()
	return physics.Box{X: cx - 2, Y: box.Y - float32(e.row.RopeLength), W: 4, H: float32(e.row.RopeLength)}
}

// hurtbox returns the box hits land on: its body, and for a hanging basket its rope too, as wide as the basket.
func (e *enemy) hurtbox() physics.Box {
	box := e.box()
	if rope := e.rope(); !rope.Empty() {
		box.Y, box.H = rope.Y, box.H+rope.H
	}
	return box
}

// still reports a time-stalled figure no hit has woken.
func (e *enemy) still() bool {
	return e.row.Behavior == content.BehaviorStalled && !e.provoked && e.phase == EnemyIdle
}

// touching reports whether its body hurts the hero it touches: not while hidden, out of reach, reflected, falling, still or holding the hero.
func (e *enemy) touching() bool {
	return e.row.ContactDamage > 0 && e.hittable() && !e.still() && !e.holding
}

func (e *enemy) hittable() bool { return !e.dead && !e.hidden() && !e.aloft && !e.reflected && !e.cut }

// source names the enemy and its move, as hits on the hero report them.
func (e *enemy) source() string {
	if e.row.Behavior == content.BehaviorCopy {
		return e.row.ID + "/" + e.copy
	}
	return e.row.ID + "/" + moves[e.row.Behavior]
}

func (e *enemy) setPhase(p EnemyPhase) { e.phase, e.age = p, 0 }

func (e *enemy) slowed() bool { return e.slowLeft > 0 }

// slow takes by of its speed for n steps; a stronger slow replaces a weaker one, and the longer time remains.
func (e *enemy) slow(by float64, n int) {
	if e.dead {
		return
	}
	if !e.slowed() || by > e.slowBy {
		e.slowBy = by
	}
	e.slowLeft = max(e.slowLeft, n)
}

// pace is how fast its time runs, from 1 down to 0 while rooted.
func (e *enemy) pace() float32 {
	switch {
	case e.root > 0:
		return 0
	case e.slowed():
		return float32(max(0, 1-e.slowBy))
	}
	return 1
}

// shove pushes it at speed, unless it is attacking or too heavy to push.
func (e *enemy) shove(speed float32) {
	if e.phase != EnemyAttack && e.row.Behavior != content.BehaviorHeavy && e.row.Behavior != content.BehaviorBrood && e.row.Behavior != content.BehaviorStalled && !e.holding {
		e.push = speed
	}
}

// shieldUp reports a guard or captain whose shield or a shelled enemy whose shell still stands.
func (e *enemy) shieldUp() bool {
	b := e.row.Behavior
	return e.row.Shielded && (frontShield(b) || b == content.BehaviorShell) && !e.shieldBroken
}

// frontShield reports a behavior that holds a shield on its front, which blocks hits from there.
func frontShield(behavior string) bool {
	return behavior == content.BehaviorGuard || behavior == content.BehaviorCaptain
}

// breakShield breaks the shield or shell.
func (e *enemy) breakShield() { e.shieldBroken, e.shell = true, 0 }

// absorb takes a hit of dmg on a standing shell, which loses dmg times breakBy, and returns what of the hit reaches the body: its shellLeak share until the shell breaks, what armor leaves of it, and all of it from an enemy without either. broke reports that this hit broke the shell.
func (e *enemy) absorb(dmg int, breakBy float64) (body int, broke bool) {
	if e.row.Behavior == content.BehaviorHeavy {
		return max(1, int(math.Round(float64(dmg)*(1-e.row.Armor)))), false
	}
	if e.row.Behavior != content.BehaviorShell || !e.shieldUp() {
		return dmg, false
	}
	e.shell -= int(math.Round(float64(dmg) * breakBy))
	body = int(math.Round(float64(dmg) * e.row.ShellLeak))
	if e.shell <= 0 {
		e.breakShield()
		return body, true
	}
	return body, false
}

// step moves the enemy one step toward or at hero and returns true on the step its attack lands on hero. A slow runs its movement and timers slower by its share, and a root holds it still; slowedInterval stretches the attack interval of a slowed enemy further.
func (e *enemy) step(hero physics.Box, grid physics.TileGrid, gravity, maxFall float32, slowedInterval float64) (hit bool) {
	if e.dead || e.boss || e.cut {
		return false
	}
	if e.sinceHit >= 0 {
		e.sinceHit++
	}
	if e.holding {
		// The run squeezes the hero it holds.
		return false
	}
	pace := e.pace()
	if e.slowLeft > 0 {
		if e.slowLeft--; e.slowLeft == 0 {
			e.stacks = 0
		}
	}
	if e.root > 0 {
		e.root--
	}
	if pace == 0 {
		return false
	}
	if e.clock += pace; e.clock >= 1 {
		e.clock--
		e.ready++
		e.age++
	}
	secs := float32(StepDuration.Seconds()) * pace
	dt := time.Duration(float64(StepDuration) * float64(pace))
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
		interval := e.interval
		if e.slowed() {
			interval = int(math.Round(float64(interval) * (1 + slowedInterval)))
		}
		walk = e.idle(hero, side, gravity, pace, interval)
	case EnemyWindup:
		if e.age >= e.windup {
			e.setPhase(EnemyAttack)
			e.struck = false
			hit = e.attack(hero)
		}
	case EnemyAttack:
		hit = e.attacking(hero, grid, gravity, maxFall, pace)
	case EnemyRecover:
		if e.age >= e.recover {
			e.setPhase(EnemyIdle)
			switch e.row.Behavior {
			case content.BehaviorBurrow:
				b.Translate(0, e.floor-b.Bounds().Y)
			case content.BehaviorWall:
				b.Translate(e.home-b.Bounds().X, 0)
			}
		}
	}
	if e.phase == EnemyAttack && e.row.Behavior != content.BehaviorGuard {
		return hit
	}
	switch e.row.Behavior {
	case content.BehaviorPulse, content.BehaviorWall, content.BehaviorBrood:
	case content.BehaviorLeap, content.BehaviorGuard, content.BehaviorCharge, content.BehaviorShell, content.BehaviorHeavy, content.BehaviorCaptain,
		content.BehaviorSwarm, content.BehaviorAmbush, content.BehaviorSpore, content.BehaviorGrab, content.BehaviorStalled, content.BehaviorCopy:
		b.VX = walk + e.push
		if e.hop > 0 && b.Grounded && (walk < 0 && b.OnLeftWall || walk > 0 && b.OnRightWall) {
			b.VY = -e.hop
		}
		b.VY = min(b.VY+gravity*secs, maxFall)
		e.body.Move(grid, nil, nil, dt)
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
func (e *enemy) idle(hero physics.Box, side int, gravity, pace float32, interval int) (walk float32) {
	r := e.row
	b := e.body.Body
	box := b.Bounds()
	cx, _ := box.Center()
	hx, _ := hero.Center()
	dx := hx - cx
	dist := abs(dx)
	speed := float32(r.Speed)
	secs := float32(StepDuration.Seconds()) * pace
	ready := e.ready >= interval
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
	case content.BehaviorCharge, content.BehaviorSwarm, content.BehaviorAmbush:
		if e.disguised {
			// It poses as wreckage until the hero comes within its reach, then lunges at once.
			dy := hero.Bottom() - box.Bottom()
			if dist*dist+dy*dy > float32(r.Reach*r.Reach) || !b.Grounded {
				return 0
			}
			e.disguised, ready = false, true
		}
		e.facing = side
		if ready && dist <= float32(r.Reach) && b.Grounded {
			// The zone is the ground it sweeps, from where it stands to the end of its charge.
			x := box.X
			if side < 0 {
				x = box.X - float32(r.ZoneWidth)
			}
			e.startWindup(side, physics.Box{X: x, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth) + box.W, H: float32(r.ZoneHeight)})
			return 0
		}
		hold := float32(0.8)
		if r.Behavior == content.BehaviorSwarm {
			// Each member of a swarm holds off at its own distance, so a pack spreads around the hero.
			hold = e.spread
		}
		if dist > float32(r.Reach)*hold {
			return float32(side) * speed
		}
	case content.BehaviorSpore, content.BehaviorBrood:
		// It puffs spores, or slams, over the ground about it.
		e.facing = side
		if ready && dist <= float32(r.Reach) {
			e.startWindup(side, physics.Box{X: cx - float32(r.ZoneWidth)/2, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		if r.Behavior == content.BehaviorSpore && dist > float32(r.Reach)*0.6 {
			return float32(side) * speed
		}
	case content.BehaviorGrab:
		e.facing = side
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
	case content.BehaviorStalled:
		// It stands still; the run blinks it to the hero once a hit wakes it.
		e.facing = side
	case content.BehaviorCopy:
		return e.idleCopy(hero, side, gravity, ready)
	case content.BehaviorShoot:
		// It holds its altitude and drifts in to within its reach of the hero, then fires at the ground under the hero from up to twice that.
		e.facing = side
		ty := e.floor - float32(r.Altitude) - box.H
		step := speed * secs
		b.Translate(0, clampAbs(ty-box.Y, step))
		if ready && dist <= 2*float32(r.Reach) {
			e.startWindup(side, physics.Box{X: hx - float32(r.ZoneWidth)/2, Y: hero.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		if dist > float32(r.Reach) {
			return float32(side) * speed
		}
	case content.BehaviorPulse:
		e.facing = side
		if ready && dist <= float32(r.Reach) {
			e.startWindup(side, physics.Box{X: cx - float32(r.ZoneWidth)/2, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
		}
		return 0
	case content.BehaviorMirror:
		// Out of its water the hero is out of its world: it waits.
		if e.reflected {
			return 0
		}
		e.facing = side
		if ready && dist <= float32(r.Reach) {
			e.startWindup(side, physics.Box{X: cx - float32(r.ZoneWidth)/2, Y: e.floor - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
		// It keeps to its water.
		tx := max(e.water.X+box.W/2, min(hx, e.water.Right()-box.W/2))
		return clampAbs(tx-cx, speed*secs) / secs
	case content.BehaviorGuard, content.BehaviorShell, content.BehaviorCaptain, content.BehaviorHeavy:
		if r.Behavior == content.BehaviorHeavy {
			e.facing = side
		}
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
	case content.BehaviorSwoop:
		return e.idleSwoop(hero, side, speed*secs, ready) / secs
	case content.BehaviorWall:
		e.idleWall(hero, speed*secs, ready)
	case content.BehaviorRam:
		e.facing = side
		zone := physics.Box{X: box.X, Y: box.Y, W: float32(r.ZoneWidth) + box.W, H: float32(r.ZoneHeight)}
		if side < 0 {
			zone.X = box.X - float32(r.ZoneWidth)
		}
		if ready && dist <= float32(r.Reach) && overlaps(hero, zone) {
			e.startWindup(side, zone)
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
	switch e.act() {
	case content.BehaviorLeap:
		b.VX, b.VY = e.lungeX, -r.LungeY
	case content.BehaviorGuard, content.BehaviorShell, content.BehaviorShoot, content.BehaviorPulse, content.BehaviorHeavy, content.BehaviorCaptain,
		content.BehaviorSpore, content.BehaviorGrab, content.BehaviorBrood, content.BehaviorStalled:
		// These strike their zone the moment the windup ends.
		e.setPhase(EnemyRecover)
		e.struck = overlaps(hero, e.zone)
		return e.struck
	case content.BehaviorMirror:
		e.setPhase(EnemyRecover)
		e.struck = !e.reflected && overlaps(hero, e.zone)
		return e.struck
	case content.BehaviorCharge, content.BehaviorDive, content.BehaviorSwoop, content.BehaviorWall, content.BehaviorRam, content.BehaviorSwarm, content.BehaviorAmbush:
		e.travel = 0
	case content.BehaviorBurrow:
		b.Translate(0, e.floor-b.Bounds().Bottom())
		b.VY = -r.LungeY
	}
	return false
}

// attacking flies the leap, dive or burst one step and returns true on the step it first touches hero.
func (e *enemy) attacking(hero physics.Box, grid physics.TileGrid, gravity, maxFall, pace float32) bool {
	r := e.row
	b := e.body.Body
	secs := float32(StepDuration.Seconds()) * pace
	switch e.act() {
	case content.BehaviorLeap:
		b.VY = min(b.VY+gravity*secs, maxFall)
		e.body.Move(grid, nil, nil, time.Duration(float64(StepDuration)*float64(pace)))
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
	case content.BehaviorCharge, content.BehaviorSwarm, content.BehaviorAmbush:
		x := b.Bounds().X
		b.VX = float32(e.dir) * r.LungeX
		b.VY = min(b.VY+gravity*secs, maxFall)
		e.body.Move(grid, nil, nil, time.Duration(float64(StepDuration)*float64(pace)))
		moved := abs(b.Bounds().X - x)
		// It runs the ground of its zone, which reaches its own width beyond where it stood.
		if e.travel += moved; e.travel >= e.zone.W-b.Bounds().W || moved < r.LungeX*secs/4 {
			b.VX = 0
			e.setPhase(EnemyRecover)
		}
	case content.BehaviorSwoop, content.BehaviorWall, content.BehaviorRam:
		e.flying(grid, r.LungeX*secs)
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
	if !e.shieldUp() || !frontShield(e.row.Behavior) {
		return false
	}
	box := e.box()
	cx, _ := box.Center()
	return (x-cx)*float32(e.facing) > 0 && y >= box.Y
}

// hurt lands a hit of dmg, sending the enemy off at knockback toward dir, and reports whether it beat the enemy.
func (e *enemy) hurt(dmg int, knockback float32, dir int) (defeated bool) {
	if e.dead {
		return false
	}
	e.sinceHit = 0
	if knockback != 0 {
		e.shove(float32(dir) * knockback)
	}
	if e.health -= dmg; e.health <= 0 {
		e.health, e.dead = 0, true
		return true
	}
	return false
}

func (e *enemy) view() Enemy {
	return Enemy{
		ID: e.row.ID, Behavior: e.row.Behavior, Box: e.box(), Facing: e.facing,
		Health: e.health, MaxHealth: e.row.Health, Phase: e.phase, Age: e.age,
		Hidden: e.hidden(), Shielded: e.shieldUp() && frontShield(e.row.Behavior), SinceHit: e.sinceHit,
		Slowed: e.slowed(), Rooted: e.root > 0, Rust: e.rust, Boss: e.boss, Aloft: e.aloft,
		Shell: e.shell, MaxShell: e.row.ShellHealth, Reflected: e.reflected,
		Rope: e.rope(), Cut: e.cut, Wall: e.wallDir, Holding: e.holding,
		Enhanced: e.row.Enhanced, Still: e.still(), Move: e.copy,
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
