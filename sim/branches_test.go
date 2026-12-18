package sim

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

func TestZoneForkCountsAndSideRoomOddsFollowZonesTable(t *testing.T) {
	c := roomsContent()
	const seeds = 600
	counts := map[string]map[RoomKind]int{}
	for _, z := range c.Zones {
		counts[z.ID] = map[RoomKind]int{}
	}
	for seed := range uint64(seeds) {
		route, err := Route(c, seed)
		if err != nil {
			t.Fatal(err)
		}
		perZone := map[int]int{}
		for _, s := range route {
			if s.Branch != nil && s.BranchRank <= c.Zones[s.Zone].Branches {
				perZone[s.Zone]++
				counts[c.Zones[s.Zone].ID][s.Branch.Kind]++
			}
		}
		for zi, z := range c.Zones {
			if z.Level() {
				// A level's side paths are its own; level_test.go counts them.
				continue
			}
			if perZone[zi] != z.Branches {
				t.Fatalf("seed %d zone %s: %d active forks, want %d", seed, z.ID, perZone[zi], z.Branches)
			}
		}
	}
	for _, z := range c.Zones {
		if z.Level() {
			continue
		}
		got := counts[z.ID]
		total := float64(got[RoomEvent] + got[RoomChest] + got[RoomChallenge])
		wTotal := z.EventWeight + z.ChestWeight + z.ChallengeWeight
		for _, check := range []struct {
			kind RoomKind
			want float64
		}{
			{RoomEvent, z.EventWeight / wTotal},
			{RoomChest, z.ChestWeight / wTotal},
			{RoomChallenge, z.ChallengeWeight / wTotal},
		} {
			rate := float64(got[check.kind]) / total
			if math.Abs(rate-check.want) > 0.04 {
				t.Errorf("zone %s %v share = %.3f, want %.3f", z.ID, check.kind, rate, check.want)
			}
		}
	}
}

func TestForkLetsPlayerPickMainPathOrSideRoom(t *testing.T) {
	c := roomsContent()
	r, err := Start(c, 5)
	if err != nil {
		t.Fatal(err)
	}
	// Walk to the first room with an active fork.
	for r.State() == Playing {
		s := r.Route()[r.Location().Room]
		if s.Branch != nil && s.BranchRank <= r.Zone().Branches {
			break
		}
		if k := r.Location().Kind; k == RoomCombat || k == RoomElite || k == RoomBoss {
			beatWaves(t, r)
		}
		leave(r)
	}
	forkRoom := r.Location().Room
	if k := r.Location().Kind; k == RoomCombat || k == RoomElite {
		beatWaves(t, r)
	}
	if r.choice != nil {
		r.pick(0)
	}
	r.shop = nil
	// Touch exit to trigger the fork choice.
	b, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{})
	ch, ok := r.Choice()
	if !ok || len(ch.Options) != 2 || ch.Options[0].Kind != OptionMainPath || ch.Options[1].Kind != OptionBranch {
		t.Fatalf("fork choice = %+v (ok=%v), want [main, branch]", ch, ok)
	}
	if ch.Options[1].BranchRevealed || ch.Options[1].BranchKind != 0 {
		t.Fatalf("without treasure_compass, branch revealed=%v kind=%v, want hidden", ch.Options[1].BranchRevealed, ch.Options[1].BranchKind)
	}
	// Pick the side branch.
	r.pick(1)
	if k := r.Location().Kind; k != RoomChest && k != RoomEvent && k != RoomChallenge {
		t.Fatalf("entered %v after picking branch, want chest, event or challenge", k)
	}
	if r.Location().Kind == RoomChallenge {
		beatWaves(t, r)
	}
	if r.choice != nil {
		r.pick(0)
	}
	// Leave the side room and verify we return to the next main-path room.
	b, x = r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{})
	if r.Location().Room != forkRoom+1 || r.side != nil {
		t.Fatalf("after leaving side room: room=%d side=%v, want room=%d side=nil", r.Location().Room, r.side, forkRoom+1)
	}
}

func TestTreasureCompassRevealsBranchAndOldMapAddsForks(t *testing.T) {
	c := roomsContent()
	r, err := Start(c, 9)
	if err != nil {
		t.Fatal(err)
	}
	r.take(c.Relic("treasure_compass"))
	r.take(c.Relic("old_map"))
	// The first zone built of rooms.
	zone := 0
	for c.Zones[zone].Level() {
		zone++
	}
	for r.Location().Zone != zone {
		leave(r)
	}

	forksInZone0 := 0
	for r.State() == Playing && r.Location().Zone == zone {
		if k := r.Location().Kind; k == RoomCombat || k == RoomElite || k == RoomBoss {
			beatWaves(t, r)
		}
		if r.choice != nil {
			r.pick(0)
		}
		r.shop = nil
		b, x := r.body.Bounds(), r.exit
		r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
		r.Step(Input{})
		if ch, ok := r.Choice(); ok && len(ch.Options) == 2 && ch.Options[0].Kind == OptionMainPath {
			forksInZone0++
			if !ch.Options[1].BranchRevealed || ch.Options[1].BranchKind == 0 {
				t.Fatalf("with treasure_compass, branch was not revealed: %+v", ch.Options[1])
			}
			r.pick(0)
		}
	}
	want := c.Zones[zone].Branches + 1
	if forksInZone0 != want {
		t.Fatalf("zone %d offered %d forks with old_map, want %d", zone, forksInZone0, want)
	}
}

func TestChestRoomOffersRelicChoiceOrWeaponAtTwentyPercent(t *testing.T) {
	c := content.Default()
	const trials = 400
	relics, weapons := 0, 0
	for seed := range uint64(trials) {
		r, err := StartWith(c, seed+100, weaponsUnlocked(c))
		if err != nil {
			t.Fatal(err)
		}
		if err := r.enterSide(&Stop{Kind: RoomChest, Zone: 0, Layout: c.Layouts[content.LayoutChest]}); err != nil {
			t.Fatal(err)
		}
		ch, ok := r.Choice()
		if !ok {
			t.Fatalf("seed %d: chest room opened no choice", seed)
		}
		if ch.Options[0].Kind == OptionWeapon {
			weapons++
			if len(ch.Options) != 2 || ch.Options[1].Kind != OptionSkip {
				t.Fatalf("weapon chest options = %+v, want [weapon, skip]", ch.Options)
			}
			before := r.Weapon().ID
			r.pick(1) // keep current weapon
			if r.Weapon().ID != before {
				t.Fatalf("OptionSkip changed weapon from %s to %s", before, r.Weapon().ID)
			}
		} else {
			relics++
		}
	}
	rate := float64(weapons) / float64(trials)
	if math.Abs(rate-0.20) > 0.06 {
		t.Errorf("chest weapon rate = %.3f (%d/%d), want ~0.20", rate, weapons, trials)
	}
	if relics == 0 || weapons == 0 {
		t.Errorf("relics=%d weapons=%d, want both", relics, weapons)
	}
}

func TestChallengeRoomRewardsRareOrMergeRelicOrMemoryAndFailsOnConditionBreak(t *testing.T) {
	c := content.Default()
	enc := c.ZoneEncounters("coast")[0]
	stop := &Stop{Kind: RoomChallenge, Zone: 0, Encounter: enc, Layout: c.Layouts[enc.Layout]}

	// 1. Passing a time-limit challenge offers rare/legendary relic or memory.
	r, err := StartWith(c, 1, Unlocks{All: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.enterSide(stop); err != nil {
		t.Fatal(err)
	}
	r.challenge = &challenge{kind: ChallengeTimeLimit, left: steps(c.Economy.ChallengeTimeLimit), limit: steps(c.Economy.ChallengeTimeLimit)}
	beatWaves(t, r)
	ch, ok := r.Choice()
	if !ok || len(ch.Options) != 2 || ch.Options[0].Kind != OptionRelic || ch.Options[1].Kind != OptionMemory {
		t.Fatalf("challenge success choice = %+v (ok=%v), want [relic, memory]", ch, ok)
	}
	if ch.Options[0].Relic.Rarity == content.Common {
		t.Errorf("challenge relic rarity = %s, want rare or legendary", ch.Options[0].Relic.Rarity)
	}
	r.pick(1)
	if r.Memories() != c.Economy.ChallengeMemories {
		t.Errorf("memories = %d, want %d", r.Memories(), c.Economy.ChallengeMemories)
	}

	// 2. Failing a time-limit challenge gives no reward when cleared.
	r2, err := Start(c, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := r2.enterSide(stop); err != nil {
		t.Fatal(err)
	}
	r2.challenge = &challenge{kind: ChallengeTimeLimit, left: 2, limit: 10}
	r2.Step(Input{})
	r2.Step(Input{})
	if cview, ok := r2.Challenge(); !ok || !cview.Failed {
		t.Fatalf("after timer expired: challenge = %+v (ok=%v), want failed", cview, ok)
	}
	beatWaves(t, r2)
	if _, ok := r2.Choice(); ok {
		t.Fatal("failed challenge still offered a reward")
	}

	// 3. No-damage challenge fails on health damage, but salt shell blocking does not fail it.
	r3, err := Start(c, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := r3.enterSide(stop); err != nil {
		t.Fatal(err)
	}
	r3.challenge = &challenge{kind: ChallengeNoDamage}
	r3.shells = 1
	r3.strike(Attack{Damage: 10, Source: "test"})
	r3.Step(Input{})
	if cview, _ := r3.Challenge(); cview.Failed {
		t.Fatal("salt shell stopping a hit failed no-damage challenge")
	}
	for r3.Hero().Recover > 0 {
		r3.Step(Input{})
	}
	r3.strike(Attack{Damage: 10, Source: "test"})
	r3.Step(Input{})
	if cview, _ := r3.Challenge(); !cview.Failed {
		t.Fatal("taking health damage did not fail no-damage challenge")
	}

	// 4. Merge (legendary) relics can appear in challenge rewards when unlocked.
	sawMerge := false
	for seed := range uint64(80) {
		rm, _ := StartWith(c, seed+500, Unlocks{All: true})
		_ = rm.enterSide(stop)
		rm.challenge = &challenge{kind: ChallengeNoDamage}
		beatWaves(t, rm)
		if ch, ok := rm.Choice(); ok && ch.Options[0].Relic != nil && ch.Options[0].Relic.Rarity == content.Legendary {
			sawMerge = true
			break
		}
	}
	if !sawMerge {
		t.Error("80 challenge rewards with AllRelics never offered a legendary merge relic")
	}
}

func TestEventRoomChoicesApplyOutcomesAndDisableUnaffordableCosts(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	// Parts = 0: wandering_tinker's -40 parts option must be disabled.
	r.parts = 0
	for i := range c.Events {
		if c.Events[i].ID == "wandering_tinker" {
			r.seenEvents = map[string]bool{"buried_sundial_shard": true, "forgotten_armory": true}
		}
	}
	if err := r.enterSide(&Stop{Kind: RoomEvent, Zone: 0, Layout: c.Layouts[content.LayoutEvent]}); err != nil {
		t.Fatal(err)
	}
	ch, ok := r.Choice()
	if !ok || ch.Title == "" || ch.Body == "" {
		t.Fatalf("event choice = %+v (ok=%v), want title and body", ch, ok)
	}
	if !ch.Options[0].Disabled {
		t.Fatalf("expected parts cost option to be disabled with 0 parts: %+v", ch.Options[0])
	}
	// Attempting to pick disabled option does not close choice.
	r.pick(0)
	if _, ok := r.Choice(); !ok {
		t.Fatal("picking a disabled event option closed the choice")
	}
	// Pick option 1 (+30 parts, times the zone's income).
	r.pick(1)
	if want := int(math.Round(30 * c.Zones[0].IncomeScale)); r.Parts() != want {
		t.Errorf("parts = %d, want %d", r.Parts(), want)
	}

	// Now test buried_sundial_shard (-15% health, +1 memory).
	r.seenEvents = map[string]bool{"wandering_tinker": true, "forgotten_armory": true}
	if err := r.enterSide(&Stop{Kind: RoomEvent, Zone: 0, Layout: c.Layouts[content.LayoutEvent]}); err != nil {
		t.Fatal(err)
	}
	hpBefore := r.Hero().Health
	r.pick(0)
	if r.Hero().Health >= hpBefore || r.Memories() != 1 {
		t.Errorf("after ruin event: health=%d (was %d), memories=%d; want lower health and 1 memory", r.Hero().Health, hpBefore, r.Memories())
	}
}

func TestSideBranchesReplayExactly(t *testing.T) {
	play := func() string {
		r, err := Start(content.Default(), 42)
		if err != nil {
			t.Fatal(err)
		}
		for i := range 30 * StepRate {
			r.Step(Input{MoveX: 1, Jump: i%50 < 15, Attack: i%12 == 0})
		}
		branches := ""
		for _, s := range r.route {
			if s.Branch != nil {
				branches += fmt.Sprintf("%d:%s ", s.BranchRank, s.Branch.Kind)
			}
		}
		return fmt.Sprint(r.Hero(), r.Location(), r.Parts(), r.Memories(), len(r.Relics()), describe(r.route), branches)
	}
	if a, b := play(), play(); a != b {
		t.Fatalf("two runs of one seed and input differ:\n%s\n%s", a, b)
	}
}

// roomsContent returns the default content with every zone built of rooms.
func roomsContent() *content.Content { return roomsOf(content.Default()) }

// roomsOf returns a copy of c with every zone built of rooms, as a zone is before its level is, so the route's combat, shop and fork rooms still play.
func roomsOf(c *content.Content) *content.Content {
	out := *c
	out.Zones = slices.Clone(c.Zones)
	for i := range out.Zones {
		out.Zones[i].Segments = 0
	}
	return &out
}
