package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// begin presses a key no action binds on the title's prompt, as any key begins.
func begin(app *nsgotest.App) {
	app.Advance(2 * frame)
	app.KeyCodeDown("KeyN")
	app.Advance(2 * frame)
	app.KeyCodeUp("KeyN")
	app.Advance(2 * frame)
}

func TestTheTitleIsTheStartingPlaceAtDawnWithIloAsleep(t *testing.T) {
	app, a := launch(t)
	if _, ok := a.top().(*titleScreen); !ok {
		t.Fatalf("the game opened on %T, want the title", a.top())
	}
	if !inHub(a.run) || !a.zone.sleep.asleep {
		t.Fatalf("behind the title the run is in %v, asleep %v; want Ilo asleep in the starting place", a.run.Location().Kind, a.zone.sleep.asleep)
	}
	if a.solid() {
		t.Fatal("the title hides the world behind it")
	}
	steps, drift := a.run.Steps(), a.zone.drift
	app.Advance(time.Second)
	if a.run.Steps() <= steps || a.zone.drift <= drift {
		t.Fatalf("over a second the scene went from step %d to %d and drifted from %v to %v; want it alive", steps, a.run.Steps(), drift, a.zone.drift)
	}
	if len(a.logo) == 0 || a.logoTier().atlas.Frames["logo.png"].Width == 0 {
		t.Fatal("the logo's atlases hold no logo.png")
	}
	d := &core.Drawing{}
	a.drawMenu(d, a.top(), a.ui)
	if text := strings.Join(drawnText(d), "|"); !strings.Contains(text, "开始") {
		t.Errorf("the title shows %q, want the prompt to begin", text)
	}
}

func TestAnyKeyOnTheTitleLeadsIntoTheStartingPlace(t *testing.T) {
	app, a := launch(t)
	a.profile.Runs = 1
	begin(app)
	if a.top() != nil || !inHub(a.run) {
		t.Fatalf("after a key on the title %T is open and the run is in %v, want the starting place", a.top(), a.run.Location().Kind)
	}
	if a.zone.sleep.asleep || !a.zone.sleeping() {
		t.Fatal("the key that began does not wake Ilo")
	}
	app.Advance(2 * time.Second)
	if a.zone.sleeping() {
		t.Fatal("Ilo is still waking two seconds after the title")
	}
}

func TestATapOnTheTitleBegins(t *testing.T) {
	app, a := launch(t)
	app.Advance(2 * frame)
	tap(app, a, core.Point{X: 40, Y: 40})
	if a.top() != nil {
		t.Fatalf("after a tap on the title %T is open, want the run", a.top())
	}
}

func TestTheTitleNamesTheGameInEachLanguage(t *testing.T) {
	defer setLanguage(langZh)
	for l, want := range map[string]string{langZh: "沙晷", langEn: "Sandial"} {
		setLanguage(l)
		if got := tr("game.name"); got != want {
			t.Errorf("%s: the game is named %q, want %q", l, got, want)
		}
	}
	if Project.Name != "Sandial" {
		t.Errorf("game.yaml names the game %q, want Sandial", Project.Name)
	}
}

func TestQuittingFromTheStartingPlaceOnADesktop(t *testing.T) {
	app, a := launch(t)
	if !a.canQuit() {
		t.Skip("the test does not run on a desktop")
	}
	a.profile.Runs = 1
	begin(app)
	a.pause()
	app.Advance(2 * frame)
	var labels []string
	for _, it := range a.top().page(a).items {
		labels = append(labels, it.label)
	}
	if !slices.Contains(labels, "退出") {
		t.Errorf("the starting place's pause shows %v, want quitting", labels)
	}
}
