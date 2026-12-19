package sim

import (
	"fmt"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Place is what presentation and bots may see of a place of the level: where it stands, whether it has been used, a side path's place shut away until a relic opens its mouth, and a timed door shut once the zone has run past its time. Mouth is the opening of the fork a side path's place is entered from, and Revealed reports the place's kind known from afar, as the relic revealing side paths shows it.
type Place struct {
	Kind               PlaceKind
	Box                physics.Box
	Used, Sealed, Shut bool
	Side               bool
	Mouth              physics.Box
	Revealed           bool
}

type groupState struct {
	spot    Group
	members []*enemy
	awake   bool
	beaten  bool
}

// SourceElite marks the events of an elite group of a level waking and being beaten.
const SourceElite = "elite"

// source returns SourceElite for an elite group, and "" for any other.
func (g *groupState) source() string {
	if g.spot.Elite {
		return SourceElite
	}
	return ""
}

type placeState struct {
	spot PlaceSpot
	box  physics.Box
	used bool
}

// levelState is a level under way: its groups and places, the gates opened and the tutorial segment the hero practises in.
type levelState struct {
	lv     *Level
	groups []groupState
	places []placeState
	open   []bool
	// lesson is the segment whose lesson the hero is doing, the first whose gate is shut, or -1; tutorialEnd is the column the tutorial ends at, which the hero practises before, or 0 without a tutorial.
	lesson      int
	tutorialEnd int
	// at is the tile the run was last saved standing on, or nil for the level's start.
	at []int
}

// enterLevel lays out the level the hero has entered: its groups asleep, its places, its gates, and the tutorial it practises in.
func (r *Run) enterLevel(lv *Level) {
	if lv == nil {
		r.lvl = nil
		return
	}
	l := &levelState{lv: lv, lesson: -1, open: make([]bool, len(lv.Gates))}
	r.lvl = l
	for gi, g := range lv.Groups {
		before := len(r.enemies)
		for i, id := range g.Enemies {
			row := r.content.Enemy(id)
			if row == nil {
				continue
			}
			col := r.groupColumn(g, i)
			if row.Behavior == content.BehaviorMirror {
				// A mirror shade keeps to the water its group's spot stands on.
				col = g.Col
			}
			r.placeEnemies(row, col, g.Row)
		}
		members := r.enemies[before:]
		for _, e := range members {
			e.group, e.asleep = gi+1, true
		}
		l.groups = append(l.groups, groupState{spot: g, members: members})
	}
	r.swing.struck = make([]bool, r.foes())
	for _, p := range lv.Places {
		x := float32(p.Col)*r.tile - r.tile/2
		l.places = append(l.places, placeState{spot: p, box: physics.Box{X: x, Y: float32(p.Row-1) * r.tile, W: 2 * r.tile, H: 2 * r.tile}})
	}
	for _, s := range lv.Segments {
		if s.Lesson != nil {
			l.tutorialEnd = s.X1 + 1
		}
	}
	r.openGates()
	if l.tutorialEnd > 0 {
		r.vitals.floor = 1
		r.nextLesson()
	}
}

// groupColumn returns the column member i of g stands on: spread to the sides of its spot over the floor there, or the spot itself.
func (r *Run) groupColumn(g Group, i int) int {
	off := (i + 1) / 2 * 2
	if i%2 == 1 {
		off = -off
	}
	c := g.Col + off
	if c < 1 || c >= r.cols-1 || r.grid.TileFlagsAt(c, g.Row) != 0 || r.grid.TileFlagsAt(c, g.Row+1)&(physics.TileSolid|physics.TileOneWay) == 0 {
		return g.Col
	}
	return c
}

// openGates opens the side paths the zone's branches and the relics held allow.
func (r *Run) openGates() {
	l := r.lvl
	if l == nil {
		return
	}
	for i, g := range l.lv.Gates {
		if g.Rank > 0 && !l.open[i] && g.Rank <= r.Zone().Branches+r.ExtraBranches() {
			r.openGate(i)
		}
	}
}

// openGate opens gate i, clearing its tiles from the grid.
func (r *Run) openGate(i int) {
	l := r.lvl
	g := l.lv.Gates[i]
	l.open[i] = true
	for k := range g.Cols {
		r.grid.Set(g.Cols[k], g.Rows[k], 0)
	}
	r.events = append(r.events, Event{Kind: EventGate, Target: g.Lesson})
}

// GateOpen reports whether the tile at col, row of a gate is open.
func (r *Run) GateOpen(col, row int) bool {
	if r.lvl == nil {
		return true
	}
	for i, g := range r.lvl.lv.Gates {
		for k := range g.Cols {
			if g.Cols[k] == col && g.Rows[k] == row {
				return r.lvl.open[i]
			}
		}
	}
	return true
}

// stepLevel wakes the groups that see the hero, rewards those beaten, starts the next lesson of the tutorial once one is done, ends the tutorial as the hero leaves it, and uses the place the hero touches.
func (r *Run) stepLevel() {
	l := r.lvl
	if l == nil {
		return
	}
	hero := r.body.Bounds()
	hx, hy := hero.Center()
	sight := float32(r.Zone().Sight)
	for gi := range l.groups {
		g := &l.groups[gi]
		switch {
		case g.beaten:
		case !g.awake:
			for _, e := range g.members {
				ex, ey := e.box().Center()
				if !e.dead && (abs(ex-hx) < sight && abs(ey-hy) < sight/2 || e.sinceHit >= 0 || e.health < e.row.Health) {
					r.wake(gi)
					break
				}
			}
		default:
			if r.groupBeaten(gi) {
				r.beat(gi)
			}
		}
	}
	col := int(hx / r.tile)
	if l.tutorialEnd > 0 {
		if col >= l.tutorialEnd {
			// What the tutorial took the run sets out without.
			l.tutorialEnd, l.lesson = 0, -1
			r.vitals.floor = 0
			for i, g := range l.lv.Gates {
				if g.Lesson != "" && !l.open[i] {
					r.openGate(i)
				}
			}
			r.vitals.health = r.vitals.maxHealth
			r.goals, r.lesson = nil, nil
			r.checkpoint(col, int(hero.Bottom()/r.tile)-1, "tutorial")
		} else {
			r.nextLesson()
		}
	}
	if r.choice != nil || r.shop != nil {
		return
	}
	for i := range l.places {
		p := &l.places[i]
		if p.used || !overlaps(hero, p.box) || r.sealed(p) || r.shut(p) {
			continue
		}
		r.use(i)
		return
	}
}

// nextLesson starts the lesson of the first tutorial segment whose gate is still shut, once the one under way is done, so the prompts always show what opens the way on.
func (r *Run) nextLesson() {
	l := r.lvl
	if l.lesson >= 0 && !r.lessonDone(l.lesson) {
		return
	}
	for i, s := range l.lv.Segments {
		if s.Lesson != nil && !r.lessonDone(i) {
			l.lesson = i
			r.startLesson(s.Lesson)
			return
		}
	}
}

// lessonDone reports whether the gate of segment s's lesson is open.
func (r *Run) lessonDone(s int) bool {
	l := r.lvl
	for i, g := range l.lv.Gates {
		if g.Lesson == l.lv.Segments[s].Lesson.ID {
			return l.open[i]
		}
	}
	return true
}

// passLesson opens the gate of the lesson done.
func (r *Run) passLesson(lesson *content.Lesson) {
	l := r.lvl
	for i, g := range l.lv.Gates {
		if g.Lesson == lesson.ID && !l.open[i] {
			r.openGate(i)
		}
	}
}

// groupBeaten reports whether every member of group gi, and every enemy they called, is down.
func (r *Run) groupBeaten(gi int) bool {
	for _, e := range r.enemies {
		if e.group == gi+1 && !e.dead {
			return false
		}
	}
	return true
}

// wake wakes group gi, which starts a fight: what the relics do as a fight starts fires.
func (r *Run) wake(gi int) {
	g := &r.lvl.groups[gi]
	g.awake = true
	for _, e := range g.members {
		e.asleep = false
	}
	r.events = append(r.events, Event{Kind: EventWake, Target: g.spot.Encounter, Source: g.source()})
	sight := float32(r.Zone().Sight)
	hero := r.body.Bounds()
	r.startFight(physics.Box{X: hero.X - sight, Y: hero.Y - sight/2, W: hero.W + 2*sight, H: hero.H + sight})
}

// beat rewards group gi beaten: a regular group's parts, or an elite's parts, memories and the treasure it guarded.
func (r *Run) beat(gi int) {
	g := &r.lvl.groups[gi]
	g.beaten = true
	r.events = append(r.events, Event{Kind: EventClear, Target: g.spot.Encounter, Source: g.source()})
	e := &r.content.Economy
	if g.spot.Elite {
		r.earnRoom(e.EliteParts)
		r.remember(e.EliteMemories)
		r.reward(content.RewardsElite)
		return
	}
	r.earnRoom(e.CombatParts)
}

// sealed reports a side path's place whose mouth is still shut.
func (r *Run) sealed(p *placeState) bool {
	if p.spot.Rank == 0 {
		return false
	}
	for i, g := range r.lvl.lv.Gates {
		if g.Rank == p.spot.Rank {
			return !r.lvl.open[i]
		}
	}
	return false
}

// shut reports a timed door the zone has run past the time of.
func (r *Run) shut(p *placeState) bool {
	return p.spot.Kind == PlaceTimedDoor && r.zoneSteps > steps(r.Zone().TimedDoor)
}

// use uses place i: an altar's reward, a side path's chest, event or timed door, or the shop or camp, which save the run first.
func (r *Run) use(i int) {
	l := r.lvl
	p := &l.places[i]
	if p.spot.Kind == PlaceShop || p.spot.Kind == PlaceCamp {
		r.checkpoint(p.spot.Col, p.spot.Row, p.spot.Kind.String())
	}
	p.used = true
	r.events = append(r.events, Event{Kind: EventPlace, Target: p.spot.Kind.String()})
	switch p.spot.Kind {
	case PlaceAltar:
		r.reward(content.RewardsCombat)
	case PlaceChest:
		r.reward(content.RewardsChest)
	case PlaceEvent:
		r.openEvent()
	case PlaceTimedDoor:
		r.reward(content.RewardsChallenge)
	case PlaceShop:
		r.gainShell(len(r.build.all("shop_shell")))
		r.openShop()
	case PlaceCamp:
		r.events = append(r.events, Event{Kind: EventHeal, Heal: r.vitals.heal(r.content.Economy.CampHeal)})
	}
}

// checkpoint saves the run as it stands with the hero on tile x, y, which a resumed run starts again from; what names the checkpoint.
func (r *Run) checkpoint(x, y int, what string) {
	r.lvl.at = []int{x, y}
	if r.saved != nil {
		*r.saved = r.snapshot(false)
	}
	r.events = append(r.events, Event{Kind: EventCheckpoint, Target: what})
}

// Places returns what can be seen of the level's places, or nil in a room. The slice is new on every call.
func (r *Run) Places() []Place {
	l := r.lvl
	if l == nil {
		return nil
	}
	out := make([]Place, len(l.places))
	for i := range l.places {
		p := &l.places[i]
		v := Place{Kind: p.spot.Kind, Box: p.box, Used: p.used, Sealed: r.sealed(p), Shut: r.shut(p), Side: p.spot.Rank > 0, Revealed: p.spot.Rank == 0 || r.RevealBranches()}
		if v.Side {
			s := l.lv.Segments[p.spot.Mouth]
			ch := r.content.Chunks[s.Chunk]
			rows := ch.Height()
			v.Mouth = physics.Box{X: float32(s.X0+ch.Down) * r.tile, Y: float32(rows-2) * r.tile, W: 3 * r.tile, H: 2 * r.tile}
		}
		out[i] = v
	}
	return out
}

// Level returns the level the hero is in, or nil in a room.
func (r *Run) Level() *Level {
	if r.lvl == nil {
		return nil
	}
	return r.lvl.lv
}

// TimedDoorLeft returns how many steps the zone's timed doors stay open, or 0 once they shut or outside a level holding one unused.
func (r *Run) TimedDoorLeft() int {
	if r.lvl == nil {
		return 0
	}
	for i := range r.lvl.places {
		p := &r.lvl.places[i]
		if p.spot.Kind == PlaceTimedDoor && !p.used && !r.sealed(p) {
			return max(0, steps(r.Zone().TimedDoor)-r.zoneSteps)
		}
	}
	return 0
}

// AtCamp reports whether the hero stands by the camp it has rested at, where the boss's hint shows.
func (r *Run) AtCamp() bool {
	if r.lvl == nil {
		return r.currentStop().Kind == RoomCamp
	}
	hero := r.body.Bounds()
	for i := range r.lvl.places {
		p := &r.lvl.places[i]
		if p.spot.Kind == PlaceCamp && p.used && abs(p.box.X-hero.X) < 6*r.tile {
			return true
		}
	}
	return false
}

// saveLevel returns what of the level under way a checkpoint keeps, or nil outside a level.
func (r *Run) saveLevel() *SavedLevel {
	l := r.lvl
	if l == nil {
		return nil
	}
	s := &SavedLevel{At: l.at, TutorialDone: !r.inTutorial()}
	for i := range l.places {
		if l.places[i].used {
			s.Used = append(s.Used, i)
		}
	}
	for i := range l.groups {
		if l.groups[i].beaten {
			s.Beaten = append(s.Beaten, i)
		}
	}
	for i, open := range l.open {
		if open && l.lv.Gates[i].Lesson != "" {
			s.Gates = append(s.Gates, i)
		}
	}
	return s
}

// inTutorial reports whether the level opens with a tutorial the hero has not left yet.
func (r *Run) inTutorial() bool { return r.lvl != nil && r.lvl.tutorialEnd > 0 }

// restoreLevel brings the level just entered to what s saved of it, and stands the hero at its checkpoint, refusing what the level does not hold.
func (r *Run) restoreLevel(s *SavedLevel) error {
	l := r.lvl
	if s == nil {
		return nil
	}
	if l == nil {
		return fmt.Errorf("sim: the save holds a level, but its room is not one")
	}
	for _, i := range s.Used {
		if i < 0 || i >= len(l.places) {
			return fmt.Errorf("sim: the save used place %d, which its level does not have", i)
		}
		l.places[i].used = true
	}
	for _, i := range s.Beaten {
		if i < 0 || i >= len(l.groups) {
			return fmt.Errorf("sim: the save beat group %d, which its level does not have", i)
		}
		l.groups[i].awake, l.groups[i].beaten = true, true
		for _, e := range r.enemies {
			if e.group == i+1 {
				e.dead, e.health, e.asleep = true, 0, false
			}
		}
	}
	for _, i := range s.Gates {
		if i < 0 || i >= len(l.open) {
			return fmt.Errorf("sim: the save opened gate %d, which its level does not have", i)
		}
		if !l.open[i] {
			r.openGate(i)
		}
	}
	if s.TutorialDone && l.tutorialEnd > 0 {
		l.tutorialEnd, l.lesson = 0, -1
		r.vitals.floor = 0
		r.goals, r.lesson = nil, nil
	}
	if len(s.At) == 2 {
		x, y := s.At[0], s.At[1]
		if x < 1 || x >= r.cols-1 || y < 1 || y >= r.rows-1 {
			return fmt.Errorf("sim: the save stands the hero at %d, %d, outside its level", x, y)
		}
		r.standAt(x, y)
		l.at = s.At
	}
	r.events = r.events[:0]
	return nil
}

// standAt stands the hero on the floor of tile x, y.
func (r *Run) standAt(x, y int) {
	b := r.body.Bounds()
	r.body.Translate(float32(x)*r.tile+(r.tile-b.W)/2-b.X, float32(y+1)*r.tile-b.H-b.Y)
	r.body.VX, r.body.VY = 0, 0
	r.trailX = r.body.Bounds().X
}

// Horizon returns how far down the room the far scenery stands on: the floor under a level's main path, above its side paths, or a room's bottom.
func (r *Run) Horizon() float32 {
	if r.lvl != nil {
		return float32(r.lvl.lv.Segments[0].Y1+1) * r.tile
	}
	return float32(r.rows) * r.tile
}
