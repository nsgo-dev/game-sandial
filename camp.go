package main

import (
	"errors"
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
	granted := a.profile.Record(a.content, run)
	a.keepProfile()
	a.camp = &camp{brought: run.Memories(), granted: granted, cleared: run.State() == sim.Cleared, held: sim.Input{Attack: true, Jump: true}}
	return &resultsScreen{run: run, outcome: outcome, memories: run.Memories(), granted: granted}
}

// camp is the screen between runs: the memories held, a tile for each unlock to buy or start option to pick, and a tile that sets out on the next run.
type camp struct {
	cursor int
	// brought is the memories the last run brought back, or -1 when the screen opens at launch; granted are the unlocks its milestones gave, and cleared that it cleared.
	brought int
	granted []*content.Unlock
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

// campLayout places the camp screen's n unlock tiles in rows across the middle of an interface of size, the tile that sets out in the top right under the HUD, out of the way of the touch controls along the bottom, and the text of the tile under the cursor below the rows. An interface less than 1000 points tall, as a phone's, gets lower tiles closer together.
func campLayout(n int, size core.Size) (tiles []rect, depart, info rect) {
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
	info = rect{x0, y0 + rows*(th+gap) + 4, gw, 96}
	return tiles, depart, info
}

// stepCamp moves the camp's cursor by the stick and, on a press once the choice delay has passed, acts on the tile under it.
func (a *app) stepCamp(in sim.Input) {
	p := a.camp
	p.age++
	n := len(a.content.Unlocks)
	const push = 0.5
	switch {
	case in.MoveX >= push && p.held.MoveX < push:
		p.cursor = min(p.cursor+1, n)
	case in.MoveX <= -push && p.held.MoveX > -push:
		p.cursor = max(p.cursor-1, 0)
	case in.MoveY <= -push && p.held.MoveY > -push:
		p.cursor = min(p.cursor+campCols, n)
	case in.MoveY >= push && p.held.MoveY < push:
		switch {
		case p.cursor == n:
			p.cursor = n - 1
		case p.cursor >= campCols:
			p.cursor -= campCols
		default:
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
	tiles, depart, _ := campLayout(len(a.content.Unlocks), a.ui)
	if depart.has(pt) {
		p.cursor = len(tiles)
		a.campAct(p.cursor)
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

// campAct acts on tile i: buys an unlock for sale, picks or drops a start option held, cycling a weapon start through the weapons unlocked, or sets out on the next run.
func (a *app) campAct(i int) {
	c, pr := a.content, &a.profile
	if i == len(c.Unlocks) {
		a.camp = nil
		a.newRun(pr.Unlocks(c))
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
	tiles, depart, info := campLayout(len(c.Unlocks), size)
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
	if len(p.granted) > 0 {
		var names []string
		for _, g := range p.granted {
			names = append(names, tx(g.Name))
		}
		lines = append(lines, tr("results.granted", "names", strings.Join(names, tr("list.sep"))))
	}
	if a.profileNote != "" {
		lines = append(lines, a.profileNote)
	}
	for k, l := range wrap(d, strings.Join(lines, " · "), depart.x-x0-32, smallFont) {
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

	text := tr("camp.depart.text")
	if p.cursor < len(tiles) {
		text = unlockText(c, &c.Unlocks[p.cursor])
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
