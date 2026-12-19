package sim

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// PlaceKind is what a place of a level holds.
type PlaceKind uint8

const (
	// PlaceAltar offers the reward a combat room gave: a relic choice, or parts or a heal.
	PlaceAltar PlaceKind = iota + 1
	// PlaceShop opens a shop, and PlaceCamp heals the hero before the boss door; both save the run.
	PlaceShop
	PlaceCamp
	// PlaceChest, PlaceEvent and PlaceTimedDoor end side paths: a chest's relic choice or weapon, an event, and a door that opens on a challenge's reward only while the zone is young.
	PlaceChest
	PlaceEvent
	PlaceTimedDoor
)

// String returns "altar", "shop", "camp", "chest", "event" or "timed_door".
func (k PlaceKind) String() string {
	switch k {
	case PlaceAltar:
		return "altar"
	case PlaceShop:
		return "shop"
	case PlaceCamp:
		return "camp"
	case PlaceChest:
		return "chest"
	case PlaceEvent:
		return "event"
	case PlaceTimedDoor:
		return "timed_door"
	}
	return ""
}

// Level is a zone's level as the seed joins it from the zone's chunks: one room from the zone's entrance to the boss door, its groups of enemies and its places.
type Level struct {
	Room *content.Room
	// Segments are the chunks of the main path in order, then the branches.
	Segments []Segment
	Groups   []Group
	Places   []PlaceSpot
	// Gates are the tiles the run opens: a tutorial segment's, once its lesson is done, and the mouth of a side path past the zone's branches, once a relic adds one.
	Gates []Gate
}

// Segment is one chunk of a level, standing from column X0 up to X1 and row Y0 up to Y1.
type Segment struct {
	Chunk string
	Kind  string
	// Biome is the chunk's sub-biome, the look of its stretch of the level.
	Biome          string
	X0, X1, Y0, Y1 int
	// Lesson is what a tutorial segment teaches.
	Lesson *content.Lesson
}

// Group is a group of enemies asleep at a spot until it sees the hero: the enemies of an encounter's waves together.
type Group struct {
	Col, Row  int
	Encounter string
	Enemies   []string
	Elite     bool
}

// PlaceSpot is a place of a level, standing on the floor at Col, Row. Rank numbers a side path's place from 1, and is 0 on the main path; Mouth is the segment of the fork it is entered from.
type PlaceSpot struct {
	Kind     PlaceKind
	Col, Row int
	Rank     int
	Mouth    int
}

// Gate is the tiles of one gate, shut while the run has not opened it: those of the tutorial segment teaching Lesson, or of the side path of Rank.
type Gate struct {
	Cols, Rows []int
	Lesson     string
	Rank       int
}

// segmentAt returns the segment holding column col and row, or -1.
func (l *Level) segmentAt(col, row int) int {
	for i, s := range l.Segments {
		if col >= s.X0 && col <= s.X1 && row >= s.Y0 && row <= s.Y1 {
			return i
		}
	}
	return -1
}

// Key names the level by its chunks, groups and places, so a save whose seed the content now joins differently is refused.
func (l *Level) Key() string {
	var b strings.Builder
	for _, s := range l.Segments {
		b.WriteString(s.Chunk + ",")
	}
	for _, g := range l.Groups {
		fmt.Fprintf(&b, "%s@%d.%d,", g.Encounter, g.Col, g.Row)
	}
	for _, p := range l.Places {
		fmt.Fprintf(&b, "%s@%d.%d,", p.Kind, p.Col, p.Row)
	}
	return b.String()
}

// buildLevel joins zone's level: the entrance, the tutorial segments when tutorial is set, the zone's segments of path and fork in an order rng draws with its shops spread among them, the camp and the boss door, each fork with a branch hung under it ending at a place. One fork more than the zone's branches leads to a side path whose mouth stays shut until a relic opens it. Of the segments' spots, rng picks those that hold groups and altars; echo adds elites as the echo tier asks, drawn apart so a tier changes nothing else of the level.
func buildLevel(c *content.Content, zone int, rng, echo *random.Stream, tutorial bool) (*Level, error) {
	z := &c.Zones[zone]
	var regular, elite []*content.Encounter
	for _, e := range c.ZoneEncounters(z.ID) {
		if c.Elite(e) {
			elite = append(elite, e)
		} else {
			regular = append(regular, e)
		}
	}
	if len(regular) == 0 {
		return nil, fmt.Errorf("sim: zone %s has no encounters", z.ID)
	}
	// The main path runs through the zone's sub-biomes in stretches, in an order the seed draws, each drawing its chunks from its own.
	biomes := c.ZoneBiomes(z.ID)
	if len(biomes) > 1 {
		random.Shuffle(rng, biomes)
	}
	of := func(kind, biome string) []string {
		names := c.ZoneChunks(z.ID, kind)
		if in := slices.DeleteFunc(slices.Clone(names), func(n string) bool { return c.Chunks[n].Biome != biome }); len(in) > 0 {
			return in
		}
		return names
	}
	pick := func(kind, biome string) string {
		names := of(kind, biome)
		return names[rng.Intn(len(names))]
	}
	stretch := func(i, n int) string {
		if len(biomes) == 0 {
			return ""
		}
		return biomes[min(i*len(biomes)/max(n, 1), len(biomes)-1)]
	}
	forks := z.Branches + 1
	kinds := make([]string, z.Segments)
	for i := range kinds {
		kinds[i] = content.ChunkPath
		if i < forks {
			kinds[i] = content.ChunkFork
		}
	}
	random.Shuffle(rng, kinds)
	var segs []string
	for i, k := range kinds {
		b := stretch(i, len(kinds))
		name := pick(k, b)
		for len(segs) > 0 && name == segs[len(segs)-1] && len(of(k, b)) > 1 {
			name = pick(k, b)
		}
		segs = append(segs, name)
	}
	main := []string{pick(content.ChunkEntrance, stretch(0, 1))}
	if tutorial {
		for _, l := range c.Lessons {
			main = append(main, c.LessonChunk(l.ID))
		}
	}
	for i, name := range segs {
		main = append(main, name)
		for k := 1; k <= z.ShopRooms; k++ {
			if i+1 == k*len(segs)/(z.ShopRooms+1) {
				main = append(main, pick(content.ChunkShop, c.Chunks[name].Biome))
			}
		}
	}
	last := stretch(len(biomes)-1, len(biomes))
	main = append(main, pick(content.ChunkCamp, last), pick(content.ChunkDoor, last))

	mainH := len(c.Chunks[main[0]].Rows())
	bandH := 0
	if bs := c.ZoneChunks(z.ID, content.ChunkBranch); len(bs) > 0 && forks > 0 {
		bandH = len(c.Chunks[bs[0]].Rows())
	}
	width := 2
	for _, name := range main {
		width += len(c.Chunks[name].Rows()[0])
	}
	grid := make([][]byte, mainH+bandH)
	for y := range grid {
		grid[y] = []byte(strings.Repeat(string(content.GlyphGround), width))
	}
	lv := &Level{}
	// groupSpots and placeSpots gather the main path's spots, which the level then draws its groups and altars from.
	var groupSpots, placeSpots [][2]int
	ranks := make([]int, forks)
	for i := range ranks {
		ranks[i] = i + 1
	}
	random.Shuffle(rng, ranks)
	x, fork := 1, 0
	lesson := 0
	for _, name := range main {
		ch := c.Chunks[name]
		rows := ch.Rows()
		w := len(rows[0])
		seg := Segment{Chunk: name, Kind: ch.Kind, Biome: ch.Biome, X0: x, X1: x + w - 1, Y0: 0, Y1: mainH - 1}
		if ch.Kind == content.ChunkTutorial {
			seg.Lesson = &c.Lessons[lesson]
			lesson++
		}
		for y, row := range rows {
			for cx := 0; cx < w; cx++ {
				g := row[cx]
				switch g {
				case content.GlyphGroup:
					groupSpots = append(groupSpots, [2]int{x + cx, y})
					g = content.GlyphEmpty
				case content.GlyphPlace:
					switch ch.Kind {
					case content.ChunkShop:
						lv.Places = append(lv.Places, PlaceSpot{Kind: PlaceShop, Col: x + cx, Row: y})
					case content.ChunkCamp:
						lv.Places = append(lv.Places, PlaceSpot{Kind: PlaceCamp, Col: x + cx, Row: y})
					default:
						placeSpots = append(placeSpots, [2]int{x + cx, y})
					}
					g = content.GlyphEmpty
				case content.GlyphGate:
					lv.addGate(x+cx, y, ch.Lesson, 0)
				}
				grid[y][x+cx] = g
			}
		}
		lv.Segments = append(lv.Segments, seg)
		if ch.Kind == content.ChunkFork && bandH > 0 {
			rank := ranks[fork]
			fork++
			bname := pick(content.ChunkBranch, ch.Biome)
			bc := c.Chunks[bname]
			bx := x + ch.Down - bc.Up
			bseg := Segment{Chunk: bname, Kind: bc.Kind, Biome: bc.Biome, X0: bx, X1: bx + len(bc.Rows()[0]) - 1, Y0: mainH, Y1: mainH + bandH - 1}
			kind := branchPlace(z, rng)
			for y, row := range bc.Rows() {
				for cx := 0; cx < len(row); cx++ {
					g := row[cx]
					switch g {
					case content.GlyphGroup:
						// A side path is guarded lighter, by an encounter's first wave, one a mirror shade leads only over water.
						fit := regular
						if !wet(bc.Rows(), cx, y) {
							fit = slices.DeleteFunc(slices.Clone(regular), func(e *content.Encounter) bool { return mirrors(c, e.Waves()[0]) })
						}
						e := fit[rng.Intn(len(fit))]
						lv.Groups = append(lv.Groups, Group{Col: bx + cx, Row: mainH + y, Encounter: e.ID, Enemies: e.Waves()[0]})
						g = content.GlyphEmpty
					case content.GlyphPlace:
						lv.Places = append(lv.Places, PlaceSpot{Kind: kind, Col: bx + cx, Row: mainH + y, Rank: rank, Mouth: len(lv.Segments) - 1})
						g = content.GlyphEmpty
					}
					grid[mainH+y][bx+cx] = g
				}
			}
			lv.Segments = append(lv.Segments, bseg)
			if rank > z.Branches {
				// The fork's mouth is shut over its floor until a relic opens the side path.
				for cx := ch.Down; cx < ch.Down+3; cx++ {
					for y := mainH - 2; y < mainH; y++ {
						if grid[y][x+cx] != content.GlyphGround {
							grid[y][x+cx] = content.GlyphGate
							lv.addGate(x+cx, y, "", rank)
						}
					}
				}
			}
		}
		x += w
	}

	random.Shuffle(rng, placeSpots)
	for _, p := range placeSpots[:min(z.Altars, len(placeSpots))] {
		lv.Places = append(lv.Places, PlaceSpot{Kind: PlaceAltar, Col: p[0], Row: p[1]})
	}
	random.Shuffle(rng, groupSpots)
	spare := groupSpots[min(z.Groups, len(groupSpots)):]
	groupSpots = groupSpots[:min(z.Groups, len(groupSpots))]
	random.Shuffle(rng, regular)
	random.Shuffle(rng, elite)
	elites := 0
	if len(elite) > 0 {
		elites = min(z.EliteRooms+c.Echo.EliteRooms, len(groupSpots))
	}
	// A regular group is one wave of an encounter, the waves of the zone's encounters dealt out in turn; an elite group is its whole encounter, the elite and the few it leads.
	var waves []Group
	for _, e := range regular {
		for _, w := range e.Waves() {
			waves = append(waves, Group{Encounter: e.ID, Enemies: w})
		}
	}
	random.Shuffle(rng, waves)
	gs := make([]Group, len(groupSpots))
	for i := range groupSpots {
		var g Group
		if i < elites {
			e := elite[i%len(elite)]
			g = Group{Encounter: e.ID, Elite: true}
			for _, w := range e.Waves() {
				g.Enemies = append(g.Enemies, w...)
			}
		} else {
			g = waves[(i-elites)%len(waves)]
			g.Enemies = slices.Clone(g.Enemies)
			if len(z.Elites) > 0 && c.Echo.CombatElites > 0 && echo.Float64() < c.Echo.CombatElites {
				el := z.Elites[echo.Intn(len(z.Elites))]
				g.Encounter, g.Enemies = g.Encounter+"+"+el, append(g.Enemies, el)
			}
		}
		gs[i] = g
	}
	lv.Groups = append(lv.Groups, placeGroups(c, grid, gs, groupSpots, spare)...)
	slices.SortStableFunc(lv.Groups, func(a, b Group) int { return a.Col - b.Col })
	slices.SortStableFunc(lv.Places, func(a, b PlaceSpot) int { return a.Col - b.Col })

	lines := make([]string, len(grid))
	for y := range grid {
		grid[y][0], grid[y][width-1] = content.GlyphGround, content.GlyphGround
		lines[y] = string(grid[y])
	}
	lv.Room = &content.Room{Version: 1, Name: z.Name, TileSize: c.Room.TileSize, Tiles: strings.Join(lines, "\n") + "\n"}
	if err := lv.Room.Validate(); err != nil {
		return nil, fmt.Errorf("sim: the level of zone %s: %w", z.ID, err)
	}
	return lv, nil
}

// addGate adds tile x, y to the gate of lesson or rank, starting it if it is the first.
func (l *Level) addGate(x, y int, lesson string, rank int) {
	for i := range l.Gates {
		if g := &l.Gates[i]; g.Lesson == lesson && g.Rank == rank {
			g.Cols, g.Rows = append(g.Cols, x), append(g.Rows, y)
			return
		}
	}
	l.Gates = append(l.Gates, Gate{Cols: []int{x}, Rows: []int{y}, Lesson: lesson, Rank: rank})
}

// branchPlace draws what a side path of zone ends at by its event, chest and challenge weights.
func branchPlace(z *content.Zone, rng *random.Stream) PlaceKind {
	roll := rng.Float64() * (z.EventWeight + z.ChestWeight + z.ChallengeWeight)
	switch {
	case roll < z.EventWeight:
		return PlaceEvent
	case roll < z.EventWeight+z.ChestWeight:
		return PlaceChest
	}
	return PlaceTimedDoor
}

// wet reports whether the spot at column x of row y stands on water.
func wet[T string | []byte](rows []T, x, y int) bool {
	return y+1 < len(rows) && rows[y+1][x] == content.GlyphWater
}

// mirrors reports whether any of the enemies lives in water's reflection, as a mirror shade does.
func mirrors(c *content.Content, ids []string) bool {
	return slices.ContainsFunc(ids, func(id string) bool {
		e := c.Enemy(id)
		return e != nil && e.Behavior == content.BehaviorMirror
	})
}

// placeGroups stands each of groups at one of spots: a group a mirror shade is in at one over water, trading the last spot still free for a spare one over water when no spot drawn is, and the others at the spots left in order. A mirror shade finding no water stays out of its group.
func placeGroups(c *content.Content, grid [][]byte, groups []Group, spots, spare [][2]int) []Group {
	spots = slices.Clone(spots)
	taken := make([]bool, len(spots))
	at := make([]int, len(groups))
	free := func(ok func(p [2]int) bool) int {
		for k, p := range spots {
			if !taken[k] && ok(p) {
				return k
			}
		}
		return -1
	}
	for i, g := range groups {
		at[i] = -1
		if !mirrors(c, g.Enemies) {
			continue
		}
		k := free(func(p [2]int) bool { return wet(grid, p[0], p[1]) })
		if k < 0 {
			if j := slices.IndexFunc(spare, func(p [2]int) bool { return wet(grid, p[0], p[1]) }); j >= 0 {
				for k = len(spots) - 1; taken[k]; k-- {
				}
				spots[k] = spare[j]
				spare = slices.Delete(slices.Clone(spare), j, j+1)
			}
		}
		if k < 0 {
			groups[i].Enemies = slices.DeleteFunc(slices.Clone(g.Enemies), func(id string) bool { return mirrors(c, []string{id}) })
			continue
		}
		taken[k], at[i] = true, k
	}
	out := make([]Group, 0, len(groups))
	for i, g := range groups {
		if at[i] < 0 {
			at[i] = free(func([2]int) bool { return true })
			taken[at[i]] = true
		}
		if len(g.Enemies) > 0 {
			g.Col, g.Row = spots[at[i]][0], spots[at[i]][1]
			out = append(out, g)
		}
	}
	return out
}
