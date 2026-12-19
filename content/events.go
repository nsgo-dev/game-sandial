package content

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
)

// eventVersion is the events table schema version this game reads.
const eventVersion = 1

// The kinds of side-branch event in data/events.yaml.
const (
	EventCharacter = "character"
	EventRuin      = "ruin"
	EventStory     = "story"
)

// The relic outcomes an event choice may give.
const (
	EventRelicAny = "any"
)

var eventKinds = []string{EventCharacter, EventRuin, EventStory}
var eventRelics = []string{"", Common, Rare, EventRelicAny}

// EventDocument is the YAML schema of data/events.yaml.
type EventDocument struct {
	Version int     `yaml:"version"`
	Events  []Event `yaml:"events"`
}

// Event is one side-branch event in data/events.yaml: a character, ruin or small story with choices and outcomes.
type Event struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	// Kind is character, ruin or story.
	Kind string `yaml:"kind"`
	// Zones limits the event to those zone ids, or allows any zone when empty.
	Zones []string `yaml:"zones,omitempty"`
	// Text is the description shown above the choices.
	Text        string        `yaml:"text"`
	Choices     []EventChoice `yaml:"choices"`
	Placeholder bool          `yaml:"placeholder,omitempty"`
}

// EventChoice is one option of an Event and its outcome: parts (positive gained, scaled by zone income, negative spent), health (fraction of max health gained or lost), a relic of the named rarity (common, rare or any), a weapon swap, and memories.
type EventChoice struct {
	Text     string  `yaml:"text"`
	Parts    int     `yaml:"parts,omitempty"`
	Health   float64 `yaml:"health,omitempty"`
	Relic    string  `yaml:"relic,omitempty"`
	Weapon   bool    `yaml:"weapon,omitempty"`
	Memories int     `yaml:"memories,omitempty"`
}

// Free reports whether taking the choice costs neither parts nor health.
func (c *EventChoice) Free() bool { return c.Parts >= 0 && c.Health >= 0 }

// ParseEvents decodes data/events.yaml strictly, refusing unknown fields and wrong versions.
func ParseEvents(raw []byte) ([]Event, error) {
	var doc EventDocument
	if err := decodeStrict(raw, &doc); err != nil {
		return nil, fmt.Errorf("events: %w", err)
	}
	if doc.Version != eventVersion {
		return nil, fmt.Errorf("events: unsupported version %d (want %d)", doc.Version, eventVersion)
	}
	return doc.Events, nil
}

// ZoneEvents returns the events eligible in the zone of id, in table order.
func (c *Content) ZoneEvents(id string) []*Event {
	var out []*Event
	for i := range c.Events {
		ev := &c.Events[i]
		if len(ev.Zones) == 0 || slices.Contains(ev.Zones, id) {
			out = append(out, ev)
		}
	}
	return out
}

// checkEvents refuses an events table with bad ids, kinds, zones, choices or outcomes outside economy.yaml's bounds, or a zone with branches and no eligible event.
func (c *Content) checkEvents(l *loader, zones map[string]int) error {
	raw := l.files[EventsFile]
	fail := func(path, fix, format string, args ...any) error {
		return loaderr.Locate(loaderr.Errorf(path, fix, format, args...), dataPath(EventsFile), raw, fix)
	}
	seen := map[string]int{}
	for i := range c.Events {
		ev := &c.Events[i]
		p := func(parts ...any) string { return loaderr.Path(append([]any{"events", i}, parts...)...) }
		if err := checkID(ev.ID); err != nil {
			return fail(p("id"), "use lowercase letters, digits and underscores", "event %d: %v", i+1, err)
		}
		if j, dup := seen[ev.ID]; dup {
			return fail(p("id"), "give each event its own id", "event %d: id %q repeats event %d", i+1, ev.ID, j+1)
		}
		seen[ev.ID] = i
		if strings.TrimSpace(ev.Name) == "" {
			return fail(p("name"), "give the event a name", "event %s: name is empty", ev.ID)
		}
		if !slices.Contains(eventKinds, ev.Kind) {
			return fail(p("kind"), "use character, ruin or story", "event %s: unknown kind %q", ev.ID, ev.Kind)
		}
		if strings.TrimSpace(ev.Text) == "" {
			return fail(p("text"), "write the event's text", "event %s: text is empty", ev.ID)
		}
		for j, z := range ev.Zones {
			if _, ok := zones[z]; !ok {
				return fail(p("zones", j), "name zones of zones.yaml", "event %s: no zone %q", ev.ID, z)
			}
		}
		if len(ev.Choices) == 0 {
			return fail(p("choices"), "give the event at least one choice", "event %s: choices is empty", ev.ID)
		}
		hasFree := false
		for j := range ev.Choices {
			ch := &ev.Choices[j]
			cp := func(field string) string { return p("choices", j, field) }
			if strings.TrimSpace(ch.Text) == "" {
				return fail(cp("text"), "write the choice's label", "event %s choice %d: text is empty", ev.ID, j+1)
			}
			if ch.Parts > c.Economy.EventPartsMax {
				return fail(cp("parts"), fmt.Sprintf("keep gained parts up to economy.yaml's eventPartsMax (%d)", c.Economy.EventPartsMax), "event %s choice %d: parts %d exceeds eventPartsMax %d", ev.ID, j+1, ch.Parts, c.Economy.EventPartsMax)
			}
			if ch.Health <= -1 || ch.Health > 1 {
				return fail(cp("health"), "write a fraction of health inside (-1, 1]", "event %s choice %d: health %v is outside (-1, 1]", ev.ID, j+1, ch.Health)
			}
			if !slices.Contains(eventRelics, ch.Relic) {
				return fail(cp("relic"), "use common, rare, any or leave empty", "event %s choice %d: unknown relic %q", ev.ID, j+1, ch.Relic)
			}
			if ch.Memories < 0 || (ch.Memories > 0 && (ch.Memories < c.Economy.EventMemoriesMin || ch.Memories > c.Economy.EventMemoriesMax)) {
				return fail(cp("memories"), fmt.Sprintf("keep memories 0 or between %d and %d of economy.yaml", c.Economy.EventMemoriesMin, c.Economy.EventMemoriesMax), "event %s choice %d: memories %d is outside [%d, %d]", ev.ID, j+1, ch.Memories, c.Economy.EventMemoriesMin, c.Economy.EventMemoriesMax)
			}
			if ch.Free() {
				hasFree = true
			}
		}
		if !hasFree {
			return fail(p("choices"), "include at least one choice with no parts or health cost", "event %s: every choice has a cost", ev.ID)
		}
	}
	for i := range c.Zones {
		z := &c.Zones[i]
		if z.Branches > 0 && z.EventWeight > 0 && len(c.ZoneEvents(z.ID)) == 0 {
			return l.locate(ZonesFile, i, cellf("eventWeight", "add an eligible event to events.yaml", "%s has event branches but no eligible event in %s", z.ID, dataPath(EventsFile)))
		}
	}
	return nil
}
