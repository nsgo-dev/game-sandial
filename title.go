package main

import (
	"math"

	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo-game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
)

// titleScreen is the screen the game opens on, over the starting place at dawn where Ilo sleeps against her pack: the logo, and any key or tap begins. Without a saved run that leads straight into the starting place; with one, it offers to continue it or start afresh, beside the settings and on a desktop quitting.
type titleScreen struct {
	menuState
	// begun shows the choices of a saved run; let is that every key has been let go since the prompt showed, so only a new press begins.
	begun bool
	let   bool
}

// logoAtlas names the atlases of the logo under art/ui/logo/frames.
const logoAtlas = "ui-logo"

// Where the title lays out its logo and choices, in interface points: the logo's widest and its share of the screen's width and height, and the gap under it.
const (
	logoWidth  = 758
	logoShareW = 0.5
	logoShareH = 0.4
	logoGap    = 24
)

// promptBlink is how many steps the begin prompt takes to fade out and back.
const promptBlink = 2 * sim.StepRate

func (t *titleScreen) page(a *app) page {
	p := page{clear: !t.begun}
	if !t.begun {
		// The whole screen is one target, so a tap anywhere begins.
		p.items = []item{{act: func(int) { a.beginTitle(t) }}}
		p.layout = func(size core.Size) []rect { return []rect{{0, 0, float32(size.Width), float32(size.Height)}} }
		p.draw = func(d *core.Drawing, size core.Size, _ []rect, _ int) { a.drawTitlePrompt(d, size, t) }
		return p
	}
	p.back = func() { t.begun, t.let = false, false }
	if a.savedNote != "" {
		p.lines = append(p.lines, a.savedNote)
	}
	if r := a.saved; r != nil {
		loc, h := r.Location(), r.Hero()
		p.items = append(p.items,
			item{label: tr("title.continue"), note: tr("title.continue.note", "zone", tx(r.Zone().Name), "room", loc.Room+1, "health", h.Health, "max", h.MaxHealth), act: func(int) { a.leaveTitle(true) }},
			item{label: tr("title.new"), note: tr("title.new.note"), act: func(int) { a.leaveTitle(false) }})
	} else {
		p.items = append(p.items, item{label: tr("title.start"), act: func(int) { a.leaveTitle(false) }})
	}
	p.items = append(p.items, item{label: tr("settings.title"), act: func(int) { a.openScreen(&settingsScreen{}) }})
	if a.canQuit() {
		p.items = append(p.items, item{label: tr("title.quit"), act: func(int) { a.scope.Quit() }})
	}
	p.layout = func(size core.Size) []rect { return a.titleLayout(p, size) }
	p.draw = func(d *core.Drawing, size core.Size, rects []rect, cursor int) {
		d.SetFillColor(colDim).FillRect(0, 0, float32(size.Width), float32(size.Height))
		y := a.drawLogo(d, size, titleBelow(p))
		d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter)
		for _, l := range p.lines {
			d.SetFillColor(colCloak).FillText(l, float32(size.Width)/2, y+21, smallFont)
			y += 42
		}
		for i, it := range p.items {
			drawItem(d, it, rects[i], i == cursor)
		}
	}
	return p
}

// beginTitle acts on the press that begins: it offers a saved run's choices, or goes straight into the starting place.
func (a *app) beginTitle(t *titleScreen) {
	if a.saved != nil || a.savedNote != "" {
		t.begun, t.cursor = true, 0
		// The press that began must not also pick the first choice.
		t.held = sim.Input{Attack: true, Jump: true, Dodge: true}
		t.heldPause = true
		return
	}
	a.leaveTitle(false)
}

// stepTitle begins on any new press while the title's prompt shows: a button, the stick or any key held, once all were let go.
func (a *app) stepTitle(t *titleScreen, in sim.Input, pause bool) {
	pressed := in != (sim.Input{}) || pause
	if a.scope != nil {
		core.Untracked(a.scope, func() bool {
			pressed = pressed || len(core.KeysDown(a.scope)) > 0 || len(core.KeyCodesDown(a.scope)) > 0
			return pressed
		})
	}
	switch {
	case !pressed:
		t.let = true
	case t.let:
		a.beginTitle(t)
	}
}

// stepTitleScene moves the starting place behind the title on by one step: the fire and the keeper play, Ilo sleeps on and the scenery drifts by.
func (a *app) stepTitleScene() {
	a.run.Step(sim.Input{})
	a.hero.step(a.run)
	if a.zone != nil {
		a.zone.step(a.run)
		a.zone.sleep.step(sim.Input{})
		a.zone.drift += a.content.Camera.TitleDrift / sim.StepRate
	}
}

// titleScene reports the title the scene runs behind: at the bottom of the stack, under any screen opened from it.
func (a *app) titleScene() (*titleScreen, bool) {
	if len(a.stack) == 0 {
		return nil, false
	}
	t, ok := a.stack[0].(*titleScreen)
	return t, ok
}

// logoBox returns where the logo stands in an interface of size: centered across the top, as wide as its art at game size, or less on a small screen or to leave below points free under it.
func (a *app) logoBox(size core.Size, below float32) (rect, *atlasTier, sprite.Frame) {
	uw, uh := float32(size.Width), float32(size.Height)
	t := a.logoTier()
	var fr sprite.Frame
	aspect := float32(808) / 1516
	if t != nil {
		if f, ok := t.atlas.Frames["logo.png"]; ok {
			fr = f
			aspect = f.Height / f.Width
		}
	}
	top := uh * 0.06
	w := max(0, min(logoWidth, uw*logoShareW, uh*logoShareH/aspect, (uh-top-logoGap-below)/aspect))
	return rect{(uw - w) / 2, top, w, w * aspect}, t, fr
}

// drawLogo draws the logo across the top of an interface of size and returns how far down it reaches, with the gap under it; without the art it sets the name in text.
func (a *app) drawLogo(d *core.Drawing, size core.Size, below float32) float32 {
	r, t, fr := a.logoBox(size, below)
	if t != nil && fr.Width > 0 {
		k := r.w / fr.Width
		d.DrawImageFrom(t.atlas.Image, fr.X, fr.Y, fr.W, fr.H, r.x+fr.OffsetX*k, r.y+fr.OffsetY*k, fr.W*k, fr.H*k)
	} else {
		d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(tr("game.name"), r.x+r.w/2, r.y+r.h/2, zoneFont)
	}
	return r.y + r.h + logoGap
}

// drawTitlePrompt draws the logo and, fading in and out, what begins: any key, a button or a tap as the device last used asks, and under it why a save cannot be continued.
func (a *app) drawTitlePrompt(d *core.Drawing, size core.Size, t *titleScreen) {
	a.drawLogo(d, size, 0)
	uw, uh := float32(size.Width), float32(size.Height)
	key := "title.begin"
	switch {
	case inputDevice == input.DeviceTouch:
		key = "title.begin.touch"
	case inputDevice.IsGamepad():
		key = "title.begin.pad"
	}
	fade := 0.55 + 0.45*float32(math.Cos(2*math.Pi*float64(t.age)/promptBlink))
	d.Save()
	d.SetAlpha(fade)
	text := tr(key)
	w := d.MeasureText(text, titleFont) + 96
	d.SetFillColor(colDim).BeginPath().RoundRect((uw-w)/2, uh*0.86-40, w, 80, 40).Fill()
	d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
	d.FillText(text, uw/2, uh*0.86, titleFont)
	d.Restore()
	if n := a.savedNote; n != "" {
		w := d.MeasureText(n, smallFont) + 64
		d.SetFillColor(colDim).BeginPath().RoundRect((uw-w)/2, uh*0.86+48, w, 52, 26).Fill()
		d.SetTextBaseline(core.BaselineMiddle).SetTextAlign(core.TextAlignCenter).SetFillColor(colCloak)
		d.FillText(n, uw/2, uh*0.86+74, smallFont)
	}
}

// titleLayout lays a saved run's choices in a column under the logo.
func (a *app) titleLayout(p page, size core.Size) []rect {
	uw := float32(size.Width)
	r, _, _ := a.logoBox(size, titleBelow(p))
	y := r.y + r.h + logoGap + float32(len(p.lines))*42
	w := min(float32(menuWidth), uw-2*margin)
	rects := make([]rect, len(p.items))
	for i, it := range p.items {
		h := float32(rowH)
		if it.note != "" {
			h += 36
		}
		rects[i] = rect{(uw - w) / 2, y, w, h}
		y += h + rowGap
	}
	return rects
}

// titleBelow returns how tall the lines and choices of p stand under the logo, with a margin under them.
func titleBelow(p page) float32 {
	h := float32(len(p.lines))*42 + margin/2
	for _, it := range p.items {
		h += rowH + rowGap
		if it.note != "" {
			h += 36
		}
	}
	return h
}

// logoTier returns the logo's tier sharp enough for the interface as last drawn, or nil without the art.
func (a *app) logoTier() *atlasTier {
	if len(a.logo) == 0 {
		return nil
	}
	return &a.logo[min(kit.face, len(a.logo)-1)]
}

// canQuit reports whether the title offers to quit: on a desktop, where an app has no other way the player expects.
func (a *app) canQuit() bool {
	if a.scope == nil {
		return false
	}
	switch core.Untracked(a.scope, a.env.OS) {
	case core.OSMacOS, core.OSWindows, core.OSLinux:
		return true
	}
	return false
}

// openTitle shows the title over the starting place at dawn, Ilo asleep against her pack, reading the saved run afresh.
func (a *app) openTitle() {
	a.stack = nil
	a.offerResume()
	u := a.profile.Unlocks(a.content)
	// The title always shows the starting place, even before the first run, which opens with the tutorial instead.
	u.Tutorial = false
	a.newRun(u)
	if a.zone != nil {
		a.zone.sleep = sleep{asleep: true}
	}
	a.openScreen(&titleScreen{})
}

// leaveTitle continues the saved run, or starts afresh where Ilo wakes: a saved run given up is deleted and its results show first. A run begun straight from the title wakes her at once, the press that began having been the one to wake her.
func (a *app) leaveTitle(resume bool) {
	a.closeScreen()
	saved := a.saved
	a.saved, a.savedNote = nil, ""
	if resume && saved != nil {
		a.run = saved
		a.hero.reset()
		a.fx.reset()
		return
	}
	// A new run writes its save on leaving its first room, so the run given up is deleted now.
	_ = a.saves.Delete(runSlot)
	if saved != nil {
		a.openScreen(a.bringBack(saved, outcomeGaveUp))
		return
	}
	a.goHome()
	if a.zone != nil && a.zone.sleep.asleep {
		a.zone.sleep = sleep{waking: 1}
	}
}
