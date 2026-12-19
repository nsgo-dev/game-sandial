package sim

import (
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// The stations of the starting place, each what pressing up at it opens: the memory keeper, who also waits in each rest passage, takes the memories carried and spends them on unlocks; the campfire, where the codex is read; the sundial, which sets the echo tier; and the pack, which holds the start options.
const (
	StationKeeper  = "keeper"
	StationFire    = "fire"
	StationSundial = "sundial"
	StationPack    = "pack"
)

var stationKinds = map[byte]string{
	content.GlyphKeeper:  StationKeeper,
	content.GlyphFire:    StationFire,
	content.GlyphSundial: StationSundial,
	content.GlyphPack:    StationPack,
}

// Station is a place of the room the hero acts at by pressing up while standing at it. Presentation opens what it holds; the run itself only hands in the memories carried at the keeper.
type Station struct {
	Kind string
	// Tile is the station's tile, on the floor it stands on, and Box where the hero stands to act at it: the tile and half a tile either side.
	Tile, Box physics.Box
}

// buildStations finds the stations of room.
func (r *Run) buildStations(room *content.Room) {
	r.stations = r.stations[:0]
	for _, g := range content.StationGlyphs() {
		cols, rows := room.FindAll(g)
		for i := range cols {
			x, y := float32(cols[i])*r.tile, float32(rows[i])*r.tile
			r.stations = append(r.stations, Station{
				Kind: stationKinds[g],
				Tile: physics.Box{X: x, Y: y, W: r.tile, H: r.tile},
				Box:  physics.Box{X: x - r.tile/2, Y: y - r.tile, W: 2 * r.tile, H: 2 * r.tile},
			})
		}
	}
}

// Stations returns the room's stations. The slice is reused by the next room.
func (r *Run) Stations() []Station { return r.stations }

// AtStation returns the station the hero stands at, the nearest when two overlap, or false.
func (r *Run) AtStation() (Station, bool) {
	h := r.body.Bounds()
	hx, _ := h.Center()
	best, found := Station{}, false
	for _, s := range r.stations {
		if !overlaps(h, s.Box) {
			continue
		}
		sx, _ := s.Box.Center()
		if bx, _ := best.Box.Center(); !found || abs(sx-hx) < abs(bx-hx) {
			best, found = s, true
		}
	}
	return best, found
}

// stepStations acts at the station the hero stands at, on the ground, when the stick is pushed up without a strike: at the keeper it first hands in the memories carried.
func (r *Run) stepStations(in, prev Input) {
	if len(r.stations) == 0 || in.Attack || in.MoveY < r.aimThreshold || prev.MoveY >= r.aimThreshold || !r.body.Grounded {
		return
	}
	s, ok := r.AtStation()
	if !ok {
		return
	}
	if s.Kind == StationKeeper {
		r.handIn()
	}
	r.events = append(r.events, Event{Kind: EventStation, Target: s.Kind})
}

// handIn hands the memories carried in to the keeper, so a death no longer takes them, nor resuming from the checkpoint the room saved on entry.
func (r *Run) handIn() {
	if r.memories == 0 {
		return
	}
	r.events = append(r.events, Event{Kind: EventHandIn, Memories: r.memories})
	r.handed += r.memories
	r.memories = 0
	if r.saved != nil {
		r.saved.Memories, r.saved.Handed = r.memories, r.handed
	}
}

// bank returns the memories handed in that the profile has not taken yet and marks them taken, in the checkpoint's save too, so the profile can spend them before the run ends without counting them twice.
func (r *Run) bank() int {
	n := r.handed - r.banked
	r.banked = r.handed
	if r.saved != nil {
		r.saved.Banked = r.banked
	}
	return n
}

// setOut returns the room of the route the run sets out into past the practice rooms, where the start options take effect, or 0 for a route that is all practice.
func (r *Run) setOut() int {
	for i, s := range r.route {
		if !practice(s.Kind) {
			return i
		}
	}
	return 0
}

// Stand puts the hero where it stands in from, another run in the same starting place, facing the same way and holding the same input, so a run started again with what the stations changed carries on where the player stood. It does nothing unless both runs are in their first room.
func (r *Run) Stand(from *Run) {
	if r.at != 0 || r.side != nil || from.at != 0 || from.side != nil {
		return
	}
	to, at := from.body.Bounds(), r.body.Bounds()
	r.body.Translate(to.X-at.X, to.Y-at.Y)
	r.facing, r.held = from.facing, from.held
}

// Seed returns the seed the run's route was built from.
func (r *Run) Seed() uint64 { return r.seed }
