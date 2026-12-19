package content

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo-game/pkg/platformer"
)

// chunkVersion is the chunk table schema version this game reads.
const chunkVersion = 1

// ChunksDir holds the hand-made chunks a zone's level is joined from, each named by its file without the extension.
const ChunksDir = "chunks"

// The glyphs only chunks and the levels joined from them hold.
const (
	// GlyphGroup is where a group of enemies may sleep until it sees the hero.
	GlyphGroup = 'g'
	// GlyphPlace is where a place may stand: an altar on the main path, the shop or camp of their chunks, or what lies at a side path's end.
	GlyphPlace = 'o'
	// GlyphHidden is a hidden passage: drawn as ground, but the hero walks through it.
	GlyphHidden = 'h'
	// GlyphGate is a gate the run opens: solid until the tutorial segment's lesson is done, or the extra side path a relic adds is open.
	GlyphGate = '%'
)

// The kinds of chunk, by where the generator joins them.
const (
	// ChunkEntrance starts the level where the hero enters the zone, and holds its P.
	ChunkEntrance = "entrance"
	// ChunkPath is a segment of the main path, and ChunkFork one with an opening in its floor down to a side path.
	ChunkPath = "path"
	ChunkFork = "fork"
	// ChunkBranch is a side path under a fork, entered through its top and ending at one place.
	ChunkBranch = "branch"
	// ChunkShop and ChunkCamp hold the zone's shop and its camp, ChunkDoor the boss door, its E.
	ChunkShop = "shop"
	ChunkCamp = "camp"
	ChunkDoor = "door"
	// ChunkTutorial is a segment of the first run's tutorial, its gate shut until its lesson is done.
	ChunkTutorial = "tutorial"
)

var chunkKinds = []string{ChunkEntrance, ChunkPath, ChunkFork, ChunkBranch, ChunkShop, ChunkCamp, ChunkDoor, ChunkTutorial}

// Chunk is a chunk table of data/chunks/: a piece of a zone's level drawn as text like a room, with its sockets, the rows and columns where it joins the chunks beside it.
//
// The main path's chunks join side by side: the hero walks out of one at its Exit row on its last column and into the next at its Entry row on its first. A fork's floor opens at column Down; the branch under it is entered at column Up of its top row.
type Chunk struct {
	Version int    `yaml:"version"`
	Name    string `yaml:"name"`
	Zone    string `yaml:"zone"`
	Kind    string `yaml:"kind"`
	// Biome is the zone's sub-biome the chunk belongs to, the look its stretch of the level takes; a zone's chunks all name one or none do.
	Biome string `yaml:"biome,omitempty"`
	// Lesson is the lesson of lessons.yaml a tutorial chunk teaches.
	Lesson   string `yaml:"lesson,omitempty"`
	TileSize int    `yaml:"tileSize"`
	Entry    int    `yaml:"entry,omitempty"`
	Exit     int    `yaml:"exit,omitempty"`
	Down     int    `yaml:"down,omitempty"`
	Up       int    `yaml:"up,omitempty"`
	Tiles    string `yaml:"tiles"`
}

// ParseChunk decodes and validates a chunk table.
func ParseChunk(data []byte) (*Chunk, error) {
	var c Chunk
	if err := decodeStrict(data, &c); err != nil {
		return nil, fmt.Errorf("chunk: %w", err)
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Rows returns the tile rows, top first.
func (c *Chunk) Rows() []string { return strings.Split(strings.TrimSuffix(c.Tiles, "\n"), "\n") }

// Height returns how many rows the chunk has, without splitting them out as Rows does.
func (c *Chunk) Height() int { return strings.Count(strings.TrimSuffix(c.Tiles, "\n"), "\n") + 1 }

// Main reports whether the chunk lies on the main path, every kind but a branch.
func (c *Chunk) Main() bool { return c.Kind != ChunkBranch }

// open reports whether a hero standing on row y of column x has room to pass: it and the tile above are open and something to stand on is under it.
func socket(rows []string, x, y int) bool {
	if y < 1 || y+1 >= len(rows) {
		return false
	}
	return !solidGlyph(rows[y][x]) && !solidGlyph(rows[y-1][x]) && Floor(rows[y+1][x])
}

// solidGlyph reports whether glyph g blocks the hero for good: ground, crust, water, a pillar or a wreck tree.
func solidGlyph(g byte) bool {
	return g == GlyphGround || g == GlyphCrust || g == GlyphWater || g == GlyphPillar || g == GlyphWreck
}

// Validate reports the first way c breaks the chunk schema.
func (c *Chunk) Validate() error {
	if c.Version != chunkVersion {
		return fmt.Errorf("chunk: unsupported version %d (want %d)", c.Version, chunkVersion)
	}
	if strings.TrimSpace(c.Name) == "" {
		return errors.New("chunk: name is empty")
	}
	if c.Zone == "" {
		return errors.New("chunk: zone is empty")
	}
	if !slices.Contains(chunkKinds, c.Kind) {
		return fmt.Errorf("chunk: kind %q is not one of %v", c.Kind, chunkKinds)
	}
	if (c.Kind == ChunkTutorial) != (c.Lesson != "") {
		return errors.New("chunk: a tutorial chunk, and only one, names its lesson")
	}
	// The tiles are checked as a room's, but for its one start and exit.
	room := &Room{Version: roomVersion, Name: c.Name, TileSize: c.TileSize, Tiles: c.Tiles}
	if !strings.HasSuffix(c.Tiles, "\n") {
		return errors.New("chunk: tiles must end with a newline")
	}
	rows := room.Rows()
	if len(rows) < 4 || len(rows[0]) < 4 {
		return fmt.Errorf("chunk: tiles are %d by %d, want at least 4 by 4", len(rows[0]), len(rows))
	}
	w := len(rows[0])
	count := func(g byte) int { return strings.Count(c.Tiles, string(g)) }
	starts, exits, places := count(GlyphStart), count(GlyphExit), count(GlyphPlace)
	if want := map[bool]int{true: 1, false: 0}[c.Kind == ChunkEntrance]; starts != want {
		return fmt.Errorf("chunk: tiles have %d starts (P), want %d", starts, want)
	}
	if want := map[bool]int{true: 1, false: 0}[c.Kind == ChunkDoor]; exits != want {
		return fmt.Errorf("chunk: tiles have %d exits (E), want %d", exits, want)
	}
	switch c.Kind {
	case ChunkShop, ChunkCamp, ChunkBranch:
		if places != 1 {
			return fmt.Errorf("chunk: a %s chunk has %d places (o), want 1", c.Kind, places)
		}
	case ChunkEntrance, ChunkDoor, ChunkTutorial:
		if places != 0 || count(GlyphGroup) != 0 {
			return fmt.Errorf("chunk: a %s chunk holds no places (o) or groups (g)", c.Kind)
		}
	}
	if c.Kind != ChunkTutorial && count(GlyphGate) > 0 {
		return errors.New("chunk: only a tutorial chunk has a gate (%)")
	}
	if c.Kind == ChunkTutorial && count(GlyphGate) == 0 {
		return errors.New("chunk: a tutorial chunk shuts its way on with a gate (%)")
	}
	for _, g := range EnemyGlyphs() {
		if count(g) > 0 {
			return fmt.Errorf("chunk: enemy %q stands in a chunk; mark a group (g) instead", g)
		}
	}
	if err := room.validateHead(); err != nil {
		return fmt.Errorf("chunk: %w", err)
	}
	if err := room.validateTiles(false); err != nil {
		return fmt.Errorf("chunk: %w", err)
	}
	if c.Main() && c.Kind != ChunkEntrance && !socket(rows, 0, c.Entry) {
		return fmt.Errorf("chunk: entry row %d has no room to walk in on the first column: two open tiles over floor", c.Entry)
	}
	if c.Main() && c.Kind != ChunkDoor && !socket(rows, w-1, c.Exit) {
		return fmt.Errorf("chunk: exit row %d has no room to walk out on the last column: two open tiles over floor", c.Exit)
	}
	if c.Kind == ChunkFork {
		if c.Down < 1 || c.Down+2 >= w || !openColumns(rows, len(rows)-1, c.Down) {
			return fmt.Errorf("chunk: down %d opens no three open tiles in the bottom row away from the sides", c.Down)
		}
	}
	if c.Kind == ChunkBranch {
		if c.Up < 1 || c.Up+2 >= w || !openColumns(rows, 0, c.Up) {
			return fmt.Errorf("chunk: up %d opens no three open tiles in the top row away from the sides", c.Up)
		}
	}
	return nil
}

// openColumns reports whether the three tiles of row y from column x are open, wide enough for the hero to pass.
func openColumns(rows []string, y, x int) bool {
	for i := x; i < x+3; i++ {
		if solidGlyph(rows[y][i]) {
			return false
		}
	}
	return true
}

// chunks reads every chunk table of ChunksDir.
func (l *loader) chunks() (map[string]*Chunk, error) {
	names, err := fs.Glob(l.fsys, ChunksDir+"/*.yaml")
	if err != nil {
		return nil, err
	}
	out := make(map[string]*Chunk, len(names))
	for _, name := range names {
		b, err := l.read(name)
		if err != nil {
			return nil, err
		}
		c, err := ParseChunk(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dataPath(name), err)
		}
		out[strings.TrimSuffix(path.Base(name), ".yaml")] = c
	}
	return out, nil
}

// ZoneChunks returns the names of zone's chunks of kind, sorted, so a level draws from them the same way every time.
func (c *Content) ZoneChunks(zone, kind string) []string {
	var out []string
	for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
		if ch := c.Chunks[name]; ch.Zone == zone && ch.Kind == kind {
			out = append(out, name)
		}
	}
	return out
}

// ZoneBiomes returns the sub-biomes zone's chunks name, sorted, or none.
func (c *Content) ZoneBiomes(zone string) []string {
	var out []string
	for _, ch := range c.Chunks {
		if ch.Zone == zone && ch.Biome != "" && !slices.Contains(out, ch.Biome) {
			out = append(out, ch.Biome)
		}
	}
	slices.Sort(out)
	return out
}

// LessonChunk returns the name of the tutorial chunk teaching lesson, or "".
func (c *Content) LessonChunk(lesson string) string {
	for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
		if c.Chunks[name].Lesson == lesson {
			return name
		}
	}
	return ""
}

// wallReach returns how many tiles from a group's spot along its row the wall a wall worm of zone z lives in may stand, its reach less the spread of a group about its spot, and how many tiles thick the wall must be to hide it, or 0 when none of the zone's enemies lives in a wall.
func (c *Content) wallReach(z *Zone) (reach, thick int) {
	t := c.Room.TileSize
	for _, id := range z.Enemies {
		if e := c.Enemy(id); e != nil && e.Behavior == BehaviorWall {
			reach, thick = max(reach, e.Reach/t-groupSpread), max(thick, (e.Width+t-1)/t)
		}
	}
	return reach, thick
}

// groupSpread is how many tiles to either side of its spot a group of a level spreads its members.
const groupSpread = 4

// chunkFile names chunk name's file for errors.
func chunkFile(name string) string { return dataPath(ChunksDir + "/" + name + ".yaml") }

// checkChunks refuses a zone built as a level without the chunks its level needs, chunks of the main path or of side paths that differ in height, a branch that does not fit under every fork, and a chunk where the hero cannot get from its entry to everything in it and on to its exit, nor back from each place to the exit, the way the generator joins it.
func (c *Content) checkChunks(l *loader, zones map[string]int) error {
	for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
		ch := c.Chunks[name]
		bad := func(field, fix, format string, args ...any) error {
			line, col := loaderr.FindField(l.files[ChunksDir+"/"+name+".yaml"], field)
			return &loaderr.Error{File: chunkFile(name), Line: line, Column: col, Field: field, Problem: fmt.Sprintf(format, args...), Fix: fix}
		}
		i, ok := zones[ch.Zone]
		if !ok {
			return bad("zone", "name a zone of zones.yaml", "no zone %q", ch.Zone)
		}
		if c.Zones[i].Segments == 0 {
			return bad("zone", "give the zone segments in zones.yaml, or remove the chunk", "zone %s is not built as a level", ch.Zone)
		}
		if ch.TileSize != c.Room.TileSize {
			return bad("tileSize", "use the same tile size in every room and chunk", "tileSize %d differs from %d of %s", ch.TileSize, c.Room.TileSize, dataPath(RoomFile))
		}
		if ch.Kind == ChunkTutorial && i != 0 {
			return bad("zone", "teach the tutorial in the first zone", "a tutorial chunk of zone %s, which the first run does not open in", ch.Zone)
		}
		if (ch.Kind == ChunkPath || ch.Kind == ChunkFork) && (!strings.ContainsRune(ch.Tiles, GlyphGroup) || !strings.ContainsRune(ch.Tiles, GlyphPlace)) {
			return bad("tiles", "mark at least one group (g) and one place (o) in the segment", "a %s chunk without a group or a place, which leaves the level short of them", ch.Kind)
		}
		if reach, thick := c.wallReach(&c.Zones[i]); reach > 0 {
			// A worm of the group lives in the wall nearest it along its row, which must stand near enough for it to burst out at the hero and be thick enough to hide it.
			rows := ch.Rows()
			for y, row := range rows {
				for x := 0; x < len(row); x++ {
					if row[x] != GlyphGroup {
						continue
					}
					near := false
					for d := 1; d <= reach && !near; d++ {
						for _, dir := range []int{-1, 1} {
							n := 0
							for cx := x + dir*d; cx >= 0 && cx < len(row) && solidGlyph(row[cx]); cx += dir {
								n++
							}
							if n >= thick || n > 0 && (x+dir*(d+n) < 0 || x+dir*(d+n) >= len(row)) {
								near = true
							}
						}
					}
					if !near {
						return bad("tiles", "stand the group by a wall, or raise a wall within reach of it", "the group at row %d column %d has no wall %d tiles thick within %d tiles along its row for the zone's wall worms to live in", y, x, thick, reach)
					}
				}
			}
		}
	}
	for i := range c.Zones {
		z := &c.Zones[i]
		if z.Segments == 0 {
			continue
		}
		need := map[string]int{ChunkEntrance: 1, ChunkCamp: 1, ChunkDoor: 1, ChunkPath: 1}
		if z.Branches > 0 {
			need[ChunkFork], need[ChunkBranch] = 1, 1
		}
		if z.ShopRooms > 0 {
			need[ChunkShop] = 1
		}
		for _, kind := range slices.Sorted(maps.Keys(need)) {
			if len(c.ZoneChunks(z.ID, kind)) < need[kind] {
				return l.locate(ZonesFile, i, cellf("segments", "add a "+kind+" chunk of the zone to "+dataPath(ChunksDir), "zone %s has no %s chunk", z.ID, kind))
			}
		}
		if biomes := c.ZoneBiomes(z.ID); len(biomes) > 0 {
			// A level's stretch of each sub-biome draws its segments from that sub-biome's own.
			for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
				if ch := c.Chunks[name]; ch.Zone == z.ID && ch.Biome == "" {
					return &loaderr.Error{File: chunkFile(name), Field: "biome", Problem: fmt.Sprintf("names no sub-biome, unlike the zone's chunks of %v", biomes), Fix: "name the sub-biome of the chunk, as every chunk of its zone does"}
				}
			}
			for _, b := range biomes {
				for _, kind := range []string{ChunkPath, ChunkFork} {
					if kind == ChunkFork && z.Branches == 0 {
						continue
					}
					if !slices.ContainsFunc(c.ZoneChunks(z.ID, kind), func(n string) bool { return c.Chunks[n].Biome == b }) {
						return l.locate(ZonesFile, i, cellf("segments", "add a "+kind+" chunk of sub-biome "+b+" to "+dataPath(ChunksDir), "zone %s's sub-biome %s has no %s chunk", z.ID, b, kind))
					}
				}
			}
		}
		if z.Groups > z.Segments || z.Altars > z.Segments {
			return l.locate(ZonesFile, i, cellf("groups", "hold groups and altars to no more than one a segment", "%d groups and %d altars over %d segments, which may hold one each", z.Groups, z.Altars, z.Segments))
		}
		if forks := z.Branches + 1; z.Segments < forks+1 {
			return l.locate(ZonesFile, i, cellf("segments", "raise segments above branches plus two", "%d segments hold no path besides the %d forks of %d branches and one more a relic may open", z.Segments, forks, z.Branches))
		}
		var mainH, branchH int
		socketRow := -1
		var forks, branches []string
		for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
			ch := c.Chunks[name]
			if ch.Zone != z.ID {
				continue
			}
			h := len(ch.Rows())
			want := &mainH
			if !ch.Main() {
				want = &branchH
				branches = append(branches, name)
			} else if ch.Kind == ChunkFork {
				forks = append(forks, name)
			}
			if *want == 0 {
				*want = h
			}
			if ch.Main() {
				// The main path's chunks join side by side, so each walks in and out on the zone's one socket row.
				for _, sk := range []struct {
					field string
					row   int
					has   bool
				}{{"entry", ch.Entry, ch.Kind != ChunkEntrance}, {"exit", ch.Exit, ch.Kind != ChunkDoor}} {
					if !sk.has {
						continue
					}
					if socketRow < 0 {
						socketRow = sk.row
					}
					if sk.row != socketRow {
						return &loaderr.Error{File: chunkFile(name), Field: sk.field, Problem: fmt.Sprintf("%s row %d differs from row %d of the zone's other main path chunks", sk.field, sk.row, socketRow), Fix: "join every main path chunk of a zone on one row"}
					}
				}
			}

			if h != *want {
				return &loaderr.Error{File: chunkFile(name), Field: "tiles", Problem: fmt.Sprintf("%d rows tall, unlike the %d of the zone's other %s chunks", h, *want, map[bool]string{true: "main path", false: "branch"}[ch.Main()]), Fix: "make every chunk of the main path one height, and every branch one height"}
			}
		}
		for _, f := range forks {
			for _, b := range branches {
				fc, bc := c.Chunks[f], c.Chunks[b]
				if x := fc.Down - bc.Up; x < 0 || x+len(bc.Rows()[0]) > len(fc.Rows()[0]) {
					return &loaderr.Error{File: chunkFile(b), Field: "up", Problem: fmt.Sprintf("hung from fork %s's opening it reaches past the fork's sides", f), Fix: "narrow the branch, move its up or the fork's down, or widen the fork"}
				}
			}
		}
		if l.reach {
			if err := c.checkChunkReach(l, z, forks, branches); err != nil {
				return err
			}
		}
	}
	return nil
}

// ChunkRoom returns the room of a main-path chunk as the generator joins it: open ground of the chunk's height before and after it at its sockets, walls at both ends, and the branch below hung from a fork, or solid ground there for any other chunk. Its P stands at the entry, or the entrance's own, and its E past the exit, or the door's own. below is "" for no branch, and its height fills the band under the main path.
func (c *Content) ChunkRoom(name, below string, bandH int) *Room {
	ch := c.Chunks[name]
	rows := ch.Rows()
	w, h := len(rows[0]), len(rows)
	const pad = 3
	lines := make([][]byte, h+bandH)
	for y := range lines {
		lines[y] = []byte(strings.Repeat("#", w+2*pad))
	}
	for y, row := range rows {
		copy(lines[y][pad:], row)
	}
	if ch.Kind != ChunkEntrance {
		for y := 1; y <= ch.Entry; y++ {
			for x := 1; x < pad; x++ {
				lines[y][x] = GlyphEmpty
			}
		}
		lines[ch.Entry][1] = GlyphStart
	}
	if ch.Kind != ChunkDoor {
		for y := 1; y <= ch.Exit; y++ {
			for x := w + pad; x < w+2*pad-1; x++ {
				lines[y][x] = GlyphEmpty
			}
		}
		lines[ch.Exit][w+pad+1] = GlyphExit
	}
	if below != "" {
		bc := c.Chunks[below]
		x0 := pad + ch.Down - bc.Up
		for y, row := range bc.Rows() {
			copy(lines[h+y][x0:], row)
		}
	}
	out := make([]string, len(lines))
	for y := range lines {
		out[y] = string(lines[y])
	}
	return &Room{Version: roomVersion, Name: ch.Name, TileSize: ch.TileSize, Tiles: strings.Join(out, "\n") + "\n"}
}

// moveStart returns room with its P moved to column x of row y.
func moveStart(room *Room, x, y int) *Room {
	lines := room.Rows()
	sx, sy, _ := room.Find(GlyphStart)
	b := []byte(lines[sy])
	b[sx] = GlyphEmpty
	lines[sy] = string(b)
	b = []byte(lines[y])
	b[x] = GlyphStart
	lines[y] = string(b)
	out := *room
	out.Tiles = strings.Join(lines, "\n") + "\n"
	return &out
}

// checkChunkReach plays each main-path chunk of z joined as the generator joins it, each fork with each branch hung under it: the hero must get from the entry to every group, place, dummy and the exit, and from the place at the end of each branch back up to the exit. The rooms are played at once, one to a core.
func (c *Content) checkChunkReach(l *loader, z *Zone, forks, branches []string) error {
	bandH := 0
	if len(branches) > 0 {
		bandH = len(c.Chunks[branches[0]].Rows())
	}
	type job struct {
		room        *Room
		file, label string
		mainH       int
	}
	var jobs []job
	for _, name := range slices.Sorted(maps.Keys(c.Chunks)) {
		ch := c.Chunks[name]
		if ch.Zone != z.ID || !ch.Main() {
			continue
		}
		belows := []string{""}
		if ch.Kind == ChunkFork {
			belows = branches
		}
		for _, below := range belows {
			j := job{room: c.ChunkRoom(name, below, bandH), file: chunkFile(name), label: name, mainH: len(ch.Rows())}
			if below != "" {
				j.file, j.label = chunkFile(below), name+" over "+below
			}
			jobs = append(jobs, j)
		}
	}
	rooms := make([]*Room, len(jobs))
	for k, j := range jobs {
		rooms[k] = j.room
	}
	reached, err := reachAll(&c.Player, c.Player.movement(), rooms)
	if err != nil {
		return err
	}
	var backs []*Room
	var backOf []int
	for k, j := range jobs {
		for y, row := range j.room.Rows() {
			for x := 0; x < len(row); x++ {
				switch row[x] {
				case GlyphExit, GlyphGroup, GlyphPlace, GlyphDummy, GlyphSparring:
				default:
					continue
				}
				if !reached[k][y][x] {
					return &loaderr.Error{File: j.file, Field: "tiles", Problem: fmt.Sprintf("in %s, row %d column %d: the hero of %s cannot get to %q from the entry", j.label, y, x, dataPath(PlayerFile), row[x]),
						Expected: "every exit, group, place and dummy within the hero's runs and jumps", Fix: "lower its ledge or add a ledge to climb by"}
				}
				if row[x] == GlyphPlace && y >= j.mainH {
					backs, backOf = append(backs, moveStart(j.room, x, y)), append(backOf, k)
				}
			}
		}
	}
	back, err := reachAll(&c.Player, c.Player.movement(), backs)
	if err != nil {
		return err
	}
	for i, r := range backs {
		j := jobs[backOf[i]]
		ex, ey, _ := r.Find(GlyphExit)
		if !back[i][ey][ex] {
			px, py, _ := r.Find(GlyphStart)
			return &loaderr.Error{File: j.file, Field: "tiles", Problem: fmt.Sprintf("in %s, the hero at the place at row %d column %d cannot get back up to the exit", j.label, py, px),
				Expected: "a way back up from every side path", Fix: "add ledges to climb back by"}
		}
	}
	return nil
}

// reachAll returns what Reach finds for each room of rooms, in order, playing them at once, one to each of GOMAXPROCS.
func reachAll(p *Player, cfg platformer.Config, list []*Room) ([][][]bool, error) {
	out := make([][][]bool, len(list))
	errs := make([]error, len(list))
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup
	for i, r := range list {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			out[i], errs[i] = r.Reach(p, cfg)
		}()
	}
	wg.Wait()
	return out, errors.Join(errs...)
}
