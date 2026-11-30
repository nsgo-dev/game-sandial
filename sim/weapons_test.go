package sim

import (
	"slices"
	"testing"

	"github.com/oneo-me/game-test-02/content"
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

func TestTheBossOffersAWeaponAndRareRelicsAndItsParts(t *testing.T) {
	c := *content.Default()
	c.Relics = slices.Clone(c.Relics)
	for i := range c.Relics {
		if c.Relics[i].Rarity == content.Rare {
			c.Relics[i].Initial = true
		}
	}
	weapons := map[string]bool{}
	for seed := range uint64(8) {
		c.Bosses = slices.Clone(c.Bosses)
		r, err := newRun(&c, seed, []Stop{{Kind: RoomBoss, Layout: c.Layouts[content.LayoutBoss]}})
		if err != nil {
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
		if want := c.Economy.BossParts; parts != want {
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
	if len(weapons) != 2 {
		t.Fatalf("the boss offered only %v, want both the pole and the longbow", weapons)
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
	for _, id := range []string{"pole", "longbow"} {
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
	for _, id := range []string{"pole", "longbow"} {
		play := func() (Hero, []Arrow) {
			r := armed(t, id, "#...............................#\n#P.......D..D..D...............E#\n#################################\n")
			for i := range 10 * StepRate {
				r.Step(Input{MoveX: float32(i/90%2*2 - 1), Attack: i%7 < 2, Skill: i%200 == 3, Dodge: i%61 == 0, Jump: i%45 < 10})
			}
			return r.Hero(), r.Arrows()
		}
		h1, a1 := play()
		h2, a2 := play()
		if h1 != h2 || !slices.Equal(a1, a2) {
			t.Errorf("the %s played two different runs from the same inputs", id)
		}
	}
}
