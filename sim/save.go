package sim

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"

	"github.com/nsgo-dev/game/pkg/loot"
	"github.com/nsgo-dev/game/pkg/random"
	"github.com/oneo-me/game-test-02/content"
)

// SaveVersion is the version of the Save format. A change to the format raises it and adds a migration from the version before to MigrateSave, or leaves older saves to be refused.
const SaveVersion = 2

// MigrateSave returns the JSON of a Save of version from as the version after it.
func MigrateSave(from int, data json.RawMessage) (json.RawMessage, error) {
	if from != 1 {
		return nil, fmt.Errorf("sim: no migration of a version %d save", from)
	}
	// Version 1 had no unlocks but a playtest's allRelics, and offered every weapon and event, which version 2 holds as the unlocks adding them.
	var s map[string]json.RawMessage
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	var old struct {
		AllRelics bool `json:"allRelics"`
	}
	if raw, ok := s["unlocks"]; ok {
		if err := json.Unmarshal(raw, &old); err != nil {
			return nil, err
		}
	}
	u := Unlocks{All: old.AllRelics}
	if !u.All {
		u.IDs = []string{"pole", "longbow", "hammer", "chain", "gnomon_blade", "first_events"}
	}
	raw, err := json.Marshal(u)
	if err != nil {
		return nil, err
	}
	s["unlocks"] = raw
	return json.Marshal(s)
}

// Save is a run between two rooms, as plain data a device keeps: what the run carries from room to room and the random streams it draws from, as it stood when the hero entered its current room. The room itself is not saved, since Resume enters it again from its start, so a run quit midway through a room resumes at the start of that room, and every reward, shop and choice the room opens on entry is drawn again as it was.
type Save struct {
	Seed    uint64  `json:"seed"`
	Unlocks Unlocks `json:"unlocks"`
	// Route names each main-path room and its side branch, so a save whose seed the content now routes differently is refused instead of resumed somewhere else.
	Route []string `json:"route"`
	// Room is the room of the route the hero is in, Side reports that it is in the side branch off it, and NewZone that entering it enters a new zone.
	Room    int  `json:"room"`
	Side    bool `json:"side,omitempty"`
	NewZone bool `json:"newZone,omitempty"`

	Steps      int      `json:"steps"`
	ZoneSteps  int      `json:"zoneSteps"`
	Health     int      `json:"health"`
	Weapon     string   `json:"weapon"`
	Relics     []string `json:"relics"`
	Parts      int      `json:"parts"`
	PartsExact float64  `json:"partsExact"`
	Memories   int      `json:"memories"`
	Handed     int      `json:"handed,omitempty"`
	SeenEvents []string `json:"seenEvents,omitempty"`
	// Seen is what the run has seen for the codex, so a resumed run reports only what it sees afresh.
	Seen Codex `json:"seen,omitzero"`

	// Hero holds the hero's timers and the counters relic effects read, which run on across rooms.
	Hero SavedHero `json:"hero"`
	// Held and Buffered are the input of the last step and the presses buffered during hit stop.
	Held     Input `json:"held"`
	Buffered Input `json:"buffered"`

	// Streams are the random streams by name, and Pity the reward roller's pity counters.
	Streams map[string]random.State `json:"streams"`
	Pity    loot.State              `json:"pity"`
}

// SavedHero is the part of a Save that the hero's moves and the relics held count on.
type SavedHero struct {
	Facing       int     `json:"facing"`
	DodgeAge     int     `json:"dodgeAge"`
	SkillAge     int     `json:"skillAge"`
	SkillClock   float64 `json:"skillClock"`
	SinceSkill   int     `json:"sinceSkill"`
	Shells       int     `json:"shells"`
	Still        int     `json:"still"`
	AirLeft      int     `json:"airLeft"`
	SpareDodges  int     `json:"spareDodges"`
	AirJump      bool    `json:"airJump,omitempty"`
	AirDodge     bool    `json:"airDodge,omitempty"`
	Recover      int     `json:"recover,omitempty"`
	PassRestored bool    `json:"passRestored,omitempty"`
	// How long ago the combo's last hit ended, and where it struck.
	SwingIdle    int  `json:"swingIdle"`
	SwingDir     int  `json:"swingDir"`
	SwingAim     int  `json:"swingAim"`
	SwingAir     bool `json:"swingAir,omitempty"`
	SwingWhirled bool `json:"swingWhirled,omitempty"`
}

// Save returns the run as it stood when the hero entered the room it is in, which Resume plays on from. It reports false for a run of one room and for a run that has ended, which has nothing to resume.
func (r *Run) Save() (Save, bool) {
	if r.saved == nil || r.state != Playing {
		return Save{}, false
	}
	return *r.saved, true
}

// streams returns the run's random streams by the names a Save keeps them under.
func (r *Run) streams() map[string]*random.Stream {
	return map[string]*random.Stream{
		"waves": r.waveRNG, "rewards": r.rewards.Stream(), "relics": r.relicRNG, "shop": r.shopRNG,
		"procs": r.procs, "boss": r.bossRNG, "branches": r.branchRNG,
	}
}

// snapshot returns the run as a Save, as it stands on entering route[r.at] or its side branch.
func (r *Run) snapshot(newZone bool) Save {
	s := Save{
		Seed: r.seed, Unlocks: r.unlocks, Route: routeKeys(r.route),
		Room: r.at, Side: r.side != nil, NewZone: newZone,
		Steps: r.steps, ZoneSteps: r.zoneSteps, Health: r.vitals.health, Weapon: r.weapon.row.ID,
		Parts: r.parts, PartsExact: r.partsExact, Memories: r.memories, Handed: r.handed,
		Hero: SavedHero{
			Facing: r.facing, DodgeAge: r.vitals.dodgeAge, SkillAge: r.skillAge, SkillClock: r.skillClock, SinceSkill: r.sinceSkill,
			Shells: r.shells, Still: r.still, AirLeft: r.airLeft, SpareDodges: r.spareDodges, AirJump: r.airJump, PassRestored: r.passRestored,
			AirDodge: r.airDodge, Recover: r.vitals.recoverLeft,
			SwingIdle: r.swing.idle, SwingDir: r.swing.dir, SwingAim: r.swing.aim, SwingAir: r.swing.air, SwingWhirled: r.swing.whirled,
		},
		Held: r.held, Buffered: r.buffered,
		Streams: map[string]random.State{}, Pity: r.rewards.State(),
	}
	for _, rel := range r.build.relics {
		s.Relics = append(s.Relics, rel.ID)
	}
	for id := range r.seenEvents {
		s.SeenEvents = append(s.SeenEvents, id)
	}
	sort.Strings(s.SeenEvents)
	s.Seen = Codex{Enemies: slices.Clone(r.seen.Enemies), BossMoves: slices.Clone(r.seen.BossMoves), Relics: slices.Clone(r.seen.Relics)}
	for name, st := range r.streams() {
		s.Streams[name] = st.State()
	}
	return s
}

// routeKeys names each room of route by its kind and encounter, with its side branch after a slash.
func routeKeys(route []Stop) []string {
	key := func(s *Stop) string {
		switch {
		case s.Encounter != nil:
			return s.Kind.String() + ":" + s.Encounter.ID
		case s.Lesson != nil:
			return s.Kind.String() + ":" + s.Lesson.ID
		}
		return s.Kind.String()
	}
	keys := make([]string, len(route))
	for i := range route {
		keys[i] = key(&route[i])
		if b := route[i].Branch; b != nil {
			keys[i] += "/" + key(b)
		}
	}
	return keys
}

// Resume plays on the run s saved, from the start of the room it was in. It refuses a save that the content can no longer restore exactly, such as one whose route, weapon or relics the tables no longer hold.
func Resume(c *content.Content, s Save) (*Run, error) {
	c, err := c.AtEcho(s.Unlocks.Echo)
	if err != nil {
		return nil, fmt.Errorf("sim: the save's echo tier: %w", err)
	}
	route, err := RouteFor(c, s.Seed, s.Unlocks.Tutorial)
	if err != nil {
		return nil, err
	}
	if !slices.Equal(routeKeys(route), s.Route) {
		return nil, fmt.Errorf("sim: the content no longer builds the saved route of seed %d", s.Seed)
	}
	if s.Room < 0 || s.Room >= len(route) || (s.Side && route[s.Room].Branch == nil) {
		return nil, fmt.Errorf("sim: the save is in room %d, which its route does not have", s.Room)
	}
	w := c.Weapon(s.Weapon)
	if w == nil {
		return nil, fmt.Errorf("sim: the save holds weapon %q, which the content no longer has", s.Weapon)
	}
	var relics []*content.Relic
	for _, id := range s.Relics {
		rel := c.Relic(id)
		if rel == nil {
			return nil, fmt.Errorf("sim: the save holds relic %q, which the content no longer has", id)
		}
		relics = append(relics, rel)
	}
	r, err := blank(c, s.Seed, route)
	if err != nil {
		return nil, err
	}
	for name, st := range r.streams() {
		saved, ok := s.Streams[name]
		if !ok {
			return nil, fmt.Errorf("sim: the save has no random stream %q", name)
		}
		st.SetState(saved)
	}
	if err := r.rewards.SetState(s.Pity); err != nil {
		return nil, fmt.Errorf("sim: the save's reward pity: %w", err)
	}
	if err := r.unlock(s.Unlocks); err != nil {
		return nil, fmt.Errorf("sim: the save's unlocks: %w", err)
	}
	r.saved = &Save{}
	r.weapon = newWeapon(w)
	r.build = newBuild(c, relics)
	r.applyBuild()
	if s.Health < 1 || s.Health > r.vitals.maxHealth {
		return nil, fmt.Errorf("sim: the save's health %d is outside 1 to %d", s.Health, r.vitals.maxHealth)
	}
	r.vitals.health = s.Health
	r.steps, r.zoneSteps = s.Steps, s.ZoneSteps
	r.parts, r.partsExact, r.memories, r.handed = s.Parts, s.PartsExact, s.Memories, s.Handed
	for _, id := range s.SeenEvents {
		r.seenEvents[id] = true
	}
	r.seen.Merge(s.Seen)
	h := s.Hero
	r.facing, r.vitals.dodgeAge, r.skillAge, r.skillClock, r.sinceSkill = h.Facing, h.DodgeAge, h.SkillAge, h.SkillClock, h.SinceSkill
	r.shells, r.still, r.airLeft, r.spareDodges, r.airJump, r.passRestored = h.Shells, h.Still, h.AirLeft, h.SpareDodges, h.AirJump, h.PassRestored
	r.airDodge, r.vitals.recoverLeft = h.AirDodge, h.Recover
	r.swing.idle, r.swing.dir, r.swing.aim, r.swing.air, r.swing.whirled = h.SwingIdle, h.SwingDir, h.SwingAim, h.SwingAir, h.SwingWhirled
	r.held, r.buffered = s.Held, s.Buffered
	r.at = s.Room
	if s.Side {
		r.side = route[s.Room].Branch
	}
	if err := r.enterStop(r.currentStop(), s.NewZone); err != nil {
		return nil, err
	}
	return r, nil
}
