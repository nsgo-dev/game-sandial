package content

import "time"

// FeedbackFile is the one-row table of hit feedback.
const FeedbackFile = "feedback.yaml"

// Feedback is the one-row table data/feedback.yaml: how hits look and shake, in game points and durations. Presentation reads it; the run never does.
type Feedback struct {
	// Shake is how long a shake of the screen lasts; HurtShake and BreakShake are how far a hit on the hero and something shattered shake it at full strength.
	Shake      time.Duration `table:"shake"`
	HurtShake  float32       `table:"hurtShake"`
	BreakShake float32       `table:"breakShake"`
	// HitShake is how far a hit with HeavyHitStop of hit stop shakes the screen, a hit's shake following its hit stop, so its weight; a crit adds CritShake.
	HitShake  float32 `table:"hitShake"`
	CritShake float32 `table:"critShake"`
	// HeavyHitStop is the least hit stop of a heavy hit, which presentation holds for HeavyHold more.
	HeavyHitStop time.Duration `table:"heavyHitStop"`
	HeavyHold    time.Duration `table:"heavyHold"`
	// NumberLife is how long a damage number shows as it rises NumberRise.
	NumberLife time.Duration `table:"numberLife"`
	NumberRise float32       `table:"numberRise"`
	// CritLife is how long a crit's flash shows.
	CritLife time.Duration `table:"critLife"`
	// BurstSparks is how many sparks a beaten enemy bursts into, flying out at up to BurstSpeed for BurstLife; Sparks caps the sparks on screen at once, so a crowded fight keeps its frame rate.
	BurstSparks int           `table:"burstSparks"`
	BurstSpeed  float32       `table:"burstSpeed"`
	BurstLife   time.Duration `table:"burstLife"`
	Sparks      int           `table:"sparks"`
	// HurtFlash is how long the screen's edge flashes when a hit lands on the hero.
	HurtFlash time.Duration `table:"hurtFlash"`
	// SparkFrame is how long each frame of a hit's spark shows, and DustFrame each frame of the dust kicked up by a landing or a dash.
	SparkFrame time.Duration `table:"sparkFrame"`
	DustFrame  time.Duration `table:"dustFrame"`
	// Placeholder marks numbers design.md leaves open, kept until play tunes them.
	Placeholder bool `table:"placeholder"`
}

func (f *Feedback) validate() error {
	for _, c := range []struct {
		field string
		v     time.Duration
	}{{"shake", f.Shake}, {"numberLife", f.NumberLife}, {"critLife", f.CritLife}, {"burstLife", f.BurstLife}, {"hurtFlash", f.HurtFlash}, {"heavyHitStop", f.HeavyHitStop}, {"sparkFrame", f.SparkFrame}, {"dustFrame", f.DustFrame}} {
		if c.v <= 0 {
			return cellf(c.field, "set it to a positive duration, such as 300ms", "%s %v is not positive", c.field, c.v)
		}
	}
	if f.HeavyHold < 0 {
		return cellf("heavyHold", "set it to zero or more", "heavyHold %v is negative", f.HeavyHold)
	}
	for _, c := range []cell{{"hurtShake", f.HurtShake}, {"breakShake", f.BreakShake}, {"hitShake", f.HitShake}, {"critShake", f.CritShake}, {"numberRise", f.NumberRise}, {"burstSpeed", f.BurstSpeed}} {
		if c.v < 0 {
			return cellf(c.field, "set it to zero or more", "%s %v is negative", c.field, c.v)
		}
	}
	if f.BurstSparks < 0 || f.Sparks < f.BurstSparks {
		return cellf("sparks", "keep burstSparks zero or more and sparks at least burstSparks", "sparks %d cannot hold a burst of %d", f.Sparks, f.BurstSparks)
	}
	return nil
}
