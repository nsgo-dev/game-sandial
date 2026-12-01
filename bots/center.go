package bots

import "github.com/oneo-me/game-test-02/content"

// How Ilo fights in the continent center: what stands still on a ledge above the hero, such as a time-stalled figure, never comes down to it, so it climbs to it by the room's layout as it climbs a tall room.

// stationary reports an enemy that never leaves where it stands until struck.
func stationary(t *track) bool {
	switch t.view.Behavior {
	case content.BehaviorStalled, content.BehaviorPulse, content.BehaviorBrood:
		return true
	}
	return false
}

// perched reports a stationary enemy to climb to: the target, standing above the hero's head, or with no target one in sight too high for the hero's strikes.
func (b *Ilo) perched(obs *Observation, target *track) bool {
	top := obs.Hero.Box.Top()
	if target != nil {
		return stationary(target) && target.box.Bottom() < top
	}
	for i := range b.tracks {
		t := &b.tracks[i]
		if t.enemy && !t.view.Hidden && b.step >= t.ignoreUntil && stationary(t) && t.box.Bottom() < top-strikeHigh {
			return true
		}
	}
	return false
}
