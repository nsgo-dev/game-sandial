package sim

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Fog is what presentation and bots may see of the fog a spore cap leaves where it falls: its box and how many steps it still hangs.
type Fog struct {
	Box  physics.Box
	Left int
}

// fog hangs where a spore cap fell, dealing damage for every interval of steps the hero stays in it.
type fog struct {
	box                    physics.Box
	left, inside, interval int
	damage                 int
	source                 string
}

// grip is a vine mech's hold on the hero: age counts the steps it has held, and struggle the presses of dodge made against it.
type grip struct {
	by            *enemy
	age, struggle int
}

// leaveFog hangs the fog of e, a spore cap, over the ground where it fell.
func (r *Run) leaveFog(e *enemy) {
	row := e.row
	box := e.box()
	cx, _ := box.Center()
	w, h := float32(row.FogWidth), float32(row.FogHeight)
	r.fogs = append(r.fogs, fog{
		box:  physics.Box{X: cx - w/2, Y: box.Bottom() - h, W: w, H: h},
		left: steps(row.FogDuration), interval: steps(row.FogInterval), damage: row.FogDamage,
		source: row.ID + "/" + content.MoveFog,
	})
}

// stepFogs thins each fog by a step and deals its damage once the hero has stayed in it for its interval; a dodge's invulnerable time passes through it unharmed.
func (r *Run) stepFogs() {
	hero := r.body.Bounds()
	kept := r.fogs[:0]
	for _, f := range r.fogs {
		if f.left--; f.left <= 0 {
			continue
		}
		if !overlaps(hero, f.box) {
			f.inside = 0
		} else if f.inside++; f.inside >= f.interval {
			f.inside = 0
			if !r.vitals.invulnerableNow() {
				r.hurt(Attack{Damage: f.damage, Source: f.source, tick: true})
			}
		}
		kept = append(kept, f)
	}
	r.fogs = kept
}

// Fogs returns the spore fog hanging in the room. The slice is new on every call.
func (r *Run) Fogs() []Fog {
	out := make([]Fog, len(r.fogs))
	for i, f := range r.fogs {
		out[i] = Fog{Box: f.box, Left: f.left}
	}
	return out
}

// seize has e, a vine mech whose lash landed, hold the hero where it stands, ending whatever it was doing.
func (r *Run) seize(e *enemy) {
	r.grip = &grip{by: e}
	e.holding = true
	r.swing.cancel()
	r.hop, r.charging, r.dash, r.vaulting = -1, -1, -1, false
	r.body.VX, r.body.VY = 0, 0
	r.events = append(r.events, Event{Kind: EventGrab, Source: e.source()})
}

// stepGrip holds the hero a step, counting a press of dodge as a struggle, squeezes it every squeeze interval and lets it go once it has struggled free, the hold has run its time or the mech has fallen.
func (r *Run) stepGrip(struggle bool) {
	g := r.grip
	row := g.by.row
	g.age++
	if struggle {
		g.struggle++
	}
	r.body.VX, r.body.VY = 0, 0
	switch {
	case g.by.dead:
		r.release(false)
	case g.struggle >= row.BreakFree:
		r.release(true)
	case g.age >= steps(row.GrabHold):
		r.release(false)
	case g.age%steps(row.SqueezeInterval) == 0:
		r.hurt(Attack{Damage: row.SqueezeDamage, Source: row.ID + "/" + content.MoveSqueeze, from: g.by, tick: true})
	}
}

// release lets the hero go; struggling free, it breaks out with a dodge's invulnerable dash away from the mech.
func (r *Run) release(free bool) {
	e := r.grip.by
	r.grip = nil
	e.holding = false
	if !e.dead {
		e.setPhase(EnemyRecover)
	}
	if !free {
		return
	}
	r.events = append(r.events, Event{Kind: EventBreakFree, Source: e.source()})
	hx, _ := r.body.Bounds().Center()
	ex, _ := e.box().Center()
	r.vitals.dodgeAge = 0
	r.startDash(Input{MoveX: float32(-sideOf(ex - hx))})
}

// stepBrood calls more of a brood's summons to its sides every summon interval while fewer than its cap of them stand.
func (r *Run) stepBrood(e *enemy) {
	row := e.row
	live := e.called[:0]
	for _, c := range e.called {
		if !c.dead {
			live = append(live, c)
		}
	}
	e.called = live
	if len(live) >= row.SummonCap {
		e.sinceCall = 0
		return
	}
	if e.sinceCall++; e.sinceCall < steps(row.SummonInterval) {
		return
	}
	e.sinceCall = 0
	r.call(e, min(row.SummonCount, row.SummonCap-len(live)))
}

// spread is how near the i-th of n swarm members holds off from the hero, as a share of its reach, so a pack fans out.
func spread(i, n int) float32 {
	return 0.3 + 0.6*(float32(i)+0.5)/float32(max(n, 1))
}

// landed reports whether events, those of a hit just resolved, hold the hero hurt or a salt shell broken by it rather than a dodge.
func landed(events []Event) bool {
	for _, e := range events {
		if e.Kind == EventHurt || e.Kind == EventShellBreak {
			return true
		}
	}
	return false
}

// strikeHero lands e's attack on the hero, and for a vine mech's lash that lands, its hold.
func (r *Run) strikeHero(e *enemy) {
	n := len(r.events)
	r.hurt(Attack{Damage: e.row.Damage, Source: e.source(), from: e})
	if e.row.Behavior == content.BehaviorGrab && r.grip == nil && r.vitals.health > 0 && landed(r.events[n:]) {
		r.seize(e)
	}
}

// climbHop is the speed a rust forest walker hops at to rise the terrain's climbHeight over wreckage in its way.
func (r *Run) climbHop() float32 {
	return float32(math.Sqrt(float64(2 * r.gravity * float32(r.content.Terrain.ClimbHeight))))
}
