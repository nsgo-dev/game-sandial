package sim

import (
	"math"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
)

// ChallengeKind is the condition a challenge room sets on its fight.
type ChallengeKind uint8

const (
	// ChallengeTimeLimit requires beating every wave before the timer runs out.
	ChallengeTimeLimit ChallengeKind = iota + 1
	// ChallengeNoDamage requires beating every wave without taking damage to health.
	ChallengeNoDamage
)

// String returns "time_limit" or "no_damage".
func (k ChallengeKind) String() string {
	switch k {
	case ChallengeTimeLimit:
		return "time_limit"
	case ChallengeNoDamage:
		return "no_damage"
	}
	return ""
}

// Challenge is what presentation and bots may see of a challenge room's condition.
type Challenge struct {
	Kind ChallengeKind
	// Left and Limit are the remaining and total steps of a time-limit challenge.
	Left, Limit int
	Failed      bool
}

type challenge struct {
	kind   ChallengeKind
	left   int
	limit  int
	failed bool
}

// Challenge returns the active challenge condition of the room, or false outside challenge rooms.
func (r *Run) Challenge() (Challenge, bool) {
	if r.challenge == nil {
		return Challenge{}, false
	}
	return Challenge{
		Kind:   r.challenge.kind,
		Left:   r.challenge.left,
		Limit:  r.challenge.limit,
		Failed: r.challenge.failed,
	}, true
}

// startChallenge draws a condition for the challenge room just entered.
func (r *Run) startChallenge() {
	kind := ChallengeTimeLimit
	if r.branchRNG.Intn(2) == 1 {
		kind = ChallengeNoDamage
	}
	limit := 0
	if kind == ChallengeTimeLimit {
		limit = steps(r.content.Economy.ChallengeTimeLimit)
	}
	r.challenge = &challenge{kind: kind, left: limit, limit: limit}
}

// stepChallenge ticks a challenge room's condition while its fight is under way.
func (r *Run) stepChallenge() {
	ch := r.challenge
	if ch == nil || r.exitOpen || ch.failed {
		return
	}
	switch ch.kind {
	case ChallengeTimeLimit:
		if ch.left > 0 {
			ch.left--
		}
		if ch.left <= 0 {
			ch.failed = true
		}
	case ChallengeNoDamage:
		for _, e := range r.events {
			if e.Kind == EventHurt {
				ch.failed = true
				return
			}
		}
	}
}

// openFork opens the fork choice leaving a main-path room: continue on the main path or enter branch.
func (r *Run) openFork(branch *Stop) {
	side := Option{Kind: OptionBranch}
	if r.RevealBranches() {
		side.BranchKind = branch.Kind
		side.BranchRevealed = true
	}
	r.choice = &choice{
		title:   "岔口",
		options: []Option{{Kind: OptionMainPath}, side},
		branch:  branch,
	}
	r.events = append(r.events, Event{Kind: EventChoice, Target: "fork"})
}

// openEvent picks an unlocked event eligible for the current zone and opens its choices.
func (r *Run) openEvent() {
	all := slices.DeleteFunc(r.content.ZoneEvents(r.Zone().ID), func(ev *content.Event) bool { return r.locked[ev.ID] })
	if len(all) == 0 {
		return
	}
	var unseen []*content.Event
	for _, ev := range all {
		if !r.seenEvents[ev.ID] {
			unseen = append(unseen, ev)
		}
	}
	pool := unseen
	if len(pool) == 0 {
		pool = all
	}
	ev := pool[r.branchRNG.Intn(len(pool))]
	r.seenEvents[ev.ID] = true

	opts := make([]Option, len(ev.Choices))
	firstValid := 0
	foundValid := false
	for i, c := range ev.Choices {
		parts := c.Parts
		if parts > 0 {
			parts = int(math.Round(float64(parts) * r.Zone().IncomeScale))
		}
		health := int(math.Round(c.Health * float64(r.vitals.maxHealth)))
		// A weapon swap with no other weapon unlocked would give nothing.
		disabled := (parts < 0 && r.parts < -parts) || (health < 0 && r.vitals.health <= -health) || (c.Weapon && len(r.weaponPool(nil)) == 0)
		opts[i] = Option{
			Kind:        OptionEvent,
			Label:       c.Text,
			Parts:       parts,
			Health:      health,
			RelicRarity: c.Relic,
			WeaponOffer: c.Weapon,
			Memories:    c.Memories,
			Disabled:    disabled,
		}
		if !disabled && !foundValid {
			firstValid = i
			foundValid = true
		}
	}
	r.choice = &choice{
		title:   ev.Name,
		body:    ev.Text,
		options: opts,
		cursor:  firstValid,
	}
	r.events = append(r.events, Event{Kind: EventChoice, Target: "event"})
}

// resolveEventOption applies the outcomes of a chosen event option.
func (r *Run) resolveEventOption(o Option) {
	switch {
	case o.Parts > 0:
		r.parts += o.Parts
		r.events = append(r.events, Event{Kind: EventParts, Parts: o.Parts})
	case o.Parts < 0:
		r.parts = max(0, r.parts+o.Parts)
	}
	switch {
	case o.Health > 0:
		r.healFlat(o.Health)
	case o.Health < 0:
		dmg := min(-o.Health, max(0, r.vitals.health-1))
		if dmg > 0 {
			r.vitals.health -= dmg
			r.events = append(r.events, Event{Kind: EventHurt, Damage: dmg, Source: "event"})
		}
	}
	if o.Memories > 0 {
		r.remember(o.Memories)
	}
	if o.RelicRarity != "" {
		pool := r.relicPool(false)
		if o.RelicRarity == content.Common || o.RelicRarity == content.Rare {
			filtered := slices.DeleteFunc(slices.Clone(pool), func(rel *content.Relic) bool { return rel.Rarity != o.RelicRarity })
			if len(filtered) > 0 {
				pool = filtered
			}
		}
		if drawn := offerRelics(r.relicRNG, pool, 1, r.build.counts); len(drawn) > 0 {
			r.take(drawn[0])
		}
	}
	if o.WeaponOffer {
		if weapons := r.weaponPool(nil); len(weapons) > 0 {
			r.equip(weapons[r.relicRNG.Intn(len(weapons))])
		}
	}
}

// offerWeaponChoice offers one weapon from the pool to swap for the one held, or keep the current weapon; falls back to a chest relic choice when no other weapon is available.
func (r *Run) offerWeaponChoice() {
	weapons := r.weaponPool(nil)
	if len(weapons) == 0 {
		r.offerRelicChoice(true)
		return
	}
	w := weapons[r.relicRNG.Intn(len(weapons))]
	r.open([]Option{{Kind: OptionWeapon, Weapon: w}, {Kind: OptionSkip}}, content.RewardWeapon)
}

// offerChallengeChoice offers a rare or legendary (merge) relic, or the economy table's challenge memories.
func (r *Run) offerChallengeChoice() {
	var opts []Option
	if relics := offerRelics(r.relicRNG, rarest(r.relicPool(true)), 1, r.build.counts); len(relics) > 0 {
		opts = append(opts, Option{Kind: OptionRelic, Relic: relics[0]})
	}
	opts = append(opts, Option{Kind: OptionMemory, Amount: r.content.Economy.ChallengeMemories})
	r.open(opts, content.RewardChallengeChoice)
}
