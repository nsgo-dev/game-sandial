package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/sim"
)

// The placeholder art is drawn by code in the clean-line style docs/art-assets.md sets: neutral flat fills inside one outline width, so the time-of-day palette can tint it later.
const outline float32 = 4

var (
	colInk     = core.RGB(0x14161c)
	colSky     = core.RGB(0xd8d4c8)
	colFar     = core.RGB(0xbdb6a6)
	colNear    = core.RGB(0xa39b8a)
	colGround  = core.RGB(0x8d8474)
	colLedge   = core.RGB(0xb4a58a)
	colDoor    = core.RGB(0x3a3d46)
	colCloak   = core.RGB(0xe9e4d6)
	colScarf   = core.RGB(0x6f7686)
	colHealth  = core.RGB(0xb5543c)
	colWood    = core.RGB(0x9a7b58)
	colSack    = core.RGB(0xcdbf9f)
	colSteel   = core.RGB(0xc9ccd2)
	colRust    = core.RGB(0x9c6a4a)
	colShell   = core.RGB(0x7f858f)
	colFlea    = core.RGB(0xb9a37e)
	colFeather = core.RGB(0x5f5a55)
	colRay     = core.RGB(0x8a8f7c)
	colBell    = core.RGB(0xb08d57)
	colTower   = core.RGB(0xcfc6b2)
	// colSignal is the unified attack signal: the outline of an attacker winding up and the hatching of its danger zone; colFlash is the flash that starts it.
	colSignal = core.RGB(0xd2462e)
	colFlash  = core.RGB(0xfff6dc)
)

// signalFlash is how many steps the outline flashes at the start of a windup.
const signalFlash = 6

// camera returns the top left of the view of size onto run: following the hero, kept inside the room, and centered on a room smaller than the view.
func camera(run *sim.Run, size core.Size) (x, y float32) {
	vw, vh := float32(size.Width), float32(size.Height)
	rw, rh := run.Size()
	cx, cy := run.Hero().Box.Center()
	axis := func(center, view, room float32) float32 {
		if room <= view {
			return (room - view) / 2
		}
		return max(0, min(center-view/2, room-view))
	}
	return axis(cx, vw, rw), axis(cy, vh, rh)
}

// drawRun draws run on the virtual canvas of size, grading the world by g and leaving the HUD over it as painted.
func drawRun(d *core.Drawing, run *sim.Run, size core.Size, g grade) {
	vw, vh := float32(size.Width), float32(size.Height)
	camX, camY := camera(run, size)

	d.SetFillColor(g.of(colSky)).FillRect(0, 0, vw, vh)
	// In a room taller than the view the dunes sink below the view as the camera climbs, at their own depth.
	_, rh := run.Size()
	climb := max(0, rh-vh) - max(0, camY)
	drawDunes(d, vw, vh, camX*0.2, vh*0.55+climb*0.6, 260, g.of(colFar), g)
	drawDunes(d, vw, vh, camX*0.5, vh*0.72+climb*0.9, 180, g.of(colNear), g)

	d.Save()
	d.Translate(-camX, -camY)
	drawTiles(d, run, camX, camY, vw, vh, g)
	drawTerrain(d, run, g)
	drawCanyon(d, run, g)
	drawForest(d, run, g)
	drawRopes(d, run, g)
	drawExit(d, run.Exit(), run.ExitOpen(), g)
	switch run.Location().Kind {
	case sim.RoomCamp:
		drawCampfire(d, run, g)
	case sim.RoomChest:
		drawChestProp(d, run, g)
	case sim.RoomEvent:
		drawEventProp(d, run, g)
	}
	drawQuicksand(d, run, g)
	drawSandstorms(d, run, g)
	signals := run.Signals()
	boss, fighting := run.Boss()
	if fighting {
		switch boss.Behavior {
		case content.BossSurveyor:
			drawTripod(d, boss, signalOf(signals, boss.Emitter), signalOf(signals, boss.Foot), g)
		case content.BossFloodgate:
			drawGateFrame(d, boss, signals, g)
		case content.BossCanopy:
			drawTrunk(d, boss, signalOf(signals, boss.Foot), g)
		case content.BossSundial:
			drawSundial(d, run, boss, signalOf(signals, boss.Emitter), g)
		default:
			drawTower(d, boss, signalOf(signals, boss.Emitter), g)
		}
	}
	for _, sg := range signals {
		switch {
		case !fighting:
		case stopZone(sg):
			drawStopSignal(d, sg, g)
			continue
		case sg.Attacker == boss.Emitter && boss.Behavior == content.BossSurveyor:
			drawSighting(d, boss, sg, g)
		case sg.Attacker == boss.Emitter, sg.Attacker == boss.Foot, boss.Behavior == content.BossFloodgate && slices.Contains(boss.Arms[:], sg.Attacker):
			drawShadow(d, sg, g)
		}
		drawDangerZone(d, sg, g)
	}
	for _, dm := range run.Dummies() {
		drawDummy(d, dm, signalOf(signals, dm.Box), g)
	}
	for _, e := range run.Enemies() {
		drawEnemy(d, e, signalOf(signals, e.Box), g)
		drawStatuses(d, e, g)
	}
	drawFogs(d, run, g)
	for _, a := range run.Afterimages() {
		drawAfterimage(d, a, run.Weapon(), g)
	}
	drawHero(d, run.Hero(), run.Weapon(), g)
	drawHeld(d, run.Hero(), g)
	drawGrip(d, run, g)
	for _, b := range run.Blades() {
		drawBlade(d, b, g)
	}
	for _, a := range run.Arrows() {
		drawArrow(d, a, g)
	}
	for _, sw := range run.Shockwaves() {
		drawShockwave(d, sw, g)
	}
	for _, hk := range run.Hooks() {
		drawHook(d, hk, g)
	}
	for _, h := range run.Hazards() {
		drawHazard(d, h, g)
	}
	d.Restore()
	drawGripPrompt(d, run.Hero(), camX, camY)
	drawHealth(d, run.Hero())
	drawSkill(d, run.Hero(), run.Weapon())
	drawShells(d, run.Hero())
	drawTags(d, run.Tags(), run.Content().Sets)
	drawRoute(d, run, vw)
	drawParts(d, run.Parts(), vw)
	drawNotice(d, run, vw, vh)
	drawZoneCard(d, run, vw, vh)
	if fighting && !boss.Beaten {
		drawBossHealth(d, boss, vw)
	}
	if ch, ok := run.Choice(); ok {
		drawChoice(d, ch, run.Content().Tags, vw, vh)
	}
	if s, ok := run.Shop(); ok {
		drawShop(d, s, run.Parts(), run.Content().Tags, vw, vh)
	}
}

// hudFont is the font of the HUD's text.
var hudFont = core.Font{Size: 32, Weight: core.FontWeightSemibold, Language: "zh-CN"}

// drawRoute draws the zone, the hero's place on the route and the wave of a combat room in the top right corner.
func drawRoute(d *core.Drawing, run *sim.Run, vw float32) {
	loc := run.Location()
	text := fmt.Sprintf("%s  %d/%d", run.Zone().Name, loc.Room+1, loc.Rooms)
	switch loc.Kind {
	case sim.RoomChest:
		text += "  宝箱"
	case sim.RoomEvent:
		text += "  事件"
	case sim.RoomChallenge:
		text += "  挑战"
	}
	if w, n := run.Wave(); n > 0 {
		text += fmt.Sprintf("  第 %d/%d 波", w, n)
	}
	d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(text, vw-48, 54, hudFont)
}

// drawNotice draws what a room tells the player across the top of the screen: the camp's hint about the zone's boss, or a challenge room's condition.
func drawNotice(d *core.Drawing, run *sim.Run, vw, vh float32) {
	z := run.Zone()
	var lines []string
	if ch, ok := run.Challenge(); ok {
		switch {
		case ch.Failed:
			lines = []string{"挑战失败"}
		case ch.Kind == sim.ChallengeTimeLimit:
			lines = []string{fmt.Sprintf("限时挑战  %.1f 秒", float64(ch.Left)/float64(sim.StepRate))}
		case ch.Kind == sim.ChallengeNoDamage:
			lines = []string{"无伤挑战：不受伤害击败全部敌人"}
		}
	} else {
		switch {
		case placeholderBoss(run):
			name := z.Boss
			if b := run.Content().Boss(z.Boss); b != nil {
				name = b.Name
			}
			lines = []string{name + "还没有到来", "出口已经打开"}
		case run.Location().Kind == sim.RoomCamp:
			name := z.Boss
			if b := run.Content().Boss(z.Boss); b != nil {
				name = b.Name
			}
			lines = []string{"营地：生命已回复", "下一个 Boss：" + name, z.BossHint}
		default:
			return
		}
	}
	const lineH = 48
	w := float32(0)
	for _, l := range lines {
		w = max(w, d.MeasureText(l, hudFont))
	}
	w += 64
	h := float32(len(lines))*lineH + 32
	x, y := (vw-w)/2, vh*0.16
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().Rect(x, y, w, h).Fill().Stroke()
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	for i, l := range lines {
		d.FillText(l, vw/2, y+16+lineH*(float32(i)+0.5), hudFont)
	}
}

// drawCampfire draws the camp's fire in the middle of the room: crossed logs under an outlined flame.
func drawCampfire(d *core.Drawing, run *sim.Run, g grade) {
	t := float32(run.Room().TileSize)
	rw, _ := run.Size()
	_, row, _ := run.Room().Find(content.GlyphStart)
	x, ground := rw/2, float32(row+1)*t
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colWood)).BeginPath().Rect(x-t*0.7, ground-t*0.25, t*1.4, t*0.25).Fill().Stroke()
	d.SetFillColor(g.of(colHealth)).BeginPath().MoveTo(x-t*0.45, ground-t*0.25).
		QuadTo(x-t*0.5, ground-t, x, ground-t*1.4).QuadTo(x+t*0.5, ground-t, x+t*0.45, ground-t*0.25).
		ClosePath().Fill().Stroke()
}

// drawChestProp draws a placeholder chest in the middle of a chest room.
func drawChestProp(d *core.Drawing, run *sim.Run, g grade) {
	t := float32(run.Room().TileSize)
	rw, _ := run.Size()
	_, row, _ := run.Room().Find(content.GlyphStart)
	x, ground := rw/2, float32(row+1)*t
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colWood)).BeginPath().Rect(x-t*0.75, ground-t*0.9, t*1.5, t*0.9).Fill().Stroke()
	d.SetFillColor(g.of(colBell)).BeginPath().Rect(x-t*0.8, ground-t*1.1, t*1.6, t*0.3).Fill().Stroke()
	d.SetFillColor(g.of(colSteel)).BeginPath().Rect(x-t*0.15, ground-t*0.8, t*0.3, t*0.25).Fill().Stroke()
}

// drawEventProp draws a placeholder weathered stele in the middle of an event room.
func drawEventProp(d *core.Drawing, run *sim.Run, g grade) {
	t := float32(run.Room().TileSize)
	rw, _ := run.Size()
	_, row, _ := run.Room().Find(content.GlyphStart)
	x, ground := rw/2, float32(row+1)*t
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colTower)).BeginPath().
		MoveTo(x-t*0.45, ground).LineTo(x-t*0.35, ground-t*2.1).
		LineTo(x+t*0.2, ground-t*2.3).LineTo(x+t*0.45, ground).ClosePath().Fill().Stroke()
}

// signalOf returns the signal of the attacker at box, if it winds up.
func signalOf(signals []sim.Signal, box physics.Box) *sim.Signal {
	for i := range signals {
		if signals[i].Attacker == box {
			return &signals[i]
		}
	}
	return nil
}

// signalOutline returns the outline color and width of an attacker: ink normally, and the signal color during a windup, flashing at its start.
func signalOutline(sg *sim.Signal, g grade) (core.Color, float32) {
	switch {
	case sg == nil:
		return g.of(colInk), outline
	case sg.Age < signalFlash:
		return g.of(colFlash), outline * 2
	}
	return g.of(colSignal), outline * 1.5
}

// drawDangerZone hatches the ground a strike will land on, darkening as the windup runs out.
func drawDangerZone(d *core.Drawing, sg sim.Signal, g grade) {
	z := sg.Zone
	if z.Empty() {
		return
	}
	const gap = 22
	d.Save()
	d.BeginPath().Rect(z.X, z.Y, z.W, z.H).Clip()
	d.SetAlpha(0.35 + 0.5*float32(sg.Age)/float32(max(sg.Windup, 1)))
	d.SetStrokeColor(g.of(colSignal)).SetLineWidth(outline).BeginPath()
	for x := z.X - z.H; x < z.Right(); x += gap {
		d.MoveTo(x, z.Bottom()).LineTo(x+z.H, z.Y)
	}
	d.Stroke()
	d.BeginPath().Rect(z.X, z.Y, z.W, z.H).Stroke()
	d.Restore()
}

// drawDummy draws a training dummy over its hurtbox: a stake in the ground with a crossbar and a stuffed sack, swaying after a hit and lying toppled while broken.
func drawDummy(d *core.Drawing, dm sim.Dummy, sg *sim.Signal, g grade) {
	b := dm.Box
	line, width := signalOutline(sg, g)
	d.Save()
	defer d.Restore()
	foot := b.X + b.W/2
	d.Translate(foot, b.Bottom())
	switch {
	case dm.Broken:
		d.SetAlpha(0.6)
		d.Rotate(1.45)
	case dm.SinceHit >= 0 && dm.SinceHit < 12:
		// A hit sways it back and forth, fading out.
		d.Rotate(0.18 * float32(12-dm.SinceHit) / 12 * sway(dm.SinceHit))
	}
	w, h := b.W, b.H
	d.SetStrokeColor(line).SetLineWidth(width)
	d.SetFillColor(g.of(colWood)).BeginPath().Rect(-w*0.1, -h, w*0.2, h).Fill().Stroke()
	d.BeginPath().Rect(-w*0.6, -h*0.72, w*1.2, h*0.08).Fill().Stroke()
	fill := g.of(colSack)
	if dm.SinceHit >= 0 && dm.SinceHit < 4 {
		fill = g.of(colFlash)
	}
	d.SetFillColor(fill).BeginPath().RoundRect(-w/2, -h*0.66, w, h*0.42, w*0.25).Fill().Stroke()
	d.BeginPath().Ellipse(0, -h*0.84, w*0.26, w*0.26).Fill().Stroke()
	// Stitches across the sack, drawn as lines in the same weight.
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline).BeginPath().
		MoveTo(-w*0.3, -h*0.45).LineTo(w*0.3, -h*0.45).Stroke()
	if dm.MaxHealth > 0 && !dm.Broken && dm.Health < dm.MaxHealth {
		bw := w * 1.2
		d.SetFillColor(g.of(colCloak)).BeginPath().Rect(-bw/2, -h-24, bw, 10).Fill()
		d.SetFillColor(g.of(colHealth)).FillRect(-bw/2, -h-24, bw*float32(dm.Health)/float32(dm.MaxHealth), 10)
		d.BeginPath().Rect(-bw/2, -h-24, bw, 10).Stroke()
	}
}

// drawEnemy draws an enemy over its hurtbox by its behavior, outlined by the attack signal while it winds up, flashing when hit, with a health bar once hurt.
func drawEnemy(d *core.Drawing, e sim.Enemy, sg *sim.Signal, g grade) {
	b := e.Box
	line, width := signalOutline(sg, g)
	d.Save()
	defer d.Restore()
	cx := b.X + b.W/2
	d.Translate(cx, b.Bottom())
	f := float32(e.Facing)
	w, h := b.W, b.H
	flash := e.SinceHit >= 0 && e.SinceHit < 4
	fill := func(c core.Color) core.Color {
		if flash {
			return g.of(colFlash)
		}
		return c
	}
	drawEnhancedGlow(d, e, g)
	d.SetStrokeColor(line).SetLineWidth(width)
	kind := e.Behavior
	if e.ID == canopyClaw {
		kind = canopyClaw
	}
	switch kind {
	case canopyClaw:
		drawClaw(d, e, w, h, fill, g)
	case content.BossCanopy:
		drawCrown(d, e, w, h, fill, g)
	case content.BossSundial:
		drawSundialHeart(d, e, w, h, fill, g)
	case content.BehaviorLeap:
		// A hunched flea on bent legs.
		d.SetFillColor(fill(g.of(colFlea)))
		d.BeginPath().MoveTo(-w*0.4, -h*0.2).LineTo(-w*0.6, 0).MoveTo(w*0.1, -h*0.2).LineTo(-w*0.1, 0).Stroke()
		d.BeginPath().Ellipse(0, -h*0.55, w/2, h*0.45).Fill().Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(f*w*0.28, -h*0.65, w*0.08, w*0.08).Fill()
	case content.BehaviorGuard:
		// A machine crab: a riveted shell on short legs, its shield plate held on its facing side.
		d.SetFillColor(fill(g.of(colShell))).BeginPath().
			MoveTo(-w/2, -h*0.25).QuadTo(-w/2, -h, 0, -h).QuadTo(w/2, -h, w/2, -h*0.25).ClosePath().Fill().Stroke()
		d.BeginPath()
		for _, x := range []float32{-0.35, -0.12, 0.12, 0.35} {
			d.MoveTo(x*w, -h*0.25).LineTo(x*w*1.2, 0)
		}
		d.Stroke()
		if e.Shielded {
			d.SetFillColor(fill(g.of(colRust))).BeginPath().RoundRect(f*w*0.42-w*0.09, -h*1.05, w*0.18, h*0.9, w*0.05).Fill().Stroke()
		}
	case content.BehaviorDive:
		// A ragged bird, wings swept back while it dives.
		up := float32(-0.6)
		if e.Phase == sim.EnemyAttack {
			up = 0.1
		}
		d.SetFillColor(fill(g.of(colFeather))).BeginPath().
			MoveTo(-f*w*0.1, -h*0.6).LineTo(-f*w*0.75, -h*(0.6-up)).LineTo(f*w*0.2, -h*0.45).ClosePath().Fill().Stroke()
		d.BeginPath().Ellipse(0, -h*0.5, w*0.35, h*0.3).Fill().Stroke()
		d.SetFillColor(g.of(colSack)).BeginPath().
			MoveTo(f*w*0.3, -h*0.6).LineTo(f*w*0.55, -h*0.5).LineTo(f*w*0.3, -h*0.42).ClosePath().Fill().Stroke()
	case content.BossTideBell:
		// A bronze bell with a flared lip and a clapper, swinging while it winds up.
		if sg != nil {
			d.Rotate(0.08 * sway(sg.Age/2))
		}
		d.SetFillColor(fill(g.of(colBell))).BeginPath().
			MoveTo(-w/2, 0).QuadTo(-w*0.42, -h*0.2, -w*0.36, -h*0.6).QuadTo(-w*0.3, -h, 0, -h).
			QuadTo(w*0.3, -h, w*0.36, -h*0.6).QuadTo(w*0.42, -h*0.2, w/2, 0).ClosePath().Fill().Stroke()
		d.BeginPath().MoveTo(-w*0.4, -h*0.22).LineTo(w*0.4, -h*0.22).Stroke()
		d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(0, -h*0.04, w*0.07, w*0.07).Fill()
	case content.BossSurveyor:
		drawSurveyorHead(d, w, h, fill, g)
	case content.BossFloodgate:
		drawGateHead(d, w, h, fill, g)
	case content.BehaviorBurrow:
		if e.Hidden {
			// Under the sand only its bulge shows, rising through the windup.
			rise := float32(6)
			if sg != nil {
				rise += 30 * float32(sg.Age) / float32(max(sg.Windup, 1))
			}
			d.SetFillColor(g.of(colGround)).BeginPath().
				MoveTo(-w*0.7, -h).QuadTo(0, -h-rise*2, w*0.7, -h).ClosePath().Fill().Stroke()
			return
		}
		// A flat ray with a whip tail.
		d.SetFillColor(fill(g.of(colRay))).BeginPath().
			MoveTo(-w/2, -h*0.4).QuadTo(0, -h*1.1, w/2, -h*0.4).QuadTo(0, 0, -w/2, -h*0.4).Fill().Stroke()
		d.BeginPath().MoveTo(-f*w*0.4, -h*0.4).QuadTo(-f*w*0.7, -h*0.1, -f*w*0.9, -h*0.5).Stroke()
	default:
		if !drawSaltEnemy(d, e, sg, fill, g) && !drawCanyonEnemy(d, e, sg, fill, g) && !drawForestEnemy(d, e, sg, fill, g) {
			drawCenterEnemy(d, e, sg, fill, g)
		}
	}
	if e.Hidden && (e.Wall != 0 || e.Behavior == content.BehaviorAmbush) {
		return
	}
	if !e.Boss && e.MaxHealth > 0 && e.Health < e.MaxHealth {
		bw := max(w, 60)
		d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
		d.SetFillColor(g.of(colCloak)).BeginPath().Rect(-bw/2, -h-24, bw, 10).Fill()
		d.SetFillColor(g.of(colHealth)).FillRect(-bw/2, -h-24, bw*float32(e.Health)/float32(e.MaxHealth), 10)
		d.BeginPath().Rect(-bw/2, -h-24, bw, 10).Stroke()
	}
	drawEnhancedMark(d, e, g)
}

// sway is a back-and-forth of period 8 steps.
func sway(age int) float32 {
	switch age % 8 {
	case 0, 1, 2, 3:
		return 1
	}
	return -1
}

// drawSlash draws the knife's swing in front of the hero: a raised blade during the windup, then a crescent over the hitbox, larger for the last hit.
func drawSlash(d *core.Drawing, h sim.Hero, g grade) {
	if h.Phase == sim.PhaseNone {
		return
	}
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	if h.Phase == sim.PhaseWindup {
		d.SetFillColor(g.of(colSteel)).BeginPath().
			MoveTo(cx+f*b.W*0.3, cy).LineTo(cx-f*b.W*0.2, cy-b.H*0.55).LineTo(cx+f*b.W*0.05, cy-b.H*0.6).ClosePath().Fill().Stroke()
		return
	}
	if h.Phase == sim.PhaseRecovery && h.SwingAge > 12 {
		return
	}
	r := b.W/2 + 90
	if h.Hit == 3 {
		r *= 1.25
	}
	if !h.Strike.Empty() {
		r = h.Strike.W
	}
	d.Save()
	if h.Phase == sim.PhaseRecovery {
		d.SetAlpha(0.45)
	}
	d.Translate(cx, cy)
	d.Scale(f, 1)
	// Alternate the sweep up and down so the three hits read apart.
	a0, a1 := float32(-1.0), float32(0.9)
	if h.Hit == 2 {
		a0, a1 = -a1, -a0
	}
	d.SetFillColor(g.of(colSteel)).BeginPath().
		Arc(0, 0, r, a0, a1, false).
		Arc(-r*0.1, 0, r*0.9, a1, a0, true).ClosePath().Fill().Stroke()
	d.Restore()
}

// drawBlade draws the thrown boomerang blade as a spinning two-armed blade, faded when an afterimage threw it.
func drawBlade(d *core.Drawing, bl sim.Blade, g grade) {
	cx, cy := bl.Box.Center()
	s := bl.Box.W / 2
	d.Save()
	if bl.Echo {
		d.SetAlpha(0.55)
	}
	d.Translate(cx, cy)
	d.Rotate(float32(bl.Age) * 0.55)
	d.SetFillColor(g.of(colSteel)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline).BeginPath().
		MoveTo(-s, -s*0.2).QuadTo(0, -s*0.7, s, -s*0.2).LineTo(s*0.2, s*0.25).QuadTo(0, -s*0.05, -s*0.2, s*0.25).ClosePath().Fill().Stroke()
	d.BeginPath().Ellipse(0, 0, s*0.18, s*0.18).Stroke()
	d.Restore()
}

// drawSkill draws the skill's cooldown beside the health bar, a dial that fills as it recharges, full and outlined in the scarf color when ready, and the name of the weapon held beside it.
func drawSkill(d *core.Drawing, h sim.Hero, w *content.Weapon) {
	const x, y, r = 448, 54, 24
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().Ellipse(x, y, r, r).Fill()
	if h.SkillCharge > 0 {
		end := -float32(1.5708) + h.SkillCharge*6.2832
		d.SetFillColor(colScarf).BeginPath().MoveTo(x, y).Arc(x, y, r, -1.5708, end, false).ClosePath().Fill()
	}
	d.BeginPath().Ellipse(x, y, r, r).Stroke()
	if h.SkillReady {
		d.SetStrokeColor(colScarf).BeginPath().Ellipse(x, y, r+8, r+8).Stroke()
	}
	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(w.Name, x+r+20, y, hudFont)
}

// drawHealth draws the health bar in the top left corner.
func drawHealth(d *core.Drawing, h sim.Hero) {
	const x, y, w, ht = 48, 40, 360, 28
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().Rect(x, y, w, ht).Fill()
	if h.MaxHealth > 0 && h.Health > 0 {
		d.SetFillColor(colHealth).FillRect(x, y, w*float32(h.Health)/float32(h.MaxHealth), ht)
	}
	d.BeginPath().Rect(x, y, w, ht).Stroke()
}

// drawPlayback marks a watched recording: a play sign and how far it has played, along the top right.
func drawPlayback(d *core.Drawing, size core.Size, step, total int) {
	const w, ht, top = 360, 12, 48
	x := float32(size.Width) - 48 - w
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(x-56, top-14).LineTo(x-56, top+26).LineTo(x-22, top+6).ClosePath().Fill()
	d.Stroke()
	d.BeginPath().Rect(x, top, w, ht).Fill()
	if total > 0 {
		d.SetFillColor(colSignal).FillRect(x, top, w*float32(min(step, total))/float32(total), ht)
	}
	d.BeginPath().Rect(x, top, w, ht).Stroke()
}

// drawDunes draws a row of outlined dunes across the screen, scrolled by scroll for parallax.
func drawDunes(d *core.Drawing, width, height, scroll, top, radius float32, c core.Color, g grade) {
	span := radius * 2.4
	start := -mod(scroll, span) - span
	d.SetFillColor(c).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath()
	d.MoveTo(start, height+outline)
	for x := start; x < width+span; x += span {
		d.QuadTo(x+span/2, top-radius*0.4, x+span, top)
	}
	d.LineTo(width+span, height+outline).ClosePath()
	d.Fill().Stroke()
}

func mod(a, b float32) float32 {
	r := a - float32(int(a/b))*b
	if r < 0 {
		r += b
	}
	return r
}

// drawTiles draws the room's tiles in view: ground and the ground under water filled, with an outline only along the edges open to the air, and ledges as outlined planks. Salt crust and the water's surface are drawn over them by drawTerrain.
func drawTiles(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32, g grade) {
	room := run.Room()
	rows := room.Rows()
	t := float32(room.TileSize)
	at := func(c, r int) byte {
		if r < 0 || r >= len(rows) || c < 0 || c >= len(rows[r]) {
			return content.GlyphGround
		}
		return rows[r][c]
	}
	c0, c1 := max(int(camX/t)-1, 0), min(int((camX+vw)/t)+1, len(rows[0])-1)
	r0, r1 := max(int(camY/t)-1, 0), min(int((camY+vh)/t)+1, len(rows)-1)

	solid := func(c, r int) bool {
		gl := at(c, r)
		return gl == content.GlyphGround || gl == content.GlyphWater || gl == content.GlyphCrust
	}
	d.SetFillColor(g.of(colGround))
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if gl := at(c, r); gl == content.GlyphGround || gl == content.GlyphWater {
				// Overlap neighbours by a hair so no seam shows between tiles.
				d.FillRect(float32(c)*t, float32(r)*t, t+0.5, t+0.5)
			}
		}
	}
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline).BeginPath()
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if at(c, r) != content.GlyphGround {
				continue
			}
			x, y := float32(c)*t, float32(r)*t
			if !solid(c, r-1) {
				d.MoveTo(x, y).LineTo(x+t, y)
			}
			if !solid(c, r+1) {
				d.MoveTo(x, y+t).LineTo(x+t, y+t)
			}
			if !solid(c-1, r) {
				d.MoveTo(x, y).LineTo(x, y+t)
			}
			if !solid(c+1, r) {
				d.MoveTo(x+t, y).LineTo(x+t, y+t)
			}
		}
	}
	d.Stroke()

	// Each run of ledge tiles is one plank; a ledge a boss broke is gone from the grid until it grows back.
	grid := run.Grid()
	ledge := func(c, r int) bool {
		return at(c, r) == content.GlyphLedge && grid.TileFlagsAt(c, r)&physics.TileOneWay != 0
	}
	d.SetFillColor(g.of(colLedge))
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if !ledge(c, r) || (c > c0 && ledge(c-1, r)) {
				continue
			}
			end := c
			for end+1 <= c1 && ledge(end+1, r) {
				end++
			}
			d.BeginPath().Rect(float32(c)*t, float32(r)*t, float32(end-c+1)*t, t/4).Fill().Stroke()
		}
	}
}

// drawExit draws the exit as a dark doorway with an outlined arch, barred while it is closed.
func drawExit(d *core.Drawing, b physics.Box, open bool, g grade) {
	r := b.W / 2
	d.SetFillColor(g.of(colDoor)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline).BeginPath().
		MoveTo(b.X, b.Bottom()).LineTo(b.X, b.Y+r).
		QuadTo(b.X, b.Y, b.X+r, b.Y).QuadTo(b.Right(), b.Y, b.Right(), b.Y+r).
		LineTo(b.Right(), b.Bottom()).ClosePath().Fill().Stroke()
	if open {
		return
	}
	d.SetStrokeColor(g.of(colSteel)).SetLineWidth(outline * 2).BeginPath()
	for i := 1; i <= 3; i++ {
		x := b.X + b.W*float32(i)/4
		d.MoveTo(x, b.Y+r/2).LineTo(x, b.Bottom())
	}
	d.Stroke()
}

// drawHero draws the placeholder hero over its collision box: a cloaked body, a hooded head and a scarf trailing behind it, faded while a dodge makes it invulnerable and flickering while it recovers from a hit.
func drawHero(d *core.Drawing, h sim.Hero, w *content.Weapon, g grade) {
	if h.Invulnerable || h.Recover > 0 && h.Recover/4%2 == 1 {
		d.Save()
		d.SetAlpha(0.45)
		defer d.Restore()
	}
	b := h.Box
	f := float32(h.Facing)
	cx := b.X + b.W/2
	head := b.W * 0.42
	headY := b.Y + head
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	// The scarf streams behind, higher when moving fast.
	lift := min(abs(h.VX)/400, 1) * head * 0.8
	d.SetFillColor(g.of(colScarf)).BeginPath().
		MoveTo(cx, headY+head*0.6).LineTo(cx-f*b.W*0.9, headY+head*0.9-lift).LineTo(cx-f*b.W*0.8, headY+head*1.5-lift).LineTo(cx, headY+head*1.2).
		ClosePath().Fill().Stroke()
	d.SetFillColor(g.of(colCloak)).BeginPath().RoundRect(b.X, headY+head*0.4, b.W, b.H-head*1.4, b.W*0.3).Fill().Stroke()
	d.BeginPath().Ellipse(cx, headY, head, head).Fill().Stroke()
	// The eye shows where the hero faces.
	d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(cx+f*head*0.45, headY, head*0.18, head*0.24).Fill()
	if h.Aim != sim.AimAhead {
		// An up or down strike draws as a strike ahead turned toward it.
		cx, cy := b.Center()
		d.Save()
		defer d.Restore()
		d.Translate(cx, cy).Rotate(-f*float32(h.Aim)*math.Pi/2).Translate(-cx, -cy)
		h = aimedAhead(h)
	}
	switch {
	case w.Attack == content.AttackArrow:
		drawBow(d, h, g)
	case w.Skill == content.SkillPoleVault:
		drawThrust(d, h, g)
	case w.Skill == content.SkillGroundSlam:
		drawHammer(d, h, g)
	case w.Skill == content.SkillFlyingHook:
		drawChain(d, h, g)
	case w.Skill == content.SkillEcho:
		drawFists(d, h, g)
	default:
		drawSlash(d, h, g)
	}
}

// aimedAhead returns h with its up or down strike box turned to lie ahead of the hero, as the weapon is drawn before turning.
func aimedAhead(h sim.Hero) sim.Hero {
	s := h.Strike
	if s.Empty() {
		return h
	}
	cx, cy := h.Box.Center()
	x := cx
	if h.Facing < 0 {
		x = cx - s.H
	}
	h.Strike = physics.Box{X: x, Y: cy - s.W/2, W: s.H, H: s.W}
	return h
}

// drawThrust draws the survey pole: held upright between hits, drawn back during the windup, then run out along the strike.
func drawThrust(d *core.Drawing, h sim.Hero, g grade) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.X + s.W
		if f < 0 {
			tip = s.X
		}
		d.SetFillColor(g.of(colSteel)).BeginPath().Rect(min(cx, tip), cy-s.H/4, abs(tip-cx), s.H/2).Fill().Stroke()
		d.BeginPath().MoveTo(tip, cy-s.H/2).LineTo(tip+f*s.H, cy).LineTo(tip, cy+s.H/2).ClosePath().Fill().Stroke()
	case sim.PhaseWindup:
		d.SetFillColor(g.of(colSteel)).BeginPath().Rect(min(cx-f*b.W, cx+f*b.W*0.8), cy-5, b.W*1.8, 10).Fill().Stroke()
	default:
		// Upright, or leaning forward in the vault.
		lean := float32(0)
		if h.Hopping {
			lean = f * b.W
		}
		d.SetFillColor(g.of(colSteel)).BeginPath().MoveTo(cx+f*b.W*0.4, b.Y-b.H*0.3).LineTo(cx+f*b.W*0.4+lean, b.Bottom()).Stroke()
	}
}

// drawBow draws the longbow before the hero, its string pulled back while a shot winds up or the piercing arrow charges.
func drawBow(d *core.Drawing, h sim.Hero, g grade) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	x := cx + f*b.W*0.6
	pull := float32(0)
	if h.Phase == sim.PhaseWindup || h.Charging {
		pull = b.W * 0.5
	}
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath().MoveTo(x, cy-b.H*0.45).QuadTo(x+f*b.W*0.6, cy, x, cy+b.H*0.45).Stroke()
	d.SetLineWidth(2).BeginPath().MoveTo(x, cy-b.H*0.45).LineTo(x-f*pull, cy).LineTo(x, cy+b.H*0.45).Stroke()
	if h.Charging {
		d.SetStrokeColor(g.of(colScarf)).SetLineWidth(outline).BeginPath().Ellipse(x, cy, b.W*0.4, b.W*0.4).Stroke()
	}
}

// drawArrow draws an arrow along its flight, the piercing one long and in the scarf color, faded when an afterimage loosed it.
func drawArrow(d *core.Drawing, a sim.Arrow, g grade) {
	cx, cy := a.Box.Center()
	speed := float32(math.Hypot(float64(a.VX), float64(a.VY)))
	if speed == 0 {
		return
	}
	ux, uy := a.VX/speed, a.VY/speed
	n, c := float32(40), g.of(colSteel)
	if a.Piercing {
		n, c = 90, g.of(colScarf)
	}
	d.Save()
	if a.Echo {
		d.SetAlpha(0.55)
	}
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline).BeginPath().MoveTo(cx-ux*n, cy-uy*n).LineTo(cx+ux*n*0.6, cy+uy*n*0.6).Stroke()
	tx, ty := cx+ux*n*0.6, cy+uy*n*0.6
	d.SetFillColor(c).BeginPath().MoveTo(tx+ux*16, ty+uy*16).LineTo(tx-uy*9, ty+ux*9).LineTo(tx+uy*9, ty-ux*9).ClosePath().Fill().Stroke()
	d.Restore()
}

// drawHammer draws the wreck hammer: a heavy salvage block on a shaft, raised back during windup and smashed across the strike box while active.
func drawHammer(d *core.Drawing, h sim.Hero, g grade) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.Right()
		if f < 0 {
			tip = s.X
		}
		d.BeginPath().MoveTo(cx, cy).LineTo(tip-f*26, cy).Stroke()
		d.SetFillColor(g.of(colRust)).BeginPath().RoundRect(tip-f*26-22, cy-36, 44, 72, 6).Fill().Stroke()
	case sim.PhaseWindup:
		hx, hy := cx-f*b.W*0.7, b.Y-b.H*0.25
		d.BeginPath().MoveTo(cx, cy).LineTo(hx, hy).Stroke()
		d.SetFillColor(g.of(colRust)).BeginPath().RoundRect(hx-20, hy-24, 40, 48, 6).Fill().Stroke()
	default:
		hx, hy := cx-f*b.W*0.45, b.Y+b.H*0.15
		d.BeginPath().MoveTo(cx+f*b.W*0.25, b.Bottom()-b.H*0.25).LineTo(hx, hy).Stroke()
		d.SetFillColor(g.of(colRust)).BeginPath().RoundRect(hx-18, hy-16, 36, 32, 5).Fill().Stroke()
	}
}

// drawChain draws the hook chain: coiled at the hero's side between hits, drawn back during windup and lashed across the strike box while active.
func drawChain(d *core.Drawing, h sim.Hero, g grade) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.Right()
		if f < 0 {
			tip = s.X
		}
		d.BeginPath().MoveTo(cx, cy).LineTo(tip-f*18, cy).Stroke()
		d.SetFillColor(g.of(colSteel)).BeginPath().MoveTo(tip, cy).LineTo(tip-f*22, cy-14).LineTo(tip-f*14, cy).LineTo(tip-f*22, cy+14).ClosePath().Fill().Stroke()
	case sim.PhaseWindup:
		d.SetFillColor(g.of(colSteel)).BeginPath().Ellipse(cx-f*b.W*0.55, cy, 12, 12).Fill().Stroke()
	default:
		d.SetFillColor(g.of(colSteel)).BeginPath().Ellipse(cx+f*b.W*0.35, cy+b.H*0.1, 10, 10).Fill().Stroke()
	}
}

// drawFists draws the gnomon blade's gauntlets: raised before the hero between hits, drawn back during the windup and thrown across the strike box while active, alternating hands from hit to hit.
func drawFists(d *core.Drawing, h sim.Hero, g grade) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	// Odd hits throw the near hand a little lower than the far one.
	y := cy - b.H*0.08
	if h.Hit%2 == 0 {
		y = cy + b.H*0.08
	}
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline).SetFillColor(g.of(colSteel))
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.Right()
		if f < 0 {
			tip = s.X
		}
		fx := tip - f*16
		d.BeginPath().MoveTo(cx, y).LineTo(fx, y).Stroke()
		d.BeginPath().RoundRect(fx-16, y-14, 32, 28, 8).Fill().Stroke()
		d.SetStrokeColor(g.of(colScarf)).BeginPath().MoveTo(fx+f*20, y-18).LineTo(fx+f*30, y).LineTo(fx+f*20, y+18).Stroke()
	case sim.PhaseWindup:
		d.BeginPath().RoundRect(cx-f*b.W*0.45-14, y-12, 28, 24, 8).Fill().Stroke()
	default:
		d.BeginPath().RoundRect(cx+f*b.W*0.45-13, cy-b.H*0.12-11, 26, 22, 8).Fill().Stroke()
		d.BeginPath().RoundRect(cx+f*b.W*0.2-13, cy-11, 26, 22, 8).Fill().Stroke()
	}
}

// drawAfterimage draws a gnomon blade's afterimage as a faded copy of the hero in the hit it repeats, fainter once it stops taking in the hero's attacks.
func drawAfterimage(d *core.Drawing, a sim.Afterimage, w *content.Weapon, g grade) {
	d.Save()
	defer d.Restore()
	alpha := float32(0.5)
	if !a.Recording {
		alpha = 0.35
	}
	if a.Echo {
		alpha *= 0.75
	}
	d.SetAlpha(alpha)
	drawHero(d, a.Pose, w, g)
}

// drawShockwave draws a ground slam's shockwave running along the floor, faded when an afterimage sent it.
func drawShockwave(d *core.Drawing, sw sim.Shockwave, g grade) {
	b := sw.Box
	f := float32(sw.Dir)
	cx := b.X + b.W/2
	d.Save()
	if sw.Echo {
		d.SetAlpha(0.55)
	}
	d.SetFillColor(g.of(colRust)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath().MoveTo(cx-f*b.W*0.7, b.Bottom()).
		QuadTo(cx-f*b.W*0.2, b.Y+b.H*0.2, cx+f*b.W*0.4, b.Y).
		QuadTo(cx+f*b.W*0.25, b.Y+b.H*0.55, cx+f*b.W*0.65, b.Bottom()).
		ClosePath().Fill().Stroke()
	d.Restore()
}

// drawHook draws the hook chain's flying hook line and barbed tip, faded when an afterimage threw it.
func drawHook(d *core.Drawing, hk sim.Hook, g grade) {
	dx, dy := hk.TipX-hk.FromX, hk.TipY-hk.FromY
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return
	}
	ux, uy := dx/dist, dy/dist
	d.Save()
	if hk.Echo {
		d.SetAlpha(0.55)
	}
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.BeginPath().MoveTo(hk.FromX, hk.FromY).LineTo(hk.TipX, hk.TipY).Stroke()
	c := g.of(colSteel)
	if hk.Latched {
		c = g.of(colScarf)
	}
	d.SetFillColor(c).BeginPath().
		MoveTo(hk.TipX+ux*12, hk.TipY+uy*12).
		LineTo(hk.TipX-ux*12-uy*12, hk.TipY-uy*12+ux*12).
		LineTo(hk.TipX-ux*4, hk.TipY-uy*4).
		LineTo(hk.TipX-ux*12+uy*12, hk.TipY-uy*12-ux*12).
		ClosePath().Fill().Stroke()
	d.Restore()
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// drawTower draws the boss's stranded lighthouse: a tapering tower with an arch the bell hangs in, under a lamp room outlined by the attack signal while it pours.
func drawTower(d *core.Drawing, b sim.Boss, sg *sim.Signal, g grade) {
	t, l := b.Frame, b.Emitter
	cx := t.X + t.W/2
	d.SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	d.SetFillColor(g.of(colTower)).BeginPath().
		MoveTo(t.X, t.Bottom()).LineTo(t.X+t.W*0.18, l.Bottom()).LineTo(t.Right()-t.W*0.18, l.Bottom()).LineTo(t.Right(), t.Bottom()).
		ClosePath().Fill().Stroke()
	// The dark arch the bell hangs in while aloft.
	arch := b.Core.W * 0.7
	top := t.Bottom() - (t.Bottom()-b.Core.Y)*1.15
	if b.Open {
		top = t.Bottom() - b.Core.H*3.6
	}
	d.SetFillColor(g.of(colDoor)).BeginPath().
		MoveTo(cx-arch, t.Bottom()).LineTo(cx-arch, top+arch).QuadTo(cx-arch, top, cx, top).
		QuadTo(cx+arch, top, cx+arch, top+arch).LineTo(cx+arch, t.Bottom()).ClosePath().Fill().Stroke()
	line, width := signalOutline(sg, g)
	d.SetStrokeColor(line).SetLineWidth(width)
	d.SetFillColor(g.of(colSand)).BeginPath().RoundRect(l.X+l.W*0.12, l.Y+l.H*0.2, l.W*0.76, l.H*0.8, l.W*0.08).Fill().Stroke()
	d.BeginPath().MoveTo(l.X, l.Y+l.H*0.2).LineTo(cx, l.Y-l.H*0.25).LineTo(l.Right(), l.Y+l.H*0.2).ClosePath().Fill().Stroke()
}

// drawShadow darkens the ground under a strike falling from above, growing as its windup runs out.
func drawShadow(d *core.Drawing, sg sim.Signal, g grade) {
	z := sg.Zone
	k := 0.4 + 0.6*float32(sg.Age)/float32(max(sg.Windup, 1))
	d.Save()
	d.SetAlpha(0.45)
	d.SetFillColor(g.of(colInk)).BeginPath().Ellipse(z.X+z.W/2, z.Bottom(), z.W/2*k, 14*k).Fill()
	d.Restore()
}

// drawHazard draws a boss's hazard: a crest of sand running along the ground, a column of sand pouring down, a laser, a gate, the canopy's branches and roots, or the sundial's gnomon, light and bullets.
func drawHazard(d *core.Drawing, h sim.Hazard, g grade) {
	if laser(h.Source) {
		drawLaser(d, h, g)
		return
	}
	if gateLeaf(h.Source) {
		drawGateLeaf(d, h, g)
		return
	}
	if canopyHazard(h.Source) {
		drawCanopyHazard(d, h, g)
		return
	}
	if shade(h.Source) {
		// The shadow lies under everything, drawn with the sundial.
		return
	}
	if sundialHazard(h.Source) {
		drawSundialHazard(d, h, g)
		return
	}
	b := h.Box
	d.SetFillColor(g.of(colSand)).SetStrokeColor(g.of(colInk)).SetLineWidth(outline)
	if h.VX == 0 {
		d.Save()
		d.SetAlpha(0.85)
		d.BeginPath().Rect(b.X+b.W*0.2, b.Y, b.W*0.6, b.H).Fill().Stroke()
		d.BeginPath().Ellipse(b.X+b.W/2, b.Bottom()-10, b.W/2, 20).Fill().Stroke()
		d.Restore()
		return
	}
	// The crest leans the way it runs.
	f := float32(1)
	if h.VX < 0 {
		f = -1
	}
	cx := b.X + b.W/2
	d.BeginPath().MoveTo(cx-f*b.W*0.9, b.Bottom()).QuadTo(cx-f*b.W*0.3, b.Y+b.H*0.3, cx+f*b.W*0.35, b.Y).
		QuadTo(cx+f*b.W*0.2, b.Y+b.H*0.5, cx+f*b.W*0.6, b.Bottom()).ClosePath().Fill().Stroke()
}

// drawBossHealth draws the boss's name and health bar across the top middle of the screen, under the hero's own.
func drawBossHealth(d *core.Drawing, b sim.Boss, vw float32) {
	const w, ht, y = 720, 24, 190
	x := (vw - w) / 2
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(b.Name, vw/2, y-34, hudFont)
	d.SetFillColor(colCloak).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().Rect(x, y, w, ht).Fill()
	if b.MaxHealth > 0 && b.Health > 0 {
		d.SetFillColor(colHealth).FillRect(x, y, w*float32(b.Health)/float32(b.MaxHealth), ht)
	}
	d.BeginPath().Rect(x, y, w, ht).Stroke()
}
