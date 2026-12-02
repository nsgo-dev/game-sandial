package main

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// endOneRoomRun swaps the launch run for a run of the one start room and plays it to its exit, which ends it cleared.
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
	if a.camp == nil || a.top() != nil {
		t.Fatalf("after the results the camp is %v with %T over it, want the camp", a.camp, a.top())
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
	at := a.viewport.GameToView(a.currentViewSize(), core.Point{X: pt.X * k, Y: pt.Y * k})
	app.PressAt("game-canvas", at)
	app.Advance(2 * frame)
}

// tileCenter returns the middle of camp tile i, of the tile that sets out when i is just past the unlocks, of the one that picks the echo tier after it, or of the one that opens the codex after that.
func tileCenter(a *app, i int) core.Point {
	tiles, depart, echo, codex, _ := campLayout(len(a.content.Unlocks), a.ui, a.echoTile() >= 0)
	r := depart
	switch {
	case i < len(tiles):
		r = tiles[i]
	case i == a.codexTile():
		r = codex
	case i > len(tiles):
		r = echo
	}
	return core.Point{X: core.Points(r.x + r.w/2), Y: core.Points(r.y + r.h/2)}
}

// unlockIndex returns the camp tile of the unlock of id.
func unlockIndex(t *testing.T, a *app, id string) int {
	t.Helper()
	i := slices.IndexFunc(a.content.Unlocks, func(u content.Unlock) bool { return u.ID == id })
	if i < 0 {
		t.Fatalf("no unlock %s", id)
	}
	return i
}

func TestAnEndedRunIsKeptInTheProfileAndTheCampOpensOnTheNextLaunch(t *testing.T) {
	app, a := startGame(t)
	if a.camp != nil {
		t.Fatal("a first launch opens the camp instead of a run")
	}
	endOneRoomRun(t, app, a)
	p := a.profile
	if p.Runs != 1 || !slices.Contains(p.Milestones, "coast") || !slices.Contains(p.Unlocked, "merge_relics") {
		t.Fatalf("the cleared run left the profile at %+v, want one run, the coast reached and the merge relics granted", p)
	}

	app2, b := launch(t, nsgotest.Storage(storageOf(app)))
	press(app2, "KeyJ", time.Second)
	if b.camp == nil || b.camp.brought != -1 || b.profile.Runs != 1 {
		t.Fatalf("starting from the title again shows the camp %+v with the profile %+v, want the camp and the run kept", b.camp, b.profile)
	}
	app2.Advance(time.Second)
	tap(app2, b, tileCenter(b, len(b.content.Unlocks)))
	if b.camp != nil || !b.run.Unlocks().Holds("merge_relics") {
		t.Fatalf("setting out left the camp %v and started a run holding %+v", b.camp, b.run.Unlocks())
	}
}

func TestAClearUnlocksEchoOneWhichTheCampPicksBeforeARun(t *testing.T) {
	app, a := startGame(t)
	if a.echoTile() >= 0 {
		t.Fatal("the camp offers echo tiers before a clear")
	}
	one, err := sim.New(a.content)
	if err != nil {
		t.Fatal(err)
	}
	a.run, a.cleared = one, 0
	play(app, a, keyboard{app}, 30*time.Second)
	res, ok := a.top().(*resultsScreen)
	if !ok || res.echo != 1 || a.profile.TopEcho(a.content) != 1 {
		t.Fatalf("the first clear opened %T unlocking echo %d, want the results unlocking echo 1", a.top(), a.profile.TopEcho(a.content))
	}
	press(app, "KeyJ", time.Second)
	app.Advance(time.Second)
	echo := a.echoTile()
	if echo < 0 {
		t.Fatal("the camp after a clear offers no echo tier")
	}
	// From the tile that sets out, left reaches the echo tier.
	a.camp.cursor = len(a.content.Unlocks)
	app.KeyCodeDown("KeyA")
	app.Advance(2 * frame)
	app.KeyCodeUp("KeyA")
	app.Advance(2 * frame)
	if a.camp.cursor != echo {
		t.Fatalf("left from the tile that sets out moved to %d, want the echo tier at %d", a.camp.cursor, echo)
	}
	press(app, "KeyJ", 0)
	if a.profile.Tier != 1 {
		t.Fatalf("attack on the echo tier picked %d, want echo 1", a.profile.Tier)
	}
	tap(app, a, tileCenter(a, echo))
	if a.profile.Tier != 0 {
		t.Fatalf("a tap past the top tier picked %d, want standard again", a.profile.Tier)
	}
	tap(app, a, tileCenter(a, echo))
	tap(app, a, tileCenter(a, len(a.content.Unlocks)))
	if a.camp != nil || a.run.Echo() != 1 {
		t.Fatalf("setting out left the camp %v with a run at echo %d, want echo 1", a.camp, a.run.Echo())
	}
}

func TestTheCampSpendsMemoriesAndPicksStartOptionsByKeysAndTaps(t *testing.T) {
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	a.profile.Memories = 40
	app.Advance(time.Second)

	// The pole is the first tile, under the cursor: attack buys it.
	app.KeyCodeDown("KeyJ")
	app.Advance(2 * frame)
	app.KeyCodeUp("KeyJ")
	app.Advance(2 * frame)
	if cost := a.content.Unlock("pole").Cost; !slices.Contains(a.profile.Unlocked, "pole") || a.profile.Memories != 40-cost {
		t.Fatalf("attack on the pole left %v and %d memories, want it bought for %d", a.profile.Unlocked, a.profile.Memories, cost)
	}

	// A first tap shows a tile, a second acts on it.
	weapon := unlockIndex(t, a, "start_weapon")
	tap(app, a, tileCenter(a, weapon))
	if a.camp.cursor != weapon || slices.Contains(a.profile.Unlocked, "start_weapon") {
		t.Fatalf("one tap on the weapon start left the cursor on %d and %v", a.camp.cursor, a.profile.Unlocked)
	}
	tap(app, a, tileCenter(a, weapon))
	tap(app, a, tileCenter(a, weapon))
	if a.profile.Memories != 40-a.content.Unlock("pole").Cost-a.content.Unlock("start_weapon").Cost || a.profile.Weapon != "pole" || !slices.Contains(a.profile.Start, "start_weapon") {
		t.Fatalf("buying and picking the weapon start left %+v, want it picked with the pole", a.profile)
	}
	tap(app, a, tileCenter(a, weapon))
	if slices.Contains(a.profile.Start, "start_weapon") {
		t.Fatalf("a tap past the last weapon kept the weapon start picked: %+v", a.profile)
	}
	tap(app, a, tileCenter(a, weapon))

	tap(app, a, tileCenter(a, len(a.content.Unlocks)))
	if a.camp != nil || a.run.Weapon().ID != "pole" {
		t.Fatalf("setting out left the camp %v with the run holding %s, want the pole", a.camp, a.run.Weapon().ID)
	}
	stored := storageOf(app)
	_, b := startGame(t, nsgotest.Storage(stored))
	if b.profile.Memories != a.profile.Memories || b.profile.Weapon != "pole" {
		t.Fatalf("the profile read back is %+v", b.profile)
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

// TestScreenshotsOfTheCamp draws the camp screen partway through unlocking, on a phone's and a desktop's shape, for a look at its layout.
func TestScreenshotsOfTheCamp(t *testing.T) {
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{content: c, profile: sim.Profile{
		Memories: 9, Runs: 3, Unlocked: []string{"pole", "sand_relics", "cross_relics", "start_weapon"},
		Milestones: []string{"coast", "salt_flats", "canyon_city", content.AfterClear}, Start: []string{"start_weapon"}, Weapon: "pole",
		Echo: 3, Tier: 2,
	}}
	a.camp = &camp{brought: 7, granted: []*content.Unlock{c.Unlock("cross_relics")}, cursor: 4, age: 100}
	a.profile.Unlocked, a.profile.Milestones = a.profile.Unlocked[:2], a.profile.Milestones[:2]
	viewport, _ := Project.Viewport()
	for _, size := range []struct {
		name string
		w, h core.Points
	}{{"phone", 844, 390}, {"desktop", 1280, 720}} {
		app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
			return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, s core.Size) {
				viewport.Draw(d, s, func(d *core.Drawing, virtual core.Size) {
					k := uiScale(viewport.Layout(s).ScaleX)
					drawRun(d, run, virtual, neutral, nil, nil)
					d.Scale(k, k)
					drawCamp(d, a, core.Size{Width: virtual.Width / core.Points(k), Height: virtual.Height / core.Points(k)})
				})
			}}
		}, nsgotest.Size(size.w, size.h))
		app.Screenshot("camp/" + size.name)
	}
}
