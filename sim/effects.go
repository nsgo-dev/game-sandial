package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
)

// effectKinds are the effect kinds sim has the logic of: those of the starting relics and of every set tier. A test keeps it in step with the tables.
var effectKinds = []string{
	// Sand
	"dodge_attack_slow", "slowed_attack_interval", "skill_dust_slow", "crit_vs_slowed", "heal_on_slowed_kill",
	"attack_slow", "damage_vs_slowed", "dodge_quicksand",
	// Rust
	"attack_rust_chance", "rust_damage", "damage_vs_machines", "rust_vs_shielded", "dodge_rust_burst",
	"attack_rust", "rust_break_armor", "rust_death_spread",
	// Wind
	"jump_height", "glide", "air_attack_whirlwind", "dodge_cooldown", "landing_impact",
	"air_dodges", "air_damage", "dodge_through_damage",
	// Salt
	"max_health", "damage_taken", "perfect_dodge_window", "heal_on_shell_break", "still_damage_taken",
	"room_shell", "shell_shards", "perfect_dodge_shell",
	// Gnomon
	"skill_cooldown", "attack_skill_cooldown", "first_skill_damage", "damage_taken_after_skill", "skill_multi_hit_refund",
	"skill_slow_nearby", "skill_echo",
	// Scavenge: shops and side branches read theirs through the run once they land.
	"parts_gain", "reroll_cost", "reveal_branches", "zone_interest", "extra_branches",
	"shop_discount", "extra_relic_choice",
}

// Sources of the hero's hits that come from relics and set tiers rather than the weapon, as events name them.
const (
	SourceRust      = "rust"
	SourceShards    = "shell_shards"
	SourceLanding   = "landing_impact"
	SourceDodgePass = "dodge_through"
)

// strike is one of the hero's hits about to land on an enemy.
type strike struct {
	damage    int
	knockback float32
	dir       int
	// x and y are where it is struck from, which a shield faces.
	x, y   float32
	source string
	skill  bool
	// air reports a hit struck in the air; boost is extra damage, as a fraction, the strike carries.
	air   bool
	boost float64
	// volley is the use of the skill a skill hit belongs to, and foe the dummies-then-enemies index of what it strikes.
	volley *volley
	foe    int
}

// pool is quicksand left by a dodge, which roots each enemy that steps in once.
type pool struct {
	box    physics.Box
	left   int
	root   int
	caught map[*enemy]bool
}

// echo is a skill the afterimage will repeat once left reaches zero, from where the skill struck: x, y is the middle of a throw or a shot and the foot of a vault's stab.
type echo struct {
	left  int
	x, y  float32
	dir   int
	boost float64
	air   bool
}

// near reports whether e's box comes within radius of x, y.
func near(e *enemy, x, y float32, radius int) bool {
	b := e.box()
	dx := x - max(b.X, min(x, b.Right()))
	dy := y - max(b.Y, min(y, b.Bottom()))
	return dx*dx+dy*dy <= float32(radius)*float32(radius)
}

// around calls f on every enemy that hits can reach within radius of x, y.
func (r *Run) around(x, y float32, radius int, f func(*enemy)) {
	for _, e := range r.enemies {
		if e.hittable() && near(e, x, y, radius) {
			f(e)
		}
	}
}

// land lands s on e: a shield facing it stops it, and otherwise it deals its damage after the relics that raise it and puts on the statuses of the relics held.
func (r *Run) land(e *enemy, s strike) {
	b := &r.build
	if f := b.first("rust_vs_shielded"); f != nil && e.shieldUp() {
		r.rust(e, f.Count)
	}
	if e.blocks(s.x, s.y) {
		r.events = append(r.events, Event{Kind: EventBlocked, Source: s.source, Target: e.row.ID})
		return
	}
	slowed := e.slowed()
	bonus := s.boost
	if slowed {
		bonus += b.sum("damage_vs_slowed")
	}
	if s.air {
		bonus += b.sum("air_damage")
	}
	if e.row.Machine {
		bonus += b.sum("damage_vs_machines")
	}
	dmg := float64(s.damage) * (1 + bonus)
	crit := false
	if c := b.sum("crit_vs_slowed"); slowed && c > 0 && r.procs.Chance(c) {
		dmg *= r.content.Statuses.CritDamage
		crit = true
	}
	n, broke := e.absorb(max(1, int(math.Round(dmg))), r.weapon.row.ShellFactor())
	defeated := e.hurt(n, s.knockback, s.dir)
	r.events = append(r.events, Event{Kind: EventHit, Damage: n, Crit: crit, Source: s.source, Target: e.row.ID})
	if broke {
		r.events = append(r.events, Event{Kind: EventShieldBreak, Source: s.source, Target: e.row.ID})
	}
	r.afterHit(e, s)
	if defeated {
		r.defeat(e, s.source)
	}
}

// afterHit puts on e what the relics held add to a hit that landed.
func (r *Run) afterHit(e *enemy, s strike) {
	b := &r.build
	for _, f := range b.all("attack_slow") {
		e.slow(f.Amount, steps(f.Duration))
	}
	if f := b.first("dodge_attack_slow"); f != nil && r.vitals.dodgeAge >= 0 && r.vitals.dodgeAge <= steps(f.Window) {
		e.slow(f.Amount, steps(f.Duration))
	}
	for _, f := range b.all("attack_rust") {
		r.rust(e, f.Count)
	}
	ex, ey := e.box().Center()
	if !s.skill {
		for _, f := range b.all("attack_rust_chance") {
			if r.procs.Chance(f.Chance) {
				r.rust(e, f.Count)
			}
		}
		for _, f := range b.all("attack_skill_cooldown") {
			if r.skillAge >= 0 {
				r.skillAge = min(r.weapon.cooldown, r.skillAge+steps(f.Duration))
			}
		}
		if f := b.first("air_attack_whirlwind"); f != nil && s.air && !r.swing.whirled {
			r.swing.whirled = true
			r.around(ex, ey, f.Radius, func(o *enemy) { o.shove(float32(s.dir) * f.Speed) })
		}
		return
	}
	for _, f := range b.all("skill_dust_slow") {
		r.around(ex, ey, f.Radius, func(o *enemy) { o.slow(f.Amount, steps(f.Duration)) })
	}
	if bl := s.volley; bl != nil {
		if !bl.hit[s.foe] {
			bl.hit[s.foe] = true
			bl.hits++
		}
		if f := b.first("skill_multi_hit_refund"); f != nil && !bl.refunded && !bl.echo && bl.hits >= f.Count {
			bl.refunded = true
			r.skillAge = min(r.weapon.cooldown, r.skillAge+int(math.Round(f.Amount*float64(r.weapon.cooldown))))
		}
	}
}

// harm deals dmg to e from source, past its shield, as the area effects of relics do.
func (r *Run) harm(e *enemy, dmg int, source string) {
	if dmg <= 0 || !e.hittable() {
		return
	}
	r.wound(e, dmg, source)
}

// wound deals dmg to e from source through its shell, as rust and the area effects of relics do.
func (r *Run) wound(e *enemy, dmg int, source string) {
	dmg, broke := e.absorb(dmg, 1)
	r.events = append(r.events, Event{Kind: EventHit, Damage: dmg, Source: source, Target: e.row.ID})
	if broke {
		r.events = append(r.events, Event{Kind: EventShieldBreak, Source: source, Target: e.row.ID})
	}
	if e.hurt(dmg, 0, 0) {
		r.defeat(e, source)
	}
}

// defeat drops e's parts, after the relics that raise them, and fires what the relics held do when an enemy falls.
func (r *Run) defeat(e *enemy, source string) {
	b := &r.build
	parts := r.gain(float64(e.row.Parts))
	r.events = append(r.events, Event{Kind: EventDefeat, Parts: parts, Source: source, Target: e.row.ID})
	if e.slowed() {
		for _, f := range b.all("heal_on_slowed_kill") {
			r.healFlat(int(f.Amount))
		}
	}
	if f := b.first("rust_death_spread"); f != nil && e.rust > 0 {
		ex, ey := e.box().Center()
		r.around(ex, ey, f.Radius, func(o *enemy) { r.rust(o, e.rust) })
	}
}

// rust adds n stacks of rust to e, up to the cap, and breaks its shield once the stacks reach the set tier's limit.
func (r *Run) rust(e *enemy, n int) {
	if n <= 0 || e.dead {
		return
	}
	if e.rust == 0 {
		e.rustAge = 0
	}
	e.rust = min(r.content.Statuses.RustCap, e.rust+n)
	if f := r.build.first("rust_break_armor"); f != nil && e.rust >= f.Limit && e.shieldUp() {
		e.breakShield()
		r.events = append(r.events, Event{Kind: EventShieldBreak, Source: SourceRust, Target: e.row.ID})
	}
}

// stepRust deals each rusted enemy its stacks' damage once a rust tick has passed.
func (r *Run) stepRust() {
	st := &r.content.Statuses
	tick := steps(st.RustTick)
	for _, e := range r.enemies {
		if e.dead || e.rust == 0 {
			continue
		}
		if e.rustAge++; e.rustAge < tick {
			continue
		}
		e.rustAge = 0
		r.wound(e, int(math.Round(float64(e.rust*st.RustDamage)*(1+r.build.sum("rust_damage")))), SourceRust)
	}
}

// healFlat restores n health, up to full, and reports it.
func (r *Run) healFlat(n int) {
	if got := r.vitals.restore(n); got > 0 {
		r.events = append(r.events, Event{Kind: EventHeal, Heal: got})
	}
}

// gainShell grows n salt shells, up to the cap.
func (r *Run) gainShell(n int) {
	limit := r.content.Statuses.ShellCap
	if n <= 0 || r.shells >= limit {
		return
	}
	r.shells = min(limit, r.shells+n)
	r.events = append(r.events, Event{Kind: EventShell})
}

// hurt resolves a on the hero: a dodge avoids it, a salt shell stops it, and otherwise it takes health after the relics that cut damage taken.
func (r *Run) hurt(a Attack) {
	v, b := &r.vitals, &r.build
	if v.health <= 0 {
		return
	}
	if v.invulnerableNow() {
		n := len(r.events)
		r.events = v.hit(a, r.events)
		if len(r.events) > n && r.events[n].Kind == EventPerfectDodge && b.first("perfect_dodge_shell") != nil {
			r.gainShell(1)
		}
		return
	}
	if r.shells > 0 {
		r.shells--
		r.events = append(r.events, Event{Kind: EventShellBreak, Source: a.Source})
		for _, f := range b.all("heal_on_shell_break") {
			r.healFlat(int(f.Amount))
		}
		if f := b.first("shell_shards"); f != nil {
			x, y := r.body.Bounds().Center()
			r.around(x, y, f.Radius, func(e *enemy) { r.harm(e, f.Damage, SourceShards) })
		}
		return
	}
	cut := b.sum("damage_taken")
	for _, f := range b.all("still_damage_taken") {
		if r.still >= steps(f.Window) {
			cut += f.Amount
		}
	}
	for _, f := range b.all("damage_taken_after_skill") {
		if r.sinceSkill >= 0 && r.sinceSkill < steps(f.Window) {
			cut += f.Amount
		}
	}
	if cut > 0 && a.Damage > 0 {
		a.Damage = max(1, int(math.Round(float64(a.Damage)*max(0, 1-cut))))
	}
	r.events = v.hit(a, r.events)
}

// dodged fires what the relics held do as a dodge starts.
func (r *Run) dodged() {
	b := &r.build
	box := r.body.Bounds()
	x, y := box.Center()
	for _, f := range b.all("dodge_rust_burst") {
		r.around(x, y, f.Radius, func(e *enemy) { r.rust(e, f.Count) })
	}
	if f := b.first("dodge_quicksand"); f != nil {
		rad := float32(f.Radius)
		r.pools = append(r.pools, pool{
			box:    physics.Box{X: x - rad, Y: box.Bottom() - rad/2, W: 2 * rad, H: rad / 2},
			left:   steps(f.Window),
			root:   steps(f.Duration),
			caught: map[*enemy]bool{},
		})
	}
	clear(r.passed)
	r.passRestored = false
}

// stepDodgeEffects runs what lingers of dodges: quicksand rooting the enemies that step in, and a dodge through enemies striking them.
func (r *Run) stepDodgeEffects() {
	kept := r.pools[:0]
	for _, p := range r.pools {
		if p.left--; p.left <= 0 {
			continue
		}
		for _, e := range r.enemies {
			if e.hittable() && !p.caught[e] && overlaps(p.box, e.box()) {
				p.caught[e] = true
				e.root = max(e.root, p.root)
			}
		}
		kept = append(kept, p)
	}
	r.pools = kept
	f := r.build.first("dodge_through_damage")
	if f == nil || !r.vitals.invulnerableNow() {
		return
	}
	hero := r.body.Bounds()
	for len(r.passed) < len(r.enemies) {
		r.passed = append(r.passed, false)
	}
	for i, e := range r.enemies {
		if r.passed[i] || !e.hittable() || !overlaps(hero, e.box()) {
			continue
		}
		r.passed[i] = true
		r.harm(e, f.Damage, SourceDodgePass)
		if !r.passRestored {
			r.passRestored = true
			r.spareDodges++
		}
	}
}

// thrown fires what the relics held do as the skill is used, and returns the extra damage its strike carries.
func (r *Run) thrown() (boost float64) {
	b := &r.build
	r.sinceSkill = 0
	if r.roomSkills == 0 {
		boost = b.sum("first_skill_damage")
	}
	r.roomSkills++
	x, y := r.body.Bounds().Center()
	for _, f := range b.all("skill_slow_nearby") {
		r.around(x, y, f.Radius, func(e *enemy) { e.slow(f.Amount, steps(f.Duration)) })
	}
	return boost
}

// echoLater has the afterimage of the relics held repeat the skill that struck from x, y toward dir.
func (r *Run) echoLater(x, y float32, dir int, boost float64, air bool) {
	if f := r.build.first("skill_echo"); f != nil {
		r.echoes = append(r.echoes, echo{left: steps(f.Interval), x: x, y: y, dir: dir, boost: boost, air: air})
	}
}

// landed fires what the relics held do as the hero lands after falling at vy.
func (r *Run) landed(vy float32) {
	for _, f := range r.build.all("landing_impact") {
		if vy < f.Speed {
			continue
		}
		b := r.body.Bounds()
		x, _ := b.Center()
		r.around(x, b.Bottom(), f.Radius, func(e *enemy) { r.harm(e, f.Damage, SourceLanding) })
	}
}

// enteredRoom fires what the relics held do as the hero enters a room, and as it enters a new zone.
func (r *Run) enteredRoom(newZone bool) {
	b := &r.build
	r.gainShell(b.count("room_shell"))
	if !newZone {
		return
	}
	for _, f := range b.all("zone_interest") {
		n := min(f.Limit, int(math.Round(float64(r.parts)*f.Amount)))
		if n > 0 {
			r.parts += n
			r.events = append(r.events, Event{Kind: EventParts, Parts: n})
		}
	}
}

// glideSpeed returns the fastest the hero falls while it holds jump in the air, or 0 without a relic that glides.
func (r *Run) glideSpeed() float32 {
	if f := r.build.first("glide"); f != nil {
		return f.Speed
	}
	return 0
}

// slowedInterval is how much longer slowed enemies wait between attacks.
func (r *Run) slowedInterval() float64 { return r.build.sum("slowed_attack_interval") }
