package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// SourceCrust names the fall of salt crust, as its hit on the hero reports it.
const SourceCrust = content.CrustAttacker + "/" + content.MoveCollapse

// Crust is what presentation and bots may see of a slab of salt crust.
type Crust struct {
	Box physics.Box
	// Cracking reports a slab about to give way, Age steps into its windup; Gone reports it fallen open.
	Cracking, Gone bool
	Age            int
}

// slab is one run of salt crust tiles in a row, which cracks, gives way and grows back as one.
type slab struct {
	col0, col1, row int
	box             physics.Box
	// age counts the steps it has cracked, or is -1 while it stands whole; gone counts down the steps it stays open.
	age, gone int
}

// Pillar is what presentation and bots may see of a salt pillar standing in the room.
type Pillar struct {
	Box               physics.Box
	Health, MaxHealth int
}

// pillar is one column of salt pillar tiles, solid cover until lasers shatter it; health counts the hits it can still take, 0 once shattered.
type pillar struct {
	col, row0, row1 int
	box             physics.Box
	health          int
}

// water is the surface of one run of water tiles in a row, whose reflection a mirror shade lives in.
type water struct {
	box physics.Box
}

// buildTerrain finds the room's slabs of crust, its waters and its pillars.
func (r *Run) buildTerrain(room *content.Room) {
	r.slabs, r.waters, r.pillars = nil, nil, nil
	rows := room.Rows()
	for x := range len(rows[0]) {
		for y := 0; y < len(rows); y++ {
			if rows[y][x] != content.GlyphPillar {
				continue
			}
			end := y
			for end+1 < len(rows) && rows[end+1][x] == content.GlyphPillar {
				end++
			}
			box := physics.Box{X: float32(x) * r.tile, Y: float32(y) * r.tile, W: r.tile, H: float32(end-y+1) * r.tile}
			r.pillars = append(r.pillars, pillar{col: x, row0: y, row1: end, box: box, health: r.content.Terrain.PillarHealth})
			y = end
		}
	}
	for y, line := range rows {
		for x := 0; x < len(line); x++ {
			g := line[x]
			if g != content.GlyphCrust && g != content.GlyphWater {
				continue
			}
			end := x
			for end+1 < len(line) && line[end+1] == g {
				end++
			}
			box := physics.Box{X: float32(x) * r.tile, Y: float32(y) * r.tile, W: float32(end-x+1) * r.tile, H: r.tile}
			if g == content.GlyphCrust {
				r.slabs = append(r.slabs, slab{col0: x, col1: end, row: y, box: box, age: -1})
			} else {
				r.waters = append(r.waters, water{box: box})
			}
			x = end
		}
	}
}

// zone is the danger zone of a slab's fall: the hero's height over it.
func (r *Run) crustZone(s *slab) physics.Box {
	h := float32(r.content.Player.Height)
	return physics.Box{X: s.box.X, Y: s.box.Y - h, W: s.box.W, H: h}
}

// stepTerrain cracks the crust the hero stands on, drops it once its windup ends, striking whoever is still on it, and grows it back once nothing stands where it was.
func (r *Run) stepTerrain() {
	t := &r.content.Terrain
	hero := r.body.Bounds()
	for i := range r.slabs {
		s := &r.slabs[i]
		switch {
		case s.gone > 0:
			if s.gone--; s.gone == 0 && r.occupied(s.box) {
				s.gone = 1
			}
			if s.gone == 0 {
				r.grid.FillRect(s.col0, s.row, s.col1-s.col0+1, 1, physics.TileSolid)
			}
		case s.age >= 0:
			if s.age++; s.age < steps(t.CrustWindup) {
				continue
			}
			s.age, s.gone = -1, steps(t.CrustGone)
			r.grid.FillRect(s.col0, s.row, s.col1-s.col0+1, 1, 0)
			if overlaps(hero, r.crustZone(s)) {
				r.hurt(Attack{Damage: t.CrustDamage, Source: SourceCrust})
			}
		case r.body.Grounded && hero.Bottom() >= s.box.Y-1 && hero.Bottom() <= s.box.Y+1 && hero.X < s.box.Right() && s.box.X < hero.Right():
			s.age = 0
		}
	}
}

// occupied reports whether the hero or an enemy still standing is inside box.
func (r *Run) occupied(box physics.Box) bool {
	if overlaps(r.body.Bounds(), box) {
		return true
	}
	for _, e := range r.enemies {
		if !e.dead && overlaps(e.box(), box) {
			return true
		}
	}
	return false
}

// terrainSignals adds the signal of each slab cracking: the slab and the hero's height over it.
func (r *Run) terrainSignals() {
	windup := steps(r.content.Terrain.CrustWindup)
	for i := range r.slabs {
		if s := &r.slabs[i]; s.age >= 0 {
			r.signals = append(r.signals, Signal{Attacker: s.box, Zone: r.crustZone(s), Age: s.age, Windup: windup, Source: SourceCrust})
		}
	}
}

// wading reports whether hero stands in w's reflection: over the water, its feet at most the terrain's wadeHeight above it.
func (r *Run) wading(hero physics.Box, w physics.Box) bool {
	cx, _ := hero.Center()
	return cx >= w.X && cx <= w.Right() && hero.Bottom() <= w.Y+1 && hero.Bottom() >= w.Y-float32(r.content.Terrain.WadeHeight)
}

// waterAt returns the water whose surface lies at floor across x, or false.
func (r *Run) waterAt(x, floor float32) (physics.Box, bool) {
	for _, w := range r.waters {
		if w.box.Y == floor && x >= w.box.X && x <= w.box.Right() {
			return w.box, true
		}
	}
	return physics.Box{}, false
}

// reflect marks each mirror shade reflected while the hero stands out of its water.
func (r *Run) reflect() {
	hero := r.body.Bounds()
	for _, e := range r.enemies {
		if e.row.Behavior == content.BehaviorMirror {
			e.reflected = !r.wading(hero, e.water)
		}
	}
}

// Crusts returns the room's slabs of salt crust. The slice is new on every call.
func (r *Run) Crusts() []Crust {
	out := make([]Crust, len(r.slabs))
	for i, s := range r.slabs {
		out[i] = Crust{Box: s.box, Cracking: s.age >= 0, Gone: s.gone > 0, Age: max(s.age, 0)}
	}
	return out
}

// pillarAt returns the standing pillar whose columns hold x across the height of box, or -1.
func (r *Run) pillarAt(x float32, box physics.Box) int {
	for i, p := range r.pillars {
		if p.health > 0 && x >= p.box.X && x < p.box.Right() && p.box.Y < box.Bottom() && box.Y < p.box.Bottom() {
			return i
		}
	}
	return -1
}

// hitPillar lands a laser on pillar i, shattering it on its last hit, which opens its tiles, and reports whether it shattered.
func (r *Run) hitPillar(i int) bool {
	p := &r.pillars[i]
	if p.health--; p.health > 0 {
		return false
	}
	r.grid.FillRect(p.col, p.row0, 1, p.row1-p.row0+1, 0)
	r.events = append(r.events, Event{Kind: EventShatter})
	return true
}

// Pillars returns the room's salt pillars still standing. The slice is new on every call.
func (r *Run) Pillars() []Pillar {
	var out []Pillar
	for _, p := range r.pillars {
		if p.health > 0 {
			out = append(out, Pillar{Box: p.box, Health: p.health, MaxHealth: r.content.Terrain.PillarHealth})
		}
	}
	return out
}

// Waters returns the surfaces of the room's water. The slice is new on every call.
func (r *Run) Waters() []physics.Box {
	out := make([]physics.Box, len(r.waters))
	for i, w := range r.waters {
		out[i] = w.box
	}
	return out
}
