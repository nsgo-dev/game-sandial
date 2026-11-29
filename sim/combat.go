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
	// Echo reports a blade an afterimage threw.
	Echo bool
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
	// struck marks the dummies, then the enemies, the current hit has landed on, which it hits only once.
	struck []bool
	// air reports a hit started in the air, and whirled that its whirlwind has blown.
	air, whirled bool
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
	// hit marks every foe it has struck on either leg, hits counts them, and refunded reports that it has given back cooldown.
	hit      []bool
	hits     int
	refunded bool
	// echo reports a blade the afterimage threw; boost and air are its throw's extra damage and whether it was thrown in the air.
	echo  bool
	boost float64
	air   bool
}

func (b *blade) box(size float32) physics.Box {
	return physics.Box{X: b.x - size/2, Y: b.y - size/2, W: size, H: size}
}

// nearestFoe returns the horizontal direction to the nearest standing dummy or enemy within the auto-face range, or 0 when none is.
func (r *Run) nearestFoe() int {
	hx, hy := r.body.Bounds().Center()
	best, dir := float32(r.autoFace)*float32(r.autoFace), 0
	consider := func(b physics.Box) {
		dx, dy := b.Center()
		dx, dy = dx-hx, dy-hy
		if dist := dx*dx + dy*dy; dist <= best && dx != 0 {
			best = dist
			dir = 1
			if dx < 0 {
				dir = -1
			}
		}
	}
	for _, d := range r.dummies {
		if d.standing() {
			consider(d.box())
		}
	}
	for _, e := range r.enemies {
		if e.hittable() {
			consider(e.box())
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
	s.air, s.whirled = !r.body.Grounded, false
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
	air := !r.body.Grounded
	r.skillAge = 0
	r.hop = 0
	r.body.VX = -float32(dir) * w.SkillHopX
	r.body.VY = -w.SkillHopY
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	r.throwBlade(cx, cy, dir, r.thrown(dir), air, false)
}

// throwBlade sets a blade flying from x, y toward dir.
func (r *Run) throwBlade(x, y float32, dir int, boost float64, air, echo bool) {
	n := r.foes()
	r.blades = append(r.blades, blade{live: true, x: x, y: y, dir: dir, struck: make([]bool, n), hit: make([]bool, n), boost: boost, air: air, echo: echo})
}

// stepEchoes throws the blades of afterimages whose wait is over, from where the hero threw.
func (r *Run) stepEchoes() {
	kept := r.echoes[:0]
	for _, e := range r.echoes {
		if e.left--; e.left > 0 {
			kept = append(kept, e)
			continue
		}
		r.events = append(r.events, Event{Kind: EventSkill, Source: r.weapon.row.ID + "/echo"})
		r.throwBlade(e.x, e.y, e.dir, e.boost, e.air, true)
	}
	r.echoes = kept
}

func (r *Run) foes() int { return len(r.dummies) + len(r.enemies) }

func (r *Run) skillReady() bool { return r.skillAge < 0 || r.skillAge >= r.weapon.cooldown }

// stepBlades flies each blade out to its range, then back to the hero, who catches it.
func (r *Run) stepBlades() {
	kept := r.blades[:0]
	for i := range r.blades {
		if r.stepBlade(&r.blades[i]); r.blades[i].live {
			kept = append(kept, r.blades[i])
		}
	}
	r.blades = kept
}

func (r *Run) stepBlade(b *blade) {
	w := r.weapon.row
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

// strikeFoes lands the active hit and the blade on the dummies and enemies they touch, and returns the longest hit stop of what landed. A shield that blocks a hit stops its damage but not its hit stop.
func (r *Run) strikeFoes() (stop int) {
	w := &r.weapon
	active := r.swing.phase(w) == PhaseActive
	box := r.hitbox()
	size := float32(w.row.SkillSize)
	hx, hy := r.body.Bounds().Center()
	n := len(r.dummies)
	// land lands s on foe i.
	land := func(i int, s strike) {
		if i < n {
			d := r.dummies[i]
			r.events = append(r.events, Event{Kind: EventHit, Damage: s.damage, Source: s.source, Target: d.row.ID})
			if d.hurt(s.damage, s.knockback, s.dir) {
				r.events = append(r.events, Event{Kind: EventBreak, Source: s.source, Target: d.row.ID})
			}
			return
		}
		s.foe = i
		r.land(r.enemies[i-n], s)
	}
	for i := range n + len(r.enemies) {
		var hurt physics.Box
		if i < n {
			if !r.dummies[i].standing() {
				continue
			}
			hurt = r.dummies[i].box()
		} else {
			if !r.enemies[i-n].hittable() {
				continue
			}
			hurt = r.enemies[i-n].box()
		}
		if active && !r.swing.struck[i] && overlaps(box, hurt) {
			r.swing.struck[i] = true
			h := r.swing.hit
			land(i, strike{damage: w.row.Damage[h], knockback: w.row.Knockback[h], dir: r.swing.dir, x: hx, y: hy, source: w.row.ID, air: r.swing.air})
			stop = max(stop, w.hitStop[h])
		}
		for k := range r.blades {
			b := &r.blades[k]
			if !b.live || b.struck[i] || !overlaps(b.box(size), hurt) {
				continue
			}
			b.struck[i] = true
			dir := b.dir
			if b.back {
				dir = -dir
			}
			land(i, strike{damage: w.row.SkillDamage, knockback: w.row.SkillKnockback, dir: dir, x: b.x, y: b.y, source: w.row.ID + "/skill", skill: true, air: b.air, boost: b.boost, blade: b})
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
			r.hurt(Attack{Damage: d.row.Damage, Source: d.row.ID})
		}
	}
}

// placeEnemies places the pack of row that a room glyph at col and rowIdx stands: side by side about the tile, each ready to attack a little after the one before.
func (r *Run) placeEnemies(row *content.Enemy, col, rowIdx int) {
	floor := float32(rowIdx+1) * r.tile
	center := float32(col)*r.tile + r.tile/2
	n := row.Pack
	for i := range n {
		x := center + (float32(i)-float32(n-1)/2)*float32(row.Width)*1.6
		interval := steps(row.AttackInterval)
		r.enemies = append(r.enemies, newEnemy(row, x, floor, interval-i*interval/n))
	}
}

// stepEnemies moves the enemies and lands the attacks that touch the hero.
func (r *Run) stepEnemies() {
	hero := r.body.Bounds()
	interval := r.slowedInterval()
	for _, e := range r.enemies {
		if e.step(hero, r.grid, r.gravity, r.maxFall, interval) {
			r.hurt(Attack{Damage: e.row.Damage, Source: e.source()})
		}
	}
	r.stepRust()
}

// collectSignals gathers the attack signal of every dummy, enemy and boss winding up a strike.
func (r *Run) collectSignals() {
	r.signals = r.signals[:0]
	for _, d := range r.dummies {
		if age, ok := d.winding(); ok {
			r.signals = append(r.signals, Signal{Attacker: d.box(), Zone: d.zone(), Age: age, Windup: d.windup, Source: d.row.ID})
		}
	}
	for _, e := range r.enemies {
		if age, ok := e.winding(); ok && !e.boss {
			r.signals = append(r.signals, Signal{Attacker: e.box(), Zone: e.zone, Age: age, Windup: e.windup, Source: e.source()})
		}
	}
	r.bossSignals()
}
