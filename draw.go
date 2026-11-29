package main

import (
	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The placeholder art is drawn by code in the clean-line style docs/art-assets.md sets: neutral flat fills inside one outline width, so the time-of-day palette can tint it later.
const outline float32 = 4

var (
	colInk    = core.RGB(0x14161c)
	colSky    = core.RGB(0xd8d4c8)
	colFar    = core.RGB(0xbdb6a6)
	colNear   = core.RGB(0xa39b8a)
	colGround = core.RGB(0x8d8474)
	colLedge  = core.RGB(0xb4a58a)
	colDoor   = core.RGB(0x3a3d46)
	colCloak  = core.RGB(0xe9e4d6)
	colScarf  = core.RGB(0x6f7686)
	colHealth = core.RGB(0xb5543c)
)

// camera returns the top left of the view of size onto run: following the hero, kept inside the room, and centered on a room smaller than the view.
func camera(run *sim.Run, size core.Size) (x, y float32) {
	vw, vh := float32(size.Width), float32(size.Height)
	rw, rh := run.Size()
	cx, cy := run.Hero().Box.Center()
	axis := func(center, view, room float32) float32 {
		if room <= view {
			return (room - view) / 2
		}
		return max(0, min(center-view/2, room-view))
	}
	return axis(cx, vw, rw), axis(cy, vh, rh)
}

// drawRun draws run on the virtual canvas of size.
func drawRun(d *core.Drawing, run *sim.Run, size core.Size) {
	vw, vh := float32(size.Width), float32(size.Height)
	camX, camY := camera(run, size)

	d.SetFillColor(colSky).FillRect(0, 0, vw, vh)
	drawDunes(d, vw, vh, camX*0.2, vh*0.55, 260, colFar)
	drawDunes(d, vw, vh, camX*0.5, vh*0.72, 180, colNear)

	d.Save()
	d.Translate(-camX, -camY)
	drawTiles(d, run, camX, camY, vw, vh)
	drawExit(d, run.Exit())
	drawHero(d, run.Hero())
	d.Restore()
	drawHealth(d, run.Hero())
}

// drawHealth draws the health bar in the top left corner.
func drawHealth(d *core.Drawing, h sim.Hero) {
	const x, y, w, ht = 48, 40, 360, 28
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().Rect(x, y, w, ht).Fill()
	if h.MaxHealth > 0 && h.Health > 0 {
		d.SetFillColor(colHealth).FillRect(x, y, w*float32(h.Health)/float32(h.MaxHealth), ht)
	}
	d.BeginPath().Rect(x, y, w, ht).Stroke()
}

// drawDunes draws a row of outlined dunes across the screen, scrolled by scroll for parallax.
func drawDunes(d *core.Drawing, width, height, scroll, top, radius float32, c core.Color) {
	span := radius * 2.4
	start := -mod(scroll, span) - span
	d.SetFillColor(c).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath()
	d.MoveTo(start, height+outline)
	for x := start; x < width+span; x += span {
		d.QuadTo(x+span/2, top-radius*0.4, x+span, top)
	}
	d.LineTo(width+span, height+outline).ClosePath()
	d.Fill().Stroke()
}

func mod(a, b float32) float32 {
	r := a - float32(int(a/b))*b
	if r < 0 {
		r += b
	}
	return r
}

// drawTiles draws the room's tiles in view: ground filled, with an outline only along the edges open to the air, and ledges as outlined planks.
func drawTiles(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) {
	room := run.Room()
	rows := room.Rows()
	t := float32(room.TileSize)
	at := func(c, r int) byte {
		if r < 0 || r >= len(rows) || c < 0 || c >= len(rows[r]) {
			return content.GlyphGround
		}
		return rows[r][c]
	}
	c0, c1 := max(int(camX/t)-1, 0), min(int((camX+vw)/t)+1, len(rows[0])-1)
	r0, r1 := max(int(camY/t)-1, 0), min(int((camY+vh)/t)+1, len(rows)-1)

	d.SetFillColor(colGround)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if at(c, r) == content.GlyphGround {
				// Overlap neighbours by a hair so no seam shows between tiles.
				d.FillRect(float32(c)*t, float32(r)*t, t+0.5, t+0.5)
			}
		}
	}
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath()
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if at(c, r) != content.GlyphGround {
				continue
			}
			x, y := float32(c)*t, float32(r)*t
			if at(c, r-1) != content.GlyphGround {
				d.MoveTo(x, y).LineTo(x+t, y)
			}
			if at(c, r+1) != content.GlyphGround {
				d.MoveTo(x, y+t).LineTo(x+t, y+t)
			}
			if at(c-1, r) != content.GlyphGround {
				d.MoveTo(x, y).LineTo(x, y+t)
			}
			if at(c+1, r) != content.GlyphGround {
				d.MoveTo(x+t, y).LineTo(x+t, y+t)
			}
		}
	}
	d.Stroke()

	// Each run of ledge tiles is one plank.
	d.SetFillColor(colLedge)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if at(c, r) != content.GlyphLedge || (c > c0 && at(c-1, r) == content.GlyphLedge) {
				continue
			}
			end := c
			for end+1 <= c1 && at(end+1, r) == content.GlyphLedge {
				end++
			}
			d.BeginPath().Rect(float32(c)*t, float32(r)*t, float32(end-c+1)*t, t/4).Fill().Stroke()
		}
	}
}

// drawExit draws the exit as a dark doorway with an outlined arch.
func drawExit(d *core.Drawing, b physics.Box) {
	r := b.W / 2
	d.SetFillColor(colDoor).SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().
		MoveTo(b.X, b.Bottom()).LineTo(b.X, b.Y+r).
		QuadTo(b.X, b.Y, b.X+r, b.Y).QuadTo(b.Right(), b.Y, b.Right(), b.Y+r).
		LineTo(b.Right(), b.Bottom()).ClosePath().Fill().Stroke()
}

// drawHero draws the placeholder hero over its collision box: a cloaked body, a hooded head and a scarf trailing behind it, faded while a dodge makes it invulnerable.
func drawHero(d *core.Drawing, h sim.Hero) {
	if h.Invulnerable {
		d.Save()
		d.SetAlpha(0.45)
		defer d.Restore()
	}
	b := h.Box
	f := float32(h.Facing)
	cx := b.X + b.W/2
	head := b.W * 0.42
	headY := b.Y + head
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	// The scarf streams behind, higher when moving fast.
	lift := min(abs(h.VX)/400, 1) * head * 0.8
	d.SetFillColor(colScarf).BeginPath().
		MoveTo(cx, headY+head*0.6).LineTo(cx-f*b.W*0.9, headY+head*0.9-lift).LineTo(cx-f*b.W*0.8, headY+head*1.5-lift).LineTo(cx, headY+head*1.2).
		ClosePath().Fill().Stroke()
	d.SetFillColor(colCloak).BeginPath().RoundRect(b.X, headY+head*0.4, b.W, b.H-head*1.4, b.W*0.3).Fill().Stroke()
	d.BeginPath().Ellipse(cx, headY, head, head).Fill().Stroke()
	// The eye shows where the hero faces.
	d.SetFillColor(colInk).BeginPath().Ellipse(cx+f*head*0.45, headY, head*0.18, head*0.24).Fill()
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
