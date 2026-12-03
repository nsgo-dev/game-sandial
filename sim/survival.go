package sim

import (
	"math"
	"time"
)

// steps turns a table duration into whole fixed steps, rounded to the nearest and at least one, so every timer of a run counts steps rather than time.
func steps(d time.Duration) int {
	return max(1, int((d+StepDuration/2)/StepDuration))
}

// stepsOrZero is steps for a duration that may be zero, such as a hit without hit stop.
func stepsOrZero(d time.Duration) int {
	if d <= 0 {
		return 0
	}
	return steps(d)
}

// EventKind is something that happened in the run during a step.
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
	// EventSkill is the hero using its weapon's skill; Source is the weapon.
	EventSkill
	// EventHit is the hero's attack landing on Target; Source is the weapon, or the weapon and "/skill" for its skill.
	EventHit
	// EventBreak is a hit breaking Target, a dummy.
	EventBreak
	// EventBlocked is the hero's attack stopped by Target's shield.
	EventBlocked
	// EventDefeat is a hit beating Target, an enemy, which drops Parts.
	EventDefeat
	// EventEnter is the hero entering a room of the route; Target is its kind.
	EventEnter
	// EventWave is a combat room sending a wave; Target is its encounter.
	EventWave
	// EventClear is a combat room's last wave beaten, which opens its exit, or a group of a level beaten; Target is its encounter, or the lesson of a tutorial segment done.
	EventClear
	// EventHeal is health restored, such as by a camp; Heal is how much.
	EventHeal
	// EventChoice is a reward offered to pick from; Target is its kind, such as relic_choice.
	EventChoice
	// EventRelic is a relic taken; Target is its id.
	EventRelic
	// EventTier is a set tier switched on; Target is its tag and pieces, such as "sand/2".
	EventTier
	// EventParts is parts gained other than from a beaten enemy, such as from a cleared room or supplies; Parts is how many.
	EventParts
	// EventShell is a salt shell grown, and EventShellBreak one broken by a hit it stopped, whose Source struck it.
	EventShell
	EventShellBreak
	// EventShieldBreak is Target's shield broken by rust.
	EventShieldBreak
	// EventShop is a shop opening.
	EventShop
	// EventBuy is a shelf bought for Parts; Target is the relic's or weapon's id, or heal.
	EventBuy
	// EventReroll is a shop's shelves rerolled for Parts.
	EventReroll
	// EventWeapon is a weapon taken in place of the one held; Target is its id.
	EventWeapon
	// EventZone is the hero entering the next zone along the route; Target is its id.
	EventZone
	// EventMemory is memories earned, such as by beating an elite room; Memories is how many.
	EventMemory
	// EventShatter is a laser shattering a salt pillar.
	EventShatter
	// EventSummon is Source, a captain or a boss, calling Target to its sides.
	EventSummon
	// EventRopeCut is a hit cutting the rope of Target, a basket, which falls and breaks.
	EventRopeCut
	// EventGrab is Source, a vine mech's lash, seizing the hero, and EventBreakFree the hero struggling free of its hold.
	EventGrab
	EventBreakFree
	// EventBlink is Source, a time-stalled figure a hit woke, blinking to the hero to strike back.
	EventBlink
	// EventPhase is Source, a boss, starting its second phase, or the sundial its next hour, which Target names.
	EventPhase
	// EventHeld is Source, the sundial's stop of time, holding the hero.
	EventHeld
	// EventBounce is the hero's down strike, Source its weapon, landing on something and bouncing the hero up.
	EventBounce
	// EventPractise is the hero doing Target, a goal of the tutorial room's lesson, toward the times the lesson asks.
	EventPractise
	// EventAirJump is the hero jumping in the air, EventLedge it catching a ledge to pull up onto and EventDrop it dropping through a one-way floor.
	EventAirJump
	EventLedge
	EventDrop
	// EventStation is the hero acting at Target, a station of the starting place, by pressing up at it.
	EventStation
	// EventHandIn is Memories carried handed in to the memory keeper, which a death no longer takes.
	EventHandIn
	// EventWake is a group of enemies of a level seeing the hero, which starts a fight; Target is its encounter.
	EventWake
	// EventPlace is the hero using a place of a level; Target is its kind, such as chest.
	EventPlace
	// EventCheckpoint is the run saved at a checkpoint of a level, the shop or camp Target names, or the hero leaving the tutorial.
	EventCheckpoint
	// EventGate is a gate of a level opening; Target is the lesson done, or empty for a side path's mouth.
	EventGate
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
	case EventSkill:
		return "skill"
	case EventHit:
		return "hit"
	case EventBreak:
		return "break"
	case EventBlocked:
		return "blocked"
	case EventDefeat:
		return "defeat"
	case EventEnter:
		return "enter"
	case EventWave:
		return "wave"
	case EventClear:
		return "clear"
	case EventHeal:
		return "heal"
	case EventChoice:
		return "choice"
	case EventRelic:
		return "relic"
	case EventTier:
		return "tier"
	case EventParts:
		return "parts"
	case EventShell:
		return "shell"
	case EventShellBreak:
		return "shell_break"
	case EventShieldBreak:
		return "shield_break"
	case EventShop:
		return "shop"
	case EventBuy:
		return "buy"
	case EventReroll:
		return "reroll"
	case EventWeapon:
		return "weapon"
	case EventShatter:
		return "shatter"
	case EventZone:
		return "zone"
	case EventMemory:
		return "memory"
	case EventSummon:
		return "summon"
	case EventRopeCut:
		return "rope_cut"
	case EventGrab:
		return "grab"
	case EventBreakFree:
		return "break_free"
	case EventBlink:
		return "blink"
	case EventPhase:
		return "boss_phase"
	case EventHeld:
		return "held"
	case EventBounce:
		return "bounce"
	case EventPractise:
		return "practise"
	case EventAirJump:
		return "air_jump"
	case EventLedge:
		return "ledge"
	case EventDrop:
		return "drop"
	case EventStation:
		return "station"
	case EventHandIn:
		return "hand_in"
	case EventWake:
		return "wake"
	case EventPlace:
		return "place"
	case EventCheckpoint:
		return "checkpoint"
	case EventGate:
		return "gate"
	}
	return "unknown"
}

// Event is something that happened during a step, for presentation and bots to react to.
type Event struct {
	Kind   EventKind
	Damage int
	// Parts is what a beaten enemy drops or a room gives, what a purchase costs, Heal the health restored and Memories the memories earned.
	Parts, Heal, Memories int
	// Crit reports a hit that struck critically.
	Crit bool
	// Source names what struck: an enemy and its move, such as "sand_flea/leap", or the hero's weapon.
	Source string
	// Target names what the hero struck, empty for what happened to the hero.
	Target string
}

// Attack is a hit about to land on the hero.
type Attack struct {
	Damage int
	Source string
	// from is the enemy that struck, for the relics that answer it, or nil, and tick a fog, hold or shadow draining health over time, which neither waits for nor starts the recovery after a hit.
	from *enemy
	tick bool
}

// vitals are the hero's health and dodge, timed in steps from the player table.
type vitals struct {
	health, maxHealth int
	// cooldown, invulnerable and perfect are the dodge's timings in steps.
	cooldown, invulnerable, perfect int
	// dodgeAge is how many steps ago the last dodge started, or -1 before the first.
	dodgeAge int
	// recover is how many steps the hero ignores hits after one lands, and recoverLeft how many of them remain.
	recover, recoverLeft int
	// taken scales the damage of every hit, as the echo tier sets it.
	taken float64
	// floor is the health no hit takes the hero below: 1 in the practice rooms, which cannot end a run, and 0 elsewhere.
	floor int
}

func (v *vitals) dodgeReady() bool { return v.dodgeAge < 0 || v.dodgeAge >= v.cooldown }

func (v *vitals) invulnerableNow() bool { return v.dodgeAge >= 0 && v.dodgeAge < v.invulnerable }

// step ages the dodge by one step and starts a new one when dodge was pressed and is off cooldown, reporting whether it did.
func (v *vitals) step(pressed bool, events []Event) ([]Event, bool) {
	if v.recoverLeft > 0 {
		v.recoverLeft--
	}
	if v.dodgeAge >= 0 {
		v.dodgeAge++
	}
	if pressed && v.dodgeReady() {
		v.dodgeAge = 0
		return append(events, Event{Kind: EventDodge}), true
	}
	return events, false
}

// hit resolves a on the hero: a dodge in its invulnerable time avoids it, perfectly when it started within the perfect window, and otherwise it takes health and starts the hero's recovery.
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
	dmg := a.Damage
	if v.taken > 0 {
		dmg = int(math.Round(float64(dmg) * v.taken))
	}
	dmg = min(max(dmg, 0), max(v.health-v.floor, 0))
	v.health -= dmg
	if !a.tick {
		v.recoverLeft = v.recover
	}
	events = append(events, Event{Kind: EventHurt, Damage: dmg, Source: a.Source})
	if v.health == 0 {
		events = append(events, Event{Kind: EventDeath, Source: a.Source})
	}
	return events
}
