package content

import "time"

// Statuses is the one-row table data/statuses.yaml: the numbers of the statuses relics and set tiers put on enemies and the hero before any relic changes them.
type Statuses struct {
	// RustDamage is what each rust stack deals every RustTick, and RustCap the most stacks an enemy carries.
	RustDamage int           `table:"rustDamage"`
	RustTick   time.Duration `table:"rustTick"`
	RustCap    int           `table:"rustCap"`
	// ShellCap is the most salt shells the hero holds; each stops one hit.
	ShellCap int `table:"shellCap"`
	// CritDamage multiplies a critical hit's damage.
	CritDamage float64 `table:"critDamage"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (s *Statuses) validate() error {
	for _, f := range []struct {
		field string
		v     int
	}{{"rustDamage", s.RustDamage}, {"rustCap", s.RustCap}, {"shellCap", s.ShellCap}} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %d is not positive", f.field, f.v)
		}
	}
	if s.RustTick <= 0 {
		return cellf("rustTick", "set it to a positive duration such as 1s", "rustTick %v is not positive", s.RustTick)
	}
	if s.CritDamage < 1 {
		return cellf("critDamage", "set it to 1 or more, such as 1.5 for 150% damage", "critDamage %v is below 1", s.CritDamage)
	}
	return nil
}
