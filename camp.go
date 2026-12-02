package main

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/nsgo-dev/game/pkg/save"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// profileSlot is the save slot of the progress kept across runs.
const profileSlot = "profile"

// profileSaves returns the store of the progress kept across runs, versioned apart from the run in progress.
func profileSaves(st core.Storage) *save.Store {
	return save.NewStorageStore(st, "profile", save.WithVersion(sim.ProfileVersion))
}

// loadProfile reads the progress kept across runs. A profile this version cannot read is left as it is on the device, and the game plays on without saving over it, saying why on the camp screen.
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

// bringBack adds what run brought back to the profile, which it ended or the player gave up, opens the camp screen with it and returns the results that show before it.
func (a *app) bringBack(run *sim.Run, outcome int) *resultsScreen {
	top := a.profile.TopEcho(a.content)
	granted := a.profile.Record(a.content, run)
	a.keepProfile()
	var echo int
	if a.profile.TopEcho(a.content) > top {
		echo = a.profile.TopEcho(a.content)
	}
	a.camp = &camp{brought: run.Memories(), granted: granted, echo: echo, cleared: run.State() == sim.Cleared, held: sim.Input{Attack: true, Jump: true}}
	return &resultsScreen{run: run, outcome: outcome, memories: run.Memories(), granted: granted, echo: echo}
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

// camp is the screen between runs: the memories held, a tile for each unlock to buy or start option to pick, and a tile that sets out on the next run.
type camp struct {
	cursor int
	// brought is the memories the last run brought back, or -1 when the screen opens at launch; granted are the unlocks its milestones gave, echo the echo tier its clear unlocked or 0, and cleared that it cleared.
	brought int
	granted []*content.Unlock
	echo    int
	cleared bool
	// age counts the steps shown, and held is the input of the step before, to tell a press from a hold; it starts held, so the press that ended the run buys nothing.
	age  int
	held sim.Input
}

// campCols is how many tiles each row of the camp screen holds.
const campCols = 5

// rect is a box of the screen in game points.
type rect struct{ x, y, w, h float32 }

func (r rect) has(p core.Point) bool {
	return float32(p.X) >= r.x && float32(p.X) < r.x+r.w && float32(p.Y) >= r.y && float32(p.Y) < r.y+r.h
}

// campLayout places the camp screen's n unlock tiles in rows across the middle of an interface of size, the tile that sets out in the top right under the HUD, out of the way of the touch controls along the bottom, the tile that picks the echo tier left of it, the one that opens the codex left of that or, without echo tiers, of the one that sets out, and the text of the tile under the cursor below the rows. An interface less than 1000 points tall, as a phone's, gets lower tiles closer together.
func campLayout(n int, size core.Size, hasEcho bool) (tiles []rect, depart, echo, codex, info rect) {
	vw, vh := float32(size.Width), float32(size.Height)
	tw, th, gap, y0, top := float32(320), float32(124), float32(22), float32(244), float32(132)
	if vh < 1000 {
		th, gap, y0, top = 108, 14, 168, 52
	}
	tw = min(tw, (vw-2*margin-(campCols-1)*gap)/campCols)
	gw := campCols*tw + (campCols-1)*gap
	x0 := (vw - gw) / 2
	for i := range n {
		tiles = append(tiles, rect{x0 + float32(i%campCols)*(tw+gap), y0 + float32(i/campCols)*(th+gap), tw, th})
	}
	rows := float32((n + campCols - 1) / campCols)
	depart = rect{x0 + gw - 320, top, 320, 104}
	echo = rect{depart.x - gap - 320, top, 320, 104}
	codex = rect{depart.x - gap - 240, top, 240, 104}
	if hasEcho {
		codex.x = echo.x - gap - 240
	}
	info = rect{x0, y0 + rows*(th+gap) + 4, gw, 96}
	return tiles, depart, echo, codex, info
}

// codexTile returns the camp cursor of the tile that opens the codex.
func (a *app) codexTile() int { return len(a.content.Unlocks) + 2 }

// campTop returns the camp cursors of the tiles along the top, from left to right: the codex, the echo tier when shown, and setting out.
func (a *app) campTop() []int {
	top := []int{a.codexTile()}
	if e := a.echoTile(); e >= 0 {
		top = append(top, e)
	}
	return append(top, len(a.content.Unlocks))
}

// echoTile returns the camp cursor of the tile that picks the echo tier, which shows once a clear has unlocked echo 1, or -1 while it does not.
func (a *app) echoTile() int {
	if a.profile.TopEcho(a.content) == 0 {
		return -1
	}
	return len(a.content.Unlocks) + 1
}

// stepCamp moves the camp's cursor by the stick and, on a press once the choice delay has passed, acts on the tile under it.
func (a *app) stepCamp(in sim.Input) {
	p := a.camp
	p.age++
	n := len(a.content.Unlocks)
	top := a.campTop()
	const push = 0.5
	right, left := in.MoveX >= push && p.held.MoveX < push, in.MoveX <= -push && p.held.MoveX > -push
	down := in.MoveY <= -push && p.held.MoveY > -push
	switch k := slices.Index(top, p.cursor); {
	case k >= 0 && right:
		p.cursor = top[min(k+1, len(top)-1)]
	case k >= 0 && left:
		p.cursor = top[max(k-1, 0)]
	case k >= 0 && down:
		// Down from the top row reaches the tile under it, the top row standing at the right.
		p.cursor = max(min(campCols-len(top)+k, n-1), 0)
	case k >= 0:
	case right:
		p.cursor = min(p.cursor+1, n)
	case left:
		p.cursor = max(p.cursor-1, 0)
	case down:
		p.cursor = min(p.cursor+campCols, n)
	case in.MoveY >= push && p.held.MoveY < push:
		if p.cursor >= campCols {
			p.cursor -= campCols
		} else {
			// The top row looks up to the tile that sets out.
			p.cursor = n
		}
	}
	pressed := (in.Attack && !p.held.Attack) || (in.Jump && !p.held.Jump)
	p.held = in
	if pressed && p.ready(a) {
		a.campAct(p.cursor)
	}
}

// ready reports that the camp has shown long enough for a press to act.
func (p *camp) ready(a *app) bool {
	return p.age >= int(a.content.Economy.ChoiceDelay/sim.StepDuration)
}

// tapCamp acts on a tap at pt in game points: the tile that sets out at once, and an unlock tile once it is under the cursor, so a first tap shows what it does.
func (a *app) tapCamp(pt core.Point) {
	p := a.camp
	if p == nil || !p.ready(a) {
		return
	}
	tiles, depart, echo, codex, _ := campLayout(len(a.content.Unlocks), a.ui, a.echoTile() >= 0)
	if depart.has(pt) {
		p.cursor = len(tiles)
		a.campAct(p.cursor)
		return
	}
	if codex.has(pt) {
		p.cursor = a.codexTile()
		a.campAct(p.cursor)
		return
	}
	if at := a.echoTile(); at >= 0 && echo.has(pt) {
		if p.cursor == at {
			a.campAct(at)
		}
		p.cursor = at
		return
	}
	for i, t := range tiles {
		if t.has(pt) {
			if p.cursor == i {
				a.campAct(i)
			}
			p.cursor = i
			return
		}
	}
}

// campAct acts on tile i: buys an unlock for sale, picks or drops a start option held, cycling a weapon start through the weapons unlocked, picks the next echo tier unlocked, after the top one standard again, opens the codex, or sets out on the next run.
func (a *app) campAct(i int) {
	c, pr := a.content, &a.profile
	switch i {
	case len(c.Unlocks):
		a.camp = nil
		a.newRun(pr.Unlocks(c))
		return
	case a.codexTile():
		a.openScreen(newCodex())
		return
	case a.echoTile():
		pr.PickEcho(c, (pr.Unlocks(c).Echo+1)%(pr.TopEcho(c)+1))
		a.keepProfile()
		return
	}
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

// drawCamp draws the camp screen over the run that ended, in an interface of size.
func drawCamp(d *core.Drawing, a *app, size core.Size) {
	p, c, pr := a.camp, a.content, &a.profile
	vw, vh := float32(size.Width), float32(size.Height)
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	tier, echoAt := pr.Unlocks(c).Echo, a.echoTile()
	tiles, depart, echo, codex, info := campLayout(len(c.Unlocks), size, echoAt >= 0)
	x0 := tiles[0].x

	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(tr("camp.memories", "count", pr.Memories), x0, depart.y+28, titleFont)
	var lines []string
	switch {
	case p.brought >= 0 && p.cleared:
		lines = append(lines, tr("camp.brought.cleared", "count", p.brought))
	case p.brought >= 0:
		lines = append(lines, tr("camp.brought", "count", p.brought))
	}
	if names := grantedNames(p.granted, p.echo); len(names) > 0 {
		lines = append(lines, tr("results.granted", "names", strings.Join(names, tr("list.sep"))))
	}
	if a.profileNote != "" {
		lines = append(lines, a.profileNote)
	}
	for k, l := range wrap(d, strings.Join(lines, " · "), codex.x-x0-32, smallFont) {
		d.FillText(l, x0, depart.y+76+float32(k)*34, smallFont)
	}

	box := func(r rect, on, lit bool) {
		line, fill := colInk, colCloak
		if lit {
			fill = colSalt
		}
		if on {
			line = colScarf
		}
		d.SetFillColor(fill).SetStrokeColor(line).SetLineWidth(outline * 1.5)
		if on {
			d.SetLineWidth(outline * 3)
		}
		d.BeginPath().RoundRect(r.x, r.y-lifted(on), r.w, r.h, 12).Fill().Stroke()
	}
	for i, t := range tiles {
		row := &c.Unlocks[i]
		box(t, p.cursor == i, pr.Holds(row))
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk)
		lift := lifted(p.cursor == i)
		name := tx(row.Name)
		d.FillText(name, t.x+t.w/2, t.y+t.h*0.34-lift, fitFont(d, name, t.w-24, titleFont))
		status, col := campStatus(c, pr, row)
		d.SetFillColor(col).FillText(status, t.x+t.w/2, t.y+t.h*0.74-lift, fitFont(d, status, t.w-20, smallFont))
	}
	box(depart, p.cursor == len(tiles), false)
	d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk).FillText(tr("camp.depart"), depart.x+depart.w/2, depart.y+depart.h/2-lifted(p.cursor == len(tiles)), titleFont)
	if echoAt >= 0 {
		on := p.cursor == echoAt
		box(echo, on, tier > 0)
		lift := lifted(on)
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk).FillText(echoName(tier), echo.x+echo.w/2, echo.y+echo.h*0.36-lift, titleFont)
		top := tr("camp.echo.top", "tier", echoName(pr.TopEcho(c)))
		d.SetFillColor(colScarf).FillText(top, echo.x+echo.w/2, echo.y+echo.h*0.74-lift, fitFont(d, top, echo.w-20, smallFont))
	}

	on := p.cursor == a.codexTile()
	box(codex, on, false)
	lift := lifted(on)
	label := tr("codex.title")
	d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk).FillText(label, codex.x+codex.w/2, codex.y+codex.h*0.36-lift, fitFont(d, label, codex.w-24, titleFont))
	seen := len(pr.Codex.Enemies) + len(pr.Codex.BossMoves) + len(pr.Codex.Relics)
	count := fmt.Sprintf("%d/%d", seen, codexTotal(c))
	d.SetFillColor(colScarf).FillText(count, codex.x+codex.w/2, codex.y+codex.h*0.74-lift, smallFont)

	text := tr("camp.depart.text")
	switch {
	case p.cursor < len(tiles):
		text = unlockText(c, &c.Unlocks[p.cursor])
	case p.cursor == echoAt:
		text = echoText(c, tier)
	case on:
		text = tr("codex.text")
	}
	d.SetTextAlign(core.TextAlignStart).SetFillColor(colCloak)
	for k, l := range wrap(d, text, info.w, smallFont) {
		d.FillText(l, info.x, info.y+20+float32(k)*38, smallFont)
	}
	if p.ready(a) {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(tr("camp.hint"), vw/2, min(info.y+info.h+40, vh-40), hudFont)
	}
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
