package sim

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
)

// The kinds of entry the salvager's codex holds.
const (
	CodexEnemy    = "enemy"
	CodexBossMove = "boss_move"
	CodexRelic    = "relic"
)

// Codex is what the salvager's codex holds, each list in the order first seen: the enemies met, by the id of enemies.yaml an enhanced one enhances; the boss moves seen, by their source such as "tide_bell/strike"; and the relics found.
type Codex struct {
	Enemies   []string `json:"enemies,omitempty"`
	BossMoves []string `json:"bossMoves,omitempty"`
	Relics    []string `json:"relics,omitempty"`
}

func (c *Codex) list(kind string) *[]string {
	switch kind {
	case CodexEnemy:
		return &c.Enemies
	case CodexBossMove:
		return &c.BossMoves
	case CodexRelic:
		return &c.Relics
	}
	return nil
}

// Has reports whether c holds id among its entries of kind.
func (c *Codex) Has(kind, id string) bool {
	l := c.list(kind)
	return l != nil && slices.Contains(*l, id)
}

// Add records id among the entries of kind and reports whether it is new.
func (c *Codex) Add(kind, id string) bool {
	l := c.list(kind)
	if l == nil || id == "" || slices.Contains(*l, id) {
		return false
	}
	*l = append(*l, id)
	return true
}

// Merge adds every entry of o to c and reports whether any was new.
func (c *Codex) Merge(o Codex) bool {
	added := false
	for _, kind := range []string{CodexEnemy, CodexBossMove, CodexRelic} {
		for _, id := range *o.list(kind) {
			added = c.Add(kind, id) || added
		}
	}
	return added
}

// Codex returns what the run has seen for the codex.
func (r *Run) Codex() Codex { return r.seen }

// Len counts the entries of c.
func (c *Codex) Len() int { return len(c.Enemies) + len(c.BossMoves) + len(c.Relics) }

// see records id of kind as seen in the run.
func (r *Run) see(kind, id string) { r.seen.Add(kind, id) }

// noteSeen records what of the room is in sight for the codex: each enemy not hiding, and the boss move winding up.
func (r *Run) noteSeen() {
	for _, e := range r.enemies {
		if !e.dead && !e.boss && !e.hidden() {
			r.see(CodexEnemy, strings.TrimSuffix(e.row.ID, content.EnhancedSuffix))
		}
	}
	if b := r.boss; b != nil && !b.beaten && b.move != "" {
		if src := b.source(b.move); !r.seen.Has(CodexBossMove, src) && slices.Contains(b.row.Moves(), b.move) {
			r.see(CodexBossMove, src)
		}
	}
}
