package sim

import (
	"errors"
	"fmt"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
)

// ProfileVersion is the version of the Profile format, which a device keeps as it does a Save: a change to the format raises it and adds a migration.
const ProfileVersion = 1

// Profile is the progress a device keeps across runs: memories, the unlocks they and milestones bought, the firsts reached, the events met, the echo tiers cleared and the codex. It holds no stat a run starts with but the start options picked, which only unlocked content fills.
type Profile struct {
	// Memories are those handed in and not spent, Carried those a clear brought home that the keeper has not taken yet, Earned every memory handed in, Lost every memory a run lost, and Runs the runs ended.
	Memories int `json:"memories"`
	Carried  int `json:"carried,omitempty"`
	Earned   int `json:"earned"`
	Lost     int `json:"lost,omitempty"`
	Runs     int `json:"runs"`
	// Unlocked names the unlocks held, in the order they came.
	Unlocked []string `json:"unlocked,omitempty"`
	// Milestones are the firsts reached: the id of each zone a run has entered and content.AfterClear once a run has cleared.
	Milestones []string `json:"milestones,omitempty"`
	// SeenEvents are the events any run has met.
	SeenEvents []string `json:"seenEvents,omitempty"`
	// Start names the start options picked for the next run, and Weapon its weapon when the weapon start is among them.
	Start  []string `json:"start,omitempty"`
	Weapon string   `json:"weapon,omitempty"`
	// Echo is the highest echo tier clears have unlocked, and Tier the one picked for the next run, 0 for standard.
	Echo int `json:"echo,omitempty"`
	Tier int `json:"tier,omitempty"`
	// Codex is what any run has seen for the salvager's codex.
	Codex Codex `json:"codex"`
}

// ErrCannotUnlock reports an unlock a profile cannot buy: already held, past a milestone not reached, short of memories or coming by itself.
var ErrCannotUnlock = errors.New("sim: cannot unlock")

// Holds reports whether p holds the unlock row, which every profile does of those held from the first run.
func (p *Profile) Holds(row *content.Unlock) bool {
	return row.Held() || slices.Contains(p.Unlocked, row.ID)
}

// Reached reports whether p has reached the milestone row comes after, or row has none.
func (p *Profile) Reached(row *content.Unlock) bool {
	return row.After == "" || slices.Contains(p.Milestones, row.After) || slices.Contains(p.SeenEvents, row.After)
}

// CanBuy reports whether p can spend memories on row now.
func (p *Profile) CanBuy(row *content.Unlock) bool {
	return !row.Auto() && !p.Holds(row) && p.Reached(row) && p.Memories >= row.Cost
}

// Buy spends the memories row costs and holds it.
func (p *Profile) Buy(row *content.Unlock) error {
	if !p.CanBuy(row) {
		return fmt.Errorf("%w %s", ErrCannotUnlock, row.ID)
	}
	p.Memories -= row.Cost
	p.Unlocked = append(p.Unlocked, row.ID)
	return nil
}

// grant holds every unlock that comes by itself once its milestone is reached, and returns those it adds.
func (p *Profile) grant(c *content.Content) []*content.Unlock {
	var out []*content.Unlock
	for i := range c.Unlocks {
		row := &c.Unlocks[i]
		if row.Auto() && !p.Holds(row) && p.Reached(row) {
			p.Unlocked = append(p.Unlocked, row.ID)
			out = append(out, row)
		}
	}
	return out
}

// Record adds what run r brought back to p when it ends, cleared, lost or given up: the memories it handed in that Bank has not already taken, those it carries home from a clear for the keeper to take, and those a loss or giving up loses, the zones it reached, a clear, which unlocks the echo tier above its own, the events it met and what it saw for the codex. It returns the unlocks the new milestones granted.
func (p *Profile) Record(c *content.Content, r *Run) []*content.Unlock {
	p.Runs++
	p.Bank(r)
	if r.State() == Cleared {
		p.Carried += r.Memories()
	} else {
		p.Lost += r.Lost()
	}
	firsts := r.Reached()
	if r.State() == Cleared {
		firsts = append(firsts, content.AfterClear)
	}
	for _, m := range firsts {
		if !slices.Contains(p.Milestones, m) {
			p.Milestones = append(p.Milestones, m)
		}
	}
	p.Codex.Merge(r.Codex())
	for _, id := range r.SeenEvents() {
		if !slices.Contains(p.SeenEvents, id) {
			p.SeenEvents = append(p.SeenEvents, id)
		}
	}
	if r.State() == Cleared {
		p.Echo = max(p.TopEcho(c), min(r.Echo()+1, c.MaxEcho()))
	}
	return p.grant(c)
}

// Bank takes the memories run r has handed in to the keeper and p has not taken yet, so they can be spent while r goes on, and returns how many.
func (p *Profile) Bank(r *Run) int {
	n := r.bank()
	p.Memories += n
	p.Earned += n
	return n
}

// HandIn hands the memories a clear brought home to the keeper, who keeps them for unlocks, and returns how many.
func (p *Profile) HandIn() int {
	n := p.Carried
	p.Memories += n
	p.Earned += n
	p.Carried = 0
	return n
}

// TopEcho returns the highest echo tier p may pick: the one its clears have reached, and at least echo 1 once it has cleared, within the tiers c has.
func (p *Profile) TopEcho(c *content.Content) int {
	top := p.Echo
	if slices.Contains(p.Milestones, content.AfterClear) {
		top = max(top, 1)
	}
	return min(top, c.MaxEcho())
}

// PickEcho picks echo tier n for the next run, 0 for standard, within those p has unlocked.
func (p *Profile) PickEcho(c *content.Content, n int) {
	p.Tier = min(max(n, 0), p.TopEcho(c))
}

// Complete reports whether p holds every unlock.
func (p *Profile) Complete(c *content.Content) bool {
	for i := range c.Unlocks {
		if !p.Holds(&c.Unlocks[i]) {
			return false
		}
	}
	return true
}

// Weapons returns the weapons a weapon start may pick: the starting weapon and those unlocked, in table order.
func (p *Profile) Weapons(c *content.Content) []*content.Weapon {
	lock := locked(c, p.unlocks(c))
	var out []*content.Weapon
	for i := range c.Weapons {
		if w := &c.Weapons[i]; w.Offered() && !lock[w.ID] {
			out = append(out, w)
		}
	}
	return out
}

// Toggle picks the start option row for the next run, or drops it when picked; a weapon start sets out with the starting weapon until Weapon is set.
func (p *Profile) Toggle(c *content.Content, row *content.Unlock) {
	if i := slices.Index(p.Start, row.ID); i >= 0 {
		p.Start = slices.Delete(p.Start, i, i+1)
		if row.Start == content.StartWeapon {
			p.Weapon = ""
		}
		return
	}
	if row.Kind == content.UnlockStart && p.Holds(row) {
		p.Start = append(p.Start, row.ID)
	}
}

// unlocks returns the unlocks p holds, without start options.
func (p *Profile) unlocks(c *content.Content) Unlocks {
	var u Unlocks
	for i := range c.Unlocks {
		if row := &c.Unlocks[i]; slices.Contains(p.Unlocked, row.ID) {
			u.IDs = append(u.IDs, row.ID)
		}
	}
	return u
}

// Unlocks returns what p adds to its next run: the unlocks it holds that the content still has, the start options picked of those, the echo tier picked and, before any run has ended, the tutorial.
func (p *Profile) Unlocks(c *content.Content) Unlocks {
	u := p.unlocks(c)
	weapon := false
	for _, id := range p.Start {
		if row := c.Unlock(id); row != nil && row.Kind == content.UnlockStart && p.Holds(row) {
			u.Start = append(u.Start, id)
			weapon = weapon || row.Start == content.StartWeapon
		}
	}
	if weapon && slices.ContainsFunc(p.Weapons(c), func(w *content.Weapon) bool { return w.ID == p.Weapon && w.ID != c.Player.StartWeapon }) {
		u.Weapon = p.Weapon
	}
	u.Echo = min(max(p.Tier, 0), p.TopEcho(c))
	u.Tutorial = p.Runs == 0
	return u
}
