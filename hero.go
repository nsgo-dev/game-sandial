package main

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
	"go.yaml.in/yaml/v3"
)

// animationsFile is Ilo's animation table in data/.
const animationsFile = "animations.yaml"

// clip is one of Ilo's animations: its canvas and pivot in 4K pixels, and its frame times in milliseconds, where 0 holds the frame until the state playing it moves on.
type clip struct {
	Name   string     `yaml:"name"`
	Canvas [2]float32 `yaml:"canvas"`
	Pivot  [2]float32 `yaml:"pivot"`
	MS     []int      `yaml:"ms"`
	Loop   bool       `yaml:"loop"`
	// Hips pins the pivot to the middle of the hero's box instead of her feet, as the air strikes are drawn.
	Hips bool `yaml:"hips"`
	// Cues name what lets go of each of an enemy's holds in turn.
	Cues []string `yaml:"cues"`
}

// frameName is the name of frame i of c in the atlases, as the art names its files.
func (c *clip) frameName(i int) string { return fmt.Sprintf("%s-%02d.png", c.Name, i+1) }

// frameAt returns the frame shown age steps into c, its hold, if it has one, released released steps in or not at all when released is negative, and whether c has run out.
func (c *clip) frameAt(age, released int) (frame int, done bool) {
	if released < 0 {
		return c.frameCued(age, nil)
	}
	return c.frameCued(age, []int{released, released})
}

// frameCued returns the frame shown age steps into c, each of its holds let go at the step in cues that matches it in order, or held when cues runs out, and whether c has run out.
func (c *clip) frameCued(age int, cues []int) (frame int, done bool) {
	const stepMS = 1000.0 / sim.StepRate
	if c.Loop {
		total := 0
		for _, ms := range c.MS {
			total += ms
		}
		age %= max(int(float64(total)/stepMS+0.5), 1)
	}
	t := float64(age) * stepMS
	held := 0
	for i, ms := range c.MS {
		if ms == 0 {
			if held >= len(cues) || i == len(c.MS)-1 {
				return i, false
			}
			t = float64(age-cues[held]) * stepMS
			held++
			continue
		}
		if t < float64(ms)-0.001 {
			return i, false
		}
		t -= float64(ms)
	}
	return len(c.MS) - 1, true
}

// iloArt is Ilo's animations and the atlas of each resolution tier.
type iloArt struct {
	clips map[string]*clip
	// weapons names each framed weapon's prefix, as knife for the dagger.
	weapons map[string]string
	// tiers are the atlases from the sharpest down.
	tiers []atlasTier
}

// atlasTier is an atlas of the art at density pixels per game point.
type atlasTier struct {
	density float32
	atlas   *sprite.Atlas
}

//go:embed resources/atlases/*.json
var atlasFS embed.FS

// tierSuffixes name the atlases go tool game assets packs of a set of art, from the 4K sources and the tiers tools/arttiers scales from them, with the pixels per game point of each, from the sharpest down.
var tierSuffixes = []struct {
	suffix  string
	density float32
}{{"4k", 2}, {"1080", 1}, {"540", 0.5}}

// loadTiers reads the atlas name of every tier; the images load when first drawn, so only the tier in use is loaded.
func loadTiers(name string) ([]atlasTier, error) {
	var tiers []atlasTier
	for _, t := range tierSuffixes {
		file := name + "-" + t.suffix
		js, err := atlasFS.ReadFile("resources/atlases/" + file + ".json")
		if err != nil {
			return nil, err
		}
		a, err := sprite.LoadAtlas(core.Src("asset:atlases/"+file+".png"), js)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		tiers = append(tiers, atlasTier{density: t.density, atlas: a})
	}
	return tiers, nil
}

// tierIndex returns the tier for a screen showing pixels device pixels per game point: the least dense that is still as sharp as the screen, and never the 4K one on a device of the low quality preset, which saves its memory.
func tierIndex(pixels float32, low bool) int {
	best := 0
	for i, t := range tierSuffixes {
		if t.density >= pixels {
			best = i
		}
	}
	if low && tierSuffixes[best].density > 1 && best+1 < len(tierSuffixes) {
		best++
	}
	return best
}

// loadIlo reads the animation table and the atlases' frames.
func loadIlo() (*iloArt, error) {
	table, err := readAnimations()
	if err != nil {
		return nil, err
	}
	art := &iloArt{clips: map[string]*clip{}, weapons: table.Weapons}
	for _, c := range table.Animations {
		if err := c.check(); err != nil {
			return nil, err
		}
		art.clips[c.Name] = c
	}
	if art.tiers, err = loadTiers("ilo"); err != nil {
		return nil, err
	}
	for _, t := range art.tiers {
		for _, c := range art.clips {
			for i := range c.MS {
				if _, ok := t.atlas.Frames[c.frameName(i)]; !ok {
					return nil, fmt.Errorf("an ilo atlas has no frame %s", c.frameName(i))
				}
			}
		}
	}
	return art, nil
}

// animationTable is data/animations.yaml: Ilo's animations and the weapons they frame, and the framed enemies'.
type animationTable struct {
	Version    int               `yaml:"version"`
	Animations []*clip           `yaml:"animations"`
	Weapons    map[string]string `yaml:"weapons"`
	Enemies    []*enemyFrames    `yaml:"enemies"`
}

func readAnimations() (*animationTable, error) {
	raw, err := fs.ReadFile(data.FS, animationsFile)
	if err != nil {
		return nil, err
	}
	var table animationTable
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&table); err != nil {
		return nil, fmt.Errorf("data/%s: %w", animationsFile, err)
	}
	return &table, nil
}

// check refuses a clip without frames or a canvas.
func (c *clip) check() error {
	if len(c.MS) == 0 || c.Canvas[0] <= 0 || c.Canvas[1] <= 0 {
		return fmt.Errorf("data/%s: %s needs frames and a canvas", animationsFile, c.Name)
	}
	return nil
}

// tier returns the atlas for a screen showing pixels device pixels per game point, as tierIndex picks it.
func (art *iloArt) tier(pixels float32, low bool) *atlasTier {
	return &art.tiers[tierIndex(pixels, low)]
}

// heroAnim plays Ilo's animations from what can be seen of the hero each step, as presentation only.
type heroAnim struct {
	art  *iloArt
	tier *atlasTier
	// clip is the animation playing, age the steps it has played, released when its hold was let go or -1, and facing the way it faces: the hero's for movement, held from the start of an attack or skill.
	clip     *clip
	age      int
	released int
	facing   int
	// action reports an attack, skill, dash or hurt, which plays to its end over movement; airFrame is the frame of jump-air, rising or falling.
	action   bool
	airFrame int
	// The hero as it was the step before, to tell when things start.
	wasGrounded, wasDashing, wasCharging, inSwing bool
	lastSwingAge                                  int
	// bouncing reports the rebound of a down strike playing, held while she rises.
	bouncing bool
}

func newHeroAnim(art *iloArt) *heroAnim {
	a := &heroAnim{art: art}
	a.reset()
	return a
}

// reset starts idle, as a new run does.
func (a *heroAnim) reset() {
	*a = heroAnim{art: a.art, tier: a.tier, wasGrounded: true}
	a.play("idle", 1, false)
}

// play starts clip name facing facing, as an action or as movement.
func (a *heroAnim) play(name string, facing int, action bool) {
	a.clip, a.age, a.released, a.facing, a.action = a.art.clips[name], 0, -1, facing, action
}

// keep plays clip name as movement, carrying on if it already plays.
func (a *heroAnim) keep(name string, facing int) {
	if a.clip.Name != name || a.action {
		a.play(name, facing, false)
		return
	}
	a.age++
	a.facing = facing
}

// weaponClip returns the animation of the framed weapon prefix that skill kind starts.
func weaponClip(prefix, skill string) string {
	switch skill {
	case content.SkillBoomerang:
		return prefix + "-boomerang"
	case content.SkillPoleVault:
		return prefix + "-vault"
	case content.SkillPiercingArrow:
		return prefix + "-release"
	case content.SkillGroundSlam:
		return prefix + "-slam"
	case content.SkillFlyingHook:
		return prefix + "-hook"
	case content.SkillEcho:
		return prefix + "-echo"
	}
	return ""
}

// swingClip returns the animation of the hit h swings with the weapon of prefix.
func swingClip(prefix string, h sim.Hero) string {
	switch h.Aim {
	case sim.AimUp:
		return prefix + "-up"
	case sim.AimDown:
		return prefix + "-down"
	}
	switch prefix {
	case "knife":
		return fmt.Sprintf("knife-attack%d", min(max(h.Hit, 1), 3))
	case "gnomon":
		// The four-hit combo plays attack1, attack2, attack1, then attack3 as the finisher.
		return fmt.Sprintf("gnomon-attack%d", [...]int{1, 1, 2, 1, 3}[min(max(h.Hit, 1), 4)])
	}
	return prefix + "-attack"
}

// step moves the animation on by one step of run.
func (a *heroAnim) step(run *sim.Run) {
	h := run.Hero()
	w := run.Weapon()
	prefix, framed := a.art.weapons[w.ID]
	defer func() {
		a.wasGrounded, a.wasDashing, a.wasCharging = h.Grounded, h.Dashing, h.Charging
	}()
	if h.Held {
		// Stopped time stops her too.
		return
	}
	if run.State() == sim.Dead {
		if a.clip.Name != "death" {
			a.play("death", a.facing, true)
			return
		}
		a.age++
		return
	}
	hurt, skill, airJump, bounce := false, false, false, false
	for _, e := range run.Events() {
		switch {
		case e.Kind == sim.EventBounce && e.Source == w.ID:
			bounce = true
		case e.Kind == sim.EventHurt:
			hurt = true
		case e.Kind == sim.EventAirJump:
			airJump = true
		case e.Kind == sim.EventSkill && e.Source == w.ID:
			skill = true
		}
	}
	if h.Grabbed {
		a.play("hurt", h.Facing, true)
		return
	}
	if bounceClip := a.art.clips[prefix+"-bounce"]; framed && bounceClip != nil {
		switch {
		case bounce:
			a.play(bounceClip.Name, h.Facing, true)
			a.bouncing = true
			return
		case a.bouncing && a.clip == bounceClip && !h.Grounded && h.VY < 0 && !hurt && !h.Dashing:
			// The rebound holds its last frame while she rises, over the rest of the swing.
			a.age++
			return
		}
	}
	a.bouncing = false
	if framed && h.Phase != sim.PhaseNone {
		name := swingClip(prefix, h)
		if !a.inSwing || h.SwingAge < a.lastSwingAge || a.clip.Name != name {
			a.play(name, h.Facing, true)
		}
		// The frames follow the swing's own steps, which hit stop holds.
		a.age, a.inSwing, a.lastSwingAge = h.SwingAge, true, h.SwingAge
		return
	}
	a.inSwing = false
	switch {
	case framed && skill && weaponClip(prefix, w.Skill) != "":
		a.play(weaponClip(prefix, w.Skill), h.Facing, true)
		return
	case framed && h.Charging && !a.wasCharging:
		a.play(prefix+"-charge", h.Facing, true)
		return
	case h.Dashing && !a.wasDashing:
		a.play("dash", h.Facing, true)
		return
	case hurt:
		a.play("hurt", h.Facing, true)
		return
	}
	if a.action {
		landed := h.Grounded && !h.Hopping
		switch {
		case a.clip == a.art.clips[prefix+"-charge"] && !h.Charging:
			a.action = false
		case a.released < 0 && landed && (a.clip.Name == prefix+"-boomerang" || a.clip.Name == prefix+"-vault"):
			a.released = a.age
		case a.released < 0 && a.clip.Name == prefix+"-hook" && !h.Hooking && !ownHook(run):
			a.released = a.age
		}
		if a.action {
			a.age++
			if _, done := a.clip.frameAt(a.age, a.released); !done {
				return
			}
			a.action = false
		}
	}
	const runSpeed = 40
	switch {
	case !h.Grounded:
		takeoff := a.clip.Name == "jump-takeoff" && !a.action
		if (a.wasGrounded || airJump) && h.VY < 0 {
			// A jump in the air takes off again.
			a.play("jump-takeoff", h.Facing, false)
			return
		}
		if takeoff && h.VY < 0 {
			a.keep("jump-takeoff", h.Facing)
			if _, done := a.clip.frameAt(a.age, -1); !done {
				return
			}
		}
		a.airFrame = 0
		if h.VY >= 0 {
			a.airFrame = 1
		}
		a.keep("jump-air", h.Facing)
	case !a.wasGrounded:
		a.play("jump-land", h.Facing, false)
	case a.clip.Name == "jump-land":
		a.keep("jump-land", h.Facing)
		if _, done := a.clip.frameAt(a.age, -1); done {
			a.play("idle", h.Facing, false)
		}
	case abs(h.VX) > runSpeed:
		a.keep("run", h.Facing)
	default:
		a.keep("idle", h.Facing)
	}
}

// ownHook reports whether the hero's own flying hook, not an afterimage's, is out.
func ownHook(run *sim.Run) bool {
	for _, hk := range run.Hooks() {
		if !hk.Echo {
			return true
		}
	}
	return false
}

// pose returns the animation and frame to draw and the way she faces.
func (a *heroAnim) pose() (*clip, int, int) {
	if a.clip.Name == "jump-air" {
		return a.clip, a.airFrame, a.facing
	}
	i, _ := a.clip.frameAt(a.age, a.released)
	return a.clip, i, a.facing
}

// drawIlo draws the frame the animation is at over the hero's box, at its pivot: her feet on the bottom of the box, or her hips at its middle in an air strike, mirrored to face left.
func drawIlo(d *core.Drawing, h sim.Hero, a *heroAnim) {
	c, i, facing := a.pose()
	f, ok := a.tier.atlas.Frames[c.frameName(i)]
	if !ok || f.Width <= 0 || f.Height <= 0 {
		return
	}
	x, y := h.Box.Center()
	if !c.Hips {
		y = h.Box.Bottom()
	}
	if facing == 0 {
		facing = 1
	}
	// The frames are drawn for 4K, two pixels a game point; kx and ky take a tier's pixels back to 4K ones.
	kx, ky := c.Canvas[0]/f.Width, c.Canvas[1]/f.Height
	d.Save()
	d.Translate(x, y).Scale(float32(facing)*0.5, 0.5)
	d.DrawImageFrom(a.tier.atlas.Image, f.X, f.Y, f.W, f.H, f.OffsetX*kx-c.Pivot[0], f.OffsetY*ky-c.Pivot[1], f.W*kx, f.H*ky)
	d.Restore()
}
