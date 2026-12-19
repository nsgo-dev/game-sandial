package main

import (
	"encoding/json"
	"errors"

	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
)

// runSlot is the save slot of the run in progress, which a run writes on entering each room and at each checkpoint of a level, and deletes when it ends.
const runSlot = "run"

// runSaves returns the store of the run in progress, in the app's storage on every platform, bringing saves of earlier versions up to date.
func runSaves(st core.Storage) *save.Store {
	opts := []save.Option{save.WithVersion(sim.SaveVersion)}
	for from := 1; from < sim.SaveVersion; from++ {
		opts = append(opts, save.WithMigration(from, func(data json.RawMessage) (json.RawMessage, error) { return sim.MigrateSave(from, data) }))
	}
	return save.NewStorageStore(st, "game", opts...)
}

// offerResume reads the run left unfinished, if any, for the title to offer: the run resumed at the start of its room, or why its save cannot be read.
func (a *app) offerResume() {
	a.saved, a.savedNote = nil, ""
	var s sim.Save
	err := a.saves.Load(runSlot, &s)
	if errors.Is(err, save.ErrNotFound) {
		return
	}
	if err == nil {
		a.saved, err = sim.Resume(a.content, s)
	}
	switch {
	case errors.Is(err, save.ErrFutureVersion):
		a.savedNote = tr("save.future")
	case err != nil:
		a.savedNote = tr("save.broken")
	}
}

// keep writes the run in progress to its slot once it has entered a new room or reached a checkpoint of a level, and deletes the slot once the run has ended. A failed write keeps the save of an earlier room, which is all a player can be offered then.
func (a *app) keep() {
	if a.run.State() != sim.Playing {
		_ = a.saves.Delete(runSlot)
		return
	}
	for _, e := range a.run.Events() {
		if e.Kind == sim.EventEnter || e.Kind == sim.EventCheckpoint {
			if s, ok := a.run.Save(); ok {
				_ = a.saves.Save(runSlot, s)
			}
			return
		}
	}
}
