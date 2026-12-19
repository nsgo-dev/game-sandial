// Package camera is the view onto a run: how much of the world it shows and how it follows the hero, shared by the game's drawing and the bots' eyes so both see the same part of the world.
package camera

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Zoom returns how many canvas points a game point covers on a canvas of w by h points, from content's camera: the view shows at least its width and height of the world, or the compact ones on a compact screen.
func Zoom(c *content.Camera, w, h float32, compact bool) float32 {
	vw, vh := c.Width, c.Height
	if compact {
		vw, vh = c.CompactWidth, c.CompactHeight
	}
	return min(w/vw, h/vh)
}

// Camera follows the hero of a run: it looks ahead the way the hero travels and holds still vertically while a jump stays inside its dead zone. It moves only as the run steps, so drawing it any number of times between steps shows the same view.
type Camera struct {
	cfg  *content.Camera
	w, h float32
	// fx, fy is the focus the view centers on before its lead, and lead how far ahead of the hero it looks now.
	fx, fy, lead float32
	// steps is the step of the run the camera last followed, and room and hero the room it was in and where the hero stood, a change of which cuts to the hero instead of panning.
	steps int
	room  sim.Location
	hx    float32
	hy    float32
	ready bool
	// lift drops the focus below the hero and floor lets the view pass below the room's bottom, in game points, while touch controls stand over the world.
	lift, floor float32
}

// New returns a camera of content's camera showing w by h game points.
func New(c *content.Camera, w, h float32) *Camera {
	return &Camera{cfg: c, w: w, h: h}
}

// Resize makes the view w by h game points.
func (c *Camera) Resize(w, h float32) { c.w, c.h = w, h }

// Lift biases the view for touch controls standing over the bottom of the world: the focus drops lift game points below the hero, so the hero stands higher, and the view may pass floor game points below the room's bottom, so the ground stays above the controls. Zero for both leaves the view unbiased.
func (c *Camera) Lift(lift, floor float32) { c.lift, c.floor = lift, floor }

// cutDistance is how far the hero must move in one step for the camera to cut to it, as when a room is entered or a run starts.
const cutDistance = 200

// Follow moves the camera on by the steps run has played since it last followed it.
func (c *Camera) Follow(run *sim.Run) {
	h := run.Hero()
	cx, cy := h.Box.Center()
	steps, room := run.Steps(), run.Location()
	room.ZoneSteps, room.Segment = 0, 0
	n := steps - c.steps
	if !c.ready || n < 0 || room != c.room || abs(cx-c.hx) > cutDistance || abs(cy-c.hy) > cutDistance {
		c.fx, c.fy, c.lead = cx, cy, float32(h.Facing)*c.cfg.Lead
		c.steps, c.room, c.hx, c.hy, c.ready = steps, room, cx, cy, true
		return
	}
	c.steps, c.hx, c.hy = steps, cx, cy
	if n == 0 {
		return
	}
	dt := float32(n) * float32(sim.StepDuration.Seconds())
	c.lead = toward(c.lead, float32(h.Facing)*c.cfg.Lead, c.cfg.LeadSpeed*dt)
	c.fx = cx
	if h.Grounded {
		c.fy = toward(c.fy, cy, c.cfg.SettleSpeed*dt)
	}
	c.fy = min(max(c.fy, cy-c.cfg.DeadBelow), cy+c.cfg.DeadAbove)
}

// View returns the part of run's room the camera shows: kept inside the room, and centered on a room smaller than the view, the room counting the floor Lift lets the view pass below it. On a level's main path it keeps above the floor, and shows the side paths under it only once the hero is down there.
func (c *Camera) View(run *sim.Run) physics.Box {
	rw, rh := run.Size()
	if h := run.Horizon(); run.Hero().Box.Bottom() <= h+1 {
		rh = h
	}
	axis := func(center, view, room float32) float32 {
		if room <= view {
			return (room - view) / 2
		}
		return max(0, min(center-view/2, room-view))
	}
	return physics.Box{X: axis(c.fx+c.lead, c.w, rw), Y: axis(c.fy+c.lift, c.h, rh+c.floor), W: c.w, H: c.h}
}

func toward(v, target, step float32) float32 {
	if v < target {
		return min(v+step, target)
	}
	return max(v-step, target)
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
