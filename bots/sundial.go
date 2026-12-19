package bots

import (
	"strings"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// How Ilo fights the sundial: it keeps out of the shadow while the heart is hidden, walking to the nearest lit ground, but stands in it to strike the open heart; it dodges as stopped time's signal runs out, and dodges a bullet of the marks about to hit.

// stopTrack follows a stop of time the bot has noticed, from its windup until it strikes.
type stopTrack struct {
	start           int
	alertAt, offset int
	eta             int
	dodged, seen    bool
}

// shaded reports whether a hazard of source is the sundial's shadow, which drains whoever stands in it.
func shaded(source string) bool { return strings.HasSuffix(source, "/"+sim.Shade) }

// stops reports whether a move stops time, which only a dodge as it strikes passes.
func stops(source string) bool { return strings.HasSuffix(source, "/"+content.MoveStop) }

// bullet reports whether h is a bullet of the marks, flying outward and down.
func bullet(h sim.Hazard) bool { return h.VY != 0 }

// watchStop notices a stop of time's windup after the bot's reaction time, with how early or late it will dodge.
func (b *Ilo) watchStop(obs *Observation, dt time.Duration, rng *random.Stream) {
	for _, s := range obs.Signals {
		if !stops(s.Source) {
			continue
		}
		if start := b.step - s.Age; b.stop.start != start || !b.stop.seen {
			delay, offset := b.notice(dt, rng)
			b.stop = stopTrack{start: start, alertAt: b.step + delay, offset: offset, seen: true}
		}
		b.stop.eta = s.Windup - s.Age
		return
	}
	b.stop = stopTrack{}
}

// stopDodge reports whether to dodge now, as a noticed stop of time is about to strike, early or late by its offset.
func (b *Ilo) stopDodge(dt time.Duration) bool {
	s := &b.stop
	if !s.seen || s.dodged || b.step < s.alertAt || s.eta > toSteps(b.lead, dt)+s.offset {
		return false
	}
	s.dodged = true
	return true
}

// bulletDodge reports whether a bullet of the marks will hit the hero within the bot's lead.
func (b *Ilo) bulletDodge(obs *Observation, dt time.Duration) bool {
	lead := float32(toSteps(b.lead, dt) + 2)
	secs := float32(dt.Seconds())
	for _, h := range obs.Hazards {
		if !bullet(h) {
			continue
		}
		for k := float32(0); k <= lead; k++ {
			if overlaps(obs.Hero.Box, h.Box.Translated(h.VX*secs*k, h.VY*secs*k)) {
				return true
			}
		}
	}
	return false
}

// shadeMargin is how far from a shadow's edge the bot keeps while it waits in the light.
const shadeMargin = 40

// shadeRisk is the share of its health below which the bot no longer stands in the shadow to strike the open heart.
const shadeRisk = 0.35

// heartOpen reports whether a boss in sight stands open to hits and the hero has health to spare, so the shadow is worth standing in.
func (b *Ilo) heartOpen(obs *Observation) bool {
	boss := b.boss()
	h := obs.Hero
	return boss != nil && !boss.view.Aloft && float32(h.Health) > shadeRisk*float32(h.MaxHealth)
}

// shadeOut returns the way to the nearest ground out of the shadow while the hero stands in it, or away from a shadow's edge closing in, while the heart is hidden.
func (b *Ilo) shadeOut(obs *Observation) (move float32, ok bool) {
	h := obs.Hero.Box
	if b.heartOpen(obs) {
		return 0, false
	}
	if !inShade(obs, h) {
		// Out of it, it keeps a margin from a shadow edge closing in, moving with the light.
		left, right := inShade(obs, h.Translated(-shadeMargin, 0)), inShade(obs, h.Translated(shadeMargin, 0))
		switch {
		case left && !right:
			return 1, true
		case right && !left:
			return -1, true
		}
		return 0, false
	}
	best, way := float32(-1), 0
	for _, dir := range []int{-1, 1} {
		for d := float32(24); d < 1920; d += 24 {
			spot := h.Translated(float32(dir)*d, 0)
			if obs.Grid != nil && blocked(obs.Grid, spot) {
				break
			}
			if !inShade(obs, spot) {
				if best < 0 || d < best {
					best, way = d, dir
				}
				break
			}
		}
	}
	if way == 0 {
		return 0, false
	}
	return float32(way), true
}

// shadeAhead reports whether moving toward dir steps from lit ground into the shadow while the heart is hidden.
func (b *Ilo) shadeAhead(obs *Observation, dir int) bool {
	h := obs.Hero.Box
	return !b.heartOpen(obs) && !inShade(obs, h) && inShade(obs, h.Translated(float32(dir)*24, 0))
}

// inShade reports whether box stands in the sundial's shadow.
func inShade(obs *Observation, box physics.Box) bool {
	for _, z := range obs.Hazards {
		if shaded(z.Source) && overlaps(box, z.Box) {
			return true
		}
	}
	return false
}

// wallSweep reports whether to jump as a gnomon sweep's signal runs out with the hero by a wall, where the sweep starts too close to jump once it shows.
func (b *Ilo) wallSweep(obs *Observation) bool {
	h := obs.Hero
	if !h.Grounded {
		return false
	}
	for _, s := range obs.Signals {
		if !strings.HasSuffix(s.Source, "/"+content.MoveGnomon) || s.Windup-s.Age > 5 {
			continue
		}
		if h.Box.X-s.Zone.X < wallGap || s.Zone.Right()-h.Box.Right() < wallGap {
			return true
		}
	}
	return false
}

// wallGap is how near a wall the bot jumps a gnomon sweep on its signal rather than on sight.
const wallGap = 160
