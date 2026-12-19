package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Dummy is what presentation and bots may see of a dummy.
type Dummy struct {
	ID string
	// Box is its hurtbox in game points.
	Box               physics.Box
	Health, MaxHealth int
	// Broken reports that its health ran out and it waits to stand up again.
	Broken bool
	// SinceHit is how many steps ago a hit last landed on it, or -1 before the first.
	SinceHit int
}

// Signal is the unified attack signal of one attacker winding up a strike at the hero: its outline changes color and flashes, and the ground it will strike is hatched.
type Signal struct {
	// Attacker is the box of whoever winds up.
	Attacker physics.Box
	// Zone is the danger zone the strike will land on, empty for a strike without one.
	Zone physics.Box
	// Age is how many steps the windup has run of its Windup.
	Age, Windup int
	// Source names the attacker and its move, as the hit will report it.
	Source string
}

// dummy is one dummy of a room: a body that slides under knockback, breaks, stands up again and, for a sparring dummy, slams the ground on a timer.
type dummy struct {
	row  *content.Dummy
	body *physics.CharacterBody
	// spawnX and spawnY are where it stands up again.
	spawnX, spawnY float32
	health         int
	// broken counts the steps since it broke, or -1 while it stands.
	broken int
	// sinceHit counts the steps since a hit last landed, or -1 before the first.
	sinceHit int
	// clock counts the steps of its attack cycle; the windup is its last windup steps.
	clock                   int
	interval, windup, stand int
}

func newDummy(row *content.Dummy, col, rowIdx int, tile float32) *dummy {
	w, h := float32(row.Width), float32(row.Height)
	x, y := float32(col)*tile+(tile-w)/2, float32(rowIdx+1)*tile-h
	d := &dummy{
		row:      row,
		body:     physics.NewCharacterBody(physics.NewBoxBody(x, y, w, h)),
		spawnX:   x,
		spawnY:   y,
		health:   row.Health,
		broken:   -1,
		sinceHit: -1,
		stand:    steps(row.Respawn),
	}
	if row.Damage > 0 {
		d.interval, d.windup = steps(row.AttackInterval), steps(row.Windup)
	}
	return d
}

func (d *dummy) box() physics.Box { return d.body.Body.Bounds() }

func (d *dummy) standing() bool { return d.broken < 0 }

// zone returns the ground the dummy's slam strikes: centered under it, up from its feet.
func (d *dummy) zone() physics.Box {
	b := d.box()
	cx := b.X + b.W/2
	w, h := float32(d.row.ZoneWidth), float32(d.row.ZoneHeight)
	return physics.Box{X: cx - w/2, Y: b.Bottom() - h, W: w, H: h}
}

// winding reports whether the dummy is winding up a slam, and how far in.
func (d *dummy) winding() (age int, ok bool) {
	if d.interval == 0 || !d.standing() {
		return 0, false
	}
	age = d.clock - (d.interval - d.windup)
	return age, age >= 0
}

// step moves the dummy one step: knockback slides to a stop, a broken dummy counts to standing up, and a sparring dummy's clock runs. It returns true on the step its slam lands.
func (d *dummy) step(grid physics.TileGrid, gravity, maxFall float32) (slam bool) {
	secs := float32(StepDuration.Seconds())
	b := d.body.Body
	b.VX = approach(b.VX, 0, d.row.Friction*secs)
	b.VY = min(b.VY+gravity*secs, maxFall)
	d.body.Move(grid, nil, nil, StepDuration)
	if d.sinceHit >= 0 {
		d.sinceHit++
	}
	if !d.standing() {
		if d.broken++; d.broken >= d.stand {
			d.health, d.broken, d.clock = d.row.Health, -1, 0
			at := b.Bounds()
			b.Translate(d.spawnX-at.X, d.spawnY-at.Y)
			b.VX, b.VY = 0, 0
		}
		return false
	}
	if d.interval == 0 {
		return false
	}
	if d.clock++; d.clock >= d.interval {
		d.clock = 0
		return true
	}
	return false
}

// hurt takes dmg from the dummy and sends it off at knockback points per second toward dir, reporting whether it broke.
func (d *dummy) hurt(dmg int, knockback float32, dir int) (broke bool) {
	d.sinceHit = 0
	d.body.Body.VX = float32(dir) * knockback
	if d.health -= dmg; d.health <= 0 {
		d.health, d.broken, d.clock = 0, 0, 0
		return true
	}
	return false
}

func (d *dummy) view() Dummy {
	return Dummy{ID: d.row.ID, Box: d.box(), Health: d.health, MaxHealth: d.row.Health, Broken: !d.standing(), SinceHit: d.sinceHit}
}

// approach moves v toward target by at most delta.
func approach(v, target, delta float32) float32 {
	if v < target {
		return min(v+delta, target)
	}
	return max(v-delta, target)
}
