package content

import "time"

// The dummies test rooms stand, by id in data/dummies.yaml; a room places each with its glyph.
const (
	DummyTraining = "training_dummy"
	DummySparring = "sparring_dummy"
)

// dummyGlyphs maps each dummy glyph of a room to the dummy it places.
var dummyGlyphs = map[byte]string{GlyphDummy: DummyTraining, GlyphSparring: DummySparring}

// DummyFor returns the id of the dummy glyph g places, or false when g places none.
func DummyFor(g byte) (string, bool) {
	id, ok := dummyGlyphs[g]
	return id, ok
}

// Dummy is a row of data/dummies.yaml: a target that test rooms stand for trying weapons and dodges, which is no enemy of the design.
type Dummy struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Health is how much it takes to break, after which it stands up again after Respawn.
	Health  int           `table:"health"`
	Respawn time.Duration `table:"respawn"`
	// Width and Height are its hurtbox in game points.
	Width  int `table:"width"`
	Height int `table:"height"`
	// Friction is how fast a knockback slides to a stop, in game points per second squared.
	Friction float32 `table:"friction"`
	// A dummy with Damage slams the ground around it every AttackInterval, after a Windup that shows the attack signal, hitting a player inside its ZoneWidth by ZoneHeight danger zone.
	Damage         int           `table:"damage"`
	AttackInterval time.Duration `table:"attackInterval"`
	Windup         time.Duration `table:"windup"`
	ZoneWidth      int           `table:"zoneWidth"`
	ZoneHeight     int           `table:"zoneHeight"`
}

func (d *Dummy) id() string { return d.ID }

func (d *Dummy) validate() error {
	if err := checkID(d.ID); err != nil {
		return err
	}
	if d.Name == "" {
		return cellf("name", "give the dummy a name", "name is empty")
	}
	for _, f := range []struct {
		field string
		v     int
	}{{"health", d.Health}, {"width", d.Width}, {"height", d.Height}} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %d is not positive", f.field, f.v)
		}
	}
	if d.Respawn <= 0 {
		return cellf("respawn", "set it to a positive duration such as 2s", "respawn %v is not positive", d.Respawn)
	}
	if d.Friction <= 0 {
		return cellf("friction", "set it to a positive number", "friction %v is not positive", d.Friction)
	}
	if d.Damage < 0 {
		return cellf("damage", "set it to zero for a dummy that never strikes, or more", "damage %d is negative", d.Damage)
	}
	if d.Damage == 0 {
		return nil
	}
	if d.Windup <= 0 || d.Windup >= d.AttackInterval {
		return cellf("windup", "set a positive windup shorter than attackInterval", "windup %v does not fit in attackInterval %v", d.Windup, d.AttackInterval)
	}
	if d.ZoneWidth <= 0 || d.ZoneHeight <= 0 {
		return cellf("zoneWidth", "set zoneWidth and zoneHeight to positive numbers", "danger zone %dx%d is not positive", d.ZoneWidth, d.ZoneHeight)
	}
	return nil
}
