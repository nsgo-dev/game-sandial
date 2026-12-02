package main

import (
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gamepad"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// step presses and releases the key at code once, as a tap of the stick.
func step(app interface {
	KeyCodeDown(string)
	KeyCodeUp(string)
	Advance(time.Duration)
}, code string) {
	app.KeyCodeDown(code)
	app.Advance(2 * frame)
	app.KeyCodeUp(code)
	app.Advance(2 * frame)
}

func TestADeathReviewNamesTheMoveAndHowToAvoidIt(t *testing.T) {
	defer setLanguage(langZh)
	c := content.Default()
	setLanguage(langZh)
	got := strings.Join(deathReview(c, "sand_flea_enhanced/leap"), "|")
	if !strings.Contains(got, "沙蚤·强化") || !strings.Contains(got, "扑跳") || !strings.Contains(got, "躲法：") {
		t.Fatalf("the review of an enhanced flea's leap reads %q", got)
	}
	if got := strings.Join(deathReview(c, "giant_sundial/contact"), "|"); !strings.Contains(got, "巨型日晷") || !strings.Contains(got, "碰撞") {
		t.Fatalf("the review of the sundial's contact reads %q", got)
	}
	if got := strings.Join(deathReview(c, sim.SourceCrust), "|"); !strings.Contains(got, "盐壳塌陷") || !strings.Contains(got, "躲法") {
		t.Fatalf("the review of the crust reads %q", got)
	}
	setLanguage(langEn)
	lines := deathReview(c, "tide_bell/peal")
	if got := strings.Join(lines, " "); !strings.Contains(got, "Peal") || !strings.Contains(got, "To avoid it:") {
		t.Fatalf("the English review of the peal reads %q", got)
	}
	d := &core.Drawing{}
	for _, l := range lines {
		if w := d.MeasureText(l, smallFont); w > menuWidth {
			t.Errorf("the review line %q is %v wide, wider than the menu's %v", l, w, menuWidth)
		}
	}
}

func TestEveryMoveTipFitsTheResultsInFewLines(t *testing.T) {
	defer setLanguage(langZh)
	c := content.Default()
	d := &core.Drawing{}
	for _, l := range []string{langZh, langEn} {
		setLanguage(l)
		for _, m := range c.Moves {
			lines := deathReview(c, m.Source())
			if len(lines) > 4 {
				t.Errorf("%s: the review of %s takes %d lines", l, m.Source(), len(lines))
			}
			for _, line := range lines {
				if w := d.MeasureText(line, smallFont); w > menuWidth {
					t.Errorf("%s: %q is %v wide", l, line, w)
				}
			}
		}
	}
}

func TestTheCodexShowsWhatIsNotSeenYetAsUnknown(t *testing.T) {
	setLanguage(langZh)
	c := content.Default()
	a := &app{content: c}
	a.profile.Codex.Add(sim.CodexEnemy, "scavenger_bird")
	s := newCodex()
	p := s.page(a)
	if got := p.items[codexFirst].label; got != "沙蚤" {
		t.Fatalf("the codex opens on %q, want the sand flea", got)
	}
	entries := codexEntries(c, &a.profile.Codex, codexEnemies)
	if entries[0].known || !entries[2].known {
		t.Fatalf("the flea is known %v and the bird %v, want only the bird seen", entries[0].known, entries[2].known)
	}
	text := strings.Join(drawnPage(a, p), "|")
	if !strings.Contains(text, "还没遇到过") || !strings.Contains(text, "已记录 1/") || strings.Contains(text, "扑跳") {
		t.Fatalf("the codex on an unseen flea shows %q", text)
	}
	s.cursor = codexFirst + 2
	text = strings.Join(drawnPage(a, s.page(a)), "|")
	if !strings.Contains(text, "俯冲：") || !strings.Contains(text, "拾荒鸟") {
		t.Fatalf("the codex on a bird met shows %q", text)
	}
	for tab, n := range map[int]int{codexBossMoves: 0, codexRelics: len(c.Relics)} {
		es := codexEntries(c, &a.profile.Codex, tab)
		if tab == codexBossMoves {
			for i := range c.Bosses {
				n += len(c.Bosses[i].Moves())
			}
		}
		if len(es) != n {
			t.Errorf("tab %d holds %d entries, want %d", tab, len(es), n)
		}
	}
	if got := echoMoveTier(c, c.Boss("tide_bell"), content.MovePeal); got != 6 {
		t.Errorf("the peal comes at echo %d, want 6", got)
	}
}

// drawnPage returns the text a codex page draws.
func drawnPage(a *app, p page) []string {
	d := &core.Drawing{}
	ui := core.Size{Width: 1920, Height: 1080}
	p.draw(d, ui, p.layout(ui), -1)
	return drawnText(d)
}

func TestTheCodexOpensFromTheCampAndResultsByKeysControllerAndTaps(t *testing.T) {
	app, a := startGame(t)
	endOneRoomRun(t, app, a)
	app.Advance(time.Second)
	if a.echoTile() < 0 {
		t.Fatal("the clear unlocked no echo tier")
	}
	// Up from the first tile reaches setting out, and left the echo tier, then the codex.
	step(app, "KeyW")
	step(app, "KeyA")
	step(app, "KeyA")
	if a.camp.cursor != a.codexTile() {
		t.Fatalf("up and left twice moved the camp's cursor to %d, want the codex at %d", a.camp.cursor, a.codexTile())
	}
	step(app, "KeyJ")
	s, ok := a.top().(*codexScreen)
	if !ok {
		t.Fatalf("attack on the codex tile opened %T", a.top())
	}
	step(app, "KeyD")
	if s.sel != 1 {
		t.Fatalf("right in the codex picked entry %d, want 1", s.sel)
	}
	// The controller's dodge backs out to the camp, and down from the codex tile reaches the unlocks.
	app.ConnectGamepad(1, "Test Controller")
	app.SetGamepadButton(1, gamepad.ButtonEast, 1)
	app.Advance(2 * frame)
	app.SetGamepadButton(1, gamepad.ButtonEast, 0)
	app.Advance(2 * frame)
	if a.top() != nil || a.camp == nil {
		t.Fatalf("backing out of the codex left %T open", a.top())
	}
	step(app, "KeyS")
	if a.camp.cursor < 0 || a.camp.cursor >= len(a.content.Unlocks) {
		t.Fatalf("down from the codex tile moved to %d, want an unlock", a.camp.cursor)
	}
	// A tap opens it, a tap on a tab shows it, and a tap on back closes it.
	tap(app, a, tileCenter(a, a.codexTile()))
	if s, ok = a.top().(*codexScreen); !ok {
		t.Fatalf("a tap on the codex tile opened %T", a.top())
	}
	tapItem(t, app, a, "遗物")
	if s.tab != codexRelics || !strings.Contains(strings.Join(menuText(a), "|"), a.content.Relics[0].Name) && a.profile.Codex.Has(sim.CodexRelic, a.content.Relics[0].ID) {
		t.Fatalf("a tap on the relics tab shows tab %d", s.tab)
	}
	tapItem(t, app, a, "›")
	if s.sheet != 1 {
		t.Fatalf("a tap on the next page shows page %d", s.sheet)
	}
	tapItem(t, app, a, "返回")
	if a.top() != nil || a.camp == nil {
		t.Fatalf("a tap on back left %T open", a.top())
	}
}

func TestTheResultsOpenTheCodex(t *testing.T) {
	app, a := startGame(t)
	a.giveUp()
	app.Advance(2 * frame)
	tapItem(t, app, a, "拾遗笔记")
	if _, ok := a.top().(*codexScreen); !ok {
		t.Fatalf("the results' codex opened %T", a.top())
	}
	step(app, "KeyL")
	if _, ok := a.top().(*resultsScreen); !ok {
		t.Fatalf("dodge in the codex went back to %T, want the results", a.top())
	}
}

func TestTheCodexFitsAPhoneWithTargetsLargeEnough(t *testing.T) {
	ui, pt := phoneUI(t)
	l := codexLayout(ui)
	boxes := append(append([]rect{l.prev, l.next, l.back}, l.tabs[:]...), l.cells[:]...)
	for _, r := range append(boxes, l.book, l.detail, l.icon) {
		if r.x < 0 || r.y < 0 || r.x+r.w > float32(ui.Width) || r.y+r.h > float32(ui.Height) {
			t.Errorf("the codex puts a box off a phone at %+v", r)
		}
	}
	for _, r := range boxes {
		if r.h*pt < input.MinTouchTarget || r.w*pt < input.MinTouchTarget {
			t.Errorf("a codex target is %vx%v points on a phone, smaller than a finger", r.w*pt, r.h*pt)
		}
	}
	if l.detail.h < 200 {
		t.Errorf("the codex's right page leaves %v points for an entry", l.detail.h)
	}
}
