package sim

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// unlockIDs returns the ids of rows.
func unlockIDs(rows []*content.Unlock) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.ID)
	}
	return out
}

func TestTheFirstRunOffersOnlyTheKnifeTheStartingRelicsAndTheFirstEvents(t *testing.T) {
	c := content.Default()
	r, err := StartWith(c, 3, Unlocks{})
	if err != nil {
		t.Fatal(err)
	}
	if w := r.weaponPool(nil); len(w) != 0 || r.Weapon().ID != c.Player.StartWeapon {
		t.Fatalf("a fresh run holds %s and offers %d weapons, want the knife and none", r.Weapon().ID, len(w))
	}
	pool := r.relicPool(true)
	for _, rel := range pool {
		if !rel.Initial {
			t.Fatalf("a fresh run offers %s, which is not initial", rel.ID)
		}
	}
	if len(pool) != 30 {
		t.Fatalf("a fresh run's pool holds %d relics, want the 30 starting ones", len(pool))
	}
	for _, ev := range c.Events {
		if r.locked[ev.ID] {
			t.Fatalf("event %s is locked on the first run", ev.ID)
		}
	}

	if err := r.unlock(Unlocks{IDs: []string{"pole", "sand_relics"}}); err != nil {
		t.Fatal(err)
	}
	if w := r.weaponPool(nil); len(w) != 1 || w[0].ID != "pole" {
		t.Fatalf("holding the pole unlock offers %v, want the pole alone", w)
	}
	if got := len(r.relicPool(true)); got != 33 {
		t.Fatalf("holding the sand relics the pool holds %d, want 33", got)
	}
}

func TestAnEventSwapForAWeaponIsDisabledWhileNoneIsUnlocked(t *testing.T) {
	c := content.Default()
	r, err := Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	r.seenEvents = map[string]bool{"wandering_tinker": true, "buried_sundial_shard": true}
	if err := r.enterSide(&Stop{Kind: RoomEvent, Zone: 0, Layout: c.Layouts[content.LayoutEvent]}); err != nil {
		t.Fatal(err)
	}
	ch, _ := r.Choice()
	i := slices.IndexFunc(ch.Options, func(o Option) bool { return o.WeaponOffer })
	if i < 0 || !ch.Options[i].Disabled || ch.Cursor == i {
		t.Fatalf("the armory offers %+v with the cursor on %d, want its weapon swap disabled and passed over", ch.Options, ch.Cursor)
	}
}

func TestStartOptionsGiveAWeaponPartsAndAChoiceOfCommons(t *testing.T) {
	c := content.Default()
	u := Unlocks{IDs: []string{"start_relic", "start_parts", "start_weapon", "hammer"}, Start: []string{"start_relic", "start_parts", "start_weapon"}, Weapon: "hammer"}
	r, err := StartWith(c, 9, u)
	if err != nil {
		t.Fatal(err)
	}
	if r.Weapon().ID != "hammer" || r.Parts() != c.Unlock("start_parts").Amount {
		t.Fatalf("the run starts with %s and %d parts, want the hammer and %d", r.Weapon().ID, r.Parts(), c.Unlock("start_parts").Amount)
	}
	if _, ok := r.Choice(); ok {
		t.Fatal("the starting place offers the start relics, want them on setting out")
	}
	if err := r.enter(1); err != nil {
		t.Fatal(err)
	}
	ch, ok := r.Choice()
	if !ok || len(ch.Options) != c.Unlock("start_relic").Amount {
		t.Fatalf("the start offers %+v, want %d relics", ch, c.Unlock("start_relic").Amount)
	}
	for _, o := range ch.Options {
		if o.Kind != OptionRelic || o.Relic.Rarity != content.Common || !o.Relic.Initial {
			t.Fatalf("the start offers %+v, want starting commons", o)
		}
	}
	r.pick(0)
	if got := r.Relics(); len(got) != 1 || got[0] != ch.Options[0].Relic {
		t.Fatalf("picking the first start relic holds %v", got)
	}

	for _, bad := range []Unlocks{
		{Start: []string{"start_parts"}},
		{IDs: []string{"start_weapon"}, Start: []string{"start_weapon"}, Weapon: "hammer"},
		{IDs: []string{"hammer"}, Weapon: "hammer"},
		{IDs: []string{"no_such_unlock"}},
		{IDs: []string{"pole"}, Start: []string{"pole"}},
	} {
		if _, err := StartWith(c, 9, bad); err == nil {
			t.Errorf("StartWith took %+v", bad)
		}
	}
}

func TestAProfileBringsBackMemoriesAndMilestonesAndBuysUnlocks(t *testing.T) {
	c := content.Default()
	var p Profile
	r, err := StartWith(c, 2, p.Unlocks(c))
	if err != nil {
		t.Fatal(err)
	}
	zone := func(id string) int {
		for i, s := range r.route {
			if c.Zones[s.Zone].ID == id {
				return i
			}
		}
		t.Fatalf("the route has no %s", id)
		return 0
	}
	r.at, r.handed, r.memories, r.state = zone("canyon_city"), 12, 5, Dead
	r.seenEvents["forgotten_armory"] = true
	granted := p.Record(c, r)
	if got := unlockIDs(granted); !slices.Equal(got, []string{"cross_relics"}) {
		t.Fatalf("first reaching the canyon city granted %v, want the cross-tag relics", got)
	}
	if p.Memories != 12 || p.Earned != 12 || p.Lost != 5 || p.Carried != 0 || p.Runs != 1 || !slices.Contains(p.Milestones, "salt_flats") || !slices.Equal(p.SeenEvents, []string{"forgotten_armory"}) {
		t.Fatalf("the profile after one run is %+v", p)
	}

	gnomon, pole, chain := c.Unlock("gnomon_blade"), c.Unlock("pole"), c.Unlock("chain")
	if err := p.Buy(chain); !errors.Is(err, ErrCannotUnlock) {
		t.Fatalf("buying the chain with 12 memories: %v", err)
	}
	if err := p.Buy(pole); err != nil || p.Memories != 12-pole.Cost {
		t.Fatalf("buying the pole: %v, %d memories left", err, p.Memories)
	}
	if err := p.Buy(pole); err == nil {
		t.Fatal("the pole sold twice")
	}
	if err := p.Buy(c.Unlock("merge_relics")); err == nil {
		t.Fatal("bought the merge relics, which come with the first clear")
	}

	p.Memories = 100
	if p.CanBuy(gnomon) {
		t.Fatal("the gnomon blade is for sale before the center is reached")
	}
	r2, err := StartWith(c, 2, p.Unlocks(c))
	if err != nil {
		t.Fatal(err)
	}
	if w := r2.weaponPool(nil); len(w) != 1 || w[0].ID != "pole" {
		t.Fatalf("the next run offers %v, want the pole", w)
	}
	if !slices.Contains(r2.relicPool(false), c.Relic("rust_wing")) {
		t.Fatal("the next run's pool lacks the cross-tag relics the canyon city granted")
	}
	r2.at, r2.memories, r2.state = len(r2.route)-1, 30, Cleared
	if got := unlockIDs(p.Record(c, r2)); !slices.Equal(got, []string{"merge_relics"}) {
		t.Fatalf("the first clear granted %v, want the merge relics", got)
	}
	if p.Memories != 100 || p.Carried != 30 || p.Lost != 5 {
		t.Fatalf("a clear left %d memories, %d carried and %d lost, want the 30 it carried home for the keeper", p.Memories, p.Carried, p.Lost)
	}
	if n := p.HandIn(); n != 30 || p.Memories != 130 || p.Carried != 0 || p.Earned != 42 {
		t.Fatalf("handing in gave %d, leaving %+v", n, p)
	}
	if err := p.Buy(gnomon); err != nil {
		t.Fatalf("buying the gnomon blade after reaching the center: %v", err)
	}

	start := c.Unlock("start_weapon")
	p.Toggle(c, start)
	if len(p.Start) != 0 {
		t.Fatal("picked a start option not held")
	}
	if err := p.Buy(start); err != nil {
		t.Fatal(err)
	}
	p.Toggle(c, start)
	p.Weapon = "gnomon_blade"
	if u := p.Unlocks(c); u.Weapon != "gnomon_blade" || !slices.Equal(u.Start, []string{"start_weapon"}) {
		t.Fatalf("the next run starts with %+v, want the gnomon blade", u)
	}
	p.Weapon = "hammer"
	if u := p.Unlocks(c); u.Weapon != "" {
		t.Fatalf("a weapon start picked the locked hammer: %+v", u)
	}
	p.Toggle(c, start)
	if len(p.Start) != 0 || p.Weapon != "" {
		t.Fatalf("dropping the weapon start left %v %q", p.Start, p.Weapon)
	}
}

func TestEveryUnlockCanBeHeld(t *testing.T) {
	c := content.Default()
	p := Profile{Memories: 1000, Milestones: []string{"center", "canyon_city", content.AfterClear}}
	p.grant(c)
	total := 0
	for i := range c.Unlocks {
		row := &c.Unlocks[i]
		if row.Auto() {
			continue
		}
		total += row.Cost
		if err := p.Buy(row); err != nil {
			t.Fatal(err)
		}
	}
	if !p.Complete(c) || p.Memories != 1000-total {
		t.Fatalf("buying everything left the profile at %+v", p)
	}
	if got := len(p.Weapons(c)); got != len(c.Weapons) {
		t.Fatalf("a full profile may start with %d weapons, want all %d", got, len(c.Weapons))
	}
}

func TestAVersion1SaveResumesWithTheWeaponsAndEventsItOffered(t *testing.T) {
	c := content.Default()
	r, err := StartWith(c, 4, Unlocks{IDs: []string{"pole", "longbow", "hammer", "chain", "gnomon_blade"}})
	if err != nil {
		t.Fatal(err)
	}
	leave(r)
	s, _ := r.Save()
	data, _ := json.Marshal(s)
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(data, &raw)
	raw["unlocks"] = json.RawMessage(`{}`)
	old, _ := json.Marshal(raw)
	migrated, err := MigrateSave(1, old)
	if err != nil {
		t.Fatal(err)
	}
	var back Save
	if err := json.Unmarshal(migrated, &back); err != nil {
		t.Fatal(err)
	}
	resumed, err := Resume(c, back)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(resumed.weaponPool(nil)); got != 5 {
		t.Fatalf("a migrated save offers %d weapons, want the 5 version 1 offered", got)
	}
	if _, err := MigrateSave(SaveVersion, migrated); err == nil {
		t.Fatal("migrated a save past the current version")
	}
}
