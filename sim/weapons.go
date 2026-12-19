package sim

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Shockwave is what presentation may see of a ground slam's shockwave running along the floor.
type Shockwave struct {
	Box physics.Box
	// Dir is -1 running left and 1 running right.
	Dir int
	// Echo reports a shockwave an afterimage sent.
	Echo bool
}

// Hook is what presentation may see of the hook chain's flying hook.
type Hook struct {
	FromX, FromY float32
	TipX, TipY   float32
	// Latched reports that the hook caught a wall or an enemy and is pulling the hero.
	Latched bool
	// Echo reports a hook an afterimage threw.
	Echo bool
}

// shockwave is one of the two waves a ground slam sends left and right along the floor.
type shockwave struct {
	live      bool
	x, foot   float32
	dir       int
	speed     float32
	left      float32
	size      float32
	damage    int
	knockback float32
	stop      int
	source    string
	boost     float64
	struck    []bool
	volley    *volley
}

func (w *shockwave) box() physics.Box {
	return physics.Box{X: w.x - w.size/2, Y: w.foot - w.size, W: w.size, H: w.size}
}

// hook is the hook chain's flying hook: extending along dx, dy until it catches a foe or a solid wall, then pulling the hero to it.
type hook struct {
	live         bool
	fromX, fromY float32
	x, y         float32
	dx, dy       float32
	left         float32
	latched      bool
	// target is the foe index (dummies then enemies) latched to, or -1 for a wall.
	target    int
	pullSteps int
	boost     float64
	air       bool
	echo      bool
	volley    volley
}

func (h *hook) box(size float32) physics.Box {
	return physics.Box{X: h.x - size/2, Y: h.y - size/2, W: size, H: size}
}

// Arrow is what presentation may see of an arrow in flight.
type Arrow struct {
	Box physics.Box
	// VX and VY are its velocity in game points per second, VY positive down.
	VX, VY float32
	// Piercing reports the skill's arrow, which flies through every foe in its row, and Echo one an afterimage loosed.
	Piercing, Echo bool
}

// volley marks the foes one use of the skill has struck, for the relics that reward striking many.
type volley struct {
	hit  []bool
	hits int
	// refunded reports that it has given back cooldown, stormed that it has left a sandstorm, and echo a skill the afterimage repeated, which gives back none.
	refunded bool
	stormed  bool
	echo     bool
}

func newVolley(foes int, echo bool) volley { return volley{hit: make([]bool, foes), echo: echo} }

// arrow is an arrow in flight: one the basic attack looses, which falls on the first foe it strikes, or the piercing arrow, which strikes every foe on its way once.
type arrow struct {
	live bool
	// x and y are its center, vx and vy its velocity per step, and left how far it still flies.
	x, y, vx, vy float32
	left, size   float32
	damage       int
	knockback    float32
	stop         int
	source       string
	pierce, air  bool
	boost        float64
	// dir is the side it knocks foes toward.
	dir int
	// bounce marks a down shot, which bounces the hero off what it strikes within the bounce reach below from, the height it was loosed at.
	bounce bool
	from   float32
	struck []bool
	volley
}

func (a *arrow) box() physics.Box {
	return physics.Box{X: a.x - a.size/2, Y: a.y - a.size/2, W: a.size, H: a.size}
}

// useSkill starts the held weapon's skill when it is ready.
func (r *Run) useSkill() {
	if !r.skillReady() || r.charging >= 0 || r.slamming || r.hook.live {
		return
	}
	r.dash = -1
	r.lastMove = CopyThrow
	if r.weapon.row.Skill == content.SkillPoleVault || r.weapon.row.Skill == content.SkillGroundSlam {
		r.lastMove = CopyPlunge
	}
	switch r.weapon.row.Skill {
	case content.SkillBoomerang:
		r.throw()
	case content.SkillPoleVault:
		r.vault()
	case content.SkillPiercingArrow:
		r.swing.cancel()
		r.charging, r.chargeDir = 0, r.facing
	case content.SkillGroundSlam:
		r.groundSlam()
	case content.SkillFlyingHook:
		r.castHook()
	case content.SkillEcho:
		r.castEcho()
	}
}

// groundSlam starts the wreck hammer's ground slam: on the ground it sends shockwaves left and right at once; in the air it plunges straight down to slam on landing.
func (r *Run) groundSlam() {
	w := r.weapon.row
	r.swing.cancel()
	r.spendSkill()
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	boost := r.thrown()
	if r.body.Grounded {
		b := r.body.Bounds()
		x, _ := b.Center()
		r.echoLater(x, b.Bottom(), 0, boost, false)
		r.sendGroundWaves(x, b.Bottom(), boost, false)
		return
	}
	r.slamming, r.slamBoost = true, boost
	r.body.VX, r.body.VY = 0, r.maxFall
}

// landSlam sends the shockwaves where an airborne ground slam met the floor.
func (r *Run) landSlam() {
	r.slamming = false
	b := r.body.Bounds()
	x, _ := b.Center()
	r.echoLater(x, b.Bottom(), 0, r.slamBoost, false)
	r.sendGroundWaves(x, b.Bottom(), r.slamBoost, false)
}

// sendGroundWaves sends two shockwaves from x, foot along the floor, one left and one right, sharing one volley.
func (r *Run) sendGroundWaves(x, foot float32, boost float64, echo bool) {
	w := r.weapon.row
	n := r.foes()
	speed := w.SkillSpeed * float32(StepDuration.Seconds())
	v := newVolley(n, echo)
	for _, dir := range []int{-1, 1} {
		r.shockwaves = append(r.shockwaves, shockwave{
			live: true, x: x, foot: foot, dir: dir, speed: speed, left: float32(w.SkillRange), size: float32(w.SkillSize),
			damage: w.SkillDamage, knockback: w.SkillKnockback, stop: r.weapon.skillHitStop, source: w.ID + "/skill",
			boost: boost, struck: make([]bool, n), volley: &v,
		})
	}
}

// stepShockwaves moves each ground slam shockwave along the floor, dropping those that have run their range or met a solid wall.
func (r *Run) stepShockwaves() {
	kept := r.shockwaves[:0]
	for _, sw := range r.shockwaves {
		if !sw.live {
			continue
		}
		sw.x += float32(sw.dir) * sw.speed
		sw.left -= sw.speed
		frontX := sw.x + float32(sw.dir)*sw.size/2
		col, row := int(frontX/r.tile), int((sw.foot-sw.size/2)/r.tile)
		if sw.left <= 0 || col < 0 || row < 0 || col >= r.cols || row >= r.rows || r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 {
			continue
		}
		kept = append(kept, sw)
	}
	r.shockwaves = kept
}

// canPull reports whether e is a small movable enemy that the hook chain's basic attack pulls toward the hero.
func (r *Run) canPull(e *enemy) bool {
	limit := r.weapon.row.PullMaxSize
	if limit <= 0 || e.boss || e.row.Elite || e.row.Speed == 0 || e.holding {
		return false
	}
	switch e.row.Behavior {
	case content.BehaviorHeavy, content.BehaviorWall, content.BehaviorRam, content.BehaviorBrood, content.BehaviorStalled, content.BehaviorPulse:
		return false
	}
	return e.row.Width <= limit && e.row.Height <= limit
}

// pullKnockback returns the shove speed and direction that pulls e to just in front of the hero without overshooting past it.
func (r *Run) pullKnockback(e *enemy) (speed float32, dir int) {
	hero := r.body.Bounds()
	hx, _ := hero.Center()
	eb := e.box()
	ex, _ := eb.Center()
	side := sideOf(ex - hx)
	targetX := hx + float32(side)*(hero.W/2+eb.W/2+12)
	dist := (ex - targetX) * float32(side)
	if dist <= 0 {
		return 0, 0
	}
	v := float32(math.Sqrt(float64(2 * e.row.Friction * dist)))
	return min(v, r.weapon.row.PullSpeed), -side
}

// castHook throws the hook chain's flying hook where the hero faces, or upward when the stick is held up.
func (r *Run) castHook() {
	w := r.weapon.row
	r.swing.cancel()
	r.spendSkill()
	cx, cy := r.body.Bounds().Center()
	dx, dy := float32(r.facing), float32(0)
	if r.held.MoveY >= r.aimThreshold {
		if abs(r.held.MoveX) >= 0.3 {
			dx, dy = float32(r.facing)*math.Sqrt2/2, -math.Sqrt2/2
		} else {
			dx, dy = 0, -1
		}
	}
	air := !r.body.Grounded
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	boost := r.thrown()
	if f := r.build.first("skill_echo"); f != nil {
		r.echoes = append(r.echoes, echo{left: steps(f.Interval), x: cx, y: cy, dir: r.facing, dx: dx, dy: dy, boost: boost, air: air})
	}
	r.hook = hook{
		live: true, fromX: cx, fromY: cy, x: cx, y: cy, dx: dx, dy: dy,
		left: float32(w.SkillRange), target: -1, boost: boost, air: air, volley: newVolley(r.foes(), false),
	}
}

// castEchoHook throws an afterimage's hook from x, y along dx, dy, which strikes the first foe it meets without pulling the hero.
func (r *Run) castEchoHook(x, y, dx, dy float32, boost float64, air bool) {
	w := r.weapon.row
	if dx == 0 && dy == 0 {
		dx = 1
	}
	r.echoHooks = append(r.echoHooks, hook{
		live: true, fromX: x, fromY: y, x: x, y: y, dx: dx, dy: dy,
		left: float32(w.SkillRange), target: -1, boost: boost, air: air, echo: true, volley: newVolley(r.foes(), true),
	})
}

// stepHook extends an unlatched flying hook until it catches a foe or solid wall, and advances any echo hooks.
func (r *Run) stepHook() {
	w := r.weapon.row
	speed := w.SkillSpeed * float32(StepDuration.Seconds())
	size := float32(w.SkillSize)
	if r.hook.live && !r.hook.latched {
		r.extendHook(&r.hook, speed, size)
	}
	kept := r.echoHooks[:0]
	for i := range r.echoHooks {
		h := &r.echoHooks[i]
		if !h.live {
			continue
		}
		r.extendHook(h, speed, size)
		if h.live {
			kept = append(kept, *h)
		}
	}
	r.echoHooks = kept
}

// extendHook moves h forward by speed in small substeps so it never skips a thin foe or wall.
func (r *Run) extendHook(h *hook, speed, size float32) {
	sub := min(r.tile/4, max(8, size/2))
	rem := speed
	for rem > 0 && h.live && !h.latched {
		step := min(rem, sub)
		rem -= step
		h.x += h.dx * step
		h.y += h.dy * step
		h.left -= step
		hb := h.box(size)
		for i := range r.foes() {
			hurt, ok := r.hurtbox(i)
			if !ok || !overlaps(hb, hurt) {
				continue
			}
			if h.echo {
				w := r.weapon.row
				r.landOn(i, strike{
					damage: w.SkillDamage, knockback: w.SkillKnockback, dir: sideOf(h.dx),
					x: h.fromX, y: h.fromY, source: w.ID + "/skill", skill: true, air: h.air, boost: h.boost, volley: &h.volley,
				})
				r.stop = max(r.stop, r.weapon.skillHitStop)
				h.live = false
				return
			}
			h.latched, h.target, h.pullSteps = true, i, 0
			h.x, h.y = hurt.Center()
			return
		}
		col, row := int(h.x/r.tile), int(h.y/r.tile)
		if col < 0 || row < 0 || col >= r.cols || row >= r.rows {
			h.live = false
			return
		}
		if r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 {
			if h.echo {
				h.live = false
				return
			}
			h.latched, h.target, h.pullSteps = true, -1, 0
			return
		}
		if h.left <= 0 {
			h.live = false
			return
		}
	}
}

// stepHookPull pulls the hero toward the latched wall or enemy, striking the enemy on arrival.
func (r *Run) stepHookPull() {
	h := &r.hook
	w := r.weapon.row
	if h.target >= 0 {
		hurt, ok := r.hurtbox(h.target)
		if !ok {
			h.live = false
			r.body.VX, r.body.VY = 0, 0
			return
		}
		h.x, h.y = hurt.Center()
	}
	hero := r.body.Bounds()
	hx, hy := hero.Center()
	vx, vy := h.x-hx, h.y-hy
	dist := float32(math.Hypot(float64(vx), float64(vy)))
	arrive := func() bool {
		if h.target >= 0 {
			hurt, ok := r.hurtbox(h.target)
			if ok && (overlaps(r.body.Bounds(), hurt) || dist <= (hero.W+hurt.W)/2+16) {
				r.landOn(h.target, strike{
					damage: w.SkillDamage, knockback: w.SkillKnockback, dir: sideOf(vx),
					x: hx, y: hy, source: w.ID + "/skill", skill: true, air: !r.body.Grounded, boost: h.boost, volley: &h.volley,
				})
				r.stop = max(r.stop, r.weapon.skillHitStop)
				h.live = false
				r.body.VX, r.body.VY = 0, -240
				return true
			}
			return false
		}
		if dist <= max(hero.W, hero.H)/2+16 {
			h.live = false
			r.body.VX, r.body.VY = 0, 0
			return true
		}
		return false
	}
	if arrive() || dist < 1 {
		h.live = false
		return
	}
	prevX, prevY := hero.X, hero.Y
	r.body.VX = vx / dist * w.SkillSpeed
	r.body.VY = vy / dist * w.SkillSpeed
	r.ctrl.Body.Move(r.grid, nil, nil, StepDuration)
	now := r.body.Bounds()
	hx, hy = now.Center()
	vx, vy = h.x-hx, h.y-hy
	dist = float32(math.Hypot(float64(vx), float64(vy)))
	if arrive() {
		return
	}
	moved := float32(math.Hypot(float64(now.X-prevX), float64(now.Y-prevY)))
	h.pullSteps++
	maxSteps := int(float32(w.SkillRange)/w.SkillSpeed*StepRate) + 15
	if moved < 1 || h.pullSteps >= maxSteps {
		h.live = false
		r.body.VX, r.body.VY = 0, 0
	}
}

// vault starts the pole vault: the hero leaps high where it faces, to stab the ground where it lands.
func (r *Run) vault() {
	w := r.weapon.row
	r.swing.cancel()
	dir := r.facing
	r.spendSkill()
	r.hop, r.hopDir, r.vaulting = 0, dir, true
	r.body.VX = float32(dir) * w.SkillHopX
	r.body.VY = -w.SkillHopY
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	r.vaultBoost = r.thrown()
}

// landVault stabs the ground where the vault came down.
func (r *Run) landVault() {
	r.vaulting = false
	b := r.body.Bounds()
	x, _ := b.Center()
	r.echoLater(x, b.Bottom(), r.hopDir, r.vaultBoost, false)
	r.stab(x, b.Bottom(), r.vaultBoost, false)
}

// StabBox returns the box the pole vault's stab strikes when it lands with the hero's middle at x and feet at foot: skillRange wide about x and skillSize tall above foot.
func StabBox(w *content.Weapon, x, foot float32) physics.Box {
	wd, h := float32(w.SkillRange), float32(w.SkillSize)
	return physics.Box{X: x - wd/2, Y: foot - h, W: wd, H: h}
}

// stab lands the vault's stab on every foe in its box, each struck away from x. It strikes from above, past the shields in front.
func (r *Run) stab(x, foot float32, boost float64, echo bool) {
	w := r.weapon.row
	box := StabBox(w, x, foot)
	v := newVolley(r.foes(), echo)
	for i := range r.foes() {
		hurt, ok := r.hurtbox(i)
		if !ok || !overlaps(box, hurt) {
			continue
		}
		cx, _ := hurt.Center()
		r.landOn(i, strike{damage: w.SkillDamage, knockback: w.SkillKnockback, dir: sideOf(cx - x), x: x, y: box.Y, source: w.ID + "/skill", skill: true, boost: boost, volley: &v})
		r.stop = max(r.stop, r.weapon.skillHitStop)
	}
}

// stepCharge counts the piercing arrow's charge and looses the arrow once it is full.
func (r *Run) stepCharge() {
	if r.charging < 0 {
		return
	}
	if r.charging++; r.charging < r.weapon.charge {
		return
	}
	r.charging = -1
	r.spendSkill()
	w := r.weapon.row
	r.events = append(r.events, Event{Kind: EventSkill, Source: w.ID})
	x, y := r.body.Bounds().Center()
	air := !r.body.Grounded
	boost := r.thrown()
	r.echoLater(x, y, r.chargeDir, boost, air)
	r.loosePiercing(x, y, r.chargeDir, boost, air, false)
}

// loosePiercing sets the piercing arrow flying from x, y along its row toward dir.
func (r *Run) loosePiercing(x, y float32, dir int, boost float64, air, echo bool) {
	w := r.weapon.row
	n := r.foes()
	speed := w.SkillSpeed * float32(StepDuration.Seconds())
	r.arrows = append(r.arrows, arrow{
		live: true, x: x, y: y, dir: dir, vx: float32(dir) * speed, left: float32(w.SkillRange), size: float32(w.SkillSize),
		damage: w.SkillDamage, knockback: w.SkillKnockback, stop: r.weapon.skillHitStop, source: w.ID + "/skill",
		pierce: true, air: air, boost: boost, struck: make([]bool, n), volley: newVolley(n, echo),
	})
}

// loose shoots the arrow of the basic attack's current hit where the hero faces, or straight up or down for an up or down strike.
func (r *Run) loose() {
	w, s := r.weapon.row, &r.swing
	cx, cy := r.body.Bounds().Center()
	dmg, kb := r.weapon.hitNumbers(s.hit, s.aim)
	dx, dy, reach, size := float32(s.dir), float32(0), w.Reach, w.HitHeight
	switch s.aim {
	case AimUp:
		dx, dy, reach, size = 0, -1, w.UpReach, w.UpWidth
	case AimDown:
		dx, dy, reach, size = 0, 1, w.DownReach, w.DownWidth
	}
	speed := w.ShotSpeed * float32(StepDuration.Seconds())
	r.arrows = append(r.arrows, arrow{
		live: true, x: cx, y: cy, dir: s.dir, vx: dx * speed, vy: dy * speed, left: float32(reach), size: float32(size),
		damage: dmg, knockback: kb, stop: r.weapon.hitStop[s.hit], source: w.ID, air: s.air,
		struck: make([]bool, r.foes()), bounce: s.aim == AimDown, from: cy,
	})
}

// stepArrows flies each arrow on, dropping those that have flown their distance, struck what stops them or met solid ground.
func (r *Run) stepArrows() {
	if r.weapon.row.Attack == content.AttackArrow && r.swing.age == r.weapon.windup {
		r.loose()
	}
	kept := r.arrows[:0]
	for _, a := range r.arrows {
		if !a.live {
			continue
		}
		a.x += a.vx
		a.y += a.vy
		a.left -= float32(math.Hypot(float64(a.vx), float64(a.vy)))
		col, row := int(a.x/r.tile), int(a.y/r.tile)
		if a.left <= 0 || col < 0 || row < 0 || col >= r.cols || row >= r.rows || r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 {
			continue
		}
		kept = append(kept, a)
	}
	r.arrows = kept
}

// stepEchoes repeats the skills of afterimages whose wait is over, from where the skill struck.
func (r *Run) stepEchoes() {
	kept := r.echoes[:0]
	for _, e := range r.echoes {
		if e.left--; e.left > 0 {
			kept = append(kept, e)
			continue
		}
		r.events = append(r.events, Event{Kind: EventSkill, Source: r.weapon.row.ID + "/echo"})
		switch r.weapon.row.Skill {
		case content.SkillBoomerang:
			r.throwBlade(e.x, e.y, e.dir, e.boost, e.air, true)
		case content.SkillPoleVault:
			r.stab(e.x, e.y, e.boost, true)
		case content.SkillPiercingArrow:
			r.loosePiercing(e.x, e.y, e.dir, e.boost, e.air, true)
		case content.SkillGroundSlam:
			r.sendGroundWaves(e.x, e.y, e.boost, true)
		case content.SkillFlyingHook:
			r.castEchoHook(e.x, e.y, e.dx, e.dy, e.boost, e.air)
		case content.SkillEcho:
			r.leaveAfterimage(e.x, e.y, e.dir, e.boost, true)
		}
	}
	r.echoes = kept
}

// growFoes widens what every hit, blade and arrow in flight marks to n more foes, as a wave arrives.
func (r *Run) growFoes(n int) {
	grow := func(s []bool) []bool { return append(s, make([]bool, n)...) }
	r.swing.struck = grow(r.swing.struck)
	for k := range r.blades {
		r.blades[k].struck = grow(r.blades[k].struck)
		r.blades[k].hit = grow(r.blades[k].hit)
	}
	for k := range r.arrows {
		r.arrows[k].struck = grow(r.arrows[k].struck)
		r.arrows[k].hit = grow(r.arrows[k].hit)
	}
	for k := range r.shockwaves {
		r.shockwaves[k].struck = grow(r.shockwaves[k].struck)
		if len(r.shockwaves[k].volley.hit) < r.foes() {
			r.shockwaves[k].volley.hit = grow(r.shockwaves[k].volley.hit)
		}
	}
	if r.hook.live {
		r.hook.volley.hit = grow(r.hook.volley.hit)
	}
	for k := range r.echoHooks {
		r.echoHooks[k].volley.hit = grow(r.echoHooks[k].volley.hit)
	}
	for k := range r.afterimages {
		r.afterimages[k].swing.struck = grow(r.afterimages[k].swing.struck)
		r.afterimages[k].volley.hit = grow(r.afterimages[k].volley.hit)
	}
}

// equip swaps the held weapon for w, which drops what the old one had under way and starts w's skill ready.
func (r *Run) equip(w *content.Weapon) {
	r.weapon = newWeapon(w)
	r.swing.cancel()
	r.blades, r.arrows, r.shockwaves, r.echoHooks, r.echoes, r.afterimages = nil, nil, nil, nil, nil, nil
	r.hook = hook{}
	r.hop, r.charging, r.skillAge, r.vaulting, r.slamming = -1, -1, -1, false, false
	r.applyBuild()
	r.events = append(r.events, Event{Kind: EventWeapon, Target: w.ID})
}

// weaponPool returns the unlocked weapons the run may offer, other than the one held and those skip reports.
func (r *Run) weaponPool(skip func(*content.Weapon) bool) []*content.Weapon {
	var pool []*content.Weapon
	for i := range r.content.Weapons {
		w := &r.content.Weapons[i]
		if w.Offered() && !r.locked[w.ID] && w != r.weapon.row && (skip == nil || !skip(w)) {
			pool = append(pool, w)
		}
	}
	return pool
}

// Shockwaves returns the ground slam's shockwaves running along the floor. The slice is new on every call.
func (r *Run) Shockwaves() []Shockwave {
	var out []Shockwave
	for i := range r.shockwaves {
		sw := &r.shockwaves[i]
		if sw.live {
			out = append(out, Shockwave{Box: sw.box(), Dir: sw.dir, Echo: sw.volley.echo})
		}
	}
	return out
}

// Hooks returns the flying hooks in flight or pulling: the hero's and those of its afterimages. The slice is new on every call.
func (r *Run) Hooks() []Hook {
	var out []Hook
	if r.hook.live {
		hx, hy := r.body.Bounds().Center()
		out = append(out, Hook{FromX: hx, FromY: hy, TipX: r.hook.x, TipY: r.hook.y, Latched: r.hook.latched})
	}
	for i := range r.echoHooks {
		h := &r.echoHooks[i]
		if h.live {
			out = append(out, Hook{FromX: h.fromX, FromY: h.fromY, TipX: h.x, TipY: h.y, Echo: true})
		}
	}
	return out
}

// Arrows returns the arrows in flight. The slice is new on every call.
func (r *Run) Arrows() []Arrow {
	var out []Arrow
	for i := range r.arrows {
		a := &r.arrows[i]
		if a.live {
			out = append(out, Arrow{Box: a.box(), VX: a.vx * StepRate, VY: a.vy * StepRate, Piercing: a.pierce, Echo: a.echo})
		}
	}
	return out
}
