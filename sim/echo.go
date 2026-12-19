package sim

import (
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Afterimage is what presentation may see of a gnomon blade's afterimage, posed as the hero would be in the hit it repeats.
type Afterimage struct {
	Pose Hero
	// Recording reports that it still takes in the hero's attacks, and Echo one the afterimage of a relic left.
	Recording, Echo bool
}

// replay is a hit of the hero's an afterimage repeats once its age reaches at.
type replay struct {
	at, hit, aim, dir int
	air               bool
}

// afterimage is the gnomon blade's Echo: a figure standing where the skill left it, which takes in each basic attack the hero starts for record steps and repeats it delay steps later. Its hits are skill hits of one volley.
type afterimage struct {
	box                physics.Box
	facing             int
	age, record, delay int
	boost              float64
	queue              []replay
	swing              swing
	volley             volley
}

// castEcho uses the gnomon blade's Echo: it leaves an afterimage where the hero stands, and the hero fights on.
func (r *Run) castEcho() {
	w := r.weapon.row
	r.spendSkill()
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	boost := r.thrown()
	x, y := r.body.Bounds().Center()
	air := !r.body.Grounded
	r.echoLater(x, y, r.facing, boost, air)
	r.leaveAfterimage(x, y, r.facing, boost, false)
}

// leaveAfterimage stands an afterimage the hero's size with its middle at x, y, facing dir.
func (r *Run) leaveAfterimage(x, y float32, dir int, boost float64, echo bool) {
	w := r.weapon.row
	hb := r.body.Bounds()
	a := afterimage{
		box: physics.Box{X: x - hb.W/2, Y: y - hb.H/2, W: hb.W, H: hb.H}, facing: dir,
		record: steps(w.SkillRecord), delay: steps(w.SkillDelay), boost: boost,
		volley: newVolley(r.foes(), echo),
	}
	a.swing.cancel()
	a.swing.struck = make([]bool, r.foes())
	r.afterimages = append(r.afterimages, a)
}

// recordHit has every afterimage still recording take in the hit the hero just started.
func (r *Run) recordHit() {
	s := &r.swing
	for i := range r.afterimages {
		a := &r.afterimages[i]
		if a.age < a.record {
			a.queue = append(a.queue, replay{at: a.age + a.delay, hit: s.hit, aim: s.aim, dir: s.dir, air: s.air})
		}
	}
}

// stepAfterimages runs each afterimage's repeated hit on and starts the next once it comes due, dropping the afterimages that have nothing left to repeat.
func (r *Run) stepAfterimages() {
	w := &r.weapon
	kept := r.afterimages[:0]
	for i := range r.afterimages {
		a := &r.afterimages[i]
		a.age++
		if s := &a.swing; s.age >= 0 {
			if s.age++; s.age >= w.length(s.hit, s.aim) {
				s.age = -1
			}
		}
		if len(a.queue) > 0 && a.age >= a.queue[0].at {
			p := a.queue[0]
			a.queue = a.queue[1:]
			s := &a.swing
			s.hit, s.age, s.aim, s.dir, s.air = p.hit, 0, p.aim, p.dir, p.air
			clear(s.struck)
			a.facing = p.dir
		}
		if a.age < a.record || len(a.queue) > 0 || a.swing.age >= 0 {
			kept = append(kept, *a)
		}
	}
	r.afterimages = kept
}

// strikeAfterimages lands each afterimage's active hit on foe i at hurt, once a hit, and returns the longest hit stop of what landed.
func (r *Run) strikeAfterimages(i int, hurt physics.Box) (stop int) {
	w := &r.weapon
	for k := range r.afterimages {
		a := &r.afterimages[k]
		s := &a.swing
		if s.phase(w) != PhaseActive || s.struck[i] || !overlaps(hitboxAt(a.box, w.row, s.dir, s.aim), hurt) {
			continue
		}
		s.struck[i] = true
		dmg, kb := w.hitNumbers(s.hit, s.aim)
		x, y := a.box.Center()
		r.landOn(i, strike{
			damage: dmg, knockback: kb, dir: s.dir, x: x, y: y, source: w.row.ID + "/skill",
			skill: true, air: s.air, boost: a.boost, breakShield: w.row.BreaksShield(), volley: &a.volley,
		})
		stop = max(stop, w.skillHitStop)
	}
	return stop
}

// Afterimages returns the gnomon blade's afterimages. The slice is new on every call.
func (r *Run) Afterimages() []Afterimage {
	var out []Afterimage
	w := &r.weapon
	for i := range r.afterimages {
		a := &r.afterimages[i]
		s := &a.swing
		p := Hero{Box: a.box, Facing: a.facing, Grounded: !s.air, Phase: s.phase(w)}
		if p.Phase != PhaseNone {
			p.Hit, p.SwingAge, p.Aim = s.hit+1, s.age, s.aim
		}
		if p.Phase == PhaseActive {
			p.Strike = hitboxAt(a.box, w.row, s.dir, s.aim)
		}
		out = append(out, Afterimage{Pose: p, Recording: a.age < a.record, Echo: a.volley.echo})
	}
	return out
}
