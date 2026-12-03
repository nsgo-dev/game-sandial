package main

import (
	"math"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/sim"
)

// The HUD and the screens are laid out in interface points, which game points scale up on small screens so text stays readable and every target stays at least input.MinTouchTarget view points across: a phone's interface is about 1540 by 860 points, a desktop's the full 1920 by 1080 canvas.
const (
	// uiTarget is the view points an interface point should cover at least.
	uiTarget = 0.45
	// uiMaxScale caps how much the interface grows, so a phone still fits every screen.
	uiMaxScale = 1.25
)

// uiScale returns how many game points an interface point covers on a canvas drawn at viewScale view points per game point.
func uiScale(viewScale float32) float32 {
	if viewScale <= 0 {
		return 1
	}
	return min(max(uiTarget/viewScale, 1), uiMaxScale)
}

// Menu metrics in interface points.
const (
	rowH      = 104
	rowGap    = 14
	menuWidth = 880
	sideWidth = 620
	margin    = 48
)

// item is one row of a menu screen: a button, or an option showing its value that left and right step through.
type item struct {
	label string
	// value is an option's current value, "" for a button.
	value string
	// note is a line under the label, such as where a saved run stands.
	note string
	// act acts on the item: dir 0 on a confirm or a tap on a button, -1 or 1 when an option is stepped left or right.
	act func(dir int)
	off bool
	// tab puts the item in the row of tabs at the top; pair lays it beside the next pair item.
	tab, pair bool
	// on marks the tab shown.
	on bool
	// twoTap makes a tap act only on an item already under the cursor, so the first tap shows what it does.
	twoTap bool
}

// page is what a menu screen shows: its title, lines of text under it, its items, what backing out does, and on detailed screens a panel beside the items.
type page struct {
	title string
	lines []string
	items []item
	back  func()
	side  func(d *core.Drawing, r rect)
	// top lays the menu along the top of the screen, narrow, leaving the corners free, as the touch layout editor does.
	top bool
	// solid hides what is under the screen.
	solid bool
	// ledger lays the column on the results' ledger, stamped with the stamp of results/ it names, and marked with the death review's broken lens when lost.
	ledger string
	lost   bool
	// emblem stands the title screen's emblem over the column.
	emblem bool
	// layout places the items in an interface of size for a screen not laid out as a column, and draw then draws the whole screen, the item under the cursor at cursor.
	layout func(size core.Size) []rect
	draw   func(d *core.Drawing, size core.Size, rects []rect, cursor int)
}

// menuState is where a menu screen's cursor is and what was held on the step before, to tell a press from a hold.
type menuState struct {
	cursor    int
	held      sim.Input
	heldPause bool
	age       int
}

func (m *menuState) state() *menuState { return m }

// menuScreen is a menu screen on the app's stack of them.
type menuScreen interface {
	page(a *app) page
	state() *menuState
}

// openScreen puts s over what shows, ignoring buttons already held, so the press that opened it does not act on it.
func (a *app) openScreen(s menuScreen) {
	st := s.state()
	st.held = sim.Input{Attack: true, Jump: true, Dodge: true, MoveX: st.held.MoveX, MoveY: st.held.MoveY}
	st.heldPause = true
	a.stack = append(a.stack, s)
	a.layTouch()
}

// closeScreen takes the top screen off the stack.
func (a *app) closeScreen() {
	if n := len(a.stack); n > 0 {
		a.stack = a.stack[:n-1]
	}
	if n := len(a.stack); n > 0 {
		// The press that closed the screen must not act on the one under it.
		st := a.stack[n-1].state()
		st.held = sim.Input{Attack: true, Jump: true, Dodge: true}
		st.heldPause = true
	}
	a.layTouch()
}

// top returns the screen on top of the stack, or nil.
func (a *app) top() menuScreen {
	if n := len(a.stack); n > 0 {
		return a.stack[n-1]
	}
	return nil
}

// stepMenu moves the top screen's cursor by the stick, steps an option by left and right, and acts on a press: attack or jump confirms, dodge or pause backs out.
func (a *app) stepMenu(in sim.Input, pause bool) {
	s := a.top()
	st := s.state()
	st.age++
	p := s.page(a)
	rects := a.menuLayout(p, a.ui)
	if len(p.items) > 0 {
		st.cursor = min(max(st.cursor, 0), len(p.items)-1)
	}
	const push = 0.5
	dx, dy := 0, 0
	switch {
	case in.MoveX >= push && st.held.MoveX < push:
		dx = 1
	case in.MoveX <= -push && st.held.MoveX > -push:
		dx = -1
	case in.MoveY >= push && st.held.MoveY < push:
		dy = -1
	case in.MoveY <= -push && st.held.MoveY > -push:
		dy = 1
	}
	confirm := (in.Attack && !st.held.Attack) || (in.Jump && !st.held.Jump)
	back := (in.Dodge && !st.held.Dodge) || (pause && !st.heldPause)
	st.held, st.heldPause = in, pause
	switch {
	case back:
		if p.back != nil {
			p.back()
		}
	case len(p.items) == 0:
	case confirm:
		if it := p.items[st.cursor]; !it.off && it.act != nil {
			it.act(0)
		}
	case dx != 0 && p.items[st.cursor].value != "":
		if it := p.items[st.cursor]; !it.off && it.act != nil {
			it.act(dx)
		}
	case dx != 0 || dy != 0:
		st.cursor = nearest(rects, st.cursor, dx, dy)
		// A tab shows as soon as the cursor reaches it.
		if it := p.items[st.cursor]; it.tab && it.act != nil {
			it.act(0)
		}
	}
}

// nearest returns the item whose box lies nearest from item i in the direction dx, dy, or i when none does.
func nearest(rects []rect, i, dx, dy int) int {
	from := rects[i]
	fx, fy := from.x+from.w/2, from.y+from.h/2
	best, bestD := i, float32(math.MaxFloat32)
	for j, r := range rects {
		if j == i {
			continue
		}
		cx, cy := r.x+r.w/2, r.y+r.h/2
		along := (cx-fx)*float32(dx) + (cy-fy)*float32(dy)
		if along <= 1 {
			continue
		}
		across := abs((cx-fx)*float32(dy) + (cy-fy)*float32(dx))
		if d := along + 2*across; d < bestD {
			best, bestD = j, d
		}
	}
	return best
}

// tapMenu acts on a tap at pt in interface points: a button acts, and an option steps toward the end of it tapped.
func (a *app) tapMenu(pt core.Point) {
	s := a.top()
	p := s.page(a)
	for i, r := range a.menuLayout(p, a.ui) {
		if !r.has(pt) {
			continue
		}
		was := s.state().cursor
		s.state().cursor = i
		it := p.items[i]
		if it.off || it.act == nil || it.twoTap && was != i {
			return
		}
		switch {
		case it.value == "":
			it.act(0)
		case float32(pt.X) < r.x+r.w/3:
			it.act(-1)
		default:
			it.act(1)
		}
		return
	}
}

// menuColumn returns the box of a page's text and items in an interface of size, and the box of its side panel when it has one.
func (a *app) menuColumn(p page, size core.Size) (col, side rect, hasSide bool) {
	uw, uh := float32(size.Width), float32(size.Height)
	w := min(float32(menuWidth), uw-2*margin)
	if p.top {
		w = min(620, w)
	}
	hasSide = p.side != nil && a.detail() && uw >= w+sideWidth+3*margin
	x := (uw - w) / 2
	if hasSide {
		x = (uw - w - sideWidth - margin) / 2
		side = rect{x + w + margin, margin * 2, sideWidth, uh - margin*4}
	}
	return rect{x, 0, w, uh}, side, hasSide
}

// menuLayout returns the box of each item of p in an interface of size: the tabs in a row under the title and lines, then the items one to a row or two to a row when paired, the column centered on the screen or along its top.
func (a *app) menuLayout(p page, size core.Size) []rect {
	if p.layout != nil {
		return p.layout(size)
	}
	col, _, _ := a.menuColumn(p, size)
	y := a.menuTop(p, size)
	y += a.headHeight(p, col.w)
	rects := make([]rect, len(p.items))
	var tabs []int
	for i, it := range p.items {
		if it.tab {
			tabs = append(tabs, i)
		}
	}
	if len(tabs) > 0 {
		tw := (col.w - float32(len(tabs)-1)*rowGap) / float32(len(tabs))
		for k, i := range tabs {
			rects[i] = rect{col.x + float32(k)*(tw+rowGap), y, tw, rowH}
		}
		y += rowH + rowGap*3
	}
	for i := 0; i < len(p.items); i++ {
		it := p.items[i]
		if it.tab {
			continue
		}
		h := float32(rowH)
		if it.note != "" {
			h += 36
		}
		if it.pair && i+1 < len(p.items) && p.items[i+1].pair {
			hw := (col.w - rowGap) / 2
			rects[i] = rect{col.x, y, hw, h}
			rects[i+1] = rect{col.x + hw + rowGap, y, hw, h}
			i++
		} else {
			rects[i] = rect{col.x, y, col.w, h}
		}
		y += h + rowGap
	}
	return rects
}

// headHeight returns how tall a page's title and lines stand above its items in a column w wide.
func (a *app) headHeight(p page, w float32) float32 {
	h := float32(0)
	if p.emblem {
		h += emblemSize + emblemGap
	}
	if p.title != "" {
		h += 96
	}
	h += float32(len(p.lines)) * 42
	if len(p.lines) > 0 {
		h += 24
	}
	return h
}

// menuHeight returns how tall a page stands.
func (a *app) menuHeight(p page, w float32) float32 {
	h := a.headHeight(p, w)
	tabs := false
	for i := 0; i < len(p.items); i++ {
		it := p.items[i]
		if it.tab {
			tabs = true
			continue
		}
		rh := float32(rowH)
		if it.note != "" {
			rh += 36
		}
		h += rh + rowGap
		if it.pair && i+1 < len(p.items) && p.items[i+1].pair {
			i++
		}
	}
	if tabs {
		h += rowH + rowGap*3
	}
	return h
}

// menuTop returns where a page starts: centered on the screen, or near its top.
func (a *app) menuTop(p page, size core.Size) float32 {
	col, _, _ := a.menuColumn(p, size)
	if p.top {
		// Below the pause button, which stands in the middle of the top.
		return 136
	}
	return max(margin/2, (float32(size.Height)-a.menuHeight(p, col.w))/2)
}

// drawMenu draws the top screen over what shows under it, in an interface of size.
func (a *app) drawMenu(d *core.Drawing, s menuScreen, size core.Size) {
	p := s.page(a)
	st := s.state()
	uw, uh := float32(size.Width), float32(size.Height)
	switch {
	case p.solid || a.solid():
		drawBackdrop(d, uw, uh)
	case !p.top:
		d.SetFillColor(colDim).FillRect(0, 0, uw, uh)
	}
	if p.draw != nil {
		p.draw(d, size, a.menuLayout(p, size), st.cursor)
		return
	}
	col, side, hasSide := a.menuColumn(p, size)
	y := a.menuTop(p, size)
	if p.top {
		// The editor's column sits on a card of its own, so the controls around it stay in view.
		h := a.menuHeight(p, col.w)
		d.SetFillColor(colDim).BeginPath().RoundRect(col.x-24, y-24, col.w+48, h+24, 16).Fill()
	}
	text := colCloak
	if p.ledger != "" {
		text = colInk
		drawLedger(d, p, col, y, a.menuHeight(p, col.w))
	}
	if p.emblem {
		drawEmblem(d, col, y)
		y += emblemSize + emblemGap
	}
	d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter)
	if p.title != "" {
		c := text
		if p.ledger != "" {
			// The title stands on the ledger's ribbon.
			c = colCloak
		}
		d.SetFillColor(c).FillText(p.title, col.x+col.w/2, y+44, titleFont)
		y += 96
	}
	for _, l := range p.lines {
		d.SetFillColor(text).FillText(l, col.x+col.w/2, y+21, smallFont)
		y += 42
	}
	rects := a.menuLayout(p, size)
	for i, it := range p.items {
		drawItem(d, it, rects[i], i == st.cursor)
	}
	if hasSide {
		kit.panel(d, "panel", side.x, side.y, side.w, side.h)
		p.side(d, side)
	}
	if a.detail() && !p.top {
		d.SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(tr("menu.hint"), uw/2, uh-36, smallFont)
	}
}

// drawItem draws one item in its box r: raised and outlined in the scarf color under the cursor, a tab filled while shown, an option's value at its right between arrows.
func drawItem(d *core.Drawing, it item, r rect, on bool) {
	lift := lifted(on)
	text := colInk
	if it.off {
		text = colScarf
	}
	kit.panel(d, buttonArt(on, it.on, it.off), r.x, r.y-lift, r.w, r.h)
	cy := r.y + rowH/2 - lift
	d.SetTextBaseline(core.BaselineMiddle).SetFillColor(text)
	if it.value == "" {
		d.SetTextAlign(core.TextAlignCenter).FillText(it.label, r.x+r.w/2, cy, titleFont)
	} else {
		d.SetTextAlign(core.TextAlignStart).FillText(it.label, r.x+32, cy, titleFont)
		d.SetTextAlign(core.TextAlignCenter)
		vx := r.x + r.w - 190
		d.FillText(it.value, vx, cy, titleFont)
		d.SetFillColor(colScarf)
		d.FillText("‹", vx-150, cy, titleFont)
		d.FillText("›", vx+150, cy, titleFont)
	}
	if it.note != "" {
		d.SetFillColor(colScarf).SetTextAlign(core.TextAlignCenter)
		if it.value != "" {
			d.SetTextAlign(core.TextAlignStart)
			d.FillText(it.note, r.x+32, cy+rowH/2+4, smallFont)
		} else {
			d.FillText(it.note, r.x+r.w/2, cy+rowH/2+4, smallFont)
		}
	}
}

// ledgerPad is how far the results' ledger stands out around its column, in interface points, and ledgerTop how far above it its ribbon rises.
const (
	ledgerPad = 40
	ledgerTop = 16
)

// drawLedger draws the results' ledger behind the column col of p, whose page starts at top and stands h tall, stamped at its lower right.
func drawLedger(d *core.Drawing, p page, col rect, top, h float32) {
	x, y, w := col.x-ledgerPad, top-ledgerTop, col.w+2*ledgerPad
	lh := h + ledgerTop + ledgerPad
	kit.boxed(d, partResults, "ledger", x, y, w, lh)
	d.Save()
	// The stamp stands in the top right corner, under the ribbon and clear of the buttons.
	d.Translate(x+w-100, y+150).Rotate(-0.2)
	kit.centered(d, partResults, p.ledger, 0, 0, 0.7)
	if p.lost {
		drawIcon(d, icon{partRoute, "death"}, 10, 0, 64)
	}
	d.Restore()
}

// emblemSize is how tall the title screen's emblem stands, in interface points, and emblemGap the room it leaves under it.
const (
	emblemSize = 220
	emblemGap  = 16
)

// drawEmblem stands the title screen's emblem at the top of the column col, from top down.
func drawEmblem(d *core.Drawing, col rect, top float32) {
	w, h := kit.size(partMenu, "emblem")
	if h == 0 {
		return
	}
	kit.draw(d, partMenu, "emblem", col.x+col.w/2, top, w/2, 0, 2*emblemSize/h, 2*emblemSize/h)
}

// buttonArt names the panel a button is drawn on: lit under the cursor, as a tile owned while a tab shows, and greyed while off.
func buttonArt(cursor, shown, off bool) string {
	switch {
	case cursor:
		return "button-focus"
	case shown:
		return "tile-owned"
	case off:
		return "button-disabled"
	}
	return "button"
}

// drawBackdrop fills the screen with the sky and dunes of the coast, for the screens shown outside a run.
func drawBackdrop(d *core.Drawing, w, h float32) {
	d.SetFillColor(colSky).FillRect(0, 0, w, h)
	drawDunes(d, w, h, 0, h*0.58, 260, colFar)
	drawDunes(d, w, h, 140, h*0.76, 180, colNear)
	d.SetFillColor(colDim).FillRect(0, 0, w, h)
}

// sideText draws lines of text from the top of the side panel r, wrapping long ones, and stops at its bottom.
func sideText(d *core.Drawing, r rect, lines []sideLine) {
	y := r.y + 40
	d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignStart)
	for _, l := range lines {
		font, c := smallFont, colInk
		if l.head {
			font = hudFont
			y += 8
		}
		if l.dim {
			c = colScarf
		}
		for _, w := range wrap(d, l.text, r.w-64, font) {
			if y > r.y+r.h-30 {
				return
			}
			d.SetFillColor(c).FillText(w, r.x+32, y, font)
			y += float32(font.Size) + 12
		}
	}
}

// sideLine is a line of a side panel: a heading, or dimmed text.
type sideLine struct {
	text      string
	head, dim bool
}
