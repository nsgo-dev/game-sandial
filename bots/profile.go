package bots

import (
	"slices"

	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// ledger is the profile a playtest file's runs build up in seed order, spending what each brings back on the cheapest unlock for sale, as a player saving for nothing in particular would. Each run still plays with the unlocks its file sets, so its replay stays exact; the ledger measures how many runs of that skill unlock everything.
type ledger struct {
	content *content.Content
	profile sim.Profile
	// runs is how many runs the file plays, and done that the profile has held every unlock.
	runs int
	done bool
}

// record adds run, which ended or timed out, to the profile, spends its memories, and reports the unlocks held; on the run that holds them all, or the file's last run short of them, it judges the runs it took.
func (t *ledger) record(run *sim.Run, j *judge) {
	if t == nil {
		return
	}
	t.profile.Record(t.content, run)
	for t.buy() {
	}
	held := 0
	for i := range t.content.Unlocks {
		if t.profile.Holds(&t.content.Unlocks[i]) {
			held++
		}
	}
	j.metrics.SetCounter(CounterUnlocks, float64(held))
	j.metrics.SetCounter(CounterCodex, float64(t.profile.Codex.Len()))
	switch {
	case t.done:
	case t.profile.Complete(t.content):
		t.done = true
		j.metrics.SetCounter(CounterUnlockRuns, float64(t.profile.Runs))
		j.unlockRuns(t.profile.Runs)
	case t.profile.Runs == t.runs:
		j.unlockRuns(0)
	}
}

// buy spends memories on the cheapest unlock for sale, the first in the table among equals, and reports whether there was one.
func (t *ledger) buy() bool {
	var best *content.Unlock
	for i := range t.content.Unlocks {
		row := &t.content.Unlocks[i]
		if t.profile.CanBuy(row) && (best == nil || row.Cost < best.Cost) {
			best = row
		}
	}
	return best != nil && t.profile.Buy(best) == nil
}

// holdsWeapons reports whether u holds some weapon unlock, without which a run offers no weapon and its swap chances are not judged.
func holdsWeapons(c *content.Content, u sim.Unlocks) bool {
	return slices.ContainsFunc(c.Unlocks, func(row content.Unlock) bool {
		return row.Kind == content.UnlockWeapon && (row.Held() || u.Holds(row.ID))
	})
}
