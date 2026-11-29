package sim

import "time"

// steps turns a table duration into whole fixed steps, rounded to the nearest and at least one, so every timer of a run counts steps rather than time.
func steps(d time.Duration) int {
	return max(1, int((d+StepDuration/2)/StepDuration))
}

// EventKind is something that happened to the hero during a step.
type EventKind uint8

const (
	// EventDodge is a dodge starting.
	EventDodge EventKind = iota + 1
	// EventPerfectDodge is a hit avoided by a dodge started within the perfect-dodge window before it.
	EventPerfectDodge
	// EventDodged is a hit avoided by a dodge started earlier than the perfect-dodge window.
	EventDodged
	// EventHurt is a hit landing; Damage is the health it took.
	EventHurt
	// EventDeath is the hero's health reaching zero, which ends the run.
	EventDeath
)

// String returns the event's name, as the playtest reports it.
func (k EventKind) String() string {
	switch k {
	case EventDodge:
		return "dodge"
	case EventPerfectDodge:
		return "perfect_dodge"
	case EventDodged:
		return "dodged"
	case EventHurt:
		return "hurt"
	case EventDeath:
		return "death"
	}
	return "unknown"
}

// Event is something that happened to the hero during a step, for presentation and bots to react to.
type Event struct {
	Kind   EventKind
	Damage int
	// Source names what struck the hero, such as an enemy and its move.
	Source string
}

// Attack is a hit about to land on the hero.
type Attack struct {
	Damage int
	Source string
}

// vitals are the hero's health and dodge, timed in steps from the player table.
type vitals struct {
	health, maxHealth int
	// cooldown, invulnerable and perfect are the dodge's timings in steps.
	cooldown, invulnerable, perfect int
	// dodgeAge is how many steps ago the last dodge started, or -1 before the first.
	dodgeAge  int
	dodgeHeld bool
}

func (v *vitals) dodgeReady() bool { return v.dodgeAge < 0 || v.dodgeAge >= v.cooldown }

func (v *vitals) invulnerableNow() bool { return v.dodgeAge >= 0 && v.dodgeAge < v.invulnerable }

// step ages the dodge by one step and starts a new one when dodge is newly pressed and off cooldown.
func (v *vitals) step(dodge bool, events []Event) []Event {
	pressed := dodge && !v.dodgeHeld
	v.dodgeHeld = dodge
	if v.dodgeAge >= 0 {
		v.dodgeAge++
	}
	if pressed && v.dodgeReady() {
		v.dodgeAge = 0
		events = append(events, Event{Kind: EventDodge})
	}
	return events
}

// hit resolves a on the hero: a dodge in its invulnerable time avoids it, perfectly when it started within the perfect window, and otherwise it takes health.
func (v *vitals) hit(a Attack, events []Event) []Event {
	if v.health <= 0 {
		return events
	}
	if v.invulnerableNow() {
		kind := EventDodged
		if v.dodgeAge < v.perfect {
			kind = EventPerfectDodge
		}
		return append(events, Event{Kind: kind, Source: a.Source})
	}
	dmg := min(max(a.Damage, 0), v.health)
	v.health -= dmg
	events = append(events, Event{Kind: EventHurt, Damage: dmg, Source: a.Source})
	if v.health == 0 {
		events = append(events, Event{Kind: EventDeath, Source: a.Source})
	}
	return events
}
