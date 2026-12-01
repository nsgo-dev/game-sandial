package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// grade is the time-of-day palette of art/style/README.md: it takes a neutral color c to (l + (c − l) × sat) × mul + add, with l its Rec. 709 luminance.
//
// The placeholder art is flat fills, and the grade is affine in c, so grading each fill as it is set looks the same as grading the finished screen, blending included, at no cost to the GPU. Art drawn from images will need the screen graded instead.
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

// of returns c graded, keeping its alpha.
func (g grade) of(c core.Color) core.Color {
	r, gr, b, a := c.Components()
	in := [3]float32{float32(r), float32(gr), float32(b)}
	l := 0.2126*in[0] + 0.7152*in[1] + 0.0722*in[2]
	var out uint32
	for i, v := range in {
		v = (l+(v-l)*g.sat)*g.mul[i] + g.add[i]
		out = out<<8 | uint32(min(max(v, 0), 1)*255+0.5)
	}
	return core.RGBA(out, float32(a))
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

// dayOf returns how far room at of route is through the rooms of its zone, from 0 in its first room to 1 in its last, so a zone's day passes as its rooms are cleared.
func dayOf(route []sim.Stop, at int) float32 {
	first, last := at, at
	for first > 0 && route[first-1].Zone == route[at].Zone {
		first--
	}
	for last < len(route)-1 && route[last+1].Zone == route[at].Zone {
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
	return p.at(run.Zone().ID, dayOf(run.Route(), run.Location().Room))
}
