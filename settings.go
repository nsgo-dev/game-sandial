package main

import (
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

// settingsVersion is the version of the settings the device keeps; a change of their format adds a migration.
const settingsVersion = 1

// settings are the player's choices on the settings screens, kept on the device apart from the run and the profile.
type settings struct {
	// Language is langZh or langEn, or "" to follow the device.
	Language string `json:"language,omitempty"`
	// Shake scales how much the screen shakes, 0 turning it off.
	Shake float64 `json:"shake"`
	// Fullscreen fills the screen with the window on a desktop.
	Fullscreen bool `json:"fullscreen,omitempty"`
	// Quality is qualityAuto, qualityLow or qualityHigh: the art tiers the game may load.
	Quality string `json:"quality,omitempty"`
	// Detail is detailAuto, detailSimple or detailFull: whether the HUD and the screens show the finer numbers and lists a desktop has room for.
	Detail string `json:"detail,omitempty"`
	// Mirrored swaps the touch controls between the left and right for left-handed play.
	Mirrored bool `json:"mirrored,omitempty"`
	// Touch holds how the player moved and sized each touch control, by its id in data/touch.yaml.
	Touch map[string]touchEdit `json:"touch,omitempty"`
	// WideTouch holds the same for data/touch.wide.yaml, the layout in the side margins of a wide screen.
	WideTouch map[string]touchEdit `json:"wideTouch,omitempty"`
}

// edits returns the player's edits of the layout in the side margins when wide says so, and of the one over the world otherwise.
func (s *settings) edits(wide bool) *map[string]touchEdit {
	if wide {
		return &s.WideTouch
	}
	return &s.Touch
}

const (
	qualityAuto = ""
	qualityLow  = "low"
	qualityHigh = "high"

	detailAuto   = ""
	detailSimple = "simple"
	detailFull   = "full"
)

// shakeSteps are the screen shake strengths the settings offer.
var shakeSteps = []float64{0, 0.5, 1}

func defaultSettings() settings { return settings{Shake: 1} }

// Validate keeps every setting to a value the screens offer, so an edited or damaged file cannot break them.
func (s *settings) Validate() {
	if s.Language != langZh && s.Language != langEn {
		s.Language = ""
	}
	s.Shake = min(max(s.Shake, 0), 1)
	if s.Quality != qualityLow && s.Quality != qualityHigh {
		s.Quality = qualityAuto
	}
	if s.Detail != detailSimple && s.Detail != detailFull {
		s.Detail = detailAuto
	}
	for _, m := range []map[string]touchEdit{s.Touch, s.WideTouch} {
		for id, e := range m {
			e.clamp()
			m[id] = e
		}
	}
}

// settingsStore returns the store of the settings, in the app's storage on every platform.
func settingsStore(st core.Storage) *save.SettingsStore[settings] {
	return save.NewSettingsStore(save.StorageBackend(st, ""), defaultSettings, save.WithSettingsVersion(settingsVersion))
}

// loadSettings reads the settings, or the defaults when there are none or they cannot be read, and applies them.
func (a *app) loadSettings() {
	s, err := a.settingsStore.Load()
	if err != nil {
		s = defaultSettings()
	}
	a.settings = s
	a.applySettings()
}

// changeSettings applies a change to the settings and keeps them.
func (a *app) changeSettings(change func(*settings)) {
	change(&a.settings)
	a.settings.Validate()
	a.applySettings()
	_ = a.settingsStore.Save(a.settings)
}

// applySettings puts the settings into effect: the language, the art quality, the window and the touch layout.
func (a *app) applySettings() {
	s := a.settings
	l := s.Language
	if l == "" {
		l = systemLanguage(a.env)
	}
	setLanguage(l)
	if a.scope != nil {
		desktop.SetTitle(a.scope, tr("game.name"))
	}
	a.low = s.Quality == qualityLow || (s.Quality == qualityAuto && a.lowDevice)
	if a.video != nil {
		_ = a.video.Apply(save.DisplaySettings{Fullscreen: s.Fullscreen, AutoDropLowPower: true})
	}
	if a.touch != nil {
		a.layTouch()
	}
}

// detail reports whether the HUD and screens show the finer detail: as the settings say, or by default where the pointer is a mouse.
func (a *app) detail() bool {
	switch a.settings.Detail {
	case detailSimple:
		return false
	case detailFull:
		return true
	}
	return a.scope != nil && core.Untracked(a.scope, a.env.Pointer) == core.PointerFine
}
