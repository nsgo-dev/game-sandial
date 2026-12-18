package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// grade is the time-of-day palette of art/style/README.md: it takes a neutral color c to (l + (c − l) × sat) × mul + add, with l its luminance.
//
// The world is drawn in neutral colors, images and flat fills alike, and the grade is laid over the finished world as full-screen blends, so one grade costs three fills however much is drawn under it.
type grade struct {
	mul, add [3]float32
	sat      float32
}

// neutral leaves every color as painted.
var neutral = grade{mul: [3]float32{1, 1, 1}, sat: 1}

func gradeOf(s content.PaletteStop) grade {
	m, a := s.Multiply.RGB(), s.Add.RGB()
	return grade{
		mul: [3]float32{float32(m[0]), float32(m[1]), float32(m[2])},
		add: [3]float32{float32(a[0]), float32(a[1]), float32(a[2])},
		sat: float32(s.Saturation),
	}
}

// gradeGray is the source of the desaturating blend; the saturation blend takes only its saturation, which is none.
var gradeGray = core.RGB(0x808080)

// apply grades what the canvas holds within w × h: the saturation blend with a gray mixes each pixel toward its luminance by 1 − sat, then a multiply and an additive fill tint it. The blend weighs luminance 0.3, 0.59 and 0.11 where the cards use Rec. 709, and cannot raise saturation, so a stop above 1 draws at 1.
func (g grade) apply(d *core.Drawing, w, h float32) {
	d.Save()
	if g.sat < 1 {
		d.SetComposite(core.CompositeSaturation).SetAlpha(1-max(g.sat, 0)).SetFillColor(gradeGray).FillRect(0, 0, w, h)
		d.SetAlpha(1)
	}
	if g.mul != [3]float32{1, 1, 1} {
		d.SetComposite(core.CompositeMultiply).SetFillColor(rgbOf(g.mul)).FillRect(0, 0, w, h)
	}
	if g.add != [3]float32{} {
		d.SetComposite(core.CompositeLighter).SetFillColor(rgbOf(g.add)).FillRect(0, 0, w, h)
	}
	d.Restore()
}

// rgbOf returns the opaque color of channels from 0 to 1.
func rgbOf(c [3]float32) core.Color {
	var out uint32
	for _, v := range c {
		out = out<<8 | uint32(min(max(v, 0), 1)*255+0.5)
	}
	return core.RGB(out)
}

// lerp blends from g to h by t from 0 to 1.
func (g grade) lerp(h grade, t float32) grade {
	for i := range 3 {
		g.mul[i] = g.mul[i]*(1-t) + h.mul[i]*t
		g.add[i] = g.add[i]*(1-t) + h.add[i]*t
	}
	g.sat = g.sat*(1-t) + h.sat*t
	return g
}

// palettes holds each zone's stops by zone id, built once from the content.
type palettes map[string][]grade

func newPalettes(c *content.Content) palettes {
	p := palettes{}
	for _, z := range c.Zones {
		for _, s := range c.Palette(z.ID) {
			p[z.ID] = append(p[z.ID], gradeOf(s))
		}
	}
	return p
}

// at returns the grade of zone at day from 0, its first stop, to 1, its last, blending between the two stops around it.
func (p palettes) at(zone string, day float32) grade {
	stops := p[zone]
	switch len(stops) {
	case 0:
		return neutral
	case 1:
		return stops[0]
	}
	pos := min(max(day, 0), 1) * float32(len(stops)-1)
	i := min(int(pos), len(stops)-2)
	return stops[i].lerp(stops[i+1], pos-float32(i))
}

// dayOf returns how far room at of route is through the rooms of its zone, from 0 in its first room to 1 in its last before the rest passage, so a zone's day passes as its rooms are cleared.
func dayOf(route []sim.Stop, at int) float32 {
	in := func(i int) bool { return route[i].Zone == route[at].Zone && route[i].Kind != sim.RoomPassage }
	first, last := at, at
	for first > 0 && in(first-1) {
		first--
	}
	for last < len(route)-1 && in(last+1) {
		last++
	}
	if last == first {
		return 0
	}
	return float32(at-first) / float32(last-first)
}

// gradeOfRun returns the grade of where run's hero is: in the sundial's arena, that of its hour.
func (p palettes) gradeOfRun(run *sim.Run) grade {
	if b, ok := run.Boss(); ok && b.Behavior == content.BossSundial {
		return sundialGrade(run.Content(), b)
	}
	rw, _ := run.Size()
	x, _ := run.Hero().Box.Center()
	across := min(max(x/rw, 0), 1)
	if loc := run.Location(); loc.Kind == sim.RoomPassage && loc.Zone+1 < len(run.Content().Zones) {
		// A rest passage's grade moves from its zone's dusk to the next zone's dawn as the hero walks through.
		return p.at(run.Zone().ID, 1).lerp(p.at(run.Content().Zones[loc.Zone+1].ID, 0), across)
	}
	day := dayOf(run.Route(), run.Location().Room)
	if run.Level() != nil {
		// A level's day passes as the hero crosses it, toward the boss's room.
		next := dayOf(run.Route(), run.Location().Room+1)
		day += (next - day) * across
	}
	return p.at(run.Zone().ID, day)
}
