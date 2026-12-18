package main

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The Surveyor is assembled from the parts in art/zones/salt_flats/boss as its README lays them out, in 4K pixels from the middle of its frame's foot, y up.
const surveyorZone = "salt_flats"

var surveyorParts = []string{
	"hub", "hub-aim", "head", "head-scan", "head-kneel", "emitter", "emitter-charge", "emitter-triangulate", "leg-upper", "leg-lower", "foot",
}

const (
	// The hub's middle hinge, where it stands; the side hinges lie surveyorHingeLeft and surveyorHingeRight from it, and the cable leaves surveyorCable below it.
	surveyorHubX, surveyorHubY             = 229, 310
	surveyorHingeLeft, surveyorHingeRight  = -176, 175
	surveyorCable                          = 31
	surveyorCableWidth                     = 18
	surveyorHingeStand, surveyorHingeKneel = 1240, 760
	// A strut's hinge sits surveyorStrutX across its top, surveyorUpperY and surveyorLowerY down, and its other end its length below.
	surveyorStrutX                       = 35
	surveyorUpperY, surveyorLowerY       = 35, 33
	surveyorUpper, surveyorLower         = 560, 640
	surveyorFootX, surveyorFootY         = 111, 14
	surveyorAnkleX, surveyorAnkleY       = 420, 95
	surveyorLugX, surveyorLugY           = 173, 6
	surveyorLugAbove                     = 213
	surveyorSocket                       = 191
	surveyorEmitterX, surveyorEmitterY   = 88, 6
	surveyorHeadStand, surveyorHeadKneel = 760, 58
	// The tripod kneels in surveyorDrop steps and stands back up in surveyorRise.
	surveyorDrop = 8
	surveyorRise = 24
)

// tripodPose is what the Surveyor shows: its hub, head and emitter.
type tripodPose struct {
	hub, head, emitter string
}

// surveyorPose returns the parts the Surveyor b shows for its move: the scan's open slot and charged lens, the triangulation's telescope sighting down and prongs out, both through the laser they fire, and the open head while it kneels.
func surveyorPose(b sim.Boss) tripodPose {
	firing := b.Phase == sim.EnemyWindup || b.Phase == sim.EnemyAttack
	switch {
	case b.Open:
		return tripodPose{"hub", "head-kneel", "emitter"}
	case b.Move == content.MoveScan && firing:
		return tripodPose{"hub", "head-scan", "emitter-charge"}
	case b.Move == content.MoveTriangulate && firing:
		return tripodPose{"hub-aim", "head", "emitter-triangulate"}
	}
	return tripodPose{"hub", "head", "emitter"}
}

// tripodAnim lowers the Surveyor to its knees and raises it, as presentation only.
type tripodAnim struct {
	// open is whether it knelt on the last step, and moved the steps since it last knelt or stood; stepped says it follows the fight.
	open    bool
	moved   int
	stepped bool
}

func (a *tripodAnim) step(run *sim.Run) {
	b, ok := run.Boss()
	if !ok || b.Behavior != content.BossSurveyor {
		return
	}
	a.stepped = true
	if b.Open != a.open {
		a.open, a.moved = b.Open, 0
	} else {
		a.moved++
	}
}

// kneel returns how far down the tripod is, from 0 standing to 1 on its knees.
func (a *tripodAnim) kneel(open bool) float32 {
	if !a.stepped {
		if open {
			return 1
		}
		return 0
	}
	if a.open {
		return min(float32(a.moved)/surveyorDrop, 1)
	}
	s := 1 - min(float32(a.moved)/surveyorRise, 1)
	return s * s
}

// knee returns where a leg from hip to ankle bends, both in game points, its struts upper and lower long, bowing out to the side of bow: the two circles' meeting point, or along the line, both struts stretched alike, when the ankle is out of reach.
func knee(hx, hy, ax, ay, upper, lower float32, bow int) (kx, ky, stretch float32) {
	vx, vy := ax-hx, ay-hy
	d := float32(math.Hypot(float64(vx), float64(vy)))
	if d >= upper+lower || d == 0 {
		s := max(d/(upper+lower), 1)
		return hx + vx*upper/(upper+lower), hy + vy*upper/(upper+lower), s
	}
	a := (d*d + upper*upper - lower*lower) / (2 * d)
	h := float32(math.Sqrt(float64(max(upper*upper-a*a, 0))))
	px, py := -vy/d, vx/d
	if px*float32(bow) < 0 {
		px, py = -px, -py
	}
	return hx + vx*a/d + px*h, hy + vy*a/d + py*h, 1
}

// drawSurveyor draws the Surveyor b assembled from its parts: the middle leg reaching for its foot, ringed by footSg while the stomp winds up, the cable, the head brightened by flash and the emitter ringed by lensSg while a laser winds up, the side legs and the hub, sighting toward the spot it marks. It reports whether the art is there to draw it.
func (z *zoneAnim) drawSurveyor(d *core.Drawing, b sim.Boss, lensSg, footSg *sim.Signal, flash bool) bool {
	t := z.atlas(surveyorZone, partBoss)
	if t == nil {
		return false
	}
	const k = 0.5
	mx, ground := b.Frame.X+b.Frame.W/2, b.Frame.Bottom()
	at := func(x, y float32) (float32, float32) { return mx + x*k, ground - y*k }
	draw := func(name string, x, y, px, py float32, facing int, sg *sim.Signal, flash bool) {
		z.drawSprite(d, t, t.atlas.Frames[name+".png"], x, y, px*k, py*k, facing, sg, flash)
	}
	pose := surveyorPose(b)
	s := z.tripod.kneel(b.Open)
	hinge := surveyorHingeStand + (surveyorHingeKneel-surveyorHingeStand)*s
	head := surveyorHeadStand + (surveyorHeadKneel-surveyorHeadStand)*s
	facing := 1
	if lensSg != nil && lensSg.Zone.X+lensSg.Zone.W/2 < mx {
		facing = -1
	}

	// strut draws a strut from its hinge at x0, y0 to its other end at x1, y1.
	strut := func(name string, hingeY, x0, y0, x1, y1, stretch float32) {
		d.Save()
		d.Translate(x0, y0).Rotate(float32(math.Atan2(float64(x0-x1), float64(y1-y0)))).Scale(1, stretch)
		draw(name, 0, 0, surveyorStrutX, hingeY, 1, nil, false)
		d.Restore()
	}
	leg := func(hingeX, ax, ay float32, bow int, sg *sim.Signal) {
		hx, hy := at(hingeX, hinge)
		kx, ky, stretch := knee(hx, hy, ax, ay, surveyorUpper*k, surveyorLower*k, bow)
		draw("foot", ax, ay, surveyorFootX, surveyorFootY, 1, sg, false)
		strut("leg-lower", surveyorLowerY, kx, ky, ax, ay, stretch)
		strut("leg-upper", surveyorUpperY, hx, hy, kx, ky, stretch)
	}

	// The middle leg stands its foot where sim/ has it, raised over the stomp's spot while it winds up.
	leg(0, b.Foot.X+b.Foot.W/2, b.Foot.Bottom()-surveyorAnkleY*k, 1, footSg)
	_, hubY := at(0, hinge)
	lugX, lugY := at(0, head+surveyorLugAbove)
	d.SetStrokeColor(colInk).SetLineWidth(surveyorCableWidth * k)
	d.BeginPath().MoveTo(mx, hubY+surveyorCable*k).LineTo(lugX, lugY+surveyorLugY*k).Stroke()
	draw(pose.emitter, lugX, lugY+surveyorSocket*k, surveyorEmitterX, surveyorEmitterY, facing, lensSg, false)
	draw(pose.head, lugX, lugY, surveyorLugX, surveyorLugY, facing, nil, flash)
	lx, ly := at(-surveyorAnkleX, surveyorAnkleY)
	leg(surveyorHingeLeft, lx, ly, -1, nil)
	rx, ry := at(surveyorAnkleX, surveyorAnkleY)
	leg(surveyorHingeRight, rx, ry, 1, nil)
	draw(pose.hub, mx, hubY, surveyorHubX, surveyorHubY, facing, nil, false)
	return true
}
