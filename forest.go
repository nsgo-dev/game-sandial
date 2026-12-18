package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The placeholder colors of the rust forest: the wreck its trees stand of, the vines over them, the spore caps and their fog.
var (
	colWreck = core.RGB(0x7d6658)
	colVine  = core.RGB(0x5f6b52)
	colSpore = core.RGB(0xc2b49a)
	colFog   = core.RGB(0x8e9670)
)

// drawForest draws the room's wreck trees, riveted plate standing like trunks, and its vines, each column of them one hanging strand with leaves.
func drawForest(d *core.Drawing, run *sim.Run) {
	rows := run.Room().Rows()
	t := float32(run.Room().TileSize)
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	for x := range len(rows[0]) {
		for y := 0; y < len(rows); y++ {
			gl := rows[y][x]
			if gl != content.GlyphWreck && gl != content.GlyphVine {
				continue
			}
			end := y
			for end+1 < len(rows) && rows[end+1][x] == gl {
				end++
			}
			x0, top, bottom := float32(x)*t, float32(y)*t, float32(end+1)*t
			if gl == content.GlyphWreck {
				if y > 0 && rows[y-1][x] == content.GlyphLedge {
					// The trunk rises into the branch that crowns it.
					top -= t
				}
				// A trunk of plate, wider at its foot, with a seam and rivets up it.
				d.SetFillColor(colWreck).BeginPath().
					MoveTo(x0+t*0.12, top).LineTo(x0+t*0.88, top).LineTo(x0+t, bottom).LineTo(x0, bottom).ClosePath().Fill().Stroke()
				d.BeginPath().MoveTo(x0+t/2, top).LineTo(x0+t/2, bottom).Stroke()
				d.SetFillColor(colInk).BeginPath()
				for ry := top + t/3; ry < bottom; ry += t / 2 {
					d.Ellipse(x0+t*0.3, ry, 3, 3).Ellipse(x0+t*0.7, ry, 3, 3)
				}
				d.Fill()
			} else {
				// A strand swaying from the branch above down to a leaf at its tip.
				cx := x0 + t/2
				d.SetStrokeColor(colVine).BeginPath().MoveTo(cx, top-t*0.1)
				for vy := top; vy < bottom; vy += t / 2 {
					d.QuadTo(cx+t*0.15*float32(int(vy/(t/2))%2*2-1), vy+t/4, cx, vy+t/2)
				}
				d.Stroke()
				d.SetFillColor(colVine).SetStrokeColor(colInk).BeginPath().
					Ellipse(cx+t*0.1, bottom-t*0.1, t*0.12, t*0.07).Fill().Stroke()
			}
			y = end
		}
	}
}

// drawFogs draws the spore fog hanging in the room, thinning as it runs out: from the zone's art where zone has it, else from the common art or code.
func drawFogs(d *core.Drawing, run *sim.Run, zone *zoneAnim) {
	for _, f := range run.Fogs() {
		if zone.drawSporeFog(d, f, run.Steps()) {
			continue
		}
		b := f.Box
		alpha := 0.2 + 0.35*min(1, float32(f.Left)/float32(sim.StepRate))
		if drawFogArt(d, b, alpha+0.2) {
			continue
		}
		d.Save()
		d.SetAlpha(alpha)
		d.SetFillColor(colFog).BeginPath().
			Ellipse(b.X+b.W*0.3, b.Bottom()-b.H*0.35, b.W*0.3, b.H*0.35).
			Ellipse(b.X+b.W*0.7, b.Bottom()-b.H*0.4, b.W*0.3, b.H*0.4).
			Ellipse(b.X+b.W*0.5, b.Bottom()-b.H*0.6, b.W*0.3, b.H*0.4).Fill()
		d.Restore()
	}
}

// drawGrip draws the vines a vine mech holds the hero by.
func drawGrip(d *core.Drawing, run *sim.Run) {
	h := run.Hero()
	if !h.Grabbed {
		return
	}
	hx, hy := h.Box.Center()
	d.SetStrokeColor(colVine).SetLineWidth(outline * 1.5)
	for _, e := range run.Enemies() {
		if !e.Holding {
			continue
		}
		ex, ey := e.Box.Center()
		d.BeginPath().MoveTo(ex, ey).QuadTo((ex+hx)/2, ey-40, hx, hy).
			MoveTo(hx-h.Box.W*0.6, hy-10).LineTo(hx+h.Box.W*0.6, hy+10).
			MoveTo(hx-h.Box.W*0.6, hy+20).LineTo(hx+h.Box.W*0.6, hy+40).Stroke()
	}
}

// drawGripPrompt draws over the held hero, on the view whose top left is camX, camY, the presses of dodge it has made toward breaking free.
func drawGripPrompt(d *core.Drawing, h sim.Hero, camX, camY float32) {
	if !h.Grabbed {
		return
	}
	hx := h.Box.X + h.Box.W/2 - camX
	// One pip for each press needed, filled as the hero struggles.
	const pip, gap = 14, 8
	n := max(h.BreakFree, 1)
	x := hx - float32(n)*(pip+gap)/2 + gap/2
	y := h.Box.Y - camY - 76
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	d.FillText(tr("grip.prompt"), hx, y-24, hudFont)
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	for i := range n {
		c := colCloak
		if i < h.Struggle {
			c = colSignal
		}
		d.SetFillColor(c).BeginPath().Rect(x+float32(i)*(pip+gap), y, pip, pip).Fill().Stroke()
	}
}

// drawForestEnemy draws a rust forest enemy over its hurtbox, translated to the middle of its feet, and reports whether it knew the behavior.
func drawForestEnemy(d *core.Drawing, e sim.Enemy, sg *sim.Signal, fill func(core.Color) core.Color) bool {
	f := float32(e.Facing)
	w, h := e.Box.W, e.Box.H
	wind := float32(0)
	if sg != nil {
		wind = float32(sg.Age) / float32(max(sg.Windup, 1))
	}
	switch e.Behavior {
	case content.BehaviorSwarm:
		// A small beetle of scrap: one shell, a leg either side and a bright eye in front.
		d.SetFillColor(fill(colRust)).BeginPath().
			MoveTo(-w/2, -h*0.2).QuadTo(-w*0.4, -h, f*w*0.1, -h).QuadTo(w/2, -h*0.9, w/2, -h*0.2).ClosePath().
			MoveTo(-w*0.3, -h*0.2).LineTo(-w*0.45, 0).MoveTo(w*0.3, -h*0.2).LineTo(w*0.45, 0).Fill().Stroke()
		d.SetFillColor(colFlash).BeginPath().Ellipse(f*w*0.32, -h*0.55, 4, 4).Fill()
	case content.BehaviorAmbush:
		if e.Hidden {
			// Disguised, a heap of plate like the wreck of the trees; only a slit of an eye gives it away.
			d.SetStrokeColor(colInk).SetFillColor(colWreck).BeginPath().
				MoveTo(-w/2, 0).LineTo(-w*0.35, -h*0.55).LineTo(-w*0.05, -h*0.75).LineTo(w*0.3, -h*0.5).LineTo(w/2, 0).ClosePath().Fill().Stroke()
			d.BeginPath().MoveTo(-w*0.2, -h*0.6).LineTo(w*0.1, -h*0.15).Stroke()
			d.SetFillColor(colInk).BeginPath().Rect(-w*0.08, -h*0.45, w*0.16, 3).Fill()
			return true
		}
		// Risen out of the heap: a hunched machine with a claw thrust forward.
		d.SetFillColor(fill(colWreck)).BeginPath().
			MoveTo(-w/2, 0).LineTo(-w*0.4, -h*0.8).LineTo(w*0.2, -h).LineTo(w*0.45, -h*0.5).LineTo(w*0.3, 0).ClosePath().Fill().Stroke()
		d.BeginPath().MoveTo(f*w*0.3, -h*0.6).LineTo(f*w*(0.6+0.2*wind), -h*0.45).LineTo(f*w*0.45, -h*0.3).Stroke()
		d.SetFillColor(colSignal).BeginPath().Ellipse(f*w*0.2, -h*0.75, 5, 5).Fill()
	case content.BehaviorSpore:
		// A mushroom on a thick stem, its cap swelling as it gathers a puff.
		top := w * (0.5 + 0.15*wind)
		d.SetFillColor(fill(colSack)).BeginPath().Rect(-w*0.15, -h*0.55, w*0.3, h*0.55).Fill().Stroke()
		d.SetFillColor(fill(colSpore)).BeginPath().
			MoveTo(-top, -h*0.5).QuadTo(-top, -h-h*0.2*wind, 0, -h-h*0.2*wind).QuadTo(top, -h-h*0.2*wind, top, -h*0.5).ClosePath().Fill().Stroke()
		d.SetFillColor(colVine).BeginPath().
			Ellipse(-top*0.4, -h*0.75, 5, 5).Ellipse(top*0.35, -h*0.85, 6, 6).Ellipse(0, -h*0.65, 4, 4).Fill()
	case content.BehaviorGrab:
		// An old boxy machine wound in vines, which reach out of its arm through the windup.
		d.SetFillColor(fill(colPlate)).BeginPath().RoundRect(-w*0.4, -h, w*0.8, h*0.7, w*0.08).Fill().Stroke()
		d.BeginPath().Rect(-w*0.3, -h*0.3, w*0.2, h*0.3).Rect(w*0.1, -h*0.3, w*0.2, h*0.3).Fill().Stroke()
		d.SetStrokeColor(colVine).BeginPath().
			MoveTo(-w*0.4, -h*0.9).QuadTo(0, -h*0.6, w*0.4, -h*0.85).
			MoveTo(-w*0.4, -h*0.5).QuadTo(0, -h*0.75, w*0.4, -h*0.45).Stroke()
		reach := w * (0.5 + 0.9*wind)
		if e.Holding {
			reach = w * 0.5
		}
		d.BeginPath().MoveTo(f*w*0.4, -h*0.6).QuadTo(f*(w*0.4+reach)/2+f*w*0.2, -h*0.8, f*(w*0.4+reach), -h*0.5).Stroke()
	case content.BehaviorBrood:
		// A dome of fused wreck, holes in it where the swarm crawls out, glowing deeper through the windup.
		d.SetFillColor(fill(colWreck)).BeginPath().
			MoveTo(-w/2, 0).QuadTo(-w/2, -h, 0, -h).QuadTo(w/2, -h, w/2, 0).ClosePath().Fill().Stroke()
		d.SetFillColor(colInk).BeginPath().
			Ellipse(-w*0.22, -h*0.35, w*0.08, h*0.1).Ellipse(w*0.2, -h*0.4, w*0.08, h*0.1).Ellipse(0, -h*0.7, w*0.07, h*0.09).Fill()
		if wind > 0 {
			d.SetFillColor(colSignal).BeginPath().Ellipse(0, -h*0.7, w*0.07*wind, h*0.09*wind).Fill()
		}
		d.SetStrokeColor(colVine).BeginPath().MoveTo(-w*0.45, -h*0.3).QuadTo(-w*0.2, -h*1.05, w*0.3, -h*0.85).Stroke()
	default:
		return false
	}
	return true
}
