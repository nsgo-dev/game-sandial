package bots

import (
	"fmt"

	"github.com/nsgo-dev/game/pkg/tooling/playtest"
)

// The reward goals of design.md the adapter judges each run against. Its numbers are drafts the bots verify, so a missed goal is flagged in the report and never fails the playtest, which a playtest file's goals would.
const (
	goalRelicsMin, goalRelicsMax = 22, 26
	// goalTierPieces is the set tier some tag fills by the end of zone goalTierZone, counting from 1.
	goalTierPieces, goalTierZone   = "4", 3
	goalWeaponsMin, goalWeaponsMax = 2, 4
)

// SeriesGoals counts the runs that met and missed each goal by its checkpoint, such as "22 to 26 relics a run: missed".
const SeriesGoals = "goals"

// CounterMissed returns the counter a run sets when it missed goal: relics, tier_4 or weapon_chances.
func CounterMissed(goal string) string { return "missed_" + goal }

// judge tracks a run toward the goals and judges each at its checkpoint: the end of the route for a whole run's goals, and leaving zone goalTierZone for the tier's. A route that ends earlier, while later zones are not built, is judged at its end, so goals cover more of a run as zones arrive.
type judge struct {
	metrics *playtest.Collector
	relics  int
	// filled is that some tag filled goalTierPieces, and judged which goals are judged.
	filled bool
	judged map[string]bool
}

func newJudge(metrics *playtest.Collector) *judge {
	metrics.ConfigureSeries(SeriesGoals, "Runs meeting the draft goals of design.md", "runs", playtest.AggSum, nil)
	return &judge{metrics: metrics, judged: map[string]bool{}}
}

func (j *judge) tier(pieces string) {
	if pieces == goalTierPieces {
		j.filled = true
	}
}

// entered judges the tier goal once the run enters a zone past goalTierZone; zone counts from 0.
func (j *judge) entered(zone int) {
	if zone >= goalTierZone {
		j.judgeTier()
	}
}

// end judges every goal not judged yet when the run clears its route.
func (j *judge) end() {
	j.judgeTier()
	j.judge("relics", fmt.Sprintf("%d to %d relics a run", goalRelicsMin, goalRelicsMax), j.relics >= goalRelicsMin && j.relics <= goalRelicsMax)
	w := int(j.metrics.Counter(CounterWeaponChances))
	j.judge(CounterWeaponChances, fmt.Sprintf("%d to %d weapon swap chances a run", goalWeaponsMin, goalWeaponsMax), w >= goalWeaponsMin && w <= goalWeaponsMax)
}

func (j *judge) judgeTier() {
	j.judge("tier_"+goalTierPieces, fmt.Sprintf("a tag at %s by the end of zone %d", goalTierPieces, goalTierZone), j.filled)
}

func (j *judge) judge(id, goal string, met bool) {
	if j.judged[id] {
		return
	}
	j.judged[id] = true
	j.metrics.AddSeries(SeriesGoals, goal+": met", 0)
	bucket := goal + ": missed"
	j.metrics.AddSeries(SeriesGoals, bucket, 0)
	if met {
		j.metrics.AddSeries(SeriesGoals, goal+": met", 1)
		return
	}
	j.metrics.AddSeries(SeriesGoals, bucket, 1)
	j.metrics.FlagSeries(SeriesGoals, bucket, playtest.FlagWarning, "draft goal of design.md")
	j.metrics.Count(CounterMissed(id), 1)
}
