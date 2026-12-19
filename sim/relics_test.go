package sim

import (
	"fmt"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// relics returns the relics of ids in c.
func relics(t *testing.T, c *content.Content, ids ...string) []*content.Relic {
	t.Helper()
	var out []*content.Relic
	for _, id := range ids {
		r := c.Relic(id)
		if r == nil {
			t.Fatalf("no relic %q", id)
		}
		out = append(out, r)
	}
	return out
}

// give hands r the relics of ids, as picking them from choices would.
func give(t *testing.T, r *Run, ids ...string) {
	t.Helper()
	for _, rel := range relics(t, r.content, ids...) {
		r.take(rel)
	}
}

func tierNames(tiers []*content.SetTier) []string {
	var out []string
	for _, s := range tiers {
		out = append(out, fmt.Sprintf("%s/%d", s.Tag, s.Pieces))
	}
	return out
}

func TestACrossTagRelicCountsTowardBothTags(t *testing.T) {
	c := content.Default()
	counts := CountTags(relics(t, c, "quicksand_bell", "rust_nail", "rust_sandstorm"))
	if counts["sand"] != 2 || counts["rust"] != 2 || len(counts) != 2 {
		t.Fatalf("CountTags = %v, want sand 2 and rust 2", counts)
	}
	if got := tierNames(ActiveTiers(c.Sets, counts)); !slices.Equal(got, []string{"sand/2", "rust/2"}) {
		t.Fatalf("ActiveTiers = %v, want the 2-piece tiers of both tags", got)
	}
}

func TestSetTiersSwitchOnAtTwoFourAndSixPieces(t *testing.T) {
	c := content.Default()
	sand := []string{"quicksand_bell", "hourglass_shard", "dust_bag", "sandpaper_gloves", "dried_fruit", "sand_trap"}
	want := map[int][]string{1: nil, 2: {"sand/2"}, 3: {"sand/2"}, 4: {"sand/2", "sand/4"}, 5: {"sand/2", "sand/4"}, 6: {"sand/2", "sand/4", "sand/6"}}
	for n := 1; n <= len(sand); n++ {
		got := tierNames(ActiveTiers(c.Sets, CountTags(relics(t, c, sand[:n]...))))
		if !slices.Equal(got, want[n]) {
			t.Errorf("%d sand relics switch on %v, want %v", n, got, want[n])
		}
	}
}

func TestTakingRelicsReportsTheTiersTheyFillAndTheProgress(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	var tiers []string
	for _, id := range []string{"quicksand_bell", "hourglass_shard", "dust_bag", "salt_charm"} {
		give(t, r, id)
		for _, e := range r.events {
			if e.Kind == EventTier {
				tiers = append(tiers, e.Target)
			}
		}
		r.events = r.events[:0]
	}
	if !slices.Equal(tiers, []string{"sand/2"}) {
		t.Fatalf("tiers reported: %v, want sand/2 once", tiers)
	}
	var got []string
	for _, p := range r.Tags() {
		got = append(got, fmt.Sprintf("%s %d/%d", p.Tag.Name, p.Count, p.Next))
	}
	if want := []string{"沙 3/4", "盐 1/2"}; !slices.Equal(got, want) {
		t.Fatalf("Tags() = %v, want %v", got, want)
	}
	give(t, r, "sandpaper_gloves", "dried_fruit", "sand_trap")
	if p := r.Tags()[0]; p.Count != 6 || p.Next != 6 {
		t.Fatalf("with every sand tier on, progress is %d/%d, want 6/6", p.Count, p.Next)
	}
}

func TestRelicChoicesLeanTowardTagsHeldTwice(t *testing.T) {
	c := content.Default()
	var pool []*content.Relic
	for i := range c.Relics {
		if c.Relics[i].Initial && c.Relics[i].HasTag("sand") {
			continue
		}
		if c.Relics[i].Initial {
			pool = append(pool, &c.Relics[i])
		}
	}
	// One sand relic left in the pool, against 25 of other tags.
	pool = append(pool, c.Relic("dried_fruit"))
	for _, tc := range []struct {
		name   string
		counts map[string]int
		lean   bool
	}{
		{"two sand", map[string]int{"sand": 2}, true},
		{"one sand", map[string]int{"sand": 1}, false},
	} {
		leaned := 0
		const draws = 400
		for seed := range uint64(draws) {
			offer := offerRelics(random.New(seed), pool, 3, tc.counts)
			if len(offer) != 3 || offer[0] == offer[1] || offer[1] == offer[2] || offer[0] == offer[2] {
				t.Fatalf("%s: offer %v, want three different relics", tc.name, offer)
			}
			if slices.Contains(offer, c.Relic("dried_fruit")) {
				leaned++
			}
		}
		if tc.lean && leaned != draws {
			t.Errorf("%s: %d of %d offers held the one sand relic, want all", tc.name, leaned, draws)
		}
		if !tc.lean && leaned > draws/4 {
			t.Errorf("%s: %d of %d offers held the one sand relic, want about one in nine", tc.name, leaned, draws)
		}
	}
}

func TestTheRunOffersOnlyStartingRelicsItDoesNotHold(t *testing.T) {
	r := tableRun(t, emptyFloor, nil)
	give(t, r, "rust_nail", "corrosive_oil")
	for range 200 {
		r.offerRelicChoice(false)
		ch, _ := r.Choice()
		if len(ch.Options) != 3 {
			t.Fatalf("%d options, want the economy table's 3", len(ch.Options))
		}
		rust := false
		for _, o := range ch.Options {
			if !o.Relic.Initial || slices.Contains(r.Relics(), o.Relic) {
				t.Fatalf("offered %s, which is not a starting relic the run lacks", o.Relic.ID)
			}
			rust = rust || o.Relic.HasTag("rust")
		}
		if !rust {
			t.Fatal("holding two rust relics, a choice offered none")
		}
		r.choice = nil
	}
	give(t, r, "scavenger_bag", "haggling", "treasure_compass", "piggy_bank", "old_map", "collector_badge")
	r.offerRelicChoice(false)
	if ch, _ := r.Choice(); len(ch.Options) != 4 {
		t.Fatalf("with the 6-piece scavenge tier, %d options, want 4", len(ch.Options))
	}
}

// clearForChoice plays rooms of the route of seed, beating every enemy, until a relic choice opens.
func clearForChoice(t *testing.T, seed uint64) *Run {
	t.Helper()
	r, err := Start(roomsContent(), seed)
	if err != nil {
		t.Fatal(err)
	}
	for range len(r.Route()) {
		for r.Location().Kind != RoomCombat {
			leave(r)
		}
		beatWaves(t, r)
		if ch, ok := r.Choice(); ok && ch.Options[0].Kind == OptionRelic {
			return r
		}
		leave(r)
	}
	t.Fatalf("seed %d: no combat room offered a relic choice", seed)
	return nil
}

func TestClearingARoomOffersAChoiceThatHoldsTheRunUntilPicked(t *testing.T) {
	r := clearForChoice(t, 3)
	ch, _ := r.Choice()
	if ch.Ready || ch.Cursor != 0 {
		t.Fatalf("a new choice is ready %v at cursor %d, want it waiting at the first option", ch.Ready, ch.Cursor)
	}
	before, steps0 := r.Hero().Box, r.steps
	r.Step(Input{MoveX: 1, Attack: true})
	if _, ok := r.Choice(); !ok {
		t.Fatal("an attack pressed as the choice opened took an option")
	}
	if r.Hero().Box != before {
		t.Fatal("the hero moved while the choice was open")
	}
	if ch, _ := r.Choice(); ch.Cursor != 1 {
		t.Fatalf("pushing right moved the cursor to %d, want 1", ch.Cursor)
	}
	r.Step(Input{MoveX: 1})
	if ch, _ := r.Choice(); ch.Cursor != 1 {
		t.Fatalf("holding right moved the cursor on to %d, want it to stay at 1", ch.Cursor)
	}
	stepUntil(t, r, Input{}, StepRate, func() bool { ch, _ := r.Choice(); return ch.Ready })
	want := ch.Options[1].Relic
	held := slices.Clone(r.Relics())
	r.Step(Input{Jump: true})
	if _, ok := r.Choice(); ok {
		t.Fatal("a press on a ready choice took no option")
	}
	if !slices.Equal(r.Relics(), append(held, want)) {
		t.Fatalf("Relics() = %v, want the option under the cursor, %s", r.Relics(), want.ID)
	}
	if e, ok := eventOf(r.Events(), EventRelic); !ok || e.Target != want.ID {
		t.Fatalf("events %v, want the relic taken", kinds(r.Events()))
	}
	if r.steps-steps0 < stepsOrZero(r.content.Economy.ChoiceDelay) {
		t.Fatal("the choice took an option before its delay")
	}
}

func TestTheExitWaitsForTheChoice(t *testing.T) {
	r := clearForChoice(t, 3)
	room := r.Location().Room
	b, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{})
	if r.Location().Room != room {
		t.Fatal("the hero left through the exit with the choice still open")
	}
}

func TestRelicChoicesReplayExactly(t *testing.T) {
	pick := func() []string {
		var ids []string
		r := clearForChoice(t, 11)
		ch, _ := r.Choice()
		for _, o := range ch.Options {
			ids = append(ids, o.Relic.ID)
		}
		return ids
	}
	if a, b := pick(), pick(); !slices.Equal(a, b) {
		t.Fatalf("the same seed offered %v, then %v", a, b)
	}
}

func TestSimHasTheLogicOfEveryRelicAndSetTier(t *testing.T) {
	c := content.Default()
	kinds := content.EffectKinds()
	for _, k := range effectKinds {
		if !slices.Contains(kinds, k) {
			t.Errorf("sim has logic for %s, which content does not know", k)
		}
	}
	for _, r := range c.Relics {
		if !slices.Contains(effectKinds, r.Kind) {
			t.Errorf("relic %s is %s, which sim has no logic for", r.ID, r.Kind)
		}
	}
	for _, s := range c.Sets {
		if !slices.Contains(effectKinds, s.Kind) {
			t.Errorf("set tier %s/%d is %s, which sim has no logic for", s.Tag, s.Pieces, s.Kind)
		}
	}
}
