package sim

import (
	"math"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// flea returns a run of one sand flea, holding the relics of ids, and the flea.
func flea(t *testing.T, ids ...string) (*Run, *enemy) {
	t.Helper()
	r, _ := lone(t, content.GlyphSandFlea, func(e *content.Enemy) { e.Health = 1000 })
	give(t, r, ids...)
	r.events = r.events[:0]
	return r, r.enemies[0]
}

// hitFor lands a basic hit of dmg on e and returns the damage it dealt.
func hitFor(r *Run, e *enemy, s strike) int {
	before := e.health
	r.land(e, s)
	return before - e.health
}

func TestRelicsChangeTheHerosNumbers(t *testing.T) {
	c := content.Default()
	r := tableRun(t, emptyFloor, nil)
	base := r.Hero()
	give(t, r, "salt_charm", "gnomon_pendant", "old_pocket_watch", "wind_chime", "mirror_flake", "feather_boots")
	if h := r.Hero(); h.MaxHealth != base.MaxHealth+15 || h.Health != base.Health+15 {
		t.Errorf("health %d/%d, want 15 more of both than %d/%d", h.Health, h.MaxHealth, base.Health, base.MaxHealth)
	}
	// The pendant's 10% and the gnomon 2-piece tier's 20% add up.
	if want := int(math.Round(knife().SkillCooldown.Seconds() * 0.7 * StepRate)); r.weapon.cooldown != want {
		t.Errorf("skill cooldown %d steps, want %d", r.weapon.cooldown, want)
	}
	if want := int(math.Round(c.Player.DodgeCooldown.Seconds() * 0.85 * StepRate)); r.vitals.cooldown != want {
		t.Errorf("dodge cooldown %d steps, want %d", r.vitals.cooldown, want)
	}
	if want := int(math.Round(c.Player.PerfectDodgeWindow.Seconds() * 1.5 * StepRate)); r.vitals.perfect != want {
		t.Errorf("perfect window %d steps, want %d", r.vitals.perfect, want)
	}
	if got, want := r.ctrl.Config().JumpSpeed, c.Movement.JumpSpeed*float32(math.Sqrt(1.15)); got != want {
		t.Errorf("jump speed %v, want %v for a jump 15%% higher", got, want)
	}
}

func TestSandSlowsAndItsRelicsPlayOnSlowedEnemies(t *testing.T) {
	r, e := flea(t, "quicksand_bell", "hourglass_shard", "dust_bag", "sandpaper_gloves")
	if hitFor(r, e, strike{damage: 10}) != 10 || !e.slowed() {
		t.Fatalf("the first hit dealt the base damage and slowed %v, want the 2-piece tier to slow", e.slowed())
	}
	// The 4-piece tier adds 30% to enemies already slowed.
	if d := hitFor(r, e, strike{damage: 10}); d != 13 && d != int(math.Round(13*r.content.Statuses.CritDamage)) {
		t.Fatalf("a hit on a slowed flea dealt %d, want 13 or a critical 13", d)
	}
	if e.slowBy != 0.2 {
		t.Fatalf("slowed by %v, want the tier's 20%% with no dodge before", e.slowBy)
	}
	r.vitals.dodgeAge = 10
	hitFor(r, e, strike{damage: 1})
	if e.slowBy != 0.4 {
		t.Fatalf("a hit just after a dodge slowed by %v, want the bell's 40%%", e.slowBy)
	}
	// A slowed flea's timers run at 60% speed, and its attack waits 20% longer.
	ready := e.ready
	for range 10 {
		e.step(r.body.Bounds(), r.grid, r.gravity, r.maxFall, r.slowedInterval())
	}
	if got := e.ready - ready; got != 6 {
		t.Fatalf("10 steps slowed by 40%% ran %d of its timer, want 6", got)
	}
}

func TestCriticalHitsOnSlowedEnemiesFollowTheirChance(t *testing.T) {
	r, e := flea(t, "sandpaper_gloves")
	crits := 0
	for range 1000 {
		e.slow(0.1, 60)
		r.events = r.events[:0]
		r.land(e, strike{damage: 10})
		if ev, _ := eventOf(r.events, EventHit); ev.Crit {
			crits++
		}
	}
	if crits < 100 || crits > 200 {
		t.Fatalf("%d critical hits in 1000, want about 15%%", crits)
	}
}

func TestBeatingASlowedEnemyWithDriedFruitHeals(t *testing.T) {
	r, e := flea(t, "dried_fruit")
	r.vitals.health = 50
	e.health = 5
	e.slow(0.2, 60)
	r.land(e, strike{damage: 10})
	if r.vitals.health != 52 {
		t.Fatalf("health %d, want 2 more than 50", r.vitals.health)
	}
}

func TestRustStacksTickAndBreakShields(t *testing.T) {
	r, _ := lone(t, content.GlyphRustCrab, func(e *content.Enemy) { e.Health = 1000 })
	give(t, r, "rust_nail", "corrosive_oil", "rusted_edge", "iron_filings")
	e := r.enemies[0]
	// Hitting its shield adds the edge's stack even though the shield blocks the hit.
	cx, cy := e.box().Center()
	front := cx + float32(e.facing)*100
	r.land(e, strike{damage: 10, x: front, y: cy, skill: true})
	if e.rust != 1 || e.health != 1000 {
		t.Fatalf("a blocked hit left %d rust and %d health, want 1 rust and no damage", e.rust, e.health)
	}
	// The 2-piece tier adds a stack on every hit that lands, the edge one more while the shield stands.
	r.land(e, strike{damage: 1, x: cx, y: e.box().Y - 10, skill: true})
	if e.rust != 3 {
		t.Fatalf("a hit from above left %d rust, want 3", e.rust)
	}
	// Rust deals each stack's damage every tick, 30% more with the oil.
	st := r.content.Statuses
	before := e.health
	for range steps(st.RustTick) {
		r.stepRust()
	}
	if got, want := before-e.health, int(math.Round(float64(3*st.RustDamage)*1.3)); got != want {
		t.Fatalf("a rust tick dealt %d, want %d", got, want)
	}
	give(t, r, "old_gear", "salvage_manual")
	r.events = r.events[:0]
	r.rust(e, 2)
	if _, ok := eventOf(r.events, EventShieldBreak); !ok || e.shieldUp() || e.blocks(front, cy) {
		t.Fatal("five stacks with the 4-piece tier left the shield standing")
	}
	if e.rust != st.RustCap {
		t.Fatalf("rust %d, want the cap %d", e.rust, st.RustCap)
	}
	r.rust(e, 3)
	if e.rust != st.RustCap {
		t.Fatalf("rust grew past the cap to %d", e.rust)
	}
	// The crab is a machine, which the gear strikes 15% harder.
	if d := hitFor(r, e, strike{damage: 20}); d != 23 {
		t.Fatalf("a hit on the machine crab dealt %d, want 23", d)
	}
}

func TestDodgingScattersIronFilingsOnNearbyEnemies(t *testing.T) {
	r, e := flea(t, "iron_filings")
	r.dodged()
	if e.rust != 0 {
		t.Fatal("filings reached a flea far away")
	}
	r.body.Translate(e.box().X-r.body.Bounds().X-60, 0)
	r.dodged()
	if e.rust != 2 {
		t.Fatalf("filings left %d rust on a flea nearby, want 2", e.rust)
	}
}

func TestRustSpreadsFromTheDeadWithTheSixPieceTier(t *testing.T) {
	r, _ := lone(t, content.GlyphSandFlea, func(e *content.Enemy) { e.Pack = 2; e.Health = 1000 })
	give(t, r, "rust_nail", "corrosive_oil", "old_gear", "rusted_edge", "iron_filings", "salvage_manual")
	a, b := r.enemies[0], r.enemies[1]
	r.rust(a, 4)
	a.health = 1
	r.land(a, strike{damage: 5})
	if !a.dead || b.rust != 4 {
		t.Fatalf("the rusted flea dead %v, its neighbour's rust %d, want its 4 stacks passed on", a.dead, b.rust)
	}
}

func TestSaltShellsStopHits(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "salt_charm", "crystal_cluster", "salt_pauldron", "mirror_flake")
	r.enteredRoom(false, true)
	if r.Hero().Shells != 1 {
		t.Fatalf("entering a room with the 2-piece tier grew %d shells, want 1", r.Hero().Shells)
	}
	r.enteredRoom(false, true)
	if r.shells != 1 {
		t.Fatalf("shells grew past the cap to %d", r.shells)
	}
	r.vitals.health = 50
	r.hurt(Attack{Damage: 30, Source: "x"})
	if r.shells != 0 || r.vitals.health != 55 {
		t.Fatalf("a hit on the shell left %d shells and %d health, want none and the cluster's 5 healed", r.shells, r.vitals.health)
	}
	// The pauldron cuts 8%; standing still a second with the pillar cuts 20% more.
	r.vitals.recoverLeft = 0
	r.hurt(Attack{Damage: 50, Source: "x"})
	if r.vitals.health != 9 {
		t.Fatalf("health %d after a 50 hit, want 46 taken", r.vitals.health)
	}
	give(t, r, "salt_pillar")
	r.vitals.health = 100
	r.still = steps(r.build.first("still_damage_taken").Window)
	r.vitals.recoverLeft = 0
	r.hurt(Attack{Damage: 50, Source: "x"})
	if r.vitals.health != 64 {
		t.Fatalf("health %d after a 50 hit standing still, want 36 taken", r.vitals.health)
	}
}

func TestShellShardsAndPerfectDodgesWithTheSaltTiers(t *testing.T) {
	r, e := flea(t, "salt_charm", "salt_pauldron", "mirror_flake", "crystal_cluster", "salt_pillar", "reflecting_slab")
	r.body.Translate(e.box().X-r.body.Bounds().X-60, 0)
	r.gainShell(1)
	before := e.health
	r.hurt(Attack{Damage: 10})
	if f := r.build.first("shell_shards"); before-e.health != f.Damage {
		t.Fatalf("the shell's shards dealt %d, want %d", before-e.health, f.Damage)
	}
	r.vitals.dodgeAge = 0
	r.hurt(Attack{Damage: 10})
	if r.shells != 1 {
		t.Fatalf("a perfect dodge with the 6-piece tier left %d shells, want 1", r.shells)
	}
}

func TestTheGnomonRelicsPlayOnTheSkill(t *testing.T) {
	r, e := flea(t, "dawn_shard", "rewind_gear", "old_pocket_watch")
	w := r.weapon.row
	if boost := r.thrown(); boost != 0.5 {
		t.Fatalf("the room's first skill carries %v, want the dawn shard's 50%%", boost)
	}
	if boost := r.thrown(); boost != 0 {
		t.Fatalf("the second skill carries %v, want nothing", boost)
	}
	if d := hitFor(r, e, strike{damage: w.SkillDamage, skill: true, boost: 0.5}); d != int(math.Round(float64(w.SkillDamage)*1.5)) {
		t.Fatalf("the boosted skill dealt %d", d)
	}
	r.vitals.health = 100
	r.hurt(Attack{Damage: 50})
	if r.vitals.health != 65 {
		t.Fatalf("health %d after a 50 hit just after the skill, want 35 taken", r.vitals.health)
	}
	r.skillAge = 0
	hitFor(r, e, strike{damage: 1})
	if r.skillAge != steps(r.build.first("attack_skill_cooldown").Duration) {
		t.Fatalf("a basic hit ran the cooldown to %d steps", r.skillAge)
	}
}

func TestASkillThatHitsThreeEnemiesGivesBackCooldown(t *testing.T) {
	r, _ := lone(t, content.GlyphSandFlea, func(e *content.Enemy) { e.Pack = 3; e.Health = 1000 })
	give(t, r, "scale_stone")
	r.throwBlade(0, 0, 1, 0, false, false)
	bl := &r.blades[0]
	r.skillAge = 0
	for i, e := range r.enemies {
		r.land(e, strike{damage: 1, skill: true, volley: &bl.volley, foe: len(r.dummies) + i})
		r.land(e, strike{damage: 1, skill: true, volley: &bl.volley, foe: len(r.dummies) + i})
	}
	if want := int(math.Round(0.3 * float64(r.weapon.cooldown))); r.skillAge != want {
		t.Fatalf("cooldown run %d steps after three enemies hit, want %d given back once", r.skillAge, want)
	}
}

func TestTheGnomonSixPieceTierEchoesTheSkill(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "gnomon_pendant", "old_pocket_watch", "dawn_shard", "rewind_gear", "scale_stone", "slow_clock")
	r.Step(Input{Skill: true})
	echoes := 0
	for range steps(r.build.first("skill_echo").Interval) + 1 {
		r.Step(Input{})
		for _, e := range r.Events() {
			if e.Kind == EventSkill && e.Source == "dagger/echo" {
				echoes++
			}
		}
	}
	if echoes != 1 || len(r.Blades()) != 2 || !r.Blades()[1].Echo {
		t.Fatalf("%d echoes and %d blades, want the afterimage's blade beside the hero's", echoes, len(r.Blades()))
	}
}

// airDodgeTwice jumps holding jump, so the kite string glides, dodges at the top, and once the first dodge's invulnerable time is over dodges again, reporting whether the second dodge started.
func airDodgeTwice(t *testing.T, ids ...string) bool {
	t.Helper()
	r := tableRun(t, "#..............#\n#..............#\n#..............#\n#..............#\n#..............#\n#..............#\n#P............E#\n################\n", nil)
	give(t, r, ids...)
	r.Step(Input{Jump: true})
	stepUntil(t, r, Input{Jump: true}, 2*StepRate, func() bool { return r.body.VY > 0 })
	r.Step(Input{Jump: true})
	if g := r.glideSpeed(); r.body.VY > g {
		t.Fatalf("falling at %v holding jump, want at most the glide's %v", r.body.VY, g)
	}
	r.Step(Input{Jump: true, Dodge: true})
	stepUntil(t, r, Input{Jump: true}, StepRate, func() bool { return !r.vitals.invulnerableNow() })
	r.Step(Input{Jump: true, Dodge: true})
	if r.body.Grounded {
		t.Fatal("the hero landed before the second dodge")
	}
	return r.vitals.dodgeAge == 0
}

func TestTheKiteGlidesAndTheWindTierDodgesAgainInTheAir(t *testing.T) {
	if airDodgeTwice(t, "kite_string") {
		t.Fatal("a second dodge in the air started on cooldown without the wind 2-piece tier")
	}
	if !airDodgeTwice(t, "kite_string", "wind_chime") {
		t.Fatal("the wind 2-piece tier gave no second dodge in the air")
	}
}

func TestWindTiersStrikeFromTheAirAndThroughEnemies(t *testing.T) {
	r, e := flea(t, "feather_boots", "kite_string", "whirlwind_blade", "wind_chime", "falling_stone", "swift_sash")
	if d := hitFor(r, e, strike{damage: 10, air: true}); d != 13 {
		t.Fatalf("an air hit dealt %d, want 30%% more of 10", d)
	}
	r.body.Translate(e.box().X-r.body.Bounds().X, 0)
	r.vitals.dodgeAge = 0
	r.dodged()
	before := e.health
	r.stepDodgeEffects()
	if before-e.health != r.build.first("dodge_through_damage").Damage || r.spareDodges != 1 {
		t.Fatalf("dodging through dealt %d and gave back %d dodges", before-e.health, r.spareDodges)
	}
	r.stepDodgeEffects()
	if r.spareDodges != 1 {
		t.Fatal("one dodge passed the same flea twice")
	}
	before = e.health
	r.landed(r.build.first("landing_impact").Speed)
	if before-e.health != r.build.first("landing_impact").Damage {
		t.Fatalf("a hard landing dealt %d", before-e.health)
	}
}

func TestQuicksandRootsEnemiesThatStepIn(t *testing.T) {
	r, e := flea(t, "quicksand_bell", "hourglass_shard", "dust_bag", "sandpaper_gloves", "dried_fruit", "sand_trap")
	r.body.Translate(e.box().X-r.body.Bounds().X, 0)
	r.dodged()
	r.stepDodgeEffects()
	if e.root == 0 || e.pace() != 0 {
		t.Fatal("a flea in the quicksand was not rooted")
	}
	x := e.box().X
	e.step(r.body.Bounds(), r.grid, r.gravity, r.maxFall, 0)
	if e.box().X != x {
		t.Fatal("a rooted flea moved")
	}
}

func TestScavengeRelicsRaisePartsAndCutPrices(t *testing.T) {
	r, e := flea(t, "scavenger_bag", "haggling", "treasure_compass", "piggy_bank", "old_map")
	e.health = 1
	r.land(e, strike{damage: 5})
	// The bag's 15% and the 2-piece tier's 15% add up to 1.3 parts a flea, kept in fractions.
	if r.parts != 1 || math.Abs(r.partsExact-1.3) > 1e-9 {
		t.Fatalf("parts %d (%v), want 1.3", r.parts, r.partsExact)
	}
	if got := r.RerollPrice(); got != r.content.Economy.RerollPrice/2 {
		t.Errorf("RerollPrice() = %d, want half", got)
	}
	if !r.RevealBranches() || r.ExtraBranches() != 1 {
		t.Errorf("RevealBranches %v, ExtraBranches %d, want true and 1", r.RevealBranches(), r.ExtraBranches())
	}
	if d, shelves := r.ShopDiscount(); d != 0.25 || shelves != 1 {
		t.Errorf("ShopDiscount() = %v, %d, want the 4-piece tier's 25%% and a shelf", d, shelves)
	}
	r.parts = 1000
	r.enteredRoom(true, true)
	if r.parts != 1050 {
		t.Fatalf("entering a new zone with 1000 parts left %d, want the piggy bank's 50 at most", r.parts)
	}
}
