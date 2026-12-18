package sim

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// enterShop plays the route of seed in c up to its shop, which opens as the hero enters, and opens it again without the relics taken on the way.
func enterShop(t *testing.T, c *content.Content, seed uint64) *Run {
	t.Helper()
	r, err := StartWith(roomsOf(c), seed, weaponsUnlocked(c))
	if err != nil {
		t.Fatal(err)
	}
	for r.Location().Kind != RoomShop {
		if r.Location().Kind == RoomCombat {
			beatWaves(t, r)
		}
		leave(r)
		if r.State() != Playing {
			t.Fatalf("seed %d: the route has no shop", seed)
		}
	}
	if _, ok := r.Shop(); !ok {
		t.Fatal("entering the shop opened no shop")
	}
	// The relics the way here took are dropped, so the shop's numbers are the tables' own.
	r.build = newBuild(c, nil)
	r.applyBuild()
	r.openShop()
	return r
}

// press steps r once with nothing held, then once pressing in, so each press is new; it waits out the shop's delay first.
func press(t *testing.T, r *Run, in Input) {
	t.Helper()
	stepUntil(t, r, Input{}, StepRate, func() bool { s, ok := r.Shop(); return !ok || s.Ready })
	r.Step(Input{})
	r.Step(in)
}

// moveTo pushes the stick right until the shop's cursor is at i.
func moveTo(t *testing.T, r *Run, i int) {
	t.Helper()
	for range 10 {
		if s, _ := r.Shop(); s.Cursor == i {
			return
		}
		r.Step(Input{})
		r.Step(Input{MoveX: 1})
	}
	t.Fatalf("the cursor never reached %d", i)
}

func TestClearingACombatRoomGivesPartsTimesTheZonesIncome(t *testing.T) {
	c := *content.Default()
	c.Zones = slices.Clone(c.Zones)
	c.Zones = slices.Clone(c.Zones)
	for i := range c.Zones {
		c.Zones[i].IncomeScale = 1.5
	}
	c.Economy.CombatParts = 12
	r, err := Start(roomsOf(&c), 3)
	if err != nil {
		t.Fatal(err)
	}
	for r.Location().Kind != RoomCombat {
		leave(r)
	}
	// The relics the levels before gave would pay their own share.
	r.build = newBuild(r.content, nil)
	before := r.Parts()
	var got int
	stepUntil(t, r, Input{}, 60*StepRate, func() bool {
		for _, e := range r.enemies {
			e.dead = true
		}
		for _, e := range r.Events() {
			if e.Kind == EventParts {
				got += e.Parts
			}
		}
		return r.ExitOpen()
	})
	if want := 18; got != want || r.Parts() != before+want {
		t.Fatalf("clearing gave %d parts, holding %d; want combatParts 12 × 1.5 = %d", got, r.Parts(), want)
	}
}

func TestAShopStocksTheDesignsShelvesAtTheTablesPrices(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	e := &r.content.Economy
	s, _ := r.Shop()
	var kinds []string
	for _, sh := range s.Shelves {
		kinds = append(kinds, sh.Kind)
		switch {
		case sh.Kind == content.ShelfHeal:
			if sh.Price != e.HealPrice || sh.Heal != int(e.ShopHeal*float64(r.vitals.maxHealth)) {
				t.Errorf("the heal shelf sells %d health for %d, want %v of health for %d", sh.Heal, sh.Price, e.ShopHeal, e.HealPrice)
			}
		case sh.Weapon != nil:
			if sh.Kind != content.ShelfWeaponOrRare || sh.Price != e.WeaponPrice || sh.Weapon == r.Weapon() {
				t.Errorf("the %s shelf sells %s for %d, want a weapon other than the one held on the weapon or rare shelf for %d", sh.Kind, sh.Weapon.ID, sh.Price, e.WeaponPrice)
			}
		case sh.Relic == nil:
			t.Errorf("the %s shelf is empty", sh.Kind)
		case sh.Price != e.CommonRelicPrice:
			// The starting pool holds only commons, so the weapon or rare shelf falls back to one.
			t.Errorf("the %s shelf prices %s at %d, want %d", sh.Kind, sh.Relic.ID, sh.Price, e.CommonRelicPrice)
		}
	}
	if !slices.Equal(kinds, e.Shelves) {
		t.Errorf("shelves %v, want %v", kinds, e.Shelves)
	}
	if s.RerollPrice != e.RerollPrice {
		t.Errorf("reroll costs %d, want %d", s.RerollPrice, e.RerollPrice)
	}
	var ids []string
	for _, sh := range s.Shelves {
		if sh.Relic != nil {
			if slices.Contains(ids, sh.Relic.ID) {
				t.Errorf("two shelves sell %s", sh.Relic.ID)
			}
			ids = append(ids, sh.Relic.ID)
		}
	}
}

func TestTheWeaponOrRareShelfSellsARareRelicAtTheRarePrice(t *testing.T) {
	c := *content.Default()
	c.Economy.WeaponShelfChance = 0
	c.Relics = slices.Clone(c.Relics)
	for i := range c.Relics {
		if c.Relics[i].Rarity == content.Rare {
			c.Relics[i].Initial = true
			break
		}
	}
	r := enterShop(t, &c, 3)
	s, _ := r.Shop()
	for _, sh := range s.Shelves {
		rare := sh.Relic != nil && sh.Relic.Rarity == content.Rare
		if (sh.Kind == content.ShelfWeaponOrRare) != rare {
			t.Errorf("the %s shelf sells %v", sh.Kind, sh.Relic)
		}
		if rare && sh.Price != c.Economy.RareRelicPrice {
			t.Errorf("a rare relic costs %d, want %d", sh.Price, c.Economy.RareRelicPrice)
		}
	}
}

func TestTheWeaponOrRareShelfSellsAWeaponThatBuyingSwapsIn(t *testing.T) {
	c := *content.Default()
	c.Economy.WeaponShelfChance = 1
	seen := map[string]bool{}
	for seed := range uint64(24) {
		r := enterShop(t, &c, seed+1)
		s, _ := r.Shop()
		i := slices.IndexFunc(s.Shelves, func(sh Shelf) bool { return sh.Kind == content.ShelfWeaponOrRare })
		w := s.Shelves[i].Weapon
		if w == nil || w == r.Weapon() || !w.Offered() || s.Shelves[i].Price != c.Economy.WeaponPrice {
			t.Fatalf("seed %d: the weapon or rare shelf sells %v for %d, want another weapon with a skill for %d", seed+1, w, s.Shelves[i].Price, c.Economy.WeaponPrice)
		}
		seen[w.ID] = true
		r.parts = c.Economy.WeaponPrice
		moveTo(t, r, i)
		press(t, r, Input{Attack: true})
		if r.Weapon() != w || r.Parts() != 0 {
			t.Fatalf("seed %d: buying %s left %s held and %d parts", seed+1, w.ID, r.Weapon().ID, r.Parts())
		}
	}
	if !seen["pole"] || !seen["longbow"] {
		t.Fatalf("the shelf sold only %v, want the pole and the longbow both", seen)
	}
}

func TestBuyingTakesThePriceAndTheRelic(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	r.parts = 50
	s, _ := r.Shop()
	want := s.Shelves[0]
	press(t, r, Input{Attack: true})
	if s, _ := r.Shop(); s.Shelves[0].Sold || r.Parts() != 50 {
		t.Fatal("a shelf sold for more parts than were held")
	}
	r.parts = want.Price + 30
	press(t, r, Input{Jump: true})
	s, _ = r.Shop()
	if !s.Shelves[0].Sold || r.Parts() != 30 || !slices.Contains(r.Relics(), want.Relic) {
		t.Fatalf("after buying %s for %d: sold %v, %d parts, relics %v", want.Relic.ID, want.Price, s.Shelves[0].Sold, r.Parts(), r.Relics())
	}
	if e, ok := eventOf(r.Events(), EventBuy); !ok || e.Parts != want.Price || e.Target != want.Relic.ID {
		t.Fatalf("events %v, want the purchase", kinds(r.Events()))
	}
	press(t, r, Input{Attack: true})
	if r.Parts() != 30 {
		t.Fatal("a sold shelf sold again")
	}
}

func TestBuyingTheHealShelfRestoresHealth(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	r.parts, r.vitals.health = 100, 10
	s, _ := r.Shop()
	heal := slices.IndexFunc(s.Shelves, func(sh Shelf) bool { return sh.Kind == content.ShelfHeal })
	moveTo(t, r, heal)
	press(t, r, Input{Attack: true})
	if r.Hero().Health != 10+s.Shelves[heal].Heal || r.Parts() != 100-s.Shelves[heal].Price {
		t.Fatalf("health %d and %d parts after buying the heal, want %d and %d", r.Hero().Health, r.Parts(), 10+s.Shelves[heal].Heal, 100-s.Shelves[heal].Price)
	}
}

func TestEachRerollCostsMoreAndHagglingHalvesIt(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	r.parts = 1000
	s, _ := r.Shop()
	moveTo(t, r, s.Reroll())
	var paid []int
	for range 3 {
		press(t, r, Input{Attack: true})
		e, ok := eventOf(r.Events(), EventReroll)
		if !ok {
			t.Fatalf("events %v, want a reroll", kinds(r.Events()))
		}
		paid = append(paid, e.Parts)
	}
	if !slices.Equal(paid, []int{30, 45, 60}) || r.Parts() != 1000-135 {
		t.Fatalf("rerolls cost %v, leaving %d parts; want 30, 45 and 60", paid, r.Parts())
	}
	give(t, r, "haggling")
	if s, _ := r.Shop(); s.RerollPrice != 38 {
		t.Errorf("with haggling the fourth reroll costs %d, want half of 75, rounded", s.RerollPrice)
	}
}

func TestARerollRestocksOnlyUnsoldShelves(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	r.parts = 1000
	press(t, r, Input{Attack: true})
	before, _ := r.Shop()
	moveTo(t, r, before.Reroll())
	changed := false
	for range 5 {
		press(t, r, Input{Attack: true})
		s, _ := r.Shop()
		if !s.Shelves[0].Sold || s.Shelves[0].Relic != before.Shelves[0].Relic {
			t.Fatal("a reroll restocked a sold shelf")
		}
		changed = changed || s.Shelves[1].Relic != before.Shelves[1].Relic
	}
	if !changed {
		t.Error("five rerolls never restocked an unsold shelf")
	}
}

func TestScavengeFourPiecesDiscountsAndAddsAShelf(t *testing.T) {
	c := content.Default()
	r := enterShop(t, c, 3)
	give(t, r, "scavenger_bag", "haggling", "treasure_compass", "piggy_bank")
	r.shop = nil
	r.openShop()
	s, _ := r.Shop()
	if len(s.Shelves) != len(c.Economy.Shelves)+1 {
		t.Fatalf("%d shelves, want one more than the table's %d", len(s.Shelves), len(c.Economy.Shelves))
	}
	for _, sh := range s.Shelves {
		base := c.Economy.CommonRelicPrice
		if sh.Kind == content.ShelfHeal {
			base = c.Economy.HealPrice
		}
		if want := base * 3 / 4; sh.Price != want {
			t.Errorf("the %s shelf costs %d, want %d", sh.Kind, sh.Price, want)
		}
	}
}

func TestTheShopHoldsTheRunUntilThePlayerLeaves(t *testing.T) {
	r := enterShop(t, content.Default(), 3)
	room, box := r.Location().Room, r.Hero().Box
	b, x := r.body.Bounds(), r.exit
	r.body.Translate(x.X-b.X, x.Bottom()-b.Bottom())
	r.Step(Input{MoveX: 1})
	if r.Location().Room != room {
		t.Fatal("the hero left with the shop open")
	}
	r.body.Translate(box.X-r.body.Bounds().X, 0)
	s, _ := r.Shop()
	moveTo(t, r, s.Leave())
	if r.Hero().Box != box {
		t.Fatal("the hero moved while the shop was open")
	}
	press(t, r, Input{Attack: true})
	if _, ok := r.Shop(); ok {
		t.Fatal("pressing leave kept the shop open")
	}
	stepUntil(t, r, Input{MoveX: 1}, 10*StepRate, func() bool {
		if r.choice != nil {
			// A fork past the shop: the main path.
			r.pick(0)
		}
		return r.Location().Room != room
	})
}

func TestTheEndOfARunTakesThePartsAway(t *testing.T) {
	r, err := Start(content.Default(), 3)
	if err != nil {
		t.Fatal(err)
	}
	r.parts = 200
	r.vitals.health = 0
	r.Step(Input{})
	if r.State() != Dead || r.Parts() != 0 {
		t.Fatalf("a run ended %v with %d parts, want dead with none", r.State(), r.Parts())
	}
	next, _ := Start(content.Default(), 4)
	if next.Parts() != 0 {
		t.Fatalf("a new run starts with %d parts", next.Parts())
	}
}

func TestShopsReplayExactly(t *testing.T) {
	stock := func() []string {
		s, _ := enterShop(t, content.Default(), 11).Shop()
		var ids []string
		for _, sh := range s.Shelves {
			if sh.Relic != nil {
				ids = append(ids, sh.Relic.ID)
			}
		}
		return ids
	}
	if a, b := stock(), stock(); !slices.Equal(a, b) {
		t.Fatalf("the same seed stocked %v, then %v", a, b)
	}
}
