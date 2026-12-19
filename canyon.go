package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The placeholder colors of the canyon city: rope, the city's armor plate and the canyon's birds and worms.
var (
	colRope    = core.RGB(0x7a6a52)
	colPlate   = core.RGB(0x8b8f96)
	colVulture = core.RGB(0x4f4740)
	colWorm    = core.RGB(0xb79a86)
)

// drawCanyon draws the room's rope bridges, plank walks slung between two ropes, and its hanging baskets: a cable down each side of the shaft and the basket riding between them.
func drawCanyon(d *core.Drawing, run *sim.Run) {
	room := run.Room()
	t := float32(room.TileSize)
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	for y, row := range room.Rows() {
		for x := 0; x < len(row); x++ {
			if row[x] != content.GlyphBridge {
				continue
			}
			end := x
			for end+1 < len(row) && row[end+1] == content.GlyphBridge {
				end++
			}
			x0, x1, top := float32(x)*t, float32(end+1)*t, float32(y)*t
			// The planks sag a little toward the middle.
			sag := min(t*0.3, (x1-x0)*0.04)
			d.SetFillColor(colWood).BeginPath().
				MoveTo(x0, top).QuadTo((x0+x1)/2, top+2*sag, x1, top).
				LineTo(x1, top+t/5).QuadTo((x0+x1)/2, top+t/5+2*sag, x0, top+t/5).ClosePath().Fill().Stroke()
			d.SetStrokeColor(colRope).BeginPath().MoveTo(x0, top-t*0.6).QuadTo((x0+x1)/2, top-t*0.6+2*sag, x1, top-t*0.6).Stroke()
			for px := x0 + t/2; px < x1; px += t {
				d.BeginPath().MoveTo(px, top-t*0.55).LineTo(px, top).Stroke()
			}
			d.SetStrokeColor(colInk)
			x = end
		}
	}
	for _, b := range run.Baskets() {
		s, k := b.Shaft, b.Box
		d.SetStrokeColor(colRope).BeginPath().
			MoveTo(s.X+t*0.15, s.Y-t).LineTo(s.X+t*0.15, k.Y-t).
			MoveTo(s.Right()-t*0.15, s.Y-t).LineTo(s.Right()-t*0.15, k.Y-t).Stroke()
		d.SetStrokeColor(colInk)
		// The basket: a floor, low sides and a hoop where the cables meet.
		d.SetFillColor(colWood).BeginPath().Rect(k.X, k.Y, k.W, k.H).Fill().Stroke()
		d.BeginPath().MoveTo(k.X, k.Y).LineTo(k.X, k.Y-t*0.4).MoveTo(k.Right(), k.Y).LineTo(k.Right(), k.Y-t*0.4).Stroke()
		d.SetStrokeColor(colRope).BeginPath().
			MoveTo(s.X+t*0.15, k.Y-t).LineTo(k.X, k.Y-t*0.4).MoveTo(s.Right()-t*0.15, k.Y-t).LineTo(k.Right(), k.Y-t*0.4).Stroke()
		d.SetStrokeColor(colInk)
	}
}

// drawRopes draws the rope each runaway basket hangs from, across the open air between the walls at its height, before the enemies.
func drawRopes(d *core.Drawing, run *sim.Run) {
	grid := run.Grid()
	tw, _ := grid.TileSize()
	cols, _ := grid.GridSize()
	d.SetStrokeColor(colRope).SetLineWidth(outline)
	for _, e := range run.Enemies() {
		if e.Rope.Empty() {
			continue
		}
		// The rope runs across the open air it hangs in, from wall to wall along its height.
		row := int(e.Rope.Y / tw)
		open := func(c int) bool { return c >= 0 && c < cols && grid.TileFlagsAt(c, row)&physics.TileSolid == 0 }
		c0 := int((e.Rope.X + e.Rope.W/2) / tw)
		c1 := c0
		for open(c0 - 1) {
			c0--
		}
		for open(c1 + 1) {
			c1++
		}
		d.BeginPath().MoveTo(float32(c0)*tw, e.Rope.Y).LineTo(float32(c1+1)*tw, e.Rope.Y).Stroke()
	}
	d.SetStrokeColor(colInk)
}

// drawCanyonEnemy draws a canyon city enemy over its hurtbox, translated to the middle of its feet, and reports whether it knew the behavior.
func drawCanyonEnemy(d *core.Drawing, e sim.Enemy, sg *sim.Signal, fill func(core.Color) core.Color) bool {
	f := float32(e.Facing)
	w, h := e.Box.W, e.Box.H
	switch e.Behavior {
	case content.BehaviorHeavy, content.BehaviorCaptain:
		// A riveted machine of the city's guard on thick legs; the captain wears a crest and holds a tall shield on its front.
		d.SetFillColor(fill(colPlate)).BeginPath().RoundRect(-w*0.45, -h, w*0.9, h*0.65, w*0.1).Fill().Stroke()
		d.BeginPath().Rect(-w*0.35, -h*0.35, w*0.22, h*0.35).Rect(w*0.13, -h*0.35, w*0.22, h*0.35).Fill().Stroke()
		d.SetFillColor(colInk).BeginPath().Rect(f*w*0.12, -h*0.85, f*w*0.22, h*0.08).Fill()
		if e.Behavior == content.BehaviorCaptain {
			d.SetFillColor(fill(colHealth)).BeginPath().MoveTo(-w*0.2, -h).LineTo(0, -h*1.18).LineTo(w*0.2, -h).ClosePath().Fill().Stroke()
			if e.Shielded {
				d.SetFillColor(fill(colRust)).BeginPath().RoundRect(f*w*0.5-w*0.1, -h*0.95, w*0.2, h*0.85, w*0.06).Fill().Stroke()
			}
		} else if sg != nil {
			// It raises its hammer arm through the windup.
			d.BeginPath().MoveTo(f*w*0.4, -h*0.7).LineTo(f*w*0.6, -h*(0.7+0.4*float32(sg.Age)/float32(max(sg.Windup, 1)))).Stroke()
		}
	case content.BehaviorSwoop:
		// A broad-winged vulture with a bare neck, wings folded while it swoops.
		span := float32(0.9)
		if e.Phase == sim.EnemyAttack {
			span = 0.3
		}
		d.SetFillColor(fill(colVulture)).BeginPath().
			MoveTo(-w*span, -h*0.9).LineTo(0, -h*0.45).LineTo(w*span, -h*0.9).LineTo(0, -h*0.65).ClosePath().Fill().Stroke()
		d.BeginPath().Ellipse(0, -h*0.4, w*0.3, h*0.3).Fill().Stroke()
		d.SetFillColor(fill(colWorm)).BeginPath().Ellipse(f*w*0.35, -h*0.55, w*0.12, h*0.15).Fill().Stroke()
	case content.BehaviorWall:
		face := f * w / 2
		if e.Hidden {
			// Inside the wall only cracks in its face show, spreading through the windup.
			n := float32(0.3)
			if sg != nil {
				n += 0.7 * float32(sg.Age) / float32(max(sg.Windup, 1))
			}
			d.SetStrokeColor(colInk).BeginPath().
				MoveTo(face, -h*(0.5+n)).LineTo(face+f*8, -h*0.5).LineTo(face, -h*(0.5-n)).Stroke()
			return true
		}
		// A segmented worm reaching out of the wall, jaws open toward where it burst.
		d.SetFillColor(fill(colWorm)).BeginPath().RoundRect(-w/2, -h, w, h, h/2).Fill().Stroke()
		d.BeginPath()
		for i := 1; i < 4; i++ {
			x := -w/2 + w*float32(i)/4
			d.MoveTo(x, -h).LineTo(x, 0)
		}
		d.Stroke()
		d.SetFillColor(colInk).BeginPath().MoveTo(f*w/2, -h*0.5).LineTo(f*w*0.35, -h*0.85).LineTo(f*w*0.35, -h*0.15).ClosePath().Fill()
	case content.BehaviorRam:
		// A basket torn loose from its winch, its rope up to the cable; once cut it tumbles.
		if e.Cut {
			d.Rotate(0.4)
		} else if !e.Rope.Empty() {
			d.SetStrokeColor(colRope).BeginPath().MoveTo(0, -h).LineTo(0, -h-e.Rope.H).Stroke()
		}
		line, width := signalOutline(sg)
		d.SetStrokeColor(line).SetLineWidth(width)
		d.SetFillColor(fill(colWood)).BeginPath().
			MoveTo(-w/2, -h*0.6).LineTo(w/2, -h*0.6).LineTo(w*0.4, 0).LineTo(-w*0.4, 0).ClosePath().Fill().Stroke()
		d.BeginPath().MoveTo(-w/2, -h*0.6).LineTo(0, -h).LineTo(w/2, -h*0.6).Stroke()
	default:
		return false
	}
	return true
}
