package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// storageOf returns what app keeps in its storage, to launch the game again with it.
func storageOf(app *nsgotest.App) map[string]string {
	st := app.Storage()
	out := map[string]string{}
	for _, k := range st.Keys() {
		out[k], _ = st.GetItem(k)
	}
	return out
}

// quitInRoomOne plays the first room, steps into the second and returns the storage the game leaves, as if quit there.
func quitInRoomOne(t *testing.T) map[string]string {
	t.Helper()
	app, a := startGame(t)
	play(app, a, keyboard{app}, 30*time.Second)
	if a.run.Location().Room != 1 || !a.saves.Exists(runSlot) {
		t.Fatalf("after the first room, the run is in room %d with a save: %v; want room 1, saved", a.run.Location().Room, a.saves.Exists(runSlot))
	}
	// Walk on a little, so continuing must go back to the start of the room.
	app.KeyDown("right")
	app.Advance(20 * frame)
	app.KeyUp("right")
	return storageOf(app)
}

// pick pushes down steps times on the screen open and presses attack.
func pick(app *nsgotest.App, steps int) {
	app.Advance(2 * frame)
	for range steps {
		app.KeyDown("down")
		app.Advance(2 * frame)
		app.KeyUp("down")
		app.Advance(2 * frame)
	}
	app.KeyCodeDown("KeyJ")
	app.Advance(2 * frame)
	app.KeyCodeUp("KeyJ")
	app.Advance(2 * frame)
}

func TestLaunchingWithASavedRunContinuesItFromTheStartOfItsRoom(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := launch(t, nsgotest.Storage(saved))
	begin(app)
	if _, ok := a.top().(*titleScreen); !ok || a.saved == nil {
		t.Fatal("launching with a saved run does not offer to continue it on the title")
	}
	d := &core.Drawing{}
	a.drawMenu(d, a.top(), core.Size{Width: 1920, Height: 1080})
	text := strings.Join(drawnText(d), "|")
	for _, want := range []string{"继续", "第 2 个房间", fmt.Sprintf("生命 %d/100", a.saved.Hero().Health), "新的一局", "设置"} {
		if !strings.Contains(text, want) {
			t.Errorf("the title shows %q, want %q in it", text, want)
		}
	}
	pick(app, 0)
	if a.top() != nil || a.run.Location().Room != 1 {
		t.Fatalf("after continuing, %T is open and the run is in room %d, want room 1", a.top(), a.run.Location().Room)
	}
	sx, _, _ := a.run.Room().Find('P')
	if start := float32((sx + 2) * a.run.Room().TileSize); a.run.Hero().Box.X > start {
		t.Fatalf("the continued run has the hero at %+v, want the start of the room", a.run.Hero().Box)
	}
}

func TestStartingANewRunInsteadDeletesTheSaveAndKeepsWhatItBroughtBack(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := launch(t, nsgotest.Storage(saved))
	begin(app)
	pick(app, 1)
	res, ok := a.top().(*resultsScreen)
	if !ok || res.outcome != outcomeGaveUp || a.saves.Exists(runSlot) {
		t.Fatalf("after a new run, %T is open and the save kept: %v; want the results of the run given up and no save", a.top(), a.saves.Exists(runSlot))
	}
	if a.profile.Runs != 1 || !slices.Contains(a.profile.Milestones, "coast") {
		t.Fatalf("the run given up left the profile at %+v, want it counted", a.profile)
	}
}

func TestASaveOfANewerVersionIsRefusedForANewRun(t *testing.T) {
	saved := quitInRoomOne(t)
	head := fmt.Sprintf(`{"version":%d,`, sim.SaveVersion)
	for k, v := range saved {
		if strings.HasSuffix(k, profileSlot) {
			// The profile keeps what the run saw for the codex.
			continue
		}
		if !strings.HasPrefix(v, head) {
			t.Fatalf("%s holds %.40s, want a save of version %d", k, v, sim.SaveVersion)
		}
		saved[k] = `{"version":999,` + v[len(head):]
	}
	app, a := launch(t, nsgotest.Storage(saved))
	begin(app)
	if a.saved != nil || !strings.Contains(a.savedNote, "更新版本") {
		t.Fatalf("a save of a newer version is offered as %v with the note %q, want only a new run with the reason", a.saved, a.savedNote)
	}
	pick(app, 0)
	if a.top() != nil || a.run.Location().Room != 0 {
		t.Fatalf("after refusing the save, %T is open and the run in room %d, want a new run", a.top(), a.run.Location().Room)
	}
}

func TestARunThatEndsDeletesItsSave(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := launch(t, nsgotest.Storage(saved))
	begin(app)
	pick(app, 0)
	one, err := sim.New(a.content)
	if err != nil {
		t.Fatal(err)
	}
	a.run, a.cleared = one, 0
	play(app, a, keyboard{app}, 30*time.Second)
	if a.saves.Exists(runSlot) {
		t.Fatal("the save outlived the run that ended")
	}
}

func TestASaveOfVersion1ResumesWithTheWeaponsItOffered(t *testing.T) {
	saved := quitInRoomOne(t)
	head := fmt.Sprintf(`{"version":%d,`, sim.SaveVersion)
	for k, v := range saved {
		saved[k] = `{"version":1,` + v[len(head):]
	}
	_, a := launch(t, nsgotest.Storage(saved))
	if a.saved == nil || !a.saved.Unlocks().Holds("pole") {
		t.Fatalf("a version 1 save offers %v, want it migrated holding the weapons version 1 offered", a.saved)
	}
}
