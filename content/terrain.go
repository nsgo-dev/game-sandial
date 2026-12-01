package content

import "time"

// Terrain is the one-row table data/terrain.yaml: the numbers of the ground rooms are built of beyond solid ground and ledges.
type Terrain struct {
	// CrustWindup is how long salt crust cracks under the hero before it gives way, CrustDamage what its fall deals to whoever still stands on it, and CrustGone how long it stays open before it grows back.
	CrustWindup time.Duration `table:"crustWindup"`
	CrustDamage int           `table:"crustDamage"`
	CrustGone   time.Duration `table:"crustGone"`
	// WadeHeight is how high above water the hero's feet may be and still stand in its reflection.
	WadeHeight int `table:"wadeHeight"`
	// PillarHealth is how many laser hits a salt pillar takes before it shatters.
	PillarHealth int `table:"pillarHealth"`
	// BasketSpeed is how fast a hanging basket rides its shaft, in game points per second, and BasketPause how long it waits at each end.
	BasketSpeed float32       `table:"basketSpeed"`
	BasketPause time.Duration `table:"basketPause"`
	// ClimbHeight is how high the rust forest's walkers hop to climb the wreckage in their way.
	ClimbHeight int `table:"climbHeight"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (t *Terrain) validate() error {
	for _, f := range []cell{
		{"crustWindup", float32(t.CrustWindup)}, {"crustDamage", float32(t.CrustDamage)},
		{"crustGone", float32(t.CrustGone)}, {"wadeHeight", float32(t.WadeHeight)},
		{"pillarHealth", float32(t.PillarHealth)},
		{"basketSpeed", t.BasketSpeed}, {"basketPause", float32(t.BasketPause)}, {"climbHeight", float32(t.ClimbHeight)},
	} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %v is not positive", f.field, f.v)
		}
	}
	return nil
}
