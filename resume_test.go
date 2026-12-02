package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/sim"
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
	if a.prompt != nil {
		t.Fatal("a first launch offers to continue a run")
	}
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

// pick waits out the prompt's delay, then pushes right steps times and presses attack.
func pick(app *nsgotest.App, steps int) {
	app.Advance(time.Second)
	for range steps {
		app.KeyDown("right")
		app.Advance(2 * frame)
		app.KeyUp("right")
		app.Advance(2 * frame)
	}
	app.KeyCodeDown("KeyJ")
	app.Advance(2 * frame)
	app.KeyCodeUp("KeyJ")
	app.Advance(2 * frame)
}

func TestLaunchingWithASavedRunContinuesItFromTheStartOfItsRoom(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := startGame(t, nsgotest.Storage(saved))
	if a.prompt == nil || a.prompt.run == nil {
		t.Fatal("launching with a saved run does not offer to continue it")
	}
	d := &core.Drawing{}
	drawPrompt(d, a, core.Size{Width: 1920, Height: 1080})
	text := strings.Join(drawnText(d), "|")
	for _, want := range []string{"上一局还没打完", "继续", "第 1 个房间", fmt.Sprintf("生命 %d/100", a.prompt.run.Hero().Health), "新的一局"} {
		if !strings.Contains(text, want) {
			t.Errorf("the prompt shows %q, want %q in it", text, want)
		}
	}
	pick(app, 0)
	if a.prompt != nil || a.run.Location().Room != 1 {
		t.Fatalf("after continuing, the prompt is %v and the run is in room %d, want room 1", a.prompt, a.run.Location().Room)
	}
	sx, _, _ := a.run.Room().Find('P')
	if start := float32((sx + 2) * a.run.Room().TileSize); a.run.Hero().Box.X > start {
		t.Fatalf("the continued run has the hero at %+v, want the start of the room", a.run.Hero().Box)
	}
}

func TestStartingANewRunInsteadDeletesTheSaveAndKeepsWhatItBroughtBack(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := startGame(t, nsgotest.Storage(saved))
	pick(app, 1)
	if a.prompt != nil || a.camp == nil || a.saves.Exists(runSlot) {
		t.Fatalf("after a new run, the prompt is %v, the camp %v and the save kept: %v; want the camp and no save", a.prompt, a.camp, a.saves.Exists(runSlot))
	}
	if a.profile.Runs != 1 || !slices.Contains(a.profile.Milestones, "coast") {
		t.Fatalf("the run given up left the profile at %+v, want it counted", a.profile)
	}
}

func TestASaveOfANewerVersionIsRefusedForANewRun(t *testing.T) {
	saved := quitInRoomOne(t)
	head := fmt.Sprintf(`{"version":%d,`, sim.SaveVersion)
	for k, v := range saved {
		if !strings.HasPrefix(v, head) {
			t.Fatalf("%s holds %.40s, want a save of version %d", k, v, sim.SaveVersion)
		}
		saved[k] = `{"version":999,` + v[len(head):]
	}
	app, a := startGame(t, nsgotest.Storage(saved))
	if a.prompt == nil || a.prompt.run != nil || !strings.Contains(a.prompt.reason, "更新版本") {
		t.Fatalf("a save of a newer version prompts %+v, want only a new run with the reason", a.prompt)
	}
	pick(app, 0)
	if a.prompt != nil || a.run.Location().Room != 0 {
		t.Fatalf("after refusing the save, the prompt is %v and the run in room %d, want a new run", a.prompt, a.run.Location().Room)
	}
}

func TestARunThatEndsDeletesItsSave(t *testing.T) {
	saved := quitInRoomOne(t)
	app, a := startGame(t, nsgotest.Storage(saved))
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
	_, a := startGame(t, nsgotest.Storage(saved))
	if a.prompt == nil || a.prompt.run == nil || !a.prompt.run.Unlocks().Holds("pole") {
		t.Fatalf("a version 1 save prompts %+v, want it migrated holding the weapons version 1 offered", a.prompt)
	}
}
