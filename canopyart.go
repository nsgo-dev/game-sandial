package main

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The Canopy is assembled from the parts in art/zones/rust_forest/boss as its README lays them out, each standing on the middle of its bottom at a height in 4K pixels above the ground under the trunk's middle; the crown and the claws stand on their boxes in sim/.
const canopyZone = forestZone

var canopyParts = []string{
	"trunk", "trunk-split", "roots", "roots-windup", "roots-walk-01", "roots-walk-02",
	"canopy", "canopy-sweep", "canopy-scatter", "crown", "crown-droop", "crown-fallen",
	"claw", "claw-windup", "claw-swoop", "claw-broken", "branch", "root-spike-rising", "root-spike",
}

const (
	// The trunk's bottom and the canopy's stand this high above the ground.
	canopyTrunk  = 220
	canopySpread = 900
	// canopyStride is how long the split trunk's roots take each step, and canopyRise how long a root breaks through before it stabs up, in steps.
	canopyStride = 400 * sim.StepRate / 1000
	canopyRise   = 100 * sim.StepRate / 1000
)

// canopyPose is what the Canopy shows: its roots, its trunk and its canopy, none after the split.
type canopyPose struct {
	roots, trunk, canopy string
}

// canopyPoseOf returns the parts the Canopy b shows for its move: the canopy's windup of the sweep or the scatter, the roots dug in for theirs, and after the split its trunk without the canopy, its roots stepping while it walks, walked counting the steps it has.
func canopyPoseOf(b sim.Boss, walking bool, walked int) canopyPose {
	p := canopyPose{roots: "roots", trunk: "trunk", canopy: "canopy"}
	windup := b.Phase == sim.EnemyWindup
	switch {
	case windup && b.Move == content.MoveRoots:
		p.roots = "roots-windup"
	case b.Second && walking:
		p.roots = "roots-walk-01"
		if walked/canopyStride%2 == 1 {
			p.roots = "roots-walk-02"
		}
	}
	switch {
	case b.Second:
		p.trunk, p.canopy = "trunk-split", ""
	case windup && b.Move == content.MoveSweep:
		p.canopy = "canopy-sweep"
	case windup && b.Move == content.MoveScatter:
		p.canopy = "canopy-scatter"
	}
	return p
}

// crownPose returns the crown's look: aloft and shut, drooped open after a sweep, or fallen open once the split's claws are down.
func crownPose(e sim.Enemy, second bool) string {
	switch {
	case e.Aloft:
		return "crown"
	case second:
		return "crown-fallen"
	}
	return "crown-droop"
}

// clawPose returns a claw's look as it rears to swoop, swoops, or flies.
func clawPose(e sim.Enemy) string {
	switch e.Phase {
	case sim.EnemyWindup:
		return "claw-windup"
	case sim.EnemyAttack:
		return "claw-swoop"
	}
	return "claw"
}

// canopyAnim follows the Canopy's trunk as it walks and the claws that fell, as presentation only.
type canopyAnim struct {
	// x is where the trunk's middle stood the step before, walking whether it moved since, and walked the steps it has walked.
	x       float32
	seen    bool
	walking bool
	walked  int
	second  bool
	claws   []fallenClaw
}

// fallenClaw is a beaten claw falling to the ground at vy, then lying there broken.
type fallenClaw struct {
	box    physics.Box
	vy     float32
	facing int
	down   bool
}

func (a *canopyAnim) step(run *sim.Run) {
	for i := range a.claws {
		if c := &a.claws[i]; !c.down {
			c.down = drop(run.Grid(), &c.box, &c.vy)
		}
	}
	b, ok := run.Boss()
	if !ok || b.Behavior != content.BossCanopy {
		a.seen, a.walking = false, false
		return
	}
	x := b.Frame.X + b.Frame.W/2
	a.walking = a.seen && abs(x-a.x) > 0.01
	if a.walking {
		a.walked++
	}
	a.x, a.seen, a.second = x, true, b.Second
}

// fell starts a claw beaten at box falling.
func (a *canopyAnim) fell(box physics.Box, facing int) {
	a.claws = append(a.claws, fallenClaw{box: box, facing: facing})
}

// canopyFrame returns part name of the Canopy's atlas tier t and its size in game points.
func canopyFrame(t *atlasTier, name string) spriteFrame {
	f := t.atlas.Frames[name+".png"]
	return spriteFrame{f, f.Width / t.density, f.Height / t.density}
}

// drawCanopy draws the Canopy b assembled from its parts: its roots, ringed by their signal while they wind up, the trunk on them, the canopy over it, ringed by the scatter's signal, and the claws fallen about it. It reports whether the art is there to draw it.
func (z *zoneAnim) drawCanopy(d *core.Drawing, b sim.Boss, signals []sim.Signal) bool {
	t := z.atlas(canopyZone, partBoss)
	if t == nil {
		return false
	}
	const k = 0.5
	p := canopyPoseOf(b, z.canopy.walking, z.canopy.walked)
	mx, ground := b.Frame.X+b.Frame.W/2, b.Frame.Bottom()
	stand := func(name string, x, y float32, facing int, sg *sim.Signal) {
		f := canopyFrame(t, name)
		z.drawSprite(d, t, f.Frame, x, y, f.w/2, f.h, facing, sg, false)
	}
	stand(p.roots, mx, ground, 1, signalOf(signals, b.Foot))
	stand(p.trunk, mx, ground-canopyTrunk*k, 1, nil)
	if p.canopy != "" {
		stand(p.canopy, mx, ground-canopySpread*k, 1, signalOf(signals, b.Emitter))
	}
	for _, c := range z.canopy.claws {
		stand("claw-broken", c.box.X+c.box.W/2, c.box.Bottom(), c.facing, nil)
	}
	return true
}

// drawCanopyPart draws the Canopy's crown or one of its claws over e's box, ringed by sg while it winds up and brightened when hit, and reports whether the art is there to draw it.
func (z *zoneAnim) drawCanopyPart(d *core.Drawing, e sim.Enemy, sg *sim.Signal) bool {
	t := z.atlas(canopyZone, partBoss)
	if t == nil {
		return false
	}
	flash := e.SinceHit >= 0 && e.SinceHit < 4
	if e.ID == canopyClaw {
		f := canopyFrame(t, clawPose(e))
		x, y := e.Box.Center()
		z.drawSprite(d, t, f.Frame, x, y, f.w/2, f.h/2, e.Facing, sg, flash)
		return true
	}
	f := canopyFrame(t, crownPose(e, z.canopy.second))
	z.drawSprite(d, t, f.Frame, e.Box.X+e.Box.W/2, e.Box.Bottom(), f.w/2, f.h, 1, sg, flash)
	return true
}

// drawCanopyHazardArt draws a root of the Canopy breaking through and stabbing up, or a branch lashing along the ground, its tip at the front of its box. It reports whether the art is there to draw it.
func (z *zoneAnim) drawCanopyHazardArt(d *core.Drawing, h sim.Hazard) bool {
	t := z.atlas(canopyZone, partBoss)
	if t == nil {
		return false
	}
	b := h.Box
	if h.VX == 0 {
		name := "root-spike"
		if h.Age < canopyRise {
			name = "root-spike-rising"
		}
		f := canopyFrame(t, name)
		z.drawSprite(d, t, f.Frame, b.X+b.W/2, b.Bottom(), f.w/2, f.h, 1, nil, false)
		return true
	}
	f := canopyFrame(t, "branch")
	facing, front := 1, b.Right()
	if h.VX < 0 {
		facing, front = -1, b.X
	}
	z.drawSprite(d, t, f.Frame, front, b.Bottom(), f.w, f.h, facing, nil, false)
	return true
}
