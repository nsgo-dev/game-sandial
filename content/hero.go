package content

import "fmt"

// heroVersion is the hero table schema version this game reads and writes.
const heroVersion = 1

// Hero is the protagonist's table, data/hero.yaml.
type Hero struct {
	// Version is the schema version; it must be 1.
	Version int `yaml:"version"`
	// Width and Height are the hero's collision box in game points.
	Width  int `yaml:"width"`
	Height int `yaml:"height"`
}

// ParseHero decodes and validates a hero table.
func ParseHero(data []byte) (Hero, error) {
	var h Hero
	if err := decodeStrict(data, &h); err != nil {
		return Hero{}, fmt.Errorf("hero: %w", err)
	}
	if err := h.validate(); err != nil {
		return Hero{}, err
	}
	return h, nil
}

// EncodeHero writes h in the canonical form ParseHero reads back byte for byte.
func EncodeHero(h Hero) ([]byte, error) {
	if err := h.validate(); err != nil {
		return nil, err
	}
	return encode(h)
}

func (h Hero) validate() error {
	if h.Version != heroVersion {
		return fmt.Errorf("hero: unsupported version %d (want %d)", h.Version, heroVersion)
	}
	if h.Width <= 0 || h.Height <= 0 {
		return fmt.Errorf("hero: size %dx%d must be positive", h.Width, h.Height)
	}
	return nil
}
