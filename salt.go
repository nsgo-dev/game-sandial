package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The placeholder colors of the salt flats: white crust, pale water and the crystal the zone's creatures grow.
var (
	colWater   = core.RGB(0xa9c3cf)
	colCrystal = core.RGB(0xc7d8df)
	colDrone   = core.RGB(0x9aa0aa)
	colShade   = core.RGB(0x5e6b78)
)

// zoneCard is how long the title card of a zone shows after the hero enters it.
const zoneCard = 3 * sim.StepRate

// drawTerrain draws the room's water, a pale pool with a line of sheen, its salt pillars, and its salt crust: white slabs that crack while about to give way and leave a dark pit while open.
func drawTerrain(d *core.Drawing, run *sim.Run, g grade) {
	t := float32(run.Room().TileSize)
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	for _, w := range run.Waters() {
		d.SetFillColor(g.of(colWater)).BeginPath().Rect(w.X, w.Y, w.W, t*0.4).Fill().Stroke()
		d.SetStrokeColor(g.of(colCloak)).BeginPath().MoveTo(w.X+t*0.3, w.Y+t*0.15).LineTo(w.Right()-t*0.3, w.Y+t*0.15).Stroke()
		d.SetStrokeColor(g.of(colInk))
	}
	for _, p := range run.Pillars() {
		drawPillar(d, p, g)
	}
	for _, c := range run.Crusts() {
		b := c.Box
		if c.Gone {
			d.SetFillColor(g.of(colDoor)).BeginPath().Rect(b.X, b.Y, b.W, b.H).Fill().Stroke()
			continue
		}
		d.SetFillColor(g.of(colSalt)).BeginPath().Rect(b.X, b.Y, b.W, b.H).Fill().Stroke()
		if !c.Cracking {
			continue
		}
		// Cracks run from the middle out, and the slab shakes, as its windup runs.
		shake := float32(c.Age%4/2*2-1) * 2
		d.SetStrokeColor(colSignal).BeginPath()
		for i, x := range []float32{0.2, 0.45, 0.7} {
			x = b.X + b.W*x + shake
			d.MoveTo(x, b.Y).LineTo(x+float32(i%2*2-1)*t*0.2, b.Y+b.H*0.6)
		}
		d.Stroke()
		d.SetStrokeColor(g.of(colInk))
	}
}

// drawSaltEnemy draws a salt flats enemy over its hurtbox, translated to the middle of its feet, and reports whether it knew the behavior.
func drawSaltEnemy(d *core.Drawing, e sim.Enemy, sg *sim.Signal, fill func(core.Color) core.Color, g grade) bool {
	f := float32(e.Facing)
	w, h := e.Box.W, e.Box.H
	switch e.Behavior {
	case content.BehaviorCharge:
		// A low lizard with a ridge of salt crystals along its back.
		d.SetFillColor(fill(g.of(colCrystal))).BeginPath()
		for i := range 3 {
			x := -w*0.3 + float32(i)*w*0.25
			d.MoveTo(x, -h*0.6).LineTo(x+w*0.08, -h*1.1).LineTo(x+w*0.16, -h*0.6)
		}
		d.Fill().Stroke()
		d.SetFillColor(fill(g.of(colSalt))).BeginPath().Ellipse(0, -h*0.4, w/2, h*0.38).Fill().Stroke()
		d.BeginPath().MoveTo(-f*w*0.45, -h*0.4).LineTo(-f*w*0.75, -h*0.2).Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(f*w*0.32, -h*0.5, 4, 4).Fill()
	case content.BehaviorShoot:
		// A survey drone: a lens body under two rotors.
		d.SetFillColor(fill(g.of(colDrone))).BeginPath().RoundRect(-w/2, -h*0.7, w, h*0.7, h*0.2).Fill().Stroke()
		d.BeginPath().MoveTo(-w*0.6, -h).LineTo(-w*0.1, -h).MoveTo(w*0.1, -h).LineTo(w*0.6, -h).Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(f*w*0.2, -h*0.35, h*0.15, h*0.15).Fill()
		if sg != nil {
			// The sight line to the ground it will fire at.
			zx, zy := sg.Zone.X+sg.Zone.W/2-e.Box.X-w/2, sg.Zone.Bottom()-e.Box.Bottom()
			d.SetStrokeColor(colSignal).SetLineWidth(outline/2).BeginPath().MoveTo(f*w*0.2, -h*0.35).LineTo(zx, zy).Stroke()
		}
	case content.BehaviorPulse:
		// A pillar of salt with a sentinel's eye near its top.
		d.SetFillColor(fill(g.of(colSalt))).BeginPath().
			MoveTo(-w/2, 0).LineTo(-w*0.4, -h).LineTo(w*0.4, -h).LineTo(w/2, 0).ClosePath().Fill().Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(0, -h*0.8, w*0.12, w*0.12).Fill()
	case content.BehaviorMirror:
		// A figure of the water: faint while the hero stands out of its water, solid while within reach.
		if e.Reflected {
			d.SetAlpha(0.35)
			d.Scale(1, -1)
		}
		d.SetFillColor(fill(g.of(colShade))).BeginPath().
			MoveTo(-w/2, 0).QuadTo(-w*0.5, -h*0.7, 0, -h).QuadTo(w*0.5, -h*0.7, w/2, 0).ClosePath().Fill().Stroke()
		d.SetFillColor(g.of(colCloak)).BeginPath().Ellipse(f*w*0.15, -h*0.75, 5, 5).Fill()
	case content.BehaviorShell:
		// A beast under a dome of salt shell, which shows cracks as it wears and is gone once broken.
		d.SetFillColor(fill(g.of(colShell))).BeginPath().RoundRect(-w/2, -h*0.55, w, h*0.55, h*0.15).Fill().Stroke()
		d.BeginPath().Ellipse(f*w*0.5, -h*0.35, w*0.12, h*0.18).Fill().Stroke()
		if e.Shell > 0 {
			d.SetFillColor(fill(g.of(colSalt))).BeginPath().
				MoveTo(-w*0.45, -h*0.5).QuadTo(-w*0.4, -h*1.05, 0, -h).QuadTo(w*0.4, -h*1.05, w*0.45, -h*0.5).ClosePath().Fill().Stroke()
			if e.MaxShell > 0 && e.Shell*2 < e.MaxShell {
				d.BeginPath().MoveTo(-w*0.1, -h).LineTo(0, -h*0.75).LineTo(-w*0.15, -h*0.6).Stroke()
			}
		}
	default:
		return false
	}
	return true
}

// drawZoneCard draws the name of the zone the hero has just entered across the middle of the screen, fading out.
func drawZoneCard(d *core.Drawing, run *sim.Run, vw, vh float32) {
	age := run.Location().ZoneSteps
	if age >= zoneCard {
		return
	}
	// The HUD follows the world's last Restore, so the card fades by alpha alone.
	d.SetAlpha(min(1, 2*float32(zoneCard-age)/float32(zoneCard)))
	defer d.SetAlpha(1)
	title := core.Font{Size: 72, Weight: core.FontWeightSemibold, Language: "zh-CN"}
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	d.FillText(run.Zone().Name, vw/2, vh*0.32, title)
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().MoveTo(vw/2-200, vh*0.32+60).LineTo(vw/2+200, vh*0.32+60).Stroke()
}

// placeholderBoss reports a boss room whose boss is not built yet, which stands open.
func placeholderBoss(run *sim.Run) bool {
	_, fighting := run.Boss()
	return run.Location().Kind == sim.RoomBoss && !fighting
}
