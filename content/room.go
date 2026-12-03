package content

import (
	"errors"
	"fmt"
	"strings"
)

// roomVersion is the room table schema version this game reads and writes.
const roomVersion = 1

// The glyphs of a room's tiles, one character per tile.
const (
	GlyphEmpty  = '.'
	GlyphGround = '#'
	GlyphLedge  = '='
	GlyphStart  = 'P'
	GlyphExit   = 'E'
	// GlyphDummy and GlyphSparring stand a training dummy and a sparring dummy of data/dummies.yaml.
	GlyphDummy    = 'D'
	GlyphSparring = 'S'
	// The enemy glyphs place the zone 1 enemies of data/enemies.yaml.
	GlyphSandFlea      = 'f'
	GlyphRustCrab      = 'c'
	GlyphScavengerBird = 'b'
	GlyphSandRay       = 'r'
	// The salt flats enemy glyphs place the zone 2 enemies; a mirror shade stands on water.
	GlyphSaltLizard     = 'l'
	GlyphSurveyDrone    = 'u'
	GlyphSaltPillar     = 'p'
	GlyphMirrorShade    = 'm'
	GlyphSaltShellBeast = 'k'
	// GlyphAmbusher places a rust forest ambusher, disguised as wreckage where the room stands it.
	GlyphAmbusher = 'a'
	// GlyphStalled places a time-stalled figure of the continent center, standing still where the room stands it.
	GlyphStalled = 't'
	// GlyphSpawn is a spawn point, where the waves of a combat room arrive.
	GlyphSpawn = 'x'
	// GlyphBoss is where the zone's boss stands, in the boss room.
	GlyphBoss = 'B'
	// GlyphCrust is salt crust: ground that cracks once the hero stands on it and gives way, then grows back.
	GlyphCrust = '_'
	// GlyphWater is ground under shallow water, whose reflection the mirror shade lives in.
	GlyphWater = '~'
	// GlyphPillar is a tile of a salt pillar: solid cover a column of them tall, which lasers shatter.
	GlyphPillar = 'I'
	// GlyphBridge is a rope bridge: a one-way plank walk slung across a gap.
	GlyphBridge = '-'
	// GlyphShaft is the space a hanging basket rides through: a rectangle of these tiles, the basket as wide as each row of it. The basket's floor travels from the bottom of the shaft's lowest row up to the bottom of its highest, so the hero rides standing in the shaft.
	GlyphShaft = '|'
	// GlyphWreck is a tile of a wreck tree: an old machine's wreck standing like a trunk, solid like ground.
	GlyphWreck = 'T'
	// GlyphVine is a vine hanging in the air from the wreck trees, which the hero passes through.
	GlyphVine = 'v'
	// The station glyphs stand the places of the starting place the hero acts at: the memory keeper, the campfire with the codex, the sundial of the echo tiers and the pack of the start options.
	GlyphKeeper  = 'K'
	GlyphFire    = 'F'
	GlyphSundial = 'G'
	GlyphPack    = 'H'
)

// StationGlyphs returns the station glyphs in a fixed order.
func StationGlyphs() []byte { return []byte{GlyphKeeper, GlyphFire, GlyphSundial, GlyphPack} }

// Floor reports whether glyph g is ground something can stand on: ground, a ledge, salt crust, water, a rope bridge or a wreck tree.
func Floor(g byte) bool {
	return g == GlyphGround || g == GlyphLedge || g == GlyphCrust || g == GlyphWater || g == GlyphBridge || g == GlyphWreck
}

// Room is a room table such as data/room.yaml: a grid of tiles drawn as text, one character per tile and one line per row.
//
//	.  empty    #  ground (solid)    =  ledge (one-way, jump up through it)
//	P  where the hero starts         E  the exit
//	D  a training dummy              S  a sparring dummy, which strikes back
//	f  a pack of sand fleas          c  a rust crab guard
//	b  a scavenger bird, above it    r  a sand ray, under the ground
//	l  a salt crystal lizard         u  a survey drone, above it
//	p  a salt pillar sentinel        m  a mirror shade, on water
//	k  a salt shell beast
//	x  a spawn point of the waves     B  where the zone's boss stands
//	_  salt crust, which gives way    ~  ground under shallow water
//	I  a salt pillar, on ground or on another I
//	-  a rope bridge (one-way)        |  the shaft a hanging basket rides
//	T  a wreck tree (solid)           v  a hanging vine
//	a  an ambusher, disguised as wreckage
//	t  a time-stalled figure, still until struck
//	K  the memory keeper              F  the campfire and its codex
//	G  the sundial of echo tiers      H  the pack of start options
//	g  a group of enemies asleep      o  a place of a level
//	h  a hidden passage, drawn as ground but open
//	%  a gate the run opens
//
// Every row has the same width, a room has exactly one P and one E, and they, the dummies, the stations, the enemies and the spawn points stand on ground, a ledge, crust, water, a bridge or a wreck tree. Each shaft is a rectangle.
type Room struct {
	// Version is the schema version; it must be 1.
	Version int `yaml:"version"`
	// Name is the room's display name.
	Name string `yaml:"name"`
	// TileSize is the width and height of a tile in game points.
	TileSize int `yaml:"tileSize"`
	// Tiles holds the rows of the grid, top first, each ending in a newline.
	Tiles string `yaml:"tiles"`
}

// ParseRoom decodes and validates a room table.
func ParseRoom(data []byte) (*Room, error) {
	var r Room
	if err := decodeStrict(data, &r); err != nil {
		return nil, fmt.Errorf("room: %w", err)
	}
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return &r, nil
}

// EncodeRoom writes r in the canonical form ParseRoom reads back byte for byte.
func EncodeRoom(r *Room) ([]byte, error) {
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return encode(r)
}

// Rows returns the tile rows, top first.
func (r *Room) Rows() []string {
	return strings.Split(strings.TrimSuffix(r.Tiles, "\n"), "\n")
}

// Find returns the column and row of the first tile with glyph g, or false.
func (r *Room) Find(g byte) (col, row int, ok bool) {
	for y, line := range r.Rows() {
		if x := strings.IndexByte(line, g); x >= 0 {
			return x, y, true
		}
	}
	return 0, 0, false
}

// FindAll returns the columns and rows of every tile with glyph g, top row first and left to right.
func (r *Room) FindAll(g byte) (cols, rows []int) {
	for y, line := range r.Rows() {
		for x := 0; x < len(line); x++ {
			if line[x] == g {
				cols, rows = append(cols, x), append(rows, y)
			}
		}
	}
	return cols, rows
}

// pillarsApart reports whether two salt pillars stand on the boss's floor with more than width points of ground between them.
func (r *Room) pillarsApart(width int) bool {
	_, by, ok := r.Find(GlyphBoss)
	if !ok {
		return false
	}
	last := -1
	for x := 0; x < len(r.Rows()[by]); x++ {
		if r.Rows()[by][x] != GlyphPillar {
			continue
		}
		if last >= 0 && (x-last-1)*r.TileSize > width {
			return true
		}
		last = x
	}
	return false
}

// LedgeRows returns the rows holding a ledge, top first.
func (r *Room) LedgeRows() []int {
	var out []int
	for y, line := range r.Rows() {
		if strings.IndexByte(line, GlyphLedge) >= 0 {
			out = append(out, y)
		}
	}
	return out
}

// Validate reports the first way r breaks the room schema.
func (r *Room) Validate() error {
	if err := r.validateHead(); err != nil {
		return err
	}
	return r.validateTiles(true)
}

// validateHead checks the room's version, name, tile size and the newline its tiles end in.
func (r *Room) validateHead() error {
	if r.Version != roomVersion {
		return fmt.Errorf("room: unsupported version %d (want %d)", r.Version, roomVersion)
	}
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("room: name is empty")
	}
	if r.TileSize < 8 || r.TileSize > 240 {
		return fmt.Errorf("room: tileSize %d is outside 8 to 240", r.TileSize)
	}
	if !strings.HasSuffix(r.Tiles, "\n") {
		return errors.New("room: tiles must end with a newline")
	}
	return nil
}

// validateTiles checks the tiles, and that they hold one start and one exit when counted is set.
func (r *Room) validateTiles(counted bool) error {
	rows := r.Rows()
	if len(rows) < 2 {
		return fmt.Errorf("room: tiles have %d rows, want at least 2", len(rows))
	}
	width := len(rows[0])
	if width < 2 {
		return fmt.Errorf("room: tiles are %d wide, want at least 2", width)
	}
	starts, exits := 0, 0
	for y, row := range rows {
		if len(row) != width {
			return fmt.Errorf("room: row %d is %d tiles wide, want %d like row 0", y, len(row), width)
		}
		for x := 0; x < len(row); x++ {
			switch row[x] {
			case GlyphEmpty, GlyphGround, GlyphLedge, GlyphCrust, GlyphWater, GlyphBridge, GlyphShaft, GlyphWreck, GlyphVine, GlyphHidden, GlyphGate:
			case GlyphPillar:
				// Crust gives way and water hides a mirror shade, so a pillar stands on ground.
				if y+1 >= len(rows) || rows[y+1][x] != GlyphGround && rows[y+1][x] != GlyphPillar {
					return fmt.Errorf("room: row %d column %d: %q stands on neither ground (#) nor another pillar tile", y, x, row[x])
				}
			case GlyphStart, GlyphExit, GlyphDummy, GlyphSparring, GlyphKeeper, GlyphFire, GlyphSundial, GlyphPack, GlyphSandFlea, GlyphRustCrab, GlyphScavengerBird, GlyphSandRay, GlyphSpawn, GlyphBoss,
				GlyphSaltLizard, GlyphSurveyDrone, GlyphSaltPillar, GlyphMirrorShade, GlyphSaltShellBeast, GlyphAmbusher, GlyphStalled, GlyphGroup, GlyphPlace:
				if y+1 >= len(rows) || !Floor(rows[y+1][x]) {
					return fmt.Errorf("room: row %d column %d: %q has no ground (#), ledge (=), crust (_), water (~), bridge (-) or wreck tree (T) under it", y, x, row[x])
				}
				if row[x] == GlyphMirrorShade && rows[y+1][x] != GlyphWater {
					return fmt.Errorf("room: row %d column %d: %q has no water (~) under it", y, x, row[x])
				}
				switch row[x] {
				case GlyphStart:
					starts++
				case GlyphExit:
					exits++
				}
			default:
				return fmt.Errorf("room: row %d column %d: unknown tile %q", y, x, row[x])
			}
		}
	}
	if _, err := r.shafts(); err != nil {
		return err
	}
	if !counted {
		return nil
	}
	if starts != 1 {
		return fmt.Errorf("room: tiles have %d starts (P), want 1", starts)
	}
	if exits != 1 {
		return fmt.Errorf("room: tiles have %d exits (E), want 1", exits)
	}
	return nil
}

// Shaft is the tiles of one hanging basket's shaft: columns Col0 to Col1 and rows Row0, its top, to Row1, its bottom.
type Shaft struct {
	Col0, Col1, Row0, Row1 int
}

// Shafts returns the room's basket shafts, top first and left to right.
func (r *Room) Shafts() []Shaft {
	s, _ := r.shafts()
	return s
}

// shafts finds each shaft from its top row and refuses one that is not a rectangle.
func (r *Room) shafts() ([]Shaft, error) {
	rows := r.Rows()
	at := func(x, y int) bool {
		return y >= 0 && y < len(rows) && x >= 0 && x < len(rows[y]) && rows[y][x] == GlyphShaft
	}
	var out []Shaft
	for y, row := range rows {
		for x := 0; x < len(row); x++ {
			if !at(x, y) || at(x-1, y) {
				continue
			}
			end := x
			for at(end+1, y) {
				end++
			}
			if at(x, y-1) {
				x = end
				continue
			}
			s := Shaft{Col0: x, Col1: end, Row0: y, Row1: y}
			for at(x, s.Row1+1) {
				s.Row1++
			}
			for sy := s.Row0; sy <= s.Row1; sy++ {
				for sx := x - 1; sx <= end+1; sx++ {
					if at(sx, sy) != (sx >= x && sx <= end) {
						return nil, fmt.Errorf("room: row %d column %d: the basket shaft starting at row %d column %d is not a rectangle", sy, sx, y, x)
					}
				}
			}
			if s.Row1 == s.Row0 {
				return nil, fmt.Errorf("room: row %d column %d: a basket shaft is one row tall, want at least 2", y, x)
			}
			out = append(out, s)
			x = end
		}
	}
	return out, nil
}
