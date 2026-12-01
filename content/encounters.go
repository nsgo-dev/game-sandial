package content

import "time"

// The layouts in data/rooms/ that the rooms of every zone's main path and side branches other than combat use.
const (
	LayoutShop  = "shop"
	LayoutCamp  = "camp"
	LayoutBoss  = "boss"
	LayoutChest = "chest"
	LayoutEvent = "event"
)

// Encounter is a row of data/encounters.yaml: the waves of enemies one combat room sends, on one of the layouts in data/rooms/. A run's combat rooms each draw one of their zone's encounters.
type Encounter struct {
	ID   string `table:"id"`
	Zone string `table:"zone"`
	// Layout names a room table in data/rooms/ without its extension; its spawn points (x) are where the waves arrive.
	Layout string `table:"layout"`
	// Wave1 to Wave3 list the enemies of each wave by id, a pack enemy such as the sand flea arriving as its whole pack. Design.md's combat room has two or three waves, so Wave3 may be empty.
	Wave1 []string `table:"wave1"`
	Wave2 []string `table:"wave2"`
	Wave3 []string `table:"wave3"`
	// WaveGap is how long after a wave is beaten the next arrives.
	WaveGap     time.Duration `table:"waveGap"`
	Placeholder bool          `table:"placeholder"`
}

func (e *Encounter) id() string { return e.ID }

// Waves returns the waves the encounter sends, in order.
func (e *Encounter) Waves() [][]string {
	waves := [][]string{e.Wave1, e.Wave2}
	if len(e.Wave3) > 0 {
		waves = append(waves, e.Wave3)
	}
	return waves
}

func (e *Encounter) validate() error {
	if err := checkID(e.ID); err != nil {
		return err
	}
	if e.Zone == "" {
		return cellf("zone", "name a zone of zones.yaml", "zone is empty")
	}
	if e.Layout == "" {
		return cellf("layout", "name a room of data/rooms/, such as combat_flat", "layout is empty")
	}
	if len(e.Wave1) == 0 {
		return cellf("wave1", "list the enemies of the first wave", "wave1 is empty")
	}
	if len(e.Wave2) == 0 {
		return cellf("wave2", "list the enemies of the second wave; a combat room sends two or three", "wave2 is empty")
	}
	if e.WaveGap < 0 {
		return cellf("waveGap", "set it to zero or a positive duration such as 1s", "waveGap %v is negative", e.WaveGap)
	}
	return nil
}

// ZoneEncounters returns the encounters of the zone of id, in table order.
func (c *Content) ZoneEncounters(id string) []*Encounter {
	var out []*Encounter
	for i := range c.Encounters {
		if c.Encounters[i].Zone == id {
			out = append(out, &c.Encounters[i])
		}
	}
	return out
}

// Elite reports whether e is an elite room's encounter: one that sends an elite.
func (c *Content) Elite(e *Encounter) bool {
	for _, wave := range e.Waves() {
		for _, id := range wave {
			if row := c.Enemy(id); row != nil && row.Elite {
				return true
			}
		}
	}
	return false
}
