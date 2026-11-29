package content

import "time"

// Weapon is a row of data/weapons.yaml: one of the weapons a run holds one of at a time, with its own skill.
type Weapon struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Damage is one basic hit; Reach is how far in front of the player it lands, in game points.
	Damage         int           `table:"damage"`
	AttackInterval time.Duration `table:"attackInterval"`
	Reach          int           `table:"reach"`
	SkillDamage    int           `table:"skillDamage"`
	SkillCooldown  time.Duration `table:"skillCooldown"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (w *Weapon) id() string { return w.ID }

func (w *Weapon) validate() error {
	if err := checkID(w.ID); err != nil {
		return err
	}
	if w.Name == "" {
		return cellf("name", "give the weapon a name", "name is empty")
	}
	for _, f := range []struct {
		field string
		v     int
	}{{"damage", w.Damage}, {"reach", w.Reach}} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %d is not positive", f.field, f.v)
		}
	}
	if w.SkillDamage < 0 {
		return cellf("skillDamage", "set it to zero or more", "skillDamage %d is negative", w.SkillDamage)
	}
	if w.AttackInterval <= 0 {
		return cellf("attackInterval", "set it to a positive duration such as 250ms", "attackInterval %v is not positive", w.AttackInterval)
	}
	if w.SkillCooldown <= 0 {
		return cellf("skillCooldown", "set it to a positive duration such as 6s", "skillCooldown %v is not positive", w.SkillCooldown)
	}
	return nil
}
