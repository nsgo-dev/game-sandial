package main

import (
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The placeholder colors of the sundial: the stone of its dial and platforms, the pale light it pours down and the violet of the old civilization's figures.
var (
	colDial   = core.RGB(0xc8bfa8)
	colLight  = core.RGB(0xfff1c2)
	colFigure = core.RGB(0x6c6488)
)

const (
	// hourBlend is how many steps the screen takes to pass from one hour's grade to the next.
	hourBlend = sim.StepRate
	// figureTime is how many steps the old civilization's figures show at the edges of the arena when an hour begins.
	figureTime = 3 * sim.StepRate
)

// sundialHazard reports whether a hazard of source is one of the sundial's, its shadow aside.
func sundialHazard(source string) bool {
	return strings.HasPrefix(source, "giant_sundial/") && !shade(source)
}

// shade reports whether a hazard of source is the sundial's shadow.
func shade(source string) bool { return strings.HasSuffix(source, "/"+sim.Shade) }

// sundialGrade returns the grade of the sundial's hour, blending in from the hour before as it begins.
func sundialGrade(c *content.Content, b sim.Boss) grade {
	row := c.Boss(b.ID)
	at := func(h sim.Hour) grade {
		if row == nil || int(h) >= len(row.Grades) {
			return neutral
		}
		if s := c.PaletteStop(row.Grades[h]); s != nil {
			return gradeOf(*s)
		}
		return neutral
	}
	g := at(b.Hour)
	if b.Hour > sim.HourDawn && b.HourAge < hourBlend {
		return at(b.Hour-1).lerp(g, float32(b.HourAge)/hourBlend)
	}
	return g
}

// drawSundial draws the sundial: its shadow on the ground, a pedestal under the dial face whose marks glow while they wind up, the face outlined by the signal while it winds up, the gnomon leaning to the hour or standing upright at noon, the platforms its dial turns, and the old civilization's figures fading in and out at the edges as an hour begins.
func drawSundial(d *core.Drawing, run *sim.Run, b sim.Boss, sg *sim.Signal, g grade) {
	for _, h := range run.Hazards() {
		if shade(h.Source) {
			z := h.Box
			d.Save()
			d.SetAlpha(0.35)
			d.SetFillColor(g.of(colInk)).FillRect(z.X, z.Y, z.W, z.H)
			d.SetAlpha(0.6)
			d.FillRect(z.X, z.Bottom()-12, z.W, 12)
			d.Restore()
		}
	}
	drawFigures(d, run, b, g)
	t, e := b.Frame, b.Emitter
	cx, cy := e.X+e.W/2, e.Y+e.H/2
	rad := e.W / 2
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colTower)).BeginPath().
		MoveTo(cx-t.W*0.3, t.Bottom()).LineTo(cx-t.W*0.16, cy).LineTo(cx+t.W*0.16, cy).LineTo(cx+t.W*0.3, t.Bottom()).
		ClosePath().Fill().Stroke()
	line, width := signalOutline(sg, g)
	d.SetStrokeColor(line).SetLineWidth(width)
	d.SetFillColor(g.of(colDial)).BeginPath().Ellipse(cx, cy, rad, rad).Fill().Stroke()
	// The hour marks round the rim, and the heart's dark socket in the middle.
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath()
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		c, s := float32(math.Cos(a)), float32(math.Sin(a))
		d.MoveTo(cx+c*rad*0.78, cy+s*rad*0.78).LineTo(cx+c*rad*0.94, cy+s*rad*0.94)
	}
	d.Stroke()
	d.SetFillColor(g.of(colDoor)).BeginPath().Ellipse(cx, cy, b.Core.W*0.6, b.Core.H*0.6).Fill().Stroke()
	drawGnomon(d, b, cx, cy, t.Y, rad, g)
	d.SetFillColor(g.of(colDial)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	for _, p := range b.Platforms {
		d.BeginPath().RoundRect(p.X, p.Y, p.W, p.H+8, 6).Fill().Stroke()
	}
}

// drawGnomon draws the gnomon from the middle of the dial: upright at noon, leaning back toward the wall it sweeps from at dawn and dusk, and lying flat while it sweeps along the ground.
func drawGnomon(d *core.Drawing, b sim.Boss, cx, cy, top, rad float32, g grade) {
	length := cy - top
	angle := float32(-math.Pi / 2)
	switch {
	case b.Move == content.MoveGnomon && b.Phase == sim.EnemyAttack:
		angle = 0
		length = rad * 0.9
	case b.Hour == sim.HourDawn:
		angle = -math.Pi * 0.72
	case b.Hour == sim.HourDusk:
		angle = -math.Pi * 0.28
	}
	c, s := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	// A blade tapering to its tip, wide at the hinge.
	w := rad * 0.1
	tx, ty := cx+c*length, cy+s*length
	d.SetFillColor(g.of(colBell)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath().MoveTo(cx-s*w, cy+c*w).LineTo(tx, ty).LineTo(cx+s*w, cy-c*w).ClosePath().Fill().Stroke()
	d.BeginPath().Ellipse(cx, cy, w*1.2, w*1.2).Fill().Stroke()
}

// drawFigures draws, for a moment as each hour begins, faint figures of the old civilization at the arena's edges, keeping the hour they were stopped in: setting out at dawn, standing at the market at noon and watching the sun go down at dusk. They are decoration and take no part in the fight.
func drawFigures(d *core.Drawing, run *sim.Run, b sim.Boss, g grade) {
	if b.HourAge >= figureTime {
		return
	}
	k := float32(b.HourAge) / figureTime
	alpha := 0.45 * min(k*4, 1, (1-k)*3)
	rw, _ := run.Size()
	floor := b.Frame.Bottom()
	d.Save()
	d.SetAlpha(alpha)
	d.SetFillColor(g.of(colFigure)).SetStrokeColor(g.of(colFigure)).SetLineWidth(outline * 1.5)
	for i, x := range []float32{150, 260, rw - 260, rw - 150} {
		f := float32(1)
		if x > rw/2 {
			f = -1
		}
		drawFigure(d, x, floor, f, b.Hour, i)
	}
	d.Restore()
}

// drawFigure draws one figure standing on floor at x, facing f, in the pose of hour.
func drawFigure(d *core.Drawing, x, floor, f float32, hour sim.Hour, i int) {
	h := float32(150 + 12*(i%2))
	head := floor - h
	d.BeginPath().Ellipse(x, head+14, 13, 15).Fill()
	switch hour {
	case sim.HourDawn:
		// Setting out: a stride, a tool over the shoulder.
		d.BeginPath().MoveTo(x, head+30).LineTo(x+f*6, floor-60).LineTo(x+f*24, floor).MoveTo(x+f*6, floor-60).LineTo(x-f*16, floor).Stroke()
		d.BeginPath().MoveTo(x-f*22, head+20).LineTo(x+f*30, head+52).Stroke()
	case sim.HourNoon:
		// At the market: standing straight, a basket held out.
		d.BeginPath().MoveTo(x, head+30).LineTo(x, floor-60).LineTo(x-10, floor).MoveTo(x, floor-60).LineTo(x+10, floor).Stroke()
		d.BeginPath().MoveTo(x, head+50).LineTo(x+f*28, head+66).Stroke()
		d.BeginPath().RoundRect(x+f*28-14, head+62, 28, 20, 4).Fill()
	default:
		// Watching the sun go down: seated, a hand raised to the light.
		d.BeginPath().MoveTo(x, head+30).LineTo(x, floor-40).LineTo(x+f*34, floor-40).LineTo(x+f*34, floor).Stroke()
		d.BeginPath().MoveTo(x, head+46).LineTo(x+f*26, head+20).Stroke()
	}
}

// drawSundialHeart draws the dial's heart over its hurtbox, translated to the middle of its bottom: a cut gem in a bronze ring, glowing as the weak point while it is down, open to hits.
func drawSundialHeart(d *core.Drawing, e sim.Enemy, w, h float32, fill func(core.Color) core.Color, g grade) {
	d.SetFillColor(fill(g.of(colBell))).BeginPath().Ellipse(0, -h/2, w/2, h/2).Fill().Stroke()
	gem := g.of(colDoor)
	if !e.Aloft {
		gem = g.of(colSignal)
	}
	d.SetFillColor(fill(gem)).BeginPath().
		MoveTo(0, -h*0.85).LineTo(w*0.3, -h/2).LineTo(0, -h*0.15).LineTo(-w*0.3, -h/2).ClosePath().Fill().Stroke()
}

// drawSundialHazard draws the gnomon sweeping along the ground, a pillar of light, or a bullet of the marks.
func drawSundialHazard(d *core.Drawing, h sim.Hazard, g grade) {
	b := h.Box
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	switch {
	case h.VY != 0:
		cx, cy := b.X+b.W/2, b.Y+b.H/2
		d.SetFillColor(g.of(colBell)).BeginPath().
			MoveTo(cx, b.Y).LineTo(b.Right(), cy).LineTo(cx, b.Bottom()).LineTo(b.X, cy).ClosePath().Fill().Stroke()
	case h.VX != 0:
		// The gnomon's tip leads, its blade trailing back along the ground.
		f := float32(1)
		front := b.Right()
		if h.VX < 0 {
			f, front = -1, b.X
		}
		d.SetFillColor(g.of(colBell)).BeginPath().
			MoveTo(front, b.Bottom()-b.H*0.3).LineTo(front-f*b.W*3, b.Y).LineTo(front-f*b.W*3, b.Bottom()).ClosePath().Fill().Stroke()
	default:
		d.Save()
		d.SetAlpha(0.8)
		d.SetFillColor(g.of(colLight)).BeginPath().Rect(b.X, b.Y, b.W, b.H).Fill()
		d.SetFillColor(core.RGB(0xffffff)).FillRect(b.X+b.W*0.3, b.Y, b.W*0.4, b.H)
		d.Restore()
	}
}

// drawHeld draws a clock face round a hero that stopped time holds, its hand standing still.
func drawHeld(d *core.Drawing, h sim.Hero, g grade) {
	if !h.Held {
		return
	}
	cx, cy := h.Box.Center()
	r := max(h.Box.W, h.Box.H) * 0.75
	d.Save()
	d.SetAlpha(0.8)
	d.SetStrokeColor(g.of(colFigure)).SetLineWidth(outline * 1.5)
	d.BeginPath().Ellipse(cx, cy, r, r).Stroke()
	d.BeginPath().MoveTo(cx, cy).LineTo(cx, cy-r*0.8).MoveTo(cx, cy).LineTo(cx+r*0.5, cy).Stroke()
	d.Restore()
}

// stopZone reports whether sg is the sundial's stop of time, whose zone is the whole arena.
func stopZone(sg sim.Signal) bool { return strings.HasSuffix(sg.Source, "/"+content.MoveStop) }

// drawStopSignal rings the dial face with widening circles while time is about to stop, instead of hatching the whole arena.
func drawStopSignal(d *core.Drawing, sg sim.Signal, g grade) {
	e := sg.Attacker
	cx, cy := e.X+e.W/2, e.Y+e.H/2
	k := float32(sg.Age) / float32(max(sg.Windup, 1))
	d.Save()
	d.SetStrokeColor(g.of(colSignal)).SetLineWidth(outline * 1.5)
	for i := range 3 {
		r := e.W/2 + (sg.Zone.W/2)*mod(k+float32(i)/3, 1)
		d.SetAlpha(0.3 + 0.5*k)
		d.BeginPath().Ellipse(cx, cy, r, r).Stroke()
	}
	d.Restore()
}

// finale reports whether run ended by beating the sundial, which clears it.
func finale(run *sim.Run) bool {
	b, ok := run.Boss()
	return ok && b.Behavior == content.BossSundial && b.Beaten
}

// drawEnding draws the placeholder ending over the cleared run until the ending's text is written: the gnomon's shadow passing dusk for the first time, and the press that starts a new run.
func drawEnding(d *core.Drawing, size core.Size) {
	vw, vh := float32(size.Width), float32(size.Height)
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	lines := []string{"晷针的影子第一次移过黄昏", "时间重新流动了", "（结局文案待写）", "按攻击或跳跃开始新的一局"}
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(lines[0], vw/2, vh*0.38, titleFont)
	d.FillText(lines[1], vw/2, vh*0.38+64, titleFont)
	d.FillText(lines[2], vw/2, vh*0.38+140, hudFont)
	d.FillText(lines[3], vw/2, vh*0.38+200, hudFont)
}
