package content

import (
	"fmt"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
)

// PassagesFile holds the rest passage after each zone's boss but the last: the story fragment it plays.
const PassagesFile = "passages.yaml"

// LayoutPassage is the rest passage's room: open ground to walk from the beaten boss to the next zone, with the memory keeper waiting on it.
const LayoutPassage = "passage"

// Passage is a row of data/passages.yaml: the passage leaving Zone for the zone after it.
type Passage struct {
	// Zone is the id of the zone the passage leaves.
	Zone string `table:"zone"`
	// Story is the fragment the passage plays, one line each.
	Story []string `table:"story"`
	// Placeholder marks text kept until the story is written.
	Placeholder bool `table:"placeholder"`
}

func (p *Passage) id() string { return p.Zone }

func (p *Passage) validate() error {
	if len(p.Story) == 0 {
		return cellf("story", "write at least one line of the fragment", "story is empty")
	}
	for _, s := range p.Story {
		if s == "" {
			return cellf("story", "remove the empty line", "story has an empty line")
		}
	}
	return nil
}

// Passage returns the passage leaving zone, or nil after the last zone.
func (c *Content) Passage(zone string) *Passage {
	for i := range c.Passages {
		if c.Passages[i].Zone == zone {
			return &c.Passages[i]
		}
	}
	return nil
}

// checkPassages refuses a zone but the last without its passage, a passage after the last zone or of no zone, and a passage room without its start, its exit and the memory keeper alone among the stations.
func (c *Content) checkPassages(l *loader, zones map[string]int) error {
	rows, err := index(l, PassagesFile, c.Passages, (*Passage).id)
	if err != nil {
		return err
	}
	for i := range c.Passages {
		z, ok := zones[c.Passages[i].Zone]
		switch {
		case !ok:
			return l.locate(PassagesFile, i, cellf("zone", "name a zone of zones.yaml", "no zone %q", c.Passages[i].Zone))
		case z == len(c.Zones)-1:
			return l.locate(PassagesFile, i, cellf("zone", "remove the row: the run ends with the last zone's boss", "%s is the last zone", c.Passages[i].Zone))
		}
	}
	for _, z := range c.Zones[:max(len(c.Zones)-1, 0)] {
		if _, ok := rows[z.ID]; !ok {
			return &loaderr.Error{File: dataPath(PassagesFile), Field: "rows", Problem: fmt.Sprintf("no passage after %s", z.ID), Fix: "add a row for the zone"}
		}
	}
	file := dataPath(LayoutsDir + "/" + LayoutPassage + ".yaml")
	room := c.Layouts[LayoutPassage]
	if room == nil {
		return &loaderr.Error{File: file, Problem: "missing", Expected: "the layout of the rest passage", Fix: "add the room table"}
	}
	for _, g := range []byte{GlyphStart, GlyphExit, GlyphKeeper} {
		if cols, _ := room.FindAll(g); len(cols) != 1 {
			return &loaderr.Error{File: file, Field: "tiles", Problem: fmt.Sprintf("%d tiles %q", len(cols), g), Expected: "one start P, one exit E and one keeper K", Fix: "place it once"}
		}
	}
	for _, g := range []byte{GlyphFire, GlyphSundial, GlyphPack} {
		if cols, _ := room.FindAll(g); len(cols) > 0 {
			return &loaderr.Error{File: file, Field: "tiles", Problem: fmt.Sprintf("a station %q", g), Expected: "the memory keeper alone", Fix: "remove the station"}
		}
	}
	return nil
}
