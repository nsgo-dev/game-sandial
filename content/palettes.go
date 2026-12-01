package content

import (
	"fmt"
	"strconv"
)

// PaletteStop is a row of data/palettes.yaml: one time of day on a zone's card in art/style/time/, which grades a neutral color c to (l + (c − l) × Saturation) × Multiply + Add, with l its Rec. 709 luminance. A zone's rows are its stops in the order its rooms pass through them.
type PaletteStop struct {
	ID         string  `table:"id"`
	Zone       string  `table:"zone"`
	Multiply   Hex     `table:"multiply"`
	Add        Hex     `table:"add"`
	Saturation float64 `table:"saturation"`
}

// Hex is a color written #RRGGBB.
type Hex string

// RGB is a color's red, green and blue from 0 to 1.
type RGB [3]float64

// RGB returns the color, or black if it is not #RRGGBB, which loading refuses.
func (h Hex) RGB() RGB {
	c, _ := parseRGB(h)
	return c
}

func (p *PaletteStop) id() string { return p.ID }

func (p *PaletteStop) validate() error {
	if err := checkID(p.ID); err != nil {
		return err
	}
	if p.Zone == "" {
		return cellf("zone", "name a zone of zones.yaml", "zone is empty")
	}
	if _, err := parseRGB(p.Multiply); err != nil {
		return cellf("multiply", `write it as "#RRGGBB"`, "%v", err)
	}
	if _, err := parseRGB(p.Add); err != nil {
		return cellf("add", `write it as "#RRGGBB"`, "%v", err)
	}
	if p.Saturation < 0 {
		return cellf("saturation", "set it to zero or more, 1 keeping colors as painted", "saturation %v is negative", p.Saturation)
	}
	return nil
}

func parseRGB(s Hex) (RGB, error) {
	if len(s) != 7 || s[0] != '#' {
		return RGB{}, fmt.Errorf("color %q is not #RRGGBB", s)
	}
	v, err := strconv.ParseUint(string(s[1:]), 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("color %q is not #RRGGBB", s)
	}
	return RGB{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255}, nil
}

// Palette returns the stops of the zone of id, in order.
func (c *Content) Palette(zone string) []PaletteStop {
	var stops []PaletteStop
	for _, p := range c.Palettes {
		if p.Zone == zone {
			stops = append(stops, p)
		}
	}
	return stops
}

// PaletteStop returns the stop of id, or nil.
func (c *Content) PaletteStop(id string) *PaletteStop {
	for i := range c.Palettes {
		if c.Palettes[i].ID == id {
			return &c.Palettes[i]
		}
	}
	return nil
}

// checkPalettes refuses a stop of no zone, and a zone without the dawn and dusk a card has at least.
func (c *Content) checkPalettes(l *loader, zones map[string]int) error {
	if _, err := index(l, PalettesFile, c.Palettes, (*PaletteStop).id); err != nil {
		return err
	}
	stops := make([]int, len(c.Zones))
	for i, p := range c.Palettes {
		z, ok := zones[p.Zone]
		if !ok {
			return l.locate(PalettesFile, i, cellf("zone", "name a zone of zones.yaml", "no zone %q", p.Zone))
		}
		stops[z]++
	}
	for z, n := range stops {
		if n < 2 {
			return l.locate(ZonesFile, z, cellf("id", "give the zone the stops of its card in "+dataPath(PalettesFile)+", from its first time of day to its last", "zone %s has %d palette stops, want 2 or more", c.Zones[z].ID, n))
		}
	}
	return nil
}
