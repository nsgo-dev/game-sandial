package sim

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// Location is where on its route a run stands.
type Location struct {
	// Zone is the zone's row in content.Zones, and ZoneID its id.
	Zone   int
	ZoneID string
	// Room is the room's place on the route, counting from 0, of Rooms.
	Room, Rooms int
	Kind        RoomKind
	// ZoneSteps is how many steps ago the hero entered the zone, which the zone's title card shows for a while.
	ZoneSteps int
	// Segment is the segment of a level the hero stands in, or -1 in a room or between segments.
	Segment int
}

// sendWave sends the room's next wave, its enemies at spawn points the run's seed draws.
func (r *Run) sendWave() error {
	wave := r.waves[r.wave]
	r.wave++
	points := make([]int, len(r.spawnX))
	for i := range points {
		points[i] = i
	}
	random.Shuffle(r.waveRNG, points)
	for i, id := range wave {
		row := r.content.Enemy(id)
		if row == nil {
			return fmt.Errorf("sim: no enemy %q", id)
		}
		p := points[i%len(points)]
		if row.Behavior == content.BehaviorMirror {
			p = r.waterSpawn(points, p)
		}
		before := len(r.enemies)
		r.placeEnemies(row, r.spawnX[p], r.spawnY[p])
		r.growFoes(len(r.enemies) - before)
	}
	r.events = append(r.events, Event{Kind: EventWave, Target: r.currentStop().Encounter.ID})
	return nil
}

// stepWaves sends the next wave once the one fighting is beaten and the encounter's gap has passed, and opens the exit after the last.
func (r *Run) stepWaves() {
	if len(r.waves) == 0 || r.exitOpen {
		return
	}
	if r.nextWave < 0 {
		for _, e := range r.enemies {
			if !e.dead {
				return
			}
		}
		if r.wave == len(r.waves) {
			r.exitOpen = true
			stop := r.currentStop()
			r.events = append(r.events, Event{Kind: EventClear, Target: stop.Encounter.ID})
			e := &r.content.Economy
			switch stop.Kind {
			case RoomElite:
				r.earnRoom(e.EliteParts)
				r.remember(e.EliteMemories)
				r.reward(content.RewardsElite)
			case RoomChallenge:
				if r.challenge != nil && !r.challenge.failed {
					r.reward(content.RewardsChallenge)
				}
			default:
				r.earnRoom(e.CombatParts)
				r.reward(content.RewardsCombat)
			}
			return
		}
		r.nextWave = r.waveGap
	}
	if r.nextWave > 0 {
		r.nextWave--
		return
	}
	r.nextWave = -1
	// The encounters were checked against the enemies table when the content loaded.
	_ = r.sendWave()
}

// heal restores fraction of the hero's health, up to full, and returns how much it restored.
func (v *vitals) heal(fraction float64) int {
	return v.restore(int(math.Round(fraction * float64(v.maxHealth))))
}

// restore restores n health, up to full, and returns how much it restored.
func (v *vitals) restore(n int) int {
	n = max(0, min(n, v.maxHealth-v.health))
	v.health += n
	return n
}

// waterSpawn returns the first of points whose spawn point stands on water, in their drawn order, or else fallback.
func (r *Run) waterSpawn(points []int, fallback int) int {
	for _, p := range points {
		x := float32(r.spawnX[p])*r.tile + r.tile/2
		if _, ok := r.waterAt(x, float32(r.spawnY[p]+1)*r.tile); ok {
			return p
		}
	}
	return fallback
}

// remember adds n memories to what the run brings back.
func (r *Run) remember(n int) {
	if n > 0 {
		r.memories += n
		r.events = append(r.events, Event{Kind: EventMemory, Memories: n})
	}
}
