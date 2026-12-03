package content

import "slices"

// The rarities of a relic.
const (
	Common    = "common"
	Rare      = "rare"
	Legendary = "legendary"
)

// MergeTags is the effect kind of the legendary merge relics, which count their two tags as the larger of the two.
const MergeTags = "merge_tags"

// Relic is a row of data/relics.yaml. A relic with one tag counts toward that tag; a cross-tag relic, always rare, counts toward both of its tags; a legendary merge relic makes its two tags count as one.
type Relic struct {
	ID     string   `table:"id"`
	Name   string   `table:"name"`
	Rarity string   `table:"rarity"`
	Tags   []string `table:"tags"`
	// Initial marks the relics in the drop pool from the first run; unlocks add the rest.
	Initial bool `table:"initial"`
	// Text is what the relic does as the choice shows it, with placeholders such as {amount} that Describe fills from the effect's parameters, so a number lives only in its column.
	Text string `table:"text"`
	Effect
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (r *Relic) id() string { return r.ID }

// Describe returns Text with the effect's parameters filled in, such as "闪避后 1 秒内的攻击，让敌人减速 40%，持续 2 秒".
func (r *Relic) Describe() string {
	// validate refused every text whose placeholders do not fill.
	return r.DescribeText(r.Text)
}

// DescribeText returns text, Text or a translation of it naming the same parameters, with the effect's parameters filled in.
func (r *Relic) DescribeText(text string) string {
	s, err := r.Effect.describe(text)
	if err != nil {
		return r.Describe()
	}
	return s
}

// HasTag reports whether the relic counts toward tag.
func (r *Relic) HasTag(tag string) bool { return slices.Contains(r.Tags, tag) }

func (r *Relic) validate() error {
	if err := checkID(r.ID); err != nil {
		return err
	}
	if r.Name == "" {
		return cellf("name", "give the relic a name", "name is empty")
	}
	switch r.Rarity {
	case Common, Rare, Legendary:
	default:
		return cellf("rarity", "write common, rare or legendary", "unknown rarity %q", r.Rarity)
	}
	if err := r.Effect.validate(); err != nil {
		return err
	}
	if r.Text == "" {
		return cellf("text", "write what the relic does, with placeholders such as {amount} for its numbers", "text is empty")
	}
	if _, err := r.Effect.describe(r.Text); err != nil {
		return cellf("text", "name only the parameters the effect reads, in braces", "%v", err)
	}
	return nil
}

// Tag is a row of data/relictags.yaml: a relic tag, whose set tiers switch on as a run collects relics of it.
type Tag struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Style is the way of playing the tag builds toward.
	Style string `table:"style"`
}

func (t *Tag) id() string { return t.ID }

func (t *Tag) validate() error {
	if err := checkID(t.ID); err != nil {
		return err
	}
	if t.Name == "" {
		return cellf("name", "give the tag a name", "name is empty")
	}
	return nil
}

// SetTier is a row of data/sets.yaml: the effect a tag switches on once a run holds Pieces relics of it.
type SetTier struct {
	Tag    string `table:"tag"`
	Pieces int    `table:"pieces"`
	Effect
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (s *SetTier) validate() error {
	if s.Tag == "" {
		return cellf("tag", "name a tag of relictags.yaml", "tag is empty")
	}
	if s.Pieces <= 0 {
		return cellf("pieces", "set it to a positive number", "pieces %d is not positive", s.Pieces)
	}
	return s.Effect.validate()
}

// checkID refuses an id that cannot be referred to from another table.
func checkID(id string) error {
	if id == "" {
		return cellf("id", "give the row an id", "id is empty")
	}
	for _, c := range id {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return cellf("id", "write ids in lower_snake_case", "id %q has %q, want only a-z, 0-9 and _", id, c)
		}
	}
	return nil
}
