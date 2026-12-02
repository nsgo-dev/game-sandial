package content

import (
	"fmt"
	"math"
	"slices"
	"time"
)

// DifficultyFile is the table of the echo tiers, which a profile unlocks one clear at a time.
const DifficultyFile = "difficulty.yaml"

// Tier is a row of data/difficulty.yaml: the restriction an echo tier adds on top of every tier before it. A row restricts one thing; a reserved row holds a tier's place for a restriction not built yet and adds nothing.
type Tier struct {
	Tier int `table:"tier"`
	// EnemyHealth and AttackInterval scale every enemy's health and the time between its attacks by 1 plus their value, ShopPrices every shop price and DamageTaken every hit the hero takes.
	EnemyHealth    float64 `table:"enemyHealth"`
	AttackInterval float64 `table:"attackInterval"`
	ShopPrices     float64 `table:"shopPrices"`
	DamageTaken    float64 `table:"damageTaken"`
	// CampHeal replaces the economy table's camp heal.
	CampHeal float64 `table:"campHeal"`
	// EliteRooms is how many combat rooms of each zone that has elites become elite rooms.
	EliteRooms int `table:"eliteRooms"`
	// RelicChoices replaces the economy table's relic choices; the relics that add choices still add theirs.
	RelicChoices int `table:"relicChoices"`
	// CombatElites is the chance that a combat room of a zone that has elites sends one of them in its last wave.
	CombatElites float64 `table:"combatElites"`
	// BossMoves gives each boss its extra move, playing the extra cells of its row in data/bosses.yaml.
	BossMoves   bool `table:"bossMoves"`
	Reserved    bool `table:"reserved"`
	Placeholder bool `table:"placeholder"`
}

// restrictions returns the restrictions the row sets.
func (t *Tier) restrictions() []string {
	var out []string
	for _, f := range []struct {
		field string
		set   bool
	}{
		{"enemyHealth", t.EnemyHealth != 0}, {"attackInterval", t.AttackInterval != 0}, {"shopPrices", t.ShopPrices != 0},
		{"damageTaken", t.DamageTaken != 0}, {"campHeal", t.CampHeal != 0}, {"eliteRooms", t.EliteRooms != 0},
		{"relicChoices", t.RelicChoices != 0}, {"combatElites", t.CombatElites != 0}, {"bossMoves", t.BossMoves},
	} {
		if f.set {
			out = append(out, f.field)
		}
	}
	return out
}

func (t *Tier) validate() error {
	set := t.restrictions()
	switch {
	case t.Reserved && len(set) > 0:
		return cellf(set[0], "leave a reserved tier without restrictions, or drop reserved", "a reserved tier sets %s", set[0])
	case !t.Reserved && len(set) == 0:
		return cellf("tier", "set the one restriction the tier adds, or mark it reserved", "tier %d adds no restriction", t.Tier)
	case len(set) > 1:
		return cellf(set[1], "give each tier one restriction", "tier %d sets both %s and %s", t.Tier, set[0], set[1])
	}
	for _, f := range []struct {
		field string
		v     float64
	}{{"enemyHealth", t.EnemyHealth}, {"attackInterval", t.AttackInterval}, {"shopPrices", t.ShopPrices}, {"damageTaken", t.DamageTaken}} {
		if f.v <= -1 {
			return cellf(f.field, "write the share it adds, such as 0.15, or takes away, above -1", "%s %v leaves nothing", f.field, f.v)
		}
	}
	switch {
	case t.CampHeal < 0 || t.CampHeal > 1:
		return cellf("campHeal", "write a share of health from 0 to 1", "campHeal %v is outside 0 to 1", t.CampHeal)
	case t.EliteRooms < 0:
		return cellf("eliteRooms", "write how many combat rooms become elite rooms", "eliteRooms %d is negative", t.EliteRooms)
	case t.RelicChoices < 0:
		return cellf("relicChoices", "write how many relics a choice offers", "relicChoices %d is negative", t.RelicChoices)
	case t.CombatElites < 0 || t.CombatElites > 1:
		return cellf("combatElites", "write a chance from 0 to 1", "combatElites %v is outside 0 to 1", t.CombatElites)
	}
	return nil
}

// Echo is what the echo tiers up to one, each on top of those before, change in a run beyond the tables AtEcho rewrites.
type Echo struct {
	// Tier is the echo tier, 0 for standard.
	Tier int
	// DamageTaken scales every hit the hero takes.
	DamageTaken float64
	// EliteRooms is how many combat rooms of each zone that has elites become elite rooms, and CombatElites the chance a combat room there sends one of its elites.
	EliteRooms   int
	CombatElites float64
	// BossMoves reports each boss fighting with its extra move.
	BossMoves bool
}

// MaxEcho returns the highest echo tier of the table.
func (c *Content) MaxEcho() int { return len(c.Tiers) }

// AtEcho returns the content as a run of echo tier n plays it: the tables changed by each tier up to n, and Echo set to what the run applies itself. Tier 0 is standard, the content as it is. The tables that change are copies, so c stays as it was.
func (c *Content) AtEcho(n int) (*Content, error) {
	if n < 0 || n > c.MaxEcho() {
		return nil, fmt.Errorf("content: no echo tier %d, which runs from 0 to %d", n, c.MaxEcho())
	}
	out := *c
	out.Echo = Echo{Tier: n, DamageTaken: 1}
	if n == 0 {
		return &out, nil
	}
	health, interval, prices := 1.0, 1.0, 1.0
	for _, t := range c.Tiers[:n] {
		health *= 1 + t.EnemyHealth
		interval *= 1 + t.AttackInterval
		prices *= 1 + t.ShopPrices
		out.Echo.DamageTaken *= 1 + t.DamageTaken
		out.Echo.EliteRooms += t.EliteRooms
		out.Echo.CombatElites = max(out.Echo.CombatElites, t.CombatElites)
		out.Echo.BossMoves = out.Echo.BossMoves || t.BossMoves
		if t.CampHeal != 0 {
			out.Economy.CampHeal = t.CampHeal
		}
		if t.RelicChoices != 0 {
			out.Economy.RelicChoices = t.RelicChoices
			out.Economy.BossWeapons = min(out.Economy.BossWeapons, t.RelicChoices)
		}
	}
	out.Enemies = slices.Clone(c.Enemies)
	for i := range out.Enemies {
		e := &out.Enemies[i]
		e.Health = max(1, int(math.Round(float64(e.Health)*health)))
		e.AttackInterval = time.Duration(math.Round(float64(e.AttackInterval) * interval))
	}
	if out.Echo.BossMoves {
		out.Bosses = slices.Clone(c.Bosses)
		for i := range out.Bosses {
			out.Bosses[i].withExtra()
		}
	}
	price := func(p int) int { return int(math.Round(float64(p) * prices)) }
	ec := &out.Economy
	ec.CommonRelicPrice, ec.RareRelicPrice, ec.WeaponPrice = price(ec.CommonRelicPrice), price(ec.RareRelicPrice), price(ec.WeaponPrice)
	ec.HealPrice, ec.RerollPrice, ec.RerollStep = price(ec.HealPrice), price(ec.RerollPrice), price(ec.RerollStep)
	return &out, nil
}

// checkDifficulty refuses tiers out of order and a ladder whose top tier leaves an enemy's windup as long as its attacks come.
func (c *Content) checkDifficulty(l *loader) error {
	for i, t := range c.Tiers {
		if t.Tier != i+1 {
			return l.locate(DifficultyFile, i, cellf("tier", "number the tiers 1, 2, 3 and on, in order", "tier %d is row %d", t.Tier, i+1))
		}
	}
	top, err := c.AtEcho(c.MaxEcho())
	if err != nil {
		return err
	}
	row := slices.IndexFunc(c.Tiers, func(t Tier) bool { return t.AttackInterval < 0 })
	for _, e := range top.Enemies {
		if e.Windup >= e.AttackInterval && row >= 0 {
			return l.locate(DifficultyFile, row, cellf("attackInterval", "shorten the attack interval less, or the windup in enemies.yaml", "echo %d brings %s's attacks every %v, within its windup %v", top.Echo.Tier, e.ID, e.AttackInterval, e.Windup))
		}
	}
	return nil
}
