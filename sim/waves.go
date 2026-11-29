package sim

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/game/pkg/random"
)

// Location is where on its route a run stands.
type Location struct {
	// Zone is the zone's row in content.Zones, and ZoneID its id.
	Zone   int
	ZoneID string
	// Room is the room's place on the route, counting from 0, of Rooms.
	Room, Rooms int
	Kind        RoomKind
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
		before := len(r.enemies)
		r.placeEnemies(row, r.spawnX[p], r.spawnY[p])
		for range len(r.enemies) - before {
			r.swing.struck = append(r.swing.struck, false)
			for k := range r.blades {
				r.blades[k].struck = append(r.blades[k].struck, false)
				r.blades[k].hit = append(r.blades[k].hit, false)
			}
		}
	}
	r.events = append(r.events, Event{Kind: EventWave, Target: r.route[r.at].Encounter.ID})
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
			r.events = append(r.events, Event{Kind: EventClear, Target: r.route[r.at].Encounter.ID})
			r.earnRoom(r.content.Economy.CombatParts)
			r.reward()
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
