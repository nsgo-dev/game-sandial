package sim

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// effectKinds are the effect kinds sim has the logic of: those of every relic and set tier. A test keeps it in step with the tables.
var effectKinds = []string{
	// Sand
	"dodge_attack_slow", "slowed_attack_interval", "skill_dust_slow", "crit_vs_slowed", "heal_on_slowed_kill",
	"room_sand_traps", "slow_stacks", "skill_slow",
	"attack_slow", "damage_vs_slowed", "dodge_quicksand",
	// Rust
	"attack_rust_chance", "rust_damage", "damage_vs_machines", "rust_vs_shielded", "dodge_rust_burst",
	"parts_on_machine_kill", "rust_cap", "rust_pulse",
	"attack_rust", "rust_break_armor", "rust_death_spread",
	// Wind
	"jump_height", "glide", "air_attack_whirlwind", "dodge_cooldown", "landing_impact",
	"move_speed", "damage_after_dodge", "air_kill_refresh",
	"air_dodges", "air_damage", "dodge_through_damage",
	// Salt
	"max_health", "damage_taken", "perfect_dodge_window", "heal_on_shell_break", "still_damage_taken",
	"reflect_projectiles", "shell_cap", "damage_with_shell",
	"room_shell", "shell_shards", "perfect_dodge_shell",
	// Gnomon
	"skill_cooldown", "attack_skill_cooldown", "first_skill_damage", "damage_taken_after_skill", "skill_multi_hit_refund",
	"perfect_dodge_slow_time", "skill_charges", "low_health_skill_cooldown",
	"skill_slow_nearby", "skill_echo",
	// Scavenge: shops and side branches read theirs through the run once they land.
	"parts_gain", "reroll_cost", "reveal_branches", "zone_interest", "extra_branches",
	"damage_per_relics", "chest_extra_choice", "run_end_memories",
	"shop_discount", "extra_relic_choice",
	// Cross-tag
	"slowed_rust", "skill_sandstorm", "slow_attackers", "dust_trail", "air_attack_rust",
	"air_dodge_shell", "dodge_skill_cooldown", "shell_break_skill_cooldown", "parts_on_rusted_kill", "shop_shell",
	// Merge: CountTags merges the tags.
	content.MergeTags,
}

// Sources of the hero's hits that come from relics and set tiers rather than the weapon, as events name them.
const (
	SourceRust      = "rust"
	SourceShards    = "shell_shards"
	SourceLanding   = "landing_impact"
	SourceDodgePass = "dodge_through"
	SourceReflect   = "reflect"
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
	// breakShield reports a hit from a shield-breaking weapon, which shatters front shields; pull reports a basic attack that pulls small enemies toward the hero.
	breakShield bool
	pull        bool
	// volley is the use of the skill a skill hit belongs to, and foe the dummies-then-enemies index of what it strikes.
	volley *volley
	foe    int
}

// pool is quicksand left by a dodge, which roots each enemy that steps in once until it sinks, or a sand trap, which lasts the room and roots the first enemy to step in.
type pool struct {
	box    physics.Box
	left   int
	root   int
	trap   bool
	caught map[*enemy]bool
}

// storm is sand that slows the enemies in it by slow, for hold steps after they leave, until left runs out: a sandstorm a skill left or the dust the hero trails.
type storm struct {
	box  physics.Box
	left int
	slow float64
	hold int
}

// echo is a skill the afterimage will repeat once left reaches zero, from where the skill struck: x, y is the middle of a throw, shot, hook or afterimage and the foot of a vault's stab or ground slam.
type echo struct {
	left   int
	x, y   float32
	dir    int
	dx, dy float32
	boost  float64
	air    bool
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
	if !e.rope().Empty() && s.y < e.box().Y {
		// Struck above its basket, the hit cuts the rope.
		r.cutRope(e, s.source)
		return
	}
	if s.breakShield && e.shieldUp() && frontShield(e.row.Behavior) {
		e.breakShield()
		r.events = append(r.events, Event{Kind: EventShieldBreak, Source: s.source, Target: e.row.ID})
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
	for _, f := range b.all("damage_after_dodge") {
		if r.vitals.dodgeAge >= 0 && r.vitals.dodgeAge <= steps(f.Window) {
			bonus += f.Amount
		}
	}
	if r.shells > 0 {
		bonus += b.sum("damage_with_shell")
	}
	for _, f := range b.all("damage_per_relics") {
		bonus += f.Amount * float64(len(b.relics)/max(1, f.Count))
	}
	dmg := float64(s.damage) * (1 + bonus)
	crit := false
	if c := b.sum("crit_vs_slowed"); slowed && c > 0 && r.procs.Chance(c) {
		dmg *= r.content.Statuses.CritDamage
		crit = true
	}
	n, broke := e.absorb(max(1, int(math.Round(dmg))), r.weapon.row.ShellFactor())
	kb, dir := s.knockback, s.dir
	if s.pull && r.canPull(e) {
		kb, dir = r.pullKnockback(e)
	}
	defeated := e.hurt(n, kb, dir)
	if e.row.Behavior == content.BehaviorStalled {
		// The hit wakes it to strike back.
		e.provoked = true
	}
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
		r.slow(e, f.Amount, steps(f.Duration))
	}
	if f := b.first("dodge_attack_slow"); f != nil && r.vitals.dodgeAge >= 0 && r.vitals.dodgeAge <= steps(f.Window) {
		r.slow(e, f.Amount, steps(f.Duration))
	}
	for _, f := range b.all("attack_rust") {
		r.rust(e, f.Count)
	}
	if s.air {
		for _, f := range b.all("air_attack_rust") {
			r.rust(e, f.Count)
		}
	}
	ex, ey := e.box().Center()
	if !s.skill {
		for _, f := range b.all("attack_rust_chance") {
			if r.procs.Chance(f.Chance) {
				r.rust(e, f.Count)
			}
		}
		for _, f := range b.all("attack_skill_cooldown") {
			r.runSkill(steps(f.Duration))
		}
		if f := b.first("air_attack_whirlwind"); f != nil && s.air && !r.swing.whirled {
			r.swing.whirled = true
			r.around(ex, ey, f.Radius, func(o *enemy) { o.shove(float32(s.dir) * f.Speed) })
		}
		return
	}
	for _, f := range b.all("skill_dust_slow") {
		r.around(ex, ey, f.Radius, func(o *enemy) { r.slow(o, f.Amount, steps(f.Duration)) })
	}
	for _, f := range b.all("skill_slow") {
		r.slow(e, f.Amount, steps(f.Duration))
	}
	if bl := s.volley; bl != nil {
		if !bl.hit[s.foe] {
			bl.hit[s.foe] = true
			bl.hits++
		}
		if f := b.first("skill_multi_hit_refund"); f != nil && !bl.refunded && !bl.echo && bl.hits >= f.Count {
			bl.refunded = true
			r.runSkill(int(math.Round(f.Amount * float64(r.weapon.cooldown))))
		}
		if f := b.first("skill_sandstorm"); f != nil && !bl.stormed {
			bl.stormed = true
			rad := float32(f.Radius)
			r.storms = append(r.storms, storm{box: physics.Box{X: ex - rad, Y: ey - rad, W: 2 * rad, H: 2 * rad}, left: steps(f.Duration), slow: f.Amount, hold: 1})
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
	drop := e.row.Parts
	if e.row.Machine {
		drop += b.count("parts_on_machine_kill")
	}
	if e.rust > 0 {
		drop += b.count("parts_on_rusted_kill")
	}
	if r.Practising() {
		// What the practice rooms send is for learning on, so skipping them costs nothing.
		drop = 0
	}
	parts := r.gain(float64(drop))
	r.events = append(r.events, Event{Kind: EventDefeat, Parts: parts, Source: source, Target: e.row.ID})
	if e.row.Behavior == content.BehaviorSpore {
		r.leaveFog(e)
	}
	if b.first("air_kill_refresh") != nil && !r.body.Grounded {
		r.airJump = true
		r.spareDodges = max(r.spareDodges, 1)
	}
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
	e.rust = min(r.rustCap(), e.rust+n)
	if f := r.build.first("rust_break_armor"); f != nil && e.rust >= f.Limit && e.shieldUp() {
		e.breakShield()
		r.events = append(r.events, Event{Kind: EventShieldBreak, Source: SourceRust, Target: e.row.ID})
	}
}

// rustCap is the most rust stacks an enemy carries, after the relics that raise it.
func (r *Run) rustCap() int {
	n := r.content.Statuses.RustCap
	for _, f := range r.build.all("rust_cap") {
		n = max(n, f.Limit)
	}
	return n
}

// stepRust adds the rust of the relics that rust over time, then deals each rusted enemy its stacks' damage once a rust tick has passed.
func (r *Run) stepRust() {
	st := &r.content.Statuses
	tick := steps(st.RustTick)
	b := &r.build
	if f := b.first("rust_pulse"); f != nil {
		if r.pulse++; r.pulse >= steps(f.Interval) {
			r.pulse = 0
			for _, e := range r.enemies {
				if e.rust > 0 {
					r.rust(e, b.count("rust_pulse"))
				}
			}
		}
	}
	for _, e := range r.enemies {
		f := b.first("slowed_rust")
		if f == nil || e.dead || !e.slowed() {
			e.slowRust = 0
			continue
		}
		if e.slowRust++; e.slowRust >= steps(f.Interval) {
			e.slowRust = 0
			r.rust(e, b.count("slowed_rust"))
		}
	}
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

// gainShell grows n salt shells, up to the cap the relics raise, and reports whether one grew.
func (r *Run) gainShell(n int) bool {
	limit := r.content.Statuses.ShellCap
	for _, f := range r.build.all("shell_cap") {
		limit = max(limit, f.Limit)
	}
	if n <= 0 || r.shells >= limit {
		return false
	}
	r.shells = min(limit, r.shells+n)
	r.events = append(r.events, Event{Kind: EventShell})
	return true
}

// slow slows e by by for n steps; with the relics that stack slows, each adds a stack, and a full stack roots it.
func (r *Run) slow(e *enemy, by float64, n int) {
	if e.dead {
		return
	}
	e.slow(by, n)
	if f := r.build.first("slow_stacks"); f != nil && e.root == 0 {
		if e.stacks++; e.stacks >= f.Limit {
			e.stacks = 0
			e.root = steps(f.Duration)
		}
	}
}

// hurt resolves a on the hero: a dodge avoids it, the recovery after the last hit ignores it, a salt shell stops it, and otherwise it takes health after the relics that cut damage taken.
func (r *Run) hurt(a Attack) {
	v, b := &r.vitals, &r.build
	if v.health <= 0 {
		return
	}
	if v.invulnerableNow() {
		n := len(r.events)
		r.events = v.hit(a, r.events)
		if len(r.events) > n && r.events[n].Kind == EventPerfectDodge {
			if b.first("perfect_dodge_shell") != nil {
				r.gainShell(1)
			}
			x, y := r.body.Bounds().Center()
			for _, f := range b.all("perfect_dodge_slow_time") {
				r.around(x, y, f.Radius, func(e *enemy) { r.slow(e, f.Amount, steps(f.Duration)) })
			}
		}
		return
	}
	if v.recoverLeft > 0 && !a.tick {
		// Recovering from the last hit, the hero ignores this one.
		return
	}
	if a.from != nil && a.from.row.Behavior == content.BehaviorShoot {
		for _, f := range b.all("reflect_projectiles") {
			if r.procs.Chance(f.Chance) {
				r.harm(a.from, a.Damage, SourceReflect)
				return
			}
		}
	}
	if a.from != nil {
		for _, f := range b.all("slow_attackers") {
			r.slow(a.from, f.Amount, steps(f.Duration))
		}
	}
	if r.shells > 0 {
		r.shells--
		if !a.tick {
			v.recoverLeft = v.recover
		}
		r.events = append(r.events, Event{Kind: EventShellBreak, Source: a.Source})
		for _, f := range b.all("heal_on_shell_break") {
			r.healFlat(int(f.Amount))
		}
		for _, f := range b.all("shell_break_skill_cooldown") {
			r.runSkill(steps(f.Duration))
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
	for _, f := range b.all("dodge_skill_cooldown") {
		r.runSkill(steps(f.Duration))
	}
	if n := b.count("air_dodge_shell"); !r.body.Grounded && r.roomAirShells < n && r.gainShell(1) {
		r.roomAirShells++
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
		if !p.trap {
			if p.left--; p.left <= 0 {
				continue
			}
		}
		sprung := false
		for _, e := range r.enemies {
			if e.hittable() && !p.caught[e] && overlaps(p.box, e.box()) {
				p.caught[e] = true
				e.root = max(e.root, p.root)
				if sprung = p.trap; sprung {
					break
				}
			}
		}
		if !sprung {
			kept = append(kept, p)
		}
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
		r.around(x, y, f.Radius, func(e *enemy) { r.slow(e, f.Amount, steps(f.Duration)) })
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

// enteredRoom fires what the relics held do as the hero enters a new zone, and as a fight starts when fight is set: a room's, which starts on entering it.
func (r *Run) enteredRoom(newZone, fight bool) {
	b := &r.build
	if fight {
		r.startFight(physics.Box{W: float32(r.cols) * r.tile, H: float32(r.rows) * r.tile})
	}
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

// startFight fires what the relics held do as a fight starts, within area: a room's on entering it, or about the hero as a level's group wakes.
func (r *Run) startFight(area physics.Box) {
	b := &r.build
	r.roomSkills, r.roomAirShells = 0, 0
	r.gainShell(b.count("room_shell"))
	for _, f := range b.all("room_sand_traps") {
		r.layTraps(f, area)
	}
}

// layTraps buries f's sand traps on ground of area drawn at random, away from where the hero stands.
func (r *Run) layTraps(f *content.Effect, area physics.Box) {
	start := r.body.Bounds()
	var spots []physics.Box
	rad := float32(f.Radius)
	c0, c1 := max(0, int(area.X/r.tile)), min(r.cols, int(area.Right()/r.tile)+1)
	r0, r1 := max(0, int(area.Y/r.tile)), min(r.rows-1, int(area.Bottom()/r.tile)+1)
	for row := r0; row < r1; row++ {
		for col := c0; col < c1; col++ {
			if r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 || r.grid.TileFlagsAt(col, row+1)&physics.TileSolid == 0 {
				continue
			}
			x, floor := (float32(col)+0.5)*r.tile, float32(row+1)*r.tile
			if abs(x-(start.X+start.W/2)) < 3*r.tile {
				continue
			}
			spots = append(spots, physics.Box{X: x - rad, Y: floor - rad/2, W: 2 * rad, H: rad / 2})
		}
	}
	for range min(f.Count, len(spots)) {
		i := r.procs.Intn(len(spots))
		r.pools = append(r.pools, pool{box: spots[i], trap: true, root: steps(f.Duration), caught: map[*enemy]bool{}})
		spots = append(spots[:i], spots[i+1:]...)
	}
}

// stepStorms drops the dust the hero trails as it runs, and slows the enemies in each storm and patch of dust until it settles.
func (r *Run) stepStorms() {
	hero := r.body.Bounds()
	if f := r.build.first("dust_trail"); f != nil && r.body.Grounded && abs(hero.X-r.trailX) >= hero.W {
		r.trailX = hero.X
		h := hero.H / 4
		r.storms = append(r.storms, storm{box: physics.Box{X: hero.X, Y: hero.Bottom() - h, W: hero.W, H: h}, left: steps(f.Duration), slow: f.Amount, hold: steps(f.Duration)})
	}
	kept := r.storms[:0]
	for _, s := range r.storms {
		if s.left--; s.left <= 0 {
			continue
		}
		for _, e := range r.enemies {
			// Lingering sand holds a slow on without stacking it, as a fresh slow would.
			if e.hittable() && overlaps(s.box, e.box()) {
				e.slow(s.slow, s.hold)
			}
		}
		kept = append(kept, s)
	}
	r.storms = kept
}

// skillCharges is how many uses of the skill its cooldown banks: one, or the most the relics held store.
func (r *Run) skillCharges() int {
	n := 1
	for _, f := range r.build.all("skill_charges") {
		n = max(n, f.Limit)
	}
	return n
}

// runSkill runs the skill's cooldown n steps on, up to every charge banked.
func (r *Run) runSkill(n int) {
	if r.skillAge >= 0 {
		r.skillAge = min(r.skillCharges()*r.weapon.cooldown, r.skillAge+n)
	}
}

// tickSkill runs the skill's cooldown a step, faster below the health of the relics that speed it.
func (r *Run) tickSkill() {
	if r.skillAge < 0 {
		return
	}
	cut := 0.0
	for _, f := range r.build.all("low_health_skill_cooldown") {
		if float64(r.vitals.health) < f.Threshold*float64(r.vitals.maxHealth) {
			cut += f.Amount
		}
	}
	r.skillClock += 1 / max(0.1, 1-cut)
	n := int(r.skillClock)
	r.skillClock -= float64(n)
	r.runSkill(n)
}

// spendSkill uses a charge of the skill, once it is ready.
func (r *Run) spendSkill() {
	if r.skillAge < 0 {
		r.skillAge = r.skillCharges() * r.weapon.cooldown
	}
	r.skillAge = max(0, r.skillAge-r.weapon.cooldown)
}
