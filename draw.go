package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/nsgo-dev/game-sandial/camera"
	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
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

// drawRun draws run on the virtual canvas of size through a desktop camera cut to the hero, grading the world by g and leaving the HUD over it as painted.
func drawRun(d *core.Drawing, run *sim.Run, size core.Size, g grade, hero *heroAnim, zone *zoneAnim) {
	c := &run.Content().Camera
	w, h := float32(size.Width), float32(size.Height)
	k := camera.Zoom(c, w, h, false)
	cam := camera.New(c, w/k, h/k)
	cam.Follow(run)
	drawWorld(d, run, cam.View(run), k, g, hero, zone, 0)
	drawHUD(d, run, size, false)
}

// drawWorld draws the part view of the world of run, k canvas points to a game point, and grades it by g: in the zone's art where zone has it, and in code-drawn placeholders elsewhere. Over it go the markers of attacks winding up off screen, kept above the bottom clear game points of the view, where touch controls stand.
func drawWorld(d *core.Drawing, run *sim.Run, view physics.Box, k float32, g grade, hero *heroAnim, zone *zoneAnim, clear float32) {
	d.Save()
	defer d.Restore()
	d.Scale(k, k)
	camX, camY, vw, vh := view.X, view.Y, view.W, view.H

	drawScenery(d, run, view, zone)
	d.Save()
	d.Translate(-camX, -camY)
	zone.drawFountains(d, run)
	drawGround(d, run, view, zone)
	zone.drawDecor(d, run, view)
	if !zone.drawArtTerrain(d, run) {
		drawTerrain(d, run)
	}
	if !zone.drawCanyonArt(d, run) {
		drawCanyon(d, run)
	}
	if !zone.forestArt(run) {
		drawForest(d, run)
	}
	drawRopes(d, run)
	drawGates(d, run, camX, camY, vw, vh)
	drawExit(d, run.Exit(), run.ExitOpen())
	zone.drawStations(d, run)
	if x, ground, ok := roomMiddle(run); ok {
		t := tileOf(run)
		switch run.Location().Kind {
		case sim.RoomCamp:
			if !drawRoomProp(d, "camp", x, ground) {
				drawCampfire(d, x, ground, t)
			}
		case sim.RoomChest:
			if !drawRoomProp(d, "chest", x, ground) {
				drawChestProp(d, x, ground, t)
			}
		case sim.RoomEvent:
			if !drawRoomProp(d, placeEvent(run.Content(), x, t), x, ground) {
				drawEventProp(d, x, ground, t)
			}
		}
	}
	drawPlaces(d, run)
	drawQuicksand(d, run)
	drawSandstorms(d, run)
	signals := run.Signals()
	boss, fighting := run.Boss()
	if fighting {
		switch boss.Behavior {
		case content.BossSurveyor:
			if !zone.drawSurveyor(d, boss, signalOf(signals, boss.Emitter), signalOf(signals, boss.Foot), bossFlash(run)) {
				drawTripod(d, boss, signalOf(signals, boss.Emitter), signalOf(signals, boss.Foot))
			}
		case content.BossFloodgate:
			if !zone.drawFloodgate(d, boss, signals, bossFlash(run)) {
				drawGateFrame(d, boss, signals)
			}
		case content.BossCanopy:
			if !zone.drawCanopy(d, boss, signals) {
				drawTrunk(d, boss, signalOf(signals, boss.Foot))
			}
		case content.BossSundial:
			if !zone.drawGreatSundial(d, run, boss, signals) {
				drawSundial(d, run, boss, signalOf(signals, boss.Emitter))
			}
		default:
			if !zone.drawTideBell(d, boss, run.Hazards(), signalOf(signals, boss.Emitter), signalOf(signals, boss.Core), bossFlash(run)) {
				drawTower(d, boss, signalOf(signals, boss.Emitter))
			}
		}
	}
	for _, sg := range signals {
		switch {
		case !fighting:
		case stopZone(sg):
			drawStopSignal(d, sg)
			continue
		case sg.Attacker == boss.Emitter && boss.Behavior == content.BossSurveyor:
			drawSighting(d, boss, sg)
		case sg.Attacker == boss.Emitter, sg.Attacker == boss.Foot, boss.Behavior == content.BossFloodgate && slices.Contains(boss.Arms[:], sg.Attacker):
			drawShadow(d, sg)
		}
		drawDangerZone(d, sg)
	}
	for _, dm := range run.Dummies() {
		drawDummy(d, dm, signalOf(signals, dm.Box))
	}
	zone.drawCorpses(d)
	for i, e := range run.Enemies() {
		drawEnemy(d, i, e, signalOf(signals, e.Box), zone)
		drawStatuses(d, e)
	}
	drawFogs(d, run, zone)
	for _, a := range run.Afterimages() {
		drawAfterimage(d, a, run.Weapon(), hero)
	}
	zone.drawReflections(d, run, func() { drawHero(d, run.Hero(), run.Weapon(), hero) })
	if !zone.drawSleeper(d, run.Hero()) {
		drawHero(d, run.Hero(), run.Weapon(), hero)
		drawShellArt(d, run.Hero())
	}
	zone.drawLifts(d, run)
	drawHeld(d, run.Hero())
	if !zone.drawGripArt(d, run) {
		drawGrip(d, run)
	}
	for _, b := range run.Blades() {
		if !drawBladeArt(d, b) {
			drawBlade(d, b)
		}
	}
	for _, a := range run.Arrows() {
		if !drawArrowArt(d, a) {
			drawArrow(d, a)
		}
	}
	for _, sw := range run.Shockwaves() {
		if !drawShockwaveArt(d, sw) {
			drawShockwave(d, sw)
		}
	}
	for _, hk := range run.Hooks() {
		if !drawHookArt(d, hk) {
			drawHook(d, hk)
		}
	}
	for _, h := range run.Hazards() {
		if gateLeaf(h.Source) && zone.drawGateArt(d, h) || sundialHazard(h.Source) && zone.drawSundialHazardArt(d, h) || canopyHazard(h.Source) && zone.drawCanopyHazardArt(d, h) {
			continue
		}
		drawHazard(d, h)
	}
	d.Restore()
	zone.drawForeground(d, run, camX, camY, vw)
	g.apply(d, vw, vh)
	drawGripPrompt(d, run.Hero(), camX, camY)
	drawThreatMarkers(d, signals, view, clear, run.Steps())
}

// drawScenery draws the sky and scenery behind the part view of run's room, in game points from the view's corner.
func drawScenery(d *core.Drawing, run *sim.Run, view physics.Box, zone *zoneAnim) {
	camX, camY, vw, vh := view.X, view.Y, view.W, view.H
	if zone != nil {
		camX += zone.drift
	}
	if zone.drawBackdrop(d, run, camX, camY, vw, vh) {
		return
	}
	drawPlaceholderBackdrop(d, run, camX, camY, vw, vh)
}

// drawPlaceholderBackdrop draws the code-drawn sky and dunes behind the play.
func drawPlaceholderBackdrop(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) {
	d.SetFillColor(colSky).FillRect(0, 0, vw, vh)
	// In a room taller than the view the dunes sink below the view as the camera climbs, at their own depth.
	rh := run.Horizon()
	climb := max(0, rh-vh) - max(0, camY)
	drawDunes(d, vw, vh, camX*0.2, vh*0.55+climb*0.6, 260, colFar)
	drawDunes(d, vw, vh, camX*0.5, vh*0.72+climb*0.9, 180, colNear)
}

// drawGround draws the tiles of run's room in view, in the room's game points; past the room's edges the ground goes on solid.
func drawGround(d *core.Drawing, run *sim.Run, view physics.Box, zone *zoneAnim) {
	if !zone.drawArtTiles(d, run, view.X, view.Y, view.W, view.H) {
		drawTiles(d, run, view.X, view.Y, view.W, view.H, nil)
	}
}

// marginVeil is how much of the margins' scenery the bar color covers, so the eye stays on the game between them.
const marginVeil = 0.6

// drawMargins draws the margins side canvas points wide beside the canvas showing the part view of run, k canvas points to a game point: the scenery and ground carried on past the view's edges, graded by g and veiled, with an outline along each edge of the view.
func drawMargins(d *core.Drawing, run *sim.Run, view physics.Box, k, side float32, g grade, zone *zoneAnim) {
	d.Save()
	defer d.Restore()
	m := side / k
	wide := physics.Box{X: view.X - m, Y: view.Y, W: view.W + 2*m, H: view.H}
	d.Translate(-side, 0)
	d.Scale(k, k)
	drawScenery(d, run, wide, zone)
	d.Save()
	d.Translate(-wide.X, -wide.Y)
	drawGround(d, run, wide, zone)
	d.Restore()
	g.apply(d, wide.W, wide.H)
	d.SetFillColor(core.RGBA(0x10162b, marginVeil))
	d.FillRect(0, 0, m, wide.H)
	d.FillRect(m+view.W, 0, m, wide.H)
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath()
	d.MoveTo(m, 0).LineTo(m, wide.H).MoveTo(m+view.W, 0).LineTo(m+view.W, wide.H).Stroke()
}

// drawHUD draws the HUD of run over the world in an interface of size, with the finer numbers when detail says so, and the choice or shop open.
func drawHUD(d *core.Drawing, run *sim.Run, size core.Size, detail bool) {
	vw, vh := float32(size.Width), float32(size.Height)
	drawBars(d, run, size, detail)
	drawNotice(d, run, vw, vh)
	drawZoneCard(d, run, vw, vh)
	if boss, fighting := run.Boss(); fighting && !boss.Beaten {
		drawBossHealth(d, boss, vw)
	}
	if ch, ok := run.Choice(); ok {
		drawChoice(d, ch, run.Content().Tags, vw, vh)
	}
	if s, ok := run.Shop(); ok {
		drawShop(d, s, run.Parts(), run.Content().Tags, vw, vh)
	}
}

// drawBars draws the HUD's corners: health, the skill, the shells, the tags, the route and the parts, with the finer numbers when detail says so.
func drawBars(d *core.Drawing, run *sim.Run, size core.Size, detail bool) {
	vw := float32(size.Width)
	drawHealth(d, run.Hero(), detail)
	drawSkill(d, run.Hero(), run.Weapon())
	drawShells(d, run.Hero())
	drawTags(d, run.Tags(), run.Content().Sets)
	drawRoute(d, run, vw)
	drawParts(d, run.Parts(), run.Memories(), vw)
	if detail {
		d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
		d.FillText(tr("hud.relics", "count", len(run.Relics())), vw-48, 196, smallFont)
	}
}

// drawRoute draws the echo tier of an echo run, the zone, the hero's place on the route and the wave of a combat room in the top right corner.
func drawRoute(d *core.Drawing, run *sim.Run, vw float32) {
	loc := run.Location()
	text := fmt.Sprintf("%s  %d/%d", tx(run.Zone().Name), loc.Room+1, loc.Rooms)
	switch loc.Kind {
	case sim.RoomChest:
		text += "  " + tr("room.chest")
	case sim.RoomEvent:
		text += "  " + tr("room.event")
	case sim.RoomChallenge:
		text += "  " + tr("room.challenge")
	case sim.RoomLevel:
		if _, ok := run.Lesson(); ok || run.Practising() {
			text += "  " + tr("room.tutorial")
		}
	case sim.RoomPassage:
		text += "  " + tr("room.passage")
	}
	if inHub(run) {
		text = tr("room.hub")
	}
	if left := run.TimedDoorLeft(); left > 0 {
		secs := left / sim.StepRate
		text += "  " + tr("hud.timeddoor", "time", fmt.Sprintf("%d:%02d", secs/60, secs%60))
	}
	if w, n := run.Wave(); n > 0 {
		text += "  " + tr("hud.wave", "wave", w, "waves", n)
	}
	if e := run.Echo(); e > 0 {
		text = echoName(e) + "  " + text
	}
	d.SetTextAlign(core.TextAlignEnd).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(text, vw-48, 54, hudFont)
}

// drawNotice draws what a room tells the player across the top of the screen: the camp's hint about the zone's boss, a rest passage's story fragment, or a challenge room's condition.
func drawNotice(d *core.Drawing, run *sim.Run, vw, vh float32) {
	z := run.Zone()
	var lines []string
	if ch, ok := run.Challenge(); ok {
		switch {
		case ch.Failed:
			lines = []string{tr("challenge.failed")}
		case ch.Kind == sim.ChallengeTimeLimit:
			lines = []string{tr("challenge.time", "seconds", fmt.Sprintf("%.1f", float64(ch.Left)/float64(sim.StepRate)))}
		case ch.Kind == sim.ChallengeNoDamage:
			lines = []string{tr("challenge.nodamage")}
		}
	} else {
		switch {
		case placeholderBoss(run):
			name := z.Boss
			if b := run.Content().Boss(z.Boss); b != nil {
				name = tx(b.Name)
			}
			lines = []string{tr("boss.absent", "boss", name), tr("boss.absent.exit")}
		case run.Location().Kind == sim.RoomLevel && run.Practising():
			if l, ok := run.Lesson(); ok {
				drawLesson(d, run, l, vw, vh)
			}
			return
		case run.Location().Kind == sim.RoomPassage:
			p := run.Content().Passage(z.ID)
			if p == nil {
				return
			}
			for _, l := range p.Story {
				lines = append(lines, tx(l))
			}
		case run.AtCamp():
			name := z.Boss
			if b := run.Content().Boss(z.Boss); b != nil {
				name = tx(b.Name)
			}
			lines = []string{tr("camp.rest"), tr("camp.nextboss", "boss", name), tx(z.BossHint)}
		default:
			return
		}
	}
	drawBanner(d, lines, vw, vh*0.16)
}

// drawBanner draws lines in a panel across the middle of the top of an interface vw wide, its top at y.
func drawBanner(d *core.Drawing, lines []string, vw, y float32) {
	const lineH = 48
	w := float32(0)
	for _, l := range lines {
		w = max(w, d.MeasureText(l, hudFont))
	}
	w += 64
	h := float32(len(lines))*lineH + 32
	x := (vw - w) / 2
	kit.panel(d, "panel", x, y, w, h)
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colInk)
	for i, l := range lines {
		d.FillText(l, vw/2, y+16+lineH*(float32(i)+0.5), hudFont)
	}
}

// drawLesson draws the prompts of a tutorial room's lesson in a panel across the top: its title, what it teaches and its goals, those done in the scarf color.
func drawLesson(d *core.Drawing, run *sim.Run, l sim.Lesson, vw, vh float32) {
	lines, done := lessonLines(run, l)
	if l.Done() {
		lines, done = append(lines, tr("lesson.done")), append(done, true)
	}
	const lineH = 44
	maxW := min(vw-2*margin, 980)
	var rows []string
	var ticks []bool
	for i, line := range lines {
		font := smallFont
		if i == 0 {
			font = hudFont
		}
		for _, w := range wrap(d, line, maxW-56, font) {
			rows, ticks = append(rows, w), append(ticks, done[i])
		}
	}
	w := float32(0)
	for i, r := range rows {
		font := smallFont
		if i == 0 {
			font = hudFont
		}
		w = max(w, d.MeasureText(r, font))
	}
	w += 56
	h := float32(len(rows))*lineH + 28
	x, y := (vw-w)/2, vh*0.16
	kit.panel(d, "panel", x, y, w, h)
	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle)
	for i, r := range rows {
		font, c := smallFont, colInk
		switch {
		case i == 0:
			font = hudFont
		case ticks[i]:
			c = colScarf
		}
		d.SetFillColor(c).FillText(r, x+28, y+14+lineH*(float32(i)+0.5), font)
	}
}

// tileOf returns the tile size of run's room.
func tileOf(run *sim.Run) float32 { return float32(run.Room().TileSize) }

// roomMiddle returns the middle of a room on the floor the hero starts on, where a room's prop stands, or false in a level, whose places stand their own.
func roomMiddle(run *sim.Run) (x, ground float32, ok bool) {
	if run.Level() != nil {
		return 0, 0, false
	}
	rw, _ := run.Size()
	_, row, _ := run.Room().Find(content.GlyphStart)
	return rw / 2, float32(row+1) * tileOf(run), true
}

// drawCampfire draws a camp's fire standing at x on ground: crossed logs under an outlined flame.
func drawCampfire(d *core.Drawing, x, ground, t float32) {
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colWood).BeginPath().Rect(x-t*0.7, ground-t*0.25, t*1.4, t*0.25).Fill().Stroke()
	d.SetFillColor(colHealth).BeginPath().MoveTo(x-t*0.45, ground-t*0.25).
		QuadTo(x-t*0.5, ground-t, x, ground-t*1.4).QuadTo(x+t*0.5, ground-t, x+t*0.45, ground-t*0.25).
		ClosePath().Fill().Stroke()
}

// drawChestProp draws a placeholder chest standing at x on ground.
func drawChestProp(d *core.Drawing, x, ground, t float32) {
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colWood).BeginPath().Rect(x-t*0.75, ground-t*0.9, t*1.5, t*0.9).Fill().Stroke()
	d.SetFillColor(colBell).BeginPath().Rect(x-t*0.8, ground-t*1.1, t*1.6, t*0.3).Fill().Stroke()
	d.SetFillColor(colSteel).BeginPath().Rect(x-t*0.15, ground-t*0.8, t*0.3, t*0.25).Fill().Stroke()
}

// drawEventProp draws a placeholder weathered stele standing at x on ground.
func drawEventProp(d *core.Drawing, x, ground, t float32) {
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colTower).BeginPath().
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
func signalOutline(sg *sim.Signal) (core.Color, float32) {
	switch {
	case sg == nil:
		return colInk, outline
	case sg.Age < signalFlash:
		return colFlash, outline * 2
	}
	return colSignal, outline * 1.5
}

// drawDangerZone hatches the ground a strike will land on, darkening as the windup runs out.
func drawDangerZone(d *core.Drawing, sg sim.Signal) {
	z := sg.Zone
	if z.Empty() {
		return
	}
	const gap = 22
	d.Save()
	d.BeginPath().Rect(z.X, z.Y, z.W, z.H).Clip()
	d.SetAlpha(0.35 + 0.5*float32(sg.Age)/float32(max(sg.Windup, 1)))
	d.SetStrokeColor(colSignal).SetLineWidth(outline).BeginPath()
	for x := z.X - z.H; x < z.Right(); x += gap {
		d.MoveTo(x, z.Bottom()).LineTo(x+z.H, z.Y)
	}
	d.Stroke()
	d.BeginPath().Rect(z.X, z.Y, z.W, z.H).Stroke()
	d.Restore()
}

// drawDummy draws a training dummy over its hurtbox: a stake in the ground with a crossbar and a stuffed sack, swaying after a hit and lying toppled while broken.
func drawDummy(d *core.Drawing, dm sim.Dummy, sg *sim.Signal) {
	b := dm.Box
	line, width := signalOutline(sg)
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
	d.SetFillColor(colWood).BeginPath().Rect(-w*0.1, -h, w*0.2, h).Fill().Stroke()
	d.BeginPath().Rect(-w*0.6, -h*0.72, w*1.2, h*0.08).Fill().Stroke()
	fill := colSack
	if dm.SinceHit >= 0 && dm.SinceHit < 4 {
		fill = colFlash
	}
	d.SetFillColor(fill).BeginPath().RoundRect(-w/2, -h*0.66, w, h*0.42, w*0.25).Fill().Stroke()
	d.BeginPath().Ellipse(0, -h*0.84, w*0.26, w*0.26).Fill().Stroke()
	// Stitches across the sack, drawn as lines in the same weight.
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().
		MoveTo(-w*0.3, -h*0.45).LineTo(w*0.3, -h*0.45).Stroke()
	if dm.MaxHealth > 0 && !dm.Broken && dm.Health < dm.MaxHealth {
		bw := w * 1.2
		d.SetFillColor(colCloak).BeginPath().Rect(-bw/2, -h-24, bw, 10).Fill()
		d.SetFillColor(colHealth).FillRect(-bw/2, -h-24, bw*float32(dm.Health)/float32(dm.MaxHealth), 10)
		d.BeginPath().Rect(-bw/2, -h-24, bw, 10).Stroke()
	}
}

// drawEnemy draws e, which run.Enemies() lists at i, over its hurtbox: from its frames where zone has them, or by its behavior; outlined by the attack signal while it winds up, flashing when hit, with a health bar once hurt.
func drawEnemy(d *core.Drawing, i int, e sim.Enemy, sg *sim.Signal, zone *zoneAnim) {
	b := e.Box
	line, width := signalOutline(sg)
	d.Save()
	defer d.Restore()
	if zone.drawEnemy(d, i, e, sg) {
		if e.Hidden {
			return
		}
		d.Translate(b.X+b.W/2, b.Bottom())
		drawEnemyBar(d, e, zone)
		return
	}
	cx := b.X + b.W/2
	if zone.drawEnhanced(d, nil, e, true) {
		// Its halo floats over it whatever the placeholder draws, from the room's game points.
		defer func() {
			d.Translate(-cx, -b.Bottom())
			zone.drawEnhanced(d, nil, e, false)
		}()
	} else {
		drawEnhancedGlow(d, e)
	}
	d.Translate(cx, b.Bottom())
	f := float32(e.Facing)
	w, h := b.W, b.H
	flash := e.SinceHit >= 0 && e.SinceHit < 4
	fill := func(c core.Color) core.Color {
		if flash {
			return colFlash
		}
		return c
	}
	d.SetStrokeColor(line).SetLineWidth(width)
	kind := e.Behavior
	if e.ID == canopyClaw {
		kind = canopyClaw
	}
	switch kind {
	case canopyClaw:
		drawClaw(d, e, w, h, fill)
	case content.BossCanopy:
		drawCrown(d, e, w, h, fill)
	case content.BossSundial:
		drawSundialHeart(d, e, w, h, fill)
	case content.BehaviorLeap:
		// A hunched flea on bent legs.
		d.SetFillColor(fill(colFlea))
		d.BeginPath().MoveTo(-w*0.4, -h*0.2).LineTo(-w*0.6, 0).MoveTo(w*0.1, -h*0.2).LineTo(-w*0.1, 0).Stroke()
		d.BeginPath().Ellipse(0, -h*0.55, w/2, h*0.45).Fill().Stroke()
		d.SetFillColor(colInk).BeginPath().Ellipse(f*w*0.28, -h*0.65, w*0.08, w*0.08).Fill()
	case content.BehaviorGuard:
		// A machine crab: a riveted shell on short legs, its shield plate held on its facing side.
		d.SetFillColor(fill(colShell)).BeginPath().
			MoveTo(-w/2, -h*0.25).QuadTo(-w/2, -h, 0, -h).QuadTo(w/2, -h, w/2, -h*0.25).ClosePath().Fill().Stroke()
		d.BeginPath()
		for _, x := range []float32{-0.35, -0.12, 0.12, 0.35} {
			d.MoveTo(x*w, -h*0.25).LineTo(x*w*1.2, 0)
		}
		d.Stroke()
		if e.Shielded {
			d.SetFillColor(fill(colRust)).BeginPath().RoundRect(f*w*0.42-w*0.09, -h*1.05, w*0.18, h*0.9, w*0.05).Fill().Stroke()
		}
	case content.BehaviorDive:
		// A ragged bird, wings swept back while it dives.
		up := float32(-0.6)
		if e.Phase == sim.EnemyAttack {
			up = 0.1
		}
		d.SetFillColor(fill(colFeather)).BeginPath().
			MoveTo(-f*w*0.1, -h*0.6).LineTo(-f*w*0.75, -h*(0.6-up)).LineTo(f*w*0.2, -h*0.45).ClosePath().Fill().Stroke()
		d.BeginPath().Ellipse(0, -h*0.5, w*0.35, h*0.3).Fill().Stroke()
		d.SetFillColor(colSack).BeginPath().
			MoveTo(f*w*0.3, -h*0.6).LineTo(f*w*0.55, -h*0.5).LineTo(f*w*0.3, -h*0.42).ClosePath().Fill().Stroke()
	case content.BossTideBell:
		// A bronze bell with a flared lip and a clapper, swinging while it winds up.
		if sg != nil {
			d.Rotate(0.08 * sway(sg.Age/2))
		}
		d.SetFillColor(fill(colBell)).BeginPath().
			MoveTo(-w/2, 0).QuadTo(-w*0.42, -h*0.2, -w*0.36, -h*0.6).QuadTo(-w*0.3, -h, 0, -h).
			QuadTo(w*0.3, -h, w*0.36, -h*0.6).QuadTo(w*0.42, -h*0.2, w/2, 0).ClosePath().Fill().Stroke()
		d.BeginPath().MoveTo(-w*0.4, -h*0.22).LineTo(w*0.4, -h*0.22).Stroke()
		d.SetFillColor(colInk).BeginPath().Ellipse(0, -h*0.04, w*0.07, w*0.07).Fill()
	case content.BossSurveyor:
		drawSurveyorHead(d, w, h, fill)
	case content.BossFloodgate:
		drawGateHead(d, w, h, fill)
	case content.BehaviorBurrow:
		if e.Hidden {
			// Under the sand only its bulge shows, rising through the windup.
			rise := float32(6)
			if sg != nil {
				rise += 30 * float32(sg.Age) / float32(max(sg.Windup, 1))
			}
			d.SetFillColor(colGround).BeginPath().
				MoveTo(-w*0.7, -h).QuadTo(0, -h-rise*2, w*0.7, -h).ClosePath().Fill().Stroke()
			return
		}
		// A flat ray with a whip tail.
		d.SetFillColor(fill(colRay)).BeginPath().
			MoveTo(-w/2, -h*0.4).QuadTo(0, -h*1.1, w/2, -h*0.4).QuadTo(0, 0, -w/2, -h*0.4).Fill().Stroke()
		d.BeginPath().MoveTo(-f*w*0.4, -h*0.4).QuadTo(-f*w*0.7, -h*0.1, -f*w*0.9, -h*0.5).Stroke()
	default:
		if !drawSaltEnemy(d, e, sg, fill) && !drawCanyonEnemy(d, e, sg, fill) && !drawForestEnemy(d, e, sg, fill) {
			drawCenterEnemy(d, e, sg, fill)
		}
	}
	if e.Hidden && (e.Wall != 0 || e.Behavior == content.BehaviorAmbush) {
		return
	}
	drawEnemyBar(d, e, zone)
}

// drawEnemyBar draws an enemy's health bar over it once hurt, and the placeholder mark of an enhanced one where zone has no parts for it to wear, from the middle of its foot.
func drawEnemyBar(d *core.Drawing, e sim.Enemy, zone *zoneAnim) {
	w, h := e.Box.W, e.Box.H
	if !e.Boss && e.MaxHealth > 0 && e.Health < e.MaxHealth {
		bw := max(w, 60)
		d.SetStrokeColor(colInk).SetLineWidth(outline)
		d.SetFillColor(colCloak).BeginPath().Rect(-bw/2, -h-24, bw, 10).Fill()
		d.SetFillColor(colHealth).FillRect(-bw/2, -h-24, bw*float32(e.Health)/float32(e.MaxHealth), 10)
		d.BeginPath().Rect(-bw/2, -h-24, bw, 10).Stroke()
	}
	if zone.enhancedArt() == nil {
		drawEnhancedMark(d, e)
	}
}

// bossFlash reports whether a hit has just landed on the boss's core.
func bossFlash(run *sim.Run) bool {
	for _, e := range run.Enemies() {
		if e.Boss {
			return e.SinceHit >= 0 && e.SinceHit < 4
		}
	}
	return false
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
func drawSlash(d *core.Drawing, h sim.Hero) {
	if h.Phase == sim.PhaseNone {
		return
	}
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	if h.Phase == sim.PhaseWindup {
		d.SetFillColor(colSteel).BeginPath().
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
	d.SetFillColor(colSteel).BeginPath().
		Arc(0, 0, r, a0, a1, false).
		Arc(-r*0.1, 0, r*0.9, a1, a0, true).ClosePath().Fill().Stroke()
	d.Restore()
}

// drawBlade draws the thrown boomerang blade as a spinning two-armed blade, faded when an afterimage threw it.
func drawBlade(d *core.Drawing, bl sim.Blade) {
	cx, cy := bl.Box.Center()
	s := bl.Box.W / 2
	d.Save()
	if bl.Echo {
		d.SetAlpha(0.55)
	}
	d.Translate(cx, cy)
	d.Rotate(float32(bl.Age) * 0.55)
	d.SetFillColor(colSteel).SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().
		MoveTo(-s, -s*0.2).QuadTo(0, -s*0.7, s, -s*0.2).LineTo(s*0.2, s*0.25).QuadTo(0, -s*0.05, -s*0.2, s*0.25).ClosePath().Fill().Stroke()
	d.BeginPath().Ellipse(0, 0, s*0.18, s*0.18).Stroke()
	d.Restore()
}

// drawSkill draws the skill's cooldown beside the health bar, a sundial whose face fills as it recharges, ringed once ready, and the name of the weapon held beside it.
func drawSkill(d *core.Drawing, h sim.Hero, w *content.Weapon) {
	const x, y, r = 448, 54, 24
	drawSkillArt(d, x, y, r, h.SkillCharge, h.SkillReady)
	d.SetTextAlign(core.TextAlignStart).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(tx(w.Name), x+r+20, y, hudFont)
}

// drawHealth draws the health bar in the top left corner, and with detail its numbers on it.
func drawHealth(d *core.Drawing, h sim.Hero, detail bool) {
	const x, y, w, ht = 48, 40, 360, 28
	share := float32(0)
	if h.MaxHealth > 0 && h.Health > 0 {
		share = float32(h.Health) / float32(h.MaxHealth)
	}
	drawHealthArt(d, x, y, w, share)
	if detail {
		d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle).SetFillColor(colCloak)
		d.FillText(fmt.Sprintf("%d/%d", h.Health, h.MaxHealth), x+w/2, y+ht/2, core.Font{Size: 22, Weight: core.FontWeightBold, Language: smallFont.Language})
	}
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
func drawDunes(d *core.Drawing, width, height, scroll, top, radius float32, c core.Color) {
	span := radius * 2.4
	start := -mod(scroll, span) - span
	d.SetFillColor(c).SetStrokeColor(colInk).SetLineWidth(outline)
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

// drawTiles draws the room's tiles in view, but those skip reports drawn otherwise: ground and the ground under water filled, with an outline only along the edges open to the air, and ledges as outlined planks. Salt crust and the water's surface are drawn over them by drawTerrain.
func drawTiles(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32, skip func(c, r int) bool) {
	if skip == nil {
		skip = func(int, int) bool { return false }
	}
	room := run.Room()
	rows := room.Rows()
	t := float32(room.TileSize)
	at := func(c, r int) byte {
		if r < 0 || r >= len(rows) || c < 0 || c >= len(rows[r]) {
			return content.GlyphGround
		}
		return rows[r][c]
	}
	// Past the room's walls and floor the ground goes on, where a margin or a lifted view shows it.
	c0, c1 := int(math.Floor(float64(camX/t)))-1, int((camX+vw)/t)+1
	r0, r1 := max(int(camY/t)-1, 0), int((camY+vh)/t)+1

	solid := func(c, r int) bool {
		gl := at(c, r)
		return gl == content.GlyphGround || gl == content.GlyphWater || gl == content.GlyphCrust || gl == content.GlyphHidden
	}
	d.SetFillColor(colGround)
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if gl := at(c, r); (gl == content.GlyphGround || gl == content.GlyphWater || gl == content.GlyphHidden) && !skip(c, r) {
				// Overlap neighbours by a hair so no seam shows between tiles.
				d.FillRect(float32(c)*t, float32(r)*t, t+0.5, t+0.5)
			}
		}
	}
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath()
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			if gl := at(c, r); gl != content.GlyphGround && gl != content.GlyphHidden || skip(c, r) {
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
		return at(c, r) == content.GlyphLedge && grid.TileFlagsAt(c, r)&physics.TileOneWay != 0 && !skip(c, r)
	}
	d.SetFillColor(colLedge)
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
func drawExit(d *core.Drawing, b physics.Box, open bool) {
	r := b.W / 2
	d.SetFillColor(colDoor).SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().
		MoveTo(b.X, b.Bottom()).LineTo(b.X, b.Y+r).
		QuadTo(b.X, b.Y, b.X+r, b.Y).QuadTo(b.Right(), b.Y, b.Right(), b.Y+r).
		LineTo(b.Right(), b.Bottom()).ClosePath().Fill().Stroke()
	if open {
		return
	}
	d.SetStrokeColor(colSteel).SetLineWidth(outline * 2).BeginPath()
	for i := 1; i <= 3; i++ {
		x := b.X + b.W*float32(i)/4
		d.MoveTo(x, b.Y+r/2).LineTo(x, b.Bottom())
	}
	d.Stroke()
}

// drawHero draws the hero, faded while a dodge makes it invulnerable and flickering while it recovers from a hit: Ilo's frame where a, its animation, is given, with what a weapon without frames yet holds drawn by code over her, or the placeholder figure without a.
func drawHero(d *core.Drawing, h sim.Hero, w *content.Weapon, a *heroAnim) {
	if h.Invulnerable || h.Recover > 0 && h.Recover/4%2 == 1 {
		d.Save()
		d.SetAlpha(0.45)
		defer d.Restore()
	}
	if a == nil || a.tier == nil {
		drawPlaceholderHero(d, h)
		drawWeapon(d, h, w)
		return
	}
	_, _, h.Facing = a.pose()
	drawIlo(d, h, a)
	if _, framed := a.art.weapons[w.ID]; !framed {
		drawWeapon(d, h, w)
		return
	}
	// The frames hold the weapon; code adds only the piercing arrow's charge, a signal the frames leave out.
	if h.Charging {
		b := h.Box
		cx, cy := b.Center()
		d.SetStrokeColor(colScarf).SetLineWidth(outline).BeginPath().Ellipse(cx+float32(h.Facing)*b.W*0.9, cy-b.H*0.1, b.W*0.4, b.W*0.4).Stroke()
	}
}

// drawPlaceholderHero draws the placeholder hero over its collision box: a cloaked body, a hooded head and a scarf trailing behind it.
func drawPlaceholderHero(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx := b.X + b.W/2
	head := b.W * 0.42
	headY := b.Y + head
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	// The scarf streams behind, higher when moving fast.
	lift := min(abs(h.VX)/400, 1) * head * 0.8
	d.SetFillColor(colScarf).BeginPath().
		MoveTo(cx, headY+head*0.6).LineTo(cx-f*b.W*0.9, headY+head*0.9-lift).LineTo(cx-f*b.W*0.8, headY+head*1.5-lift).LineTo(cx, headY+head*1.2).
		ClosePath().Fill().Stroke()
	d.SetFillColor(colCloak).BeginPath().RoundRect(b.X, headY+head*0.4, b.W, b.H-head*1.4, b.W*0.3).Fill().Stroke()
	d.BeginPath().Ellipse(cx, headY, head, head).Fill().Stroke()
	// The eye shows where the hero faces.
	d.SetFillColor(colInk).BeginPath().Ellipse(cx+f*head*0.45, headY, head*0.18, head*0.24).Fill()
}

// drawWeapon draws the placeholder of the weapon the hero holds.
func drawWeapon(d *core.Drawing, h sim.Hero, w *content.Weapon) {
	switch {
	case w.Attack == content.AttackArrow:
		drawAimed(d, h, drawBow)
	case w.Skill == content.SkillPoleVault:
		drawAimed(d, h, drawThrust)
	case w.Skill == content.SkillGroundSlam:
		drawAimed(d, h, drawHammer)
	case w.Skill == content.SkillFlyingHook:
		drawAimed(d, h, drawChain)
	case w.Skill == content.SkillEcho:
		drawAimed(d, h, drawFists)
	default:
		drawAimed(d, h, drawSlash)
	}
}

// drawAimed draws with draw a strike ahead of the hero, turned toward an up or down strike.
func drawAimed(d *core.Drawing, h sim.Hero, draw func(*core.Drawing, sim.Hero)) {
	if h.Aim != sim.AimAhead {
		cx, cy := h.Box.Center()
		d.Save()
		defer d.Restore()
		d.Translate(cx, cy).Rotate(-float32(h.Facing)*float32(h.Aim)*math.Pi/2).Translate(-cx, -cy)
		h = aimedAhead(h)
	}
	draw(d, h)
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
func drawThrust(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.X + s.W
		if f < 0 {
			tip = s.X
		}
		d.SetFillColor(colSteel).BeginPath().Rect(min(cx, tip), cy-s.H/4, abs(tip-cx), s.H/2).Fill().Stroke()
		d.BeginPath().MoveTo(tip, cy-s.H/2).LineTo(tip+f*s.H, cy).LineTo(tip, cy+s.H/2).ClosePath().Fill().Stroke()
	case sim.PhaseWindup:
		d.SetFillColor(colSteel).BeginPath().Rect(min(cx-f*b.W, cx+f*b.W*0.8), cy-5, b.W*1.8, 10).Fill().Stroke()
	default:
		// Upright, or leaning forward in the vault.
		lean := float32(0)
		if h.Hopping {
			lean = f * b.W
		}
		d.SetFillColor(colSteel).BeginPath().MoveTo(cx+f*b.W*0.4, b.Y-b.H*0.3).LineTo(cx+f*b.W*0.4+lean, b.Bottom()).Stroke()
	}
}

// drawBow draws the longbow before the hero, its string pulled back while a shot winds up or the piercing arrow charges.
func drawBow(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	x := cx + f*b.W*0.6
	pull := float32(0)
	if h.Phase == sim.PhaseWindup || h.Charging {
		pull = b.W * 0.5
	}
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(x, cy-b.H*0.45).QuadTo(x+f*b.W*0.6, cy, x, cy+b.H*0.45).Stroke()
	d.SetLineWidth(2).BeginPath().MoveTo(x, cy-b.H*0.45).LineTo(x-f*pull, cy).LineTo(x, cy+b.H*0.45).Stroke()
	if h.Charging {
		d.SetStrokeColor(colScarf).SetLineWidth(outline).BeginPath().Ellipse(x, cy, b.W*0.4, b.W*0.4).Stroke()
	}
}

// drawArrow draws an arrow along its flight, the piercing one long and in the scarf color, faded when an afterimage loosed it.
func drawArrow(d *core.Drawing, a sim.Arrow) {
	cx, cy := a.Box.Center()
	speed := float32(math.Hypot(float64(a.VX), float64(a.VY)))
	if speed == 0 {
		return
	}
	ux, uy := a.VX/speed, a.VY/speed
	n, c := float32(40), colSteel
	if a.Piercing {
		n, c = 90, colScarf
	}
	d.Save()
	if a.Echo {
		d.SetAlpha(0.55)
	}
	d.SetStrokeColor(colInk).SetLineWidth(outline).BeginPath().MoveTo(cx-ux*n, cy-uy*n).LineTo(cx+ux*n*0.6, cy+uy*n*0.6).Stroke()
	tx, ty := cx+ux*n*0.6, cy+uy*n*0.6
	d.SetFillColor(c).BeginPath().MoveTo(tx+ux*16, ty+uy*16).LineTo(tx-uy*9, ty+ux*9).LineTo(tx+uy*9, ty-ux*9).ClosePath().Fill().Stroke()
	d.Restore()
}

// drawHammer draws the wreck hammer: a heavy salvage block on a shaft, raised back during windup and smashed across the strike box while active.
func drawHammer(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.Right()
		if f < 0 {
			tip = s.X
		}
		d.BeginPath().MoveTo(cx, cy).LineTo(tip-f*26, cy).Stroke()
		d.SetFillColor(colRust).BeginPath().RoundRect(tip-f*26-22, cy-36, 44, 72, 6).Fill().Stroke()
	case sim.PhaseWindup:
		hx, hy := cx-f*b.W*0.7, b.Y-b.H*0.25
		d.BeginPath().MoveTo(cx, cy).LineTo(hx, hy).Stroke()
		d.SetFillColor(colRust).BeginPath().RoundRect(hx-20, hy-24, 40, 48, 6).Fill().Stroke()
	default:
		hx, hy := cx-f*b.W*0.45, b.Y+b.H*0.15
		d.BeginPath().MoveTo(cx+f*b.W*0.25, b.Bottom()-b.H*0.25).LineTo(hx, hy).Stroke()
		d.SetFillColor(colRust).BeginPath().RoundRect(hx-18, hy-16, 36, 32, 5).Fill().Stroke()
	}
}

// drawChain draws the hook chain: coiled at the hero's side between hits, drawn back during windup and lashed across the strike box while active.
func drawChain(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	switch h.Phase {
	case sim.PhaseActive:
		s := h.Strike
		tip := s.Right()
		if f < 0 {
			tip = s.X
		}
		d.BeginPath().MoveTo(cx, cy).LineTo(tip-f*18, cy).Stroke()
		d.SetFillColor(colSteel).BeginPath().MoveTo(tip, cy).LineTo(tip-f*22, cy-14).LineTo(tip-f*14, cy).LineTo(tip-f*22, cy+14).ClosePath().Fill().Stroke()
	case sim.PhaseWindup:
		d.SetFillColor(colSteel).BeginPath().Ellipse(cx-f*b.W*0.55, cy, 12, 12).Fill().Stroke()
	default:
		d.SetFillColor(colSteel).BeginPath().Ellipse(cx+f*b.W*0.35, cy+b.H*0.1, 10, 10).Fill().Stroke()
	}
}

// drawFists draws the gnomon blade's gauntlets: raised before the hero between hits, drawn back during the windup and thrown across the strike box while active, alternating hands from hit to hit.
func drawFists(d *core.Drawing, h sim.Hero) {
	b := h.Box
	f := float32(h.Facing)
	cx, cy := b.Center()
	// Odd hits throw the near hand a little lower than the far one.
	y := cy - b.H*0.08
	if h.Hit%2 == 0 {
		y = cy + b.H*0.08
	}
	d.SetStrokeColor(colInk).SetLineWidth(outline).SetFillColor(colSteel)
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
		d.SetStrokeColor(colScarf).BeginPath().MoveTo(fx+f*20, y-18).LineTo(fx+f*30, y).LineTo(fx+f*20, y+18).Stroke()
	case sim.PhaseWindup:
		d.BeginPath().RoundRect(cx-f*b.W*0.45-14, y-12, 28, 24, 8).Fill().Stroke()
	default:
		d.BeginPath().RoundRect(cx+f*b.W*0.45-13, cy-b.H*0.12-11, 26, 22, 8).Fill().Stroke()
		d.BeginPath().RoundRect(cx+f*b.W*0.2-13, cy-11, 26, 22, 8).Fill().Stroke()
	}
}

// drawAfterimage draws a gnomon blade's afterimage as a faded copy of the hero in the hit it repeats, fainter once it stops taking in the hero's attacks: its art where hero's frames name it, else a placeholder figure.
func drawAfterimage(d *core.Drawing, a sim.Afterimage, w *content.Weapon, hero *heroAnim) {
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
	if w.Skill == content.SkillEcho && drawAfterimageArt(d, a, hero) {
		return
	}
	drawPlaceholderHero(d, a.Pose)
	drawWeapon(d, a.Pose, w)
}

// drawShockwave draws a ground slam's shockwave running along the floor, faded when an afterimage sent it.
func drawShockwave(d *core.Drawing, sw sim.Shockwave) {
	b := sw.Box
	f := float32(sw.Dir)
	cx := b.X + b.W/2
	d.Save()
	if sw.Echo {
		d.SetAlpha(0.55)
	}
	d.SetFillColor(colRust).SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(cx-f*b.W*0.7, b.Bottom()).
		QuadTo(cx-f*b.W*0.2, b.Y+b.H*0.2, cx+f*b.W*0.4, b.Y).
		QuadTo(cx+f*b.W*0.25, b.Y+b.H*0.55, cx+f*b.W*0.65, b.Bottom()).
		ClosePath().Fill().Stroke()
	d.Restore()
}

// drawHook draws the hook chain's flying hook line and barbed tip, faded when an afterimage threw it.
func drawHook(d *core.Drawing, hk sim.Hook) {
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
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.BeginPath().MoveTo(hk.FromX, hk.FromY).LineTo(hk.TipX, hk.TipY).Stroke()
	c := colSteel
	if hk.Latched {
		c = colScarf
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
func drawTower(d *core.Drawing, b sim.Boss, sg *sim.Signal) {
	t, l := b.Frame, b.Emitter
	cx := t.X + t.W/2
	d.SetStrokeColor(colInk).SetLineWidth(outline)
	d.SetFillColor(colTower).BeginPath().
		MoveTo(t.X, t.Bottom()).LineTo(t.X+t.W*0.18, l.Bottom()).LineTo(t.Right()-t.W*0.18, l.Bottom()).LineTo(t.Right(), t.Bottom()).
		ClosePath().Fill().Stroke()
	// The dark arch the bell hangs in while aloft.
	arch := b.Core.W * 0.7
	top := t.Bottom() - (t.Bottom()-b.Core.Y)*1.15
	if b.Open {
		top = t.Bottom() - b.Core.H*3.6
	}
	d.SetFillColor(colDoor).BeginPath().
		MoveTo(cx-arch, t.Bottom()).LineTo(cx-arch, top+arch).QuadTo(cx-arch, top, cx, top).
		QuadTo(cx+arch, top, cx+arch, top+arch).LineTo(cx+arch, t.Bottom()).ClosePath().Fill().Stroke()
	line, width := signalOutline(sg)
	d.SetStrokeColor(line).SetLineWidth(width)
	d.SetFillColor(colSand).BeginPath().RoundRect(l.X+l.W*0.12, l.Y+l.H*0.2, l.W*0.76, l.H*0.8, l.W*0.08).Fill().Stroke()
	d.BeginPath().MoveTo(l.X, l.Y+l.H*0.2).LineTo(cx, l.Y-l.H*0.25).LineTo(l.Right(), l.Y+l.H*0.2).ClosePath().Fill().Stroke()
}

// drawShadow darkens the ground under a strike falling from above, growing as its windup runs out.
func drawShadow(d *core.Drawing, sg sim.Signal) {
	z := sg.Zone
	k := 0.4 + 0.6*float32(sg.Age)/float32(max(sg.Windup, 1))
	d.Save()
	d.SetAlpha(0.45)
	d.SetFillColor(colInk).BeginPath().Ellipse(z.X+z.W/2, z.Bottom(), z.W/2*k, 14*k).Fill()
	d.Restore()
}

// drawHazard draws a boss's hazard: a crest of sand running along the ground, a column of sand pouring down, a laser, a gate, the canopy's branches and roots, or the sundial's gnomon, light and bullets.
func drawHazard(d *core.Drawing, h sim.Hazard) {
	if laser(h.Source) {
		drawLaser(d, h)
		return
	}
	if gateLeaf(h.Source) {
		drawGateLeaf(d, h)
		return
	}
	if canopyHazard(h.Source) {
		drawCanopyHazard(d, h)
		return
	}
	if shade(h.Source) {
		// The shadow lies under everything, drawn with the sundial.
		return
	}
	if sundialHazard(h.Source) {
		drawSundialHazard(d, h)
		return
	}
	b := h.Box
	d.SetFillColor(colSand).SetStrokeColor(colInk).SetLineWidth(outline)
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
	const w, ht, y = 600, 22, 190
	x := (vw - w) / 2
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle)
	d.SetFillColor(colInk).FillText(tx(b.Name), vw/2, y-34, hudFont)
	share := float32(0)
	if b.MaxHealth > 0 && b.Health > 0 {
		share = float32(b.Health) / float32(b.MaxHealth)
	}
	drawBossHealthArt(d, x, y, w, ht, share)
}

// markerInset is how far inside the view's edge the marker of an attack winding up off screen stands, and markerSize how long it points, in game points.
const markerInset, markerSize = 36, 30

// threatMarker is where the marker of an attack winding up off screen stands in the view, and the angle it points at the attacker.
type threatMarker struct {
	x, y, angle float32
	sg          sim.Signal
}

// threatMarkers returns a marker at the edge of view nearest each attacker winding up with neither it nor its danger zone in view, kept above the bottom clear game points of the view.
func threatMarkers(signals []sim.Signal, view physics.Box, clear float32) []threatMarker {
	var ms []threatMarker
	for _, sg := range signals {
		if overlapsBox(sg.Attacker, view) || overlapsBox(sg.Zone, view) {
			continue
		}
		ax, ay := sg.Attacker.Center()
		x := min(max(ax-view.X, markerInset), view.W-markerInset)
		y := min(max(ay-view.Y, markerInset), max(view.H-clear, 2*markerInset)-markerInset)
		ms = append(ms, threatMarker{x: x, y: y, angle: float32(math.Atan2(float64(ay-view.Y-y), float64(ax-view.X-x))), sg: sg})
	}
	return ms
}

// drawThreatMarkers draws the markers of attacks winding up off view as arrows in the signal's color, flashing at the windup's start and firming as it runs out.
func drawThreatMarkers(d *core.Drawing, signals []sim.Signal, view physics.Box, clear float32, step int) {
	for _, m := range threatMarkers(signals, view, clear) {
		fill := colSignal
		if m.sg.Age < signalFlash && step%2 == 0 {
			fill = colFlash
		}
		d.Save()
		d.Translate(m.x, m.y).Rotate(m.angle)
		d.SetAlpha(0.6 + 0.4*float32(m.sg.Age)/float32(max(m.sg.Windup, 1)))
		d.SetFillColor(fill).SetStrokeColor(colInk).SetLineWidth(outline)
		d.BeginPath().MoveTo(markerSize/2, 0).LineTo(-markerSize/2, -markerSize/2).LineTo(-markerSize/4, 0).LineTo(-markerSize/2, markerSize/2).ClosePath().Fill().Stroke()
		d.Restore()
	}
}

// overlapsBox reports that a and b share some area.
func overlapsBox(a, b physics.Box) bool {
	return !a.Empty() && !b.Empty() && a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}
