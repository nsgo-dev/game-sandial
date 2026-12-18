package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

var (
	colSand = core.RGB(0xd9c08a)
	colSalt = core.RGB(0xf4f1ea)
	// colDim shades the world behind a choice.
	colDim = core.RGBA(0x14161c, 0.5)
)

// The fonts of the HUD and the screens, in the script of the language shown, which setLanguage sets.
var (
	smallFont = core.Font{Size: 26, Weight: core.FontWeightSemibold, Language: "zh-CN"}
	titleFont = core.Font{Size: 40, Weight: core.FontWeightBold, Language: "zh-CN"}
	hudFont   = core.Font{Size: 32, Weight: core.FontWeightSemibold, Language: "zh-CN"}
	zoneFont  = core.Font{Size: 72, Weight: core.FontWeightSemibold, Language: "zh-CN"}
)

// rarityName names a relic rarity in the language shown.
func rarityName(rarity string) (string, bool) {
	switch rarity {
	case content.Common, content.Rare, content.Legendary:
		return tr("rarity." + rarity), true
	}
	return "", false
}

// drawTags draws each tag's progress toward its next set tier under the health bar: its icon and a pip for each piece toward the tier, ringed in the scarf color once a tier is on.
func drawTags(d *core.Drawing, tags []sim.TagProgress, sets []content.SetTier) {
	x := float32(48)
	const y = 108
	for _, t := range tags {
		if tierOn(sets, t) {
			d.SetStrokeColor(colScarf).SetLineWidth(outline).BeginPath().Ellipse(x+hudIcon/2, y, hudIcon/2+2, hudIcon/2+2).Stroke()
		}
		drawIcon(d, icon{partTags, t.Tag.ID}, x+hudIcon/2, y, hudIcon)
		x += hudIcon + pipGap
		on, all := tagPips(t)
		for i := range all {
			name := "pip"
			if i < on {
				name = "pip-on"
			}
			kit.centered(d, partHUD, name, x+pipSize/2, y, 1)
			x += pipSize + pipGap
		}
		x += tagGap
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

// drawShells draws a salt shell for each shell the hero holds, after the skill dial.
func drawShells(d *core.Drawing, h sim.Hero) {
	for i := range h.Shells {
		drawIcon(d, icon{partIcons, "shell"}, float32(530+i*shellGap), 54, hudIcon)
	}
}

// drawChoice draws the reward, fork or event on offer as cards across the middle of the screen.
func drawChoice(d *core.Drawing, ch sim.Choice, tags []content.Tag, vw, vh float32) {
	cards := make([]card, len(ch.Options))
	for i, o := range ch.Options {
		cards[i].title, cards[i].sub, cards[i].body = optionText(tags, o)
		cards[i].disabled = o.Disabled
		cards[i].art, cards[i].icon = optionCard(o), optionIcon(o)
	}
	drawCards(d, tx(ch.Title), tx(ch.Body), cards, ch.Cursor, ch.Ready, vw, vh)
}

// card is one option drawn by drawCards: its card art and icon, its title, the line under it and what it does.
type card struct {
	art              string
	icon             icon
	title, sub, body string
	disabled         bool
}

// drawCards draws cards across the middle of the screen under title and body, the one under the cursor raised and outlined in the scarf color, and once ready how to pick one.
func drawCards(d *core.Drawing, title, text string, cards []card, cursor int, ready bool, vw, vh float32) {
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	const chh, gap = 340, 36
	n := float32(len(cards))
	cw := min(400, (vw-2*margin-(n-1)*gap)/n)
	x0 := (vw - n*cw - (n-1)*gap) / 2
	y0 := (vh - chh) / 2
	if text != "" {
		y0 += 80
	}
	if title != "" {
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
		ty := y0 - 64
		if text != "" {
			bw := min(1020, vw-2*margin)
			lines := wrap(d, text, bw-60, smallFont)
			bh := float32(len(lines))*38 + 40
			by := y0 - bh - 32
			kit.panel(d, "panel", (vw-bw)/2, by, bw, bh)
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
		if i == cursor {
			y -= 16
		}
		// A narrow screen narrows the card's art with it, keeping its height.
		sx := cw / 400
		if c.disabled {
			d.SetAlpha(0.6)
		}
		kit.draw(d, partCards, c.art, x, y, 0, 0, sx, 1)
		if i == cursor {
			kit.draw(d, partCards, "focus", x, y, focusOut, focusOut, sx, 1)
		}
		drawIcon(d, c.icon, x+cardWell[0]/2*sx, y+cardWell[1]/2, cardIcon)
		d.SetAlpha(1)
		titleCol := colInk
		if c.disabled {
			titleCol = colScarf
		}
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(titleCol)
		d.FillText(c.title, x+cw/2, y+cardTitle, fitFont(d, c.title, cw-40, titleFont))
		subCol := colScarf
		if c.disabled {
			subCol = colHealth
		}
		d.SetFillColor(subCol).FillText(c.sub, x+cw/2, y+cardSub, fitFont(d, c.sub, cw-40, smallFont))
		d.SetFillColor(titleCol)
		drawBody(d, c.body, x+cw/2, y+cardBody, cw-48, chh-cardBody+cardLine/2)
	}
	if ready {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(tr("choice.hint"), vw/2, y0+chh+64, hudFont)
	}
}

// drawBody draws text wrapped to width in lines centred on x from y down, shrinking its font until it fits in height.
func drawBody(d *core.Drawing, text string, x, y, width, height float32) {
	font := smallFont
	lines := wrap(d, text, width, font)
	for font.Size > 18 && float32(len(lines))*cardLine*float32(font.Size/smallFont.Size) > height {
		font.Size -= 2
		lines = wrap(d, text, width, font)
	}
	line := cardLine * float32(font.Size/smallFont.Size)
	for k, l := range lines {
		d.FillText(l, x, y+float32(k)*line, font)
	}
}

// optionText returns an option's title, the line under it and what it does.
func optionText(tagRows []content.Tag, o sim.Option) (title, sub, body string) {
	switch o.Kind {
	case sim.OptionParts:
		return tr("option.parts"), tr("option.supply"), tr("option.parts.body", "count", o.Amount)
	case sim.OptionHeal:
		return tr("option.heal"), tr("option.supply"), tr("option.heal.body", "count", o.Amount)
	case sim.OptionWeapon:
		return weaponText(o.Weapon)
	case sim.OptionMemory:
		return tr("option.memory"), tr("option.reward"), tr("option.memory.body", "count", o.Amount)
	case sim.OptionSkip:
		return tr("option.keep"), tr("option.skip"), tr("option.keep.body")
	case sim.OptionMainPath:
		return tr("option.main"), tr("option.main.sub"), tr("option.main.body")
	case sim.OptionBranch:
		return branchOptionText(o)
	case sim.OptionEvent:
		return eventOptionText(o)
	}
	return relicText(tagRows, o.Relic)
}

func branchOptionText(o sim.Option) (title, sub, body string) {
	fork := tr("fork.title")
	if !o.BranchRevealed {
		return tr("branch"), fork, tr("branch.unknown")
	}
	switch o.BranchKind {
	case sim.RoomChest:
		return tr("branch.chest"), fork, tr("branch.chest.body")
	case sim.RoomEvent:
		return tr("branch.event"), fork, tr("branch.event.body")
	case sim.RoomChallenge:
		return tr("branch.challenge"), fork, tr("branch.challenge.body")
	}
	return tr("branch"), fork, tr("branch.body")
}

func eventOptionText(o sim.Option) (title, sub, body string) {
	sub = tr("event.choose")
	if o.Disabled {
		sub = tr("event.unmet")
	}
	var parts []string
	switch {
	case o.Parts > 0:
		parts = append(parts, tr("event.parts.gain", "count", o.Parts))
	case o.Parts < 0:
		parts = append(parts, tr("event.parts.spend", "count", -o.Parts))
	}
	switch {
	case o.Health > 0:
		parts = append(parts, tr("event.health.gain", "count", o.Health))
	case o.Health < 0:
		parts = append(parts, tr("event.health.lose", "count", -o.Health))
	}
	if o.RelicRarity != "" {
		if name, ok := rarityName(o.RelicRarity); ok {
			parts = append(parts, tr("event.relic", "rarity", name))
		} else {
			parts = append(parts, tr("event.relic.any"))
		}
	}
	if o.WeaponOffer {
		parts = append(parts, tr("event.weapon"))
	}
	if o.Memories > 0 {
		parts = append(parts, tr("event.memories", "count", o.Memories))
	}
	if len(parts) == 0 {
		body = tr("event.onward")
	} else {
		body = strings.Join(parts, " · ")
	}
	return tx(o.Label), sub, body
}

// weaponText returns a weapon's name, that taking it swaps the one held, and what it does.
func weaponText(w *content.Weapon) (title, sub, body string) {
	return tx(w.Name), tr("weapon.sub"), tx(w.Text)
}

// relicText returns a relic's name, its rarity and tags, and what it does.
func relicText(tagRows []content.Tag, r *content.Relic) (title, sub, body string) {
	var tags []string
	for _, id := range r.Tags {
		for _, t := range tagRows {
			if t.ID == id {
				tags = append(tags, tx(t.Name))
			}
		}
	}
	rarity, _ := rarityName(r.Rarity)
	return tx(r.Name), rarity + " · " + strings.Join(tags, " + "), describe(r)
}

// drawParts draws the parts and, once the run carries some, the memories held under the route in the top right corner, each after its icon.
func drawParts(d *core.Drawing, parts, memories int, vw float32) {
	d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	for i, c := range []struct {
		name  string
		count int
	}{{"parts", parts}, {"memories", memories}} {
		if i > 0 && c.count == 0 {
			// The starting place shows the memories the profile holds instead.
			break
		}
		y := float32(104 + i*48)
		text := fmt.Sprint(c.count)
		d.FillText(text, vw-48, y, hudFont)
		drawIcon(d, icon{partIcons, c.name}, vw-48-d.MeasureText(text, hudFont)-12-hudIcon/2, y, hudIcon)
	}
}

// drawShop draws the open shop as a card for each shelf across the middle of the screen, with the reroll and leave buttons under them and the parts held above; the shelf or button under the cursor is raised and outlined in the scarf color, and a price the parts held do not cover shows in the health color.
func drawShop(d *core.Drawing, s sim.Shop, parts int, tags []content.Tag, vw, vh float32) {
	d.SetFillColor(colDim).FillRect(0, 0, vw, vh)
	const chh, gap, bw, bh = 380, 28, 240, 72
	n := float32(len(s.Shelves))
	cw := min(320, (vw-2*margin-(n-1)*gap)/n)
	x0 := (vw - n*cw - (n-1)*gap) / 2
	y0 := (vh-chh)/2 - 40
	kit.draw(d, partShop, "awning", vw/2, y0-190, 1000, 0, 1, 1)
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
	d.FillText(tr("shop.title", "count", parts), vw/2, y0-50, titleFont)
	priceColor := func(p int) core.Color {
		if p > parts {
			return colHealth
		}
		return colInk
	}
	for i, sh := range s.Shelves {
		x, y := x0+float32(i)*(cw+gap), y0
		if i == s.Cursor {
			y -= 16
		}
		sx := cw / 320
		if sh.Sold {
			kit.draw(d, partShop, "shelf-sold", x, y, 0, 0, sx, 1)
		} else {
			kit.draw(d, partShop, "shelf", x, y, 0, 0, sx, 1)
		}
		if i == s.Cursor {
			kit.draw(d, partShop, "focus", x, y, focusOut, focusOut, sx, 1)
		}
		title, sub, body := tr("shop.empty"), "", ""
		var ic icon
		switch {
		case sh.Kind == content.ShelfHeal:
			title, sub, body = tr("option.heal"), tr("option.supply"), tr("option.heal.body", "count", sh.Heal)
			ic = icon{partIcons, "health"}
		case sh.Weapon != nil:
			title, sub, body = weaponText(sh.Weapon)
			ic = icon{partWeapons, sh.Weapon.ID}
		case sh.Relic != nil:
			title, sub, body = relicText(tags, sh.Relic)
			ic = icon{partRelics, sh.Relic.ID}
		}
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
		if sh.Sold {
			d.SetFillColor(colScarf).FillText(tr("shop.sold"), x+cw/2, y+chh/2, hudFont)
			continue
		}
		drawIcon(d, ic, x+shelfWell[0]/2*sx, y+shelfWell[1]/2, cardIcon)
		d.FillText(title, x+cw/2, y+150, fitFont(d, title, cw-32, titleFont))
		d.SetFillColor(colScarf).FillText(sub, x+cw/2, y+190, fitFont(d, sub, cw-32, smallFont))
		d.SetFillColor(colInk)
		drawBody(d, body, x+cw/2, y+226, cw-48, shelfBody)
		if sh.Kind == content.ShelfHeal || sh.Relic != nil || sh.Weapon != nil {
			d.SetFillColor(priceColor(sh.Price)).FillText(tr("shop.price", "count", sh.Price), x+cw/2, y+shelfTag, smallFont)
		}
	}
	by := y0 + chh + 40
	for i, b := range []struct {
		text  string
		price int
	}{{tr("shop.reroll", "count", s.RerollPrice), s.RerollPrice}, {tr("shop.leave"), 0}} {
		x := vw/2 - bw - gap/2 + float32(i)*(bw+gap)
		name := "button"
		if s.Cursor == s.Reroll()+i {
			name = "button-focus"
		}
		kit.panel(d, name, x, by, bw, bh)
		d.SetFillColor(priceColor(b.price)).FillText(b.text, x+bw/2, by+bh/2, hudFont)
	}
	if s.Ready {
		d.SetFillColor(colCloak).FillText(tr("shop.hint"), vw/2, by+bh+56, hudFont)
	}
}

// drawQuicksand draws the quicksand dodges left as a sunken patch of sand.
func drawQuicksand(d *core.Drawing, run *sim.Run) {
	d.SetFillColor(colSand).SetStrokeColor(colInk).SetLineWidth(outline)
	for _, b := range run.Quicksand() {
		if drawQuicksandArt(d, b) {
			continue
		}
		d.BeginPath().Ellipse(b.X+b.W/2, b.Bottom(), b.W/2, b.H).Fill().Stroke()
	}
}

// drawSandstorms draws the sandstorms skills left and the dust the hero trails as rings of sand.
func drawSandstorms(d *core.Drawing, run *sim.Run) {
	for _, b := range run.Sandstorms() {
		if drawSandstormArt(d, b, run.Steps()) {
			continue
		}
		d.SetStrokeColor(colSand).SetLineWidth(outline)
		d.BeginPath().Ellipse(b.X+b.W/2, b.Y+b.H/2, b.W/2, b.H/2).Stroke()
	}
}

// drawStatuses marks what relics hold an enemy with, about its feet and over its health bar: a ring of sand while slowed, a thick one while rooted, and a rust pip for each stack.
func drawStatuses(d *core.Drawing, e sim.Enemy) {
	b := e.Box
	cx := b.X + b.W/2
	if e.Rooted {
		w := outline
		if e.Rooted {
			w *= 2.5
		}
		d.SetStrokeColor(colSand).SetLineWidth(w).BeginPath().Ellipse(cx, b.Bottom(), b.W*0.7, 10).Stroke()
	}
	if drawStatusArt(d, e) {
		return
	}
	if e.Slowed && !e.Rooted {
		d.SetStrokeColor(colSand).SetLineWidth(outline).BeginPath().Ellipse(cx, b.Bottom(), b.W*0.7, 10).Stroke()
	}
	if e.Rust > 0 {
		d.SetFillColor(colRust).SetStrokeColor(colInk).SetLineWidth(2)
		x := cx - float32(e.Rust-1)*9
		for i := range e.Rust {
			d.BeginPath().Ellipse(x+float32(i)*18, b.Y-40, 6, 6).Fill().Stroke()
		}
	}
}
