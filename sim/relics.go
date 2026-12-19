package sim

import (
	"fmt"
	"math"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// leanPieces is how many relics of a tag the player must hold before relic choices lean toward it, as design.md's reward rhythm sets.
const leanPieces = 2

// CountTags returns how many of relics count toward each tag; a cross-tag or merge relic counts toward both of its tags, and a merge relic then counts its two tags as the larger of the two.
func CountTags(relics []*content.Relic) map[string]int {
	counts := map[string]int{}
	var merges []*content.Relic
	for _, r := range relics {
		for _, t := range r.Tags {
			counts[t]++
		}
		if r.Kind == content.MergeTags {
			merges = append(merges, r)
		}
	}
	// Merges that share a tag pass the larger count on until every merged pair agrees.
	for changed := true; changed; {
		changed = false
		for _, r := range merges {
			a, b := r.Tags[0], r.Tags[1]
			if n := max(counts[a], counts[b]); counts[a] != n || counts[b] != n {
				counts[a], counts[b], changed = n, n, true
			}
		}
	}
	return counts
}

// ActiveTiers returns the set tiers that counts switch on, in the order of sets: each tier whose tag holds at least its pieces.
func ActiveTiers(sets []content.SetTier, counts map[string]int) []*content.SetTier {
	var out []*content.SetTier
	for i := range sets {
		if counts[sets[i].Tag] >= sets[i].Pieces {
			out = append(out, &sets[i])
		}
	}
	return out
}

// TagProgress is how far the player has built toward one tag's set tiers.
type TagProgress struct {
	Tag *content.Tag
	// Count is the relics held that count toward the tag, and Next the pieces of the next tier, or of the top tier once every tier is on.
	Count, Next int
}

// build is what the relics a run holds switch on: their effects and those of the set tiers their tags reach, by kind.
type build struct {
	relics  []*content.Relic
	counts  map[string]int
	tiers   []*content.SetTier
	effects map[string][]*content.Effect
}

func newBuild(c *content.Content, relics []*content.Relic) build {
	b := build{relics: relics, counts: CountTags(relics), effects: map[string][]*content.Effect{}}
	b.tiers = ActiveTiers(c.Sets, b.counts)
	for _, r := range relics {
		b.effects[r.Kind] = append(b.effects[r.Kind], &r.Effect)
	}
	for _, t := range b.tiers {
		b.effects[t.Kind] = append(b.effects[t.Kind], &t.Effect)
	}
	return b
}

// sum adds up the amounts of every effect of kind, such as the cooldown cuts of a relic and a set tier.
func (b *build) sum(kind string) float64 {
	s := 0.0
	for _, e := range b.effects[kind] {
		s += e.Amount
	}
	return s
}

// count adds up the counts of every effect of kind.
func (b *build) count(kind string) int {
	n := 0
	for _, e := range b.effects[kind] {
		n += e.Count
	}
	return n
}

// first returns the first effect of kind, or nil when nothing held has it.
func (b *build) first(kind string) *content.Effect {
	if es := b.effects[kind]; len(es) > 0 {
		return es[0]
	}
	return nil
}

func (b *build) all(kind string) []*content.Effect { return b.effects[kind] }

// OptionKind is what an option of a choice gives.
type OptionKind uint8

const (
	// OptionRelic gives a relic.
	OptionRelic OptionKind = iota
	// OptionParts gives a bundle of parts.
	OptionParts
	// OptionHeal restores health.
	OptionHeal
	// OptionWeapon swaps the weapon held for another.
	OptionWeapon
	// OptionMemory grants memories.
	OptionMemory
	// OptionSkip closes the choice without taking an item, such as keeping the current weapon.
	OptionSkip
	// OptionMainPath continues along the main path at a fork.
	OptionMainPath
	// OptionBranch enters the side branch at a fork.
	OptionBranch
	// OptionEvent resolves one choice of a side-branch event.
	OptionEvent
)

// Option is one thing a choice offers.
type Option struct {
	Kind   OptionKind
	Relic  *content.Relic
	Weapon *content.Weapon
	// Amount is the parts, health or memories the option gives.
	Amount int
	// BranchRevealed reports whether a fork's side room kind is known (from RevealBranches), and BranchKind is that kind when revealed.
	BranchRevealed bool
	BranchKind     RoomKind
	// Event option fields: Label is the choice text, Parts/Health/Memories are its numeric outcomes, RelicRarity and WeaponOffer its item outcomes, and Disabled reports a cost the hero cannot pay.
	Label       string
	Parts       int
	Health      int
	Memories    int
	RelicRarity string
	WeaponOffer bool
	Disabled    bool
}

// Choice is a reward, fork or event the player picks one option of, which holds the run until they do.
type Choice struct {
	// Title and Body name the fork or event above its options, and are empty for standard reward choices.
	Title   string
	Body    string
	Options []Option
	// Cursor is the option a press would take; Ready reports that a press takes it now, once the choice has shown for the economy table's choiceDelay.
	Cursor int
	Ready  bool
}

// choice is the reward, fork or event on offer and how long it has shown.
type choice struct {
	title   string
	body    string
	options []Option
	cursor  int
	age     int
	// branch is the side room a fork's OptionBranch leads to, kept hidden from Choice unless revealed.
	branch *Stop
}

// offerRelics draws up to n relics of pool for a choice, without repeats. When the player holds leanPieces or more of some tags and pool has relics of them, at least one of the relics drawn belongs to those tags.
func offerRelics(rng *random.Stream, pool []*content.Relic, n int, counts map[string]int) []*content.Relic {
	pool = slices.Clone(pool)
	random.Shuffle(rng, pool)
	offer := pool[:min(n, len(pool))]
	leans := func(r *content.Relic) bool {
		for _, t := range r.Tags {
			if counts[t] >= leanPieces {
				return true
			}
		}
		return false
	}
	if len(offer) == 0 || slices.ContainsFunc(offer, leans) {
		return offer
	}
	rest := pool[len(offer):]
	var fits []int
	for i, r := range rest {
		if leans(r) {
			fits = append(fits, i)
		}
	}
	if len(fits) == 0 {
		return offer
	}
	k := fits[rng.Intn(len(fits))]
	offer[rng.Intn(len(offer))] = rest[k]
	return offer
}

// relicPool returns the relics a choice may offer: those of the run's pool it does not hold yet, the initial relics and those of the unlocks held. Legendary relics join only when legendary is set, for the rewards that offer them.
func (r *Run) relicPool(legendary bool) []*content.Relic {
	var pool []*content.Relic
	for i := range r.content.Relics {
		rel := &r.content.Relics[i]
		switch {
		case r.locked[rel.ID] && !rel.Initial:
		case rel.Rarity == content.Legendary && !legendary:
		case slices.Contains(r.build.relics, rel):
		default:
			pool = append(pool, rel)
		}
	}
	return pool
}

// reward rolls the reward of a beaten room from its rewards table, such as content.RewardsCombat, and offers it.
func (r *Run) reward(table string) {
	drops, err := r.rewards.Roll(table)
	if err != nil {
		// The content check made sure the table exists.
		return
	}
	for _, d := range drops {
		switch d.Item {
		case content.RewardRelicChoice:
			r.offerRelicChoice(table == content.RewardsChest)
		case content.RewardSupplies:
			r.offerSupplies()
		case content.RewardBossChoice:
			r.offerBossChoice()
		case content.RewardEliteRelicChoice:
			r.offerEliteChoice()
		case content.RewardWeapon:
			r.offerWeaponChoice()
		case content.RewardChallengeChoice:
			r.offerChallengeChoice()
		}
		if r.choice != nil {
			return
		}
	}
}

// offerRelicChoice offers the economy table's relicChoices relics, and more with the effects that add choices; a chest's choice may add those of the relics that widen chests.
func (r *Run) offerRelicChoice(chest bool) {
	n := r.content.Economy.RelicChoices + r.build.count("extra_relic_choice")
	if chest {
		for _, f := range r.build.all("chest_extra_choice") {
			if r.procs.Chance(f.Chance) {
				n += f.Count
			}
		}
	}
	relics := offerRelics(r.relicRNG, r.relicPool(false), n, r.build.counts)
	if len(relics) == 0 {
		return
	}
	opts := make([]Option, len(relics))
	for i, rel := range relics {
		opts[i] = Option{Kind: OptionRelic, Relic: rel}
	}
	r.open(opts, content.RewardRelicChoice)
}

// offerBossChoice offers relicChoices options in a random order: at the economy table's bossWeaponChance, bossWeapons weapons other than the one held, and rare or legendary relics for the rest, or common ones while the pool holds neither. Options the pools run short of are left out.
func (r *Run) offerBossChoice() {
	e := &r.content.Economy
	weapons := r.weaponPool(nil)
	random.Shuffle(r.relicRNG, weapons)
	weapons = weapons[:min(e.BossWeapons, len(weapons))]
	if len(weapons) > 0 && !r.relicRNG.Chance(e.BossWeaponChance) {
		weapons = nil
	}
	relics := offerRelics(r.relicRNG, rarest(r.relicPool(true)), e.RelicChoices-len(weapons), r.build.counts)
	var opts []Option
	for _, w := range weapons {
		opts = append(opts, Option{Kind: OptionWeapon, Weapon: w})
	}
	for _, rel := range relics {
		opts = append(opts, Option{Kind: OptionRelic, Relic: rel})
	}
	if len(opts) == 0 {
		return
	}
	random.Shuffle(r.relicRNG, opts)
	r.open(opts, content.RewardBossChoice)
}

// offerEliteChoice offers relicChoices relics, at least one of them rare while the pool holds a rare relic, and the rest drawn as any relic choice draws them.
func (r *Run) offerEliteChoice() {
	n := r.content.Economy.RelicChoices + r.build.count("extra_relic_choice")
	pool := r.relicPool(false)
	var relics []*content.Relic
	if rares := rarest(pool); len(rares) > 0 && rares[0].Rarity != content.Common {
		rare := rares[r.relicRNG.Intn(len(rares))]
		relics = append(relics, rare)
		pool = slices.DeleteFunc(slices.Clone(pool), func(rel *content.Relic) bool { return rel == rare })
		n--
	}
	relics = append(relics, offerRelics(r.relicRNG, pool, n, r.build.counts)...)
	if len(relics) == 0 {
		return
	}
	opts := make([]Option, len(relics))
	for i, rel := range relics {
		opts[i] = Option{Kind: OptionRelic, Relic: rel}
	}
	random.Shuffle(r.relicRNG, opts)
	r.open(opts, content.RewardEliteRelicChoice)
}

// rarest returns the rare and legendary relics of pool, or all of it while it holds neither.
func rarest(pool []*content.Relic) []*content.Relic {
	rares := slices.DeleteFunc(slices.Clone(pool), func(rel *content.Relic) bool { return rel.Rarity == content.Common })
	if len(rares) == 0 {
		return pool
	}
	return rares
}

// offerSupplies offers a bundle of parts, scaled by the zone's income, or a heal.
func (r *Run) offerSupplies() {
	e := &r.content.Economy
	parts := int(math.Round(float64(e.SupplyParts) * r.Zone().IncomeScale))
	heal := int(math.Round(e.SupplyHeal * float64(r.vitals.maxHealth)))
	r.open([]Option{{Kind: OptionParts, Amount: parts}, {Kind: OptionHeal, Amount: heal}}, content.RewardSupplies)
}

func (r *Run) open(opts []Option, what string) {
	r.choice = &choice{options: opts}
	r.events = append(r.events, Event{Kind: EventChoice, Target: what})
}

// stepChoice moves the cursor when the stick is pushed to a side and takes the option under it when attack or jump is pressed, once the choice is ready.
func (r *Run) stepChoice(in, prev Input, press Input) {
	ch := r.choice
	ch.age++
	const push = 0.5
	switch {
	case in.MoveX >= push && prev.MoveX < push:
		ch.cursor = (ch.cursor + 1) % len(ch.options)
	case in.MoveX <= -push && prev.MoveX > -push:
		ch.cursor = (ch.cursor + len(ch.options) - 1) % len(ch.options)
	}
	if ch.age >= stepsOrZero(r.content.Economy.ChoiceDelay) && (press.Attack || press.Jump) {
		r.pick(ch.cursor)
	}
}

// pick takes option i of the choice on offer and closes it, unless the option is disabled.
func (r *Run) pick(i int) {
	ch := r.choice
	o := ch.options[i]
	if o.Disabled {
		return
	}
	r.choice = nil
	switch o.Kind {
	case OptionRelic:
		r.take(o.Relic)
	case OptionWeapon:
		r.equip(o.Weapon)
	case OptionParts:
		r.parts += o.Amount
		r.events = append(r.events, Event{Kind: EventParts, Parts: o.Amount})
	case OptionHeal:
		n := r.vitals.restore(o.Amount)
		r.events = append(r.events, Event{Kind: EventHeal, Heal: n})
	case OptionMemory:
		r.remember(o.Amount)
	case OptionSkip:
	case OptionMainPath:
		_ = r.enter(r.at + 1)
	case OptionBranch:
		_ = r.enterSide(ch.branch)
	case OptionEvent:
		r.resolveEventOption(o)
	}
}

// take adds rel to the relics held, switches on the set tiers its tags now reach, applies what the new build changes about the hero and opens the side paths it adds.
func (r *Run) take(rel *content.Relic) {
	before := len(r.build.tiers)
	old := r.build.tiers
	r.build = newBuild(r.content, append(slices.Clone(r.build.relics), rel))
	r.events = append(r.events, Event{Kind: EventRelic, Target: rel.ID})
	r.see(CodexRelic, rel.ID)
	if len(r.build.tiers) != before {
		for _, t := range r.build.tiers {
			if !slices.Contains(old, t) {
				r.events = append(r.events, Event{Kind: EventTier, Target: fmt.Sprintf("%s/%d", t.Tag, t.Pieces)})
			}
		}
	}
	r.applyBuild()
	r.openGates()
}

// applyBuild sets the hero's numbers that relics change from the tables' base numbers.
func (r *Run) applyBuild() {
	c, b := r.content, &r.build
	v := &r.vitals
	maxHealth := c.Player.Health + int(math.Round(b.sum("max_health")))
	v.health = max(1, v.health+maxHealth-v.maxHealth)
	v.maxHealth = maxHealth
	v.cooldown = scaled(c.Player.DodgeCooldown.Seconds(), 1-b.sum("dodge_cooldown"))
	v.perfect = scaled(c.Player.PerfectDodgeWindow.Seconds(), 1+b.sum("perfect_dodge_window"))
	r.weapon.cooldown = scaled(r.weapon.row.SkillCooldown.Seconds(), 1-b.sum("skill_cooldown"))
	r.skillAge = min(r.skillAge, r.skillCharges()*r.weapon.cooldown)
	r.airDodges = b.count("air_dodges")
	m := c.Movement
	// A jump rises to the square of its speed, so the speed grows by the root of the height.
	m.JumpSpeed *= float32(math.Sqrt(1 + b.sum("jump_height")))
	m.RunSpeed *= float32(1 + b.sum("move_speed"))
	r.movement, r.runSpeed = m, m.RunSpeed
	// The content check validated the movement, which a faster jump keeps valid. A run being resumed has no controller until it enters its room, which builds one with r.movement.
	if r.ctrl != nil {
		_ = r.ctrl.SetConfig(m)
	}
}

// scaled turns seconds times factor into whole steps, at least one.
func scaled(seconds, factor float64) int {
	return max(1, int(math.Round(seconds*max(factor, 0)*StepRate)))
}

// Relics returns the relics the run holds, in the order taken. The slice is the run's own and must not be changed.
func (r *Run) Relics() []*content.Relic { return r.build.relics }

// Tags returns the progress of each tag the run holds a relic of, in the order of the tags table.
func (r *Run) Tags() []TagProgress {
	var out []TagProgress
	for i := range r.content.Tags {
		t := &r.content.Tags[i]
		n := r.build.counts[t.ID]
		if n == 0 {
			continue
		}
		next := 0
		for _, s := range r.content.Sets {
			switch {
			case s.Tag != t.ID:
			case s.Pieces > n && (next <= n || s.Pieces < next):
				next = s.Pieces
			case next <= n:
				next = max(next, s.Pieces)
			}
		}
		out = append(out, TagProgress{Tag: t, Count: n, Next: next})
	}
	return out
}

// Choice returns the reward, fork or event on offer, or false while none is.
func (r *Run) Choice() (Choice, bool) {
	ch := r.choice
	if ch == nil {
		return Choice{}, false
	}
	return Choice{Title: ch.title, Body: ch.body, Options: ch.options, Cursor: ch.cursor, Ready: ch.age >= stepsOrZero(r.content.Economy.ChoiceDelay)}, true
}

// RevealBranches reports whether the route shows the kind of room each side branch leads to.
func (r *Run) RevealBranches() bool { return r.build.first("reveal_branches") != nil }

// ExtraBranches returns how many side branches each zone adds.
func (r *Run) ExtraBranches() int { return r.build.count("extra_branches") }
