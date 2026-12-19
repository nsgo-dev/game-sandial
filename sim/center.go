package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// The moves a gatekeeper copies from the hero, which hits on the hero report after its id: a strike ahead, an up strike, a down strike, a dodge and a skill.
const (
	CopySlash  = content.CopySlash
	CopyRise   = content.CopyRise
	CopyPlunge = content.CopyPlunge
	CopyDash   = content.CopyDash
	CopyThrow  = content.CopyThrow
)

// stepStalled blinks a time-stalled figure that a hit has woken to blinkGap behind the hero, once its attack interval allows, and winds up its strike back at the hero from there.
func (r *Run) stepStalled(e *enemy) {
	if !e.provoked || e.phase != EnemyIdle || e.ready < e.interval || e.pace() == 0 {
		return
	}
	row := e.row
	hero := r.body.Bounds()
	hx, _ := hero.Center()
	w, h := float32(row.Width), float32(row.Height)
	place := func(side int) physics.Box {
		cx := hx + float32(side)*(hero.W/2+float32(row.BlinkGap)+w/2)
		return physics.Box{X: cx - w/2, Y: hero.Bottom() - h, W: w, H: h}
	}
	// Behind the hero, or before it when a wall stands behind.
	side := -r.facing
	to := place(side)
	if !free(r.grid, to) && free(r.grid, place(-side)) {
		side = -side
		to = place(side)
	}
	b := e.body.Body
	from := b.Bounds()
	b.Translate(to.X-from.X, to.Y-from.Y)
	b.VX, b.VY, e.push = 0, 0, 0
	r.unstick(e)
	e.provoked = false
	r.events = append(r.events, Event{Kind: EventBlink, Source: row.ID})
	box := e.box()
	dir := -side
	x := box.Right()
	if dir < 0 {
		x = box.X - float32(row.ZoneWidth)
	}
	e.startWindup(dir, physics.Box{X: x, Y: box.Bottom() - float32(row.ZoneHeight), W: float32(row.ZoneWidth), H: float32(row.ZoneHeight)})
}

// idleCopy moves a gatekeeper into reach of the move it copies and winds that move up; it returns the walking speed.
func (e *enemy) idleCopy(hero physics.Box, side int, gravity float32, ready bool) (walk float32) {
	r := e.row
	b := e.body.Body
	box := b.Bounds()
	cx, _ := box.Center()
	hx, _ := hero.Center()
	dist := abs(hx - cx)
	e.facing = side
	// front is the ground w wide in front of it, h tall.
	front := func(w, h float32) physics.Box {
		x := box.Right()
		if side < 0 {
			x = box.X - w
		}
		return physics.Box{X: x, Y: box.Bottom() - h, W: w, H: h}
	}
	reach := float32(r.Reach)
	var zone physics.Box
	switch e.copy {
	case CopyRise:
		zone = front(float32(r.ZoneWidth), float32(r.RiseHeight))
	case CopyThrow:
		reach = float32(r.ThrowRange) * 0.8
		zone = front(float32(r.ThrowRange), float32(r.ZoneHeight))
	case CopyDash:
		// The zone is the ground it runs, from where it stands to the end of its dash.
		reach = float32(r.DashLength) * 0.7
		zone = front(float32(r.DashLength), float32(r.ZoneHeight))
		if side > 0 {
			zone.X = box.X
		}
		zone.W += box.W
	case CopyPlunge:
		// It leaps from as far as its leap carries, aiming to land where the hero stands.
		air := 2 * r.LungeY / gravity
		reach = r.LungeX * air * 0.8
		if ready && dist <= reach && b.Grounded {
			e.lungeX = float32(side) * min(r.LungeX, dist/air)
			land := cx + e.lungeX*air
			e.startWindup(side, physics.Box{X: land - float32(r.ZoneWidth)/2, Y: box.Bottom() - float32(r.ZoneHeight), W: float32(r.ZoneWidth), H: float32(r.ZoneHeight)})
			return 0
		}
	default:
		zone = front(float32(r.ZoneWidth), float32(r.ZoneHeight))
	}
	if e.copy != CopyPlunge && ready && dist <= reach && b.Grounded {
		e.startWindup(side, zone)
		return 0
	}
	if dist > reach*0.8 {
		return float32(side) * float32(r.Speed)
	}
	return 0
}

// act is the behavior whose attack the enemy's attack under way plays: a gatekeeper's plunge leaps, its dash charges and its other moves strike their zone at once, like a guard's snap.
func (e *enemy) act() string {
	if e.row.Behavior != content.BehaviorCopy {
		return e.row.Behavior
	}
	switch e.copy {
	case CopyPlunge:
		return content.BehaviorLeap
	case CopyDash:
		return content.BehaviorCharge
	}
	return content.BehaviorGuard
}

// copyable is the move a gatekeeper copies next: the hero's last in the room, or a slash before it has made one.
func (r *Run) copyable() string {
	if r.lastMove == "" {
		return CopySlash
	}
	return r.lastMove
}
