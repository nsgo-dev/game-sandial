package sim

import (
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// advanceTo plays a run of seed, beating every room's waves and boss, until the hero stands in a room of zone and kind.
func advanceTo(t *testing.T, seed uint64, zone int, kind RoomKind) *Run {
	t.Helper()
	r, err := Start(content.Default(), seed)
	if err != nil {
		t.Fatal(err)
	}
	for r.State() == Playing {
		if l := r.Location(); l.Zone == zone && l.Kind == kind {
			return r
		}
		if k := r.Location().Kind; k == RoomCombat || k == RoomElite || k == RoomBoss {
			beatWaves(t, r)
		}
		leave(r)
	}
	t.Fatalf("the run ended %v before a %v room of zone %d", r.State(), kind, zone)
	return nil
}

func TestEnteringTheNextZoneAnnouncesItAndPaysThePiggyBank(t *testing.T) {
	r := advanceTo(t, 2, 0, RoomBoss)
	beatWaves(t, r)
	if r.choice != nil {
		r.pick(0)
	}
	r.build = newBuild(r.content, nil)
	r.take(r.content.Relic("piggy_bank"))
	r.parts = 200
	leaveBoss(t, r)
	if l := r.Location(); l.ZoneID != "salt_flats" || l.ZoneSteps != 0 {
		t.Fatalf("leaving the coast's boss room led to %+v, want the salt flats just entered", l)
	}
	zone, ok := eventOf(r.Events(), EventZone)
	if !ok || zone.Target != "salt_flats" {
		t.Fatalf("entering the salt flats reported %v, want a zone event", kinds(r.Events()))
	}
	got, _ := eventOf(r.Events(), EventParts)
	if got.Parts != 20 || r.Parts() != 220 {
		t.Fatalf("the piggy bank paid %d to %d parts, want 10%% of 200", got.Parts, r.Parts())
	}
}

// beatGroup wakes the level's group matching ok, beats it and steps once, returning the parts it paid.
func beatGroup(t *testing.T, r *Run, ok func(Group) bool) (Group, int) {
	t.Helper()
	gi := slices.IndexFunc(r.Level().Groups, ok)
	if gi < 0 {
		t.Fatalf("the level of %s has no such group among %+v", r.Zone().ID, r.Level().Groups)
	}
	r.wake(gi)
	for _, e := range r.lvl.groups[gi].members {
		e.dead = true
	}
	r.Step(Input{})
	got := 0
	for _, e := range r.Events() {
		if e.Kind == EventParts {
			got += e.Parts
		}
	}
	return r.Level().Groups[gi], got
}

func TestZoneTwoGroupsPayByItsIncomeScale(t *testing.T) {
	r := advanceTo(t, 4, 1, RoomLevel)
	r.build = newBuild(r.content, nil)
	_, got := beatGroup(t, r, func(g Group) bool { return !g.Elite })
	if want := int(math.Round(float64(r.content.Economy.CombatParts) * r.Zone().IncomeScale)); got != want {
		t.Fatalf("a salt flats group paid %d parts, want %d", got, want)
	}
}

func TestAnEliteGroupPaysItsPartsAMemoryAndARelicChoice(t *testing.T) {
	r := advanceTo(t, 5, 1, RoomLevel)
	r.build = newBuild(r.content, nil)
	memories := r.Memories()
	g, got := beatGroup(t, r, func(g Group) bool { return g.Elite })
	if !slices.ContainsFunc(g.Enemies, func(id string) bool { return r.content.Enemy(id).Elite }) {
		t.Fatalf("the elite group %s sends no elite: %v", g.Encounter, g.Enemies)
	}
	e := &r.content.Economy
	if want := int(math.Round(float64(e.EliteParts) * r.Zone().IncomeScale)); got != want {
		t.Fatalf("the elite group paid %d parts, want %d", got, want)
	}
	if r.Memories()-memories != e.EliteMemories {
		t.Fatalf("the elite group gave %d memories, want %d", r.Memories()-memories, e.EliteMemories)
	}
	ch, ok := r.Choice()
	if !ok || len(ch.Options) != e.RelicChoices || slices.ContainsFunc(ch.Options, func(o Option) bool { return o.Kind != OptionRelic }) {
		t.Fatalf("the elite group offered %+v, want a choice of %d relics", ch, e.RelicChoices)
	}
}

func TestTheEliteChoiceHoldsARareWhileThePoolHasOne(t *testing.T) {
	var rare string
	r := tableRun(t, flat, func(c *content.Content) {
		c.Relics = slices.Clone(c.Relics)
		for i := range c.Relics {
			if c.Relics[i].Rarity == content.Rare && len(c.Relics[i].Tags) == 1 {
				c.Relics[i].Initial, rare = true, c.Relics[i].ID
				break
			}
		}
	})
	for range 20 {
		r.choice = nil
		r.offerEliteChoice()
		if !slices.ContainsFunc(r.choice.options, func(o Option) bool { return o.Relic.ID == rare }) {
			t.Fatalf("the elite choice offered %v without the pool's one rare %s", r.choice.options, rare)
		}
	}
}

func TestTheSaltFlatsEndInTheSurveyorsArena(t *testing.T) {
	r := advanceTo(t, 6, 1, RoomBoss)
	boss, ok := r.Boss()
	if !ok || boss.ID != "surveyor" || r.ExitOpen() || len(r.Pillars()) == 0 {
		t.Fatalf("the salt flats boss room has boss %+v (%v), exit open %v and %d pillars; want the surveyor behind a closed exit among pillars", boss, ok, r.ExitOpen(), len(r.Pillars()))
	}
	beatWaves(t, r)
	leaveBoss(t, r)
	if l := r.Location(); r.State() != Playing || l.ZoneID != "canyon_city" {
		t.Fatalf("leaving the salt flats boss room left the run %v at %+v, want it in the canyon city", r.State(), l)
	}
}

// crustRoom is a room whose floor is crust from under the hero to past its middle.
const crustRoom = "#..........#\n#..........#\n#.P......E.#\n#.___#######\n############\n"

func TestCrustCracksUnderTheHeroThenGivesWayAndGrowsBack(t *testing.T) {
	r := testRun(t, crustRoom)
	crust := r.content.Terrain
	if c := r.Crusts(); len(c) != 1 || !c[0].Cracking {
		t.Fatalf("standing on crust left %+v, want it cracking", c)
	}
	sg := r.Signals()
	if len(sg) != 1 || sg[0].Source != SourceCrust || sg[0].Windup != steps(crust.CrustWindup) || !overlaps(r.Hero().Box, sg[0].Zone) {
		t.Fatalf("cracking crust signals %+v, want the unified signal over the hero", sg)
	}
	var hurt []Event
	stepUntil(t, r, Input{}, 5*StepRate, func() bool {
		for _, e := range r.Events() {
			if e.Kind == EventHurt {
				hurt = append(hurt, e)
			}
		}
		return r.Crusts()[0].Gone
	})
	for range StepRate / 2 {
		r.Step(Input{})
	}
	if len(hurt) != 1 || hurt[0].Source != SourceCrust || hurt[0].Damage != crust.CrustDamage {
		t.Fatalf("the crust's fall did %+v, want one hit of %d", hurt, crust.CrustDamage)
	}
	if b := r.Hero().Box; b.Bottom() <= r.Crusts()[0].Box.Y {
		t.Fatalf("the hero stands at %v, want it fallen into the pit", b.Bottom())
	}
	// Out of the pit, the crust grows back once its time is up.
	r.body.Translate(8*60-r.body.Bounds().X, 3*60-r.body.Bounds().Bottom())
	stepUntil(t, r, Input{}, steps(crust.CrustGone)+StepRate, func() bool { return !r.Crusts()[0].Gone })
	if r.grid.TileFlagsAt(3, 3) == 0 {
		t.Fatal("the crust grew back but its tiles stayed open")
	}
}

func TestRunningOffCrackingCrustAvoidsItsFall(t *testing.T) {
	r := testRun(t, crustRoom)
	for range steps(r.content.Terrain.CrustWindup) + 10 {
		r.Step(Input{MoveX: 1})
		if _, ok := eventOf(r.Events(), EventHurt); ok {
			t.Fatal("running off the crust, its fall still hit the hero")
		}
	}
}

// mirrorRoom has a pool of water with a mirror shade in it, the hero on dry ground to its left.
const mirrorRoom = "#..................#\n#.P.......m.......E#\n#######~~~~~~~######\n####################\n"

func TestTheMirrorShadeIsOutOfReachUntilTheHeroWades(t *testing.T) {
	r := testRun(t, mirrorRoom)
	for range 4 * StepRate {
		r.Step(Input{})
		if e := r.Enemies()[0]; !e.Reflected || r.enemies[0].hittable() || len(r.Signals()) != 0 {
			t.Fatalf("with the hero out of the water the shade is %+v with signals %v, want it reflected and still", e, r.Signals())
		}
	}
	r.body.Translate(8*60-r.body.Bounds().X, 0)
	r.Step(Input{})
	if e := r.Enemies()[0]; e.Reflected || !r.enemies[0].hittable() {
		t.Fatalf("with the hero wading the shade is %+v, want it within reach", e)
	}
	var hurt string
	stepUntil(t, r, Input{}, 6*StepRate, func() bool {
		e, ok := eventOf(r.Events(), EventHurt)
		hurt = e.Source
		return ok
	})
	if hurt != "mirror_shade/rise" {
		t.Fatalf("wading, the hero was hit by %q, want the shade", hurt)
	}
}

func TestTheMirrorShadesStrikeMissesAHeroWhoLeftTheWater(t *testing.T) {
	r := testRun(t, mirrorRoom)
	r.body.Translate(8*60-r.body.Bounds().X, 0)
	stepUntil(t, r, Input{}, 6*StepRate, func() bool { return len(r.Signals()) > 0 })
	// Up out of the water and over the zone, the hero is out of the shade's world.
	r.body.Translate(0, -float32(r.content.Terrain.WadeHeight+2*r.content.Enemy("mirror_shade").Height))
	r.body.VY = 0
	for range StepRate / 2 {
		r.Step(Input{})
		if _, ok := eventOf(r.Events(), EventHurt); ok && !r.wading(r.body.Bounds(), r.enemies[0].water) {
			t.Fatal("the shade struck a hero out of its water")
		}
	}
}

// shellRoom stands a salt shell beast in front of the hero.
const shellRoom = "#.............#\n#.P.k........E#\n###############\n"

func shellHits(t *testing.T, edit func(*content.Content)) (*Run, Event) {
	t.Helper()
	r := tableRun(t, shellRoom, edit)
	e, ok := eventOf(swingAt(r), EventHit)
	if !ok {
		t.Fatal("the swing did not land on the beast")
	}
	return r, e
}

func TestTheSaltShellLetsLittleThroughUntilItBreaks(t *testing.T) {
	row := content.Default().Enemy("salt_shell_beast")
	r, hit := shellHits(t, nil)
	dmg := knife().Damage[0]
	if want := int(math.Round(float64(dmg) * row.ShellLeak)); hit.Damage != want {
		t.Fatalf("a knife hit on the shell dealt %d, want its shellLeak share %d", hit.Damage, want)
	}
	if e := r.Enemies()[0]; e.Shell != row.ShellHealth-dmg {
		t.Fatalf("the shell holds %d, want %d after a %d hit", e.Shell, row.ShellHealth-dmg, dmg)
	}
	// A weapon that breaks shields wears it faster.
	r, _ = shellHits(t, func(c *content.Content) { c.Weapon("dagger").ShellBreak = 4 })
	if e := r.Enemies()[0]; e.Shell != row.ShellHealth-4*dmg {
		t.Fatalf("a shell-breaking hit left the shell at %d, want %d", e.Shell, row.ShellHealth-4*dmg)
	}
	// Once broken, hits land in full.
	r, _ = shellHits(t, func(c *content.Content) { c.Enemy("salt_shell_beast").ShellHealth = 1 })
	if e := r.Enemies()[0]; e.Shell != 0 {
		t.Fatalf("the shell holds %d after a hit past its health", e.Shell)
	}
	if hit, _ := eventOf(swingAt(r), EventHit); hit.Damage != dmg {
		t.Fatalf("a hit past the broken shell dealt %d, want %d", hit.Damage, dmg)
	}
}

func TestRustBreaksTheSaltShell(t *testing.T) {
	r := tableRun(t, shellRoom, nil)
	var rust []*content.Relic
	for i := range r.content.Relics {
		if rel := &r.content.Relics[i]; rel.Initial && rel.Tags[0] == "rust" && len(rust) < 4 {
			rust = append(rust, rel)
		}
	}
	r.build = newBuild(r.content, rust)
	r.rust(r.enemies[0], r.content.Statuses.RustCap)
	if e := r.Enemies()[0]; e.Shell != 0 {
		t.Fatalf("rust up to the 4-piece tier's limit left the shell at %d, want it broken", e.Shell)
	}
}
