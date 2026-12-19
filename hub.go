package main

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
)

// profileSlot is the save slot of the progress kept across runs.
const profileSlot = "profile"

// profileSaves returns the store of the progress kept across runs, versioned apart from the run in progress.
func profileSaves(st core.Storage) *save.Store {
	return save.NewStorageStore(st, "profile", save.WithVersion(sim.ProfileVersion))
}

// loadProfile reads the progress kept across runs. A profile this version cannot read is left as it is on the device, and the game plays on without saving over it, saying why at the keeper.
func (a *app) loadProfile() {
	err := a.profiles.Load(profileSlot, &a.profile)
	switch {
	case err == nil || errors.Is(err, save.ErrNotFound):
		return
	case errors.Is(err, save.ErrFutureVersion):
		a.profileNote = tr("profile.future")
	default:
		a.profileNote = tr("profile.broken")
	}
	a.profile = sim.Profile{}
	a.profileLocked = true
}

// keepProfile writes the progress kept across runs, unless it could not be read at launch.
func (a *app) keepProfile() {
	if !a.profileLocked {
		_ = a.profiles.Save(profileSlot, a.profile)
	}
}

// bringBack adds what run brought back to the profile, which it ended or the player gave up, and returns the results that show before the starting place.
func (a *app) bringBack(run *sim.Run, outcome int) *resultsScreen {
	top := a.profile.TopEcho(a.content)
	granted := a.profile.Record(a.content, run)
	a.keepProfile()
	var echo int
	if a.profile.TopEcho(a.content) > top {
		echo = a.profile.TopEcho(a.content)
	}
	return &resultsScreen{run: run, outcome: outcome, granted: granted, echo: echo}
}

// goHome starts the next run where Ilo wakes: in the starting place, asleep against her pack, or on a profile's first run in the tutorial.
func (a *app) goHome() {
	a.newRun(a.profile.Unlocks(a.content))
	if a.zone != nil {
		a.zone.sleep = sleep{asleep: inHub(a.run)}
	}
}

// refreshHub starts the run in the starting place again where the hero stands when the stations have changed what it sets out with: the unlocks bought, the start options and the echo tier.
func (a *app) refreshHub() {
	u := a.profile.Unlocks(a.content)
	if !inHub(a.run) || reflect.DeepEqual(u, a.run.Unlocks()) {
		return
	}
	r, err := sim.StartWith(a.content, a.run.Seed(), u)
	if err != nil {
		// The tests build the embedded content, so this only happens after an edit they would have caught.
		panic(err)
	}
	r.Stand(a.run)
	a.run = r
}

// grantedNames names the unlocks a run's milestones gave and the echo tier its clear unlocked, if any.
func grantedNames(granted []*content.Unlock, echo int) []string {
	var names []string
	for _, g := range granted {
		names = append(names, tx(g.Name))
	}
	if echo > 0 {
		names = append(names, echoName(echo))
	}
	return names
}

// openStation opens what the station of kind holds: the keeper takes the memories a clear carried home or a rest passage handed in and sells unlocks, the fire opens the codex, the sundial picks the echo tier and the pack the start options.
func (a *app) openStation(kind string) {
	switch kind {
	case sim.StationKeeper:
		// In the starting place the keeper takes what a clear carried home, in a rest passage what the run just handed in, which it can spend at once.
		n := a.profile.HandIn() + a.profile.Bank(a.run)
		a.keepProfile()
		a.openScreen(&unlockScreen{station: kind, handed: n})
	case sim.StationPack:
		a.openScreen(&unlockScreen{station: kind})
	case sim.StationSundial:
		a.openScreen(&sundialScreen{})
	case sim.StationFire:
		a.openScreen(newCodex())
	}
	if top := a.top(); top != nil {
		// The push up that acted at the station is held, so it does not move the cursor.
		top.state().held.MoveY = 1
	}
}

// leaveStation closes a station's screen, carrying what it changed into the run in the starting place.
func (a *app) leaveStation() {
	a.closeScreen()
	a.refreshHub()
}

// unlockScreen is what the keeper or the pack holds: a tile for each unlock the keeper sells, or each start option the pack holds, and a tile that goes back to the starting place.
type unlockScreen struct {
	menuState
	station string
	// handed is the memories the keeper took on opening.
	handed int
}

// rows returns the indexes in c.Unlocks of the unlocks the screen shows: the start options in the pack, everything else at the keeper.
func (s *unlockScreen) rows(c *content.Content) []int {
	var out []int
	for i := range c.Unlocks {
		if (c.Unlocks[i].Kind == content.UnlockStart) == (s.station == sim.StationPack) {
			out = append(out, i)
		}
	}
	return out
}

// unlockCols is how many tiles each row of an unlock screen holds.
const unlockCols = 5

// rect is a box of the screen in interface points.
type rect struct{ x, y, w, h float32 }

func (r rect) has(p core.Point) bool {
	return float32(p.X) >= r.x && float32(p.X) < r.x+r.w && float32(p.Y) >= r.y && float32(p.Y) < r.y+r.h
}

// unlockLayout places n unlock tiles in rows across the middle of an interface of size, the tile that goes back in the top right, out of the way of the touch controls along the bottom, and the text of the tile under the cursor below the rows. An interface less than 1000 points tall, as a phone's, gets lower tiles closer together.
func unlockLayout(n int, size core.Size) (tiles []rect, back, info rect) {
	vw, vh := float32(size.Width), float32(size.Height)
	tw, th, gap, y0, top := float32(320), float32(124), float32(22), float32(244), float32(132)
	if vh < 1000 {
		th, gap, y0, top = 108, 14, 168, 52
	}
	tw = min(tw, (vw-2*margin-(unlockCols-1)*gap)/unlockCols)
	gw := unlockCols*tw + (unlockCols-1)*gap
	x0 := (vw - gw) / 2
	for i := range n {
		tiles = append(tiles, rect{x0 + float32(i%unlockCols)*(tw+gap), y0 + float32(i/unlockCols)*(th+gap), tw, th})
	}
	rows := float32((n + unlockCols - 1) / unlockCols)
	back = rect{x0 + gw - 320, top, 320, 104}
	info = rect{x0, y0 + rows*(th+gap) + 4, gw, 96}
	return tiles, back, info
}

func (s *unlockScreen) page(a *app) page {
	c := a.content
	rows := s.rows(c)
	p := page{back: a.leaveStation}
	for _, i := range rows {
		p.items = append(p.items, item{twoTap: true, act: func(int) { a.unlockAct(i) }})
	}
	p.items = append(p.items, item{act: func(int) { a.leaveStation() }})
	p.layout = func(size core.Size) []rect {
		tiles, back, _ := unlockLayout(len(rows), size)
		return append(tiles, back)
	}
	p.draw = func(d *core.Drawing, size core.Size, rects []rect, cursor int) {
		s.draw(d, a, size, rows, rects, cursor)
	}
	return p
}

// unlockAct acts on unlock i: buys it while for sale, or picks or drops a start option held, cycling a weapon start through the weapons unlocked.
func (a *app) unlockAct(i int) {
	c, pr := a.content, &a.profile
	row := &c.Unlocks[i]
	switch {
	case pr.CanBuy(row):
		_ = pr.Buy(row)
	case row.Kind != content.UnlockStart || !pr.Holds(row):
		return
	case row.Start == content.StartWeapon:
		ws := startWeapons(c, pr)
		if len(ws) == 0 {
			return
		}
		at := slices.IndexFunc(ws, func(w *content.Weapon) bool { return w.ID == pr.Weapon })
		switch {
		case !slices.Contains(pr.Start, row.ID):
			pr.Toggle(c, row)
			pr.Weapon = ws[0].ID
		case at >= 0 && at+1 < len(ws):
			pr.Weapon = ws[at+1].ID
		default:
			pr.Toggle(c, row)
		}
	default:
		pr.Toggle(c, row)
	}
	a.keepProfile()
}

// memoryLine says what the profile holds of memories: those to spend, and those handed in and lost over every run.
func memoryLine(p *sim.Profile) string {
	return tr("keeper.ledger", "earned", p.Earned, "lost", p.Lost)
}

// draw draws the unlock screen: the memories held and what the keeper took over the tiles, and the text of the tile under the cursor below them.
func (s *unlockScreen) draw(d *core.Drawing, a *app, size core.Size, rows []int, rects []rect, cursor int) {
	c, pr := a.content, &a.profile
	tiles, back := rects[:len(rows)], rects[len(rows)]
	_, _, info := unlockLayout(len(rows), size)
	x0 := info.x

	title := tr("keeper.title")
	if s.station == sim.StationPack {
		title = tr("pack.title")
	}
	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(title+"  ·  "+tr("camp.memories", "count", pr.Memories), x0, back.y+28, titleFont)
	var lines []string
	if s.station == sim.StationKeeper {
		if s.handed > 0 {
			lines = append(lines, tr("keeper.handed", "count", s.handed))
		}
		lines = append(lines, memoryLine(pr))
		if !inHub(a.run) {
			lines = append(lines, tr("keeper.nextrun"))
		}
	}
	if a.profileNote != "" {
		lines = append(lines, a.profileNote)
	}
	for k, l := range wrap(d, strings.Join(lines, " · "), back.x-x0-32, smallFont) {
		d.FillText(l, x0, back.y+76+float32(k)*34, smallFont)
	}

	box := func(r rect, on, lit bool) {
		name := "tile"
		switch {
		case on:
			name = "button-focus"
		case lit:
			name = "tile-owned"
		}
		kit.panel(d, name, r.x, r.y-lifted(on), r.w, r.h)
	}
	for k, t := range tiles {
		row := &c.Unlocks[rows[k]]
		box(t, cursor == k, pr.Holds(row))
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk)
		lift := lifted(cursor == k)
		name := tx(row.Name)
		d.FillText(name, t.x+t.w/2, t.y+t.h*0.34-lift, fitFont(d, name, t.w-24, titleFont))
		status, col := campStatus(c, pr, row)
		d.SetFillColor(col).FillText(status, t.x+t.w/2, t.y+t.h*0.74-lift, fitFont(d, status, t.w-20, smallFont))
	}
	on := cursor == len(tiles)
	box(back, on, false)
	d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk).FillText(tr("station.leave"), back.x+back.w/2, back.y+back.h/2-lifted(on), titleFont)

	text := tr("station.leave.text")
	if cursor < len(tiles) {
		text = unlockText(c, &c.Unlocks[rows[cursor]])
	}
	d.SetTextAlign(core.TextAlignStart).SetFillColor(colCloak)
	for k, l := range wrap(d, text, info.w, smallFont) {
		d.FillText(l, info.x, info.y+20+float32(k)*38, smallFont)
	}
	if s.age >= int(c.Economy.ChoiceDelay/sim.StepDuration) {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(tr("camp.hint"), float32(size.Width)/2, min(info.y+info.h+40, float32(size.Height)-40), hudFont)
	}
}

// sundialScreen picks the echo tier of the next run from those clears have unlocked.
type sundialScreen struct{ menuState }

func (s *sundialScreen) page(a *app) page {
	c, pr := a.content, &a.profile
	tier, top := pr.Unlocks(c).Echo, pr.TopEcho(c)
	p := page{title: tr("sundial.title"), back: a.leaveStation}
	if top == 0 {
		p.lines = []string{tr("sundial.locked")}
		p.items = []item{{label: tr("station.leave"), act: func(int) { a.leaveStation() }}}
		return p
	}
	p.lines = append(p.lines, wrapGuess(echoText(c, tier), menuWidth-32, smallFont)...)
	tiers := make([]int, top+1)
	names := make([]string, top+1)
	for n := range tiers {
		tiers[n], names[n] = n, echoName(n)
	}
	p.items = []item{
		option(tr("sundial.tier"), tiers, tier, names, func(n int) {
			pr.PickEcho(c, n)
			a.keepProfile()
		}),
		{label: tr("station.leave"), act: func(int) { a.leaveStation() }},
	}
	return p
}

// startWeapons returns the weapons a weapon start may pick other than the starting weapon, which every run holds anyway.
func startWeapons(c *content.Content, p *sim.Profile) []*content.Weapon {
	return slices.DeleteFunc(p.Weapons(c), func(w *content.Weapon) bool { return w.ID == c.Player.StartWeapon })
}

// campStatus returns the line a tile shows under the unlock's name: whether it is held or picked, what it costs, or the milestone it waits for, and the color to show it in.
func campStatus(c *content.Content, p *sim.Profile, row *content.Unlock) (string, core.Color) {
	switch {
	case p.Holds(row) && row.Kind == content.UnlockStart:
		if !slices.Contains(p.Start, row.ID) {
			return tr("camp.unused"), colScarf
		}
		if row.Start == content.StartWeapon {
			if w := c.Weapon(p.Weapon); w != nil {
				return tr("camp.used.weapon", "weapon", tx(w.Name)), colInk
			}
		}
		return tr("camp.used"), colInk
	case p.Holds(row):
		return tr("camp.unlocked"), colScarf
	case !p.Reached(row):
		when := milestoneName(c, row.After)
		if row.Auto() {
			return tr("camp.after.auto", "when", when), colScarf
		}
		return tr("camp.after.cost", "when", when, "cost", row.Cost), colScarf
	case p.Memories < row.Cost:
		return tr("camp.cost", "cost", row.Cost), colHealth
	}
	return tr("camp.cost", "cost", row.Cost), colInk
}

// milestoneName names a milestone short enough for a tile, such as "到大陆中心".
func milestoneName(c *content.Content, after string) string {
	if after == content.AfterClear {
		return tr("milestone.clear")
	}
	if z := c.Zone(after); z != nil {
		return tr("milestone.zone", "zone", tx(z.Name))
	}
	for _, ev := range c.Events {
		if ev.ID == after {
			return tr("milestone.event", "event", tx(ev.Name))
		}
	}
	return after
}

// unlockText returns what an unlock adds to runs.
func unlockText(c *content.Content, row *content.Unlock) string {
	var names []string
	switch row.Kind {
	case content.UnlockWeapon:
		if w := c.Weapon(row.Weapon); w != nil {
			return tr("unlock.weapon", "text", tx(w.Text))
		}
	case content.UnlockRelics:
		for _, id := range row.Relics {
			if r := c.Relic(id); r != nil {
				names = append(names, tx(r.Name))
			}
		}
		return tr("unlock.relics", "names", strings.Join(names, tr("list.sep")))
	case content.UnlockEvents:
		for _, id := range row.Events {
			for _, ev := range c.Events {
				if ev.ID == id {
					names = append(names, tx(ev.Name))
				}
			}
		}
		return tr("unlock.events", "names", strings.Join(names, tr("list.sep")))
	case content.UnlockStart:
		switch row.Start {
		case content.StartRelic:
			return tr("unlock.start.relic", "count", row.Amount)
		case content.StartParts:
			return tr("unlock.start.parts", "count", row.Amount)
		case content.StartWeapon:
			return tr("unlock.start.weapon")
		}
	}
	return ""
}

// fitFont returns font, made smaller as far as two thirds of its size, so text fits width.
func fitFont(d *core.Drawing, text string, width float32, font core.Font) core.Font {
	minSize := font.Size * 2 / 3
	for font.Size > minSize && d.MeasureText(text, font) > width {
		font.Size -= 2
	}
	return font
}

// lifted returns how far a tile under the cursor rises.
func lifted(on bool) float32 {
	if on {
		return 8
	}
	return 0
}

// echoName names echo tier n, or standard for 0.
func echoName(n int) string {
	if n == 0 {
		return tr("echo.standard")
	}
	return tr("echo.name", "tier", n)
}

// echoText describes what echo tier n adds to the tiers before it.
func echoText(c *content.Content, n int) string {
	switch n {
	case 0:
		return tr("camp.echo.standard")
	case 1:
		return tr("camp.echo.first", "rule", echoRule(c.Tiers[0]))
	}
	return tr("camp.echo.text", "rule", echoRule(c.Tiers[n-1]))
}

// echoRule describes the restriction tier t adds, such as "敌人生命 +15%".
func echoRule(t content.Tier) string {
	pct := func(v float64) string { return fmt.Sprintf("%+d%%", int(math.Round(v*100))) }
	switch {
	case t.EnemyHealth != 0:
		return tr("echo.rule.enemyHealth", "pct", pct(t.EnemyHealth))
	case t.CampHeal != 0:
		return tr("echo.rule.campHeal", "pct", fmt.Sprintf("%d%%", int(math.Round(t.CampHeal*100))))
	case t.EliteRooms != 0:
		return tr("echo.rule.eliteRooms", "count", t.EliteRooms)
	case t.ShopPrices != 0:
		return tr("echo.rule.shopPrices", "pct", pct(t.ShopPrices))
	case t.AttackInterval != 0:
		return tr("echo.rule.attackInterval", "pct", pct(t.AttackInterval))
	case t.RelicChoices != 0:
		return tr("echo.rule.relicChoices", "count", t.RelicChoices)
	case t.CombatElites != 0:
		return tr("echo.rule.combatElites")
	case t.DamageTaken != 0:
		return tr("echo.rule.damageTaken", "pct", pct(t.DamageTaken))
	case t.BossMoves:
		return tr("echo.rule.bossMoves")
	}
	return tr("echo.rule.reserved")
}

// drawHub draws the HUD of the starting place in an interface of size: the bars, the memories held and carried home, and then how to wake Ilo, the prompt of the station she stands at, or how to set out.
func (a *app) drawHub(d *core.Drawing, size core.Size) {
	run, pr := a.run, &a.profile
	vw, vh := float32(size.Width), float32(size.Height)
	drawBars(d, run, size, a.detail())
	text := tr("camp.memories", "count", pr.Memories)
	if pr.Carried > 0 {
		text += "  " + tr("hub.carried", "count", pr.Carried)
	}
	y := float32(200)
	if a.detail() {
		y = 244
	}
	d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk).FillText(text, vw-48, y, hudFont)
	if a.zone.sleeping() {
		if a.zone.sleep.asleep {
			drawBanner(d, []string{tr("hub.wake")}, vw, vh*0.16)
		}
		return
	}
	if a.drawStationPrompt(d) {
		return
	}
	drawBanner(d, []string{tr("hub.setout")}, vw, vh*0.16)
}

// drawStationPrompt draws the prompt over the station the hero stands at, in the starting place or a rest passage, and reports whether it stands at one.
func (a *app) drawStationPrompt(d *core.Drawing) bool {
	r, ok := a.stationPrompt()
	if !ok {
		return false
	}
	s, _ := a.run.AtStation()
	label := tr("hub.prompt", "key", keyOf("up"), "name", tr("station."+s.Kind))
	kit.panel(d, "button-focus", r.x, r.y, r.w, r.h)
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	d.FillText(label, r.x+r.w/2, r.y+r.h/2, fitFont(d, label, r.w-32, hudFont))
	return true
}

// promptW and promptH are the size of a station's prompt in interface points, wide enough for a finger to tap.
const (
	promptW = 560
	promptH = 88
)

// stationPrompt returns the box of the prompt over the station the hero stands at, in interface points, or false when the hero stands at none or Ilo still sleeps.
func (a *app) stationPrompt() (rect, bool) {
	s, ok := a.run.AtStation()
	if !ok || a.zone.sleeping() || a.zoom == 0 || a.uiK == 0 {
		return rect{}, false
	}
	k := a.zoom / a.uiK
	x, _ := s.Tile.Center()
	top := s.Tile.Bottom() - promptLift
	ux, uy := (x-a.seen.X)*k, (top-a.seen.Y)*k
	ux = min(max(ux, margin+promptW/2), float32(a.ui.Width)-margin-promptW/2)
	return rect{ux - promptW/2, max(uy-promptH, margin), promptW, promptH}, true
}

// promptLift is how far above a station's floor its prompt stands, in game points: over the keeper's head.
const promptLift = 150
