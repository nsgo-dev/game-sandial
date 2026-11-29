package sim

import (
	"fmt"

	"github.com/nsgo-dev/game/pkg/random"
	"github.com/oneo-me/game-test-02/content"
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
	// RoomBoss is where the zone's boss stands; its exit, which ends the zone, opens once the boss is beaten.
	RoomBoss
)

// String returns "start", "combat", "shop", "camp" or "boss".
func (k RoomKind) String() string {
	switch k {
	case RoomCombat:
		return "combat"
	case RoomShop:
		return "shop"
	case RoomCamp:
		return "camp"
	case RoomBoss:
		return "boss"
	}
	return "start"
}

// Stop is one room of a route.
type Stop struct {
	Kind RoomKind
	// Zone is the zone's row in content.Zones.
	Zone int
	// Encounter is the waves a combat room sends, and nil in other rooms.
	Encounter *content.Encounter
	Layout    *content.Room
}

// Route returns the rooms a run of seed crosses: the room it sets out from, then the first zone's main path of combat and shop rooms in an order the seed draws, its camp and its boss last. Each combat room draws its own encounter of the zone while they last.
func Route(c *content.Content, seed uint64) ([]Stop, error) {
	if len(c.Zones) == 0 {
		return nil, fmt.Errorf("sim: no zones")
	}
	rng := random.New(seed).Fork("route")
	route := []Stop{{Kind: RoomStart, Layout: c.Room}}
	const zone = 0
	z := &c.Zones[zone]
	if z.EliteRooms > 0 {
		return nil, fmt.Errorf("sim: zone %s has elite rooms, which runs cannot play yet", z.ID)
	}
	if b := c.Boss(z.Boss); b == nil || b.Behavior == "" {
		return nil, fmt.Errorf("sim: zone %s's boss %s has no behavior, which runs cannot play yet", z.ID, z.Boss)
	}
	encounters := c.ZoneEncounters(z.ID)
	if len(encounters) == 0 {
		return nil, fmt.Errorf("sim: zone %s has no encounters", z.ID)
	}
	random.Shuffle(rng, encounters)
	var path []Stop
	for i := range z.CombatRooms {
		e := encounters[i%len(encounters)]
		path = append(path, Stop{Kind: RoomCombat, Zone: zone, Encounter: e, Layout: c.Layouts[e.Layout]})
	}
	for range z.ShopRooms {
		path = append(path, Stop{Kind: RoomShop, Zone: zone, Layout: c.Layouts[content.LayoutShop]})
	}
	random.Shuffle(rng, path)
	route = append(route, path...)
	return append(route,
		Stop{Kind: RoomCamp, Zone: zone, Layout: c.Layouts[content.LayoutCamp]},
		Stop{Kind: RoomBoss, Zone: zone, Layout: c.Layouts[content.LayoutBoss]},
	), nil
}
