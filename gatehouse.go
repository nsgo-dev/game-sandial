package main

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
)

// The Floodgate is assembled from the parts in art/zones/canyon_city/boss as its README lays them out, in frame.png's 4K pixels; the head and the fists stand on their boxes in sim/.
const floodgateZone = canyonZone

var floodgateParts = []string{
	"frame", "neck", "head", "head-gates", "head-summon", "head-stuck", "piston",
	"fist-left", "fist-right", "fist-raised-left", "fist-raised-right", "fist-slam-left", "fist-slam-right",
	"gate-edge-left", "gate-edge-right", "gate-panel-left", "gate-panel-right",
}

const (
	// The frame's middle, which stands on the tower's, its shoulder sockets and the top of the neck, from the frame's top left.
	floodgateMid                       = 857
	floodgateSocketX, floodgateSocketY = 256, 444
	floodgateNeck                      = 230
	// The neck repeats every floodgateLink, and the piston every floodgateStroke along its length.
	floodgateLink   = 177
	floodgateStroke = 48
	// floodgateShake is how long the gatehouse shakes as its second phase drops the top ledges, in steps.
	floodgateShake = sim.StepRate / 2
)

// gatePose is what the Floodgate shows: its head and each fist.
type gatePose struct {
	head  string
	fists [2]string
}

// floodgatePose returns the parts the Floodgate b shows for its move: a fist raised over its column while its slam or the clap winds up and flat on the ground once it lands, the head dropped between the arms while stuck, its gates look while they wind up, and its summon look with both fists raised.
func floodgatePose(b sim.Boss) gatePose {
	p := gatePose{head: "head", fists: [2]string{"fist", "fist"}}
	windup := b.Phase == sim.EnemyWindup
	switch {
	case b.Open:
		p.head = "head-stuck"
	case b.Move == content.MoveGates && windup:
		p.head = "head-gates"
	case b.Move == content.MoveSummon && windup:
		p.head = "head-summon"
		p.fists = [2]string{"fist-raised", "fist-raised"}
	}
	for i, a := range b.Arms {
		switch {
		case a.Bottom() >= b.Frame.Bottom()-1:
			p.fists[i] = "fist-slam"
		case windup && (b.Move == content.MoveClap || b.Move == content.MoveSlam && i == b.Arm):
			p.fists[i] = "fist-raised"
		}
	}
	return p
}

// gateAnim shakes the gatehouse as its second phase begins, as presentation only.
type gateAnim struct {
	// phased counts the steps since the second phase began.
	phased int
}

func (a *gateAnim) step(run *sim.Run) {
	a.phased++
	b, ok := run.Boss()
	if !ok || b.Behavior != content.BossFloodgate {
		return
	}
	for _, e := range run.Events() {
		if e.Kind == sim.EventPhase && e.Source == b.ID {
			a.phased = 0
		}
	}
}

// drawFloodgate draws the Floodgate b assembled from its parts: the gatehouse, the pistons from its shoulders to the fists, the neck down to the head, brightened by flash, and the fists, each ringed by its signal while it winds up; and the gates waiting in their walls, ringed by theirs. It reports whether the art is there to draw it.
func (z *zoneAnim) drawFloodgate(d *core.Drawing, b sim.Boss, signals []sim.Signal, flash bool) bool {
	t := z.atlas(floodgateZone, partBoss)
	if t == nil {
		return false
	}
	const k = 0.5
	frame := func(name string) spriteFrame {
		f := t.atlas.Frames[name+".png"]
		return spriteFrame{f, f.Width / t.density, f.Height / t.density}
	}
	// stand draws part name with the middle of its foot at x, y.
	stand := func(name string, x, y float32, sg *sim.Signal, flash bool) {
		f := frame(name)
		z.drawSprite(d, t, f.Frame, x, y, f.w/2, f.h, 1, sg, flash)
	}
	pose := floodgatePose(b)
	mx, ground := b.Frame.X+b.Frame.W/2, b.Frame.Bottom()
	if z.gate.phased < floodgateShake {
		mx += 6 * sway(z.gate.phased)
	}
	gh := frame("frame").h
	top := ground - gh

	stand("frame", mx, ground, nil, false)
	sockets := [2][2]float32{
		{mx + (floodgateSocketX-floodgateMid)*k, top + floodgateSocketY*k},
		{mx - (floodgateSocketX-floodgateMid)*k, top + floodgateSocketY*k},
	}
	sides := [2]string{"-left", "-right"}
	piston := frame("piston")
	for i, a := range b.Arms {
		fist := frame(pose.fists[i] + sides[i])
		fx, fy := a.X+a.W/2, a.Bottom()-fist.h/2
		sx, sy := sockets[i][0], sockets[i][1]
		length := float32(math.Hypot(float64(fx-sx), float64(fy-sy)))
		d.Save()
		// The segment's height runs along the piston and its width across it.
		d.Translate(sx, sy).Rotate(float32(math.Atan2(float64(fy-sy), float64(fx-sx))) - math.Pi/2)
		for y := float32(0); y < length; y += floodgateStroke * k {
			z.drawSprite(d, t, piston.Frame, 0, min(y, length-floodgateStroke*k), piston.w/2, 0, 1, nil, false)
		}
		d.Restore()
	}

	head := frame(pose.head)
	headTop := b.Core.Bottom() - head.h
	neck := frame("neck")
	for y := top + floodgateNeck*k; y < headTop; y += floodgateLink * k {
		z.drawSprite(d, t, neck.Frame, mx, y, neck.w/2, 0, 1, nil, false)
	}
	stand(pose.head, b.Core.X+b.Core.W/2, b.Core.Bottom(), nil, flash)

	for i, a := range b.Arms {
		stand(pose.fists[i]+sides[i], a.X+a.W/2, a.Bottom(), signalOf(signals, a), false)
	}
	// While the gates wind up they wait in their walls, only their posts showing.
	for _, sg := range signals {
		if sg.Source != b.ID+"/"+content.MoveGates {
			continue
		}
		a := sg.Attacker
		side := sides[0]
		if a.X > mx {
			side = sides[1]
		}
		stand("gate-edge"+side, a.X+a.W/2, a.Bottom(), &sg, false)
	}
	return true
}

// drawGateArt draws a closing gate h of the Floodgate: its leaf from its wall to its post, the leaf's sections laid back from the post so they slide out with it. It reports whether the art is there to draw it.
func (z *zoneAnim) drawGateArt(d *core.Drawing, h sim.Hazard) bool {
	t := z.atlas(floodgateZone, partBoss)
	if t == nil {
		return false
	}
	b := h.Box
	side, dir, front := "-left", float32(1), b.Right()
	if h.VX < 0 {
		side, dir, front = "-right", -1, b.X
	}
	panel := t.atlas.Frames["gate-panel"+side+".png"]
	pw, ph := panel.Width/t.density, panel.Height/t.density
	if b.W > 0 {
		d.Save()
		d.BeginPath().Rect(b.X, b.Y-ph, b.W, b.H+ph).Clip()
		wall := front - dir*b.W
		for x := front; dir*(x-wall) > 0; x -= dir * pw {
			z.drawSprite(d, t, panel, x, b.Bottom(), max(dir, 0)*pw, ph, 1, nil, false)
		}
		d.Restore()
	}
	edge := t.atlas.Frames["gate-edge"+side+".png"]
	z.drawSprite(d, t, edge, front, b.Bottom(), edge.Width/t.density/2, edge.Height/t.density, 1, nil, false)
	return true
}

// spriteFrame is a frame of an atlas tier and its size in game points.
type spriteFrame struct {
	sprite.Frame
	w, h float32
}
