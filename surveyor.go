package main

import (
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// colLaser is the surveyor's laser, a bright line against the white flats.
var colLaser = core.RGB(0xe5603f)

// laser reports whether a hazard of source is one of the surveyor's lasers.
func laser(source string) bool {
	return strings.HasPrefix(source, content.BossSurveyor+"/")
}

// drawTripod draws the surveyor's frame: three thin legs from a hub over the head down to the ground, the stomping foot raised over where it will land and outlined by the signal while it winds up, and the lens under the head, outlined while it aims, while the head hangs aloft.
func drawTripod(d *core.Drawing, b sim.Boss, lens, foot *sim.Signal) {
	t, c, f := b.Frame, b.Core, b.Foot
	hubX, hubY := t.X+t.W/2, t.Y
	d.SetStrokeColor(colInk).SetLineWidth(outline * 2.5)
	d.BeginPath().MoveTo(hubX, hubY).LineTo(t.X, t.Bottom()).MoveTo(hubX, hubY).LineTo(t.Right(), t.Bottom()).Stroke()
	d.SetStrokeColor(colSteel).SetLineWidth(outline * 1.2)
	d.BeginPath().MoveTo(hubX, hubY).LineTo(t.X, t.Bottom()).MoveTo(hubX, hubY).LineTo(t.Right(), t.Bottom()).Stroke()
	// The third leg reaches for the foot, bending at a knee halfway down.
	fx := f.X + f.W/2
	kneeX, kneeY := (hubX+fx)/2+t.W*0.12, (hubY+f.Y)/2
	line, width := signalOutline(foot)
	d.SetStrokeColor(line).SetLineWidth(width * 2)
	d.BeginPath().MoveTo(hubX, hubY).LineTo(kneeX, kneeY).LineTo(fx, f.Y).Stroke()
	d.SetFillColor(colSteel).SetLineWidth(width)
	d.BeginPath().Rect(f.X, f.Y, f.W, f.H).Fill().Stroke()
	// The cable the head hangs from.
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(hubX, hubY).LineTo(hubX, c.Y).Stroke()
	d.SetFillColor(colSteel).BeginPath().Ellipse(hubX, hubY, t.W*0.06, t.W*0.06).Fill().Stroke()
	if b.Open {
		// Kneeling, the lens is down against the ground under the head.
		return
	}
	l := b.Emitter
	line, width = signalOutline(lens)
	d.SetStrokeColor(line).SetLineWidth(width).SetFillColor(colDoor)
	d.BeginPath().Ellipse(l.X+l.W/2, l.Y+l.H/2, l.W/2, l.H/2).Fill().Stroke()
}

// drawSurveyorHead draws the surveyor's head over its hurtbox, translated to the middle of its bottom: a squat survey instrument with a sighting tube along its top.
func drawSurveyorHead(d *core.Drawing, w, h float32, fill func(core.Color) core.Color) {
	d.SetFillColor(fill(colSteel)).BeginPath().RoundRect(-w/2, -h*0.75, w, h*0.75, h*0.15).Fill().Stroke()
	d.SetFillColor(fill(colShell)).BeginPath().Rect(-w*0.35, -h, w*0.7, h*0.25).Fill().Stroke()
	d.SetFillColor(colInk).BeginPath()
	for _, x := range []float32{-0.25, 0, 0.25} {
		d.Rect(w*x-3, -h*0.6, 6, h*0.3)
	}
	d.Fill()
}

// drawSighting draws the surveyor taking aim during a windup: a sight line from its lens to the ground it will strike, the wall each scanning laser starts from, and for the triangulation the triangle it marks where the hero stood.
func drawSighting(d *core.Drawing, b sim.Boss, sg sim.Signal) {
	l, z := b.Emitter, sg.Zone
	lx, ly := l.X+l.W/2, l.Y+l.H/2
	d.SetStrokeColor(colLaser).SetLineWidth(outline / 2)
	if b.Move == content.MoveScan || b.Move == content.MoveCross {
		// The scan starts at the left wall, and the cross's second laser at the right wall, past the lens.
		wall := z.X
		if b.Move == content.MoveCross && z.X > lx {
			wall = z.Right()
		}
		d.BeginPath().MoveTo(lx, ly).LineTo(wall, z.Bottom()).Stroke()
		return
	}
	cx, ground := z.X+z.W/2, z.Bottom()
	d.BeginPath().MoveTo(lx, ly).LineTo(cx, ground).Stroke()
	// The triangle closes in on its spot as the windup runs out.
	k := 1 - 0.5*float32(sg.Age)/float32(max(sg.Windup, 1))
	r := z.W / 2 * k
	d.SetStrokeColor(colSignal).SetLineWidth(outline)
	d.BeginPath().MoveTo(cx, ground-r*1.6).LineTo(cx-r, ground-4).LineTo(cx+r, ground-4).ClosePath().Stroke()
}

// drawLaser draws a laser of the surveyor: the scan as a bright band along the ground with a hot front, or the triangulation's beam falling from the sky.
func drawLaser(d *core.Drawing, h sim.Hazard) {
	b := h.Box
	d.Save()
	defer d.Restore()
	d.SetAlpha(0.55)
	d.SetFillColor(colLaser).FillRect(b.X, b.Y, b.W, b.H)
	d.SetAlpha(1)
	d.SetStrokeColor(colFlash).SetLineWidth(outline * 2)
	if h.VX != 0 {
		front := b.Right()
		if h.VX < 0 {
			front = b.X
		}
		d.BeginPath().MoveTo(front, b.Y).LineTo(front, b.Bottom()).Stroke()
		return
	}
	cx := b.X + b.W/2
	d.BeginPath().MoveTo(cx, b.Y).LineTo(cx, b.Bottom()).Stroke()
}

// drawPillar draws a salt pillar: a white column, cracked once a laser has hit it.
func drawPillar(d *core.Drawing, p sim.Pillar) {
	b := p.Box
	d.SetFillColor(colSalt).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(b.X+b.W*0.1, b.Bottom()).LineTo(b.X+b.W*0.2, b.Y).LineTo(b.Right()-b.W*0.2, b.Y).LineTo(b.Right()-b.W*0.1, b.Bottom()).ClosePath().Fill().Stroke()
	if p.Health >= p.MaxHealth {
		return
	}
	d.BeginPath().MoveTo(b.X+b.W*0.3, b.Y+b.H*0.15).LineTo(b.X+b.W*0.6, b.Y+b.H*0.45).LineTo(b.X+b.W*0.35, b.Y+b.H*0.7).Stroke()
}
