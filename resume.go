package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/sim"
)

// runSlot is the save slot of the run in progress, which a run writes on entering each room and deletes when it ends.
const runSlot = "run"

// runSaves returns the store of the run in progress, in the app's storage on every platform, bringing saves of earlier versions up to date.
func runSaves(st core.Storage) *save.Store {
	opts := []save.Option{save.WithVersion(sim.SaveVersion)}
	for from := 1; from < sim.SaveVersion; from++ {
		opts = append(opts, save.WithMigration(from, func(data json.RawMessage) (json.RawMessage, error) { return sim.MigrateSave(from, data) }))
	}
	return save.NewStorageStore(st, "game", opts...)
}

// resumePrompt asks at launch whether to continue the run left unfinished or start a new one. run is the saved run, resumed, or nil when its save cannot be read, which leaves only a new run.
type resumePrompt struct {
	run    *sim.Run
	reason string
	cursor int
	// age counts the steps shown, and held is the input of the step before, to tell a press from a hold.
	age  int
	held sim.Input
}

// offerResume reads the run left unfinished, if any, and asks whether to continue it.
func (a *app) offerResume() {
	var s sim.Save
	err := a.saves.Load(runSlot, &s)
	if errors.Is(err, save.ErrNotFound) {
		return
	}
	p := &resumePrompt{}
	if err == nil {
		p.run, err = sim.Resume(a.content, s)
	}
	switch {
	case errors.Is(err, save.ErrFutureVersion):
		p.reason = "存档来自更新版本的游戏，这个版本读不了。"
	case err != nil:
		p.reason = "存档已损坏，或者游戏改版后对不上了。"
	}
	a.prompt = p
}

// cards returns the prompt's options: continue the saved run, when it could be read, and start a new one.
func (p *resumePrompt) cards(a *app) []card {
	fresh := card{title: "新的一局", sub: "放弃上一局", body: "从头出发，上一局就此作废"}
	if p.run == nil {
		fresh.sub = "从头出发"
		return []card{fresh}
	}
	loc, h := p.run.Location(), p.run.Hero()
	return []card{{
		title: "继续",
		sub:   fmt.Sprintf("%s · 第 %d 个房间", a.content.Zones[loc.Zone].Name, loc.Room),
		body:  fmt.Sprintf("生命 %d/%d · 遗物 %d 件 · 零件 %d，从这个房间开头接着打", h.Health, h.MaxHealth, len(p.run.Relics()), p.run.Parts()),
	}, fresh}
}

// stepPrompt moves the prompt's cursor by in and, on a press once the choice delay has passed, continues the saved run or starts a new one.
func (a *app) stepPrompt(in sim.Input) {
	p := a.prompt
	p.age++
	n := len(p.cards(a))
	const push = 0.5
	switch {
	case in.MoveX >= push && p.held.MoveX < push:
		p.cursor = (p.cursor + 1) % n
	case in.MoveX <= -push && p.held.MoveX > -push:
		p.cursor = (p.cursor + n - 1) % n
	}
	pressed := (in.Attack && !p.held.Attack) || (in.Jump && !p.held.Jump)
	p.held = in
	if !pressed || !p.ready(a) {
		return
	}
	a.prompt = nil
	if p.run != nil && p.cursor == 0 {
		a.run = p.run
		return
	}
	// A new run writes its save on leaving its first room, so the run given up is deleted now, bringing back what it had earned by its last room.
	_ = a.saves.Delete(runSlot)
	if p.run != nil {
		a.bringBack(p.run)
		return
	}
	a.newRun(a.profile.Unlocks(a.content))
}

// ready reports that the prompt has shown long enough for a press to pick, so a button held at launch picks nothing unseen.
func (p *resumePrompt) ready(a *app) bool {
	return p.age >= int(a.content.Economy.ChoiceDelay/sim.StepDuration)
}

// keep writes the run in progress to its slot once it has entered a new room, and deletes the slot once the run has ended. A failed write keeps the save of an earlier room, which is all a player can be offered then.
func (a *app) keep() {
	if a.run.State() != sim.Playing {
		_ = a.saves.Delete(runSlot)
		return
	}
	for _, e := range a.run.Events() {
		if e.Kind == sim.EventEnter {
			if s, ok := a.run.Save(); ok {
				_ = a.saves.Save(runSlot, s)
			}
			return
		}
	}
}

// drawPrompt draws the resume prompt over the run it offers.
func drawPrompt(d *core.Drawing, a *app, size core.Size) {
	p := a.prompt
	title, body := "上一局还没打完", ""
	if p.run == nil {
		title, body = "上一局无法继续", p.reason
	}
	drawCards(d, title, body, p.cards(a), p.cursor, p.ready(a), float32(size.Width), float32(size.Height))
}
