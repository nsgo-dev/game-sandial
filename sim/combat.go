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
	cooldown, skillHitStop, charge           int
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
		charge:       stepsOrZero(w.SkillCharge),
	}
	for _, d := range w.HitStop {
		ws.hitStop = append(ws.hitStop, stepsOrZero(d))
	}
	return ws
}

// length returns the steps of combo hit i struck toward aim from its start to when the next hit can start; the last hit of the combo adds its end lag, and an up or down strike, a hit of its own, adds none.
func (w *weapon) length(i, aim int) int {
	if aim == AimAhead && i == w.row.Hits()-1 {
		return w.interval + w.endLag
	}
	return w.interval
}

// hitNumbers returns the damage and knockback of combo hit i, or of the up or down strike when aim is one.
func (w *weapon) hitNumbers(i, aim int) (int, float32) {
	switch aim {
	case AimUp:
		return w.row.UpDamage, w.row.UpKnockback
	case AimDown:
		return w.row.DownDamage, w.row.DownKnockback
	}
	return w.row.Damage[i], w.row.Knockback[i]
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
	// aim is where the current hit strikes: AimUp, AimDown or AimAhead.
	aim int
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
	// volley marks every foe it has struck on either leg; boost and air are its throw's extra damage and whether it was thrown in the air.
	volley
	boost float64
	air   bool
}

func (b *blade) box(size float32) physics.Box {
	return physics.Box{X: b.x - size/2, Y: b.y - size/2, W: size, H: size}
}

// sideOf returns -1 for a negative v and 1 otherwise.
func sideOf(v float32) int {
	if v < 0 {
		return -1
	}
	return 1
}

// stepSwing advances the combo by a step and starts a hit when attack is pressed: at once between hits, continuing the combo within its window, or as soon as the current hit ends.
func (r *Run) stepSwing(attack bool) {
	s, w := &r.swing, &r.weapon
	switch {
	case s.age >= 0:
		if s.age++; s.age >= w.length(s.hit, s.aim) {
			s.age, s.idle = -1, 0
			if s.queued {
				s.queued = false
				next := (s.hit + 1) % w.row.Hits()
				if s.aim != AimAhead {
					next = 0
				}
				r.startHit(next)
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
	if s.aim == AimAhead && s.hit >= 0 && s.hit < w.row.Hits()-1 && s.idle <= w.window {
		next = s.hit + 1
	}
	r.startHit(next)
}

// The ways a hit strikes: ahead of the hero, up, or down from the air.
const (
	AimAhead = 0
	AimUp    = 1
	AimDown  = -1
)

// startHit starts hit i of the combo where the hero faces, or an up or down strike in its place when the stick is held that way; down only strikes in the air.
func (r *Run) startHit(i int) {
	s := &r.swing
	s.hit, s.age, s.dir, s.aim = i, 0, r.facing, AimAhead
	switch y := r.held.MoveY; {
	case y >= r.aimThreshold:
		s.hit, s.aim = 0, AimUp
	case y <= -r.aimThreshold && !r.body.Grounded:
		s.hit, s.aim = 0, AimDown
	}
	s.air, s.whirled = !r.body.Grounded, false
	clear(s.struck)
	switch s.aim {
	case AimUp:
		r.lastMove = CopyRise
	case AimDown:
		r.lastMove = CopyPlunge
	default:
		r.lastMove = CopySlash
	}
	r.recordHit()
}

// hitbox returns the box the current hit strikes: ahead, from the hero's middle to reach beyond its front, hitHeight tall about its middle; up or down, from its middle to the strike's reach beyond its top or bottom, the strike's width wide about its middle.
func (r *Run) hitbox() physics.Box {
	return hitboxAt(r.body.Bounds(), r.weapon.row, r.swing.dir, r.swing.aim)
}

// hitboxAt returns the box a hit of row toward dir and aim strikes from a figure standing at b, as hitbox describes.
func hitboxAt(b physics.Box, row *content.Weapon, dir, aim int) physics.Box {
	cx, cy := b.Center()
	switch aim {
	case AimUp:
		w, h := float32(row.UpWidth), b.H/2+float32(row.UpReach)
		return physics.Box{X: cx - w/2, Y: cy - h, W: w, H: h}
	case AimDown:
		w, h := float32(row.DownWidth), b.H/2+float32(row.DownReach)
		return physics.Box{X: cx - w/2, Y: cy, W: w, H: h}
	}
	w, h := b.W/2+float32(row.Reach), float32(row.HitHeight)
	x := cx
	if dir < 0 {
		x = cx - w
	}
	return physics.Box{X: x, Y: cy - h/2, W: w, H: h}
}

// throw starts the boomerang: the hero throws the blade where it faces and hops back from it.
func (r *Run) throw() {
	w := r.weapon.row
	r.swing.cancel()
	dir := r.facing
	cx, cy := r.body.Bounds().Center()
	air := !r.body.Grounded
	r.spendSkill()
	r.hop, r.hopDir, r.vaulting = 0, -dir, false
	r.body.VX = -float32(dir) * w.SkillHopX
	r.body.VY = -w.SkillHopY
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	boost := r.thrown()
	r.echoLater(cx, cy, dir, boost, air)
	r.throwBlade(cx, cy, dir, boost, air, false)
}

// throwBlade sets a blade flying from x, y toward dir.
func (r *Run) throwBlade(x, y float32, dir int, boost float64, air, echo bool) {
	n := r.foes()
	r.blades = append(r.blades, blade{live: true, x: x, y: y, dir: dir, struck: make([]bool, n), volley: newVolley(n, echo), boost: boost, air: air})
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

// landOn lands s on foe i, counting the dummies, then the enemies.
func (r *Run) landOn(i int, s strike) {
	n := len(r.dummies)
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

// hurtbox returns the box hits strike foe i on, counting the dummies, then the enemies, and false when it cannot be hit.
func (r *Run) hurtbox(i int) (physics.Box, bool) {
	n := len(r.dummies)
	if i < n {
		return r.dummies[i].box(), r.dummies[i].standing()
	}
	return r.enemies[i-n].hurtbox(), r.enemies[i-n].hittable()
}

// strikeFoes lands the active hit, the blades and the arrows on the dummies and enemies they touch, and returns the longest hit stop of what landed, with that of the strikes landed earlier in the step. A shield that blocks a hit stops its damage but not its hit stop.
func (r *Run) strikeFoes() (stop int) {
	w := &r.weapon
	active := r.swing.phase(w) == PhaseActive && w.row.Attack != content.AttackArrow
	box := r.hitbox()
	size := float32(w.row.SkillSize)
	hx, hy := r.body.Bounds().Center()
	land := r.landOn
	stop, r.stop = r.stop, 0
	bounce := false
	for i := range r.foes() {
		hurt, ok := r.hurtbox(i)
		if !ok {
			continue
		}
		if active && !r.swing.struck[i] && overlaps(box, hurt) {
			r.swing.struck[i] = true
			h := r.swing.hit
			dmg, kb := w.hitNumbers(h, r.swing.aim)
			land(i, strike{damage: dmg, knockback: kb, dir: r.swing.dir, x: hx, y: hy, source: w.row.ID, air: r.swing.air, breakShield: w.row.BreaksShield(), pull: w.row.PullMaxSize > 0})
			stop = max(stop, w.hitStop[h])
			bounce = bounce || r.swing.aim == AimDown
		}
		stop = max(stop, r.strikeAfterimages(i, hurt))
		for k := range r.shockwaves {
			sw := &r.shockwaves[k]
			if !sw.live || sw.struck[i] || !overlaps(sw.box(), hurt) {
				continue
			}
			sw.struck[i] = true
			land(i, strike{damage: sw.damage, knockback: sw.knockback, dir: sw.dir, x: sw.x, y: sw.foot - sw.size/2, source: sw.source, skill: true, boost: sw.boost, breakShield: w.row.BreaksShield(), volley: sw.volley})
			stop = max(stop, sw.stop)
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
			land(i, strike{damage: w.row.SkillDamage, knockback: w.row.SkillKnockback, dir: dir, x: b.x, y: b.y, source: w.row.ID + "/skill", skill: true, air: b.air, boost: b.boost, volley: &b.volley})
			stop = max(stop, w.skillHitStop)
		}
		for k := range r.arrows {
			a := &r.arrows[k]
			if !a.live || a.struck[i] || !overlaps(a.box(), hurt) {
				continue
			}
			a.struck[i] = true
			bounce = bounce || a.bounce && a.y-a.from <= r.bounceShotReach
			s := strike{damage: a.damage, knockback: a.knockback, dir: a.dir, x: a.x, y: a.y, source: a.source, skill: a.pierce, air: a.air, boost: a.boost}
			if a.pierce {
				s.volley = &a.volley
			} else {
				a.live = false
			}
			land(i, s)
			stop = max(stop, a.stop)
		}
	}
	if bounce {
		r.bounce()
	}
	return stop
}

// bounce sends the hero up off what its down strike landed on and gives back a dodge in the air, so down strikes can chain; a hop, a dash, a slam or the hook's pull keeps its own course.
func (r *Run) bounce() {
	if r.hop >= 0 || r.dash >= 0 || r.slamming || r.hook.live && r.hook.latched {
		return
	}
	r.body.VY = -r.bounceSpeed
	r.body.Grounded, r.ctrl.Body.Grounded = false, false
	r.airDodge = true
	r.events = append(r.events, Event{Kind: EventBounce, Source: r.weapon.row.ID})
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
		e := newEnemy(row, x, floor, interval-i*interval/n)
		e.grid = r.grid
		switch row.Behavior {
		case content.BehaviorBurrow, content.BehaviorMirror:
		default:
			r.unstick(e)
		}
		switch row.Behavior {
		case content.BehaviorWall:
			r.anchorWall(e, x, floor)
		case content.BehaviorCaptain, content.BehaviorBrood:
			e.sinceCall = steps(row.SummonInterval) / 2
		case content.BehaviorAmbush:
			e.disguised = true
		case content.BehaviorSwarm:
			e.spread = spread(i, n)
		}
		switch row.Behavior {
		case content.BehaviorSwarm, content.BehaviorAmbush, content.BehaviorSpore, content.BehaviorGrab:
			e.hop = r.climbHop()
		case content.BehaviorMirror:
			e.water, _ = r.waterAt(center, floor)
			e.reflected = r.body == nil || !r.wading(r.body.Bounds(), e.water)
		}
		r.enemies = append(r.enemies, e)
	}
}

// stepEnemies moves the enemies and lands the attacks that touch the hero.
func (r *Run) stepEnemies() {
	r.reflect()
	hero := r.body.Bounds()
	interval := r.slowedInterval()
	for i := 0; i < len(r.enemies); i++ {
		e := r.enemies[i]
		switch {
		case e.dead:
			continue
		case e.cut:
			r.stepFalling(e)
			continue
		case e.row.Behavior == content.BehaviorCaptain:
			r.stepCaptain(e)
		case e.row.Behavior == content.BehaviorBrood:
			r.stepBrood(e)
		case e.row.Behavior == content.BehaviorStalled:
			r.stepStalled(e)
		case e.row.Behavior == content.BehaviorCopy && e.phase == EnemyIdle:
			e.copy = r.copyable()
		}
		if e.step(hero, r.grid, r.gravity, r.maxFall, interval) {
			r.strikeHero(e)
		}
	}
	r.stepRust()
}

// touchHero hurts the hero for touching an enemy's body, the surveyor's foot at rest or the floodgate's arms slammed down, outside a dodge and the recovery after a hit.
func (r *Run) touchHero() {
	if r.vitals.invulnerableNow() || r.vitals.recoverLeft > 0 || r.vitals.health <= 0 {
		return
	}
	hero := r.body.Bounds()
	for _, e := range r.enemies {
		if e.touching() && overlaps(hero, e.box()) {
			a := Attack{Damage: e.row.ContactDamage, Source: e.row.ID + "/" + MoveContact, contact: true}
			if !e.boss {
				a.from = e
			}
			r.hurt(a)
			return
		}
	}
	b := r.boss
	if b == nil || b.beaten {
		return
	}
	touch := func(box physics.Box, dmg int) bool {
		if dmg <= 0 || box.Empty() || !overlaps(hero, box) {
			return false
		}
		r.hurt(Attack{Damage: dmg, Source: b.source(MoveContact), contact: true})
		return true
	}
	// A foot or arm raised over the hero during a windup is its move's signal, which the move itself strikes from.
	raised := b.phase == EnemyWindup
	if b.row.Behavior == content.BossSurveyor && !(raised && b.move == content.MoveStomp) && touch(b.foot, b.row.FootContactDamage) {
		return
	}
	if b.row.Behavior == content.BossFloodgate {
		// The arms hurt once slammed down on the ground; hung at the frame's sides they are part of it.
		for i, a := range b.arms {
			down := a.Bottom() >= b.floor
			if down && !(raised && b.move == content.MoveSlam && i == b.arm) && touch(a, b.row.ArmContactDamage) {
				return
			}
		}
	}
}

// MoveContact names an enemy's or boss's body touching the hero, as its hits report after the attacker's id.
const MoveContact = content.MoveContact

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
	r.terrainSignals()
	r.noteSeen()
}
