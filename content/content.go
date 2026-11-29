// Package content loads the tables in data/ into typed content and refuses tables that break the game's rules, so a bad edit fails a test instead of a run.
package content

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"

	"github.com/nsgo-dev/game/pkg/platformer"
	"github.com/oneo-me/game-test-02/data"
	"go.yaml.in/yaml/v3"
)

// The table files Load reads.
const (
	RoomFile     = "room.yaml"
	HeroFile     = "hero.yaml"
	MovementFile = "movement.yaml"
)

// Content is everything a run is built from.
type Content struct {
	Room     *Room
	Hero     Hero
	Movement platformer.Config
}

// Load reads and checks the tables in fsys.
func Load(fsys fs.FS) (*Content, error) {
	read := func(name string) ([]byte, error) {
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("data/%s: %w", name, err)
		}
		return b, nil
	}
	var c Content
	b, err := read(RoomFile)
	if err != nil {
		return nil, err
	}
	if c.Room, err = ParseRoom(b); err != nil {
		return nil, fmt.Errorf("data/%s: %w", RoomFile, err)
	}
	if b, err = read(HeroFile); err != nil {
		return nil, err
	}
	if c.Hero, err = ParseHero(b); err != nil {
		return nil, fmt.Errorf("data/%s: %w", HeroFile, err)
	}
	if b, err = read(MovementFile); err != nil {
		return nil, err
	}
	if c.Movement, err = platformer.ParseConfig(b); err != nil {
		return nil, fmt.Errorf("data/%s: %w", MovementFile, err)
	}
	if err := c.check(); err != nil {
		return nil, err
	}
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

// check reports a rule that spans tables.
func (c *Content) check() error {
	tile := c.Room.TileSize
	// The hero must fit through a gap one tile wide and stand under a ledge two tiles above the floor.
	if c.Hero.Width >= tile {
		return fmt.Errorf("data/%s: hero width %d does not fit through a %d-point gap of data/%s", HeroFile, c.Hero.Width, tile, RoomFile)
	}
	if c.Hero.Height >= 2*tile {
		return fmt.Errorf("data/%s: hero height %d does not fit under a ledge two %d-point tiles up in data/%s", HeroFile, c.Hero.Height, tile, RoomFile)
	}
	return nil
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
