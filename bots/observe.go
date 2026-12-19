package bots

import (
	"github.com/nsgo-dev/game-sandial/camera"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Observation is what a player sees on screen during one step, and all a bot may decide from: the room's tiles and exit, the hero, and the dummies, enemies, attack signals and boss hazards inside the view. It holds no future spawns, rolls or timers a player cannot see.
type Observation struct {
	Grid physics.TileGrid
	// Exit is the room's exit, which leads on once ExitOpen.
	Exit     physics.Box
	ExitOpen bool
	// View is the part of the room on screen.
	View physics.Box
	Hero sim.Hero
	// Weapon is the weapon held, which the HUD names, and Reach how far it strikes beyond the hero's front, or shoots.
	Weapon *content.Weapon
	Reach  float32
	// AirJumps is how many jumps the hero makes in the air before it lands, as the player knows its hero.
	AirJumps int
	Dummies  []sim.Dummy
	Enemies  []sim.Enemy
	Signals  []sim.Signal
	// Hazards are the shockwaves and sand a boss has set loose in the view.
	Hazards []sim.Hazard
	// Fogs are the spore fog hanging in the view.
	Fogs []sim.Fog
	// Baskets are the room's hanging baskets: every shaft, which the room's layout shows, and the basket's floor while it is in the view, empty otherwise.
	Baskets []sim.Basket
	// Choice is the reward on screen to pick from, or nil while none is; Shop is the shop on screen, or nil while none is open.
	Choice *sim.Choice
	Shop   *sim.Shop
	// Parts is the parts the HUD shows held, and Tags the progress it shows of each tag held, while a choice or shop is open.
	Parts int
	Tags  []sim.TagProgress
	// Lesson is what the prompts of a tutorial segment ask, with what is done ticked off, or nil outside one.
	Lesson *sim.Lesson
	// Stations are the room's stations, which stand in plain sight, and Room the room's place on the route, which the HUD shows.
	Stations []sim.Station
	Room     int
	// Places are the places of a level, which its map shows wherever they stand, and Gates how many of its gates stand open; both are empty in a room.
	Places []sim.Place
	Gates  int
}

// observer builds the Observation of a run each step, reusing its slices; a bot must copy what it keeps.
type observer struct {
	run *sim.Run
	// cam is the game's camera showing a desktop's view, which design.md sets; a phone shows a little less above and below.
	cam    *camera.Camera
	obs    Observation
	choice sim.Choice
	shop   sim.Shop
	lesson sim.Lesson
}

func (o *observer) observe() *Observation {
	r := o.run
	ob := &o.obs
	ob.Grid, ob.Exit, ob.ExitOpen, ob.Hero = r.Grid(), r.Exit(), r.ExitOpen(), r.Hero()
	ob.Stations, ob.Room = r.Stations(), r.Location().Room
	if o.cam == nil {
		c := &r.Content().Camera
		o.cam = camera.New(c, c.Width, c.Height)
	}
	o.cam.Follow(r)
	ob.View = o.cam.View(r)
	ob.Weapon = r.Weapon()
	ob.Reach = float32(ob.Weapon.Reach)
	ob.AirJumps = r.Content().Player.AirJumps
	ob.Choice, ob.Lesson = nil, nil
	ob.Places, ob.Gates = r.Places(), 0
	if lv := r.Level(); lv != nil {
		for _, g := range lv.Gates {
			if r.GateOpen(g.Cols[0], g.Rows[0]) {
				ob.Gates++
			}
		}
	}
	if l, ok := r.Lesson(); ok {
		o.lesson = l
		ob.Lesson = &o.lesson
	}
	if ch, ok := r.Choice(); ok {
		o.choice = ch
		ob.Choice = &o.choice
	}
	ob.Shop, ob.Parts = nil, r.Parts()
	if s, ok := r.Shop(); ok {
		o.shop = s
		ob.Shop = &o.shop
	}
	ob.Tags = nil
	if ob.Choice != nil || ob.Shop != nil {
		ob.Tags = r.Tags()
	}
	ob.Dummies, ob.Enemies, ob.Signals = ob.Dummies[:0], ob.Enemies[:0], ob.Signals[:0]
	for _, d := range r.Dummies() {
		if overlaps(d.Box, ob.View) {
			ob.Dummies = append(ob.Dummies, d)
		}
	}
	for _, e := range r.Enemies() {
		if overlaps(e.Box, ob.View) {
			ob.Enemies = append(ob.Enemies, e)
		}
	}
	for _, s := range r.Signals() {
		if overlaps(s.Attacker, ob.View) || overlaps(s.Zone, ob.View) {
			ob.Signals = append(ob.Signals, s)
		}
	}
	ob.Baskets = ob.Baskets[:0]
	for _, k := range r.Baskets() {
		if !overlaps(k.Box, ob.View) {
			k.Box = physics.Box{}
		}
		ob.Baskets = append(ob.Baskets, k)
	}
	ob.Fogs = ob.Fogs[:0]
	for _, f := range r.Fogs() {
		if overlaps(f.Box, ob.View) {
			ob.Fogs = append(ob.Fogs, f)
		}
	}
	ob.Hazards = ob.Hazards[:0]
	for _, h := range r.Hazards() {
		if overlaps(h.Box, ob.View) {
			ob.Hazards = append(ob.Hazards, h)
		}
	}
	return ob
}

func overlaps(a, b physics.Box) bool {
	return !a.Empty() && !b.Empty() && a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

// grow returns b grown by m on every side.
func grow(b physics.Box, m float32) physics.Box {
	return physics.Box{X: b.X - m, Y: b.Y - m, W: b.W + 2*m, H: b.H + 2*m}
}
