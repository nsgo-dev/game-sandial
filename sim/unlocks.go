package sim

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
)

// Unlocks is what progress outside runs adds to a run: the unlocks of unlocks.yaml held, whose weapons, relics and events join the pools, and the start options picked for the run.
type Unlocks struct {
	// All holds every unlock, as a playtest of everything unlocked does.
	All bool `json:"all,omitempty"`
	// IDs names the unlocks held.
	IDs []string `json:"ids,omitempty"`
	// Start names the start options picked, of those held; Weapon is the weapon a weapon start sets out with.
	Start  []string `json:"start,omitempty"`
	Weapon string   `json:"weapon,omitempty"`
	// Echo is the echo tier the run plays at, 0 for standard.
	Echo int `json:"echo,omitempty"`
	// Tutorial opens the run, the player's first, with the tutorial rooms in place of the starting place.
	Tutorial bool `json:"tutorial,omitempty"`
}

// Holds reports whether u holds the unlock of id.
func (u Unlocks) Holds(id string) bool { return u.All || slices.Contains(u.IDs, id) }

// locked returns the weapons, relics and events of the unlocks u does not hold.
func locked(c *content.Content, u Unlocks) map[string]bool {
	out := map[string]bool{}
	for i := range c.Unlocks {
		row := &c.Unlocks[i]
		if row.Held() || u.Holds(row.ID) {
			continue
		}
		if row.Weapon != "" {
			out[row.Weapon] = true
		}
		for _, id := range row.Relics {
			out[id] = true
		}
		for _, id := range row.Events {
			out[id] = true
		}
	}
	return out
}

// unlock sets the run's unlocks to u, refusing unlocks the content lacks and start options u does not hold.
func (r *Run) unlock(u Unlocks) error {
	c := r.content
	for _, id := range u.IDs {
		if c.Unlock(id) == nil {
			return fmt.Errorf("sim: no unlock %q", id)
		}
	}
	r.unlocks, r.locked = u, locked(c, u)
	weapon := false
	for _, id := range u.Start {
		row := c.Unlock(id)
		switch {
		case row == nil || row.Kind != content.UnlockStart:
			return fmt.Errorf("sim: no start option %q", id)
		case !u.Holds(id):
			return fmt.Errorf("sim: start option %q is not unlocked", id)
		}
		weapon = weapon || row.Start == content.StartWeapon
	}
	if u.Weapon != "" {
		w := c.Weapon(u.Weapon)
		switch {
		case !weapon:
			return fmt.Errorf("sim: weapon %q is picked without the weapon start option", u.Weapon)
		case w == nil || !w.Offered() || r.locked[w.ID]:
			return fmt.Errorf("sim: weapon %q is not unlocked", u.Weapon)
		}
	}
	return nil
}

// startOption returns the start option of kind, such as content.StartParts, picked for the run, or nil.
func (r *Run) startOption(kind string) *content.Unlock {
	for _, id := range r.unlocks.Start {
		if row := r.content.Unlock(id); row != nil && row.Start == kind {
			return row
		}
	}
	return nil
}

// startWith gives a new run the weapon and parts its start options pick, before it enters its first room; the relic choice opens on entering it.
func (r *Run) startWith() {
	if r.startOption(content.StartWeapon) != nil && r.unlocks.Weapon != "" {
		r.weapon = newWeapon(r.content.Weapon(r.unlocks.Weapon))
	}
	if o := r.startOption(content.StartParts); o != nil {
		r.parts += o.Amount
	}
}

// offerStartRelics offers the common relics the relic start option chooses from, when it is picked.
func (r *Run) offerStartRelics() {
	o := r.startOption(content.StartRelic)
	if o == nil {
		return
	}
	pool := slices.DeleteFunc(r.relicPool(false), func(rel *content.Relic) bool { return rel.Rarity != content.Common })
	relics := offerRelics(r.relicRNG, pool, o.Amount, r.build.counts)
	if len(relics) == 0 {
		return
	}
	opts := make([]Option, len(relics))
	for i, rel := range relics {
		opts[i] = Option{Kind: OptionRelic, Relic: rel}
	}
	r.open(opts, content.UnlockStart)
	r.choice.title = "开局遗物"
}

// Unlocks returns what progress outside runs added to the run.
func (r *Run) Unlocks() Unlocks { return r.unlocks }

// Reached returns the ids of the zones the run has entered, in route order.
func (r *Run) Reached() []string {
	var out []string
	for i := 0; i <= r.at && i < len(r.route); i++ {
		if id := r.content.Zones[r.route[i].Zone].ID; !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

// SeenEvents returns the ids of the events the run has met, sorted.
func (r *Run) SeenEvents() []string {
	out := make([]string, 0, len(r.seenEvents))
	for id := range r.seenEvents {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}
