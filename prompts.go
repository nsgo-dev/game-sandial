package main

import (
	"slices"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/project"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
)

// inputDevice is the input device the player last used, whose bindings the prompts name.
var inputDevice = input.DeviceKeyboard

// firstDevice returns the device prompts name before the player touches any: touch where the pointer is a finger, the keyboard otherwise.
func firstDevice(env *core.Env) input.DeviceKind {
	if env != nil && env.Pointer() != core.PointerFine {
		return input.DeviceTouch
	}
	return input.DeviceKeyboard
}

// watchPads tells tracker of a controller in use when one of pads has a button pressed or a stick pushed.
func watchPads(tracker *input.DeviceTracker, pads []gamepad.Pad) {
	for _, p := range pads {
		active := slices.ContainsFunc(p.Buttons[:], func(v float32) bool { return v >= 0.5 }) ||
			slices.ContainsFunc(p.Axes[:], func(v float32) bool { return v >= 0.5 || v <= -0.5 })
		if active {
			tracker.OnGamepadActivity(p.Name)
			return
		}
	}
}

// keyOf names how the device in use does action, an action of game.yaml or "move", which moves on left and right.
func keyOf(action string) string {
	switch {
	case inputDevice == input.DeviceTouch:
		switch action {
		case "move", "up", "down":
			return tr("prompt.touch." + action)
		}
		return tr("prompt.touch.button", "name", tr("action."+action))
	case inputDevice.IsGamepad():
		if action == "move" {
			return tr("prompt.pad.move")
		}
		var names []string
		for _, b := range bindingsOf(action, project.KindGamepadButton) {
			names = append(names, padFor(padName(b.Button)))
		}
		if action == "up" || action == "down" {
			names = append([]string{tr("prompt.pad." + action)}, names...)
		}
		return strings.Join(names, " / ")
	}
	if action == "move" {
		return keyOf("left") + " " + keyOf("right")
	}
	var names []string
	for _, b := range bindingsOf(action, project.KindKey, project.KindKeyCode) {
		names = append(names, keyName(b.Key, b.Code))
	}
	return strings.Join(names, " / ")
}

// bindingsOf returns the bindings of action of the kinds given, as game.yaml binds them.
func bindingsOf(action string, kinds ...string) []project.Binding {
	var out []project.Binding
	for _, ac := range Project.Input.Actions {
		if ac.Name != action {
			continue
		}
		for _, b := range ac.Bindings {
			if slices.Contains(kinds, b.Kind) {
				out = append(out, b)
			}
		}
	}
	return out
}

// padFor picks the label of a controller button that the controller in use prints, of padName's "Xbox / PlayStation" pair.
func padFor(name string) string {
	xbox, ps, ok := strings.Cut(name, " / ")
	switch {
	case !ok:
		return name
	case inputDevice == input.DeviceGamepadPlayStation:
		return ps
	}
	return xbox
}

// lessonLines returns the prompts of a tutorial room: its title, what it teaches beyond its goals, and each goal, ticked once done.
func lessonLines(run *sim.Run, l sim.Lesson) (lines []string, done []bool) {
	lessons := run.Content().Lessons
	at := slices.IndexFunc(lessons, func(s content.Lesson) bool { return s.ID == l.ID })
	lines = append(lines, tr("lesson.title", "at", at+1, "of", len(lessons), "name", tr("lesson."+l.ID)))
	done = append(done, false)
	lines = append(lines, tr("lesson."+l.ID+".tip", "move", keyOf("move"), "attack", keyOf("attack")))
	done = append(done, false)
	for _, g := range l.Goals {
		text := tr("lesson.goal."+g.Goal, "jump", keyOf("jump"), "attack", keyOf("attack"), "up", keyOf("up"), "down", keyOf("down"), "dodge", keyOf("dodge"), "skill", keyOf("skill"))
		if g.Asks > 1 {
			text += "  " + tr("lesson.count", "done", g.Asks-g.Left, "asks", g.Asks)
		}
		if g.Done() {
			text = "✓ " + text
		}
		lines = append(lines, text)
		done = append(done, g.Done())
	}
	return lines, done
}
