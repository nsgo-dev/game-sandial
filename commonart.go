package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The world's parts of art/common.
const (
	partProjectiles = "common-projectiles"
	partEffects     = "common-effects"
	partRooms       = "common-rooms"
)

// echoAlpha is how faint a blade, arrow, wave or hook an afterimage sent shows.
const echoAlpha = 0.55

// drawBladeArt draws the thrown salvage knife spinning through its four quarter turns, false without its art.
func drawBladeArt(d *core.Drawing, bl sim.Blade) bool {
	name := fmt.Sprintf("boomerang-%02d", bl.Age/2%4+1)
	if !kit.has(partProjectiles, name) {
		return false
	}
	cx, cy := bl.Box.Center()
	d.Save()
	defer d.Restore()
	if bl.Echo {
		d.SetAlpha(echoAlpha)
	}
	w, _ := kit.size(partProjectiles, name)
	return kit.centered(d, partProjectiles, name, cx, cy, 2*bl.Box.W/w)
}

// drawArrowArt draws an arrow turned along its flight, false without its art.
func drawArrowArt(d *core.Drawing, a sim.Arrow) bool {
	name := "arrow"
	if a.Piercing {
		name = "piercing-arrow"
	}
	if !kit.has(partProjectiles, name) || a.VX == 0 && a.VY == 0 {
		return false
	}
	cx, cy := a.Box.Center()
	d.Save()
	defer d.Restore()
	if a.Echo {
		d.SetAlpha(echoAlpha)
	}
	d.Translate(cx, cy).Rotate(float32(math.Atan2(float64(a.VY), float64(a.VX))))
	return kit.centered(d, partProjectiles, name, 0, 0, 1)
}

// drawShockwaveArt draws a ground slam's wave standing on the floor and running its way, rising and breaking as it goes, false without its art.
func drawShockwaveArt(d *core.Drawing, sw sim.Shockwave) bool {
	b := sw.Box
	name := fmt.Sprintf("shockwave-%02d", int(math.Abs(float64(b.X))/48)%2+1)
	w, h := kit.size(partProjectiles, name)
	if w == 0 {
		return false
	}
	d.Save()
	defer d.Restore()
	if sw.Echo {
		d.SetAlpha(echoAlpha)
	}
	s := 2 * b.H / h
	return kit.draw(d, partProjectiles, name, b.X+b.W/2, b.Bottom(), w/2, h, s*float32(sw.Dir), s)
}

// hookTip and hookRing are where the hook's point and the ring the chain joins stand on its art, in 4K pixels; chainLink is how far along x the chain repeats.
var (
	hookTip  = [2]float32{90, 27}
	hookRing = [2]float32{6, 27}
)

const chainLink = 40

// drawHookArt draws the hook chain's flying hook, its point at the tip, and the chain from her hand to its ring, false without its art.
func drawHookArt(d *core.Drawing, hk sim.Hook) bool {
	if !kit.has(partProjectiles, "hook") || !kit.has(partProjectiles, "chain") {
		return false
	}
	dx, dy := hk.TipX-hk.FromX, hk.TipY-hk.FromY
	dist := float32(math.Hypot(float64(dx), float64(dy)))
	if dist < 1 {
		return true
	}
	d.Save()
	defer d.Restore()
	if hk.Echo {
		d.SetAlpha(echoAlpha)
	}
	d.Translate(hk.FromX, hk.FromY).Rotate(float32(math.Atan2(float64(dy), float64(dx))))
	ring := dist - (hookTip[0]-hookRing[0])/2
	_, ch := kit.size(partProjectiles, "chain")
	for x := float32(0); x < ring; x += chainLink / 2 {
		kit.draw(d, partProjectiles, "chain", x, 0, 0, ch/2, 1, 1)
	}
	kit.draw(d, partProjectiles, "hook", dist, 0, hookTip[0], hookTip[1], 1, 1)
	return true
}

// afterimageDir is the folder of the gnomon blade's afterimage frames in the effects atlas.
const afterimageDir = "afterimage/"

// drawAfterimageArt draws a gnomon blade's afterimage in the frame of the hit it repeats, on Ilo's canvas and pivot, or resting in the last frame of the combo's first hit, false when the weapon held has no afterimage frames.
func drawAfterimageArt(d *core.Drawing, a sim.Afterimage, hero *heroAnim) bool {
	if hero == nil {
		return false
	}
	p := a.Pose
	name, frame := "gnomon-attack1", 1
	if p.Phase != sim.PhaseNone {
		name = swingClip("gnomon", p)
	}
	c := hero.art.clips[name]
	if c == nil {
		return false
	}
	if p.Phase != sim.PhaseNone {
		frame, _ = c.frameAt(p.SwingAge, -1)
	}
	file := afterimageDir + strings.TrimSuffix(c.frameName(frame), ".png")
	if !kit.has(partEffects, file) {
		return false
	}
	x, y := p.Box.Center()
	if !c.Hips {
		y = p.Box.Bottom()
	}
	facing := float32(1)
	if p.Facing < 0 {
		facing = -1
	}
	return kit.draw(d, partEffects, file, x, y, c.Pivot[0], c.Pivot[1], facing, 1)
}

// drawShellArt draws the salt shell around the hero while she holds one.
func drawShellArt(d *core.Drawing, h sim.Hero) {
	if h.Shells <= 0 {
		return
	}
	cx, cy := h.Box.Center()
	kit.centered(d, partEffects, "salt-shell", cx, cy, 1)
}

// drawQuicksandArt draws a quicksand pit across the box b, its oval on the ground line, false without its art.
func drawQuicksandArt(d *core.Drawing, b physics.Box) bool {
	w, _ := kit.size(partEffects, "quicksand")
	if w == 0 {
		return false
	}
	return kit.centered(d, partEffects, "quicksand", b.X+b.W/2, b.Bottom(), 2*b.W/w)
}

// drawSandstormArt draws a sandstorm patch over the box b, scrolling with step and faded at its edges by its own art, false without it.
func drawSandstormArt(d *core.Drawing, b physics.Box, step int) bool {
	if !kit.has(partEffects, "sandstorm") {
		return false
	}
	d.Save()
	defer d.Restore()
	d.BeginPath().Rect(b.X, b.Y, b.W, b.H).Clip().BeginPath()
	d.SetAlpha(0.8)
	off := float32(step*4%int(max(b.W, 1))) - b.W
	for k := range 2 {
		kit.boxed(d, partEffects, "sandstorm", b.X+off+float32(k)*b.W, b.Y, b.W, b.H)
	}
	return true
}

// drawFogArt draws a cloud of spore fog over b as three overlapping clouds, as faint as alpha, false without its art.
func drawFogArt(d *core.Drawing, b physics.Box, alpha float32) bool {
	if !kit.has(partEffects, "poison-fog") {
		return false
	}
	d.Save()
	defer d.Restore()
	d.SetAlpha(alpha)
	for _, c := range [][3]float32{{0.3, 0.7, 0.6}, {0.7, 0.65, 0.65}, {0.5, 0.45, 0.7}} {
		w := b.W * c[2]
		kit.boxed(d, partEffects, "poison-fog", b.X+b.W*c[0]-w/2, b.Y+b.H*c[1]-w*0.36, w, w*0.73)
	}
	return true
}

// drawStatusArt marks a slowed enemy with its badge beside its health bar and its rust stacks in a row over it, from the middle of its foot, false without the art.
func drawStatusArt(d *core.Drawing, e sim.Enemy) bool {
	if !kit.has(partEffects, "slow") || !kit.has(partEffects, "rust-stack") {
		return false
	}
	b := e.Box
	cx := b.X + b.W/2
	if e.Slowed || e.Rooted {
		bw := max(b.W, 60)
		kit.centered(d, partEffects, "slow", cx-bw/2-20, b.Y-19, 0.6)
	}
	const step = 22
	x := cx - float32(e.Rust-1)*step/2
	for i := range e.Rust {
		kit.centered(d, partEffects, "rust-stack", x+float32(i)*step, b.Y-44, 1)
	}
	return true
}

// roomProps are the props of art/common's rooms the code draws, the event figures under events/ named after their event's id.
func roomProps(c *content.Content) []string {
	names := []string{"shop", "camp", "chest", "chest-open", "challenge-gate", "challenge-gate-open"}
	for _, e := range c.Events {
		names = append(names, eventFigure(e.ID))
	}
	return names
}

// eventFigure is the frame of the figure standing for event id.
func eventFigure(id string) string { return "events/" + strings.ReplaceAll(id, "_", "-") }

// placeEvent picks the event figure standing at an event place, by its column: the run draws which event a place holds only once the hero reaches it, so the figure stands for one of them.
func placeEvent(c *content.Content, x, tile float32) string {
	if len(c.Events) == 0 {
		return ""
	}
	i := int(x / max(tile, 1))
	return eventFigure(c.Events[i%len(c.Events)].ID)
}

// drawRoomProp draws a room prop of art/common standing on ground at x, false without its art.
func drawRoomProp(d *core.Drawing, name string, x, ground float32) bool {
	return name != "" && kit.standing(d, partRooms, name, x, ground, 1)
}
