package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/nsgo-dev/game/pkg/project"
	"github.com/nsgo-dev/game/pkg/screen"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// ActionPause is the action that pauses a run and backs out of a screen, presentation's alone: the simulation never reads it.
const ActionPause = "pause"

// titleScreen is the screen the game opens on: continue the saved run or start one, the settings, and on a desktop quitting.
type titleScreen struct{ menuState }

func (t *titleScreen) page(a *app) page {
	p := page{title: Project.Title(), solid: true, emblem: true}
	if a.savedNote != "" {
		p.lines = append(p.lines, a.savedNote)
	}
	if r := a.saved; r != nil {
		loc, h := r.Location(), r.Hero()
		p.items = append(p.items,
			item{label: tr("title.continue"), note: tr("title.continue.note", "zone", tx(r.Zone().Name), "room", loc.Room+1, "health", h.Health, "max", h.MaxHealth), act: func(int) { a.leaveTitle(true) }},
			item{label: tr("title.new"), note: tr("title.new.note"), act: func(int) { a.leaveTitle(false) }})
	} else {
		p.items = append(p.items, item{label: tr("title.start"), act: func(int) { a.leaveTitle(false) }})
	}
	p.items = append(p.items, item{label: tr("settings.title"), act: func(int) { a.openScreen(&settingsScreen{}) }})
	if a.canQuit() {
		p.items = append(p.items, item{label: tr("title.quit"), act: func(int) { a.scope.Quit() }})
	}
	return p
}

// canQuit reports whether the title offers to quit: on a desktop, where an app has no other way the player expects.
func (a *app) canQuit() bool {
	if a.scope == nil {
		return false
	}
	switch core.Untracked(a.scope, a.env.OS) {
	case core.OSMacOS, core.OSWindows, core.OSLinux:
		return true
	}
	return false
}

// openTitle shows the title over everything, reading the saved run afresh.
func (a *app) openTitle() {
	a.stack = nil
	a.offerResume()
	a.openScreen(&titleScreen{})
}

// leaveTitle continues the saved run, or starts afresh where Ilo wakes: a saved run given up is deleted and its results show first.
func (a *app) leaveTitle(resume bool) {
	a.closeScreen()
	saved := a.saved
	a.saved, a.savedNote = nil, ""
	if resume && saved != nil {
		a.run = saved
		a.hero.reset()
		a.fx.reset()
		return
	}
	// A new run writes its save on leaving its first room, so the run given up is deleted now.
	_ = a.saves.Delete(runSlot)
	if saved != nil {
		a.openScreen(a.bringBack(saved, outcomeGaveUp))
		return
	}
	a.goHome()
}

// pauseScreen holds the run still: resume, the settings, giving the run up, or back to the title, which a run continues later from the start of its room.
type pauseScreen struct{ menuState }

func (s *pauseScreen) page(a *app) page {
	run := a.run
	loc := run.Location()
	p := page{title: tr("pause.title"), back: a.resume}
	p.lines = []string{tr("pause.where", "zone", tx(run.Zone().Name), "room", loc.Room+1, "rooms", loc.Rooms, "time", clock(run.Steps()))}
	leave := tr("pause.title.note")
	if !a.saves.Exists(runSlot) {
		leave = tr("pause.title.unsaved")
	}
	p.items = []item{
		{label: tr("pause.resume"), act: func(int) { a.resume() }},
		{label: tr("settings.title"), act: func(int) { a.openScreen(&settingsScreen{}) }},
	}
	if inHub(run) {
		// The starting place has nothing to give up, and leaving it keeps nothing to continue.
		p.lines = []string{tr("pause.hub")}
		leave = ""
	} else {
		p.items = append(p.items, item{label: tr("pause.giveup"), act: func(int) {
			a.openScreen(&confirmScreen{title: tr("pause.giveup.title"), line: tr("pause.giveup.line"), yes: tr("pause.giveup"), act: a.giveUp})
		}})
	}
	p.items = append(p.items, item{label: tr("pause.leave"), note: leave, act: func(int) { a.openTitle() }})
	p.side = func(d *core.Drawing, r rect) { sideText(d, r, buildLines(run)) }
	return p
}

// pause opens the pause screen over the run.
func (a *app) pause() {
	a.openScreen(&pauseScreen{})
}

// resume closes the pause screen, and the touch controls come back at full strength.
func (a *app) resume() {
	a.closeScreen()
	if a.touch != nil {
		a.touch.Wake()
	}
}

// giveUp ends the run in progress as given up, deleting its save and bringing back what it had earned.
func (a *app) giveUp() {
	a.stack = nil
	_ = a.saves.Delete(runSlot)
	a.openScreen(a.bringBack(a.run, outcomeGaveUp))
}

// buildLines describes a run's build for a side panel: its weapon, its tags toward their sets and each relic it holds.
func buildLines(run *sim.Run) []sideLine {
	var out []sideLine
	if w := run.Weapon(); w != nil {
		out = append(out, sideLine{text: tx(w.Name), head: true}, sideLine{text: tx(w.Text), dim: true})
	}
	if tags := run.Tags(); len(tags) > 0 {
		var parts []string
		for _, t := range tags {
			parts = append(parts, fmt.Sprintf("%s %d/%d", tx(t.Tag.Name), t.Count, t.Next))
		}
		out = append(out, sideLine{text: strings.Join(parts, "  ")})
	}
	relics := run.Relics()
	out = append(out, sideLine{text: tr("build.relics", "count", len(relics)), head: true})
	for _, r := range relics {
		out = append(out, sideLine{text: tx(r.Name)}, sideLine{text: describe(r), dim: true})
	}
	return out
}

// clock returns steps of a run as minutes and seconds.
func clock(steps int) string {
	s := steps / sim.StepRate
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// confirmScreen asks before something that cannot be taken back.
type confirmScreen struct {
	menuState
	title, line, yes string
	act              func()
}

func (s *confirmScreen) page(a *app) page {
	return page{title: s.title, lines: []string{s.line}, back: a.closeScreen, items: []item{
		{label: tr("menu.cancel"), pair: true, act: func(int) { a.closeScreen() }},
		{label: s.yes, pair: true, act: func(int) { s.act() }},
	}}
}

// How a run ended, for its results.
const (
	outcomeDied = iota
	outcomeCleared
	outcomeGaveUp
)

// resultsScreen sums up a run that ended before Ilo wakes in the starting place: how far it got and how long it took, what ended it, what it built, and the memories it handed in, carried home or lost.
type resultsScreen struct {
	menuState
	run     *sim.Run
	outcome int
	granted []*content.Unlock
	// echo is the echo tier the run's clear unlocked, or 0.
	echo int
}

func (s *resultsScreen) page(a *app) page {
	run := s.run
	loc := run.Location()
	title := map[int]string{outcomeDied: tr("results.died"), outcomeCleared: tr("results.cleared"), outcomeGaveUp: tr("results.gaveup")}[s.outcome]
	stamp := "stamp-cleared"
	if s.outcome != outcomeCleared {
		stamp = "stamp-fallen"
	}
	p := page{title: title, ledger: stamp, lost: s.outcome == outcomeDied}
	p.lines = append(p.lines,
		tr("results.echo", "tier", echoName(run.Echo())),
		tr("results.reached", "zone", tx(run.Zone().Name), "room", loc.Room+1, "rooms", loc.Rooms),
		tr("results.stats", "time", clock(run.Steps()), "relics", len(run.Relics()), "parts", run.Parts()))
	if s.outcome == outcomeDied {
		p.lines = append(p.lines, deathReview(a.content, run.KilledBy())...)
	}
	p.lines = append(p.lines, memoryResults(run))
	if names := grantedNames(s.granted, s.echo); len(names) > 0 {
		p.lines = append(p.lines, tr("results.granted", "names", strings.Join(names, tr("list.sep"))))
	}
	p.items = []item{{label: tr("results.next"), pair: true, act: func(int) {
		if s.age >= int(a.content.Economy.ChoiceDelay/sim.StepDuration) {
			a.closeScreen()
			a.goHome()
		}
	}}, {label: tr("codex.title"), pair: true, act: func(int) { a.openScreen(newCodex()) }}}
	p.side = func(d *core.Drawing, r rect) { sideText(d, r, buildLines(run)) }
	return p
}

// memoryResults says what became of the memories run earned: those handed in to the keeper on the way, and those a clear carries home or a loss lost.
func memoryResults(run *sim.Run) string {
	switch {
	case run.State() == sim.Cleared:
		return tr("results.memories.cleared", "handed", run.Handed(), "count", run.Memories())
	case run.Lost() > 0:
		return tr("results.memories.lost", "handed", run.Handed(), "count", run.Lost())
	}
	return tr("results.memories", "handed", run.Handed())
}

// deathReview returns the lines of a lost run's results that say what ended it, as Run.KilledBy gives it: the enemy or boss and its move, then a tip on how to avoid that move, wrapped to the menu's width.
func deathReview(c *content.Content, killedBy string) []string {
	name, m := killerName(c, killedBy), c.Move(killedBy)
	var out []string
	switch {
	case name != "" && m != nil:
		out = append(out, tr("results.killer.move", "name", name, "move", tx(m.Name)))
	case name != "":
		out = append(out, tr("results.killer", "name", name))
	case m != nil:
		out = append(out, tr("results.killer", "name", tx(m.Name)))
	}
	if m != nil {
		out = append(out, wrapGuess(tr("results.tip", "tip", tx(m.Tip)), menuWidth-32, smallFont)...)
	}
	return out
}

// killerName names the enemy or boss whose move, as Run.KilledBy gives it, ended a run.
func killerName(c *content.Content, killedBy string) string {
	id, _, _ := strings.Cut(killedBy, "/")
	if e := c.Enemy(id); e != nil {
		return tx(e.Name)
	}
	if b := c.Boss(id); b != nil {
		return tx(b.Name)
	}
	return ""
}

// settingsScreen holds the settings on three tabs: the language and screen shake, the display, and the controls.
type settingsScreen struct {
	menuState
	tab int
}

func (s *settingsScreen) page(a *app) page {
	p := page{title: tr("settings.title"), back: a.closeScreen}
	for i, key := range []string{"settings.general", "settings.display", "settings.controls"} {
		p.items = append(p.items, item{label: tr(key), tab: true, on: s.tab == i, act: func(int) { s.tab = i }})
	}
	set := a.settings
	switch s.tab {
	case 0:
		langs := []string{"", langZh, langEn}
		names := []string{tr("settings.language.system"), "中文", "English"}
		p.items = append(p.items, option(tr("settings.language"), langs, set.Language, names, func(v string) {
			a.changeSettings(func(s *settings) { s.Language = v })
		}))
		p.items = append(p.items, option(tr("settings.shake"), shakeSteps, set.Shake, []string{tr("settings.off"), tr("settings.shake.low"), tr("settings.shake.full")}, func(v float64) {
			a.changeSettings(func(s *settings) { s.Shake = v })
		}))
	case 1:
		if a.scope != nil && screen.CanFullScreen(a.env) && a.canQuit() {
			p.items = append(p.items, option(tr("settings.fullscreen"), []bool{false, true}, set.Fullscreen, []string{tr("settings.off"), tr("settings.on")}, func(v bool) {
				a.changeSettings(func(s *settings) { s.Fullscreen = v })
			}))
		}
		p.items = append(p.items, option(tr("settings.quality"), []string{qualityAuto, qualityLow, qualityHigh}, set.Quality, []string{tr("settings.auto"), tr("settings.quality.low"), tr("settings.quality.high")}, func(v string) {
			a.changeSettings(func(s *settings) { s.Quality = v })
		}))
		p.items = append(p.items, option(tr("settings.detail"), []string{detailAuto, detailSimple, detailFull}, set.Detail, []string{tr("settings.auto"), tr("settings.detail.simple"), tr("settings.detail.full")}, func(v string) {
			a.changeSettings(func(s *settings) { s.Detail = v })
		}))
	case 2:
		p.items = append(p.items, item{label: tr("settings.touch"), act: func(int) { a.openScreen(newTouchEditor(a)) }})
		p.items = append(p.items, option(tr("settings.mirrored"), []bool{false, true}, set.Mirrored, []string{tr("settings.off"), tr("settings.on")}, func(v bool) {
			a.changeSettings(func(s *settings) { s.Mirrored = v })
		}))
		p.side = func(d *core.Drawing, r rect) { sideText(d, r, bindingLines()) }
	}
	p.items = append(p.items, item{label: tr("menu.back"), act: func(int) { a.closeScreen() }})
	return p
}

// option returns an item that steps through values, showing the name of the one held.
func option[T comparable](label string, values []T, held T, names []string, set func(T)) item {
	at := max(slices.Index(values, held), 0)
	return item{label: label, value: names[at], act: func(dir int) {
		if dir == 0 {
			dir = 1
		}
		set(values[(at+dir+len(values))%len(values)])
	}}
}

// bindingLines lists each action with its keys and its controller buttons, from game.yaml.
func bindingLines() []sideLine {
	out := []sideLine{{text: tr("settings.bindings"), head: true}}
	names := map[string]string{"left": "move", "right": "move", "up": "move", "down": "move"}
	var keys, pads []string
	flush := func(action string) {
		switch {
		case action == "move":
			out = append(out, sideLine{text: tr("action.move")}, sideLine{text: tr("bindings.move"), dim: true})
			keys, pads = nil, nil
			return
		case len(keys)+len(pads) == 0:
			return
		}
		out = append(out, sideLine{text: tr("action." + action)}, sideLine{text: strings.Join(keys, " / ") + " · " + strings.Join(pads, " / "), dim: true})
		keys, pads = nil, nil
	}
	group := ""
	for _, ac := range Project.Input.Actions {
		g := ac.Name
		if n, ok := names[ac.Name]; ok {
			g = n
		}
		if g != group {
			flush(group)
			group = g
		}
		for _, b := range ac.Bindings {
			switch b.Kind {
			case project.KindKey, project.KindKeyCode:
				keys = append(keys, keyName(b.Key, b.Code))
			case project.KindGamepadButton:
				pads = append(pads, padName(b.Button))
			}
		}
	}
	flush(group)
	return out
}

// keyName names a key binding as its keycap reads.
func keyName(key, code string) string {
	switch key {
	case "left":
		return "←"
	case "right":
		return "→"
	case "up":
		return "↑"
	case "down":
		return "↓"
	case "":
	default:
		return tr("key." + key)
	}
	if k, ok := strings.CutPrefix(code, "Key"); ok {
		return k
	}
	return tr("key." + code)
}

// padName names a controller button by the labels of the common controllers.
func padName(button string) string {
	switch button {
	case "south":
		return "A / ×"
	case "east":
		return "B / ○"
	case "west":
		return "X / □"
	case "north":
		return "Y / △"
	case "dpadLeft":
		return "D-pad ←"
	case "dpadRight":
		return "D-pad →"
	case "dpadUp":
		return "D-pad ↑"
	case "dpadDown":
		return "D-pad ↓"
	case "start":
		return "Start"
	}
	return button
}
