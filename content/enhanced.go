package content

import (
	"math"
	"time"
)

// EnhancedSuffix ends the id of an enhanced enemy: the enemy of enemies.yaml it enhances, followed by this.
const EnhancedSuffix = "_enhanced"

// EnhancedNameSuffix ends the name of an enhanced enemy: the name of the enemy it enhances, followed by this.
const EnhancedNameSuffix = "·强化"

// Enhancement is a row of data/enhanced.yaml: how the continent center strengthens a regular enemy of the earlier zones. Each row adds an enemy whose id is the enhanced one's followed by EnhancedSuffix, which zones and encounters send like any other.
type Enhancement struct {
	// ID is the enemy of enemies.yaml it enhances.
	ID string `table:"id"`
	// Health, Damage and Speed multiply the enemy's, and Interval its attackInterval; Pack adds to its pack. The windup stays, so the attack reads as the hero learned it.
	Health   float64 `table:"health"`
	Damage   float64 `table:"damage"`
	Speed    float64 `table:"speed"`
	Interval float64 `table:"interval"`
	Pack     int     `table:"pack"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (e *Enhancement) id() string { return e.ID }

func (e *Enhancement) validate() error {
	if err := checkID(e.ID); err != nil {
		return err
	}
	for _, f := range []struct {
		field string
		v     float64
	}{{"health", e.Health}, {"damage", e.Damage}, {"speed", e.Speed}} {
		if f.v < 1 {
			return cellf(f.field, "set it to 1 or more; an enhanced enemy is no weaker", "%s %v is below 1", f.field, f.v)
		}
	}
	if e.Interval <= 0 || e.Interval > 1 {
		return cellf("interval", "set it above 0 and at most 1; an enhanced enemy attacks no less often", "interval %v is outside (0, 1]", e.Interval)
	}
	if e.Pack < 0 {
		return cellf("pack", "set it to zero or more", "pack %d is negative", e.Pack)
	}
	return nil
}

// enhance returns the enhanced enemy e makes of base.
func (e *Enhancement) enhance(base *Enemy) Enemy {
	out := *base
	out.ID = base.ID + EnhancedSuffix
	out.Name = base.Name + EnhancedNameSuffix
	out.Enhanced = true
	out.Health = int(math.Round(float64(base.Health) * e.Health))
	out.Damage = int(math.Round(float64(base.Damage) * e.Damage))
	out.ContactDamage = int(math.Round(float64(base.ContactDamage) * e.Damage))
	out.Speed = int(math.Round(float64(base.Speed) * e.Speed))
	out.AttackInterval = time.Duration(math.Round(float64(base.AttackInterval) * e.Interval))
	out.Pack = base.Pack + e.Pack
	out.Placeholder = base.Placeholder || e.Placeholder
	return out
}

// addEnhanced adds the enemies enhanced.yaml makes to c.Enemies, refusing a row that enhances a missing or elite enemy, or that leaves the enemy invalid.
func (c *Content) addEnhanced(l *loader, rows []Enhancement) error {
	if _, err := index(l, EnhancedFile, rows, (*Enhancement).id); err != nil {
		return err
	}
	c.baseEnemies = len(c.Enemies)
	for i := range rows {
		base := c.Enemy(rows[i].ID)
		switch {
		case base == nil:
			return l.locate(EnhancedFile, i, cellf("id", "name an enemy of enemies.yaml", "no enemy %q", rows[i].ID))
		case base.Elite:
			return l.locate(EnhancedFile, i, cellf("id", "enhance regular enemies; the center has elites of its own", "%s is an elite", base.ID))
		}
		e := rows[i].enhance(base)
		if err := e.validate(); err != nil {
			return l.locate(EnhancedFile, i, err)
		}
		c.Enemies = append(c.Enemies, e)
	}
	return nil
}

// locateEnemy places a problem with row i of c.Enemies in its table: enemies.yaml, or enhanced.yaml for an enhanced enemy.
func (c *Content) locateEnemy(l *loader, i int, err error) error {
	if i >= c.baseEnemies {
		return l.locate(EnhancedFile, i-c.baseEnemies, err)
	}
	return l.locate(EnemiesFile, i, err)
}
