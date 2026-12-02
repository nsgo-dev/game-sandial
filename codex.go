package main

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The codex's tabs, in the order they stand.
const (
	codexEnemies = iota
	codexBossMoves
	codexRelics
	codexTabs
)

// The codex lays its entries out codexCols by codexRows to a page.
const (
	codexCols    = 4
	codexRows    = 3
	codexPerPage = codexCols * codexRows
)

// The items of the codex screen before its entries: the tabs, then turning the page back and on, then going back.
const (
	codexPrev = codexTabs + iota
	codexNext
	codexBack
	codexFirst
)

// codexScreen is the salvager's codex as an open notebook: on its left page a tab of the enemies met, the boss moves seen or the relics found, a page of entries, unknown until seen, and the turns of the page; on its right page the entry picked.
type codexScreen struct {
	menuState
	tab, sheet int
	// sel is the entry the right page shows, by its place in the tab.
	sel int
}

// newCodex opens the codex on its first entry.
func newCodex() *codexScreen {
	return &codexScreen{menuState: menuState{cursor: codexFirst}}
}

// codexEntry is one entry of the codex: its name, the boss a boss move belongs to, and whether it has been seen.
type codexEntry struct {
	name, sub string
	known     bool
	// unknown says what is not yet seen of it, and detail what the right page says once it is.
	unknown string
	detail  func() []sideLine
}

// codexEntries returns the entries of tab, every one of the content whether seen or not, in the order of its table.
func codexEntries(c *content.Content, cx *sim.Codex, tab int) []codexEntry {
	var out []codexEntry
	switch tab {
	case codexEnemies:
		for i := range c.Enemies {
			e := &c.Enemies[i]
			if e.Enhanced {
				continue
			}
			out = append(out, codexEntry{name: tx(e.Name), known: cx.Has(sim.CodexEnemy, e.ID), unknown: tr("codex.unknown.enemy"), detail: func() []sideLine {
				var lines []sideLine
				for _, mv := range e.Moves() {
					if m := c.Move(e.ID + "/" + mv); m != nil {
						lines = append(lines, sideLine{text: tr("codex.move", "move", tx(m.Name), "tip", tx(m.Tip))})
					}
				}
				return lines
			}})
		}
	case codexBossMoves:
		for i := range c.Bosses {
			b := &c.Bosses[i]
			for _, mv := range b.Moves() {
				m := c.Move(b.ID + "/" + mv)
				if m == nil {
					continue
				}
				out = append(out, codexEntry{name: tx(m.Name), sub: tx(b.Name), known: cx.Has(sim.CodexBossMove, m.Source()), unknown: tr("codex.unknown.bossMove"), detail: func() []sideLine {
					lines := []sideLine{{text: tx(m.Tip)}}
					if n := echoMoveTier(c, b, mv); n > 0 {
						lines = append(lines, sideLine{text: tr("codex.echo", "tier", n), dim: true})
					}
					return lines
				}})
			}
		}
	case codexRelics:
		for i := range c.Relics {
			r := &c.Relics[i]
			out = append(out, codexEntry{name: tx(r.Name), known: cx.Has(sim.CodexRelic, r.ID), unknown: tr("codex.unknown.relic"), detail: func() []sideLine {
				return []sideLine{{text: describe(r)}}
			}})
		}
	}
	return out
}

// echoMoveTier returns the echo tier from which boss b uses move, or 0 when it uses it at every tier.
func echoMoveTier(c *content.Content, b *content.Boss, move string) int {
	for _, p := range [][]string{b.Pattern, b.NoonPattern, b.DuskPattern} {
		for _, m := range p {
			if m == move {
				return 0
			}
		}
	}
	for i, t := range c.Tiers {
		if t.BossMoves {
			return i + 1
		}
	}
	return 0
}

// sheets returns how many pages n entries fill.
func sheets(n int) int { return max(1, (n+codexPerPage-1)/codexPerPage) }

func (s *codexScreen) page(a *app) page {
	entries := codexEntries(a.content, &a.profile.Codex, s.tab)
	s.sheet = min(max(s.sheet, 0), sheets(len(entries))-1)
	from := s.sheet * codexPerPage
	shown := entries[from:min(from+codexPerPage, len(entries))]
	if i := s.cursor - codexFirst; i >= 0 && i < len(shown) {
		s.sel = from + i
	}
	s.sel = min(max(s.sel, 0), len(entries)-1)

	p := page{title: tr("codex.title"), back: a.closeScreen, solid: true}
	for i, key := range []string{"codex.enemies", "codex.bossMoves", "codex.relics"} {
		p.items = append(p.items, item{label: tr(key), tab: true, on: s.tab == i, act: func(int) {
			if s.tab != i {
				s.tab, s.sheet, s.sel = i, 0, 0
			}
		}})
	}
	turn := func(by int) func(int) {
		return func(int) {
			s.sheet += by
			s.sel = s.sheet * codexPerPage
		}
	}
	p.items = append(p.items,
		item{label: tr("codex.prev"), off: s.sheet == 0, act: turn(-1)},
		item{label: tr("codex.next"), off: s.sheet == sheets(len(entries))-1, act: turn(1)},
		item{label: tr("menu.back"), act: func(int) { a.closeScreen() }})
	for _, e := range shown {
		p.items = append(p.items, item{label: e.name})
	}
	known := 0
	for _, e := range entries {
		if e.known {
			known++
		}
	}
	p.lines = []string{tr("codex.count", "count", known, "total", len(entries)), tr("codex.page", "page", s.sheet+1, "pages", sheets(len(entries)))}
	p.layout = func(size core.Size) []rect {
		l := codexLayout(size)
		rects := append([]rect{}, l.tabs[:]...)
		rects = append(rects, l.prev, l.next, l.back)
		return append(rects, l.cells[:len(shown)]...)
	}
	p.draw = func(d *core.Drawing, size core.Size, rects []rect, cursor int) {
		drawCodex(d, size, p, rects, cursor, shown, entries[s.sel])
	}
	return p
}

// codexBox is where the codex screen puts its parts in an interface: the notebook and its two pages, the title, the tabs, the entries, the turns of the page and where the page count stands between them, the entry picked on the right page with its icon, and going back at its foot. The notebook art of art/ui/codex replaces the notebook and the entries' frames where they stand.
type codexBox struct {
	book, left, right, title rect
	tabs                     [codexTabs]rect
	cells                    [codexPerPage]rect
	prev, next, count        rect
	icon, detail, back       rect
}

// codexLayout lays the codex out as an open notebook 1200 by 750 points, the size of its art, in the middle of an interface of size.
func codexLayout(size core.Size) codexBox {
	vw, vh := float32(size.Width), float32(size.Height)
	var l codexBox
	bw, bh := min(float32(1200), vw-2*margin), min(float32(750), vh-margin)
	l.book = rect{(vw - bw) / 2, (vh - bh) / 2, bw, bh}
	const pad, spine = 36, 40
	pw := (bw - 2*pad - spine) / 2
	l.left = rect{l.book.x + pad, l.book.y + pad, pw, bh - 2*pad}
	l.right = rect{l.left.x + pw + spine, l.left.y, pw, l.left.h}

	const tabH, gap, navH = rowH, 14, rowH
	l.title = rect{l.left.x, l.left.y, pw, 56}
	tw := (pw - (codexTabs-1)*gap) / codexTabs
	y := l.title.y + l.title.h
	for i := range l.tabs {
		l.tabs[i] = rect{l.left.x + float32(i)*(tw+gap), y, tw, tabH}
	}
	y += tabH + 2*gap
	nav := l.left.y + l.left.h - navH
	cw := (pw - (codexCols-1)*gap) / codexCols
	ch := min(cw, (nav-gap-y-(codexRows-1)*gap)/codexRows)
	for i := range l.cells {
		l.cells[i] = rect{l.left.x + float32(i%codexCols)*(cw+gap), y + float32(i/codexCols)*(ch+gap), cw, ch}
	}
	l.prev = rect{l.left.x, nav, 120, navH}
	l.next = rect{l.left.x + pw - 120, nav, 120, navH}
	l.count = rect{l.prev.x + l.prev.w, nav, l.next.x - l.prev.x - l.prev.w, navH}

	const icon = 140
	l.icon = rect{l.right.x + (pw-icon)/2, l.right.y + 12, icon, icon}
	l.back = rect{l.right.x + pw - 240, nav, 240, navH}
	l.detail = rect{l.right.x, l.icon.y + icon + 8, pw, nav - gap - l.icon.y - icon - 8}
	return l
}

// drawCodex draws the codex screen in code-drawn placeholders: the notebook, the title and record count, the tabs, the entries shown, the page count between its turns, and the entry picked.
func drawCodex(d *core.Drawing, size core.Size, p page, rects []rect, cursor int, shown []codexEntry, picked codexEntry) {
	l := codexLayout(size)
	drawBackdrop(d, float32(size.Width), float32(size.Height))
	d.SetFillColor(colRust).SetStrokeColor(colInk).SetLineWidth(outline * 1.5)
	d.BeginPath().RoundRect(l.book.x, l.book.y, l.book.w, l.book.h, 20).Fill().Stroke()
	for _, pg := range []rect{l.left, l.right} {
		d.SetFillColor(colCloak).BeginPath().RoundRect(pg.x-12, pg.y-12, pg.w+24, pg.h+24, 8).Fill().Stroke()
	}
	d.SetFillColor(colInk).FillRect(l.left.x+l.left.w+16, l.book.y+12, l.right.x-l.left.x-l.left.w-32, l.book.h-24)

	d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignStart).SetFillColor(colInk)
	d.FillText(p.title, l.title.x, l.title.y+l.title.h/2, titleFont)
	d.SetTextAlign(core.TextAlignEnd).SetFillColor(colScarf)
	d.FillText(p.lines[0], l.title.x+l.title.w, l.title.y+l.title.h/2, smallFont)

	for i := range codexFirst {
		it := p.items[i]
		label := it.label
		if i < codexTabs {
			// A tab's name may be longer than a button's, so it shrinks to fit its narrow box.
			it.label = ""
		}
		drawItem(d, it, rects[i], cursor == i)
		if i < codexTabs {
			r := rects[i]
			c := colInk
			if it.off {
				c = colScarf
			}
			d.SetTextAlign(core.TextAlignCenter).SetFillColor(c)
			d.FillText(label, r.x+r.w/2, r.y+r.h/2-lifted(cursor == i), fitFont(d, label, r.w-20, hudFont))
		}
	}
	d.SetTextAlign(core.TextAlignCenter).SetFillColor(colInk)
	d.FillText(p.lines[1], l.count.x+l.count.w/2, l.count.y+l.count.h/2, hudFont)

	for i, e := range shown {
		drawCodexCell(d, rects[codexFirst+i], e, cursor == codexFirst+i)
	}

	// The right page: the icon's place, the name, the boss a move belongs to, and what the entry says or that it is unknown.
	ic := l.icon
	d.SetFillColor(colSalt).SetStrokeColor(colInk).SetLineWidth(outline * 1.5)
	d.BeginPath().Ellipse(ic.x+ic.w/2, ic.y+ic.h/2, ic.w/2, ic.h/2).Fill().Stroke()
	d.SetTextAlign(core.TextAlignCenter)
	if !picked.known {
		d.SetFillColor(colScarf).FillText("?", ic.x+ic.w/2, ic.y+ic.h/2, zoneFont)
		d.FillText(tr("codex.unknown"), l.detail.x+l.detail.w/2, l.detail.y+28, titleFont)
		sideText(d, rect{l.detail.x, l.detail.y + 40, l.detail.w, l.detail.h - 40}, []sideLine{{text: picked.unknown, dim: true}})
		return
	}
	d.SetFillColor(colInk).FillText(string([]rune(picked.name)[:1]), ic.x+ic.w/2, ic.y+ic.h/2, zoneFont)
	d.FillText(picked.name, l.detail.x+l.detail.w/2, l.detail.y+28, fitFont(d, picked.name, l.detail.w-24, titleFont))
	lines := picked.detail()
	if picked.sub != "" {
		lines = append([]sideLine{{text: picked.sub, head: true}}, lines...)
	}
	sideText(d, rect{l.detail.x, l.detail.y + 40, l.detail.w, l.detail.h - 40}, lines)
}

// drawCodexCell draws one entry of the left page in its box r: its name, and a boss move's boss under it, pinned at the corner once seen; a question mark while unknown; raised and outlined under the cursor.
func drawCodexCell(d *core.Drawing, r rect, e codexEntry, on bool) {
	lift := lifted(on)
	line, fill := colInk, colSalt
	if !e.known {
		fill = colSky
	}
	if on {
		line = colScarf
	}
	d.SetFillColor(fill).SetStrokeColor(line).SetLineWidth(outline * 1.5)
	if on {
		d.SetLineWidth(outline * 3)
	}
	y := r.y - lift
	d.BeginPath().RoundRect(r.x, y, r.w, r.h, 8).Fill().Stroke()
	d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter)
	if !e.known {
		d.SetFillColor(colScarf).FillText("?", r.x+r.w/2, y+r.h/2, titleFont)
		return
	}
	d.SetFillColor(colRust).BeginPath().MoveTo(r.x, y).LineTo(r.x+28, y).LineTo(r.x, y+28).ClosePath().Fill()
	names := []string{e.name, e.sub}
	if e.sub == "" {
		names = wrap(d, e.name, r.w-16, smallFont)
		names = names[:min(len(names), 2)]
	}
	top := y + r.h/2 - float32(len(names)-1)*17
	for k, n := range names {
		c := colInk
		if k > 0 && e.sub != "" {
			c = colScarf
		}
		d.SetFillColor(c).FillText(n, r.x+r.w/2, top+float32(k)*34, fitFont(d, n, r.w-12, smallFont))
	}
}

// noteCodex keeps in the profile what the run has seen for the codex as soon as it sees it, so a run quit midway loses none of it.
func (a *app) noteCodex() {
	cx := a.run.Codex()
	if n := cx.Len(); a.codexRun != a.run || n != a.codexSeen {
		a.codexRun, a.codexSeen = a.run, n
		if a.profile.Codex.Merge(cx) {
			a.keepProfile()
		}
	}
}

// codexTotal counts the entries of every tab of the codex.
func codexTotal(c *content.Content) int {
	n := len(c.Relics)
	for i := range c.Enemies {
		if !c.Enemies[i].Enhanced {
			n++
		}
	}
	for i := range c.Bosses {
		for _, mv := range c.Bosses[i].Moves() {
			if c.Move(c.Bosses[i].ID+"/"+mv) != nil {
				n++
			}
		}
	}
	return n
}
