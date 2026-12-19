package bots

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// How Ilo reaches what stands above it: what stands still on a ledge above the hero, such as a time-stalled figure of the continent center, never comes down to it, nor what walks a ledge it cannot step off toward the hero, so it climbs to them by the room's layout as it climbs a tall room.

// stationary reports an enemy that never leaves where it stands until struck.
func stationary(t *track) bool {
	switch t.view.Behavior {
	case content.BehaviorStalled, content.BehaviorPulse, content.BehaviorBrood:
		return true
	}
	return false
}

// perched reports an enemy above the hero to climb to: the target, standing still or on a ledge above the hero's head, or with no target one in sight standing so too high for the hero's strikes. What walks the ground comes down to the hero only where its ledge lets it, and a spore cap on a wreck tree never does.
func (b *Ilo) perched(obs *Observation, target *track) bool {
	top := obs.Hero.Box.Top()
	if target != nil {
		return (stationary(target) || ledged(obs, target)) && target.box.Bottom() < top
	}
	for i := range b.tracks {
		t := &b.tracks[i]
		if t.enemy && !t.view.Hidden && b.step >= t.ignoreUntil && (stationary(t) || ledged(obs, t)) && t.box.Bottom() < top-strikeHigh {
			return true
		}
	}
	return false
}

// ledged reports an enemy that walks the ground standing on a ledge or ground, rather than in the air.
func ledged(obs *Observation, t *track) bool {
	if obs.Grid == nil || !t.enemy || flies(t.view) || t.view.Aloft || t.view.Wall != 0 {
		return false
	}
	tile, _ := obs.Grid.TileSize()
	cx, _ := t.box.Center()
	row := int(t.box.Bottom()/tile + 0.5)
	return abs(float32(row)*tile-t.box.Bottom()) < 4 && obs.Grid.TileFlagsAt(int(cx/tile), row)&(physics.TileSolid|physics.TileOneWay) != 0
}
