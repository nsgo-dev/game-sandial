package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// endOneRoomRun swaps the launch run for a run of the one start room and plays it to its exit, which ends it cleared, then leaves the results for the starting place.
func endOneRoomRun(t *testing.T, app *nsgotest.App, a *app) {
	t.Helper()
	one, err := sim.New(a.content)
	if err != nil {
		t.Fatal(err)
	}
	a.run, a.cleared = one, 0
	play(app, a, keyboard{app}, 30*time.Second)
	if _, ok := a.top().(*resultsScreen); a.run.State() != sim.Cleared || !ok {
		t.Fatalf("the run ended %v with %T open, want cleared and the results", a.run.State(), a.top())
	}
	press(app, "KeyJ", time.Second)
	if !inHub(a.run) || a.top() != nil || !a.zone.sleep.asleep {
		t.Fatalf("after the results the run is in %v with %T over it, want Ilo asleep in the starting place", a.run.Location().Kind, a.top())
	}
}

// press waits wait, then presses and releases the key at code.
func press(app *nsgotest.App, code string, wait time.Duration) {
	app.Advance(wait)
	app.KeyCodeDown(code)
	app.Advance(2 * frame)
	app.KeyCodeUp(code)
	app.Advance(2 * frame)
}

// tap presses the game canvas at pt in interface points, as a finger or the mouse does.
func tap(app *nsgotest.App, a *app, pt core.Point) {
	k := core.Points(a.uiK)
	at := a.gameToView(core.Point{X: pt.X * k, Y: pt.Y * k})
	app.PressAt("game-canvas", at)
	app.Advance(2 * frame)
}

// wake wakes Ilo with a press of attack and waits out her waking.
func wake(t *testing.T, app *nsgotest.App, a *app) {
	t.Helper()
	press(app, "KeyJ", 0)
	app.Advance(2 * time.Second)
	if a.zone.sleeping() {
		t.Fatal("Ilo sleeps on after a press")
	}
}

// walkTo walks Ilo by the arrow keys to the station of kind and lets go there.
func walkTo(t *testing.T, app *nsgotest.App, a *app, kind string) {
	t.Helper()
	held := ""
	let := func() {
		if held != "" {
			app.KeyUp(held)
			held = ""
		}
	}
	defer app.Advance(2 * frame)
	defer let()
	for range 20 * sim.StepRate {
		if s, ok := a.run.AtStation(); ok && s.Kind == kind && a.run.Hero().Grounded {
			return
		}
		var x float32
		for _, s := range a.run.Stations() {
			if s.Kind == kind {
				x, _ = s.Box.Center()
			}
		}
		key := "right"
		if hx, _ := a.run.Hero().Box.Center(); x < hx {
			key = "left"
		}
		if key != held {
			let()
			app.KeyDown(key)
			held = key
		}
		app.Advance(frame)
	}
	t.Fatalf("Ilo did not reach the %s, standing at %+v", kind, a.run.Hero().Box)
}

// openAt walks to the station of kind and pushes up at it, which opens what it holds.
func openAt(t *testing.T, app *nsgotest.App, a *app, kind string) {
	t.Helper()
	walkTo(t, app, a, kind)
	step(app, "KeyW")
	if a.top() == nil {
		t.Fatalf("up at the %s opened nothing", kind)
	}
}

// tileCenter returns the middle of item i of the screen on top.
func tileCenter(a *app, i int) core.Point {
	r := a.menuLayout(a.top().page(a), a.ui)[i]
	return core.Point{X: core.Points(r.x + r.w/2), Y: core.Points(r.y + r.h/2)}
}

// unlockTile returns the tile of the unlock of id on the unlock screen on top.
func unlockTile(t *testing.T, a *app, id string) int {
	t.Helper()
	s := a.top().(*unlockScreen)
	for k, i := range s.rows(a.content) {
		if a.content.Unlocks[i].ID == id {
			return k
		}
	}
	t.Fatalf("the %s shows no %s", s.station, id)
	return 0
}

func TestAnEndedRunLeadsToTheStartingPlaceWhereIloWakes(t *testing.T) {
	app, a := startFirstRun(t)
	if inHub(a.run) || !a.run.Tutorial() {
		t.Fatal("a first launch wakes in the starting place instead of the tutorial")
	}
	endOneRoomRun(t, app, a)
	p := a.profile
	if p.Runs != 1 || !slices.Contains(p.Milestones, "coast") || !slices.Contains(p.Unlocked, "merge_relics") {
		t.Fatalf("the cleared run left the profile at %+v, want one run, the coast reached and the merge relics granted", p)
	}
	at := a.run.Hero().Box
	app.Advance(time.Second)
	if a.run.Hero().Box != at {
		t.Fatal("the hero moved while Ilo slept")
	}
	wake(t, app, a)
	app.KeyDown("right")
	app.Advance(time.Second)
	app.KeyUp("right")
	if a.run.Hero().Box.X <= at.X {
		t.Fatal("the hero did not walk once awake")
	}

	app2, b := launch(t, nsgotest.Storage(storageOf(app)))
	press(app2, "KeyJ", time.Second)
	if !inHub(b.run) || !b.zone.sleeping() || b.profile.Runs != 1 || !b.run.Unlocks().Holds("merge_relics") {
		t.Fatalf("starting from the title again plays %v with the profile %+v, want Ilo waking in the starting place with the run kept", b.run.Location().Kind, b.profile)
	}
	// Walking out to the right sets out.
	wake(t, app2, b)
	play(app2, b, keyboard{app2}, 30*time.Second)
	if inHub(b.run) || b.run.Location().Room != 1 {
		t.Fatalf("walking right left the run at %+v", b.run.Location())
	}
}

func TestTheKeeperTakesTheMemoriesAClearCarriedHomeAndSellsUnlocks(t *testing.T) {
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	a.profile.Carried = 40
	wake(t, app, a)
	openAt(t, app, a, sim.StationKeeper)
	s, ok := a.top().(*unlockScreen)
	if !ok || s.station != sim.StationKeeper || s.handed != 40 || a.profile.Memories != 40 || a.profile.Carried != 0 {
		t.Fatalf("the keeper opened %T and left the profile at %+v, want 40 memories handed in", a.top(), a.profile)
	}
	if text := strings.Join(menuText(a), "|"); !strings.Contains(text, "交给守忆人 40 点回忆") || !strings.Contains(text, "一共交出 40 点") {
		t.Errorf("the keeper shows %q", text)
	}
	for _, i := range s.rows(a.content) {
		if a.content.Unlocks[i].Kind == content.UnlockStart {
			t.Fatal("the keeper shows a start option, which the pack holds")
		}
	}
	app.Advance(time.Second)

	// The pole is the first tile, under the cursor: attack buys it.
	step(app, "KeyJ")
	if cost := a.content.Unlock("pole").Cost; !slices.Contains(a.profile.Unlocked, "pole") || a.profile.Memories != 40-cost {
		t.Fatalf("attack on the pole left %v and %d memories, want it bought for %d", a.profile.Unlocked, a.profile.Memories, cost)
	}
	// A first tap shows a tile, a second acts on it.
	longbow := unlockTile(t, a, "longbow")
	tap(app, a, tileCenter(a, longbow))
	if s.cursor != longbow || slices.Contains(a.profile.Unlocked, "longbow") {
		t.Fatalf("one tap on the longbow left the cursor on %d and %v", s.cursor, a.profile.Unlocked)
	}
	tap(app, a, tileCenter(a, longbow))
	if !slices.Contains(a.profile.Unlocked, "longbow") {
		t.Fatalf("a second tap on the longbow left %v", a.profile.Unlocked)
	}
	// Back takes the purchases into the run in the starting place, where Ilo stands.
	at := a.run.Hero().Box
	tap(app, a, tileCenter(a, len(s.rows(a.content))))
	if a.top() != nil || !a.run.Unlocks().Holds("pole") || !inHub(a.run) || a.run.Hero().Box != at {
		t.Fatalf("leaving the keeper left %T open and the run holding %+v at %+v, want the pole held where Ilo stood at %+v", a.top(), a.run.Unlocks(), a.run.Hero().Box, at)
	}
	stored := storageOf(app)
	_, b := startGame(t, nsgotest.Storage(stored))
	if b.profile.Memories != a.profile.Memories || !slices.Contains(b.profile.Unlocked, "longbow") {
		t.Fatalf("the profile read back is %+v", b.profile)
	}
}

func TestThePackPicksStartOptionsAndTheSundialTheEchoTier(t *testing.T) {
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	a.profile.Unlocked = append(a.profile.Unlocked, "pole", "start_weapon")
	wake(t, app, a)
	openAt(t, app, a, sim.StationPack)
	s, ok := a.top().(*unlockScreen)
	if !ok || s.station != sim.StationPack {
		t.Fatalf("the pack opened %T", a.top())
	}
	weapon := unlockTile(t, a, "start_weapon")
	tap(app, a, tileCenter(a, weapon))
	tap(app, a, tileCenter(a, weapon))
	if a.profile.Weapon != "pole" || !slices.Contains(a.profile.Start, "start_weapon") {
		t.Fatalf("picking the weapon start left %+v, want it picked with the pole", a.profile)
	}
	// The controller's dodge backs out, and the run in the starting place holds the pole at once.
	app.ConnectGamepad(1, "Test Controller")
	app.SetGamepadButton(1, gamepad.ButtonEast, 1)
	app.Advance(2 * frame)
	app.SetGamepadButton(1, gamepad.ButtonEast, 0)
	app.Advance(2 * frame)
	if a.top() != nil || a.run.Weapon().ID != "pole" {
		t.Fatalf("backing out of the pack left %T open with the run holding %s, want the pole", a.top(), a.run.Weapon().ID)
	}
	app.DisconnectGamepad(1)

	openAt(t, app, a, sim.StationSundial)
	if _, ok := a.top().(*sundialScreen); !ok {
		t.Fatalf("the sundial opened %T", a.top())
	}
	step(app, "KeyD")
	if a.profile.Tier != 1 {
		t.Fatalf("right at the sundial picked echo %d, want echo 1", a.profile.Tier)
	}
	tapItem(t, app, a, "回去")
	if a.top() != nil || a.run.Echo() != 1 || a.run.Weapon().ID != "pole" {
		t.Fatalf("leaving the sundial left %T open with a run at echo %d holding %s, want echo 1 and the pole", a.top(), a.run.Echo(), a.run.Weapon().ID)
	}
}

func TestATapOnAStationsPromptActsAtIt(t *testing.T) {
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	wake(t, app, a)
	walkTo(t, app, a, sim.StationFire)
	r, ok := a.stationPrompt()
	if !ok {
		t.Fatal("the fire shows no prompt")
	}
	tap(app, a, core.Point{X: core.Points(r.x + r.w/2), Y: core.Points(r.y + r.h/2)})
	app.Advance(2 * frame)
	if _, ok := a.top().(*codexScreen); !ok {
		t.Fatalf("a tap on the fire's prompt opened %T, want the codex", a.top())
	}
}

// promptAt returns the middle of the prompt of the station Ilo stands at, in points of the game view.
func promptAt(t *testing.T, a *app) core.Point {
	t.Helper()
	r, ok := a.stationPrompt()
	if !ok {
		t.Fatal("the station shows no prompt")
	}
	k := core.Points(a.uiK)
	return a.gameToView(core.Point{X: core.Points(r.x+r.w/2) * k, Y: core.Points(r.y+r.h/2) * k})
}

func TestAFingerTapsWhileAnotherHoldsTheStick(t *testing.T) {
	// The controls stand beside the game on the first screen and over it on the second.
	for _, size := range []core.Size{{Width: 844, Height: 390}, {Width: 667, Height: 375}} {
		t.Run(fmt.Sprintf("%vx%v", size.Width, size.Height), func(t *testing.T) {
			app, a := startGame(t, nsgotest.Size(size.Width, size.Height), nsgotest.Environment(core.Environment{
				OS: core.OSIOS, Idiom: core.IdiomPhone, Pointer: core.PointerCoarse, Locale: "zh-Hans-CN", Lifecycle: core.LifecycleActive,
			}))
			endOneRoomRun(t, app, a)
			wake(t, app, a)
			walkTo(t, app, a, sim.StationFire)
			f := frameOf(a, "move")
			thumb := app.Touch("game-canvas", core.Point{X: f.Origin.X + f.Size.Width/2, Y: f.Origin.Y + f.Size.Height/2})
			app.Advance(2 * frame)
			if !a.touch.Stick("move").Active() {
				t.Fatal("the finger does not hold the stick")
			}
			app.Touch("game-canvas", promptAt(t, a)).Lift()
			app.Advance(4 * frame)
			if _, ok := a.top().(*codexScreen); !ok {
				t.Fatalf("a tap on the fire's prompt opened %T, want the codex", a.top())
			}
			// The thumb is still down as the menu takes the controls away.
			a.openScreen(&confirmScreen{})
			app.Advance(2 * frame)
			p := tileCenter(a, 0)
			k := core.Points(a.uiK)
			app.Touch("game-canvas", a.gameToView(core.Point{X: p.X * k, Y: p.Y * k})).Lift()
			app.Advance(2 * frame)
			if _, ok := a.top().(*codexScreen); !ok {
				t.Fatalf("a tap on cancel left %T open, want the codex under it", a.top())
			}
			thumb.Lift()
		})
	}
}

func TestAClickOnAPromptInTheHiddenSticksZoneActsAtTheStation(t *testing.T) {
	app, a := startGame(t, nsgotest.Size(1280, 720), nsgotest.Environment(core.Environment{
		OS: core.OSMacOS, Idiom: core.IdiomDesktop, Pointer: core.PointerFine, Locale: "zh-Hans-CN", Lifecycle: core.LifecycleActive,
	}))
	endOneRoomRun(t, app, a)
	wake(t, app, a)
	walkTo(t, app, a, sim.StationPack)
	at := promptAt(t, a)
	if f := frameOf(a, "move"); !f.Contains(at) {
		t.Fatalf("the pack's prompt at %+v stands outside the stick's zone %+v", at, f)
	}
	app.PressAt("game-canvas", at)
	app.Advance(4 * frame)
	if s, ok := a.top().(*unlockScreen); !ok || s.station != sim.StationPack {
		t.Fatalf("a click on the pack's prompt opened %T, want the pack", a.top())
	}
}

func TestAProfileOfANewerVersionIsNeverSavedOver(t *testing.T) {
	stored := map[string]string{}
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	for k, v := range storageOf(app) {
		stored[k] = v
	}
	var key string
	for k, v := range stored {
		if strings.HasPrefix(v, `{"version":1`) && strings.HasSuffix(k, "profile") && !strings.Contains(k, ".bak") {
			key = k
		}
	}
	if key == "" {
		t.Fatalf("no profile among %v", stored)
	}
	stored[key] = `{"version":999` + stored[key][12:]
	app2, b := startGame(t, nsgotest.Storage(stored))
	if b.profileNote == "" || !b.profileLocked {
		t.Fatal("a profile of a newer version was read without a note")
	}
	endOneRoomRun(t, app2, b)
	if got := storageOf(app2)[key]; got != stored[key] {
		t.Fatalf("the newer profile was saved over with %.60s", got)
	}
}

// TestScreenshotsOfTheStartingPlace draws the starting place with Ilo at each station, on a phone's and a desktop's shape, for a look at the stations and their prompts.
func TestScreenshotsOfTheStartingPlace(t *testing.T) {
	for _, size := range []struct {
		name string
		w, h core.Points
	}{{"phone", 844, 390}, {"desktop", 1280, 720}} {
		app, a := startGame(t, nsgotest.Size(size.w, size.h))
		endOneRoomRun(t, app, a)
		app.Screenshot("hub/" + size.name + "-asleep")
		wake(t, app, a)
		for _, kind := range []string{sim.StationPack, sim.StationFire, sim.StationKeeper, sim.StationSundial} {
			walkTo(t, app, a, kind)
			app.Advance(frame)
			app.Screenshot("hub/" + size.name + "-" + kind)
		}
	}
}
