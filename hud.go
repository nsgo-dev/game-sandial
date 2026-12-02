package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

var (
	colSand = core.RGB(0xd9c08a)
	colSalt = core.RGB(0xf4f1ea)
	// colDim shades the world behind a choice.
	colDim = core.RGBA(0x14161c, 0.5)
)

var (
	smallFont = core.Font{Size: 26, Weight: core.FontWeightSemibold, Language: "zh-CN"}
	titleFont = core.Font{Size: 40, Weight: core.FontWeightBold, Language: "zh-CN"}
)

var rarityNames = map[string]string{content.Common: "普通", content.Rare: "稀有", content.Legendary: "传说"}

// drawTags draws each tag's progress toward its next set tier under the health bar, such as "沙 3/4", in the scarf color once a tier is on.
func drawTags(d *core.Drawing, tags []sim.TagProgress, sets []content.SetTier) {
	x := float32(48)
	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle)
	for _, t := range tags {
		text := fmt.Sprintf("%s %d/%d", t.Tag.Name, t.Count, t.Next)
		c := colInk
		if tierOn(sets, t) {
			c = colScarf
		}
		d.SetFillColor(c).FillText(text, x, 108, smallFont)
		x += d.MeasureText(text, smallFont) + 28
	}
}

// tierOn reports whether t has reached a set tier.
func tierOn(sets []content.SetTier, t sim.TagProgress) bool {
	for _, s := range sets {
		if s.Tag == t.Tag.ID && t.Count >= s.Pieces {
			return true
		}
	}
	return false
}

// drawShells draws a salt crystal for each shell the hero holds, after the skill dial.
func drawShells(d *core.Drawing, h sim.Hero) {
	d.SetFillColor(colSalt).SetStrokeColor(colInk).SetLineWidth(outline)
	for i := range h.Shells {
		x := float32(512 + i*40)
		d.BeginPath().MoveTo(x, 34).LineTo(x+14, 46).LineTo(x+10, 70).LineTo(x-10, 70).LineTo(x-14, 46).ClosePath().Fill().Stroke()
	}
}

// drawChoice draws the reward, fork or event on offer as cards across the middle of the screen.
func drawChoice(d *core.Drawing, ch sim.Choice, tags []content.Tag, vw, vh float32) {
	cards := make([]card, len(ch.Options))
	for i, o := range ch.Options {
		cards[i].title, cards[i].sub, cards[i].body = optionText(tags, o)
		cards[i].disabled = o.Disabled
	}
	drawCards(d, ch.Title, ch.Body, cards, ch.Cursor, ch.Ready, vw, vh)
}

// card is one option drawn by drawCards: its title, the line under it and what it does.
type card struct {
	title, sub, body string
	disabled         bool
}

// drawCards draws cards across the middle of the screen under title and body, the one under the cursor raised and outlined in the scarf color, and once ready how to pick one.
func drawCards(d *core.Drawing, title, text string, cards []card, cursor int, ready bool, vw, vh float32) {
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	const cw, chh, gap = 400, 340, 36
	n := float32(len(cards))
	x0 := (vw - n*cw - (n-1)*gap) / 2
	y0 := (vh - chh) / 2
	if text != "" {
		y0 += 80
	}
	if title != "" {
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
		ty := y0 - 64
		if text != "" {
			lines := wrap(d, text, 960, smallFont)
			bh := float32(len(lines))*38 + 40
			by := y0 - bh - 32
			d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
			d.BeginPath().RoundRect((vw-1020)/2, by, 1020, bh, 12).Fill().Stroke()
			d.SetFillColor(colInk)
			for k, l := range lines {
				d.FillText(l, vw/2, by+38+float32(k)*38, smallFont)
			}
			ty = by - 44
			d.SetFillColor(colCloak)
		}
		d.FillText(title, vw/2, ty, titleFont)
	}
	for i, c := range cards {
		x, y := x0+float32(i)*(cw+gap), y0
		line := colInk
		if i == cursor {
			y -= 16
			line = colScarf
		}
		d.SetFillColor(colCloak).SetStrokeColor(line).SetLineWidth(outline * 1.5)
		d.BeginPath().RoundRect(x, y, cw, chh, 12).Fill().Stroke()
		titleCol := colInk
		if c.disabled {
			titleCol = colScarf
		}
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(titleCol)
		for k, l := range wrap(d, c.title, cw-48, titleFont) {
			d.FillText(l, x+cw/2, y+52+float32(k)*44, titleFont)
		}
		subCol := colScarf
		if c.disabled {
			subCol = colHealth
		}
		d.SetFillColor(subCol).FillText(c.sub, x+cw/2, y+116, smallFont)
		d.SetFillColor(titleCol)
		for k, l := range wrap(d, c.body, cw-56, smallFont) {
			d.FillText(l, x+cw/2, y+168+float32(k)*38, smallFont)
		}
	}
	if ready {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText("左右选择 · 攻击确认", vw/2, y0+chh+64, hudFont)
	}
}

// optionText returns an option's title, the line under it and what it does.
func optionText(tagRows []content.Tag, o sim.Option) (title, sub, body string) {
	switch o.Kind {
	case sim.OptionParts:
		return "零件", "补给", fmt.Sprintf("获得 %d 个零件", o.Amount)
	case sim.OptionHeal:
		return "回复", "补给", fmt.Sprintf("回复 %d 点生命", o.Amount)
	case sim.OptionWeapon:
		return weaponText(o.Weapon)
	case sim.OptionMemory:
		return "回忆", "奖励", fmt.Sprintf("获得 %d 点回忆", o.Amount)
	case sim.OptionSkip:
		return "保留武器", "放弃", "继续使用手上的武器"
	case sim.OptionMainPath:
		return "主路", "继续前进", "沿主路进入下一个房间"
	case sim.OptionBranch:
		return branchOptionText(o)
	case sim.OptionEvent:
		return eventOptionText(o)
	}
	return relicText(tagRows, o.Relic)
}

func branchOptionText(o sim.Option) (title, sub, body string) {
	if !o.BranchRevealed {
		return "支线", "岔口", "通往未知的支线房间"
	}
	switch o.BranchKind {
	case sim.RoomChest:
		return "支线 · 宝箱", "岔口", "一次遗物 3 选 1，或换一把武器"
	case sim.RoomEvent:
		return "支线 · 事件", "岔口", "沿途的人物、遗迹或小故事"
	case sim.RoomChallenge:
		return "支线 · 挑战", "岔口", "带条件的战斗，奖励稀有遗物或回忆"
	}
	return "支线", "岔口", "通往支线房间"
}

func eventOptionText(o sim.Option) (title, sub, body string) {
	sub = "选择"
	if o.Disabled {
		sub = "条件不足"
	}
	var parts []string
	switch {
	case o.Parts > 0:
		parts = append(parts, fmt.Sprintf("获得 %d 零件", o.Parts))
	case o.Parts < 0:
		parts = append(parts, fmt.Sprintf("消耗 %d 零件", -o.Parts))
	}
	switch {
	case o.Health > 0:
		parts = append(parts, fmt.Sprintf("回复 %d 生命", o.Health))
	case o.Health < 0:
		parts = append(parts, fmt.Sprintf("失去 %d 生命", -o.Health))
	}
	if o.RelicRarity != "" {
		if name, ok := rarityNames[o.RelicRarity]; ok {
			parts = append(parts, "获得"+name+"遗物")
		} else {
			parts = append(parts, "获得随机遗物")
		}
	}
	if o.WeaponOffer {
		parts = append(parts, "换一把武器")
	}
	if o.Memories > 0 {
		parts = append(parts, fmt.Sprintf("获得 %d 点回忆", o.Memories))
	}
	if len(parts) == 0 {
		body = "继续前进"
	} else {
		body = strings.Join(parts, " · ")
	}
	return o.Label, sub, body
}

// weaponText returns a weapon's name, that taking it swaps the one held, and what it does.
func weaponText(w *content.Weapon) (title, sub, body string) {
	return w.Name, "武器 · 换下手上的", w.Text
}

// relicText returns a relic's name, its rarity and tags, and what it does.
func relicText(tagRows []content.Tag, r *content.Relic) (title, sub, body string) {
	var tags []string
	for _, id := range r.Tags {
		for _, t := range tagRows {
			if t.ID == id {
				tags = append(tags, t.Name)
			}
		}
	}
	return r.Name, rarityNames[r.Rarity] + " · " + strings.Join(tags, " + "), r.Describe()
}

// drawParts draws the parts held under the route in the top right corner.
func drawParts(d *core.Drawing, parts int, vw float32) {
	d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(fmt.Sprintf("零件 %d", parts), vw-48, 104, hudFont)
}

// drawShop draws the open shop as a card for each shelf across the middle of the screen, with the reroll and leave buttons under them and the parts held above; the shelf or button under the cursor is raised and outlined in the scarf color, and a price the parts held do not cover shows in the health color.
func drawShop(d *core.Drawing, s sim.Shop, parts int, tags []content.Tag, vw, vh float32) {
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	const cw, chh, gap, bw, bh = 320, 380, 28, 240, 72
	n := float32(len(s.Shelves))
	x0 := (vw - n*cw - (n-1)*gap) / 2
	y0 := (vh-chh)/2 - 40
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(fmt.Sprintf("商店 · 零件 %d", parts), vw/2, y0-56, titleFont)
	priceColor := func(p int) core.Color {
		if p > parts {
			return colHealth
		}
		return colInk
	}
	for i, sh := range s.Shelves {
		x, y := x0+float32(i)*(cw+gap), y0
		line := colInk
		if i == s.Cursor {
			y -= 16
			line = colScarf
		}
		d.SetFillColor(colCloak).SetStrokeColor(line).SetLineWidth(outline * 1.5)
		d.BeginPath().RoundRect(x, y, cw, chh, 12).Fill().Stroke()
		title, sub, body := "空", "", ""
		switch {
		case sh.Kind == content.ShelfHeal:
			title, sub, body = "回复", "补给", fmt.Sprintf("回复 %d 点生命", sh.Heal)
		case sh.Weapon != nil:
			title, sub, body = weaponText(sh.Weapon)
		case sh.Relic != nil:
			title, sub, body = relicText(tags, sh.Relic)
		}
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
		d.FillText(title, x+cw/2, y+56, titleFont)
		d.SetFillColor(colScarf).FillText(sub, x+cw/2, y+104, smallFont)
		d.SetFillColor(colInk)
		for k, l := range wrap(d, body, cw-48, smallFont) {
			d.FillText(l, x+cw/2, y+160+float32(k)*38, smallFont)
		}
		switch {
		case sh.Sold:
			d.SetFillColor(colScarf).FillText("已售出", x+cw/2, y+chh-40, hudFont)
		case sh.Kind == content.ShelfHeal || sh.Relic != nil || sh.Weapon != nil:
			d.SetFillColor(priceColor(sh.Price)).FillText(fmt.Sprintf("%d 零件", sh.Price), x+cw/2, y+chh-40, hudFont)
		}
	}
	by := y0 + chh + 40
	for i, b := range []struct {
		text  string
		price int
	}{{fmt.Sprintf("刷新 %d 零件", s.RerollPrice), s.RerollPrice}, {"离开", 0}} {
		x := vw/2 - bw - gap/2 + float32(i)*(bw+gap)
		line := colInk
		if s.Cursor == s.Reroll()+i {
			line = colScarf
		}
		d.SetFillColor(colCloak).SetStrokeColor(line).SetLineWidth(outline * 1.5)
		d.BeginPath().RoundRect(x, by, bw, bh, 12).Fill().Stroke()
		d.SetFillColor(priceColor(b.price)).FillText(b.text, x+bw/2, by+bh/2, hudFont)
	}
	if s.Ready {
		d.SetFillColor(colCloak).FillText("左右选择 · 攻击购买", vw/2, by+bh+56, hudFont)
	}
}

// wrap breaks text into lines no wider than width, between any two characters, as Chinese text breaks.
func wrap(d *core.Drawing, text string, width float32, font core.Font) []string {
	var lines []string
	var cur []rune
	for _, c := range text {
		if len(cur) > 0 && d.MeasureText(string(append(cur, c)), font) > width {
			lines = append(lines, string(cur))
			cur = cur[:0]
		}
		cur = append(cur, c)
	}
	if len(cur) > 0 {
		lines = append(lines, string(cur))
	}
	return lines
}

// drawQuicksand draws the quicksand dodges left as a sunken patch of sand.
func drawQuicksand(d *core.Drawing, run *sim.Run, g grade) {
	d.SetFillColor(g.of(colSand)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	for _, b := range run.Quicksand() {
		d.BeginPath().Ellipse(b.X+b.W/2, b.Bottom(), b.W/2, b.H).Fill().Stroke()
	}
}

// drawSandstorms draws the sandstorms skills left and the dust the hero trails as rings of sand.
func drawSandstorms(d *core.Drawing, run *sim.Run, g grade) {
	d.SetStrokeColor(g.of(colSand)).SetLineWidth(outline)
	for _, b := range run.Sandstorms() {
		d.BeginPath().Ellipse(b.X+b.W/2, b.Y+b.H/2, b.W/2, b.H/2).Stroke()
	}
}

// drawStatuses marks what relics hold an enemy with, about its feet and over its health bar: a ring of sand while slowed, a thick one while rooted, and a rust pip for each stack.
func drawStatuses(d *core.Drawing, e sim.Enemy, g grade) {
	b := e.Box
	cx := b.X + b.W/2
	if e.Slowed || e.Rooted {
		w := outline
		if e.Rooted {
			w *= 2.5
		}
		d.SetStrokeColor(g.of(colSand)).SetLineWidth(w).BeginPath().Ellipse(cx, b.Bottom(), b.W*0.7, 10).Stroke()
	}
	if e.Rust > 0 {
		d.SetFillColor(g.of(colRust)).SetStrokeColor(g.of(colInk)).SetLineWidth(2)
		x := cx - float32(e.Rust-1)*9
		for i := range e.Rust {
			d.BeginPath().Ellipse(x+float32(i)*18, b.Y-40, 6, 6).Fill().Stroke()
		}
	}
}
