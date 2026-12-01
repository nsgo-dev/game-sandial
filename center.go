package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The placeholder colors of the continent center: the stone of its time-stalled figures, the gatekeeper's armor and the violet of the stopped dusk that marks enhanced enemies.
var (
	colStill    = core.RGB(0xa79fbd)
	colWarden   = core.RGB(0x4c4870)
	colEnhanced = core.RGB(0x8a5cc4)
)

// drawEnhancedGlow draws, under an enhanced enemy translated to the middle of its feet, the violet pool of the stopped dusk it stands in.
func drawEnhancedGlow(d *core.Drawing, e sim.Enemy, g grade) {
	if !e.Enhanced || e.Hidden {
		return
	}
	w := max(e.Box.W, 40)
	d.Save()
	d.SetAlpha(0.45)
	d.SetFillColor(g.of(colEnhanced)).BeginPath().Ellipse(0, 0, w*0.7, 10).Fill()
	d.Restore()
}

// drawEnhancedMark draws a violet diamond over an enhanced enemy's head, so the player tells it from the one met earlier.
func drawEnhancedMark(d *core.Drawing, e sim.Enemy, g grade) {
	if !e.Enhanced || e.Hidden {
		return
	}
	y := -e.Box.H - 40
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colEnhanced)).BeginPath().
		MoveTo(0, y-10).LineTo(8, y).LineTo(0, y+10).LineTo(-8, y).ClosePath().Fill().Stroke()
}

// drawCenterEnemy draws a continent center enemy over its hurtbox, translated to the middle of its feet, and reports whether it knew the behavior.
func drawCenterEnemy(d *core.Drawing, e sim.Enemy, sg *sim.Signal, fill func(core.Color) core.Color, g grade) bool {
	f := float32(e.Facing)
	w, h := e.Box.W, e.Box.H
	wind := float32(0)
	if sg != nil {
		wind = float32(sg.Age) / float32(max(sg.Windup, 1))
	}
	switch e.Behavior {
	case content.BehaviorStalled:
		// A robed figure of the old civilization, a clock face on its chest with its hand stopped; woken, its eyes burn and its arm draws back.
		d.SetFillColor(fill(g.of(colStill))).BeginPath().
			MoveTo(-w/2, 0).LineTo(-w*0.3, -h*0.75).LineTo(w*0.3, -h*0.75).LineTo(w/2, 0).ClosePath().Fill().Stroke()
		d.BeginPath().Ellipse(0, -h*0.85, w*0.24, h*0.12).Fill().Stroke()
		d.SetFillColor(g.of(colCloak)).BeginPath().Ellipse(0, -h*0.5, w*0.16, w*0.16).Fill().Stroke()
		d.BeginPath().MoveTo(0, -h*0.5).LineTo(0, -h*0.5-w*0.12).Stroke()
		if e.Still {
			return true
		}
		d.SetFillColor(g.of(colSignal)).BeginPath().Ellipse(f*w*0.08, -h*0.86, 4, 4).Fill()
		d.BeginPath().MoveTo(f*w*0.2, -h*0.65).LineTo(f*w*(0.6-0.3*wind), -h*0.55).Stroke()
	case content.BehaviorCopy:
		// A tall warden under a ring like a gate, its blade held the way of the move it copies.
		d.SetFillColor(fill(g.of(colWarden))).BeginPath().RoundRect(-w*0.35, -h*0.8, w*0.7, h*0.8, w*0.1).Fill().Stroke()
		d.BeginPath().Ellipse(0, -h*0.88, w*0.2, h*0.1).Fill().Stroke()
		d.SetStrokeColor(g.of(colEnhanced)).BeginPath().Ellipse(0, -h*0.88, w*0.42, h*0.16).Stroke()
		d.SetStrokeColor(g.of(colInk))
		hx, hy := f*w*0.35, -h*0.55
		tx, ty := hx+f*w*0.7, hy
		switch e.Move {
		case sim.CopyRise:
			tx, ty = hx, hy-h*0.6
		case sim.CopyPlunge:
			tx, ty = hx, hy+h*0.5
		case sim.CopyDash:
			tx, ty = hx+f*w*0.5, hy+h*0.3
		case sim.CopyThrow:
			d.SetFillColor(g.of(colSteel)).BeginPath().Ellipse(hx+f*w*(0.3+0.3*wind), hy, w*0.15, w*0.15).Fill().Stroke()
			return true
		}
		d.SetStrokeColor(g.of(colSteel)).SetLineWidth(outline*2).BeginPath().MoveTo(hx, hy).LineTo(tx, ty).Stroke()
	default:
		return false
	}
	return true
}
