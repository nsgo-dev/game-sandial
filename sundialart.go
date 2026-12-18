package main

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The Great Sundial is assembled from the parts in art/zones/center/boss as its README lays them out, in 4K pixels from the pedestal's middle, y up from the ground.
const sundialZone = centerZone

var sundialParts = []string{
	"pedestal", "dial", "dial-light", "mark", "mark-windup", "mark-bullet",
	"gnomon", "gnomon-windup", "gnomon-broken", "gnomon-sweep", "hands-stop",
	"heart", "heart-open", "platform",
	"figure-dawn-1", "figure-dawn-2", "figure-noon-1", "figure-noon-2", "figure-dusk-1", "figure-dusk-2",
}

const (
	// The twelve marks stand sundialMarkIn out from the dial's middle.
	sundialMarks  = 12
	sundialMarkIn = 330
	// The gnomon leans sundialLean degrees back at dawn and forward at dusk; the stop's hands rise from hanging down to upright over its windup.
	sundialLean = 40
)

// The hinges of the gnomon's looks and of the hands, in their own 4K pixels.
var sundialHinges = map[string][2]float32{
	"gnomon":        {64, 653},
	"gnomon-windup": {272, 653},
	"gnomon-broken": {65, 661},
	"hands-stop":    {62, 539},
}

// sundialPose is what the dial shows: its face, its marks and its gnomon, leaning by lean degrees clockwise from upright, or none while it sweeps the ground, and whether the stop's hands rise over it.
type sundialPose struct {
	dial, marks, gnomon string
	lean                float32
	hands               bool
}

// sundialPoseOf returns the pose of the sundial b, the gnomon away while one of its sweeps runs along the ground.
func sundialPoseOf(b sim.Boss, sweeping bool) sundialPose {
	p := sundialPose{dial: "dial", marks: "mark", gnomon: "gnomon"}
	switch b.Hour {
	case sim.HourDawn:
		p.lean = -sundialLean
	case sim.HourDusk:
		p.lean = sundialLean
	}
	windup := b.Phase == sim.EnemyWindup
	switch {
	case b.Beaten:
		p.gnomon = "gnomon-broken"
	case b.Move == content.MoveGnomon && b.Phase == sim.EnemyAttack && sweeping:
		p.gnomon = ""
	case b.Move == content.MoveGnomon && (windup || b.Phase == sim.EnemyAttack):
		// Between the sweeps of dusk it winds up the next.
		p.gnomon = "gnomon-windup"
	case b.Move == content.MoveLight && windup:
		p.dial, p.lean = "dial-light", 0
	case b.Move == content.MoveMarks && windup:
		p.marks, p.lean = "mark-windup", 0
	case b.Move == content.MoveStop && windup:
		p.hands = true
	}
	return p
}

// drawGreatSundial draws the sundial b assembled from its parts: its shadow, the old civilization's figures as an hour begins, the pedestal, the dial face, ringed by the dial's signal while the light, the marks or the stop winds up, its marks, the hands rising for the stop, the gnomon at the hour's lean, ringed by the heart's signal while its sweep winds up, and the platforms the dial turns. The heart is drawn as the boss's body, over the gnomon's knob. It reports whether the art is there to draw it.
func (z *zoneAnim) drawGreatSundial(d *core.Drawing, run *sim.Run, b sim.Boss, signals []sim.Signal) bool {
	t := z.atlas(sundialZone, partBoss)
	if t == nil {
		return false
	}
	const k = 0.5
	frame := func(name string) (w, h float32) {
		fr := t.atlas.Frames[name+".png"]
		return fr.Width / t.density, fr.Height / t.density
	}
	draw := func(name string, x, y, px, py float32, facing int, sg *sim.Signal) {
		z.drawSprite(d, t, t.atlas.Frames[name+".png"], x, y, px, py, facing, sg, false)
	}
	drawShade(d, run)
	z.drawSundialFigures(d, run, b, t)
	dialSg, heartSg := signalOf(signals, b.Emitter), signalOf(signals, b.Core)
	sweeping := false
	for _, h := range run.Hazards() {
		sweeping = sweeping || h.VX != 0 && sundialHazard(h.Source)
	}
	pose := sundialPoseOf(b, sweeping)
	px, ground := b.Frame.X+b.Frame.W/2, b.Frame.Bottom()
	cx, cy := b.Emitter.X+b.Emitter.W/2, b.Emitter.Y+b.Emitter.H/2

	w, h := frame("pedestal")
	draw("pedestal", px, ground, w/2, h, 1, nil)
	w, h = frame(pose.dial)
	draw(pose.dial, cx, cy, w/2, h/2, 1, dialSg)
	w, h = frame(pose.marks)
	var marksSg *sim.Signal
	if pose.marks != "mark" {
		marksSg = dialSg
	}
	for i := range sundialMarks {
		d.Save()
		d.Translate(cx, cy).Rotate(float32(i) * 2 * math.Pi / sundialMarks)
		draw(pose.marks, 0, -sundialMarkIn*k, w/2, h, 1, marksSg)
		d.Restore()
	}
	if pose.hands {
		// The hands swing up from hanging down as the stop winds up.
		s := min(float32(b.Age)/float32(max(stopWindup(run, b), 1)), 1)
		hinge := sundialHinges["hands-stop"]
		d.Save()
		d.Translate(cx, cy).Rotate(math.Pi * (1 - s) * (1 - s))
		draw("hands-stop", 0, 0, hinge[0]*k, hinge[1]*k, 1, dialSg)
		d.Restore()
	}
	if pose.gnomon != "" {
		var sg *sim.Signal
		if pose.gnomon == "gnomon-windup" {
			sg = heartSg
		}
		hinge := sundialHinges[pose.gnomon]
		d.Save()
		d.Translate(cx, cy).Rotate(pose.lean * math.Pi / 180)
		draw(pose.gnomon, 0, 0, hinge[0]*k, hinge[1]*k, 1, sg)
		d.Restore()
	}
	w, _ = frame("platform")
	for _, p := range b.Platforms {
		draw("platform", p.X+p.W/2, p.Y, w/2, 0, 1, nil)
	}
	return true
}

// stopWindup returns how many steps the sundial's stop of time winds up for.
func stopWindup(run *sim.Run, b sim.Boss) int {
	if row := run.Content().Boss(b.ID); row != nil {
		return int(row.StopWindup.Seconds()*sim.StepRate + 0.5)
	}
	return sim.StepRate
}

// drawSundialFigures draws, for a moment as each hour begins, the old civilization's two figures of the hour at each edge of the arena, facing in, faint and fading in and out.
func (z *zoneAnim) drawSundialFigures(d *core.Drawing, run *sim.Run, b sim.Boss, t *atlasTier) {
	if b.HourAge >= figureTime {
		return
	}
	k := float32(b.HourAge) / figureTime
	rw, _ := run.Size()
	floor := b.Frame.Bottom()
	d.Save()
	d.SetAlpha(0.45 * min(k*4, 1, (1-k)*3))
	for i, x := range []float32{150, 260, rw - 260, rw - 150} {
		f := 1
		if x > rw/2 {
			f = -1
		}
		fr := t.atlas.Frames["figure-"+b.Hour.String()+"-"+string(rune('1'+i%2))+".png"]
		z.drawSprite(d, t, fr, x, floor, fr.Width/t.density/2, fr.Height/t.density, f, nil, false)
	}
	d.Restore()
}

// drawSundialHeart draws the dial's heart e: shut in the dial's socket while it is out of reach, fallen open on the ground with its gem the weak point while it is down; ringed by sg while the sweep winds up and brightened when hit.
func (z *zoneAnim) drawSundialHeart(d *core.Drawing, e sim.Enemy, sg *sim.Signal) {
	t := z.atlas(sundialZone, partBoss)
	flash := e.SinceHit >= 0 && e.SinceHit < 4
	b := e.Box
	if e.Aloft {
		fr := t.atlas.Frames["heart.png"]
		z.drawSprite(d, t, fr, b.X+b.W/2, b.Y+b.H/2, fr.Width/t.density/2, fr.Height/t.density/2, 1, sg, flash)
		return
	}
	fr := t.atlas.Frames["heart-open.png"]
	z.drawSprite(d, t, fr, b.X+b.W/2, b.Bottom(), fr.Width/t.density/2, fr.Height/t.density, 1, sg, flash)
}

// drawSundialHazardArt draws the gnomon sweeping along the ground, tip first, or a shard of the marks turned the way it flies, and reports false for what is drawn by code, the pillars of light, or where the art is missing.
func (z *zoneAnim) drawSundialHazardArt(d *core.Drawing, h sim.Hazard) bool {
	t := z.atlas(sundialZone, partBoss)
	if t == nil {
		return false
	}
	b := h.Box
	switch {
	case h.VY != 0:
		fr := t.atlas.Frames["mark-bullet.png"]
		d.Save()
		d.Translate(b.X+b.W/2, b.Y+b.H/2).Rotate(turn(h.VX, h.VY) + math.Pi/2)
		z.drawSprite(d, t, fr, 0, 0, fr.Width/t.density/2, fr.Height/t.density/2, 1, nil, false)
		d.Restore()
	case h.VX != 0:
		fr := t.atlas.Frames["gnomon-sweep.png"]
		f, front := 1, b.Right()
		if h.VX < 0 {
			f, front = -1, b.X
		}
		z.drawSprite(d, t, fr, front, b.Bottom(), fr.Width/t.density, fr.Height/t.density, f, nil, false)
	default:
		return false
	}
	return true
}
