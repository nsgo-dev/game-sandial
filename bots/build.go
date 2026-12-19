package bots

import (
	"slices"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// The builds a playtest file's build param sets: buildFocus follows the tag it holds most relics of, as a player chasing a set does, and buildRandom takes whatever relic comes, as a player ignoring sets does.
const (
	buildFocus  = "focus"
	buildRandom = "random"
)

// healBelow is the share of health under which the bot takes heals before relics and parts.
const healBelow = 0.6

// mainTag returns the tag the HUD shows the most relics of, the first of the tags table on a tie, or "" while the bot holds no relic.
func mainTag(tags []sim.TagProgress) string {
	best, n := "", 0
	for _, t := range tags {
		if t.Count > n {
			best, n = t.Tag.ID, t.Count
		}
	}
	return best
}

// fits reports whether the bot's build wants rel: a focused bot wants relics of its main tag, and any relic while it holds none.
func (b *Ilo) fits(rel *content.Relic, main string) bool {
	return rel != nil && (b.build == buildRandom || main == "" || slices.Contains(rel.Tags, main))
}

// hurt reports whether the hero's health is below healBelow.
func hurt(h sim.Hero) bool { return float64(h.Health) < healBelow*float64(h.MaxHealth) }

// choose settles once on the option of the choice it wants and takes it when the choice is ready: at a fork it enters chests and events when revealed and otherwise branches while healthy; in events it avoids disabled options and heals while hurt; in rewards it takes the heal of supplies while hurt and parts otherwise, and of relics, memories and weapons a random one or, focused, the best fit for its main tag.
func (b *Ilo) choose(obs *Observation, rng *random.Stream) playtest.InputState {
	ch := obs.Choice
	if ch.Title != b.pickOf {
		// A choice can open as the one before closes, as a fork leads into an event, without a step between them.
		b.pick, b.pickOf = -1, ch.Title
	}
	if b.pick < 0 || b.pick >= len(ch.Options) {
		b.pick = 0
		for i, o := range ch.Options {
			if !o.Disabled {
				b.pick = i
				break
			}
		}
		main := mainTag(obs.Tags)
		score := func(o sim.Option) int {
			if o.Disabled {
				return -100
			}
			switch o.Kind {
			case sim.OptionMainPath:
				return 1
			case sim.OptionBranch:
				if o.BranchRevealed {
					if o.BranchKind == sim.RoomChest || o.BranchKind == sim.RoomEvent {
						return 2
					}
					if !hurt(obs.Hero) {
						return 2
					}
					return 0
				}
				if !hurt(obs.Hero) {
					return 2
				}
				return 0
			case sim.OptionEvent:
				switch {
				case hurt(obs.Hero) && o.Health > 0:
					return 5
				case hurt(obs.Hero) && o.Health < 0:
					return 0
				case o.RelicRarity != "":
					return 4
				case o.Memories > 0:
					return 3
				case o.Parts > 0:
					return 2
				case o.WeaponOffer && b.keep:
					return 0
				case o.WeaponOffer:
					return 2
				}
				return 1
			case sim.OptionHeal:
				if hurt(obs.Hero) {
					return 4
				}
				return 0
			case sim.OptionParts:
				if !hurt(obs.Hero) {
					return 4
				}
				return 0
			case sim.OptionMemory:
				return 2
			case sim.OptionSkip:
				return 0
			case sim.OptionWeapon:
				if b.keep {
					return -1
				}
				return 1
			case sim.OptionRelic:
				if !b.fits(o.Relic, main) {
					return 0
				}
				if o.Relic.Rarity != content.Common {
					return 3
				}
				return 1
			}
			return 0
		}
		relics := !slices.ContainsFunc(ch.Options, func(o sim.Option) bool { return o.Kind != sim.OptionRelic && o.Kind != sim.OptionWeapon })
		if relics && b.build == buildRandom {
			b.pick = rng.Intn(len(ch.Options))
		} else {
			for i, o := range ch.Options {
				if score(o) > score(ch.Options[b.pick]) {
					b.pick = i
				}
			}
		}
	}
	return b.pointAt(ch.Cursor, b.pick, ch.Ready)
}

// shop picks what to press, once each step the shop is ready: the heal while hurt, then a relic its build wants, then a reroll while no relic left on the shelves fits and the parts pay for the reroll and a relic after it, then a weapon unless it keeps its own, then any relic, and leaves once nothing it wants is affordable.
func (b *Ilo) shop(obs *Observation) playtest.InputState {
	s := obs.Shop
	main := mainTag(obs.Tags)
	afford := func(sh sim.Shelf) bool { return !sh.Sold && sh.Price <= obs.Parts }
	want := s.Leave()
	pick := func(ok func(sh sim.Shelf) bool) bool {
		for i, sh := range s.Shelves {
			if afford(sh) && ok(sh) {
				want = i
				return true
			}
		}
		return false
	}
	// cheapest is the price of the cheapest unsold relic, whose shelf a reroll stocks again.
	cheapest := 0
	for _, sh := range s.Shelves {
		if sh.Relic != nil && !sh.Sold && (cheapest == 0 || sh.Price < cheapest) {
			cheapest = sh.Price
		}
	}
	switch {
	case hurt(obs.Hero) && pick(func(sh sim.Shelf) bool { return sh.Kind == content.ShelfHeal }):
	case pick(func(sh sim.Shelf) bool { return b.fits(sh.Relic, main) }):
	case cheapest > 0 && obs.Parts >= s.RerollPrice+cheapest:
		want = s.Reroll()
	case !b.keep && pick(func(sh sim.Shelf) bool { return sh.Weapon != nil }):
	case pick(func(sh sim.Shelf) bool { return sh.Relic != nil }):
	}
	return b.pointAt(s.Cursor, want, s.Ready)
}

// pointAt pushes the stick right until the cursor reaches want, letting it go between pushes since each push steps the cursor once, and presses attack on want once ready.
func (b *Ilo) pointAt(cursor, want int, ready bool) playtest.InputState {
	b.jumpHeld, b.jumpLeft = false, 0
	var move float64
	if want != cursor && !b.pushed {
		move = 1
	}
	b.pushed = move != 0
	return playtest.InputState{
		Actions: map[string]bool{sim.ActionAttack: press(&b.attackHeld, ready && want == cursor)},
		Axes:    map[string]float64{sim.AxisMoveX: move},
	}
}

// reading reports whether the bot is still reading the reward, event or shop on screen, which it leaves be for its read time from when the screen opened; it never lingers at a fork.
func (b *Ilo) reading(obs *Observation, dt time.Duration) bool {
	ready := obs.Shop != nil && obs.Shop.Ready
	if ch := obs.Choice; ch != nil {
		if slices.ContainsFunc(ch.Options, func(o sim.Option) bool { return o.Kind == sim.OptionMainPath }) {
			b.readAt = -1
			return false
		}
		ready = ch.Ready
	}
	if !ready || b.readAt < 0 {
		b.readAt = b.step
	}
	if b.read <= 0 || dt <= 0 {
		return false
	}
	if time.Duration(b.step-b.readAt)*dt < b.read {
		b.pushed, b.attackHeld, b.jumpHeld = false, false, false
		return true
	}
	return false
}
