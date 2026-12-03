package content

import "time"

// Zone is a row of data/zones.yaml, in the order a run crosses them. Its main path holds its combat, elite and shop rooms in random order, then a camp and the boss.
type Zone struct {
	ID          string `table:"id"`
	Name        string `table:"name"`
	CombatRooms int    `table:"combatRooms"`
	EliteRooms  int    `table:"eliteRooms"`
	ShopRooms   int    `table:"shopRooms"`
	// Branches is how many side branches leave the main path.
	Branches int `table:"branches"`
	// TargetTime is how long the design expects the zone to take, which bots measure.
	TargetTime time.Duration `table:"targetTime"`
	// IncomeScale multiplies the parts the zone's rooms give.
	IncomeScale float64 `table:"incomeScale"`
	// The weights of each kind of room a side branch leads to.
	EventWeight     float64 `table:"eventWeight"`
	ChestWeight     float64 `table:"chestWeight"`
	ChallengeWeight float64 `table:"challengeWeight"`
	// Enemies are the regular enemies the zone sends, and Elites the ones its elite rooms do.
	Enemies []string `table:"enemies"`
	Elites  []string `table:"elites"`
	// Boss is the id of the zone's boss in bosses.yaml, and BossHint is how its camp tells the player to beat it.
	Boss     string `table:"boss"`
	BossHint string `table:"bossHint"`
	// Segments is how many chunks of path and fork a zone built as a level joins between its entrance and its camp, its shops among them; a zone without builds its route of rooms. Of those chunks' spots, Groups hold groups of enemies and Altars hold relic altars.
	Segments int `table:"segments"`
	Groups   int `table:"groups"`
	Altars   int `table:"altars"`
	// TimedDoor is how long after the hero enters the zone a timed door stays open.
	TimedDoor time.Duration `table:"timedDoor"`
	// Sight is how near the hero, side to side, a group of enemies wakes; up and down it sees half as far.
	Sight int `table:"sight"`
}

// Level reports whether the zone is built as a level of chunks rather than a route of rooms.
func (z *Zone) Level() bool { return z.Segments > 0 }

func (z *Zone) id() string { return z.ID }

func (z *Zone) validate() error {
	if err := checkID(z.ID); err != nil {
		return err
	}
	if z.Name == "" {
		return cellf("name", "give the zone a name", "name is empty")
	}
	if z.CombatRooms <= 0 {
		return cellf("combatRooms", "set it to a positive number", "combatRooms %d is not positive", z.CombatRooms)
	}
	for _, f := range []struct {
		field string
		v     int
	}{{"eliteRooms", z.EliteRooms}, {"shopRooms", z.ShopRooms}, {"branches", z.Branches}} {
		if f.v < 0 {
			return cellf(f.field, "set it to zero or more", "%s %d is negative", f.field, f.v)
		}
	}
	if z.TargetTime <= 0 {
		return cellf("targetTime", "set it to a positive duration such as 6m", "targetTime %v is not positive", z.TargetTime)
	}
	if z.IncomeScale <= 0 {
		return cellf("incomeScale", "set it to a positive number", "incomeScale %v is not positive", z.IncomeScale)
	}
	for _, f := range []struct {
		field string
		v     float64
	}{{"eventWeight", z.EventWeight}, {"chestWeight", z.ChestWeight}, {"challengeWeight", z.ChallengeWeight}} {
		if f.v < 0 {
			return cellf(f.field, "set it to zero or more", "%s %v is negative", f.field, f.v)
		}
	}
	if z.Branches > 0 && z.EventWeight+z.ChestWeight+z.ChallengeWeight == 0 {
		return cellf("eventWeight", "give at least one branch room kind a weight", "the zone has branches but every branch weight is zero")
	}
	if len(z.Enemies) == 0 {
		return cellf("enemies", "list the enemies of enemies.yaml the zone sends", "enemies is empty")
	}
	if z.Boss == "" {
		return cellf("boss", "name the zone's boss by its id in bosses.yaml", "boss is empty")
	}
	if z.BossHint == "" {
		return cellf("bossHint", "write the hint the camp shows about the boss", "bossHint is empty")
	}
	if z.Segments < 0 {
		return cellf("segments", "set it to zero, for rooms, or more", "segments %d is negative", z.Segments)
	}
	if z.Segments > 0 {
		for _, f := range []struct {
			field string
			v     int
		}{{"groups", z.Groups}, {"altars", z.Altars}} {
			if f.v < 0 {
				return cellf(f.field, "set it to zero or more", "%s %d is negative", f.field, f.v)
			}
		}
		if z.Sight <= 0 {
			return cellf("sight", "set how near a group sees the hero, in game points", "sight %d is not positive", z.Sight)
		}
		if z.ChallengeWeight > 0 && z.TimedDoor <= 0 {
			return cellf("timedDoor", "set how long a timed door stays open, such as 2m", "timedDoor %v is not positive", z.TimedDoor)
		}
	}
	if (z.EliteRooms > 0) != (len(z.Elites) > 0) {
		return cellf("elites", "list elites exactly when eliteRooms is above zero", "%d elite rooms but %d elites", z.EliteRooms, len(z.Elites))
	}
	return nil
}
