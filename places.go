package main

import (
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// drawPlaces draws the places of run's level in code-drawn placeholders: each altar, shop, camp and side path's end standing on its floor, dimmed once used, and over each side path's mouth what lies at its end once a relic reveals it.
func drawPlaces(d *core.Drawing, run *sim.Run) {
	places := run.Places()
	if len(places) == 0 {
		return
	}
	t := tileOf(run)
	for _, p := range places {
		x, ground := p.Box.X+p.Box.W/2, p.Box.Bottom()
		art := placeArt(run, p)
		if p.Used && p.Kind != sim.PlaceChest {
			d.SetAlpha(0.45)
		}
		if !drawRoomProp(d, art, x, ground) {
			switch p.Kind {
			case sim.PlaceAltar:
				drawAltar(d, x, ground, t, p.Used)
			case sim.PlaceShop:
				drawStall(d, x, ground, t)
			case sim.PlaceCamp:
				drawCampfire(d, x, ground, t)
			case sim.PlaceChest:
				drawChestProp(d, x, ground, t)
			case sim.PlaceEvent:
				drawEventProp(d, x, ground, t)
			case sim.PlaceTimedDoor:
				drawExit(d, p.Box, !p.Shut && !p.Used)
			}
		}
		d.SetAlpha(1)
		if p.Side && p.Revealed && !p.Used {
			label := tr("place." + p.Kind.String())
			if p.Sealed {
				label = tr("place.sealed")
			}
			d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
			d.FillText(label, p.Mouth.X+p.Mouth.W/2, p.Mouth.Y-t*1.6, smallFont)
		}
	}
}

// placeArt names the room prop of art/common a place stands as, or "" for an altar, which has none: a chest opens and a timed door's gate rises once used, and a timed door shut by its time stays barred.
func placeArt(run *sim.Run, p sim.Place) string {
	switch p.Kind {
	case sim.PlaceShop:
		return "shop"
	case sim.PlaceCamp:
		return "camp"
	case sim.PlaceChest:
		if p.Used {
			return "chest-open"
		}
		return "chest"
	case sim.PlaceEvent:
		return placeEvent(run.Content(), p.Box.X, tileOf(run))
	case sim.PlaceTimedDoor:
		if !p.Shut && !p.Used {
			return "challenge-gate-open"
		}
		return "challenge-gate"
	}
	return ""
}

// drawAltar draws a relic altar standing at x on ground: a stone plinth with a glowing relic on top until it is taken.
func drawAltar(d *core.Drawing, x, ground, t float32, used bool) {
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colTower).BeginPath().Rect(x-t*0.45, ground-t*1.1, t*0.9, t*1.1).Fill().Stroke()
	d.BeginPath().Rect(x-t*0.6, ground-t*1.3, t*1.2, t*0.25).Fill().Stroke()
	if used {
		return
	}
	d.SetFillColor(colBell).BeginPath().
		MoveTo(x, ground-t*2).LineTo(x+t*0.3, ground-t*1.65).LineTo(x, ground-t*1.35).LineTo(x-t*0.3, ground-t*1.65).
		ClosePath().Fill().Stroke()
}

// drawStall draws a shop's stall standing at x on ground: an awning on two posts over a counter.
func drawStall(d *core.Drawing, x, ground, t float32) {
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colWood)
	d.BeginPath().Rect(x-t*1.1, ground-t*2.2, t*0.15, t*2.2).Fill().Stroke()
	d.BeginPath().Rect(x+t*0.95, ground-t*2.2, t*0.15, t*2.2).Fill().Stroke()
	d.BeginPath().Rect(x-t*0.9, ground-t*0.9, t*1.8, t*0.9).Fill().Stroke()
	d.SetFillColor(colHealth).BeginPath().
		MoveTo(x-t*1.3, ground-t*2).LineTo(x-t*1.1, ground-t*2.6).LineTo(x+t*1.1, ground-t*2.6).LineTo(x+t*1.3, ground-t*2).
		ClosePath().Fill().Stroke()
}

// drawGates draws the shut gates of run's level in view as barred tiles: a tutorial segment's until its lesson is done, and a side path's mouth until a relic opens it.
func drawGates(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) {
	lv := run.Level()
	if lv == nil {
		return
	}
	t := tileOf(run)
	for _, g := range lv.Gates {
		if run.GateOpen(g.Cols[0], g.Rows[0]) {
			continue
		}
		for k := range g.Cols {
			x, y := float32(g.Cols[k])*t, float32(g.Rows[k])*t
			if x+t < camX || x > camX+vw || y+t < camY || y > camY+vh {
				continue
			}
			d.SetFillColor(colDoor).SetStrokeColor(colInk).SetLineWidth(outline)
			d.BeginPath().Rect(x, y, t, t).Fill().Stroke()
			d.SetStrokeColor(colSteel).SetLineWidth(outline * 2).BeginPath()
			if g.Lesson != "" {
				d.MoveTo(x+t/2, y).LineTo(x+t/2, y+t)
			} else {
				d.MoveTo(x, y+t/2).LineTo(x+t, y+t/2)
			}
			d.Stroke()
		}
	}
}
