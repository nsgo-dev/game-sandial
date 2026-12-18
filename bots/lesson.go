package bots

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
)

// practise does what the prompts of a tutorial segment ask, the first goal not done yet at a time, while its gate stays shut: jumping, striking up, bouncing a down strike off a dummy on its floor, standing by the sparring dummy for the dodges its read windups bring, and using the skill toward a dummy. It reports false outside a tutorial segment or once its lesson is done.
func (b *Ilo) practise(obs *Observation) (move, aim float32, jump, attack, skill, ok bool) {
	l := obs.Lesson
	if l == nil || l.Done() {
		return 0, 0, false, false, false, false
	}
	h := obs.Hero
	hx, _ := h.Box.Center()
	goal := ""
	for _, g := range l.Goals {
		if !g.Done() {
			goal = g.Goal
			break
		}
	}
	// toward walks to the nearest dummy standing on the hero's floor, sparring or not as want says, hurdling what stands between, and reports how far off its middle is.
	toward := func(sparring bool) float32 {
		var best *sim.Dummy
		for i := range obs.Dummies {
			d := &obs.Dummies[i]
			if d.Broken || (d.ID == content.DummySparring) != sparring || abs(d.Box.Bottom()-h.Box.Bottom()) > h.Box.H && h.Grounded {
				continue
			}
			if best == nil || dist(d.Box, hx) < dist(best.Box, hx) {
				best = d
			}
		}
		if best == nil {
			// None in sight yet: walk on into the room.
			move = 1
			jump = b.hurdle(obs, 1)
			return 1e9
		}
		dx, _ := best.Box.Center()
		dx -= hx
		move = float32(sign(dx))
		jump = b.hurdle(obs, sign(dx))
		return dx
	}
	switch goal {
	case content.GoalJump:
		jump = h.Grounded
	case content.GoalUpStrike:
		aim, attack = 1, h.Phase == sim.PhaseNone
	case content.GoalBounce:
		dx := toward(false)
		switch {
		case h.Grounded && abs(dx) < 120:
			jump, b.fullJump = true, true
		case !h.Grounded && h.VY > 0 && abs(dx) < 40:
			move, aim, attack = 0, -1, h.Phase == sim.PhaseNone
		case !h.Grounded && abs(dx) < 40:
			move = 0
		}
	case content.GoalDodge:
		// The dodge itself comes of reading the windup, as anywhere else.
		if dx := toward(true); abs(dx) < 90 {
			move = 0
		}
	case content.GoalSkill:
		if dx := toward(false); abs(dx) < 400 {
			move, skill = 0, h.SkillReady
		}
	}
	return move, aim, jump, attack, skill, true
}
