package sim

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// RoomKind is what a room of the route holds.
type RoomKind uint8

const (
	// RoomStart is the room a run sets out from, whose exit is open from the start.
	RoomStart RoomKind = iota
	// RoomCombat sends the waves of its encounter and opens its exit once they are beaten.
	RoomCombat
	// RoomShop opens a shop on entry, which holds the run until the player leaves it.
	RoomShop
	// RoomCamp restores some of the hero's health on entry and shows the hint of the zone's boss.
	RoomCamp
	// RoomBoss is where the zone's boss stands; its exit, which ends the zone, opens once the boss is beaten. A boss without a behavior yet leaves its room open, a placeholder.
	RoomBoss
	// RoomElite sends the waves of an elite encounter, one elite and a few regulars, and gives the elite's reward once they are beaten.
	RoomElite
	// RoomChest is a side-branch room offering a relic choice, replaced by a weapon at the chest table's chance.
	RoomChest
	// RoomEvent is a side-branch room presenting a character, ruin or small story with choices and outcomes.
	RoomEvent
	// RoomChallenge is a side-branch combat room with a condition (time limit or no damage), rewarding a rare relic or memories.
	RoomChallenge
	// RoomLevel is a zone's level, joined from its chunks: groups of enemies asleep along a main path to the boss door, its places and side paths. Its exit, the boss door, is always open.
	RoomLevel
	// RoomPassage is the safe walk from a zone's beaten boss to the next zone, a checkpoint where the memory keeper waits; its zone is the one it leaves.
	RoomPassage
)

// String returns "start", "combat", "elite", "shop", "camp", "boss", "chest", "event", "challenge", "level" or "passage".
func (k RoomKind) String() string {
	switch k {
	case RoomElite:
		return "elite"
	case RoomCombat:
		return "combat"
	case RoomShop:
		return "shop"
	case RoomCamp:
		return "camp"
	case RoomBoss:
		return "boss"
	case RoomChest:
		return "chest"
	case RoomEvent:
		return "event"
	case RoomChallenge:
		return "challenge"
	case RoomLevel:
		return "level"
	case RoomPassage:
		return "passage"
	}
	return "start"
}

// practice reports whether k is a room for practising in, the starting place, where no hit ends the run and no enemy drops parts.
func practice(k RoomKind) bool { return k == RoomStart }

// Stop is one room of a route.
type Stop struct {
	Kind RoomKind
	// Zone is the zone's row in content.Zones.
	Zone int
	// Encounter is the waves a combat, elite or challenge room sends, and nil in other rooms.
	Encounter *content.Encounter
	Layout    *content.Room
	// Level is the level a level stop plays, whose room is Layout, and nil in rooms.
	Level *Level
	// Branch is the side room offered at the fork leaving this room, active when BranchRank is within the zone's branches plus any extra branches from relics.
	Branch     *Stop
	BranchRank int
}

// Route returns the rooms a run of seed crosses: the starting place it sets out from, then zone after zone, each its level and its boss, or, for a zone not built as a level yet, its main path of combat, elite and shop rooms in an order the seed draws, its camp and its boss last, and between each boss and the next zone a rest passage. Each combat and elite room draws its own encounter of the zone while they last. The route runs through every zone from the first that has encounters, so it grows as zones are built.
func Route(c *content.Content, seed uint64) ([]Stop, error) { return RouteFor(c, seed, false) }

// RouteFor returns the Route of seed, which sets out from the first zone's level opening with the tutorial segments of c.Lessons in place of the starting place when tutorial is set; the rest of the route is the same either way.
func RouteFor(c *content.Content, seed uint64, tutorial bool) ([]Stop, error) {
	if len(c.Zones) == 0 {
		return nil, fmt.Errorf("sim: no zones")
	}
	if tutorial && !c.Zones[0].Level() {
		return nil, fmt.Errorf("sim: zone %s, where the tutorial is taught, is not built as a level", c.Zones[0].ID)
	}
	root := random.New(seed)
	rng, echo := root.Fork("route"), root.Fork("echo")
	route := []Stop{{Kind: RoomStart, Layout: c.Layouts[content.LayoutHub]}}
	if tutorial {
		route = route[:0]
	}
	for zone := range c.Zones {
		var path []Stop
		var err error
		if c.Zones[zone].Level() {
			path, err = levelPath(c, zone, rng, echo, tutorial && zone == 0)
		} else {
			path, err = zonePath(c, zone, rng, echo)
		}
		if err != nil {
			return nil, err
		}
		if path == nil {
			if zone == 0 {
				return nil, fmt.Errorf("sim: zone %s has no encounters", c.Zones[zone].ID)
			}
			break
		}
		if n := len(route); n > 0 && route[n-1].Kind == RoomBoss {
			route = append(route, Stop{Kind: RoomPassage, Zone: route[n-1].Zone, Layout: c.Layouts[content.LayoutPassage]})
		}
		route = append(route, path...)
	}
	return route, nil
}

// zonePath returns the rooms of zone's main path, its camp and its boss, or nil while the zone has no encounters to play. In a zone that has elites, the echo tier turns some combat rooms into elite rooms and mixes an elite into others, drawn from echo so the rest of the route stays as standard draws it.
func zonePath(c *content.Content, zone int, rng, echo *random.Stream) ([]Stop, error) {
	z := &c.Zones[zone]
	var regular, elite []*content.Encounter
	for _, e := range c.ZoneEncounters(z.ID) {
		if c.Elite(e) {
			elite = append(elite, e)
		} else {
			regular = append(regular, e)
		}
	}
	if len(regular) == 0 {
		return nil, nil
	}
	if z.EliteRooms > 0 && len(elite) == 0 {
		return nil, fmt.Errorf("sim: zone %s has elite rooms but no elite encounter", z.ID)
	}
	boss := c.Boss(z.Boss)
	if boss == nil {
		return nil, fmt.Errorf("sim: zone %s has no boss %s", z.ID, z.Boss)
	}
	random.Shuffle(rng, regular)
	random.Shuffle(rng, elite)
	combat, elites := z.CombatRooms, z.EliteRooms
	if len(elite) > 0 {
		moved := max(0, min(c.Echo.EliteRooms, combat-1))
		combat, elites = combat-moved, elites+moved
	}
	var path []Stop
	for i := range combat {
		e := regular[i%len(regular)]
		if len(z.Elites) > 0 && c.Echo.CombatElites > 0 && echo.Float64() < c.Echo.CombatElites {
			e = withElite(e, z.Elites[echo.Intn(len(z.Elites))])
		}
		path = append(path, Stop{Kind: RoomCombat, Zone: zone, Encounter: e, Layout: c.Layouts[e.Layout]})
	}
	for i := range elites {
		e := elite[i%len(elite)]
		path = append(path, Stop{Kind: RoomElite, Zone: zone, Encounter: e, Layout: c.Layouts[e.Layout]})
	}
	for range z.ShopRooms {
		path = append(path, Stop{Kind: RoomShop, Zone: zone, Layout: c.Layouts[content.LayoutShop]})
	}
	random.Shuffle(rng, path)
	if z.EventWeight+z.ChestWeight+z.ChallengeWeight > 0 && len(path) > 0 {
		slots := make([]int, len(path))
		for i := range slots {
			slots[i] = i
		}
		random.Shuffle(rng, slots)
		for k, idx := range slots {
			side := rollBranch(c, zone, z, regular, combat+k, rng)
			path[idx].Branch = &side
			path[idx].BranchRank = k + 1
		}
	}
	return append(path,
		Stop{Kind: RoomCamp, Zone: zone, Layout: c.Layouts[content.LayoutCamp]},
		Stop{Kind: RoomBoss, Zone: zone, Layout: c.Layouts[boss.Layout()]},
	), nil
}

// levelPath returns the level of zone and its boss's room, the level opening with the tutorial segments when tutorial is set.
func levelPath(c *content.Content, zone int, rng, echo *random.Stream, tutorial bool) ([]Stop, error) {
	z := &c.Zones[zone]
	boss := c.Boss(z.Boss)
	if boss == nil {
		return nil, fmt.Errorf("sim: zone %s has no boss %s", z.ID, z.Boss)
	}
	if len(c.ZoneEncounters(z.ID)) == 0 {
		// A zone without encounters to play ends the route before it, as one of rooms does.
		return nil, nil
	}
	lv, err := buildLevel(c, zone, rng, echo, tutorial)
	if err != nil {
		return nil, err
	}
	return []Stop{
		{Kind: RoomLevel, Zone: zone, Layout: lv.Room, Level: lv},
		{Kind: RoomBoss, Zone: zone, Layout: c.Layouts[boss.Layout()]},
	}, nil
}

// rollBranch draws one side-branch room of zone according to its event, chest and challenge weights.
func rollBranch(c *content.Content, zone int, z *content.Zone, regular []*content.Encounter, encIdx int, rng *random.Stream) Stop {
	total := z.EventWeight + z.ChestWeight + z.ChallengeWeight
	roll := rng.Float64() * total
	switch {
	case roll < z.EventWeight:
		return Stop{Kind: RoomEvent, Zone: zone, Layout: c.Layouts[content.LayoutEvent]}
	case roll < z.EventWeight+z.ChestWeight:
		return Stop{Kind: RoomChest, Zone: zone, Layout: c.Layouts[content.LayoutChest]}
	default:
		e := regular[encIdx%len(regular)]
		return Stop{Kind: RoomChallenge, Zone: zone, Encounter: e, Layout: c.Layouts[e.Layout]}
	}
}

// withElite returns a copy of e that sends elite in its last wave too, under an id of both.
func withElite(e *content.Encounter, elite string) *content.Encounter {
	out := *e
	out.ID = e.ID + "+" + elite
	out.Wave1, out.Wave2 = slices.Clone(e.Wave1), slices.Clone(e.Wave2)
	switch {
	case len(e.Wave3) > 0:
		out.Wave3 = append(slices.Clone(e.Wave3), elite)
	default:
		out.Wave2 = append(out.Wave2, elite)
	}
	return &out
}
