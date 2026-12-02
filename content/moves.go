package content

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/game/pkg/loaderr"
)

// MovesFile names and explains every move that can hit the hero, for the death review and the codex.
const MovesFile = "moves.yaml"

// The moves no single behavior owns.
const (
	// MoveContact is an enemy's or boss's body touching the hero.
	MoveContact = "contact"
	// MoveShade is the sundial's shadow, which hurts the hero standing in it while the dial's heart is hidden.
	MoveShade = "shade"
	// CrustAttacker is the salt crust, whose only move, MoveCollapse, is its fall under the hero.
	CrustAttacker = "salt_crust"
	MoveCollapse  = "collapse"
)

// The moves of a copying gatekeeper, each the hero's own last one.
const (
	CopySlash  = "slash"
	CopyRise   = "rise"
	CopyPlunge = "plunge"
	CopyDash   = "dash"
	CopyThrow  = "throw"
)

// The moves that hurt beside an enemy's main move: a vine mech's squeeze of the hero it holds and a spore cap's lingering fog.
const (
	MoveSqueeze = "squeeze"
	MoveFog     = "fog"
)

// behaviorMoves lists the moves each enemy behavior hits the hero with, its main move first.
var behaviorMoves = map[string][]string{
	BehaviorLeap:    {"leap"},
	BehaviorGuard:   {"snap"},
	BehaviorDive:    {"dive"},
	BehaviorBurrow:  {"burst"},
	BehaviorCharge:  {"charge"},
	BehaviorShoot:   {"shot"},
	BehaviorPulse:   {"pulse"},
	BehaviorMirror:  {"rise"},
	BehaviorShell:   {"slam"},
	BehaviorHeavy:   {"smash"},
	BehaviorSwoop:   {"swoop"},
	BehaviorWall:    {"burst"},
	BehaviorRam:     {"ram"},
	BehaviorCaptain: {"strike"},
	BehaviorSwarm:   {"dart"},
	BehaviorAmbush:  {"lunge"},
	BehaviorSpore:   {"puff", MoveFog},
	BehaviorGrab:    {"grab", MoveSqueeze},
	BehaviorBrood:   {"slam"},
	BehaviorStalled: {"counter"},
	BehaviorCopy:    {CopySlash, CopyRise, CopyPlunge, CopyDash, CopyThrow},
}

// MainMove returns the move an enemy of behavior attacks with, as its hits report it after the enemy's id.
func MainMove(behavior string) string {
	if m := behaviorMoves[behavior]; len(m) > 0 {
		return m[0]
	}
	return ""
}

// Moves returns every move the enemy hits the hero with: its behavior's, then its body's when touching hurts.
func (e *Enemy) Moves() []string {
	out := slices.Clone(behaviorMoves[e.Behavior])
	if e.ContactDamage > 0 && e.Behavior != "" {
		out = append(out, MoveContact)
	}
	return out
}

// Moves returns the moves of the boss's patterns, those of echo tiers included, each once in the order they first come: the boss moves the codex lists.
func (b *Boss) Moves() []string {
	var out []string
	for _, p := range [][]string{b.Pattern, b.NoonPattern, b.DuskPattern, b.ExtraPattern, b.ExtraDuskPattern} {
		for _, m := range p {
			if !slices.Contains(out, m) {
				out = append(out, m)
			}
		}
	}
	return out
}

// HitMoves returns the boss's moves and what else of it can hit the hero: its body, and the sundial's shadow.
func (b *Boss) HitMoves() []string {
	out := b.Moves()
	if b.Behavior == "" {
		return out
	}
	if b.ContactDamage > 0 {
		out = append(out, MoveContact)
	}
	if b.Behavior == BossSundial {
		out = append(out, MoveShade)
	}
	return out
}

// Move is a row of data/moves.yaml: the name of a move of an enemy, a boss or the terrain, and a line on how to avoid it, which the death review and the codex show.
type Move struct {
	// Attacker is the id of the enemy of enemies.yaml, the boss of bosses.yaml or CrustAttacker, and Move the move as its hits report it.
	Attacker string `table:"attacker"`
	Move     string `table:"move"`
	Name     string `table:"name"`
	Tip      string `table:"tip"`
}

// Source returns the move as hits on the hero report it, such as "sand_flea/leap".
func (m *Move) Source() string { return m.Attacker + "/" + m.Move }

func (m *Move) validate() error {
	if err := checkID(m.Attacker); err != nil {
		return cellf("attacker", "name an enemy, a boss or "+CrustAttacker, "%v", err)
	}
	if m.Move == "" {
		return cellf("move", "name the move as hits report it", "move is empty")
	}
	if m.Name == "" {
		return cellf("name", "name the move", "name is empty")
	}
	if m.Tip == "" {
		return cellf("tip", "say in one line how to avoid it", "tip is empty")
	}
	return nil
}

// Move returns the move a hit's source names, such as "sand_flea/leap"; an enhanced enemy's moves are those of the enemy it enhances. It returns nil for a source no row names.
func (c *Content) Move(source string) *Move {
	id, move, ok := strings.Cut(source, "/")
	if !ok {
		return nil
	}
	id = strings.TrimSuffix(id, EnhancedSuffix)
	for i := range c.Moves {
		if m := &c.Moves[i]; m.Attacker == id && m.Move == move {
			return m
		}
	}
	return nil
}

// checkMoves refuses a move row of no attacker or of a move its attacker lacks, a repeated row, and an attacker's move without a row.
func (c *Content) checkMoves(l *loader) error {
	want := map[string][]string{CrustAttacker: {MoveCollapse}}
	var order []string
	for i := range c.Enemies[:c.baseEnemies] {
		e := &c.Enemies[i]
		want[e.ID] = e.Moves()
		order = append(order, e.ID)
	}
	for i := range c.Bosses {
		b := &c.Bosses[i]
		want[b.ID] = b.HitMoves()
		order = append(order, b.ID)
	}
	order = append(order, CrustAttacker)
	if _, err := index(l, MovesFile, c.Moves, (*Move).Source); err != nil {
		return err
	}
	for i := range c.Moves {
		m := &c.Moves[i]
		moves, ok := want[m.Attacker]
		if !ok {
			return l.locate(MovesFile, i, cellf("attacker", "name an enemy of enemies.yaml, a boss of bosses.yaml or "+CrustAttacker, "no attacker %q", m.Attacker))
		}
		if !slices.Contains(moves, m.Move) {
			return l.locate(MovesFile, i, cellf("move", fmt.Sprintf("use one of %v", moves), "%s has no move %q", m.Attacker, m.Move))
		}
	}
	for _, id := range order {
		for _, mv := range want[id] {
			if c.Move(id+"/"+mv) == nil {
				return &loaderr.Error{File: dataPath(MovesFile), Field: "rows", Problem: fmt.Sprintf("no row for %s/%s, which can hit the hero", id, mv), Fix: "add a row naming the move with a tip on how to avoid it"}
			}
		}
	}
	return nil
}
