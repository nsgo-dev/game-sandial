package main

import (
	_ "embed"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game-sandial/bots"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

//go:embed playtest.yaml
var playtestYAML []byte

// ShowcaseEnv turns on TestScreenshotsOfABotPlaying, which plays in real time: go tool nsgo test -target macos -fps -env GAME_SHOWCASE=1 -run Showcase.
const ShowcaseEnv = "GAME_SHOWCASE"

// TestScreenshotsOfABotPlaying plays the skilled bot's run up to where the hero shows each of a few animations and saves the screen there, to review the art and, with -fps, the frame rate on a device.
func TestScreenshotsOfABotPlayingShowcase(t *testing.T) {
	if os.Getenv(ShowcaseEnv) == "" {
		t.Skipf("set %s to watch a bot play", ShowcaseEnv)
	}
	cfg, err := playtest.ParseConfig(playtestYAML)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Runs.Count, cfg.Runs.MaxDuration = 1, 3*time.Minute
	res, err := playtest.Run(cfg, bots.NewSim, playtest.RunOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rec := res.Recordings[0]
	art, err := loadIlo()
	if err != nil {
		t.Fatal(err)
	}
	// One app plays every shot, as a phone runs one app a test.
	var game *app
	var scope *core.Scope
	tapp := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		scope = cx
		return newRoot(cx, func(a *app) { game = a })
	}, nsgotest.Size(1280, 720))
	tapp.Advance(time.Second)
	for _, shot := range []string{"run", "jump-air", "knife-attack", "knife-up", "knife-down", "dash", "hurt", "knife-boomerang", "death"} {
		at := stepShowing(t, rec, art, shot)
		if at < 0 {
			t.Logf("the bot never shows %s", shot)
			continue
		}
		// The recording cut at the shot ends there, and the game, played to its end at once, holds the end on screen.
		cut := *rec
		cut.TotalSteps = at
		cut.Events = slices.DeleteFunc(slices.Clone(rec.Events), func(e replay.StepEvent) bool { return e.Step >= at })
		scope.Post(func() {
			// The game opens on the title, which would hide the run.
			game.stack = nil
			game.watch(&cut)
			for range at {
				game.replayStep()
			}
		})
		tapp.Advance(300 * time.Millisecond)
		tapp.Screenshot("showcase/" + shot)
	}
	// Then the run plays live for a while, counting the frames the loop draws.
	scope.Post(func() {
		game.stack = nil
		game.watch(rec)
	})
	tapp.Advance(2 * time.Second)
	for range 6 {
		from, start := game.frame.GetUntracked(), time.Now()
		tapp.Advance(5 * time.Second)
		fmt.Printf("showcase: %.1f frames a second\n", float64(game.frame.GetUntracked()-from)/time.Since(start).Seconds())
	}
	tapp.Screenshot("showcase/live")
}

// stepShowing returns the step of rec where the hero, played headless, is a few steps into an animation named starting with shot, or -1.
func stepShowing(t *testing.T, rec *replay.Recording, art *iloArt, shot string) int {
	t.Helper()
	run, err := sim.Start(content.Default(), rec.Seed)
	if err != nil {
		t.Fatal(err)
	}
	anim := newHeroAnim(art)
	p := replay.NewPlayer(rec)
	for step := 0; !p.Done(); step++ {
		if run.State() != sim.Playing {
			if shot == "death" && run.State() == sim.Dead {
				return step
			}
			return -1
		}
		p.Step()
		run.Step(sim.ReadInput(p))
		anim.step(run)
		if strings.HasPrefix(anim.clip.Name, shot) && anim.age == 4 {
			return step + 1
		}
	}
	return -1
}
