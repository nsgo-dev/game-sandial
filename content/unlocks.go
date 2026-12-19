package content

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
)

// UnlocksFile is the table of what memories and milestones unlock between runs.
const UnlocksFile = "unlocks.yaml"

// The kinds of unlock: a weapon joining the pools, a group of relics joining them, a start option, or side events joining the event rooms.
const (
	UnlockWeapon = "weapon"
	UnlockRelics = "relics"
	UnlockStart  = "start"
	UnlockEvents = "events"
)

// The start options an unlock of kind start gives: a choice of common relics at the start, extra parts, or a choice of starting weapon among those unlocked.
const (
	StartRelic  = "relic"
	StartParts  = "parts"
	StartWeapon = "weapon"
)

// AfterClear is the milestone of the first cleared run, which an unlock's After may name besides a zone first reached or an event first met.
const AfterClear = "clear"

// Unlock is a row of data/unlocks.yaml: content that progress outside runs adds, for Cost memories once its After milestone is reached, or by itself on reaching it when Cost is 0. A row of cost 0 without a milestone is held from the first run.
type Unlock struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	Kind string `table:"kind"`
	Cost int    `table:"cost"`
	// After is the milestone that must come first: a zone's id for first reaching it, AfterClear, or an event's id for first meeting it.
	After  string   `table:"after"`
	Weapon string   `table:"weapon"`
	Relics []string `table:"relics"`
	Events []string `table:"events"`
	// Start is the start option a start unlock gives, and Amount its relics to choose from or its parts.
	Start  string `table:"start"`
	Amount int    `table:"amount"`
}

func (u *Unlock) id() string { return u.ID }

// Held reports whether every profile holds the unlock from its first run.
func (u *Unlock) Held() bool { return u.Cost == 0 && u.After == "" }

// Auto reports whether the unlock comes by itself, without memories, once its milestone is reached.
func (u *Unlock) Auto() bool { return u.Cost == 0 }

func (u *Unlock) validate() error {
	if err := checkID(u.ID); err != nil {
		return err
	}
	if u.Name == "" {
		return cellf("name", "give the unlock a name", "name is empty")
	}
	if u.Cost < 0 {
		return cellf("cost", "write the memories it costs, or 0 for one that comes by itself", "cost %d is negative", u.Cost)
	}
	lists := map[string]bool{UnlockWeapon: u.Weapon != "", UnlockRelics: len(u.Relics) > 0, UnlockEvents: len(u.Events) > 0, UnlockStart: u.Start != ""}
	field := map[string]string{UnlockWeapon: "weapon", UnlockRelics: "relics", UnlockEvents: "events", UnlockStart: "start"}
	if _, ok := lists[u.Kind]; !ok {
		return cellf("kind", "write weapon, relics, start or events", "unknown kind %q", u.Kind)
	}
	for kind, set := range lists {
		if set != (kind == u.Kind) {
			if set {
				return cellf(field[kind], fmt.Sprintf("leave %s to %s unlocks", field[kind], kind), "a %s unlock sets %s", u.Kind, field[kind])
			}
			return cellf(field[kind], "name what the unlock adds", "a %s unlock needs %s", u.Kind, field[kind])
		}
	}
	switch u.Start {
	case "":
	case StartRelic, StartParts:
		if u.Amount <= 0 {
			return cellf("amount", "write how many relics to choose from or parts to add", "a %s start needs a positive amount, not %d", u.Start, u.Amount)
		}
	case StartWeapon:
	default:
		return cellf("start", "write relic, parts or weapon", "unknown start option %q", u.Start)
	}
	if u.Amount != 0 && u.Start != StartRelic && u.Start != StartParts {
		return cellf("amount", "leave amount to relic and parts starts", "amount is set on a %s unlock", u.Kind)
	}
	return nil
}

// Unlock returns the unlock of id, or nil.
func (c *Content) Unlock(id string) *Unlock {
	for i := range c.Unlocks {
		if c.Unlocks[i].ID == id {
			return &c.Unlocks[i]
		}
	}
	return nil
}

// checkUnlocks refuses an unlock naming what the tables lack or a milestone nothing reaches, and content that no unlock or the first run holds: every weapon a run offers but the starting one, every relic not initial and every event belong to exactly one unlock, and each start option to at most one.
func (c *Content) checkUnlocks(l *loader, weapons, zones map[string]int) error {
	if _, err := index(l, UnlocksFile, c.Unlocks, (*Unlock).id); err != nil {
		return err
	}
	relics := map[string]int{}
	for i := range c.Relics {
		relics[c.Relics[i].ID] = i
	}
	events := map[string]int{}
	for i := range c.Events {
		events[c.Events[i].ID] = i
	}
	owner := map[string]string{}
	claim := func(i int, field, what, id string) error {
		key := what + ":" + id
		if prev, ok := owner[key]; ok {
			return l.locate(UnlocksFile, i, cellf(field, "unlock each thing in one row", "%s %q is unlocked by %s too", what, id, prev))
		}
		owner[key] = c.Unlocks[i].ID
		return nil
	}
	for i := range c.Unlocks {
		u := &c.Unlocks[i]
		if u.After != "" {
			_, zone := zones[u.After]
			_, event := events[u.After]
			if !zone && !event && u.After != AfterClear {
				return l.locate(UnlocksFile, i, cellf("after", "name a zone of zones.yaml, an event of events.yaml or clear", "no milestone %q", u.After))
			}
		}
		switch u.Kind {
		case UnlockWeapon:
			w, ok := weapons[u.Weapon]
			switch {
			case !ok:
				return l.locate(UnlocksFile, i, cellf("weapon", "name a weapon of weapons.yaml", "no weapon %q", u.Weapon))
			case u.Weapon == c.Player.StartWeapon:
				return l.locate(UnlocksFile, i, cellf("weapon", "leave the starting weapon out; every run holds it", "%s is the starting weapon", u.Weapon))
			case !c.Weapons[w].Offered():
				return l.locate(UnlocksFile, i, cellf("weapon", "unlock only weapons runs can offer", "%s has no skill yet", u.Weapon))
			}
			if err := claim(i, "weapon", "weapon", u.Weapon); err != nil {
				return err
			}
		case UnlockRelics:
			for _, id := range u.Relics {
				r, ok := relics[id]
				switch {
				case !ok:
					return l.locate(UnlocksFile, i, cellf("relics", "name relics of relics.yaml", "no relic %q", id))
				case c.Relics[r].Initial:
					return l.locate(UnlocksFile, i, cellf("relics", "leave initial relics out; the first run holds them", "%s is initial", id))
				}
				if err := claim(i, "relics", "relic", id); err != nil {
					return err
				}
			}
		case UnlockEvents:
			for _, id := range u.Events {
				if _, ok := events[id]; !ok {
					return l.locate(UnlocksFile, i, cellf("events", "name events of events.yaml", "no event %q", id))
				}
				if err := claim(i, "events", "event", id); err != nil {
					return err
				}
			}
		case UnlockStart:
			if err := claim(i, "start", "start option", u.Start); err != nil {
				return err
			}
		}
	}
	missing := func(what, id string) error {
		return &fieldError{field: "id", problem: fmt.Sprintf("no unlock adds %s %q", what, id), fix: "add it to a row of " + dataPath(UnlocksFile)}
	}
	for i := range c.Weapons {
		w := &c.Weapons[i]
		if w.Offered() && w.ID != c.Player.StartWeapon && owner["weapon:"+w.ID] == "" {
			return l.locate(WeaponsFile, i, missing("weapon", w.ID))
		}
	}
	for i := range c.Relics {
		r := &c.Relics[i]
		if !r.Initial && owner["relic:"+r.ID] == "" {
			return l.locate(RelicsFile, i, missing("relic", r.ID))
		}
	}
	for _, ev := range c.Events {
		if owner["event:"+ev.ID] == "" {
			return &loaderr.Error{File: dataPath(UnlocksFile), Field: "rows", Problem: fmt.Sprintf("no unlock adds event %q", ev.ID), Fix: "add it to an events row, or one of cost 0 without after to hold it from the first run"}
		}
	}
	return nil
}

// UnlockOf returns the unlock that adds the weapon, relic or event of id, or nil for what the first run holds.
func (c *Content) UnlockOf(id string) *Unlock {
	for i := range c.Unlocks {
		u := &c.Unlocks[i]
		if u.Weapon == id || slices.Contains(u.Relics, id) || slices.Contains(u.Events, id) {
			return u
		}
	}
	return nil
}
