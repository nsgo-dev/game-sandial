package main

import (
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// gateLeaf reports whether a hazard of source is one of the floodgate's closing gates.
func gateLeaf(source string) bool {
	return strings.HasPrefix(source, content.BossFloodgate+"/")
}

// drawGateFrame draws the floodgate's frame: a tall gate of riveted plate with a dark arch the head hangs in, and an arm on a rod from each side of it, outlined by its signal while it winds up; and the doors in the walls the gates close from, outlined while they wind up.
func drawGateFrame(d *core.Drawing, b sim.Boss, signals []sim.Signal, g grade) {
	t := b.Frame
	cx := t.X + t.W/2
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colPlate)).BeginPath().Rect(t.X, t.Y, t.W, t.H).Fill().Stroke()
	d.BeginPath()
	for _, k := range []float32{0.2, 0.4, 0.6, 0.8} {
		d.MoveTo(t.X, t.Y+t.H*k).LineTo(t.Right(), t.Y+t.H*k)
	}
	d.Stroke()
	arch := b.Core.W * 0.7
	top := b.Core.Y - b.Core.H*0.3
	d.SetFillColor(g.of(colDoor)).BeginPath().
		MoveTo(cx-arch, t.Bottom()).LineTo(cx-arch, top+arch).QuadTo(cx-arch, top, cx, top).
		QuadTo(cx+arch, top, cx+arch, top+arch).LineTo(cx+arch, t.Bottom()).ClosePath().Fill().Stroke()
	shoulders := [2]float32{t.X, t.Right()}
	for i, a := range b.Arms {
		line, width := signalOutline(signalOf(signals, a), g)
		ax := a.X + a.W/2
		d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline * 3)
		d.BeginPath().MoveTo(shoulders[i], t.Y+t.H*0.3).LineTo(ax, a.Y+a.H/2).Stroke()
		d.SetStrokeColor(g.of(colSteel)).SetLineWidth(outline * 1.5)
		d.BeginPath().MoveTo(shoulders[i], t.Y+t.H*0.3).LineTo(ax, a.Y+a.H/2).Stroke()
		d.SetStrokeColor(line).SetLineWidth(width).SetFillColor(g.of(colShell))
		d.BeginPath().RoundRect(a.X, a.Y, a.W, a.H, a.H*0.15).Fill().Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath()
		for _, k := range []float32{0.25, 0.5, 0.75} {
			d.Rect(a.X+a.W*k-3, a.Bottom()-a.H*0.3, 6, a.H*0.3)
		}
		d.Fill()
	}
	for _, sg := range signals {
		if sg.Source != b.ID+"/"+content.MoveGates {
			continue
		}
		line, width := signalOutline(&sg, g)
		a := sg.Attacker
		d.SetStrokeColor(line).SetLineWidth(width).SetFillColor(g.of(colDoor))
		d.BeginPath().Rect(a.X, a.Y, a.W, a.H).Fill().Stroke()
	}
}

// drawGateHead draws the floodgate's head over its hurtbox, translated to the middle of its bottom: a heavy visor with a slit across it.
func drawGateHead(d *core.Drawing, w, h float32, fill func(core.Color) core.Color, g grade) {
	d.SetFillColor(fill(g.of(colPlate))).BeginPath().RoundRect(-w/2, -h, w, h, h*0.12).Fill().Stroke()
	d.SetFillColor(fill(g.of(colShell))).BeginPath().Rect(-w*0.4, -h*0.62, w*0.8, h*0.22).Fill().Stroke()
	d.SetFillColor(g.of(colSignal)).BeginPath().Rect(-w*0.3, -h*0.55, w*0.6, h*0.08).Fill()
}

// drawGateLeaf draws a closing gate: a wall of plate with bars across it and a bright front edge.
func drawGateLeaf(d *core.Drawing, h sim.Hazard, g grade) {
	b := h.Box
	if b.W <= 0 {
		return
	}
	d.SetFillColor(g.of(colPlate)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath().Rect(b.X, b.Y, b.W, b.H).Fill().Stroke()
	d.BeginPath()
	for _, k := range []float32{0.25, 0.5, 0.75} {
		d.MoveTo(b.X, b.Y+b.H*k).LineTo(b.Right(), b.Y+b.H*k)
	}
	d.Stroke()
	front := b.Right()
	if h.VX < 0 {
		front = b.X
	}
	d.SetStrokeColor(g.of(colFlash)).SetLineWidth(outline * 2)
	d.BeginPath().MoveTo(front, b.Y).LineTo(front, b.Bottom()).Stroke()
}
