package main

import (
	"errors"
	"fmt"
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
		a.profileNote = "进度档来自更新版本的游戏，这次的进度不会保存。"
	default:
		a.profileNote = "进度档读不了，这次的进度不会保存。"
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

// bringBack adds what run brought back to the profile, which it ended or the player gave up, and opens the camp screen with it.
func (a *app) bringBack(run *sim.Run) {
	granted := a.profile.Record(a.content, run)
	a.keepProfile()
	a.camp = &camp{brought: run.Memories(), granted: granted, cleared: run.State() == sim.Cleared, held: sim.Input{Attack: true, Jump: true}}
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

// campLayout places the camp screen's n unlock tiles in rows across the middle of a vw-wide screen, the tile that sets out in the top right under the HUD, out of the way of the touch controls along the bottom, and the text of the tile under the cursor below the rows.
func campLayout(n int, vw float32) (tiles []rect, depart, info rect) {
	const tw, th, gap = 320, 124, 22
	gw := float32(campCols*tw + (campCols-1)*gap)
	x0 := (vw - gw) / 2
	y0 := float32(244)
	for i := range n {
		tiles = append(tiles, rect{x0 + float32(i%campCols)*(tw+gap), y0 + float32(i/campCols)*(th+gap), tw, th})
	}
	rows := float32((n + campCols - 1) / campCols)
	depart = rect{x0 + gw - 320, 132, 320, 92}
	info = rect{x0, y0 + rows*(th+gap) + 4, gw, 116}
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
	tiles, depart, _ := campLayout(len(a.content.Unlocks), float32(a.virtual.Width))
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
			return "已解锁 · 这局不用", colScarf
		}
		if row.Start == content.StartWeapon {
			if w := c.Weapon(p.Weapon); w != nil {
				return "开局使用 · " + w.Name, colInk
			}
		}
		return "开局使用", colInk
	case p.Holds(row):
		return "已解锁", colScarf
	case !p.Reached(row):
		when := milestoneName(c, row.After) + "后"
		if row.Auto() {
			return when + "解锁", colScarf
		}
		return fmt.Sprintf("%s · %d 回忆", when, row.Cost), colScarf
	case p.Memories < row.Cost:
		return fmt.Sprintf("%d 回忆", row.Cost), colHealth
	}
	return fmt.Sprintf("%d 回忆", row.Cost), colInk
}

// milestoneName names a milestone after a verb, short enough for a tile, such as "到大陆中心".
func milestoneName(c *content.Content, after string) string {
	if after == content.AfterClear {
		return "通关"
	}
	if z := c.Zone(after); z != nil {
		return "到" + z.Name
	}
	for _, ev := range c.Events {
		if ev.ID == after {
			return "遇到" + ev.Name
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
			return "武器加入掉落和商店：" + w.Text
		}
	case content.UnlockRelics:
		for _, id := range row.Relics {
			if r := c.Relic(id); r != nil {
				names = append(names, r.Name)
			}
		}
		return "遗物加入掉落和商店：" + strings.Join(names, "、")
	case content.UnlockEvents:
		for _, id := range row.Events {
			for _, ev := range c.Events {
				if ev.ID == id {
					names = append(names, ev.Name)
				}
			}
		}
		return "支线事件：" + strings.Join(names, "、")
	case content.UnlockStart:
		switch row.Start {
		case content.StartRelic:
			return fmt.Sprintf("开局从 %d 个普通遗物里选 1 个。解锁后点一下切换这局用不用", row.Amount)
		case content.StartParts:
			return fmt.Sprintf("开局多带 %d 零件。解锁后点一下切换这局用不用", row.Amount)
		case content.StartWeapon:
			return "开局从已解锁的武器里选 1 把。解锁后每点一下换一把，换完一轮就不用"
		}
	}
	return ""
}

// drawCamp draws the camp screen over the run that ended.
func drawCamp(d *core.Drawing, a *app, size core.Size) {
	p, c, pr := a.camp, a.content, &a.profile
	vw, vh := float32(size.Width), float32(size.Height)
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	tiles, depart, info := campLayout(len(c.Unlocks), vw)
	x0 := tiles[0].x

	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(fmt.Sprintf("回忆 %d", pr.Memories), x0, 150, titleFont)
	var lines []string
	switch {
	case p.brought >= 0 && p.cleared:
		lines = append(lines, fmt.Sprintf("通关了，带回 %d 点回忆", p.brought))
	case p.brought >= 0:
		lines = append(lines, fmt.Sprintf("这一局带回 %d 点回忆", p.brought))
	}
	if len(p.granted) > 0 {
		var names []string
		for _, g := range p.granted {
			names = append(names, g.Name)
		}
		lines = append(lines, "解锁了 "+strings.Join(names, "、"))
	}
	if a.profileNote != "" {
		lines = append(lines, a.profileNote)
	}
	d.FillText(strings.Join(lines, " · "), x0, 202, smallFont)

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
		d.FillText(row.Name, t.x+t.w/2, t.y+44-lift, titleFont)
		status, col := campStatus(c, pr, row)
		d.SetFillColor(col).FillText(status, t.x+t.w/2, t.y+92-lift, smallFont)
	}
	box(depart, p.cursor == len(tiles), false)
	d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk).FillText("出发", depart.x+depart.w/2, depart.y+depart.h/2-lifted(p.cursor == len(tiles)), titleFont)

	text := "开始新的一局，带上已解锁的内容和选好的开局选项"
	if p.cursor < len(tiles) {
		text = unlockText(c, &c.Unlocks[p.cursor])
	}
	d.SetTextAlign(core.TextAlignStart).SetFillColor(colCloak)
	for k, l := range wrap(d, text, info.w, smallFont) {
		d.FillText(l, info.x, info.y+20+float32(k)*38, smallFont)
	}
	if p.ready(a) {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText("方向选择 · 攻击确认 · 点两下解锁", vw/2, min(info.y+info.h+40, vh-40), hudFont)
	}
}

// lifted returns how far a tile under the cursor rises.
func lifted(on bool) float32 {
	if on {
		return 8
	}
	return 0
}
