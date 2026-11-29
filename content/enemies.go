package content

import "time"

// Enemy is a row of data/enemies.yaml: a kind of enemy that zones send, an elite or a regular one.
type Enemy struct {
	ID    string `table:"id"`
	Name  string `table:"name"`
	Elite bool   `table:"elite"`
	// Machine and Shielded are what relics such as the old gear and the rusted edge look for.
	Machine        bool          `table:"machine"`
	Shielded       bool          `table:"shielded"`
	Health         int           `table:"health"`
	Damage         int           `table:"damage"`
	AttackInterval time.Duration `table:"attackInterval"`
	// Speed is in game points per second; zero for one that never moves.
	Speed int `table:"speed"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (e *Enemy) id() string { return e.ID }

func (e *Enemy) validate() error {
	if err := checkID(e.ID); err != nil {
		return err
	}
	if e.Name == "" {
		return cellf("name", "give the enemy a name", "name is empty")
	}
	if e.Health <= 0 {
		return cellf("health", "set it to a positive number", "health %d is not positive", e.Health)
	}
	if e.Damage <= 0 {
		return cellf("damage", "set it to a positive number", "damage %d is not positive", e.Damage)
	}
	if e.Speed < 0 {
		return cellf("speed", "set it to zero or more", "speed %d is negative", e.Speed)
	}
	if e.AttackInterval <= 0 {
		return cellf("attackInterval", "set it to a positive duration such as 2s", "attackInterval %v is not positive", e.AttackInterval)
	}
	return nil
}
