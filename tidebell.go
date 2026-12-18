package main

import (
	"math"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The Tide Bell is assembled from the parts in art/zones/coast/boss as its README lays them out, in tower.png's 4K pixels.
const tideBellZone = "coast"

var tideBellParts = []string{
	"tower", "lamp", "lamp-backflow", "bell", "bell-strike", "bell-echo", "bell-sunk", "chain", "hammer-bracket", "hammer-arm",
}

const (
	// tideBellFoot is the tower's foot line and tideBellMid its middle, which stand on the boss's frame.
	tideBellFoot = 1523
	tideBellMid  = 238
	// The bell's yoke hangs from tideBellYoke on a chain from tideBellChain, a segment every tideBellLink.
	tideBellYoke  = 460
	tideBellChain = 310
	tideBellLink  = 48
	// The bracket's top left, and the wheel the arm turns on, its hub at tideBellHubX, tideBellHubY in hammer-arm.png.
	tideBellBracketX, tideBellBracketY = 306, 714
	tideBellWheelX, tideBellWheelY     = 452, 850
	tideBellHubX, tideBellHubY         = 19, 43
	// The arm's angles in degrees, clockwise from pointing right.
	tideBellArmIdle   = 90
	tideBellArmStrike = -15
	tideBellArmHit    = -118
	tideBellArmEcho   = 30
	// tideBellHitSteps is how long the arm stays on the bell after each strike; the arm swings tideBellSwing degrees a step, and onto the bell tideBellSlam.
	tideBellHitSteps = 8
	tideBellSwing    = 9
	tideBellSlam     = 45
	// The bell drops into the arch in tideBellDrop steps and is hauled back up in tideBellHaul.
	tideBellDrop = 10
	tideBellHaul = 30
)

// bellPose is what the Tide Bell shows: its lamp, its bell and its arm's angle.
type bellPose struct {
	lamp, bell string
	arm        float32
}

// tideBellPose returns the pose of the Tide Bell b from its move, and the arm on the bell for a few steps after each strike, which the shockwaves it sends tell.
func tideBellPose(b sim.Boss, hazards []sim.Hazard) bellPose {
	p := bellPose{lamp: "lamp", bell: "bell", arm: tideBellArmIdle}
	switch {
	case b.Open:
		p.bell = "bell-sunk"
	case b.Move == content.MoveStrike && b.Phase == sim.EnemyWindup:
		p.bell, p.arm = "bell-strike", tideBellArmStrike
	case (b.Move == content.MoveEcho || b.Move == content.MovePeal) && (b.Phase == sim.EnemyWindup || b.Phase == sim.EnemyAttack):
		// Between the echo's or the peal's strikes it rings on, the arm cocked for the next.
		p.bell, p.arm = "bell-echo", tideBellArmEcho
	case b.Move == content.MoveBackflow && (b.Phase == sim.EnemyWindup || b.Phase == sim.EnemyAttack):
		p.lamp = "lamp-backflow"
	}
	for _, h := range hazards {
		if h.VX != 0 && h.Age < tideBellHitSteps && strings.HasPrefix(h.Source, b.ID+"/") {
			p.arm = tideBellArmHit
			if !b.Open {
				p.bell = "bell"
			}
		}
	}
	return p
}

// bellAnim swings the Tide Bell's arm toward its pose and drops and hauls its bell, as presentation only.
type bellAnim struct {
	arm float32
	// open is whether the bell lay sunk on the last step, and moved the steps since it last dropped or rose; stepped says the arm follows the fight.
	open    bool
	moved   int
	stepped bool
}

func (a *bellAnim) step(run *sim.Run) {
	b, ok := run.Boss()
	if !ok || b.Behavior != content.BossTideBell {
		return
	}
	a.stepped = true
	if b.Open != a.open {
		a.open, a.moved = b.Open, 0
	} else {
		a.moved++
	}
	to := tideBellPose(b, run.Hazards()).arm
	speed := float32(tideBellSwing)
	if to == tideBellArmHit {
		speed = tideBellSlam
	}
	switch {
	case a.arm < to:
		a.arm = min(a.arm+speed, to)
	case a.arm > to:
		a.arm = max(a.arm-speed, to)
	}
}

// drawTideBell draws the Tide Bell b assembled on its frame: the lighthouse, its lamp ringed by lampSg while the backflow winds up, the chain and the bell ringed by bellSg while a strike or the echo winds up and brightened by flash, and the hammer. It reports whether the art is there to draw it.
func (z *zoneAnim) drawTideBell(d *core.Drawing, b sim.Boss, hazards []sim.Hazard, lampSg, bellSg *sim.Signal, flash bool) bool {
	t := z.atlas(tideBellZone, partBoss)
	if t == nil {
		return false
	}
	const k = 0.5
	ox := b.Frame.X + b.Frame.W/2 - tideBellMid*k
	oy := b.Frame.Bottom() - tideBellFoot*k
	at := func(x, y float32) (float32, float32) { return ox + x*k, oy + y*k }
	draw := func(name string, x, y, px, py float32, sg *sim.Signal, flash bool) {
		z.drawSprite(d, t, t.atlas.Frames[name+".png"], x, y, px*k, py*k, 1, sg, flash)
	}
	pose := tideBellPose(b, hazards)
	arm := pose.arm
	if z.bell.stepped {
		arm = z.bell.arm
	}

	x, y := at(0, 0)
	draw("tower", x, y, 0, 0, nil, false)
	draw(pose.lamp, x, y, 0, 0, lampSg, false)

	// The bell hangs from its yoke, or stands sunk on the foot line, dropping and rising between the two.
	sunkTop := float32(tideBellFoot) - t.atlas.Frames["bell-sunk.png"].Height/t.density*2
	top := float32(tideBellYoke)
	switch {
	case b.Open && z.bell.open && z.bell.moved < tideBellDrop:
		s := float32(z.bell.moved) / tideBellDrop
		top += (sunkTop - top) * s * s
		pose.bell = "bell"
	case b.Open:
		top = sunkTop
	case !z.bell.open && z.bell.moved < tideBellHaul && z.bell.moved > 0:
		s := 1 - float32(z.bell.moved)/tideBellHaul
		top += (sunkTop - top) * s * s
	}
	cx, _ := at(tideBellMid, 0)
	for link := float32(tideBellChain); link < top+tideBellLink/2; link += tideBellLink {
		_, ly := at(0, link)
		draw("chain", cx, ly, 14, 0, nil, false)
	}
	_, by := at(0, top)
	switch pose.bell {
	case "bell-sunk":
		w := t.atlas.Frames["bell-sunk.png"].Width / t.density * 2
		draw(pose.bell, cx, by, w/2, 0, bellSg, flash)
	case "bell-strike":
		draw(pose.bell, cx, by, 240, 2, bellSg, flash)
	default:
		draw(pose.bell, cx, by, 154, 2, bellSg, flash)
	}

	bx, byy := at(tideBellBracketX, tideBellBracketY)
	draw("hammer-bracket", bx, byy, 0, 0, nil, false)
	hx, hy := at(tideBellWheelX, tideBellWheelY)
	d.Save()
	d.Translate(hx, hy).Rotate(arm * math.Pi / 180)
	draw("hammer-arm", 0, 0, tideBellHubX, tideBellHubY, nil, false)
	d.Restore()
	return true
}
