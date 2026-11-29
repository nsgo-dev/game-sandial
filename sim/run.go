// Package sim is one run of the game, stepped at a fixed rate from its content and the player's input. It never reads a device, a clock or anything it draws with, so a run replays exactly from its inputs.
package sim

import (
	"time"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/platformer"
	"github.com/oneo-me/game-test-02/content"
)

// StepRate is how many fixed steps a run plays per second.
const StepRate = 60

// StepDuration is the game time of one step.
const StepDuration = time.Second / StepRate

// State is where a run stands.
type State uint8

const (
	// Playing means the hero is still in the room.
	Playing State = iota
	// Cleared means the hero reached the room's exit.
	Cleared
	// Dead means the hero's health ran out, which ends the run.
	Dead
)

// String returns "playing", "cleared" or "dead".
func (s State) String() string {
	switch s {
	case Cleared:
		return "cleared"
	case Dead:
		return "dead"
	}
	return "playing"
}

// Hero is what presentation and bots may see of the hero.
type Hero struct {
	// Box is the hero's collision box in game points.
	Box physics.Box
	// VX and VY are its velocity in game points per second, VY positive down.
	VX, VY float32
	// Grounded reports that it stands on ground or a ledge.
	Grounded bool
	// OnWall is -1 against a wall on its left, 1 on its right and 0 otherwise.
	OnWall int
	// Facing is -1 when it last moved left and 1 when right.
	Facing int
	// Health and MaxHealth are what the health bar shows.
	Health, MaxHealth int
	// Invulnerable reports that a dodge is avoiding hits, and DodgeReady that a dodge would start now.
	Invulnerable, DodgeReady bool
}

// Run is one run: for now, the hero running, jumping and dodging through one placeholder room to its exit.
type Run struct {
	room   *content.Room
	tile   float32
	cols   int
	rows   int
	grid   *physics.Grid
	body   *physics.Body
	ctrl   *platformer.Controller
	exit   physics.Box
	facing int
	steps  int
	state  State
	// jumpHeld is whether jump was held on the step before, to tell a press from a hold.
	jumpHeld bool
	vitals   vitals
	// attacks land on the hero during the next step, after its dodge.
	attacks []Attack
	events  []Event
}

// New starts a run of c.
func New(c *content.Content) (*Run, error) {
	rows := c.Room.Rows()
	r := &Run{
		room:   c.Room,
		tile:   float32(c.Room.TileSize),
		cols:   len(rows[0]),
		rows:   len(rows),
		facing: 1,
		vitals: vitals{
			health:       c.Player.Health,
			maxHealth:    c.Player.Health,
			cooldown:     steps(c.Player.DodgeCooldown),
			invulnerable: steps(c.Player.DodgeInvulnerable),
			perfect:      steps(c.Player.PerfectDodgeWindow),
			dodgeAge:     -1,
		},
	}
	r.grid = physics.NewGrid(r.cols, r.rows, r.tile, r.tile)
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case content.GlyphGround:
				r.grid.Set(x, y, physics.TileSolid)
			case content.GlyphLedge:
				r.grid.Set(x, y, physics.TileOneWay)
			}
		}
	}
	ex, ey, _ := c.Room.Find(content.GlyphExit)
	r.exit = physics.Box{X: float32(ex) * r.tile, Y: float32(ey-1) * r.tile, W: r.tile, H: 2 * r.tile}

	sx, sy, _ := c.Room.Find(content.GlyphStart)
	w, h := float32(c.Player.Width), float32(c.Player.Height)
	r.body = physics.NewBoxBody(float32(sx)*r.tile+(r.tile-w)/2, float32(sy+1)*r.tile-h, w, h)
	ctrl, err := platformer.NewController(physics.NewCharacterBody(r.body), c.Movement)
	if err != nil {
		return nil, err
	}
	r.ctrl = ctrl
	return r, nil
}

// Step advances the run by one fixed step with in. A cleared or lost run no longer moves.
func (r *Run) Step(in Input) {
	r.steps++
	r.events = r.events[:0]
	pressed := in.Jump && !r.jumpHeld
	r.jumpHeld = in.Jump
	if r.state != Playing {
		return
	}
	r.events = r.vitals.step(in.Dodge, r.events)
	r.ctrl.Step(platformer.Input{Move: in.MoveX, JumpPressed: pressed, JumpHeld: in.Jump}, r.grid, nil, nil, StepDuration)
	switch {
	case in.MoveX < -0.1:
		r.facing = -1
	case in.MoveX > 0.1:
		r.facing = 1
	}
	for _, a := range r.attacks {
		r.events = r.vitals.hit(a, r.events)
	}
	r.attacks = r.attacks[:0]
	switch {
	case r.vitals.health <= 0:
		r.state = Dead
	case overlaps(r.body.Bounds(), r.exit):
		r.state = Cleared
	}
}

// strike queues a to land on the hero during the next step, after that step's dodge input; enemies strike through it.
func (r *Run) strike(a Attack) { r.attacks = append(r.attacks, a) }

// Events returns what happened to the hero during the last step. The slice is reused by the next step.
func (r *Run) Events() []Event { return r.events }

func overlaps(a, b physics.Box) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

// Hero returns what can be seen of the hero.
func (r *Run) Hero() Hero {
	h := Hero{
		Box: r.body.Bounds(), VX: r.body.VX, VY: r.body.VY, Grounded: r.body.Grounded, Facing: r.facing,
		Health: r.vitals.health, MaxHealth: r.vitals.maxHealth,
		Invulnerable: r.vitals.invulnerableNow(), DodgeReady: r.vitals.dodgeReady(),
	}
	switch {
	case r.body.OnLeftWall:
		h.OnWall = -1
	case r.body.OnRightWall:
		h.OnWall = 1
	}
	return h
}

// Room returns the room being played.
func (r *Run) Room() *content.Room { return r.room }

// Grid returns the room's collision tiles, for bots to probe.
func (r *Run) Grid() physics.TileGrid { return r.grid }

// Size returns the room's width and height in game points.
func (r *Run) Size() (w, h float32) { return float32(r.cols) * r.tile, float32(r.rows) * r.tile }

// Exit returns the box the hero must touch to clear the room.
func (r *Run) Exit() physics.Box { return r.exit }

// State returns where the run stands.
func (r *Run) State() State { return r.state }

// Steps returns how many steps the run has played.
func (r *Run) Steps() int { return r.steps }
