package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// armed is tableRun with the hero holding the weapon id from the start.
func armed(t *testing.T, id, tiles string) *Run {
	t.Helper()
	return tableRun(t, tiles, func(c *content.Content) { c.Player.StartWeapon = id })
}

// hitsOf returns the hits r's events reported over n steps of in.
func hitsOf(r *Run, n int, in func(i int) Input) []Event {
	var hits []Event
	for i := range n {
		r.Step(in(i))
		for _, e := range r.Events() {
			if e.Kind == EventHit {
				hits = append(hits, e)
			}
		}
	}
	return hits
}

func TestThePolesThrustReachesFarAlongAThinStrip(t *testing.T) {
	w := content.Default().Weapon("pole")
	// The dummy stands four tiles off, beyond the knife's reach but within the pole's.
	far := "#..............#\n#P...D........E#\n################\n"
	for _, tc := range []struct {
		weapon string
		hits   bool
	}{{"dagger", false}, {"pole", true}} {
		r := armed(t, tc.weapon, far)
		if got := len(hitsOf(r, StepRate, func(i int) Input { return Input{Attack: i == 0} })) > 0; got != tc.hits {
			t.Errorf("the %s's first hit landed %v on a dummy four tiles off, want %v", tc.weapon, got, tc.hits)
		}
	}
	r := armed(t, "pole", far)
	for r.Hero().Phase != PhaseActive {
		r.Step(Input{Attack: true})
	}
	box, hero := r.Hero().Strike, r.Hero().Box
	if box.W != hero.W/2+float32(w.Reach) || box.H != float32(w.HitHeight) || box.H >= hero.H/2 {
		t.Fatalf("the thrust strikes %v from a %v hero, want %d past its front and %d tall, a thin strip", box, hero, w.Reach, w.HitHeight)
	}
}

func TestThePoleVaultLeapsHighForwardAndStabsTheGroundOnLanding(t *testing.T) {
	w := content.Default().Weapon("pole")
	r := armed(t, "pole", emptyFloor)
	start := r.Hero().Box
	r.Step(Input{Skill: true})
	if !slices.Contains(kinds(r.Events()), EventSkill) {
		t.Fatal("pressing skill did not vault")
	}
	top, landed := start.Y, false
	for range 3 * StepRate {
		r.Step(Input{})
		top = min(top, r.Hero().Box.Y)
		if h := r.Hero(); h.Grounded && !h.Hopping {
			landed = true
			break
		}
	}
	h := r.Hero()
	if !landed || h.Box.X <= start.X+120 {
		t.Fatalf("the vault landed %v at x %v from %v, want a landing well forward", landed, h.Box.X, start.X)
	}
	if start.Y-top < 2*start.H {
		t.Fatalf("the vault rose %v, want higher than twice the hero's height", start.Y-top)
	}

	// The landing stabs a dummy where it comes down once, with the skill.
	r = armed(t, "pole", "#................#\n#P.......D......E#\n##################\n")
	hits := hitsOf(r, 3*StepRate, func(i int) Input { return Input{Skill: i == 0} })
	if len(hits) != 1 || hits[0].Source != "pole/skill" || hits[0].Damage != w.SkillDamage {
		t.Fatalf("the landing struck %+v, want one %d pole/skill hit", hits, w.SkillDamage)
	}
}

func TestTheLongbowShootsWhereTheHeroFacesWhileMoving(t *testing.T) {
	w := content.Default().Weapon("longbow")
	r := armed(t, "longbow", "#..........................#\n#..........................#\n#........P.........D......E#\n############################\n")
	start := r.Hero().Box.X
	hits := hitsOf(r, StepRate, func(i int) Input { return Input{MoveX: -1, Attack: i%2 == 0} })
	if len(hits) == 0 || hits[0].Source != "longbow" || hits[0].Damage != w.Damage[0] {
		t.Fatalf("shooting landed %+v, want arrows of %d on the dummy ahead", hits, w.Damage[0])
	}
	if r.Hero().Box.X >= start {
		t.Fatalf("the hero stood at %v from %v while shooting and pushing left, want it to walk", r.Hero().Box.X, start)
	}
	if !r.Hero().Strike.Empty() {
		t.Fatal("the bow strikes in front of the hero")
	}

	// A foe off the hero's row is not aimed at: the arrow flies straight ahead under it.
	r = armed(t, "longbow", "#..........................#\n#.................D........#\n#.................=........#\n#..........................#\n#.......P.................E#\n############################\n")
	if hits := hitsOf(r, StepRate, func(i int) Input { return Input{Attack: i%2 == 0} }); len(hits) != 0 {
		t.Fatalf("shooting ahead landed %+v on the dummy above, want no aim", hits)
	}
	for _, a := range r.Arrows() {
		if a.VY != 0 || a.VX <= 0 {
			t.Fatalf("an arrow flew at %v, %v, want straight ahead", a.VX, a.VY)
		}
	}
}

func TestAnArrowFallsOnTheFirstFoeAndThePiercingArrowCrossesTheRow(t *testing.T) {
	w := content.Default().Weapon("longbow")
	row := "#...............................#\n#P...D..D..D...................E#\n#################################\n"
	r := armed(t, "longbow", row)
	hits := hitsOf(r, StepRate/2, func(i int) Input { return Input{Attack: i == 0} })
	if len(hits) != 1 {
		t.Fatalf("one arrow landed %d hits, want it to fall on the first dummy", len(hits))
	}

	r = armed(t, "longbow", row)
	r.Step(Input{Skill: true})
	charge := steps(w.SkillCharge)
	x := r.Hero().Box.X
	for range charge - 1 {
		r.Step(Input{MoveX: 1, Attack: true})
		if !r.Hero().Charging || slices.Contains(kinds(r.Events()), EventSkill) || len(r.Arrows()) != 0 {
			t.Fatal("the piercing arrow flew before its charge was full")
		}
	}
	if r.Hero().Box.X != x {
		t.Fatal("the hero moved while charging")
	}
	hits = hitsOf(r, 2*StepRate, func(int) Input { return Input{} })
	if len(hits) != 3 {
		t.Fatalf("the piercing arrow landed %d hits, want one on each of the three dummies", len(hits))
	}
	for _, e := range hits {
		if e.Source != "longbow/skill" || e.Damage != w.SkillDamage {
			t.Fatalf("the piercing arrow landed %+v, want %d longbow/skill", e, w.SkillDamage)
		}
	}
}

func TestADodgeCancelsTheChargeWithoutSpendingTheSkill(t *testing.T) {
	r := armed(t, "longbow", emptyFloor)
	r.Step(Input{Skill: true})
	r.Step(Input{Dodge: true})
	if h := r.Hero(); h.Charging || !h.SkillReady {
		t.Fatalf("after a dodge the hero charges %v with the skill ready %v, want the charge dropped and the skill kept", h.Charging, h.SkillReady)
	}
}

func TestTheBossOffersWeaponsOnlyAtItsChance(t *testing.T) {
	c := *content.Default()
	offers := func(chance float64) int {
		c.Economy.BossWeaponChance = chance
		n := 0
		for seed := range uint64(40) {
			r, err := newRun(&c, seed, []Stop{{Kind: RoomBoss, Layout: c.Layouts[content.LayoutBoss]}})
			if err != nil {
				t.Fatal(err)
			}
			if err := r.unlock(weaponsUnlocked(&c)); err != nil {
				t.Fatal(err)
			}
			r.offerBossChoice()
			ch, _ := r.Choice()
			if slices.ContainsFunc(ch.Options, func(o Option) bool { return o.Kind == OptionWeapon }) {
				n++
			}
		}
		return n
	}
	if n := offers(0); n != 0 {
		t.Errorf("at chance 0, %d of 40 boss choices offered a weapon", n)
	}
	if n := offers(0.5); n < 8 || n > 32 {
		t.Errorf("at chance 0.5, %d of 40 boss choices offered a weapon, want about half", n)
	}
	if n := offers(1); n != 40 {
		t.Errorf("at chance 1, %d of 40 boss choices offered a weapon", n)
	}
}

func TestTheBossOffersAWeaponAndRareRelicsAndItsParts(t *testing.T) {
	c := *content.Default()
	c.Economy.BossWeaponChance = 1
	c.Relics = slices.Clone(c.Relics)
	for i := range c.Relics {
		if c.Relics[i].Rarity == content.Rare {
			c.Relics[i].Initial = true
		}
	}
	weapons := map[string]bool{}
	for seed := range uint64(32) {
		c.Bosses = slices.Clone(c.Bosses)
		r, err := newRun(&c, seed, []Stop{{Kind: RoomBoss, Layout: c.Layouts[content.LayoutBoss]}})
		if err != nil {
			t.Fatal(err)
		}
		if err := r.unlock(weaponsUnlocked(&c)); err != nil {
			t.Fatal(err)
		}
		var parts int
		stepUntil(t, r, Input{}, 10*StepRate, func() bool {
			r.boss.core.dead = true
			for _, e := range r.Events() {
				if e.Kind == EventParts {
					parts += e.Parts
				}
			}
			return r.choice != nil
		})
		if want := int(math.Round(float64(c.Economy.BossParts) * c.Zones[0].IncomeScale)); parts != want {
			t.Fatalf("seed %d: the beaten boss gave %d parts, want bossParts %d", seed, parts, want)
		}
		ch, _ := r.Choice()
		var got []*content.Weapon
		for _, o := range ch.Options {
			switch {
			case o.Kind == OptionWeapon:
				got = append(got, o.Weapon)
			case o.Kind != OptionRelic || o.Relic.Rarity != content.Rare:
				t.Fatalf("seed %d: the boss offers %+v, want rare relics and weapons", seed, o)
			}
		}
		if len(ch.Options) != c.Economy.RelicChoices || len(got) != c.Economy.BossWeapons || got[0] == r.Weapon() {
			t.Fatalf("seed %d: the boss offers %d options, %d of them weapons, want %d with %d weapon other than the knife", seed, len(ch.Options), len(got), c.Economy.RelicChoices, c.Economy.BossWeapons)
		}
		weapons[got[0].ID] = true
		i := slices.IndexFunc(ch.Options, func(o Option) bool { return o.Kind == OptionWeapon })
		r.pick(i)
		if r.Weapon() != got[0] || !slices.Contains(kinds(r.Events()), EventWeapon) {
			t.Fatalf("seed %d: picking %s left %s held", seed, got[0].ID, r.Weapon().ID)
		}
	}
	if len(weapons) != 5 {
		t.Fatalf("the boss offered only %v, want the pole, longbow, hammer, chain and gnomon blade", weapons)
	}
}

func TestSwappingDropsTheOldWeaponsSkillAndKeepsTheRelicsCooldownCut(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "old_pocket_watch")
	r.Step(Input{Skill: true})
	if len(r.Blades()) == 0 {
		t.Fatal("the knife threw no blade")
	}
	bow := r.content.Weapon("longbow")
	r.equip(bow)
	cut := r.build.sum("skill_cooldown")
	if h := r.Hero(); len(r.Blades()) != 0 || !h.SkillReady || r.Weapon() != bow || r.weapon.cooldown != scaled(bow.SkillCooldown.Seconds(), 1-cut) {
		t.Fatalf("after the swap: %d blades, skill ready %v, weapon %s, cooldown %d steps; want the bow ready with its cooldown cut by %v", len(r.Blades()), h.SkillReady, r.Weapon().ID, r.weapon.cooldown, cut)
	}
}

func TestTheGnomonEchoRepeatsEveryWeaponsSkill(t *testing.T) {
	for _, id := range []string{"pole", "longbow", "hammer", "chain", "gnomon_blade"} {
		r := armed(t, id, "#...............................#\n#P.......D..D..D...............E#\n#################################\n")
		give(t, r, "gnomon_pendant", "old_pocket_watch", "dawn_shard", "rewind_gear", "scale_stone", "slow_clock")
		var echoes int
		for i := range 4 * StepRate {
			r.Step(Input{Skill: i == 0})
			for _, e := range r.Events() {
				if e.Kind == EventSkill && e.Source == id+"/echo" {
					echoes++
				}
			}
		}
		if echoes != 1 {
			t.Errorf("the %s's skill echoed %d times, want once", id, echoes)
		}
	}
}

func TestEveryWeaponReplaysExactly(t *testing.T) {
	for _, id := range []string{"pole", "longbow", "hammer", "chain", "gnomon_blade"} {
		play := func() (Hero, []Arrow, []Shockwave, []Hook, []Afterimage) {
			r := armed(t, id, "#...............................#\n#P.......D..D..D...............E#\n#################################\n")
			for i := range 10 * StepRate {
				r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Skill: i%200 == 3, Dodge: i%61 == 0, Jump: i%45 < 10})
			}
			return r.Hero(), r.Arrows(), r.Shockwaves(), r.Hooks(), r.Afterimages()
		}
		h1, a1, s1, k1, i1 := play()
		h2, a2, s2, k2, i2 := play()
		if h1 != h2 || !slices.Equal(a1, a2) || !slices.Equal(s1, s2) || !slices.Equal(k1, k2) || !slices.Equal(i1, i2) {
			t.Errorf("the %s played two different runs from the same inputs", id)
		}
	}
}

func TestTheHammerBreaksShieldsAndKnocksEnemiesBack(t *testing.T) {
	w := content.Default().Weapon("hammer")
	r := armed(t, "hammer", "#................#\n#.P.c...........E#\n##################\n")
	startX := r.Enemies()[0].Box.X
	if !r.Enemies()[0].Shielded {
		t.Fatal("the guard did not start shielded")
	}
	var broke, hit bool
	for i := range StepRate {
		r.Step(Input{Attack: i == 0})
		for _, e := range r.Events() {
			if e.Kind == EventShieldBreak {
				broke = true
			}
			if e.Kind == EventHit && e.Damage == w.Damage[0] {
				hit = true
			}
		}
	}
	if !broke || !hit || r.Enemies()[0].Shielded {
		t.Fatalf("hammer hit guard: broke=%v hit=%v shielded=%v, want shield broken and %d damage dealt", broke, hit, r.Enemies()[0].Shielded, w.Damage[0])
	}
	if r.Enemies()[0].Box.X <= startX+30 {
		t.Fatalf("guard stood at %v from %v, want heavy knockback", r.Enemies()[0].Box.X, startX)
	}
}

func TestGroundSlamSendsShockwavesLeftAndRight(t *testing.T) {
	w := content.Default().Weapon("hammer")
	r := armed(t, "hammer", "#......................#\n#..D.....P.....D......E#\n########################\n")
	r.Step(Input{Skill: true})
	waves := r.Shockwaves()
	if len(waves) != 2 || waves[0].Dir == waves[1].Dir {
		t.Fatalf("ground slam spawned %+v, want two shockwaves running left and right", waves)
	}
	hits := hitsOf(r, 2*StepRate, func(int) Input { return Input{} })
	if len(hits) != 2 {
		t.Fatalf("ground slam landed %d hits, want one on each dummy to the left and right", len(hits))
	}
	for _, e := range hits {
		if e.Source != "hammer/skill" || e.Damage != w.SkillDamage {
			t.Fatalf("ground slam hit %+v, want %d hammer/skill", e, w.SkillDamage)
		}
	}

	// From the air, ground slam plunges down and sends its shockwaves on landing.
	r = armed(t, "hammer", "#......................#\n#......................#\n#......................#\n#..D.....P.....D......E#\n########################\n")
	for range 12 {
		r.Step(Input{Jump: true})
	}
	if r.Hero().Grounded {
		t.Fatal("hero did not leave the ground before airborne ground slam")
	}
	r.Step(Input{Skill: true})
	if !r.Hero().Slamming || len(r.Shockwaves()) != 0 {
		t.Fatalf("airborne ground slam: slamming=%v waves=%d, want plunging without waves yet", r.Hero().Slamming, len(r.Shockwaves()))
	}
	hits = hitsOf(r, 2*StepRate, func(int) Input { return Input{} })
	if len(hits) != 2 {
		t.Fatalf("airborne ground slam landed %d hits, want both dummies hit after landing", len(hits))
	}
}

func TestTheHookChainPullsSmallEnemiesAndNotHeavyOnes(t *testing.T) {
	// Small enemy (sand_flea) at mid-range is pulled closer to the hero.
	r := armed(t, "chain", "#..................#\n#.P...f...........E#\n####################\n")
	r.enemies[0].health = 200
	hx, _ := r.Hero().Box.Center()
	startDist := r.Enemies()[0].Box.X - hx
	hits := hitsOf(r, StepRate, func(i int) Input { return Input{Attack: i == 0} })
	if len(hits) == 0 {
		t.Fatal("the hook chain did not hit the sand flea")
	}
	endDist := r.Enemies()[0].Box.X - hx
	if endDist >= startDist-20 {
		t.Fatalf("sand flea moved from %v to %v past hero, want it pulled closer", startDist, endDist)
	}

	// Large/elite enemy (salt_shell_beast) is not pulled toward the hero: knockback pushes it away (push >= 0).
	r = armed(t, "chain", "#..................#\n#.P...k...........E#\n####################\n")
	var landed bool
	for i := range StepRate {
		r.Step(Input{Attack: i == 0})
		if _, ok := eventOf(r.Events(), EventHit); ok {
			landed = true
			if r.enemies[0].push < 0 {
				t.Fatalf("salt shell beast received pull push %v, want large enemies not pulled", r.enemies[0].push)
			}
			break
		}
	}
	if !landed {
		t.Fatal("the hook chain did not hit the salt shell beast")
	}
}

func TestFlyingHookHooksAWallOrEnemyAndPullsTheHero(t *testing.T) {
	w := content.Default().Weapon("chain")
	// Hook a wall ahead within skillRange: pulls the hero close to the wall.
	r := armed(t, "chain", "#.......#\n#.P....E#\n#########\n")
	startX := r.Hero().Box.X
	r.Step(Input{Skill: true})
	var latched bool
	for range StepRate {
		r.Step(Input{})
		if r.Hero().Hooking {
			latched = true
		}
	}
	if !latched || r.Hero().Box.X <= startX+200 {
		t.Fatalf("wall hook latched=%v, hero x=%v from %v, want hero pulled to the wall", latched, r.Hero().Box.X, startX)
	}

	// Hook an enemy ahead: pulls the hero to it and deals skillDamage on arrival.
	r = armed(t, "chain", "#..................#\n#.P.....D.........E#\n####################\n")
	startX = r.Hero().Box.X
	hits := hitsOf(r, StepRate, func(i int) Input { return Input{Skill: i == 0} })
	if len(hits) != 1 || hits[0].Source != "chain/skill" || hits[0].Damage != w.SkillDamage {
		t.Fatalf("enemy hook landed %+v, want one %d chain/skill hit", hits, w.SkillDamage)
	}
	if r.Hero().Box.X <= startX+150 {
		t.Fatalf("after enemy hook hero stood at %v from %v, want hero pulled to the dummy", r.Hero().Box.X, startX)
	}
}

func TestTheGnomonBladeAttacksFastestOfAllWeapons(t *testing.T) {
	c := content.Default()
	blade := c.Weapon("gnomon_blade")
	for i := range c.Weapons {
		if w := &c.Weapons[i]; w != blade && w.AttackInterval <= blade.AttackInterval {
			t.Errorf("the %s attacks every %v, no slower than the gnomon blade's %v", w.ID, w.AttackInterval, blade.AttackInterval)
		}
	}
	if blade.Hits() < 3 {
		t.Errorf("the gnomon blade's combo has %d hits, want a flurry of at least 3", blade.Hits())
	}
}

// echoHits counts the hits of the gnomon blade's afterimages over n steps of in.
func echoHits(r *Run, n int, in func(i int) Input) (hits []Event) {
	for _, e := range hitsOf(r, n, in) {
		if e.Source == "gnomon_blade/skill" {
			hits = append(hits, e)
		}
	}
	return hits
}

func TestTheEchoRepeatsTheAttacksFromWhereItWasLeft(t *testing.T) {
	w := content.Default().Weapon("gnomon_blade")
	r := armed(t, "gnomon_blade", "#...........................#\n#.PD.......................E#\n#############################\n")
	r.Step(Input{Skill: true})
	if got := r.Afterimages(); len(got) != 1 || !got[0].Recording {
		t.Fatalf("the echo left %+v, want one afterimage recording", got)
	}
	left := r.Afterimages()[0].Pose.Box
	// Three hits on the dummy, then walk away: the afterimage stays and repeats them.
	gap := steps(w.AttackInterval) + 2
	var heroHits int
	for _, e := range hitsOf(r, 3*gap, func(i int) Input { return Input{Attack: i%gap == 0} }) {
		if e.Source == w.ID {
			heroHits++
		}
	}
	if heroHits != 3 {
		t.Fatalf("the hero landed %d hits, want 3", heroHits)
	}
	away := func(int) Input { return Input{MoveX: -1} }
	hits := echoHits(r, steps(w.SkillDelay)-3*gap+11, away)
	if a := r.Afterimages(); len(hits) != 1 || len(a) != 1 || a[0].Pose.Box != left || r.Hero().Box == left {
		t.Fatalf("after %d repeated hits the afterimage is %+v, want it repeating the first where it was left at %+v as the hero walks away", len(hits), a, left)
	}
	hits = append(hits, echoHits(r, 3*gap, away)...)
	if len(hits) != 3 {
		t.Fatalf("the afterimage repeated %d hits, want the hero's 3", len(hits))
	}
	for i, e := range hits {
		if e.Damage != w.Damage[i] {
			t.Errorf("repeated hit %d dealt %d, want the combo's %d", i+1, e.Damage, w.Damage[i])
		}
	}
	// Once its recording is over and it has repeated all, it fades.
	hitsOf(r, steps(w.SkillRecord)+steps(w.SkillDelay), func(int) Input { return Input{} })
	if a := r.Afterimages(); len(a) != 0 {
		t.Fatalf("the afterimage still stands: %+v", a)
	}
}

func TestTheGnomonSetEchoesTheEchoWithASecondAfterimage(t *testing.T) {
	w := content.Default().Weapon("gnomon_blade")
	r := armed(t, "gnomon_blade", "#...........................#\n#.PD.......................E#\n#############################\n")
	give(t, r, "gnomon_pendant", "old_pocket_watch", "dawn_shard", "rewind_gear", "scale_stone", "slow_clock")
	r.Step(Input{Skill: true})
	// Wait for the set's afterimage, then strike once: both afterimages record it and repeat it.
	hitsOf(r, StepRate, func(int) Input { return Input{} })
	if n := len(r.Afterimages()); n != 2 {
		t.Fatalf("%d afterimages stand, want the echo's and the set's", n)
	}
	if !r.Afterimages()[1].Echo {
		t.Fatal("the second afterimage is not marked as the set's echo")
	}
	hits := echoHits(r, steps(w.SkillDelay)+StepRate, func(i int) Input { return Input{Attack: i == 0} })
	if len(hits) != 2 {
		t.Fatalf("the afterimages repeated %d hits, want the one hit twice", len(hits))
	}
}
