package bots

import (
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// How Ilo fights in the rust forest: it mashes dodge to struggle out of a vine mech's hold, walks out of spore fog rather than stand in it, and goes for a brood mother before the swarm it keeps calling.

// broodPull is how much nearer than it stands the bot counts a brood mother in sight when it picks what to fight.
const broodPull float32 = 600

// struggle presses dodge mashPerSecond times a second against a hold, the first press after the bot notices it is held.
func (b *Ilo) struggle(dt time.Duration, rng *random.Stream) playtest.InputState {
	if !b.held {
		b.held = true
		b.mashWait, _ = b.notice(dt, rng)
	}
	b.jumpHeld, b.attackHeld, b.skillHeld, b.jumpLeft = false, false, false, 0
	press := false
	if b.mashWait > 0 {
		b.mashWait--
	} else {
		press = true
		b.mashWait = max(1, toSteps(time.Duration(float64(time.Second)/b.mash), dt)-1)
	}
	b.dodgeHeld = press
	return playtest.InputState{
		Actions: map[string]bool{sim.ActionJump: false, sim.ActionAttack: false, sim.ActionDodge: press, sim.ActionSkill: false},
		Axes:    map[string]float64{sim.AxisMoveX: 0, sim.AxisMoveY: 0},
	}
}

// fogOut returns the way out of the spore fog the hero stands in, by its nearer side that is open, or false outside fog.
func (b *Ilo) fogOut(obs *Observation) (move float32, ok bool) {
	h := obs.Hero.Box
	for _, f := range obs.Fogs {
		if !overlaps(h, f.Box) {
			continue
		}
		// Out by the nearer side, unless a wall or a drop stands just past it.
		left, right := h.Right()-f.Box.X+1, f.Box.Right()-h.X+1
		way, other := 1, -1
		if left < right {
			way, other = -1, 1
		}
		shift := func(dir int) float32 {
			if dir < 0 {
				return -left
			}
			return right
		}
		if obs.Grid != nil && blocked(obs.Grid, h.Translated(shift(way), 0)) {
			if blocked(obs.Grid, h.Translated(shift(other), 0)) {
				return 0, false
			}
			way = other
		}
		return float32(way), true
	}
	return 0, false
}

// pull is how much nearer than it stands the bot counts t when it picks what to fight: a brood mother comes first.
func pull(t *track) float32 {
	if t.view.Behavior == content.BehaviorBrood {
		return broodPull
	}
	return 0
}

// fogAhead reports whether the hero, out of fog, would walk into fog in sight a step toward dir.
func fogAhead(obs *Observation, dir int) bool {
	h := obs.Hero.Box
	next := h.Translated(float32(dir)*12, 0)
	for _, f := range obs.Fogs {
		if overlaps(next, f.Box) && !overlaps(h, f.Box) {
			return true
		}
	}
	return false
}
