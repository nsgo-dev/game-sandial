package bots

import (
	"slices"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
)

// ledger is the profile a playtest file's runs build up in seed order, spending what each brings back on the cheapest unlock for sale, as a player saving for nothing in particular would. Each run still plays with the unlocks its file sets, so its replay stays exact; the ledger measures how many runs of that skill unlock everything. Once a profile holds every unlock the next run starts a fresh one, so a file's runs measure many profiles and their mean holds steady across seed sets, where a single profile's count moves by several runs.
type ledger struct {
	content *content.Content
	profile sim.Profile
	// seen is a profile every run of the file adds to and none restarts, which holds the codex the file's runs fill in.
	seen sim.Profile
	// runs is how many runs the file plays, played how many it has recorded, and completed how many profiles came to hold every unlock.
	runs, played, completed int
}

// record adds run, which ended or timed out, to the profile: the memories it handed in, which it spends, those a clear carries home for the next run to hand in at the starting place, and those a loss lost. It reports the unlocks held; on the run that holds them all, having bought the last at its starting place or with what it handed in, it judges the runs it took and starts a fresh profile, and on the file's last run, when no profile held them all, it judges the runs as falling short.
func (t *ledger) record(run *sim.Run, j *judge) {
	if t == nil {
		return
	}
	t.played++
	t.profile.Record(t.content, run)
	t.seen.Record(t.content, run)
	for t.buy() {
	}
	held := 0
	for i := range t.content.Unlocks {
		if t.profile.Holds(&t.content.Unlocks[i]) {
			held++
		}
	}
	j.metrics.SetCounter(CounterUnlocks, float64(held))
	j.metrics.SetCounter(CounterCodex, float64(t.seen.Codex.Len()))
	switch {
	case t.profile.Complete(t.content):
		t.completed++
		recordTally(j.metrics, TallyUnlockRuns, float64(t.profile.Runs))
		j.unlockRuns(t.profile.Runs)
		t.profile = sim.Profile{}
	case t.played == t.runs && t.completed == 0:
		j.unlockRuns(0)
	}
}

// handIn hands the memories the last clear carried home to the keeper of the starting place, or those run handed in to him in a rest passage, as the bot pushes up at him, and spends them.
func (t *ledger) handIn(run *sim.Run) {
	if t == nil {
		return
	}
	t.profile.HandIn()
	t.profile.Bank(run)
	for t.buy() {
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
