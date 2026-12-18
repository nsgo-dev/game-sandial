package main

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// The interface's parts of art/ui.
const (
	partHUD     = "ui-hud"
	partTouch   = "ui-touch"
	partIcons   = "ui-icons"
	partRelics  = "ui-relics"
	partWeapons = "ui-weapons"
	partTags    = "ui-tags"
	partRoute   = "ui-route"
	partCards   = "ui-cards"
	partShop    = "ui-shop"
	partResults = "ui-results"
	partCodex   = "ui-codex"
	partMenu    = "ui-menu"
)

// icon is a frame of an interface part, such as a relic's or a route marker.
type icon struct{ part, name string }

// drawIcon draws ic centred on x, y, size points across, false when it has no art.
func drawIcon(d *core.Drawing, ic icon, x, y, size float32) bool {
	w, _ := kit.size(ic.part, ic.name)
	if w == 0 {
		return false
	}
	return kit.centered(d, ic.part, ic.name, x, y, 2*size/w)
}

// healthFrame and healthFill are where the bar's dark inside and its fill stand on the health bar's frame, in 4K pixels; bossInside the boss bar's inside on its frame.
var (
	healthInside = [2]float32{20, 12}
	healthFill   = [2]float32{23, 15}
	bossInside   = [2]float32{20, 14}
)

// drawHealthArt draws the health bar's brass tube with the inside at x, y, w points wide, its fill clipped to share.
func drawHealthArt(d *core.Drawing, x, y, w, share float32) {
	fx, fy := x-healthInside[0]/2, y-healthInside[1]/2
	kit.draw(d, partHUD, "health-frame", fx, fy, 0, 0, 1, 1)
	if share <= 0 {
		return
	}
	d.Save()
	d.BeginPath().Rect(x, y, w*min(share, 1), 100).Clip().BeginPath()
	kit.draw(d, partHUD, "health-fill", fx+healthFill[0]/2, fy+healthFill[1]/2, 0, 0, 1, 1)
	d.Restore()
}

// drawBossHealthArt draws the boss's bar with the inside at x, y, w by h points, filled to share in the health color.
func drawBossHealthArt(d *core.Drawing, x, y, w, h, share float32) {
	kit.draw(d, partHUD, "boss-frame", x-bossInside[0]/2, y-bossInside[1]/2, 0, 0, 1, 1)
	if share > 0 {
		d.SetFillColor(colHealth).FillRect(x, y, w*min(share, 1), h)
	}
}

// drawSkillArt draws the skill's sundial at x, y: the dial, its face's pie filled as far as charge, the gnomon over it and the ready ring once ready.
func drawSkillArt(d *core.Drawing, x, y, r, charge float32, ready bool) {
	kit.centered(d, partHUD, "skill-dial", x, y, 1)
	if charge > 0 {
		end := -float32(math.Pi/2) + charge*2*math.Pi
		d.SetFillColor(colScarf).SetAlpha(0.6).BeginPath().MoveTo(x, y).Arc(x, y, r, -math.Pi/2, end, false).ClosePath().Fill()
		d.SetAlpha(1)
	}
	kit.centered(d, partHUD, "skill-gnomon", x, y, 1)
	if ready {
		kit.centered(d, partHUD, "skill-ready", x, y, 1)
	}
}

// tagPips returns the pips of a tag's progress, one per piece toward its next set tier, and how many of them are on.
func tagPips(t sim.TagProgress) (on, all int) {
	return min(t.Count, t.Next), max(t.Next, t.Count)
}

// The sizes of the HUD's icons, in interface points.
const (
	hudIcon  = 40
	pipSize  = 14
	pipGap   = 4
	tagGap   = 24
	shellGap = 36
)

// optionIcon returns the icon of an option of a choice: the relic's, the weapon's, a supply's, or a fork's route marker.
func optionIcon(o sim.Option) icon {
	switch o.Kind {
	case sim.OptionParts:
		return icon{partIcons, "parts"}
	case sim.OptionHeal:
		return icon{partIcons, "health"}
	case sim.OptionMemory:
		return icon{partIcons, "memories"}
	case sim.OptionSkip:
		return icon{partIcons, "back"}
	case sim.OptionWeapon:
		return icon{partWeapons, o.Weapon.ID}
	case sim.OptionMainPath:
		return icon{partRoute, "main-path"}
	case sim.OptionBranch:
		return branchIcon(o.BranchRevealed, o.BranchKind)
	case sim.OptionEvent:
		return icon{partRoute, "event"}
	}
	if o.Relic != nil {
		return icon{partRelics, o.Relic.ID}
	}
	return icon{}
}

// branchIcon is the route marker of a side branch: what lies at its end once revealed.
func branchIcon(revealed bool, kind sim.RoomKind) icon {
	if revealed {
		switch kind {
		case sim.RoomChest:
			return icon{partRoute, "chest"}
		case sim.RoomEvent:
			return icon{partRoute, "event"}
		case sim.RoomChallenge:
			return icon{partRoute, "challenge"}
		}
	}
	return icon{partRoute, "branch"}
}

// optionCard is the card art of an option: a relic's by its rarity, the weapon card, or the fork card for the rest.
func optionCard(o sim.Option) string {
	switch {
	case o.Kind == sim.OptionWeapon:
		return "weapon"
	case o.Relic != nil:
		return relicCard(o.Relic)
	}
	return "fork"
}

// relicCard is the card art of a relic's rarity.
func relicCard(r *content.Relic) string {
	switch r.Rarity {
	case content.Rare:
		return "relic-rare"
	case content.Legendary:
		return "relic-legendary"
	}
	return "relic-common"
}

// The card's art, at the code's 400 × 340 points: the well its icon stands in, centred at cardWell, in 4K pixels; the focus ring stands focusOut 4K pixels out from it.
var cardWell = [2]float32{400, 184}

const focusOut = 20

// shelfWell is where the icon's well stands on a shop shelf, in 4K pixels.
var shelfWell = [2]float32{320, 170}

// The heights in a card under its icon, in interface points: the title's, the line under it and the first line of what it does, and the body's line height.
const (
	cardIcon  = 76
	cardTitle = 168
	cardSub   = 206
	cardBody  = 244
	cardLine  = 32
)

// shelfBody is how tall what a shelf's item does may stand, in interface points, and shelfTag where its price tag's middle stands.
const (
	shelfBody = 84
	shelfTag  = 332
)
