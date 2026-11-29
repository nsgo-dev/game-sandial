package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
)

// Phase is where a hit of the basic combo stands.
type Phase uint8

const (
	// PhaseNone means no hit is under way.
	PhaseNone Phase = iota
	// PhaseWindup is before the hitbox comes out.
	PhaseWindup
	// PhaseActive is while the hitbox strikes.
	PhaseActive
	// PhaseRecovery is after it, until the next hit can start.
	PhaseRecovery
)

// Blade is what presentation may see of the thrown boomerang blade.
type Blade struct {
	Box physics.Box
	// Returning reports that it has turned back toward the hero.
	Returning bool
	// Age is how many steps it has flown.
	Age int
}

// weapon is the held weapon with its timings counted in steps.
type weapon struct {
	row                                      *content.Weapon
	interval, windup, active, window, endLag int
	hitStop                                  []int
	cooldown, skillHitStop                   int
}

func newWeapon(w *content.Weapon) weapon {
	ws := weapon{
		row:          w,
		interval:     steps(w.AttackInterval),
		windup:       steps(w.Windup),
		active:       steps(w.Active),
		window:       stepsOrZero(w.ComboWindow),
		endLag:       stepsOrZero(w.ComboEndLag),
		cooldown:     steps(w.SkillCooldown),
		skillHitStop: stepsOrZero(w.SkillHitStop),
	}
	for _, d := range w.HitStop {
		ws.hitStop = append(ws.hitStop, stepsOrZero(d))
	}
	return ws
}

// length returns the steps of combo hit i from its start to when the next hit can start; the last hit adds the combo's end lag.
func (w *weapon) length(i int) int {
	if i == w.row.Hits()-1 {
		return w.interval + w.endLag
	}
	return w.interval
}

// swing is the basic combo under way.
type swing struct {
	// hit is the current or last hit of the combo, or -1 before the first.
	hit int
	// age counts the steps since the current hit started, or is -1 between hits.
	age int
	// idle counts the steps since the last hit ended.
	idle int
	// queued is an attack pressed during a hit, which starts the next hit as soon as this one ends.
	queued bool
	dir    int
	// struck marks the dummies the current hit has landed on, which it hits only once.
	struck []bool
}

func (s *swing) cancel() { s.hit, s.age, s.queued = -1, -1, false }

func (s *swing) phase(w *weapon) Phase {
	switch {
	case s.age < 0:
		return PhaseNone
	case s.age < w.windup:
		return PhaseWindup
	case s.age < w.windup+w.active:
		return PhaseActive
	}
	return PhaseRecovery
}

// blade is the thrown boomerang blade.
type blade struct {
	live bool
	// x and y are its center.
	x, y float32
	dir  int
	// out is how far it has flown out; back reports that it has turned around.
	out    float32
	back   bool
	age    int
	struck []bool
}

func (b *blade) box(size float32) physics.Box {
	return physics.Box{X: b.x - size/2, Y: b.y - size/2, W: size, H: size}
}

// nearestFoe returns the horizontal direction to the nearest standing dummy within the auto-face range, or 0 when none is.
func (r *Run) nearestFoe() int {
	hx, hy := r.body.Bounds().Center()
	best, dir := float32(r.autoFace)*float32(r.autoFace), 0
	for _, d := range r.dummies {
		if !d.standing() {
			continue
		}
		dx, dy := d.box().Center()
		dx, dy = dx-hx, dy-hy
		if dist := dx*dx + dy*dy; dist <= best && dx != 0 {
			best = dist
			dir = 1
			if dx < 0 {
				dir = -1
			}
		}
	}
	return dir
}

// faceFoe turns the hero toward the nearest enemy, if one is in range, and returns where it faces.
func (r *Run) faceFoe() int {
	if dir := r.nearestFoe(); dir != 0 {
		r.facing = dir
	}
	return r.facing
}

// stepSwing advances the combo by a step and starts a hit when attack is pressed: at once between hits, continuing the combo within its window, or as soon as the current hit ends.
func (r *Run) stepSwing(attack bool) {
	s, w := &r.swing, &r.weapon
	switch {
	case s.age >= 0:
		if s.age++; s.age >= w.length(s.hit) {
			s.age, s.idle = -1, 0
			if s.queued {
				s.queued = false
				r.startHit((s.hit + 1) % w.row.Hits())
			}
		}
	default:
		s.idle++
	}
	if !attack {
		return
	}
	if s.age >= 0 {
		s.queued = true
		return
	}
	next := 0
	if s.hit >= 0 && s.hit < w.row.Hits()-1 && s.idle <= w.window {
		next = s.hit + 1
	}
	r.startHit(next)
}

func (r *Run) startHit(i int) {
	s := &r.swing
	s.hit, s.age, s.dir = i, 0, r.faceFoe()
	clear(s.struck)
}

// hitbox returns the box the current hit strikes: from the hero's middle to reach beyond its front, hitHeight tall about its middle.
func (r *Run) hitbox() physics.Box {
	b := r.body.Bounds()
	cx, cy := b.Center()
	w, h := b.W/2+float32(r.weapon.row.Reach), float32(r.weapon.row.HitHeight)
	x := cx
	if r.swing.dir < 0 {
		x = cx - w
	}
	return physics.Box{X: x, Y: cy - h/2, W: w, H: h}
}

// throw starts the skill when it is ready: the hero turns to the nearest enemy, throws the blade that way and hops back from it.
func (r *Run) throw() {
	w := r.weapon.row
	if w.Skill != content.SkillBoomerang || !r.skillReady() {
		return
	}
	r.swing.cancel()
	dir := r.faceFoe()
	cx, cy := r.body.Bounds().Center()
	r.blade = blade{live: true, x: cx, y: cy, dir: dir, struck: r.blade.struck}
	clear(r.blade.struck)
	r.skillAge = 0
	r.hop = 0
	r.body.VX = -float32(dir) * w.SkillHopX
	r.body.VY = -w.SkillHopY
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
}

func (r *Run) skillReady() bool { return r.skillAge < 0 || r.skillAge >= r.weapon.cooldown }

// stepBlade flies the blade out to its range, then back to the hero, who catches it.
func (r *Run) stepBlade() {
	b, w := &r.blade, r.weapon.row
	if !b.live {
		return
	}
	b.age++
	v := w.SkillSpeed * float32(StepDuration.Seconds())
	if !b.back {
		b.x += float32(b.dir) * v
		if b.out += v; b.out >= float32(w.SkillRange) {
			b.back = true
			clear(b.struck)
		}
		return
	}
	hx, hy := r.body.Bounds().Center()
	dx, dy := hx-b.x, hy-b.y
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	if dist <= v {
		b.live = false
		return
	}
	b.x += dx / dist * v
	b.y += dy / dist * v
}

// strikeDummies lands the active hit and the blade on the dummies they touch, and returns the longest hit stop of what landed.
func (r *Run) strikeDummies() (stop int) {
	w := &r.weapon
	land := func(d *dummy, dmg int, knockback float32, dir int, source string) {
		broke := d.hurt(dmg, knockback, dir)
		r.events = append(r.events, Event{Kind: EventHit, Damage: dmg, Source: source, Target: d.row.ID})
		if broke {
			r.events = append(r.events, Event{Kind: EventBreak, Source: source, Target: d.row.ID})
		}
	}
	active := r.swing.phase(w) == PhaseActive
	box := r.hitbox()
	size := float32(w.row.SkillSize)
	for i, d := range r.dummies {
		if !d.standing() {
			continue
		}
		hurt := d.box()
		if active && !r.swing.struck[i] && overlaps(box, hurt) {
			r.swing.struck[i] = true
			h := r.swing.hit
			land(d, w.row.Damage[h], w.row.Knockback[h], r.swing.dir, w.row.ID)
			stop = max(stop, w.hitStop[h])
		}
		if b := &r.blade; b.live && !b.struck[i] && overlaps(b.box(size), hurt) {
			b.struck[i] = true
			dir := b.dir
			if b.back {
				dir = -dir
			}
			land(d, w.row.SkillDamage, w.row.SkillKnockback, dir, w.row.ID+"/skill")
			stop = max(stop, w.skillHitStop)
		}
	}
	return stop
}

// stepDummies moves the dummies and lands the slams that come due on the hero when it stands in their danger zone.
func (r *Run) stepDummies() {
	hero := r.body.Bounds()
	for _, d := range r.dummies {
		if d.step(r.grid, r.gravity, r.maxFall) && overlaps(hero, d.zone()) {
			r.events = r.vitals.hit(Attack{Damage: d.row.Damage, Source: d.row.ID}, r.events)
		}
	}
}

// collectSignals gathers the attack signal of every dummy winding up a slam.
func (r *Run) collectSignals() {
	r.signals = r.signals[:0]
	for _, d := range r.dummies {
		if age, ok := d.winding(); ok {
			r.signals = append(r.signals, Signal{Attacker: d.box(), Zone: d.zone(), Age: age, Windup: d.windup})
		}
	}
}
