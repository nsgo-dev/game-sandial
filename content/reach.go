package content

import (
	"bytes"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/nsgo-dev/game/pkg/loaderr"
	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/platformer"
)

// StepRate is how many fixed steps a run plays per second; the reach check moves the hero at the same rate as the run.
const StepRate = 60

// StepDuration is the length of one fixed step.
const StepDuration = time.Second / StepRate

// reachSteps bounds one move the reach check tries, long enough for the highest jump to land on the floor of the tallest room.
const reachSteps = 4 * StepRate

// reachHolds are the steps a move holds the stick to one side before letting go, so jumps land at every range from straight up to a full run.
var reachHolds = []int{0, 2, 4, 6, 9, 12, 16, 20, 25, 30, 40, 50, reachSteps}

// Grid returns the room's tiles as the physics grid the hero moves against: ground is solid and ledges are one-way.
func (r *Room) Grid() *physics.Grid {
	rows := r.Rows()
	tile := float32(r.TileSize)
	g := physics.NewGrid(len(rows[0]), len(rows), tile, tile)
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case GlyphGround:
				g.Set(x, y, physics.TileSolid)
			case GlyphLedge:
				g.Set(x, y, physics.TileOneWay)
			}
		}
	}
	return g
}

// Reach returns, for every tile of the room, whether a hero of the given size moving with cfg can stand on it from the start: it plays every run, walk and jump from each tile reached so far with the platformer controller the run uses.
func (r *Room) Reach(cfg platformer.Config, width, height int) ([][]bool, error) {
	rows := r.Rows()
	cols, tile := len(rows[0]), float32(r.TileSize)
	grid := r.Grid()
	reached := make([][]bool, len(rows))
	for y := range reached {
		reached[y] = make([]bool, cols)
	}
	sx, sy, _ := r.Find(GlyphStart)
	reached[sy][sx] = true
	queue := [][2]int{{sx, sy}}
	pw, ph := float32(width), float32(height)
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, jump := range []bool{false, true} {
			for _, dir := range []float32{-1, 0, 1} {
				for _, hold := range reachHolds {
					if dir == 0 && hold > 0 {
						break
					}
					body := physics.NewBoxBody(float32(from[0])*tile+(tile-pw)/2, float32(from[1]+1)*tile-ph, pw, ph)
					ch := physics.NewCharacterBody(body)
					ch.Grounded, body.Grounded = true, true
					ctrl, err := platformer.NewController(ch, cfg)
					if err != nil {
						return nil, err
					}
					airborne := false
					for step := 0; step < reachSteps; step++ {
						in := platformer.Input{JumpPressed: jump && step == 0, JumpHeld: jump}
						if step < hold {
							in.Move = dir
						}
						ctrl.Step(in, grid, nil, nil, StepDuration)
						if !ch.Grounded {
							airborne = true
							continue
						}
						b := body.Bounds()
						x, y := int((b.X+b.W/2)/tile), int((b.Y+b.H)/tile+0.5)-1
						if x >= 0 && x < cols && y >= 0 && y < len(rows) && !reached[y][x] {
							reached[y][x] = true
							queue = append(queue, [2]int{x, y})
						}
						if airborne || step >= hold {
							break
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
	for _, file := range files {
		r := rooms[file]
		reached, err := r.Reach(c.Player.movement(), c.Player.Width, c.Player.Height)
		if err != nil {
			return err
		}
		for y, row := range r.Rows() {
			for x := 0; x < len(row); x++ {
				switch row[x] {
				case GlyphEmpty, GlyphGround, GlyphLedge, GlyphStart:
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
