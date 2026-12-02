package main

import (
	"bytes"
	"fmt"
	"hash/fnv"
	"io/fs"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/content"
	"github.com/oneo-me/game-test-02/data"
	"github.com/oneo-me/game-test-02/sim"
	"go.yaml.in/yaml/v3"
)

// A zone's art is packed into one atlas per part, each named <zone>-<part> and built for every tier, as game.yaml lists them.
const (
	partEnemies = "enemies"
	partBoss    = "boss"
	partTiles   = "tiles"
	partProps   = "props"
	partScene   = "scene"
)

var zoneParts = []string{partEnemies, partBoss, partTiles, partProps, partScene}

// scenesFile is the table of the zones' scenes in data/.
const scenesFile = "scenes.yaml"

// enemyFrames is one framed enemy's animations, from data/animations.yaml.
type enemyFrames struct {
	ID   string `yaml:"id"`
	Zone string `yaml:"zone"`
	Dir  string `yaml:"dir"`
	// Anchor back pins the pivot to the back of the hurtbox, as the rust crab guard reaches forward from it.
	Anchor string  `yaml:"anchor"`
	Clips  []*clip `yaml:"clips"`
	clips  map[string]*clip
}

// frameName is the name of frame i of c in the zone's enemies atlas.
func (e *enemyFrames) frameName(c *clip, i int) string { return e.Dir + "/" + c.frameName(i) }

// The animations every framed enemy has.
const (
	clipMove   = "move"
	clipWindup = "windup"
	clipAttack = "attack"
	clipHurt   = "hurt"
	clipDeath  = "death"
)

var enemyClips = []string{clipMove, clipWindup, clipAttack, clipHurt, clipDeath}

// The cues that let go of an enemy animation's holds.
const (
	cueLevel   = "level"
	cueRecover = "recover"
	cueLand    = "land"
)

// scene is one zone's scene, from data/scenes.yaml.
type scene struct {
	Zone   string       `yaml:"zone"`
	Sky    string       `yaml:"sky"`
	Layers []sceneLayer `yaml:"layers"`
	Props  []sceneProp  `yaml:"props"`
	sky    core.Color
}

// sceneLayer is a parallax layer, scrolled by Scroll of the camera's movement; a Front one is drawn over the play, Drop 4K pixels below the room's bottom.
type sceneLayer struct {
	Name   string  `yaml:"name"`
	Scroll float32 `yaml:"scroll"`
	Front  bool    `yaml:"front"`
	Drop   float32 `yaml:"drop"`
}

// sceneProp is a prop standing on a layer, its foot Base 4K pixels below the layer's top; one Behind is drawn before its layer, which buries its foot in sand.
type sceneProp struct {
	Name   string  `yaml:"name"`
	Layer  string  `yaml:"layer"`
	Base   float32 `yaml:"base"`
	Behind bool    `yaml:"behind"`
}

// zoneArt is the art of the zones that have it: their framed enemies, scenes and the atlases of every part and tier.
type zoneArt struct {
	enemies map[string]*enemyFrames
	scenes  map[string]*scene
	// atlases holds each zone part's tiers by atlas name, such as coast-enemies.
	atlases map[string][]atlasTier
}

// loadZoneArt reads the enemies' animations, the scenes and their atlases, and checks that every frame they name is packed in every tier.
func loadZoneArt() (*zoneArt, error) {
	table, err := readAnimations()
	if err != nil {
		return nil, err
	}
	art := &zoneArt{enemies: map[string]*enemyFrames{}, scenes: map[string]*scene{}, atlases: map[string][]atlasTier{}}
	raw, err := fs.ReadFile(data.FS, scenesFile)
	if err != nil {
		return nil, err
	}
	var scenes struct {
		Version int      `yaml:"version"`
		Scenes  []*scene `yaml:"scenes"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&scenes); err != nil {
		return nil, fmt.Errorf("data/%s: %w", scenesFile, err)
	}
	for _, s := range scenes.Scenes {
		hex, err := strconv.ParseUint(strings.TrimPrefix(s.Sky, "#"), 16, 32)
		if err != nil || len(s.Sky) != 7 {
			return nil, fmt.Errorf("data/%s: %s's sky %q is no #RRGGBB color", scenesFile, s.Zone, s.Sky)
		}
		s.sky = core.RGB(uint32(hex))
		art.scenes[s.Zone] = s
		for _, p := range zoneParts {
			name := s.Zone + "-" + p
			if art.atlases[name], err = loadTiers(name); err != nil {
				return nil, err
			}
		}
		for _, l := range s.Layers {
			if err := art.packed(s.Zone, partScene, l.Name+".png"); err != nil {
				return nil, err
			}
		}
		for _, p := range s.Props {
			if !slices.ContainsFunc(s.Layers, func(l sceneLayer) bool { return l.Name == p.Layer && !l.Front }) {
				return nil, fmt.Errorf("data/%s: %s's prop %s stands on %q, which is no layer behind the play", scenesFile, s.Zone, p.Name, p.Layer)
			}
			if err := art.packed(s.Zone, partProps, p.Name+".png"); err != nil {
				return nil, err
			}
		}
		for _, t := range tileNames {
			if err := art.packed(s.Zone, partTiles, t+".png"); err != nil {
				return nil, err
			}
		}
	}
	for _, e := range table.Enemies {
		if art.scenes[e.Zone] == nil {
			return nil, fmt.Errorf("data/%s: %s's zone %q has no scene in data/%s", animationsFile, e.ID, e.Zone, scenesFile)
		}
		e.clips = map[string]*clip{}
		for _, c := range e.Clips {
			if err := c.check(); err != nil {
				return nil, err
			}
			e.clips[c.Name] = c
			for i := range c.MS {
				if err := art.packed(e.Zone, partEnemies, e.frameName(c, i)); err != nil {
					return nil, err
				}
			}
		}
		for _, name := range enemyClips {
			if e.clips[name] == nil {
				return nil, fmt.Errorf("data/%s: %s has no %s animation", animationsFile, e.ID, name)
			}
		}
		art.enemies[e.ID] = e
	}
	if s := art.scenes[tideBellZone]; s != nil {
		for _, p := range tideBellParts {
			if err := art.packed(tideBellZone, partBoss, p+".png"); err != nil {
				return nil, err
			}
		}
	}
	return art, nil
}

// packed reports an error unless every tier of the zone's part holds frame name.
func (art *zoneArt) packed(zone, part, name string) error {
	for _, t := range art.atlases[zone+"-"+part] {
		if _, ok := t.atlas.Frames[name]; !ok {
			return fmt.Errorf("the %s-%s atlases have no frame %s", zone, part, name)
		}
	}
	return nil
}

// zoneAnim plays the zones' art from what can be seen of the run each step, as presentation only: the enemies' animations, the bodies of those beaten and the Tide Bell's moves.
type zoneAnim struct {
	art *zoneArt
	// tier is the index of the tier drawn, and scale the view points a game point covers, which the attack signal's outline is measured in.
	tier  int
	scale float32
	// enemies follow run.Enemies() in its order, which holds within a room; corpses are the beaten enemies playing their deaths.
	enemies []enemyAnim
	corpses []enemyAnim
	bell    bellAnim
	// sprites and rects are reused to batch the tiles into one draw.
	sprites []core.RSXform
	rects   []core.Bounds
}

func newZoneAnim(art *zoneArt) *zoneAnim {
	z := &zoneAnim{art: art, scale: 1}
	z.reset()
	return z
}

// reset forgets the enemies and the bell, as a new run or room does.
func (z *zoneAnim) reset() {
	z.enemies, z.corpses = z.enemies[:0], z.corpses[:0]
	z.bell = bellAnim{arm: tideBellArmIdle, moved: 1 << 20}
}

// atlas returns the tier drawn of the zone's part, or nil when the zone has no art.
func (z *zoneAnim) atlas(zone, part string) *atlasTier {
	if z == nil {
		return nil
	}
	tiers := z.art.atlases[zone+"-"+part]
	if len(tiers) == 0 {
		return nil
	}
	return &tiers[min(z.tier, len(tiers)-1)]
}

// scene returns the scene of zone, or nil when it has none.
func (z *zoneAnim) scene(zone string) *scene {
	if z == nil {
		return nil
	}
	return z.art.scenes[zone]
}

// enemyAnim plays one enemy's animations, or a beaten one's death.
type enemyAnim struct {
	id     string
	frames *enemyFrames
	// The enemy as it was the step before.
	box      physics.Box
	facing   int
	phase    sim.EnemyPhase
	sinceHit int
	// clip plays age steps in, its holds let go at the steps in cues; walk counts the steps it has moved, which the move loop follows, and hurt the steps into a hurt, or -1.
	clip       *clip
	age        int
	cues       []int
	walk       int
	hurt       int
	descending bool
	// dead counts the steps a corpse has lain, falling at vy until it lands.
	dead    int
	vy      float32
	falling bool
}

// corpseSteps is how long a body stays once its death has played out, fading over its last fadeSteps.
const (
	corpseSteps = sim.StepRate
	fadeSteps   = sim.StepRate / 2
	// corpseGravity is how fast a falling body speeds up, in game points per second squared.
	corpseGravity = 2600
)

// play starts clip name.
func (a *enemyAnim) play(name string) {
	a.clip, a.age, a.cues = a.frames.clips[name], 0, a.cues[:0]
}

// cue lets go of the clip's holds up to and including the next one cue name lets go, if one is still held.
func (a *enemyAnim) cue(name string) {
	rest := a.clip.Cues[min(len(a.cues), len(a.clip.Cues)):]
	i := slices.Index(rest, name)
	for range i + 1 {
		a.cues = append(a.cues, a.age)
	}
}

// step follows e one step, as it moves, winds up, attacks, recovers and takes hits.
func (a *enemyAnim) step(e sim.Enemy) {
	defer func() {
		a.box, a.phase, a.sinceHit = e.Box, e.Phase, e.SinceHit
		if e.Facing != 0 {
			a.facing = e.Facing
		}
	}()
	descending := e.Box.Y > a.box.Y+0.3
	moved := abs(e.Box.X-a.box.X) > 0.3 || abs(e.Box.Y-a.box.Y) > 0.3
	switch {
	case e.SinceHit >= 0 && (a.sinceHit < 0 || e.SinceHit < a.sinceHit):
		a.hurt = 0
	case a.hurt >= 0:
		a.hurt++
	}
	if a.frames == nil {
		return
	}
	switch e.Phase {
	case sim.EnemyWindup:
		if a.clip.Name != clipWindup {
			a.play(clipWindup)
		}
		// The windup follows the enemy's own steps, which a slow stretches.
		a.age = e.Age
	case sim.EnemyAttack:
		if a.phase != sim.EnemyAttack || a.clip.Name != clipAttack {
			a.play(clipAttack)
		} else {
			a.age++
		}
		if a.descending && !descending {
			a.cue(cueLevel)
		}
	case sim.EnemyRecover:
		if a.clip.Name != clipAttack {
			// Seen first while recovering, it shows its attack's end.
			a.play(clipAttack)
			a.age = 1 << 20
		} else {
			a.age++
		}
		a.cue(cueRecover)
	default:
		if a.clip.Name != clipMove {
			a.play(clipMove)
		}
		if moved {
			a.walk++
		}
		a.age = a.walk
	}
	a.descending = descending
}

// pose returns the animation and frame to draw: a hurt over moving or recovering, which leaves the windup and the attack to read.
func (a *enemyAnim) pose() (*clip, int) {
	if a.hurt >= 0 && a.dead == 0 && (a.phase == sim.EnemyIdle || a.phase == sim.EnemyRecover) {
		h := a.frames.clips[clipHurt]
		if i, done := h.frameCued(a.hurt, nil); !done {
			return h, i
		}
	}
	i, _ := a.clip.frameCued(a.age, a.cues)
	return a.clip, i
}

// newEnemyAnim starts following e.
func (z *zoneAnim) newEnemyAnim(e sim.Enemy) enemyAnim {
	a := enemyAnim{id: e.ID, frames: z.art.enemies[e.ID], box: e.Box, facing: e.Facing, phase: e.Phase, sinceHit: e.SinceHit, hurt: -1}
	if a.facing == 0 {
		a.facing = 1
	}
	if a.frames != nil {
		a.play(clipMove)
	}
	a.step(e)
	return a
}

// matches reports whether a, as it was, is e now: the same enemy no farther than a step can carry it.
func (a *enemyAnim) matches(e sim.Enemy) (bool, float32) {
	if a.id != e.ID {
		return false, 0
	}
	ax, ay := a.box.Center()
	ex, ey := e.Box.Center()
	d := float32(math.Hypot(float64(ax-ex), float64(ay-ey)))
	return d < 160, d
}

// follow returns where each of prev, the enemies standing the step before, stands in cur, the enemies standing now, or -1 for one that fell. cur keeps prev's order, less those that fell, and adds new ones at its end.
func follow(prev []enemyAnim, cur []sim.Enemy) []int {
	out := make([]int, len(prev))
	j := 0
	for i := range prev {
		out[i] = -1
		if j >= len(cur) {
			continue
		}
		ok, dist := prev[i].matches(cur[j])
		// Of two alike, the one nearer to where it stood is the one still standing.
		if ok && i+1 < len(prev) {
			if ok2, d2 := prev[i+1].matches(cur[j]); ok2 && d2 < dist {
				ok = false
			}
		}
		if ok {
			out[i] = j
			j++
		}
	}
	return out
}

// step follows run one step: the enemies still standing, which keep their order in the room as some fall and waves add more, the bodies of those that fell and the bell.
func (z *zoneAnim) step(run *sim.Run) {
	if z == nil {
		return
	}
	for _, e := range run.Events() {
		if e.Kind == sim.EventEnter {
			z.reset()
		}
	}
	cur := run.Enemies()
	next := make([]enemyAnim, 0, len(cur))
	j := 0
	for i, m := range follow(z.enemies, cur) {
		p := &z.enemies[i]
		if m < 0 {
			if p.frames != nil {
				z.corpses = append(z.corpses, p.corpse())
			}
			continue
		}
		p.step(cur[m])
		next = append(next, *p)
		j = m + 1
	}
	for ; j < len(cur); j++ {
		next = append(next, z.newEnemyAnim(cur[j]))
	}
	// The slices swap so that neither grows anew each step.
	z.enemies = next
	kept := z.corpses[:0]
	for _, c := range z.corpses {
		if c.stepCorpse(run.Grid()) {
			kept = append(kept, c)
		}
	}
	z.corpses = kept
	z.bell.step(run)
}

// corpse turns a into the body of a beaten enemy, falling if its death waits to land.
func (a enemyAnim) corpse() enemyAnim {
	a.play(clipDeath)
	a.cues = nil
	a.dead, a.hurt = 1, -1
	a.falling = slices.Contains(a.clip.Cues, cueLand)
	return a
}

// stepCorpse moves a body on a step and reports whether it is still to be drawn.
func (a *enemyAnim) stepCorpse(grid physics.TileGrid) bool {
	a.dead++
	a.age++
	if a.falling {
		secs := float32(sim.StepDuration.Seconds())
		a.vy += corpseGravity * secs
		bottom := a.box.Bottom() + a.vy*secs
		tw, th := grid.TileSize()
		col := int(math.Floor(float64((a.box.X + a.box.W/2) / tw)))
		row := int(math.Floor(float64(bottom / th)))
		_, rows := grid.GridSize()
		if grid.TileFlagsAt(col, row)&(physics.TileSolid|physics.TileOneWay) != 0 || row >= rows {
			bottom = float32(row) * th
			a.falling = false
			a.cue(cueLand)
		}
		a.box.Y = bottom - a.box.H
	}
	if _, done := a.clip.frameCued(a.age, a.cues); !done {
		a.dead = 1
		return true
	}
	return a.dead < corpseSteps
}

// anim returns the animation following e, which run.Enemies() lists at i, or nil before the enemies are followed.
func (z *zoneAnim) anim(i int, e sim.Enemy) *enemyAnim {
	if z == nil || i >= len(z.enemies) || z.enemies[i].id != e.ID {
		return nil
	}
	return &z.enemies[i]
}

// drawEnemy draws e, which run.Enemies() lists at i, from its frames, outlined by the attack signal while it winds up and brightened when hit, and reports whether it has frames; the Tide Bell's bell is drawn with its lighthouse.
func (z *zoneAnim) drawEnemy(d *core.Drawing, i int, e sim.Enemy, sg *sim.Signal) bool {
	if z == nil {
		return false
	}
	if e.Behavior == content.BossTideBell && z.atlas(tideBellZone, partBoss) != nil {
		return true
	}
	f := z.art.enemies[e.ID]
	if f == nil {
		return false
	}
	a := z.anim(i, e)
	if a == nil {
		// Drawn before it is followed, as a still image is, it shows its phase from the start.
		tmp := z.newEnemyAnim(e)
		a = &tmp
	}
	c, frame := a.pose()
	flash := e.SinceHit >= 0 && e.SinceHit < 4
	z.drawEnemyFrame(d, a, e.Box, e.Hidden, c, frame, sg, flash)
	return true
}

// drawCorpses draws the bodies of the beaten enemies, fading out at the last.
func (z *zoneAnim) drawCorpses(d *core.Drawing) {
	if z == nil {
		return
	}
	for i := range z.corpses {
		a := &z.corpses[i]
		d.Save()
		if left := corpseSteps - a.dead; left < fadeSteps {
			d.SetAlpha(float32(left) / fadeSteps)
		}
		frame, _ := a.clip.frameCued(a.age, a.cues)
		z.drawEnemyFrame(d, a, a.box, false, a.clip, frame, nil, false)
		d.Restore()
	}
}

// drawEnemyFrame draws frame of c for a over box: its pivot at the line it stands on, the bottom of the box or, for one hidden under the ground, its top, and in the middle or at the back of the box.
func (z *zoneAnim) drawEnemyFrame(d *core.Drawing, a *enemyAnim, box physics.Box, hidden bool, c *clip, frame int, sg *sim.Signal, flash bool) {
	t := z.atlas(a.frames.Zone, partEnemies)
	fr, ok := t.atlas.Frames[a.frames.frameName(c, frame)]
	if !ok {
		return
	}
	facing := a.facing
	x, y := box.X+box.W/2, box.Bottom()
	if hidden {
		y = box.Y
	}
	if a.frames.Anchor == "back" {
		x = box.X
		if facing < 0 {
			x = box.Right()
		}
	}
	z.drawSprite(d, t, fr, x, y, c.Pivot[0]/2, c.Pivot[1]/2, facing, sg, flash)
}

// drawSprite draws frame fr of tier t with its pivot, in game points from the top left of its canvas, at x, y, mirrored to face left; the attack signal sg rings it in its outline, and flash brightens it.
func (z *zoneAnim) drawSprite(d *core.Drawing, t *atlasTier, fr sprite.Frame, x, y, px, py float32, facing int, sg *sim.Signal, flash bool) {
	if fr.W <= 0 || fr.H <= 0 {
		return
	}
	g := 1 / t.density
	if facing == 0 {
		facing = 1
	}
	d.Save()
	defer d.Restore()
	d.Translate(x, y).Scale(float32(facing), 1)
	draw := func() {
		d.DrawImageFrom(t.atlas.Image, fr.X, fr.Y, fr.W, fr.H, fr.OffsetX*g-px, fr.OffsetY*g-py, fr.W*g, fr.H*g)
	}
	if sg != nil {
		// The shadows of four copies, each pushed out one way, ring the frame in the signal's color; the shadow is measured in view points.
		color, width := signalOutline(sg)
		w := width * z.scale
		for _, o := range [4][2]float32{{w, 0}, {-w, 0}, {0, w}, {0, -w}} {
			d.SetShadow(color, o[0], o[1], 0)
			draw()
		}
		d.SetShadow(core.RGBA(0, 0), 0, 0, 0)
	}
	draw()
	if flash {
		d.SetComposite(core.CompositeLighter).SetAlpha(0.55)
		draw()
	}
}

// tileNames are the tiles of a zone's tile set; drawArtTiles picks among them.
var tileNames = []string{
	"ground-top", "ground-top-2", "ground-top-3", "ground-top-tuft",
	"ground-fill", "ground-fill-2", "ground-fill-3",
	"ground-left", "ground-right", "ground-bottom",
	"ground-top-left", "ground-top-right", "ground-bottom-left", "ground-bottom-right",
	"ground-inner-top-left", "ground-inner-top-right", "ground-inner-bottom-left", "ground-inner-bottom-right",
	"ground-column", "ground-column-top", "ground-column-bottom",
	"platform-left", "platform", "platform-right",
}

// Variants that join in any order, the plain one weighted to show most.
var (
	topTiles  = []string{"ground-top", "ground-top", "ground-top-2", "ground-top-3", "ground-top-tuft"}
	fillTiles = []string{"ground-fill", "ground-fill", "ground-fill", "ground-fill-2", "ground-fill-3"}
)

// tileAt returns the tile drawn for the solid tile at c, r by which of its sides and corners face open air, as solid reports it, varying the plain tops and fills by place.
func tileAt(solid func(c, r int) bool, c, r int) string {
	top, bottom := !solid(c, r-1), !solid(c, r+1)
	left, right := !solid(c-1, r), !solid(c+1, r)
	vary := func(names []string) string {
		h := uint32(c)*2654435761 ^ uint32(r)*40503
		h ^= h >> 13
		return names[h%uint32(len(names))]
	}
	switch {
	case left && right && top:
		return "ground-column-top"
	case left && right && bottom:
		return "ground-column-bottom"
	case left && right:
		return "ground-column"
	case top && left:
		return "ground-top-left"
	case top && right:
		return "ground-top-right"
	case bottom && left:
		return "ground-bottom-left"
	case bottom && right:
		return "ground-bottom-right"
	case top:
		return vary(topTiles)
	case bottom:
		return "ground-bottom"
	case left:
		return "ground-left"
	case right:
		return "ground-right"
	case !solid(c-1, r-1):
		return "ground-inner-top-left"
	case !solid(c+1, r-1):
		return "ground-inner-top-right"
	case !solid(c-1, r+1):
		return "ground-inner-bottom-left"
	case !solid(c+1, r+1):
		return "ground-inner-bottom-right"
	}
	return vary(fillTiles)
}

// drawArtTiles draws the room's tiles in view from the zone's tile set, in one batch: the ground by its open sides and each run of ledges as a plank with two ends. It reports whether the zone has a tile set.
func (z *zoneAnim) drawArtTiles(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) bool {
	t := z.atlas(run.Zone().ID, partTiles)
	if t == nil {
		return false
	}
	room := run.Room()
	rows := room.Rows()
	ts := float32(room.TileSize)
	at := func(c, r int) byte {
		if r < 0 || r >= len(rows) || c < 0 || c >= len(rows[r]) {
			return content.GlyphGround
		}
		return rows[r][c]
	}
	solid := func(c, r int) bool {
		gl := at(c, r)
		return gl == content.GlyphGround || gl == content.GlyphWater || gl == content.GlyphCrust
	}
	grid := run.Grid()
	ledge := func(c, r int) bool {
		return at(c, r) == content.GlyphLedge && grid.TileFlagsAt(c, r)&physics.TileOneWay != 0
	}
	c0, c1 := max(int(camX/ts)-1, 0), min(int((camX+vw)/ts)+1, len(rows[0])-1)
	r0, r1 := max(int(camY/ts)-1, 0), min(int((camY+vh)/ts)+1, len(rows)-1)
	g := 1 / t.density
	// A tile drawn for 4K covers its 60 points at two pixels a point; k makes up for a tier's rounding.
	z.sprites, z.rects = z.sprites[:0], z.rects[:0]
	add := func(name string, c, r int) {
		fr, ok := t.atlas.Frames[name+".png"]
		if !ok {
			return
		}
		k := ts / (fr.Width * g)
		z.rects = append(z.rects, core.Bounds{
			Origin: core.Point{X: core.Points(fr.X), Y: core.Points(fr.Y)},
			Size:   core.Size{Width: core.Points(fr.W), Height: core.Points(fr.H)},
		})
		z.sprites = append(z.sprites, core.RSXform{
			SCos: g * k,
			TX:   float32(c)*ts + fr.OffsetX*g*k,
			TY:   float32(r)*ts + fr.OffsetY*g*k,
		})
	}
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			switch {
			case solid(c, r):
				add(tileAt(solid, c, r), c, r)
			case ledge(c, r):
				name := "platform"
				switch l, rt := ledge(c-1, r), ledge(c+1, r); {
				case !l && rt:
					name = "platform-left"
				case l && !rt:
					name = "platform-right"
				}
				add(name, c, r)
			}
		}
	}
	d.DrawAtlas(t.atlas.Image, z.rects, z.sprites, nil)
	return true
}

// sceneHeight is the height of a scene layer's canvas, in game points.
const sceneHeight = 1080

// drawBackdrop draws the sky and the layers behind the play of run's zone, with the props this room stands on them, and reports whether the zone has a scene.
func (z *zoneAnim) drawBackdrop(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) bool {
	s := z.scene(run.Zone().ID)
	if s == nil {
		return false
	}
	t := z.atlas(s.Zone, partScene)
	props := z.atlas(s.Zone, partProps)
	d.SetFillColor(s.sky).FillRect(0, 0, vw, vh)
	rw, rh := run.Size()
	// The layers stand on the room's bottom, and in a room taller than the view sink below it as the camera climbs, each at its own depth.
	bottom := rh - camY
	climb := max(0, bottom-vh)
	for _, l := range s.Layers {
		if l.Front {
			continue
		}
		top := bottom - sceneHeight - climb*(1-l.Scroll)
		p, x, ok := z.roomProp(run, s, l, rw)
		if ok && p.Behind {
			z.drawProp(d, props, p, x-camX*l.Scroll, top)
		}
		z.drawLayer(d, t, l, camX, top, vw)
		if ok && !p.Behind {
			z.drawProp(d, props, p, x-camX*l.Scroll, top)
		}
	}
	return true
}

// roomProp returns the prop this room of run stands on layer l and where along the layer its middle stands, somewhere the camera's travel across the layer shows, or false if l has none.
func (z *zoneAnim) roomProp(run *sim.Run, s *scene, l sceneLayer, rw float32) (sceneProp, float32, bool) {
	var on []sceneProp
	for _, p := range s.Props {
		if p.Layer == l.Name {
			on = append(on, p)
		}
	}
	if len(on) == 0 {
		return sceneProp{}, 0, false
	}
	h := fnv.New32a()
	fmt.Fprintf(h, "%s/%d/%s", s.Zone, run.Location().Room, l.Name)
	pick := h.Sum32()
	p := on[pick%uint32(len(on))]
	props := z.atlas(s.Zone, partProps)
	w := props.atlas.Frames[p.Name+".png"].Width / props.density
	span := 1920 + max(rw-1920, 0)*l.Scroll
	return p, w/2 + float32(pick>>8%1000)/1000*max(span-w, 0), true
}

// drawProp draws prop p with the middle of its foot at x and its base below the top of its layer.
func (z *zoneAnim) drawProp(d *core.Drawing, t *atlasTier, p sceneProp, x, top float32) {
	fr := t.atlas.Frames[p.Name+".png"]
	z.drawSprite(d, t, fr, x, top+p.Base/2, fr.Width/t.density/2, fr.Height/t.density, 1, nil, false)
}

// drawForeground draws the layers of run's zone in front of the play, sunk below the room's bottom by their drop.
func (z *zoneAnim) drawForeground(d *core.Drawing, run *sim.Run, camX, camY, vw float32) {
	s := z.scene(run.Zone().ID)
	if s == nil {
		return
	}
	t := z.atlas(s.Zone, partScene)
	_, rh := run.Size()
	for _, l := range s.Layers {
		if l.Front {
			z.drawLayer(d, t, l, camX, rh-camY-sceneHeight+l.Drop/2, vw)
		}
	}
}

// drawLayer draws layer l across the view's width with its top at top, scrolled by its share of camX and repeating.
func (z *zoneAnim) drawLayer(d *core.Drawing, t *atlasTier, l sceneLayer, camX, top, vw float32) {
	fr, ok := t.atlas.Frames[l.Name+".png"]
	if !ok {
		return
	}
	g := 1 / t.density
	span := fr.Width * g
	for x := -mod(camX*l.Scroll, span); x < vw; x += span {
		d.DrawImageFrom(t.atlas.Image, fr.X, fr.Y, fr.W, fr.H, x+fr.OffsetX*g, top+fr.OffsetY*g, fr.W*g, fr.H*g)
	}
}
