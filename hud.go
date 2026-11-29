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

// drawChoice draws the reward on offer as cards across the middle of the screen, the one under the cursor raised and outlined in the scarf color.
func drawChoice(d *core.Drawing, ch sim.Choice, tags []content.Tag, vw, vh float32) {
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	const cw, chh, gap = 400, 340, 36
	n := float32(len(ch.Options))
	x0 := (vw - n*cw - (n-1)*gap) / 2
	y0 := (vh - chh) / 2
	for i, o := range ch.Options {
		x, y := x0+float32(i)*(cw+gap), y0
		line := colInk
		if i == ch.Cursor {
			y -= 16
			line = colScarf
		}
		d.SetFillColor(colCloak).SetStrokeColor(line).SetLineWidth(outline * 1.5)
		d.BeginPath().RoundRect(x, y, cw, chh, 12).Fill().Stroke()
		title, sub, body := optionText(tags, o)
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
		d.FillText(title, x+cw/2, y+56, titleFont)
		d.SetFillColor(colScarf).FillText(sub, x+cw/2, y+104, smallFont)
		d.SetFillColor(colInk)
		for k, l := range wrap(d, body, cw-56, smallFont) {
			d.FillText(l, x+cw/2, y+160+float32(k)*38, smallFont)
		}
	}
	if ch.Ready {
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
	}
	r := o.Relic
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
func drawQuicksand(d *core.Drawing, run *sim.Run) {
	d.SetFillColor(colSand).SetStrokeColor(colInk).SetLineWidth(outline)
	for _, b := range run.Quicksand() {
		d.BeginPath().Ellipse(b.X+b.W/2, b.Bottom(), b.W/2, b.H).Fill().Stroke()
	}
}

// drawStatuses marks what relics hold an enemy with, about its feet and over its health bar: a ring of sand while slowed, a thick one while rooted, and a rust pip for each stack.
func drawStatuses(d *core.Drawing, e sim.Enemy) {
	b := e.Box
	cx := b.X + b.W/2
	if e.Slowed || e.Rooted {
		w := outline
		if e.Rooted {
			w *= 2.5
		}
		d.SetStrokeColor(colSand).SetLineWidth(w).BeginPath().Ellipse(cx, b.Bottom(), b.W*0.7, 10).Stroke()
	}
	if e.Rust > 0 {
		d.SetFillColor(colRust).SetStrokeColor(colInk).SetLineWidth(2)
		x := cx - float32(e.Rust-1)*9
		for i := range e.Rust {
			d.BeginPath().Ellipse(x+float32(i)*18, b.Y-40, 6, 6).Fill().Stroke()
		}
	}
}
