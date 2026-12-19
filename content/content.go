// Package content loads the tables in data/ into typed content and refuses tables that break the game's rules, so a bad edit fails a test instead of a run.
package content

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/nsgo-game/pkg/datatable"
	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo-game/pkg/loot"
	"github.com/nsgo-dev/nsgo-game/pkg/platformer"
	"go.yaml.in/yaml/v3"
)

// The table files Load reads.
const (
	RoomFile       = "room.yaml"
	PlayerFile     = "player.yaml"
	WeaponsFile    = "weapons.yaml"
	EnemiesFile    = "enemies.yaml"
	EnhancedFile   = "enhanced.yaml"
	RelicsFile     = "relics.yaml"
	TagsFile       = "relictags.yaml"
	SetsFile       = "sets.yaml"
	EconomyFile    = "economy.yaml"
	ZonesFile      = "zones.yaml"
	RewardsFile    = "rewards.yaml"
	DummiesFile    = "dummies.yaml"
	EncountersFile = "encounters.yaml"
	StatusesFile   = "statuses.yaml"
	BossesFile     = "bosses.yaml"
	PalettesFile   = "palettes.yaml"
	TerrainFile    = "terrain.yaml"
	EventsFile     = "events.yaml"
	// LayoutsDir holds the room tables a run's route is built of, each named by its file without the extension.
	LayoutsDir = "rooms"
)

// Content is everything a run is built from.
type Content struct {
	// Room is the room a run of one room plays, where tests try the moves on dummies and the zone's enemies.
	Room     *Room
	Player   Player
	Movement platformer.Config
	Weapons  []Weapon
	// Dummies are the targets test rooms stand.
	Dummies []Dummy
	// Enemies are the rows of enemies.yaml, then the enhanced enemies enhanced.yaml makes of them.
	Enemies  []Enemy
	Bosses   []Boss
	Relics   []Relic
	Tags     []Tag
	Sets     []SetTier
	Statuses Statuses
	Terrain  Terrain
	Economy  Economy
	// Zones are in the order a run crosses them.
	Zones []Zone
	// Palettes are the time-of-day stops of every zone; Palette picks one zone's.
	Palettes []PaletteStop
	// Rewards is the document of rewards.yaml, and RewardLibrary its compiled tables that a loot.Roller rolls.
	Rewards       *loot.Document
	RewardLibrary *loot.Library
	Encounters    []Encounter
	Events        []Event
	// Unlocks are what progress outside runs adds to them.
	Unlocks []Unlock
	// Tiers are the echo tiers, from echo 1 up, and Echo what those up to the run's tier change that the tables do not hold, as AtEcho sets it.
	Tiers []Tier
	Echo  Echo
	// Lessons are the tutorial rooms a player's first run opens with, in order.
	Lessons []Lesson
	// Passages are the rest passages after each zone's boss but the last's.
	Passages []Passage
	// Moves name every move that can hit the hero, each with a tip on how to avoid it.
	Moves []Move
	// Camera is how much of the world the view shows and how it follows the hero.
	Camera Camera
	// Feedback is how hits look and shake.
	Feedback Feedback
	// Layouts are the rooms of data/rooms/ by name, which encounters and the other rooms of a route are played on.
	Layouts map[string]*Room
	// Chunks are the chunks of data/chunks/ by name, which the levels of zones built as levels are joined from.
	Chunks map[string]*Chunk
	// baseEnemies is how many of Enemies come from enemies.yaml.
	baseEnemies int
}

// Load reads and checks the tables in fsys, all but whether the hero can get around every room and chunk, which Check adds. Every error names the file, and the line and field where the file has one.
func Load(fsys fs.FS) (*Content, error) {
	return load(fsys, false)
}

// Check is Load with the reach checks too: it refuses a room or chunk whose exit, spawn points, groups, places, dummies or enemies the hero cannot get to. Playing every move from every tile costs minutes of CPU, so the content tests run it once for every change instead of every load paying for it; the game and bots load the same embedded tables the tests passed.
func Check(fsys fs.FS) error {
	_, err := load(fsys, true)
	return err
}

func load(fsys fs.FS, reach bool) (*Content, error) {
	l := &loader{fsys: fsys, files: map[string][]byte{}, reach: reach}
	var c Content
	var err error
	if b, err := l.read(RoomFile); err != nil {
		return nil, err
	} else if c.Room, err = ParseRoom(b); err != nil {
		return nil, fmt.Errorf("%s: %w", dataPath(RoomFile), err)
	}
	if c.Player, err = loadSingle[Player](l, PlayerFile); err != nil {
		return nil, err
	}
	if c.Weapons, err = loadRows[Weapon](l, WeaponsFile); err != nil {
		return nil, err
	}
	if c.Dummies, err = loadRows[Dummy](l, DummiesFile); err != nil {
		return nil, err
	}
	if c.Enemies, err = loadRows[Enemy](l, EnemiesFile); err != nil {
		return nil, err
	}
	if rows, err := loadRows[Enhancement](l, EnhancedFile); err != nil {
		return nil, err
	} else if err := c.addEnhanced(l, rows); err != nil {
		return nil, err
	}
	if c.Bosses, err = loadRows[Boss](l, BossesFile); err != nil {
		return nil, err
	}
	if c.Relics, err = loadRows[Relic](l, RelicsFile); err != nil {
		return nil, err
	}
	if c.Tags, err = loadRows[Tag](l, TagsFile); err != nil {
		return nil, err
	}
	if c.Sets, err = loadRows[SetTier](l, SetsFile); err != nil {
		return nil, err
	}
	if c.Statuses, err = loadSingle[Statuses](l, StatusesFile); err != nil {
		return nil, err
	}
	if c.Terrain, err = loadSingle[Terrain](l, TerrainFile); err != nil {
		return nil, err
	}
	if c.Economy, err = loadSingle[Economy](l, EconomyFile); err != nil {
		return nil, err
	}
	if c.Zones, err = loadRows[Zone](l, ZonesFile); err != nil {
		return nil, err
	}
	if c.Palettes, err = loadRows[PaletteStop](l, PalettesFile); err != nil {
		return nil, err
	}
	b, err := l.read(RewardsFile)
	if err != nil {
		return nil, err
	}
	if c.Rewards, err = loot.Parse(b); err != nil {
		return nil, loaderr.WithFile(err, dataPath(RewardsFile))
	}
	if c.RewardLibrary, err = loot.New(c.Rewards); err != nil {
		return nil, loaderr.WithFile(err, dataPath(RewardsFile))
	}
	if c.Encounters, err = loadRows[Encounter](l, EncountersFile); err != nil {
		return nil, err
	}
	if b, err := l.read(EventsFile); err != nil {
		return nil, err
	} else if c.Events, err = ParseEvents(b); err != nil {
		return nil, loaderr.WithFile(err, dataPath(EventsFile))
	}
	if c.Unlocks, err = loadRows[Unlock](l, UnlocksFile); err != nil {
		return nil, err
	}
	if c.Tiers, err = loadRows[Tier](l, DifficultyFile); err != nil {
		return nil, err
	}
	if c.Lessons, err = loadRows[Lesson](l, LessonsFile); err != nil {
		return nil, err
	}
	if c.Passages, err = loadRows[Passage](l, PassagesFile); err != nil {
		return nil, err
	}
	if c.Moves, err = loadRows[Move](l, MovesFile); err != nil {
		return nil, err
	}
	if c.Camera, err = loadSingle[Camera](l, CameraFile); err != nil {
		return nil, err
	}
	if c.Feedback, err = loadSingle[Feedback](l, FeedbackFile); err != nil {
		return nil, err
	}
	c.Echo = Echo{DamageTaken: 1}
	if c.Layouts, err = l.layouts(); err != nil {
		return nil, err
	}
	if c.Chunks, err = l.chunks(); err != nil {
		return nil, err
	}
	if err := c.check(l); err != nil {
		return nil, err
	}
	c.Movement = c.Player.movement()
	return &c, nil
}

// Default returns the content embedded from data/, which the tests keep valid.
func Default() *Content {
	c, err := Load(data.FS)
	if err != nil {
		panic(err)
	}
	return c
}

// Weapon returns the weapon of id, or nil.
func (c *Content) Weapon(id string) *Weapon {
	for i := range c.Weapons {
		if c.Weapons[i].ID == id {
			return &c.Weapons[i]
		}
	}
	return nil
}

// Dummy returns the dummy of id, or nil.
func (c *Content) Dummy(id string) *Dummy {
	for i := range c.Dummies {
		if c.Dummies[i].ID == id {
			return &c.Dummies[i]
		}
	}
	return nil
}

// Enemy returns the enemy of id, or nil.
func (c *Content) Enemy(id string) *Enemy {
	for i := range c.Enemies {
		if c.Enemies[i].ID == id {
			return &c.Enemies[i]
		}
	}
	return nil
}

// Relic returns the relic of id, or nil.
func (c *Content) Relic(id string) *Relic {
	for i := range c.Relics {
		if c.Relics[i].ID == id {
			return &c.Relics[i]
		}
	}
	return nil
}

// Zone returns the zone of id, or nil.
func (c *Content) Zone(id string) *Zone {
	for i := range c.Zones {
		if c.Zones[i].ID == id {
			return &c.Zones[i]
		}
	}
	return nil
}

// layouts reads every room table of LayoutsDir.
func (l *loader) layouts() (map[string]*Room, error) {
	names, err := fs.Glob(l.fsys, LayoutsDir+"/*.yaml")
	if err != nil {
		return nil, err
	}
	out := make(map[string]*Room, len(names))
	for _, name := range names {
		b, err := l.read(name)
		if err != nil {
			return nil, err
		}
		r, err := ParseRoom(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", dataPath(name), err)
		}
		out[strings.TrimSuffix(path.Base(name), ".yaml")] = r
	}
	return out, nil
}

// dataPath is how errors name a table: by its path from the repository root, where it is edited.
func dataPath(name string) string { return "data/" + name }

// loader reads the tables and keeps their bytes, so a check that spans tables can point at the line it refuses.
type loader struct {
	fsys  fs.FS
	files map[string][]byte
	// reach is whether to run the reach checks, which Check asks for.
	reach bool
}

func (l *loader) read(name string) ([]byte, error) {
	b, err := fs.ReadFile(l.fsys, name)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dataPath(name), err)
	}
	l.files[name] = b
	return b, nil
}

// loadRows reads a versioned data table of T rows, refusing unknown and duplicate fields, and validates each row.
func loadRows[T any](l *loader, name string) ([]T, error) {
	b, err := l.read(name)
	if err != nil {
		return nil, err
	}
	rows, err := datatable.LoadYAML[T](dataPath(name), b)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if v, ok := any(&rows[i]).(validator); ok {
			if err := v.validate(); err != nil {
				return nil, l.locate(name, i, err)
			}
		}
	}
	return rows, nil
}

// loadSingle reads a table that holds one row, such as the player's.
func loadSingle[T any](l *loader, name string) (T, error) {
	var zero T
	rows, err := loadRows[T](l, name)
	if err != nil {
		return zero, err
	}
	if len(rows) != 1 {
		return zero, &loaderr.Error{File: dataPath(name), Field: "rows", Problem: fmt.Sprintf("has %d rows", len(rows)), Expected: "exactly one row", Fix: "keep one row in the table"}
	}
	return rows[0], nil
}

// validator is a row that checks its own cells.
type validator interface {
	validate() error
}

// fieldError is a problem with one cell of a row, which loader.locate places in the file.
type fieldError struct {
	field, problem, fix string
}

func (e *fieldError) Error() string { return e.field + ": " + e.problem }

func cellf(field, fix, format string, args ...any) error {
	return &fieldError{field: field, problem: fmt.Sprintf(format, args...), fix: fix}
}

// locate turns a problem with row i of a table into a *loaderr.Error naming the file, the line of the cell, or of the row when the cell is left out, and the field.
func (l *loader) locate(name string, row int, err error) error {
	field, problem, fix := "", err.Error(), ""
	var fe *fieldError
	if errors.As(err, &fe) {
		field, problem, fix = fe.field, fe.problem, fe.fix
	}
	path := loaderr.Path("rows", row)
	if field != "" {
		path = loaderr.Path("rows", row, field)
	}
	data := l.files[name]
	line, col := loaderr.FindField(data, path)
	if line == 0 {
		line, col = loaderr.FindField(data, loaderr.Path("rows", row))
	}
	return &loaderr.Error{File: dataPath(name), Line: line, Column: col, Field: path, Problem: fmt.Sprintf("row %d: %s", row+1, problem), Fix: fix}
}

// decodeStrict decodes one YAML document into v, refusing unknown fields and a second document.
func decodeStrict(data []byte, v any) error {
	if len(bytes.TrimSpace(data)) == 0 {
		return errors.New("empty document")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("decode: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing YAML document")
		}
		return fmt.Errorf("decode: %w", err)
	}
	return nil
}

// encode writes v as 2-space YAML with its fields in declaration order.
func encode(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		_ = enc.Close()
		return nil, fmt.Errorf("encode: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return buf.Bytes(), nil
}
