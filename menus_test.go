package main

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/game/pkg/l10n"
	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/data"
	"github.com/oneo-me/game-test-02/sim"
)

// tapItem taps the item of the open screen whose label is label, failing when it shows none.
func tapItem(t *testing.T, app *nsgotest.App, a *app, label string) {
	t.Helper()
	p := a.top().page(a)
	for i, r := range a.menuLayout(p, a.ui) {
		if p.items[i].label == label {
			tap(app, a, core.Point{X: core.Points(r.x + r.w/2), Y: core.Points(r.y + rowH/2)})
			return
		}
	}
	t.Fatalf("%T shows no %q", a.top(), label)
}

func TestEachPauseBindingPausesTheRunAndPressingAgainResumes(t *testing.T) {
	for name, dev := range map[string]device{
		"escape": key("escape"),
		"P":      code("KeyP"),
		"start":  button(gamepad.ButtonStart),
		"touch":  touchButton(ActionPause),
	} {
		t.Run(name, func(t *testing.T) {
			app, a := startGame(t)
			dev.hold(app, a)
			app.Advance(2 * frame)
			dev.release(app, a)
			app.Advance(2 * frame)
			if _, ok := a.top().(*pauseScreen); !ok {
				t.Fatalf("pressing %s opened %T, want the pause screen", name, a.top())
			}
			steps := a.run.Steps()
			app.KeyDown("right")
			app.Advance(20 * frame)
			app.KeyUp("right")
			if a.run.Steps() != steps {
				t.Fatalf("the paused run stepped from %d to %d", steps, a.run.Steps())
			}
			if len(a.touch.Controls()) != 0 {
				t.Fatalf("the touch controls stay up over the pause screen: %v", a.touch.Controls())
			}
			if name == "touch" {
				tapItem(t, app, a, "继续")
			} else {
				dev.hold(app, a)
				app.Advance(2 * frame)
				dev.release(app, a)
			}
			app.Advance(2 * frame)
			if a.top() != nil || a.run.Steps() == steps {
				t.Fatalf("resuming left %T open and the run at step %d", a.top(), a.run.Steps())
			}
			if len(a.touch.Controls()) != len(baseTouch.Controls) {
				t.Fatalf("after resuming the touch controls are %v", a.touch.Controls())
			}
		})
	}
}

func TestLeavingTheForegroundPausesTheRun(t *testing.T) {
	app, a := startGame(t)
	app.SetEnvironment(core.Environment{Locale: "zh-Hans-CN", Lifecycle: core.LifecycleBackground})
	app.Advance(2 * frame)
	if _, ok := a.top().(*pauseScreen); !ok {
		t.Fatalf("going to the background opened %T, want the pause screen", a.top())
	}
	app.SetEnvironment(core.Environment{Locale: "zh-Hans-CN", Lifecycle: core.LifecycleActive})
	app.Advance(2 * frame)
	if _, ok := a.top().(*pauseScreen); !ok {
		t.Fatalf("coming back closed the pause screen for %T, want the run held until the player resumes", a.top())
	}
}

func TestGivingUpFromThePauseScreenShowsTheResultsThenTheCamp(t *testing.T) {
	app, a := startGame(t)
	a.pause()
	tapItem(t, app, a, "放弃这一局")
	if _, ok := a.top().(*confirmScreen); !ok {
		t.Fatalf("giving up opened %T, want it confirmed first", a.top())
	}
	// The controller backs out of the confirmation, and the keyboard confirms the second time.
	app.ConnectGamepad(1, "Test Controller")
	app.SetGamepadButton(1, gamepad.ButtonEast, 1)
	app.Advance(2 * frame)
	app.SetGamepadButton(1, gamepad.ButtonEast, 0)
	app.Advance(2 * frame)
	if _, ok := a.top().(*pauseScreen); !ok {
		t.Fatalf("backing out of the confirmation left %T open, want the pause screen", a.top())
	}
	tapItem(t, app, a, "放弃这一局")
	app.KeyDown("right")
	app.Advance(2 * frame)
	app.KeyUp("right")
	press(app, "KeyJ", 2*frame)
	res, ok := a.top().(*resultsScreen)
	if !ok || res.outcome != outcomeGaveUp || a.profile.Runs != 1 {
		t.Fatalf("confirming opened %T with the profile at %d runs, want the results of the run given up", a.top(), a.profile.Runs)
	}
	text := strings.Join(menuText(a), "|")
	for _, want := range []string{"放弃了这一局", "风沙海岸", "用时", "带回"} {
		if !strings.Contains(text, want) {
			t.Errorf("the results show %q, want %q in it", text, want)
		}
	}
	press(app, "KeyJ", time.Second)
	if a.top() != nil || a.camp == nil {
		t.Fatalf("after the results %T is open with the camp %v, want the camp", a.top(), a.camp)
	}
	// Pause in the camp goes back to the title.
	app.KeyDown("escape")
	app.Advance(2 * frame)
	app.KeyUp("escape")
	if _, ok := a.top().(*titleScreen); !ok || a.camp != nil {
		t.Fatalf("pause in the camp opened %T with the camp %v, want the title", a.top(), a.camp)
	}
}

func TestADeathShowsWhatEndedTheRun(t *testing.T) {
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	a := &app{content: c}
	setLanguage(langZh)
	res := &resultsScreen{run: run, outcome: outcomeDied, memories: 3, granted: []*content.Unlock{c.Unlock("merge_relics")}}
	p := res.page(a)
	if got := killerName(c, "sand_flea/leap"); got != "沙蚤" {
		t.Fatalf("the killer sand_flea/leap is named %q", got)
	}
	text := strings.Join(p.lines, "|")
	for _, want := range []string{"带回 3 点回忆", "解锁了 合并遗物", "第 1/"} {
		if !strings.Contains(text, want) {
			t.Errorf("the results show %q, want %q in it", text, want)
		}
	}
}

func TestBackToTheTitleOffersTheRunFromItsRoom(t *testing.T) {
	app, a := startGame(t)
	play(app, a, keyboard{app}, 30*time.Second)
	a.pause()
	app.Advance(2 * frame)
	tapItem(t, app, a, "回到标题")
	if _, ok := a.top().(*titleScreen); !ok || a.saved == nil || a.saved.Location().Room != 1 {
		t.Fatalf("back to the title opened %T offering %v, want the title continuing room 1", a.top(), a.saved)
	}
	tapItem(t, app, a, "继续")
	if a.top() != nil || a.run.Location().Room != 1 {
		t.Fatalf("continuing left %T open in room %d", a.top(), a.run.Location().Room)
	}
}

// menuText returns the text the open screen draws.
func menuText(a *app) []string {
	d := &core.Drawing{}
	a.drawMenu(d, a.top(), a.ui)
	return drawnText(d)
}

func TestTheSettingsSwitchTheLanguageAndKeepIt(t *testing.T) {
	app, a := launch(t)
	tapItem(t, app, a, "设置")
	s, ok := a.top().(*settingsScreen)
	if !ok {
		t.Fatalf("the title's settings opened %T", a.top())
	}
	// The cursor starts on the first tab; down reaches the language, and right steps it from following the device to Chinese, then English.
	app.KeyDown("down")
	app.Advance(2 * frame)
	app.KeyUp("down")
	for range 2 {
		app.KeyDown("right")
		app.Advance(2 * frame)
		app.KeyUp("right")
		app.Advance(2 * frame)
	}
	if a.settings.Language != langEn || lang != langEn || !slices.Contains(menuText(a), "Settings") {
		t.Fatalf("stepping the language twice left it %q showing %q", a.settings.Language, menuText(a))
	}
	// The display tab sets the quality, which the art follows.
	tapItem(t, app, a, "Display")
	if s.tab != 1 {
		t.Fatalf("tapping the display tab shows tab %d", s.tab)
	}
	tapItem(t, app, a, "Quality")
	if a.settings.Quality != qualityLow || !a.low {
		t.Fatalf("tapping the quality set it to %q with the low tiers %v", a.settings.Quality, a.low)
	}
	_, b := launch(t, nsgotest.Storage(storageOf(app)))
	if b.settings.Language != langEn || b.settings.Quality != qualityLow || lang != langEn {
		t.Fatalf("the settings read back are %+v", b.settings)
	}
	setLanguage(langZh)
}

func TestScreenShakeFollowsTheSetting(t *testing.T) {
	a := &app{settings: defaultSettings()}
	a.shakeAge = shakeLength
	a.shakeScreen(shakeHurt)
	if x, y := a.shakeOffset(); x == 0 && y == 0 {
		a.shakeAge++
		if x, y := a.shakeOffset(); x == 0 && y == 0 {
			t.Fatal("a hit taken does not shake the screen")
		}
	}
	a.settings.Shake = 0
	a.shakeAge = shakeLength
	a.shakeScreen(shakeHurt)
	for range shakeLength {
		if x, y := a.shakeOffset(); x != 0 || y != 0 {
			t.Fatalf("with shake off the screen moves by %v,%v", x, y)
		}
		a.shakeAge++
	}
}

func TestTheTouchEditorMovesAndSizesControlsAndKeepsThem(t *testing.T) {
	app, a := startGame(t)
	a.pause()
	a.openScreen(&settingsScreen{tab: 2})
	tapItem(t, app, a, "调整触屏按键")
	ed, ok := a.top().(*touchEditor)
	if !ok {
		t.Fatalf("the touch settings opened %T", a.top())
	}
	jump := slices.IndexFunc(baseTouch.Controls, func(c input.TouchControlSpec) bool { return c.ID == sim.ActionJump })
	before := a.editedFrames()[jump]
	center := core.Point{X: before.Origin.X + before.Size.Width/2, Y: before.Origin.Y + before.Size.Height/2}
	app.PressAt("game-canvas", center)
	app.Advance(2 * frame)
	if ed.sel != jump {
		t.Fatalf("tapping the jump button selected control %d", ed.sel)
	}
	app.DragAt("game-view", center, core.Point{X: -20, Y: -10}, core.Point{X: -60, Y: -30})
	app.Advance(2 * frame)
	moved := a.editedFrames()[jump]
	if moved.Origin.X > before.Origin.X-40 || moved.Origin.Y > before.Origin.Y-15 {
		t.Fatalf("dragging the jump button 60 left and 30 up moved it from %+v to %+v", before.Origin, moved.Origin)
	}
	// The size row grows it from the keyboard.
	ed.cursor = 1
	app.KeyDown("right")
	app.Advance(2 * frame)
	app.KeyUp("right")
	app.Advance(2 * frame)
	grown := a.editedFrames()[jump]
	if grown.Size.Width <= moved.Size.Width {
		t.Fatalf("stepping the size right left the jump button %v wide, was %v", grown.Size.Width, moved.Size.Width)
	}
	tapItem(t, app, a, "完成")
	tapItem(t, app, a, "返回")
	a.resume()
	app.Advance(2 * frame)
	if f := frameOf(a, sim.ActionJump); f != grown {
		t.Fatalf("back in the run the jump button stands at %+v, want the edited %+v", f, grown)
	}
	_, b := startGame(t, nsgotest.Storage(storageOf(app)))
	if f := frameOf(b, sim.ActionJump); f != grown {
		t.Fatalf("launched again the jump button stands at %+v, want the edited %+v", f, grown)
	}
}

// frameOf returns where the touch control id stands.
func frameOf(a *app, id string) core.Bounds {
	for _, c := range a.touch.Controls() {
		if c.ID == id {
			return c.Frame
		}
	}
	return core.Bounds{}
}

func TestTheEditorPlacesControlsWhereTheTouchControlsDo(t *testing.T) {
	for _, s := range []settings{
		{},
		{Mirrored: true},
		{Touch: map[string]touchEdit{"jump": {X: 300, Y: -40, Scale: 1.5}, "move": {X: -30, Scale: 0.6}, "pause": {X: 400, Y: 50, Scale: 1.2}}},
		{Mirrored: true, Touch: map[string]touchEdit{"attack": {X: 100, Y: 100, Scale: 1.3}, "pause": {X: -100}}},
	} {
		l := editedLayout(baseTouch, s)
		tc, err := input.NewTouchControls(nil, l)
		if err != nil {
			t.Fatal(err)
		}
		for _, size := range []core.Size{{Width: 844, Height: 390}, {Width: 1280, Height: 720}, {Width: 667, Height: 375}} {
			safe := core.Edges{Left: 44, Right: 44, Bottom: 21}
			tc.Resize(size, safe)
			got := placeTouch(l, size, safe)
			for i, c := range tc.Controls() {
				if got[i] != c.Frame {
					t.Errorf("with %+v on %v the editor puts %s at %+v, the controls at %+v", s, size, c.ID, got[i], c.Frame)
				}
				if c.Frame.Origin.X < 0 || c.Frame.Origin.Y < 0 || c.Frame.Origin.X+c.Frame.Size.Width > size.Width || c.Frame.Origin.Y+c.Frame.Size.Height > size.Height {
					t.Errorf("with %+v on %v %s stands off the screen at %+v", s, size, c.ID, c.Frame)
				}
			}
		}
	}
}

// phoneUI is the interface of the smallest landscape phone the game supports, 667 by 375 points.
func phoneUI(t *testing.T) (core.Size, float32) {
	viewport, _ := Project.Viewport()
	l := viewport.Layout(core.Size{Width: 667, Height: 375})
	k := uiScale(l.ScaleX)
	return core.Size{Width: l.VirtualSize.Width / core.Points(k), Height: l.VirtualSize.Height / core.Points(k)}, k * l.ScaleX
}

func TestEveryScreenFitsAPhoneWithTargetsLargeEnough(t *testing.T) {
	setLanguage(langZh)
	defer setLanguage(langZh)
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	ui, pt := phoneUI(t)
	for _, l := range []string{langZh, langEn} {
		setLanguage(l)
		a := &app{content: c, run: run, saved: run, settings: defaultSettings(), saves: save.NewFileStore(t.TempDir())}
		screens := map[string]menuScreen{
			"title": &titleScreen{}, "pause": &pauseScreen{}, "confirm": &confirmScreen{title: "?", line: "?", yes: "?", act: func() {}},
			"results": &resultsScreen{run: run, granted: []*content.Unlock{c.Unlock("cross_relics"), c.Unlock("merge_relics")}},
			"general": &settingsScreen{tab: 0}, "display": &settingsScreen{tab: 1}, "controls": &settingsScreen{tab: 2}, "editor": &touchEditor{},
		}
		for name, s := range screens {
			p := s.page(a)
			col, _, _ := a.menuColumn(p, ui)
			top := a.menuTop(p, ui)
			if bottom := top + a.menuHeight(p, col.w); bottom > float32(ui.Height) {
				t.Errorf("%s: the %s screen runs to %v of a phone's %v", l, name, bottom, ui.Height)
			}
			for i, r := range a.menuLayout(p, ui) {
				if r.x < 0 || r.x+r.w > float32(ui.Width) || r.y+r.h > float32(ui.Height) {
					t.Errorf("%s: %s's %q stands off a phone at %+v", l, name, p.items[i].label, r)
				}
				if r.h*pt < input.MinTouchTarget || r.w*pt < input.MinTouchTarget {
					t.Errorf("%s: %s's %q is %vx%v points on a phone, smaller than a finger", l, name, p.items[i].label, r.w*pt, r.h*pt)
				}
				d := &core.Drawing{}
				if w := d.MeasureText(p.items[i].label, titleFont); p.items[i].value == "" && w > r.w-24 {
					t.Errorf("%s: %s's %q is %v wide in a box %v wide", l, name, p.items[i].label, w, r.w)
				}
			}
		}
		tiles, depart, echo, codex, info := campLayout(len(c.Unlocks), ui, true)
		for _, r := range append(tiles, depart, echo, codex, info) {
			if r.x < 0 || r.x+r.w > float32(ui.Width) || r.y+r.h > float32(ui.Height)-40 {
				t.Errorf("%s: the camp puts a box off a phone at %+v", l, r)
			}
		}
		for _, r := range append(tiles, depart, echo, codex) {
			if r.h*pt < input.MinTouchTarget {
				t.Errorf("%s: a camp tile is %v points tall on a phone", l, r.h*pt)
			}
		}
	}
}

func TestTheStringTablesTranslateEveryTextIntoBothLanguages(t *testing.T) {
	c := content.Default()
	for _, text := range contentTexts(c) {
		if !catalog.Has(langEn, text) {
			t.Errorf("data/l10n/content.en.yaml has no English for %q", text)
		}
	}
	placeholders := regexp.MustCompile(`\{[a-z]+\}`)
	zh, en := uiTable(t, "ui.zh-Hans.yaml"), uiTable(t, "ui.en.yaml")
	for k, v := range zh.Strings {
		e, ok := en.Strings[k]
		if !ok {
			t.Errorf("ui.en.yaml has no %s", k)
			continue
		}
		a, b := placeholders.FindAllString(v, -1), placeholders.FindAllString(e, -1)
		slices.Sort(a)
		slices.Sort(b)
		if !slices.Equal(a, b) {
			t.Errorf("%s fills %v in Chinese and %v in English", k, a, b)
		}
	}
	for k := range en.Strings {
		if _, ok := zh.Strings[k]; !ok {
			t.Errorf("ui.zh-Hans.yaml has no %s", k)
		}
	}
	setLanguage(langEn)
	defer setLanguage(langZh)
	for i := range c.Relics {
		r := &c.Relics[i]
		if got := describe(r); got == r.Describe() || strings.Contains(got, "{") {
			t.Errorf("relic %s reads %q in English", r.ID, got)
		}
	}
}

// uiTable parses one of the interface's string tables.
func uiTable(t *testing.T, name string) *l10n.StringTable {
	t.Helper()
	raw, err := fs.ReadFile(data.FS, l10nDir+"/"+name)
	if err != nil {
		t.Fatal(err)
	}
	table, err := l10n.ParseYAML(raw)
	if err != nil {
		t.Fatal(err)
	}
	return table
}

// TestScreenshotsOfTheScreens draws every screen on a phone's and a desktop's shape, the phone with its touch controls and the simpler detail, the desktop with the finer, for a look at their layout: go tool nsgo test -target macos -run ScreenshotsOfTheScreens.
func TestScreenshotsOfTheScreens(t *testing.T) {
	defer setLanguage(langZh)
	c := content.Default()
	run, err := sim.Start(c, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		run.Step(sim.Input{MoveX: 1, Attack: i%10 == 0})
	}
	viewport, _ := Project.Viewport()
	for _, size := range []struct {
		name   string
		w, h   core.Points
		detail string
	}{{"phone", 844, 390, detailSimple}, {"desktop", 1280, 720, detailFull}} {
		for _, shot := range []struct {
			name  string
			lang  string
			open  []menuScreen
			camp  bool
			touch bool
		}{
			{name: "title", open: []menuScreen{&titleScreen{}}},
			{name: "title-en", lang: langEn, open: []menuScreen{&titleScreen{}}},
			{name: "settings-general", open: []menuScreen{&titleScreen{}, &settingsScreen{}}},
			{name: "settings-display", open: []menuScreen{&titleScreen{}, &settingsScreen{tab: 1}}},
			{name: "settings-controls", open: []menuScreen{&pauseScreen{}, &settingsScreen{tab: 2, menuState: menuState{cursor: 3}}}},
			{name: "settings-en", lang: langEn, open: []menuScreen{&pauseScreen{}, &settingsScreen{tab: 2}}},
			{name: "touch-editor", open: []menuScreen{&pauseScreen{}, &settingsScreen{tab: 2}, &touchEditor{sel: 2}}, touch: true},
			{name: "hud", touch: true},
			{name: "pause", open: []menuScreen{&pauseScreen{}}},
			{name: "pause-en", lang: langEn, open: []menuScreen{&pauseScreen{}}},
			{name: "confirm", open: []menuScreen{&pauseScreen{}, &confirmScreen{title: "放弃这一局？", line: "这一局到此结束，带回已经得到的回忆", yes: "放弃这一局", act: func() {}}}},
			{name: "results", open: []menuScreen{&resultsScreen{run: run, outcome: outcomeDied, memories: 4, granted: []*content.Unlock{c.Unlock("merge_relics")}}}},
			{name: "camp", camp: true, touch: true},
			{name: "codex", open: []menuScreen{newCodex()}},
			{name: "codex-bosses-en", lang: langEn, open: []menuScreen{&codexScreen{tab: codexBossMoves, menuState: menuState{cursor: codexFirst + 3}}}},
			{name: "codex-relics", open: []menuScreen{&codexScreen{tab: codexRelics, sheet: 1, menuState: menuState{cursor: codexFirst + 1}}}},
		} {
			l := shot.lang
			if l == "" {
				l = langZh
			}
			setLanguage(l)
			a := &app{content: c, run: run, saved: run, settings: settings{Shake: 1, Detail: size.detail, Language: l}, saves: save.NewFileStore(t.TempDir()), viewport: viewport, palettes: newPalettes(c)}
			a.profile = sim.Profile{Memories: 9, Runs: 3, Unlocked: []string{"pole", "sand_relics"}, Milestones: []string{"coast"}, Codex: sim.Codex{
				Enemies:   []string{"sand_flea", "scavenger_bird", "rust_crab_guard"},
				BossMoves: []string{"tide_bell/strike", "tide_bell/echo", "tide_bell/peal"},
				Relics:    []string{c.Relics[12].ID, c.Relics[13].ID, c.Relics[15].ID},
			}}
			a.stack = shot.open
			if shot.camp {
				a.camp = &camp{brought: 7, cursor: 4, age: 100}
			}
			var tc *input.TouchControls
			if shot.touch && size.name == "phone" && len(shot.open) == 0 {
				l := editedLayout(baseTouch, a.settings)
				if shot.camp {
					l.Controls = slices.DeleteFunc(l.Controls, func(c input.TouchControlSpec) bool { return c.Action != ActionPause })
				}
				tc, err = input.NewTouchControls(nil, l)
				if err != nil {
					t.Fatal(err)
				}
				tc.SetVisible(true)
			}
			view := core.Size{Width: size.w, Height: size.h}
			a.viewSize = view
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				return core.Canvas{Style: fill(), Draw: func(d *core.Drawing, s core.Size) {
					a.viewSize = s
					a.uiK = uiScale(viewport.Layout(s).ScaleX)
					viewport.Draw(d, s, func(d *core.Drawing, virtual core.Size) {
						a.virtual = virtual
						a.ui = core.Size{Width: virtual.Width / core.Points(a.uiK), Height: virtual.Height / core.Points(a.uiK)}
						a.draw(d, virtual)
					})
					if tc != nil {
						tc.Resize(s, core.Edges{})
						tc.Draw(d)
					}
					if ed, ok := a.top().(*touchEditor); ok {
						drawTouchEditor(d, a, ed)
					}
				}}
			}, nsgotest.Size(size.w, size.h))
			app.Screenshot("screens/" + size.name + "-" + shot.name)
		}
	}
}
