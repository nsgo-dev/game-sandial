package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/content"
)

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
	dir    int
	struck []bool
	volley
}

func (a *arrow) box() physics.Box {
	return physics.Box{X: a.x - a.size/2, Y: a.y - a.size/2, W: a.size, H: a.size}
}

// useSkill starts the held weapon's skill when it is ready.
func (r *Run) useSkill() {
	if !r.skillReady() || r.charging >= 0 {
		return
	}
	r.dash = -1
	r.lastMove = CopyThrow
	if r.weapon.row.Skill == content.SkillPoleVault {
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
		struck: make([]bool, r.foes()),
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
}

// equip swaps the held weapon for w, which drops what the old one had under way and starts w's skill ready.
func (r *Run) equip(w *content.Weapon) {
	r.weapon = newWeapon(w)
	r.swing.cancel()
	r.blades, r.arrows, r.echoes = nil, nil, nil
	r.hop, r.charging, r.skillAge, r.vaulting = -1, -1, -1, false
	r.applyBuild()
	r.events = append(r.events, Event{Kind: EventWeapon, Target: w.ID})
}

// weaponPool returns the weapons the run may offer, other than the one held and those skip reports.
func (r *Run) weaponPool(skip func(*content.Weapon) bool) []*content.Weapon {
	var pool []*content.Weapon
	for i := range r.content.Weapons {
		w := &r.content.Weapons[i]
		if w.Offered() && w != r.weapon.row && (skip == nil || !skip(w)) {
			pool = append(pool, w)
		}
	}
	return pool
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
