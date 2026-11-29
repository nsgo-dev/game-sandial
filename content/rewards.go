package content

// The tables of data/rewards.yaml that a run rolls, one for each kind of room that gives a reward.
const (
	RewardsCombat    = "combat"
	RewardsElite     = "elite"
	RewardsBoss      = "boss"
	RewardsChest     = "chest"
	RewardsChallenge = "challenge"
)

// The items of data/rewards.yaml: each is a reward the run then offers, with its numbers from economy.yaml.
const (
	// RewardRelicChoice offers relicChoices relics to pick one of.
	RewardRelicChoice = "relic_choice"
	// RewardSupplies offers a bundle of supplyParts parts or a supplyHeal heal.
	RewardSupplies = "supplies"
	// RewardEliteRelicChoice is a relic choice with at least one rare relic.
	RewardEliteRelicChoice = "elite_relic_choice"
	// RewardBossChoice offers relicChoices picks among rare relics and weapons.
	RewardBossChoice = "boss_choice"
	// RewardWeapon offers one weapon to swap for the one held.
	RewardWeapon = "weapon"
	// RewardChallengeChoice offers a rare relic or challengeMemories memories.
	RewardChallengeChoice = "challenge_choice"
)

var rewardTables = []string{RewardsCombat, RewardsElite, RewardsBoss, RewardsChest, RewardsChallenge}

var rewardItems = map[string]bool{
	RewardRelicChoice: true, RewardSupplies: true, RewardEliteRelicChoice: true,
	RewardBossChoice: true, RewardWeapon: true, RewardChallengeChoice: true,
}
