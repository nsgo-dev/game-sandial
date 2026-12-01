package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// canopyClaw is the id of the canopy's claws, drawn as claws of wreck rather than as the swoop they fly by.
const canopyClaw = "canopy_claw"

// canopyHazard reports whether a hazard of source is one of the canopy's sweeping branches or roots.
func canopyHazard(source string) bool {
	return strings.HasPrefix(source, content.BossCanopy+"/")
}

// drawTrunk draws the canopy's trunk: wrecks stacked into a leaning column under its crown, vines hanging off them, and its roots at its foot, outlined by their signal while they wind up. Before the split, a crown of plate spreads over it.
func drawTrunk(d *core.Drawing, b sim.Boss, roots *sim.Signal, g grade) {
	t := b.Frame
	cx := t.X + t.W/2
	w := t.W * 0.34
	top := b.Emitter.Bottom()
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	// Wrecks stacked one on another, each a little off the one below.
	n := 5
	h := (t.Bottom() - top) / float32(n)
	for i := range n {
		off := w * 0.12 * float32(i%2*2-1)
		y := t.Bottom() - h*float32(i+1)
		d.SetFillColor(g.of(colWreck)).BeginPath().RoundRect(cx-w/2+off, y, w, h, h*0.15).Fill().Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(cx+off-w*0.3, y+h/2, 4, 4).Ellipse(cx+off+w*0.3, y+h/2, 4, 4).Fill()
	}
	d.SetStrokeColor(g.of(colVine)).SetLineWidth(outline * 1.5).BeginPath()
	for _, k := range []float32{-0.4, 0.1, 0.45} {
		x := cx + w*k
		d.MoveTo(x, top).QuadTo(x+w*0.2, top+(t.Bottom()-top)*0.4, x-w*0.05, top+(t.Bottom()-top)*0.7)
	}
	d.Stroke()
	if !b.Second {
		// The crown: plates spread like a tree's top, which the split breaks into claws.
		e := b.Emitter
		d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline).SetFillColor(g.of(colRust))
		for _, k := range []float32{0.18, 0.5, 0.82} {
			d.BeginPath().Ellipse(e.X+e.W*k, e.Y+e.H*0.55, e.W*0.24, e.H*0.32).Fill().Stroke()
		}
		d.SetFillColor(g.of(colVine)).BeginPath().Ellipse(e.X+e.W/2, e.Y+e.H*0.3, e.W*0.3, e.H*0.26).Fill().Stroke()
	}
	f := b.Foot
	line, width := signalOutline(roots, g)
	d.SetStrokeColor(line).SetLineWidth(width).SetFillColor(g.of(colWreck))
	d.BeginPath().MoveTo(f.X, f.Bottom()).QuadTo(f.X+f.W*0.25, f.Y, f.X+f.W/2, f.Y).QuadTo(f.Right()-f.W*0.25, f.Y, f.Right(), f.Bottom()).ClosePath().Fill().Stroke()
}

// drawCrown draws the canopy's crown over its hurtbox, translated to the middle of its bottom: a knot of wreck plate around its heart, which glows as the weak point while it droops open to hits.
func drawCrown(d *core.Drawing, e sim.Enemy, w, h float32, fill func(core.Color) core.Color, g grade) {
	d.SetFillColor(fill(g.of(colWreck))).BeginPath().
		MoveTo(-w/2, -h*0.2).LineTo(-w*0.35, -h).LineTo(w*0.35, -h).LineTo(w/2, -h*0.2).LineTo(0, 0).ClosePath().Fill().Stroke()
	heart := g.of(colDoor)
	if !e.Aloft {
		heart = g.of(colSignal)
	}
	d.SetFillColor(heart).BeginPath().Ellipse(0, -h*0.55, w*0.16, h*0.2).Fill().Stroke()
}

// drawClaw draws one of the canopy's claws over its hurtbox: a hooked plate on a stub of branch, its hooks closed while it swoops.
func drawClaw(d *core.Drawing, e sim.Enemy, w, h float32, fill func(core.Color) core.Color, g grade) {
	f := float32(e.Facing)
	spread := float32(0.35)
	if e.Phase == sim.EnemyAttack {
		spread = 0.15
	}
	d.SetFillColor(fill(g.of(colRust))).BeginPath().RoundRect(-w*0.35, -h*0.85, w*0.7, h*0.5, h*0.12).Fill().Stroke()
	d.BeginPath()
	for _, k := range []float32{-1, 0, 1} {
		x := f*w*0.3 + k*w*spread*0.5
		d.MoveTo(x, -h*0.35).QuadTo(x+f*w*0.15, -h*0.1, x+f*w*0.05, 0)
	}
	d.Stroke()
	d.SetStrokeColor(g.of(colVine)).BeginPath().MoveTo(-f*w*0.35, -h*0.6).LineTo(-f*w*0.6, -h*0.9).Stroke()
}

// drawCanopyHazard draws a branch lashing along the ground or a root stabbing up from it.
func drawCanopyHazard(d *core.Drawing, h sim.Hazard, g grade) {
	b := h.Box
	d.SetFillColor(g.of(colWreck)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	if h.VX == 0 {
		// A cluster of spikes as wide as the root.
		d.BeginPath()
		for _, k := range []float32{0.2, 0.5, 0.8} {
			x := b.X + b.W*k
			top := b.Y + b.H*(0.25-0.25*float32(int(k*10)%2))
			d.MoveTo(x-b.W*0.12, b.Bottom()).LineTo(x, top).LineTo(x+b.W*0.12, b.Bottom()).ClosePath()
		}
		d.Fill().Stroke()
		return
	}
	// The branch's tip, leaves trailing behind it.
	f := float32(1)
	if h.VX < 0 {
		f = -1
	}
	front := b.Right()
	if f < 0 {
		front = b.X
	}
	d.BeginPath().MoveTo(front-f*b.W, b.Bottom()-b.H*0.2).QuadTo(front-f*b.W*0.4, b.Y, front, b.Y+b.H*0.4).
		LineTo(front-f*b.W*0.2, b.Bottom()).ClosePath().Fill().Stroke()
	d.SetFillColor(g.of(colVine)).BeginPath().Ellipse(front-f*b.W*0.8, b.Y+b.H*0.3, b.W*0.2, b.H*0.15).Fill().Stroke()
}
