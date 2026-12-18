package sim

import (
	"math"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
)

// Shelf is one shelf of a shop.
type Shelf struct {
	// Kind is the shelf's kind in the economy table, such as content.ShelfRelic.
	Kind string
	// Relic is the relic it sells and Weapon the weapon, both nil on a heal shelf and on a shelf the pools ran out for.
	Relic  *content.Relic
	Weapon *content.Weapon
	// Heal is the health a heal shelf restores.
	Heal int
	// Price is what it costs now, after the discounts of the relics held.
	Price int
	Sold  bool
}

// Shop is the shop open on screen, which holds the run until the player leaves it. Its cursor runs over the shelves, then the reroll and leave buttons.
type Shop struct {
	Shelves []Shelf
	// RerollPrice is what rerolling the shelves costs now.
	RerollPrice int
	// Cursor is the shelf or button a press would take; Ready reports that a press takes it now, once the shop has shown for the economy table's choiceDelay.
	Cursor int
	Ready  bool
}

// Reroll returns the cursor of the reroll button, and Leave that of the leave button.
func (s Shop) Reroll() int { return len(s.Shelves) }

// Leave returns the cursor of the leave button.
func (s Shop) Leave() int { return len(s.Shelves) + 1 }

// shop is the shop of the room the hero is in, while it is open.
type shop struct {
	shelves []shelf
	rerolls int
	cursor  int
	age     int
}

type shelf struct {
	kind   string
	relic  *content.Relic
	weapon *content.Weapon
	sold   bool
}

// stocked reports whether sh has something to sell.
func (sh *shelf) stocked() bool {
	return sh.kind == content.ShelfHeal || sh.relic != nil || sh.weapon != nil
}

// openShop stocks the economy table's shelves, with an extra relic shelf for each that the relics held add, and opens the shop.
func (r *Run) openShop() {
	_, extra := r.ShopDiscount()
	s := &shop{}
	for i, k := range r.content.Economy.Shelves {
		s.shelves = append(s.shelves, shelf{kind: k})
		if k == content.ShelfRelic && !slices.Contains(r.content.Economy.Shelves[i+1:], content.ShelfRelic) {
			for range extra {
				s.shelves = append(s.shelves, shelf{kind: content.ShelfRelic})
			}
		}
	}
	r.shop = s
	r.stock()
	r.events = append(r.events, Event{Kind: EventShop})
}

// stock draws the relics of every unsold relic shelf, leaning toward the tags held as relic choices do, and for the weapon or rare shelf a weapon other than the one held at the economy table's weaponShelfChance, or else a rare relic, a common one while the pool holds no rare.
func (r *Run) stock() {
	s := r.shop
	pool := r.relicPool(false)
	n := 0
	for _, sh := range s.shelves {
		if sh.kind == content.ShelfRelic && !sh.sold {
			n++
		}
	}
	commons := slices.DeleteFunc(slices.Clone(pool), func(rel *content.Relic) bool { return rel.Rarity != content.Common })
	drawn := offerRelics(r.shopRNG, commons, n, r.build.counts)
	for i := range s.shelves {
		sh := &s.shelves[i]
		if sh.sold || sh.kind != content.ShelfRelic {
			continue
		}
		sh.relic = nil
		if len(drawn) > 0 {
			sh.relic, drawn = drawn[0], drawn[1:]
		}
	}
	for i := range s.shelves {
		sh := &s.shelves[i]
		if sh.sold || sh.kind != content.ShelfWeaponOrRare {
			continue
		}
		sh.relic, sh.weapon = nil, nil
		weapons := r.weaponPool(r.weaponOnShelf)
		if len(weapons) > 0 && r.shopRNG.Chance(r.content.Economy.WeaponShelfChance) {
			sh.weapon = weapons[r.shopRNG.Intn(len(weapons))]
			continue
		}
		rares := rarest(slices.DeleteFunc(slices.Clone(pool), func(rel *content.Relic) bool { return r.onShelf(rel) }))
		if len(rares) > 0 {
			sh.relic = rares[r.shopRNG.Intn(len(rares))]
		}
	}
}

// onShelf reports whether an unsold shelf of the open shop sells rel.
func (r *Run) onShelf(rel *content.Relic) bool {
	return slices.ContainsFunc(r.shop.shelves, func(sh shelf) bool { return !sh.sold && sh.relic == rel })
}

// weaponOnShelf reports whether an unsold shelf of the open shop sells w.
func (r *Run) weaponOnShelf(w *content.Weapon) bool {
	return slices.ContainsFunc(r.shop.shelves, func(sh shelf) bool { return !sh.sold && sh.weapon == w })
}

// price returns what sh costs, after the discounts of the relics held, which cut the heal shelf's further.
func (r *Run) price(sh *shelf) int {
	e := &r.content.Economy
	base := e.HealPrice
	switch {
	case sh.kind == content.ShelfHeal:
	case sh.weapon != nil:
		base = e.WeaponPrice
	case sh.relic != nil && sh.relic.Rarity == content.Common:
		base = e.CommonRelicPrice
	case sh.relic != nil:
		base = e.RareRelicPrice
	}
	discount, _ := r.ShopDiscount()
	cut := max(0, 1-discount)
	if sh.kind == content.ShelfHeal {
		cut *= max(0, 1-r.build.sum("shop_shell"))
	}
	return int(math.Round(float64(base) * cut))
}

// shopHeal returns the health the heal shelf restores.
func (r *Run) shopHeal() int {
	return int(math.Round(r.content.Economy.ShopHeal * float64(r.vitals.maxHealth)))
}

// stepShop moves the cursor as stepChoice does and, once the shop is ready, buys the shelf under it, rerolls or leaves on a press of attack or jump.
func (r *Run) stepShop(in, prev, press Input) {
	s := r.shop
	s.age++
	n := len(s.shelves) + 2
	const push = 0.5
	switch {
	case in.MoveX >= push && prev.MoveX < push:
		s.cursor = (s.cursor + 1) % n
	case in.MoveX <= -push && prev.MoveX > -push:
		s.cursor = (s.cursor + n - 1) % n
	}
	if s.age < stepsOrZero(r.content.Economy.ChoiceDelay) || !(press.Attack || press.Jump) {
		return
	}
	switch s.cursor {
	case len(s.shelves):
		r.reroll()
	case len(s.shelves) + 1:
		r.shop = nil
	default:
		r.buy(s.cursor)
	}
}

// buy sells shelf i of the open shop when it is stocked, unsold and the parts held pay for it.
func (r *Run) buy(i int) {
	sh := &r.shop.shelves[i]
	p := r.price(sh)
	if sh.sold || !sh.stocked() || r.parts < p {
		return
	}
	sh.sold = true
	r.parts -= p
	if sh.kind == content.ShelfHeal {
		r.events = append(r.events, Event{Kind: EventBuy, Parts: p, Target: content.ShelfHeal})
		r.events = append(r.events, Event{Kind: EventHeal, Heal: r.vitals.restore(r.shopHeal())})
		return
	}
	if sh.weapon != nil {
		r.events = append(r.events, Event{Kind: EventBuy, Parts: p, Target: sh.weapon.ID})
		r.equip(sh.weapon)
		return
	}
	r.events = append(r.events, Event{Kind: EventBuy, Parts: p, Target: sh.relic.ID})
	r.take(sh.relic)
}

// reroll restocks the unsold relic shelves when the parts held pay for it, which raises the next reroll's price.
func (r *Run) reroll() {
	p := r.RerollPrice()
	if r.parts < p {
		return
	}
	r.parts -= p
	r.shop.rerolls++
	r.stock()
	r.events = append(r.events, Event{Kind: EventReroll, Parts: p})
}

// RerollPrice returns what the next reroll of the open shop's shelves costs, or the first one's outside a shop: the economy table's price, rerollStep more for each reroll made, after the relics that cut it.
func (r *Run) RerollPrice() int {
	e := &r.content.Economy
	n := 0
	if r.shop != nil {
		n = r.shop.rerolls
	}
	return int(math.Round(float64(e.RerollPrice+n*e.RerollStep) * max(0, 1-r.build.sum("reroll_cost"))))
}

// ShopDiscount returns the share shops take off their prices and how many shelves they add.
func (r *Run) ShopDiscount() (discount float64, shelves int) {
	return r.build.sum("shop_discount"), r.build.count("shop_discount")
}

// Shop returns the shop open on screen, or false while none is.
func (r *Run) Shop() (Shop, bool) {
	s := r.shop
	if s == nil {
		return Shop{}, false
	}
	out := Shop{RerollPrice: r.RerollPrice(), Cursor: s.cursor, Ready: s.age >= stepsOrZero(r.content.Economy.ChoiceDelay)}
	for i := range s.shelves {
		sh := &s.shelves[i]
		v := Shelf{Kind: sh.kind, Relic: sh.relic, Weapon: sh.weapon, Price: r.price(sh), Sold: sh.sold}
		if sh.kind == content.ShelfHeal {
			v.Heal = r.shopHeal()
		}
		out.Shelves = append(out.Shelves, v)
	}
	return out, true
}
