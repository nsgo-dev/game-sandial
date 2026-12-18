package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// The relics unlocks add to the pools: the last three of each tag, the cross-tag relics and the merge relics.

func TestAMergeRelicCountsItsTwoTagsAsTheLarger(t *testing.T) {
	c := content.Default()
	held := relics(t, c, "quicksand_bell", "hourglass_shard", "dust_bag", "gnomon_pendant", "dusk_sand")
	counts := CountTags(held)
	// Sand holds 3 and the merge relic, gnomon 1 and the merge relic: both count as sand's 4.
	if counts["sand"] != 4 || counts["gnomon"] != 4 {
		t.Fatalf("CountTags = %v, want sand and gnomon 4", counts)
	}
	want := []string{"sand/2", "sand/4", "gnomon/2", "gnomon/4"}
	if got := tierNames(ActiveTiers(c.Sets, counts)); !slices.Equal(got, want) {
		t.Fatalf("ActiveTiers = %v, want %v", got, want)
	}
	// The other merge relic leaves sand and gnomon alone.
	counts = CountTags(relics(t, c, "rust_nail", "corrosive_oil", "old_gear", "rusted_wind", "feather_boots"))
	if counts["rust"] != 4 || counts["wind"] != 4 || counts["sand"] != 0 {
		t.Fatalf("CountTags = %v, want rust and wind 4", counts)
	}

	r := tableRun(t, emptyFloor, nil)
	give(t, r, "gnomon_pendant", "quicksand_bell", "hourglass_shard", "dust_bag")
	r.events = r.events[:0]
	give(t, r, "dusk_sand")
	var tiers []string
	for _, e := range r.events {
		if e.Kind == EventTier {
			tiers = append(tiers, e.Target)
		}
	}
	if !slices.Equal(tiers, []string{"sand/4", "gnomon/2", "gnomon/4"}) {
		t.Fatalf("taking the merge relic switched on %v, want sand/4 and both gnomon tiers", tiers)
	}
	// The gnomon 2-piece tier's 20% cut joins the pendant's 10%.
	if want := int(math.Round(knife().SkillCooldown.Seconds() * 0.7 * StepRate)); r.weapon.cooldown != want {
		t.Fatalf("skill cooldown %d steps, want %d", r.weapon.cooldown, want)
	}
}

// weaponsUnlocked holds every weapon unlock and nothing else, so the pools offer weapons as before they were unlocked.
func weaponsUnlocked(c *content.Content) Unlocks {
	var u Unlocks
	for _, row := range c.Unlocks {
		if row.Kind == content.UnlockWeapon {
			u.IDs = append(u.IDs, row.ID)
		}
	}
	return u
}

// unlockedRun is a run of one room with every unlock held.
func unlockedRun(t *testing.T) *Run {
	t.Helper()
	r := tableRun(t, emptyFloor, nil)
	if err := r.unlock(Unlocks{All: true}); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestThePoolsHoldTheStartingRelicsUnlessAllRelicsAreUnlocked(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	for _, rel := range r.relicPool(true) {
		if !rel.Initial {
			t.Fatalf("the starting pool holds %s", rel.ID)
		}
	}
	r = unlockedRun(t)
	give(t, r, "rust_nail")
	if got, want := len(r.relicPool(true)), len(r.content.Relics)-1; got != want {
		t.Fatalf("with every relic unlocked the pool holds %d, want every relic but the one held, %d", got, want)
	}
	for _, rel := range r.relicPool(false) {
		if rel.Rarity == content.Legendary {
			t.Fatalf("a pool outside boss rewards holds the merge relic %s", rel.ID)
		}
	}
}

func TestRareRelicsFillTheEliteTheBossAndTheShopOnceUnlocked(t *testing.T) {
	r := unlockedRun(t)
	legendary := 0
	for range 300 {
		r.offerRelicChoice(false)
		for _, o := range r.choice.options {
			if o.Relic.Rarity == content.Legendary {
				t.Fatalf("a combat choice offered the merge relic %s", o.Relic.ID)
			}
		}
		r.offerEliteChoice()
		if !slices.ContainsFunc(r.choice.options, func(o Option) bool { return o.Relic.Rarity == content.Rare }) {
			t.Fatal("an elite choice offered no rare relic")
		}
		if slices.ContainsFunc(r.choice.options, func(o Option) bool { return o.Relic.Rarity == content.Legendary }) {
			t.Fatal("an elite choice offered a merge relic")
		}
		r.offerBossChoice()
		for _, o := range r.choice.options {
			switch {
			case o.Kind != OptionRelic:
			case o.Relic.Rarity == content.Common:
				t.Fatalf("a boss choice offered the common %s", o.Relic.ID)
			case o.Relic.Rarity == content.Legendary:
				legendary++
			}
		}
	}
	if legendary == 0 {
		t.Fatal("300 boss choices never offered a merge relic")
	}

	r.shop = &shop{shelves: []shelf{{kind: content.ShelfRelic}, {kind: content.ShelfWeaponOrRare}}}
	r.content = withoutWeaponShelf(r.content)
	for range 100 {
		r.stock()
		if sh := r.shop.shelves[0]; sh.relic.Rarity != content.Common {
			t.Fatalf("a relic shelf sells the %s %s", sh.relic.Rarity, sh.relic.ID)
		}
		if sh := r.shop.shelves[1]; sh.relic.Rarity != content.Rare {
			t.Fatalf("the weapon or rare shelf sells the %s %s", sh.relic.Rarity, sh.relic.ID)
		}
	}
}

// withoutWeaponShelf returns c with shops that never stock a weapon.
func withoutWeaponShelf(c *content.Content) *content.Content {
	cc := *c
	cc.Economy.WeaponShelfChance = 0
	return &cc
}

func TestSandTrapsRootTheFirstEnemyToStepIn(t *testing.T) {
	r, e := flea(t, "sand_trap")
	r.enteredRoom(false, true)
	if len(r.pools) != 2 {
		t.Fatalf("entering a room buried %d traps, want 2", len(r.pools))
	}
	hero := r.body.Bounds()
	for _, p := range r.pools {
		if !p.trap || p.box.Bottom() != hero.Bottom() || math.Abs(float64(p.box.X-hero.X)) < float64(2*r.tile) {
			t.Fatalf("a trap at %v, want it on the ground away from the hero at %v", p.box, hero)
		}
	}
	b := e.box()
	r.pools[0].box.X = b.X
	for range 120 {
		r.stepDodgeEffects()
	}
	if e.root != steps(r.build.first("room_sand_traps").Duration) || len(r.pools) != 1 {
		t.Fatalf("the flea rooted %d steps with %d traps left, want the trap's root and the trap sprung", e.root, len(r.pools))
	}
}

func TestTheSandHeartRootsAFullStackOfSlows(t *testing.T) {
	r, e := flea(t, "sand_heart")
	r.slow(e, 0.1, 60)
	r.slow(e, 0.1, 60)
	if e.root != 0 {
		t.Fatal("two slows rooted the flea")
	}
	r.slow(e, 0.1, 60)
	if e.root != steps(r.build.first("slow_stacks").Duration) || e.stacks != 0 {
		t.Fatalf("three slows rooted %d steps and left %d stacks, want the heart's root and none", e.root, e.stacks)
	}
}

func TestTheStasisVialSlowsWhatTheSkillHits(t *testing.T) {
	r, e := flea(t, "stasis_vial")
	hitFor(r, e, strike{damage: 1})
	if e.slowed() {
		t.Fatal("a basic hit slowed the flea")
	}
	hitFor(r, e, strike{damage: 1, skill: true})
	if e.slowBy != 0.7 || e.slowLeft != steps(r.build.first("skill_slow").Duration) {
		t.Fatalf("the skill slowed by %v for %d steps, want 70%% for 3 s", e.slowBy, e.slowLeft)
	}
}

func TestMachinesAndRustedEnemiesDropMoreParts(t *testing.T) {
	for _, tc := range []struct {
		glyph byte
		relic string
		rust  bool
	}{
		{content.GlyphRustCrab, "salvage_manual", false},
		{content.GlyphSandFlea, "scrap_recycling", true},
	} {
		r, row := lone(t, tc.glyph, nil)
		give(t, r, tc.relic)
		e := r.enemies[0]
		if tc.rust {
			r.rust(e, 1)
		}
		r.harm(e, e.health, "test")
		if want := row.Parts + 3; r.parts != want {
			t.Errorf("%s: beating the %s dropped %d parts, want %d", tc.relic, row.ID, r.parts, want)
		}
	}
}

func TestTheRustCoreAndAcidRainRaiseRust(t *testing.T) {
	r, e := flea(t, "rust_core", "acid_rain_can")
	r.rust(e, 20)
	if e.rust != 8 {
		t.Fatalf("rust %d, want the core's cap of 8", e.rust)
	}
	o := r.enemies[0]
	o.rust = 1
	for range steps(r.build.first("rust_pulse").Interval) {
		r.stepRust()
	}
	if o.rust != 3 {
		t.Fatalf("after the acid rain's interval rust is %d, want 2 more than 1", o.rust)
	}
}

func TestTheSwiftSashRunsFaster(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	base := r.ctrl.Config().RunSpeed
	give(t, r, "swift_sash")
	if got := r.ctrl.Config().RunSpeed; math.Abs(float64(got-base*1.1)) > 1e-3 || r.runSpeed != got {
		t.Fatalf("run speed %v (%v for dashes and hops), want 10%% more than %v", got, r.runSpeed, base)
	}
}

func TestTheWindEyeStrikesHarderJustAfterADodge(t *testing.T) {
	r, e := flea(t, "wind_eye")
	if d := hitFor(r, e, strike{damage: 20}); d != 20 {
		t.Fatalf("a hit with no dodge dealt %d, want 20", d)
	}
	r.vitals.dodgeAge = steps(r.build.first("damage_after_dodge").Window)
	if d := hitFor(r, e, strike{damage: 20}); d != 25 {
		t.Fatalf("a hit just after a dodge dealt %d, want 25", d)
	}
}

func TestAKillInTheAirGivesBackAJumpAndADodge(t *testing.T) {
	r, e := flea(t, "chaser_feather")
	r.Step(Input{Jump: true})
	stepUntil(t, r, Input{}, 2*StepRate, func() bool { return r.body.VY > 0 })
	r.harm(e, e.health, "test")
	if !r.airJump || r.spareDodges != 1 {
		t.Fatalf("a kill in the air gave back air jump %v and %d dodges, want both", r.airJump, r.spareDodges)
	}
	// The hero's own air jumps go first, then the one the kill gave back adds to them.
	for i := range r.content.Player.AirJumps {
		r.Step(Input{Jump: true})
		r.Step(Input{})
		if !r.airJump {
			t.Fatalf("air jump %d of the hero's own used the one the kill gave back", i+1)
		}
	}
	r.Step(Input{Jump: true})
	r.Step(Input{})
	if r.body.VY >= 0 || r.airJump {
		t.Fatalf("a jump in the air rose at %v with the air jump left %v, want it used", r.body.VY, r.airJump)
	}
}

func TestTheReflectingSlabSendsShotsBack(t *testing.T) {
	r, _ := lone(t, content.GlyphSurveyDrone, func(e *content.Enemy) { e.Health = 1 << 20 })
	give(t, r, "reflecting_slab")
	drone := r.enemies[0]
	reflected := 0
	for range 1000 {
		r.vitals.health, r.vitals.recoverLeft = r.vitals.maxHealth, 0
		before := drone.health
		r.hurt(Attack{Damage: 5, Source: drone.source(), from: drone})
		if drone.health < before {
			reflected++
			if r.vitals.health != r.vitals.maxHealth {
				t.Fatal("a reflected shot hurt the hero")
			}
		}
	}
	if reflected < 240 || reflected > 360 {
		t.Fatalf("%d of 1000 shots reflected, want about 30%%", reflected)
	}
	flea := &enemy{row: &content.Enemy{Behavior: content.BehaviorLeap}}
	r.vitals.recoverLeft = 0
	r.hurt(Attack{Damage: 5, from: flea})
	if r.vitals.health == r.vitals.maxHealth && r.shells == 0 {
		t.Fatal("a leap was reflected")
	}
}

func TestTheSaltWallAndWhiteSaltWorkWithShells(t *testing.T) {
	r, e := flea(t, "salt_wall", "white_salt")
	r.gainShell(1)
	r.gainShell(1)
	r.gainShell(1)
	if r.shells != 2 {
		t.Fatalf("%d shells, want the wall's 2", r.shells)
	}
	if d := hitFor(r, e, strike{damage: 10}); d != 12 {
		t.Fatalf("a hit with a shell dealt %d, want 12", d)
	}
	r.shells = 0
	if d := hitFor(r, e, strike{damage: 10}); d != 10 {
		t.Fatalf("a hit without a shell dealt %d, want 10", d)
	}
}

func TestTheSlowClockSlowsWhatIsNearAPerfectDodge(t *testing.T) {
	r, e := flea(t, "slow_clock")
	r.body.Translate(e.box().X-r.body.Bounds().X-60, 0)
	r.vitals.dodgeAge = 0
	r.hurt(Attack{Damage: 10})
	if f := r.build.first("perfect_dodge_slow_time"); e.slowBy != f.Amount || e.slowLeft != steps(f.Duration) {
		t.Fatalf("a perfect dodge slowed the flea by %v for %d steps", e.slowBy, e.slowLeft)
	}
}

func TestTheDoubleScaleStoresTwoSkills(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "double_scale")
	r.spendSkill()
	if !r.skillReady() {
		t.Fatal("one use of two charges left the skill unready")
	}
	r.spendSkill()
	if r.skillReady() {
		t.Fatal("two uses of two charges left the skill ready")
	}
	for range 3 * r.weapon.cooldown {
		r.tickSkill()
	}
	if r.skillAge != 2*r.weapon.cooldown {
		t.Fatalf("the cooldown banked %d steps, want two cooldowns", r.skillAge)
	}
}

func TestTheStoppedClockHalvesTheCooldownAtLowHealth(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "stopped_clock")
	r.skillAge = 0
	for range 10 {
		r.tickSkill()
	}
	if r.skillAge != 10 {
		t.Fatalf("at full health 10 steps ran %d of the cooldown", r.skillAge)
	}
	r.vitals.health = r.vitals.maxHealth / 5
	for range 10 {
		r.tickSkill()
	}
	if r.skillAge != 30 {
		t.Fatalf("below 30%% health 10 steps ran %d of the cooldown, want 20", r.skillAge-10)
	}
}

func TestTheCollectorBadgeGrowsWithEveryFiveRelics(t *testing.T) {
	r, e := flea(t, "collector_badge", "salt_charm", "rust_nail", "feather_boots")
	if d := hitFor(r, e, strike{damage: 100, skill: true}); d != 100 {
		t.Fatalf("with 4 relics a hit dealt %d, want 100", d)
	}
	give(t, r, "haggling")
	if d := hitFor(r, e, strike{damage: 100, skill: true}); d != 103 {
		t.Fatalf("with 5 relics a hit dealt %d, want 103", d)
	}
}

func TestTheLuckyCoinWidensSomeChests(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "lucky_coin")
	wide := 0
	for range 1000 {
		r.offerRelicChoice(true)
		if len(r.choice.options) == 4 {
			wide++
		}
		r.offerRelicChoice(false)
		if len(r.choice.options) != 3 {
			t.Fatal("the coin widened a choice that is not a chest's")
		}
	}
	if wide < 240 || wide > 360 {
		t.Fatalf("%d of 1000 chests offered 4, want about 30%%", wide)
	}
}

func TestTheMemoryPageBringsBackMoreMemories(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "memory_page")
	r.end(Dead)
	if e, ok := eventOf(r.events, EventMemory); r.Handed() != 2 || r.Lost() != 0 || !ok || e.Memories != 2 {
		t.Fatalf("the run ended with %d memories handed in and %d lost, want the page's 2 kept through the death", r.Handed(), r.Lost())
	}
}

func TestTheRustSandstormRustsTheSlowed(t *testing.T) {
	r, e := flea(t, "rust_sandstorm")
	e.slow(0.1, 1000)
	for range steps(r.build.first("slowed_rust").Interval) {
		r.stepRust()
	}
	if e.rust != 1 {
		t.Fatalf("a second slowed left %d rust, want 1", e.rust)
	}
}

func TestSandsOfTimeLeaveASandstormWhereTheSkillHits(t *testing.T) {
	r, e := flea(t, "sands_of_time")
	v := newVolley(r.foes(), false)
	foe := len(r.dummies)
	r.land(e, strike{damage: 1, skill: true, volley: &v, foe: foe})
	r.land(e, strike{damage: 1, skill: true, volley: &v, foe: foe})
	if len(r.storms) != 1 || e.slowed() {
		t.Fatalf("one skill left %d sandstorms and slowed the flea %v, want one storm and no slow yet", len(r.storms), e.slowed())
	}
	r.stepStorms()
	if !e.slowed() || e.slowBy != r.build.first("skill_sandstorm").Amount {
		t.Fatal("the sandstorm did not slow the flea in it")
	}
	for range steps(r.build.first("skill_sandstorm").Duration) {
		r.stepStorms()
	}
	if len(r.storms) != 0 {
		t.Fatal("the sandstorm outlasted its duration")
	}
}

func TestTheSaltSandGuardSlowsAttackers(t *testing.T) {
	r, e := flea(t, "salt_sand_guard")
	r.hurt(Attack{Damage: 5, Source: e.source(), from: e})
	if f := r.build.first("slow_attackers"); e.slowBy != f.Amount || e.slowLeft != steps(f.Duration) {
		t.Fatalf("the attacker slowed by %v for %d steps", e.slowBy, e.slowLeft)
	}
}

func TestTheDustRiderTrailsDustThatSlows(t *testing.T) {
	r, e := flea(t, "dust_rider")
	stepUntil(t, r, Input{MoveX: 1}, StepRate, func() bool { return len(r.storms) > 0 })
	dust := r.storms[0].box
	b := e.box()
	e.body.Body.Translate(dust.X-b.X, dust.Bottom()-b.Bottom())
	r.stepStorms()
	if !e.slowed() {
		t.Fatal("a flea in the dust was not slowed")
	}
}

func TestRustWingRustsFromTheAir(t *testing.T) {
	r, e := flea(t, "rust_wing")
	hitFor(r, e, strike{damage: 1})
	if e.rust != 0 {
		t.Fatal("a hit on the ground rusted")
	}
	hitFor(r, e, strike{damage: 1, air: true})
	if e.rust != 2 {
		t.Fatalf("a hit from the air left %d rust, want 2", e.rust)
	}
}

func TestTheSaltWindGrowsAShellOnTheFirstAirDodgeOfARoom(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "salt_wind")
	r.dodged()
	if r.shells != 0 {
		t.Fatal("a dodge on the ground grew a shell")
	}
	r.body.Grounded = false
	r.dodged()
	if r.shells != 1 {
		t.Fatal("a dodge in the air grew no shell")
	}
	r.shells = 0
	r.dodged()
	if r.shells != 0 {
		t.Fatal("a second air dodge in the room grew a shell")
	}
	if err := r.enter(r.at); err != nil {
		t.Fatal(err)
	}
	r.body.Grounded = false
	r.dodged()
	if r.shells != 1 {
		t.Fatal("the first air dodge of the next room grew no shell")
	}
}

func TestDodgesAndBrokenShellsRunTheSkillsCooldown(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "wind_mark", "still_salt")
	r.skillAge = 0
	r.dodged()
	if want := steps(r.build.first("dodge_skill_cooldown").Duration); r.skillAge != want {
		t.Fatalf("a dodge ran %d steps of the cooldown, want %d", r.skillAge, want)
	}
	r.skillAge = 0
	r.shells = 1
	r.hurt(Attack{Damage: 5})
	if want := min(r.weapon.cooldown, steps(r.build.first("shell_break_skill_cooldown").Duration)); r.skillAge != want {
		t.Fatalf("a broken shell ran %d steps of the cooldown, want %d", r.skillAge, want)
	}
}

func TestTheSaltMerchantsPactShellsInShopsAndHalvesHeals(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "salt_merchant_pact")
	if got, want := r.price(&shelf{kind: content.ShelfHeal}), int(math.Round(float64(r.content.Economy.HealPrice)*0.5)); got != want {
		t.Fatalf("the heal shelf costs %d, want %d", got, want)
	}
	if got := r.price(&shelf{kind: content.ShelfRelic, relic: r.content.Relic("rust_nail")}); got != r.content.Economy.CommonRelicPrice {
		t.Fatalf("a relic costs %d, want the full %d", got, r.content.Economy.CommonRelicPrice)
	}
	c := content.Default()
	s := enterShop(t, c, 3)
	give(t, s, "salt_merchant_pact")
	s.shells = 0
	if err := s.enter(s.at); err != nil {
		t.Fatal(err)
	}
	if s.shells != 1 {
		t.Fatalf("entering a shop grew %d shells, want 1", s.shells)
	}
}
