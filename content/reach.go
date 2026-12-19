package content

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/platformer"
)

// StepRate is how many fixed steps a run plays per second; the reach check moves the hero at the same rate as the run.
const StepRate = 60

// StepDuration is the length of one fixed step.
const StepDuration = time.Second / StepRate

// reachSteps bounds one move the reach check tries, long enough for the highest jump to land on the floor of the tallest room.
const reachSteps = 4 * StepRate

// reachHolds are the steps a move holds the stick to one side before letting go, so jumps land at every range from straight up to a full run.
var reachHolds = []int{0, 2, 4, 6, 9, 12, 16, 20, 25, 30, 40, 50, reachSteps}

// Grid returns the room's tiles as the physics grid the hero moves against: ground, crust, water, pillars, wreck trees and shut gates are solid and ledges and bridges are one-way. A basket's shaft and a hidden passage are open; the run moves the basket through the one and opens the gates.
func (r *Room) Grid() *physics.Grid {
	rows := r.Rows()
	tile := float32(r.TileSize)
	g := physics.NewGrid(len(rows[0]), len(rows), tile, tile)
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case GlyphGround, GlyphCrust, GlyphWater, GlyphPillar, GlyphWreck, GlyphGate:
				g.Set(x, y, physics.TileSolid)
			case GlyphLedge, GlyphBridge:
				g.Set(x, y, physics.TileOneWay)
			}
		}
	}
	return g
}

// reachGrid is Grid with its gates open, as the run opens them, and a one-way floor under every row of each basket shaft: the basket passes every height of its shaft, so the hero may stand at any of them and jump off.
func (r *Room) reachGrid() *physics.Grid {
	g := r.Grid()
	gx, gy := r.FindAll(GlyphGate)
	for i := range gx {
		g.Set(gx[i], gy[i], 0)
	}
	for _, s := range r.Shafts() {
		for y := s.Row0 + 1; y <= s.Row1+1; y++ {
			for x := s.Col0; x <= s.Col1; x++ {
				if g.TileFlagsAt(x, y) == 0 {
					g.Set(x, y, physics.TileOneWay)
				}
			}
		}
	}
	return g
}

// HalfTheCores is half the machine's cores, and at least one: the share the test binaries that play many rooms or runs at once bound themselves to with GOMAXPROCS, so a test run leaves the machine usable.
func HalfTheCores() int {
	return max(1, runtime.NumCPU()/2)
}

// reachMove is how a move the reach check tries leaves the tile it starts on.
type reachMove int

const (
	reachWalk reachMove = iota
	reachJump
	reachDrop
)

// reachCache keeps what Reach found for each room and hero, which depends on nothing else, so loading the content again skips playing every move once more.
var reachCache sync.Map

// Reach returns, for every tile of the room, whether the hero of p moving with cfg can stand on it from the start: it plays every run, walk, jump and drop through a one-way floor from each tile reached so far with the platformer controller the run uses, each with and without its air jumps at the top of each rise and then a dash, straight or up toward where it moves, pulling up onto the ledges it pushes into after a jump as the run does. A basket carries the hero to every height of its shaft, up or down.
func (r *Room) Reach(p *Player, cfg platformer.Config) ([][]bool, error) {
	key := fmt.Sprintf("%d|%q|%+v|%+v", r.TileSize, r.Tiles, *p, cfg)
	if v, ok := reachCache.Load(key); ok {
		return clone2(v.([][]bool)), nil
	}
	reached, err := r.reach(p, cfg)
	if err != nil {
		return nil, err
	}
	reachCache.Store(key, clone2(reached))
	return reached, nil
}

// clone2 returns a copy of rows that shares nothing with it.
func clone2(rows [][]bool) [][]bool {
	out := make([][]bool, len(rows))
	for i := range rows {
		out[i] = slices.Clone(rows[i])
	}
	return out
}

// reach is Reach without the cache.
func (r *Room) reach(p *Player, cfg platformer.Config) ([][]bool, error) {
	rows := r.Rows()
	cols, tile := len(rows[0]), float32(r.TileSize)
	grid := r.reachGrid()
	reached := make([][]bool, len(rows))
	for y := range reached {
		reached[y] = make([]bool, cols)
	}
	sx, sy, _ := r.Find(GlyphStart)
	reached[sy][sx] = true
	queue := [][2]int{{sx, sy}}
	shafts := r.Shafts()
	// reach marks tile x, y reached and, for a tile of a shaft, every tile of it, which its basket carries the hero to up or down.
	reach := func(x, y int) {
		if reached[y][x] {
			return
		}
		reached[y][x] = true
		queue = append(queue, [2]int{x, y})
		for _, s := range shafts {
			if x < s.Col0 || x > s.Col1 || y < s.Row0 || y > s.Row1 {
				continue
			}
			for sy := s.Row0; sy <= s.Row1; sy++ {
				for sx := s.Col0; sx <= s.Col1; sx++ {
					if !reached[sy][sx] {
						reached[sy][sx] = true
						queue = append(queue, [2]int{sx, sy})
					}
				}
			}
		}
	}
	pw, ph := float32(p.Width), float32(p.Height)
	dashSteps, _ := p.Dash()
	airJumps := []int{0}
	if p.AirJumps > 0 {
		airJumps = append(airJumps, p.AirJumps)
	}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		start := physics.NewBoxBody(float32(from[0])*tile+(tile-pw)/2, float32(from[1]+1)*tile-ph, pw, ph).Bounds()
		moves := []reachMove{reachWalk, reachJump}
		if OnOneWay(grid, start) {
			moves = append(moves, reachDrop)
		}
		for _, move := range moves {
			for _, airs := range airJumps {
				for _, dir := range []float32{-1, 0, 1} {
					// The dashes tried: none, then along the move and up from it.
					dashes := [][2]float32{{0, 0}, {dir, 0}, {dir * math.Sqrt2 / 2, -math.Sqrt2 / 2}}
					if dir == 0 {
						dashes = [][2]float32{{0, 0}, {0, -1}}
					}
					for _, dash := range dashes {
						for _, hold := range reachHolds {
							if dir == 0 && hold > 0 {
								break
							}
							body := physics.NewBoxBody(start.X, start.Y, pw, ph)
							ch := physics.NewCharacterBody(body)
							ch.Grounded, body.Grounded = true, true
							ctrl, err := platformer.NewController(ch, cfg)
							if err != nil {
								return nil, err
							}
							if move == reachDrop {
								body.OneWayDrop = true
							}
							airborne, dashAt, airLeft, jumped := false, -1, airs, move == reachJump
							for step := 0; step < reachSteps; step++ {
								switch {
								case dashAt >= 0 && step-dashAt < dashSteps:
									p.DashStep(ch, grid, dash[0], dash[1], step-dashAt, cfg.RunSpeed)
								case dash != [2]float32{} && dashAt < 0 && airborne && body.VY >= 0 && airLeft == 0:
									dashAt = step
									p.DashStep(ch, grid, dash[0], dash[1], 0, cfg.RunSpeed)
								default:
									in := platformer.Input{JumpPressed: move == reachJump && step == 0, JumpHeld: move == reachJump}
									if step < hold {
										in.Move = dir
									}
									ctrl.Step(in, grid, nil, nil, StepDuration)
									if ch.Grounded || body.VY < 0 {
										break
									}
									if airborne && airLeft > 0 {
										// An air jump at the top of each rise, as the run makes it on a press the controller leaves unused.
										airLeft--
										body.VY = -p.AirJumpSpeed * cfg.JumpSpeed / p.JumpSpeed
										ctrl.Reset()
										jumped = true
									} else if x, y, ok := p.Ledge(grid, body.Bounds(), int(in.Move)); jumped && ok {
										b := body.Bounds()
										body.Translate(x-b.X, y-b.Y)
										body.VX, body.VY = 0, 0
										ctrl.Reset()
									}
								}
								if body.OneWayDrop && body.Bounds().Bottom() > start.Bottom()+1 {
									body.OneWayDrop = false
								}
								if !ch.Grounded {
									airborne = true
									continue
								}
								b := body.Bounds()
								x, y := int((b.X+b.W/2)/tile), int((b.Y+b.H)/tile+0.5)-1
								if x >= 0 && x < cols && y >= 0 && y < len(rows) {
									reach(x, y)
								}
								if airborne || step >= hold {
									break
								}
							}
							if (dash != [2]float32{} || airs > 0) && !airborne {
								// A move that never left the ground has nothing to dash or jump in the air from; its holds after this one land where its walk did.
								break
							}
						}
					}
				}
			}
		}
	}
	return reached, nil
}

// checkReach refuses a room whose exit, spawn points, dummies or enemies stand where the hero of player.yaml cannot get to, so waves cannot arrive out of reach and lock the exit.
func (c *Content) checkReach(l *loader) error {
	files := []string{RoomFile}
	rooms := map[string]*Room{RoomFile: c.Room}
	for _, name := range slices.Sorted(maps.Keys(c.Layouts)) {
		file := LayoutsDir + "/" + name + ".yaml"
		files, rooms[file] = append(files, file), c.Layouts[name]
	}
	list := make([]*Room, len(files))
	for k, file := range files {
		list[k] = rooms[file]
	}
	all, err := reachAll(&c.Player, c.Player.movement(), list)
	if err != nil {
		return err
	}
	for k, file := range files {
		r, reached := rooms[file], all[k]
		for y, row := range r.Rows() {
			for x := 0; x < len(row); x++ {
				switch row[x] {
				case GlyphEmpty, GlyphGround, GlyphLedge, GlyphStart, GlyphCrust, GlyphWater, GlyphPillar, GlyphBridge, GlyphShaft, GlyphWreck, GlyphVine, GlyphHidden, GlyphGate:
					continue
				}
				if !reached[y][x] {
					line, col := tileLine(l.files[file], y, x)
					return &loaderr.Error{File: dataPath(file), Line: line, Column: col, Field: "tiles",
						Problem:  fmt.Sprintf("row %d column %d: the hero of %s cannot get to %q", y, x, dataPath(PlayerFile), row[x]),
						Expected: "every exit, spawn point, dummy and enemy within the hero's runs and jumps",
						Fix:      "lower its ledge or add a ledge to climb by, or raise jumpSpeed in " + dataPath(PlayerFile)}
				}
			}
		}
	}
	return nil
}

// tileLine returns the line and column of tile x of row y in a room file, whose rows follow the tiles key one per line, or zeros when the file has no tiles key.
func tileLine(data []byte, y, x int) (line, col int) {
	key, _ := loaderr.FindField(data, "tiles")
	if key == 0 {
		return 0, 0
	}
	lines := bytes.Split(data, []byte("\n"))
	if key+y >= len(lines) {
		return key, 1
	}
	text := lines[key+y]
	return key + y + 1, len(text) - len(bytes.TrimLeft(text, " ")) + x + 1
}
