package content

import "time"

// The kinds of shop shelf.
const (
	ShelfRelic        = "relic"
	ShelfWeaponOrRare = "weapon_or_rare"
	ShelfHeal         = "heal"
)

// designShelves is how many shelves of each kind a shop has: two relics, one weapon or rare relic, and one heal.
var designShelves = map[string]int{ShelfRelic: 2, ShelfWeaponOrRare: 1, ShelfHeal: 1}

// Economy is the one-row table data/economy.yaml: parts, which a run spends in shops, and memories, which unlock content between runs. Heals are fractions of the player's health.
type Economy struct {
	// Parts each kind of room gives, before the zone's incomeScale; SupplyParts is the bundle a combat room's supplies offer.
	CombatParts   int `table:"combatParts"`
	SupplyParts   int `table:"supplyParts"`
	EliteParts    int `table:"eliteParts"`
	BossParts     int `table:"bossParts"`
	EventPartsMax int `table:"eventPartsMax"`
	// RelicChoices is how many relics a relic choice offers, and how many options a boss's choice offers, BossWeapons of them weapons at the chance BossWeaponChance, so its choices mix rare relics and weapons without every boss offering a swap.
	RelicChoices     int     `table:"relicChoices"`
	BossWeapons      int     `table:"bossWeapons"`
	BossWeaponChance float64 `table:"bossWeaponChance"`
	// ChoiceDelay is how long a choice shows before a press takes an option, so an attack pressed as the room clears does not pick one unseen.
	ChoiceDelay time.Duration `table:"choiceDelay"`
	SupplyHeal  float64       `table:"supplyHeal"`
	CampHeal    float64       `table:"campHeal"`

	CommonRelicPrice int     `table:"commonRelicPrice"`
	RareRelicPrice   int     `table:"rareRelicPrice"`
	WeaponPrice      int     `table:"weaponPrice"`
	HealPrice        int     `table:"healPrice"`
	ShopHeal         float64 `table:"shopHeal"`
	// RerollPrice is the first reroll of a shop's shelves, and each one after it costs RerollStep more.
	RerollPrice int      `table:"rerollPrice"`
	RerollStep  int      `table:"rerollStep"`
	Shelves     []string `table:"shelves"`
	// WeaponShelfChance is the chance the weapon or rare shelf stocks a weapon rather than a rare relic.
	WeaponShelfChance float64 `table:"weaponShelfChance"`

	EliteMemories      int           `table:"eliteMemories"`
	BossMemories       int           `table:"bossMemories"`
	FinaleMemories     int           `table:"finaleMemories"`
	ChallengeMemories  int           `table:"challengeMemories"`
	ChallengeTimeLimit time.Duration `table:"challengeTimeLimit"`
	EventMemoriesMin   int           `table:"eventMemoriesMin"`
	EventMemoriesMax   int           `table:"eventMemoriesMax"`
}

func (e *Economy) validate() error {
	for _, f := range []struct {
		field string
		v     int
	}{
		{"combatParts", e.CombatParts}, {"supplyParts", e.SupplyParts}, {"eliteParts", e.EliteParts}, {"bossParts", e.BossParts},
		{"relicChoices", e.RelicChoices}, {"commonRelicPrice", e.CommonRelicPrice}, {"rareRelicPrice", e.RareRelicPrice},
		{"weaponPrice", e.WeaponPrice}, {"healPrice", e.HealPrice}, {"rerollPrice", e.RerollPrice},
		{"eliteMemories", e.EliteMemories}, {"bossMemories", e.BossMemories}, {"finaleMemories", e.FinaleMemories},
		{"challengeMemories", e.ChallengeMemories},
	} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %d is not positive", f.field, f.v)
		}
	}
	for _, f := range []struct {
		field string
		v     int
	}{{"eventPartsMax", e.EventPartsMax}, {"rerollStep", e.RerollStep}, {"eventMemoriesMin", e.EventMemoriesMin}} {
		if f.v < 0 {
			return cellf(f.field, "set it to zero or more", "%s %d is negative", f.field, f.v)
		}
	}
	if e.EventMemoriesMax < e.EventMemoriesMin {
		return cellf("eventMemoriesMax", "keep it at or above eventMemoriesMin", "eventMemoriesMax %d is below eventMemoriesMin %d", e.EventMemoriesMax, e.EventMemoriesMin)
	}
	for _, f := range []struct {
		field string
		v     float64
	}{{"supplyHeal", e.SupplyHeal}, {"campHeal", e.CampHeal}, {"shopHeal", e.ShopHeal}} {
		if f.v <= 0 || f.v > 1 {
			return cellf(f.field, "write a fraction of health above 0 and up to 1, such as 0.25", "%s %v is outside (0, 1]", f.field, f.v)
		}
	}
	if e.BossWeapons < 0 || e.BossWeapons > e.RelicChoices {
		return cellf("bossWeapons", "keep it from 0 to relicChoices", "bossWeapons %d is outside 0 to relicChoices %d", e.BossWeapons, e.RelicChoices)
	}
	if e.BossWeaponChance < 0 || e.BossWeaponChance > 1 {
		return cellf("bossWeaponChance", "write a chance from 0 to 1, such as 0.5", "bossWeaponChance %v is outside [0, 1]", e.BossWeaponChance)
	}
	if e.WeaponShelfChance < 0 || e.WeaponShelfChance > 1 {
		return cellf("weaponShelfChance", "write a chance from 0 to 1, such as 0.5", "weaponShelfChance %v is outside [0, 1]", e.WeaponShelfChance)
	}
	if e.ChoiceDelay < 0 {
		return cellf("choiceDelay", "set it to zero or a positive duration", "choiceDelay %v is negative", e.ChoiceDelay)
	}
	if e.ChallengeTimeLimit <= 0 {
		return cellf("challengeTimeLimit", "set it to a positive duration such as 45s", "challengeTimeLimit %v is not positive", e.ChallengeTimeLimit)
	}
	if e.RareRelicPrice <= e.CommonRelicPrice {
		return cellf("rareRelicPrice", "price a rare relic above a common one", "rareRelicPrice %d is not above commonRelicPrice %d", e.RareRelicPrice, e.CommonRelicPrice)
	}
	return e.checkShelves()
}

// checkShelves refuses a shop whose shelves differ from the design's.
func (e *Economy) checkShelves() error {
	got := map[string]int{}
	for _, s := range e.Shelves {
		if _, ok := designShelves[s]; !ok {
			return cellf("shelves", "use relic, weapon_or_rare or heal", "unknown shelf %q", s)
		}
		got[s]++
	}
	for _, kind := range []string{ShelfRelic, ShelfWeaponOrRare, ShelfHeal} {
		if got[kind] != designShelves[kind] {
			return cellf("shelves", "write [relic, relic, weapon_or_rare, heal] as design.md's shop has", "a shop has %d %s shelves, want %d", got[kind], kind, designShelves[kind])
		}
	}
	return nil
}
