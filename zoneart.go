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
	// Anchor back pins the pivot to the back of the hurtbox, as the rust crab guard reaches forward from it, and wall to the face of the wall a cliff worm hides in and bursts out of.
	Anchor string `yaml:"anchor"`
	// Fall drops the body to the ground while its death plays, as a cliff worm's falls out of its wall.
	Fall bool `yaml:"fall"`
	// Still plays the move loop standing, as the salt pillar sentinel's eye looks about without its ever moving.
	Still bool `yaml:"still"`
	// Copies names the windup and attack after each move a gatekeeper copies, such as slash-windup.
	Copies bool `yaml:"copies"`
	// Parts are frames drawn apart from the body, such as the disc a gatekeeper throws.
	Parts []string `yaml:"parts"`
	Clips []*clip  `yaml:"clips"`
	clips map[string]*clip
}

// shellLook prefixes the animations a shelled enemy plays while its shell holds.
const shellLook = "shell-"

// look returns animation name in the look of an enemy whose shell holds or not, the plain one where it has no shell look, and for a gatekeeper the one of the move it copies.
func (e *enemyFrames) look(name string, shell bool, move string) *clip {
	if c := e.clips[move+"-"+name]; e.Copies && c != nil {
		return c
	}
	if c := e.clips[shellLook+name]; shell && c != nil {
		return c
	}
	return e.clips[name]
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
	// clipSummon is a captain or a brood calling its summons, and clipStill a time-stalled figure standing until a hit wakes it, which not every enemy has.
	clipSummon = "summon"
	clipStill  = "still"
	// clipHide is an ambusher lying disguised and clipEmerge it rising out of its heap; clipHold is a vine mech holding the hero and clipBreak its vines torn as the hero breaks free.
	clipHide   = "hide"
	clipEmerge = "emerge"
	clipHold   = "hold"
	clipBreak  = "break"
)

// Anchors that pin an enemy's pivot elsewhere than the middle of its hurtbox.
const (
	anchorBack = "back"
	anchorWall = "wall"
)

var enemyClips = []string{clipMove, clipWindup, clipAttack, clipHurt, clipDeath}

// copyMoves are the moves of the hero's a gatekeeper copies, each with a windup and an attack of its own.
var copyMoves = []string{sim.CopySlash, sim.CopyRise, sim.CopyPlunge, sim.CopyDash, sim.CopyThrow}

// wants returns the animations e must have: the windup and attack of each move it copies in place of the plain ones.
func (e *enemyFrames) wants() []string {
	if !e.Copies {
		return enemyClips
	}
	out := []string{clipMove, clipHurt, clipDeath}
	for _, m := range copyMoves {
		out = append(out, m+"-"+clipWindup, m+"-"+clipAttack)
	}
	return out
}

// The cues that let go of an enemy animation's holds.
const (
	cueLevel   = "level"
	cueRecover = "recover"
	cueLand    = "land"
	cueWake    = "wake"
)

// scene is one zone's scene, from data/scenes.yaml.
type scene struct {
	Zone   string       `yaml:"zone"`
	Sky    string       `yaml:"sky"`
	Layers []sceneLayer `yaml:"layers"`
	Props  []sceneProp  `yaml:"props"`
	// Decor is the zone's decoration kit, or nil before it is wired.
	Decor *decorKit `yaml:"decor"`
	// KitOnly marks a zone whose kit is wired before its own art: the stretches of its kit's sub-biome draw the kit, and the rest stays in code-drawn placeholders.
	KitOnly bool `yaml:"kitOnly"`
	sky     core.Color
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
		parts := zoneParts
		switch {
		case s.Zone == hubScene:
			parts = hubParts
		case strings.HasPrefix(s.Zone, passagePrefix):
			// A rest passage has only its scene, and walks on the tiles of the zone it leaves.
			parts = []string{partScene}
		case s.KitOnly:
			if s.Decor == nil || len(s.Props) > 0 {
				return nil, fmt.Errorf("data/%s: %s is kitOnly, which takes a decor kit and no props of its own", scenesFile, s.Zone)
			}
			parts = nil
		}
		for _, p := range parts {
			name := s.Zone + "-" + p
			if art.atlases[name], err = loadTiers(name); err != nil {
				return nil, err
			}
		}
		if s.Decor != nil {
			for _, p := range decorParts {
				name := s.Zone + "-" + decorPartPrefix + p
				if art.atlases[name], err = loadTiers(name); err != nil {
					return nil, err
				}
			}
			if err := art.checkDecor(s); err != nil {
				return nil, err
			}
		}
		if s.Zone == centerZone && !s.KitOnly {
			name := s.Zone + "-" + partEnhanced
			if art.atlases[name], err = loadTiers(name); err != nil {
				return nil, err
			}
			for _, p := range enhancedParts {
				if err := art.packed(s.Zone, partEnhanced, p+".png"); err != nil {
					return nil, err
				}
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
			if !slices.Contains(parts, partTiles) {
				break
			}
			if err := art.packed(s.Zone, partTiles, t+".png"); err != nil {
				return nil, err
			}
		}
	}
	if art.scenes[hubScene] != nil {
		for part, names := range hubFrames {
			for _, name := range names {
				if err := art.packed(hubScene, part, name); err != nil {
					return nil, err
				}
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
		for _, name := range e.wants() {
			if e.clips[name] == nil {
				return nil, fmt.Errorf("data/%s: %s has no %s animation", animationsFile, e.ID, name)
			}
		}
		for _, p := range e.Parts {
			if err := art.packed(e.Zone, partEnemies, e.Dir+"/"+p+".png"); err != nil {
				return nil, err
			}
		}
		art.enemies[e.ID] = e
	}
	for _, b := range []struct {
		zone  string
		parts []string
	}{{tideBellZone, tideBellParts}, {surveyorZone, surveyorParts}, {floodgateZone, floodgateParts}, {sundialZone, sundialParts}, {canopyZone, canopyParts}} {
		if art.scenes[b.zone] == nil {
			continue
		}
		for _, p := range b.parts {
			if err := art.packed(b.zone, partBoss, p+".png"); err != nil {
				return nil, err
			}
		}
	}
	if art.scenes[canyonZone] != nil {
		for _, name := range canyonTiles {
			if err := art.packed(canyonZone, partTiles, name+".png"); err != nil {
				return nil, err
			}
		}
		for _, name := range canyonProps {
			if err := art.packed(canyonZone, partProps, name+".png"); err != nil {
				return nil, err
			}
		}
	}
	if art.scenes[forestZone] != nil {
		for _, name := range forestTiles {
			if err := art.packed(forestZone, partTiles, name+".png"); err != nil {
				return nil, err
			}
		}
		for _, name := range forestFogs {
			if err := art.packed(forestZone, partProps, name+".png"); err != nil {
				return nil, err
			}
		}
	}
	if s := art.scenes[centerZone]; s != nil && !s.KitOnly {
		for _, name := range centerTiles {
			if err := art.packed(centerZone, partTiles, name+".png"); err != nil {
				return nil, err
			}
		}
		for _, name := range centerProps {
			if err := art.packed(centerZone, partProps, name+".png"); err != nil {
				return nil, err
			}
		}
	}
	if art.scenes[surveyorZone] != nil {
		for _, name := range saltTiles {
			if err := art.packed(surveyorZone, partTiles, name+".png"); err != nil {
				return nil, err
			}
		}
		for _, name := range pillarLooks {
			if err := art.packed(surveyorZone, partProps, name+".png"); err != nil {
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
	tripod  tripodAnim
	gate    gateAnim
	// shards are the stalled figures breaking apart where they blinked from, and halos the halos of enhanced enemies bursting as they die.
	shards []shard
	halos  []halo
	canopy canopyAnim
	// fell counts the steps since each of the room's slabs of crust gave way, by its place in run.Crusts().
	fell []int
	// ledgeGone is whether each tile of the room, row by row, was a ledge broken the step before, and ledgeSince the steps since it broke or grew back.
	ledgeGone  []bool
	ledgeSince []int
	// dwellings are the tiles the cliff dwellings of dwellingsOf stand on, the middle of their foot.
	dwellings   []dwelling
	dwellingsOf *content.Room
	// fountains are the still fountains of the pools of fountainsOf.
	fountains   []fountain
	fountainsOf *content.Room
	// sleep is Ilo asleep or waking in the starting place, and drift how far the scenery behind the play has drifted by under the title, in game points of camera travel, kept after it so nothing jumps.
	sleep sleep
	drift float32
	// decor is where the decoration kit's pieces stand in the level drawn.
	decor *decorLayout
	// sprites and rects are reused to batch the tiles into one draw, and decorSprites and decorRects those of the kit's tiles into another.
	sprites      []core.RSXform
	rects        []core.Bounds
	decorSprites []core.RSXform
	decorRects   []core.Bounds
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
	z.tripod = tripodAnim{moved: 1 << 20}
	z.gate = gateAnim{phased: 1 << 20}
	z.shards, z.halos = z.shards[:0], z.halos[:0]
	z.canopy = canopyAnim{claws: z.canopy.claws[:0]}
	z.ledgeGone, z.ledgeSince = z.ledgeGone[:0], z.ledgeSince[:0]
	z.fell = z.fell[:0]
	z.decor = nil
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
	// shell is whether its shell held the step before, which picks the look of its animations, and move the move a gatekeeper copies.
	shell bool
	move  string
	// enhanced is whether the continent center enhances it, which bursts its halo as it dies; blink counts the steps since a stalled figure blinked, or -1; reach is how far ahead a gatekeeper's disc flies, from the zone of its throw.
	enhanced bool
	blink    int
	reach    float32
	// clip plays age steps in, its holds let go at the steps in cues; walk counts the steps it has moved, which the move loop follows, and hurt the steps into a hurt, or -1.
	clip       *clip
	age        int
	cues       []int
	walk       int
	hurt       int
	descending bool
	// face is the face of the wall a cliff worm hides in, which its cracks and its burst stand on; summon counts the steps into a captain's call, and emerge into an ambusher's rise, or -1.
	face   float32
	summon int
	emerge int
	// holding is whether it held the hero the step before, and let go whether it let go of the hero this step.
	holding bool
	let     bool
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

// play starts clip name, in the enemy's look.
func (a *enemyAnim) play(name string) {
	a.clip, a.age, a.cues = a.frames.look(name, a.shell, a.move), 0, a.cues[:0]
}

// playing returns the name of the animation playing, whatever its look.
func (a *enemyAnim) playing() string {
	name := strings.TrimPrefix(a.clip.Name, shellLook)
	if a.frames.Copies {
		name = strings.TrimPrefix(name, a.move+"-")
	}
	return name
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
	if a.blink >= 0 {
		a.blink++
	}
	defer func() {
		a.box, a.phase, a.sinceHit, a.shell, a.holding = e.Box, e.Phase, e.SinceHit, e.Shell > 0, e.Holding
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
	if a.summon >= 0 {
		a.summon++
	}
	if a.emerge >= 0 {
		a.emerge++
	}
	a.let = a.holding && !e.Holding
	if e.Wall != 0 && (e.Hidden || a.face == 0) {
		// Hidden, the worm lies against its face; first seen out of its wall, its back is near enough.
		a.face = e.Box.Right()
		if e.Wall < 0 {
			a.face = e.Box.X
		}
		if !e.Hidden {
			a.face = e.Box.X + e.Box.Right() - a.face
		}
	}
	if a.frames == nil {
		return
	}
	if e.Cut {
		// A basket whose rope is cut plays its death as it falls, held until it lands.
		if a.playing() != clipDeath {
			a.play(clipDeath)
		} else {
			a.age++
		}
		return
	}
	if shell := e.Shell > 0; shell != a.shell {
		// The shell breaking swaps the look of what plays, on where it stands.
		a.shell = shell
		a.clip = a.frames.look(a.playing(), shell, a.move)
	}
	if e.Move != a.move && e.Phase == sim.EnemyWindup {
		// A gatekeeper winds up the move it copies anew.
		a.move = e.Move
		a.play(clipWindup)
	}
	if a.frames.clips[clipHide] != nil {
		// Disguised, an ambusher lies as a heap until it rises, which it does straight into its windup.
		if e.Hidden {
			if a.playing() != clipHide {
				a.play(clipHide)
			} else {
				a.age++
			}
			return
		}
		if a.playing() == clipHide {
			a.emerge = 0
		}
	}
	if e.Holding && a.frames.clips[clipHold] != nil {
		if a.playing() != clipHold {
			a.play(clipHold)
		} else {
			a.age++
		}
		return
	}
	switch e.Phase {
	case sim.EnemyWindup:
		if a.playing() != clipWindup {
			a.play(clipWindup)
		}
		// The windup follows the enemy's own steps, which a slow stretches.
		a.age = e.Age
	case sim.EnemyAttack:
		if a.phase != sim.EnemyAttack || a.playing() != clipAttack {
			a.play(clipAttack)
		} else {
			a.age++
		}
		if a.descending && !descending {
			a.cue(cueLevel)
		}
	case sim.EnemyRecover:
		if a.playing() != clipAttack && a.playing() != clipBreak {
			// An attack that strikes its zone at once goes from the windup straight to recovering, and plays from its start; seen first while recovering, it shows its attack's end.
			a.play(clipAttack)
			if a.phase != sim.EnemyWindup {
				a.age = 1 << 20
			}
		} else {
			a.age++
		}
		a.cue(cueRecover)
	default:
		if a.frames.clips[clipStill] != nil {
			// A stalled figure stands still until a hit wakes it, lights its eyes, and stands still again once its strike is done.
			if a.playing() != clipStill || e.Still && len(a.cues) > 0 {
				a.play(clipStill)
			} else {
				a.age++
			}
			if !e.Still {
				a.cue(cueWake)
			}
			break
		}
		if a.playing() != clipMove {
			a.play(clipMove)
		}
		if moved || a.frames.Still {
			a.walk++
		}
		a.age = a.walk
	}
	a.descending = descending
}

// pose returns the animation and frame to draw: an ambusher rising over the start of its windup, a hurt over moving or recovering, which leaves the windup and the attack to read, and a captain's or a brood's call over moving.
func (a *enemyAnim) pose() (*clip, int) {
	if a.dead > 0 || a.playing() == clipDeath {
		i, _ := a.clip.frameCued(a.age, a.cues)
		return a.clip, i
	}
	if m := a.frames.clips[clipEmerge]; m != nil && a.emerge >= 0 {
		if i, done := m.frameCued(a.emerge, nil); !done {
			return m, i
		}
	}
	if m := a.frames.clips[clipMove]; a.blink >= 0 && a.frames.clips[clipStill] != nil {
		// Blinked behind the hero, a stalled figure gathers again out of the shards of the move's last half.
		if i, done := m.frameCued(a.blink+blinkHalf(m), nil); !done {
			return m, i
		}
	}
	if a.hurt >= 0 && (a.phase == sim.EnemyIdle || a.phase == sim.EnemyRecover) {
		h := a.frames.look(clipHurt, a.shell, a.move)
		if i, done := h.frameCued(a.hurt, nil); !done {
			return h, i
		}
	}
	if s := a.frames.clips[clipSummon]; s != nil && a.summon >= 0 && a.phase == sim.EnemyIdle {
		if i, done := s.frameCued(a.summon, nil); !done {
			return s, i
		}
	}
	i, _ := a.clip.frameCued(a.age, a.cues)
	return a.clip, i
}

// newEnemyAnim starts following e.
func (z *zoneAnim) newEnemyAnim(e sim.Enemy) enemyAnim {
	a := enemyAnim{id: e.ID, frames: z.art.framesOf(e.ID), box: e.Box, facing: e.Facing, phase: e.Phase, sinceHit: e.SinceHit, shell: e.Shell > 0, move: e.Move, enhanced: e.Enhanced, hurt: -1, summon: -1, blink: -1, emerge: -1}
	if a.facing == 0 {
		a.facing = 1
	}
	if a.frames != nil {
		a.play(clipMove)
	}
	a.step(e)
	return a
}

// matches reports whether a, as it was, is e now: the same enemy no farther than a step can carry it, or anywhere when an enemy of its kind blinked.
func (a *enemyAnim) matches(e sim.Enemy, blinked string) (bool, float32) {
	if a.id != e.ID {
		return false, 0
	}
	ax, ay := a.box.Center()
	ex, ey := e.Box.Center()
	d := float32(math.Hypot(float64(ax-ex), float64(ay-ey)))
	return d < 160 || e.ID == blinked, d
}

// follow returns where each of prev, the enemies standing the step before, stands in cur, the enemies standing now, or -1 for one that fell. cur keeps prev's order, less those that fell, and adds new ones at its end. An enemy of kind blinked may have blinked anywhere this step.
func follow(prev []enemyAnim, cur []sim.Enemy, blinked string) []int {
	out := make([]int, len(prev))
	j := 0
	for i := range prev {
		out[i] = -1
		if j >= len(cur) {
			continue
		}
		ok, dist := prev[i].matches(cur[j], blinked)
		// Of two alike, the one nearer to where it stood is the one still standing.
		if ok && i+1 < len(prev) {
			if ok2, d2 := prev[i+1].matches(cur[j], blinked); ok2 && d2 < dist {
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
	blinked := ""
	for _, ev := range run.Events() {
		if ev.Kind == sim.EventBlink {
			blinked = ev.Source
		}
	}
	next := make([]enemyAnim, 0, len(cur))
	j := 0
	for i, m := range follow(z.enemies, cur, blinked) {
		p := &z.enemies[i]
		if m < 0 {
			switch {
			case p.frames != nil:
				z.corpses = append(z.corpses, p.corpse())
			case p.id == canopyClaw:
				z.canopy.fell(p.box, p.facing)
			}
			z.burstHalo(p)
			continue
		}
		if e := cur[m]; e.ID == blinked && p.frames != nil && !p.box.Empty() && e.Box.X != p.box.X {
			// The figure breaks into shards where it stood as it gathers again behind the hero.
			z.shards = append(z.shards, shard{anim: *p, age: 0})
			p.blink = 0
		}
		p.step(cur[m])
		z.aimDisc(p, cur[m], run.Signals())
		next = append(next, *p)
		j = m + 1
	}
	for ; j < len(cur); j++ {
		next = append(next, z.newEnemyAnim(cur[j]))
	}
	// The slices swap so that neither grows anew each step.
	z.enemies = next
	z.hear(run.Events())
	z.wakeAmbushers(run)
	kept := z.corpses[:0]
	for _, c := range z.corpses {
		if c.stepCorpse(run.Grid()) {
			kept = append(kept, c)
		}
	}
	z.corpses = kept
	z.stepCenter()
	z.bell.step(run)
	z.tripod.step(run)
	z.gate.step(run)
	z.canopy.step(run)
	z.stepLedges(run)
	z.stepDecor(run)
	crusts := run.Crusts()
	for len(z.fell) < len(crusts) {
		z.fell = append(z.fell, 1<<20)
	}
	for i, k := range crusts {
		switch {
		case !k.Gone:
			z.fell[i] = -1
		case z.fell[i] < 0:
			z.fell[i] = 0
		default:
			z.fell[i]++
		}
	}
}

// hear starts what the events of a step start in the enemies followed: a captain's or a brood's call, and the vines a vine mech held the hero by torn as the hero breaks free.
func (z *zoneAnim) hear(events []sim.Event) {
	for _, ev := range events {
		for i := range z.enemies {
			a := &z.enemies[i]
			switch {
			case a.frames == nil:
			case ev.Kind == sim.EventSummon && a.id == ev.Source && a.frames.clips[clipSummon] != nil:
				a.summon = 0
			case ev.Kind == sim.EventBreakFree && a.let && strings.HasPrefix(ev.Source, a.id+"/") && a.frames.clips[clipBreak] != nil:
				a.play(clipBreak)
			}
		}
	}
}

// corpse turns a into the body of a beaten enemy, falling if its death waits to land or its body drops; a basket already falling plays on.
func (a enemyAnim) corpse() enemyAnim {
	if a.playing() != clipDeath {
		a.play(clipDeath)
		a.cues = nil
	}
	a.dead, a.hurt, a.summon, a.emerge = 1, -1, -1, -1
	a.falling = slices.Contains(a.clip.Cues, cueLand) || a.frames.Fall
	return a
}

// stepCorpse moves a body on a step and reports whether it is still to be drawn.
func (a *enemyAnim) stepCorpse(grid physics.TileGrid) bool {
	a.dead++
	a.age++
	if a.falling && drop(grid, &a.box, &a.vy) {
		a.falling = false
		a.cue(cueLand)
	}
	if _, done := a.clip.frameCued(a.age, a.cues); !done {
		a.dead = 1
		return true
	}
	return a.dead < corpseSteps
}

// drop lets box fall a step at vy, speeding up, and reports whether it landed on the ground or a ledge.
func drop(grid physics.TileGrid, box *physics.Box, vy *float32) bool {
	secs := float32(sim.StepDuration.Seconds())
	*vy += corpseGravity * secs
	bottom := box.Bottom() + *vy*secs
	tw, th := grid.TileSize()
	col := int(math.Floor(float64((box.X + box.W/2) / tw)))
	row := int(math.Floor(float64(bottom / th)))
	_, rows := grid.GridSize()
	landed := grid.TileFlagsAt(col, row)&(physics.TileSolid|physics.TileOneWay) != 0 || row >= rows
	if landed {
		bottom = float32(row) * th
	}
	box.Y = bottom - box.H
	return landed
}

// anim returns the animation following e, which run.Enemies() lists at i, or nil before the enemies are followed.
func (z *zoneAnim) anim(i int, e sim.Enemy) *enemyAnim {
	if z == nil || i >= len(z.enemies) || z.enemies[i].id != e.ID {
		return nil
	}
	return &z.enemies[i]
}

// drawEnemy draws e, which run.Enemies() lists at i, from its frames, outlined by the attack signal while it winds up and brightened when hit, and reports whether it has frames; the Tide Bell's bell is drawn with its lighthouse and the Surveyor's head with its tripod.
func (z *zoneAnim) drawEnemy(d *core.Drawing, i int, e sim.Enemy, sg *sim.Signal) bool {
	if z == nil {
		return false
	}
	if e.Behavior == content.BossTideBell && z.atlas(tideBellZone, partBoss) != nil || e.Behavior == content.BossSurveyor && z.atlas(surveyorZone, partBoss) != nil ||
		e.Behavior == content.BossFloodgate && z.atlas(floodgateZone, partBoss) != nil {
		return true
	}
	if (e.Behavior == content.BossCanopy || e.ID == canopyClaw) && z.drawCanopyPart(d, e, sg) {
		return true
	}
	if e.Behavior == content.BossSundial && z.atlas(sundialZone, partBoss) != nil {
		z.drawSundialHeart(d, e, sg)
		return true
	}
	f := z.art.framesOf(e.ID)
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
	if e.Reflected {
		// A mirror shade out of reach lives in its pool's reflection, upside down under the water line and faint.
		d.Save()
		defer d.Restore()
		d.Translate(0, 2*e.Box.Bottom()).Scale(1, -1)
		d.SetAlpha(shadeAlpha)
	}
	if !e.Rope.Empty() {
		// The rope ties on at the hook atop the basket's frame.
		d.SetStrokeColor(colRope).SetLineWidth(outline)
		x := e.Box.X + e.Box.W/2
		d.BeginPath().MoveTo(x, e.Rope.Y).LineTo(x, e.Box.Bottom()-c.Pivot[1]/2+2).Stroke()
	}
	if c.Name == clipHold {
		// The vines reaching for the hero are drawn over it, after it, by drawGripArt.
		d.Save()
		defer d.Restore()
		clipBehind(d, a, e.Box)
	}
	if !e.Hidden {
		z.drawEnhanced(d, a, e, true)
	}
	// A disguised ambusher lies on the ground, not under it.
	z.drawEnemyFrame(d, a, e.Box, e.Hidden && a.frames.clips[clipHide] == nil, c, frame, sg, flash)
	if !e.Hidden {
		z.drawEnhanced(d, a, e, false)
		z.drawDisc(d, a, e)
	}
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
	z.drawCenterEffects(d)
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
	switch {
	case a.frames.Anchor == anchorWall:
	case hidden:
		y = box.Y
	}
	switch a.frames.Anchor {
	case anchorBack:
		x = box.X
		if facing < 0 {
			x = box.Right()
		}
	case anchorWall:
		switch c.Name {
		case clipMove, clipWindup:
			x = a.face
		case clipAttack:
			// The burst stands on the face and stretches as far as the body has reached out of it.
			lead := box.Right()
			if facing < 0 {
				lead = box.X
			}
			if s := abs(lead-a.face) / ((c.Canvas[0] - c.Pivot[0]) / 2); s > 1 {
				d.Save()
				defer d.Restore()
				d.Translate(a.face, y).Scale(s, 1)
				z.drawSprite(d, t, fr, 0, 0, c.Pivot[0]/2, c.Pivot[1]/2, facing, sg, flash)
				return
			}
			x = a.face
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

// tileNames are the tiles every zone's tile set has; drawArtTiles picks among them, and in place of one a set lacks, such as the coast's tuft, the plain top.
var tileNames = []string{
	"ground-top", "ground-top-2", "ground-top-3",
	"ground-fill", "ground-fill-2", "ground-fill-3",
	"ground-left", "ground-right", "ground-bottom",
	"ground-top-left", "ground-top-right", "ground-bottom-left", "ground-bottom-right",
	"ground-inner-top-left", "ground-inner-top-right", "ground-inner-bottom-left", "ground-inner-bottom-right",
	"ground-column", "ground-column-top", "ground-column-bottom",
	"platform-left", "platform", "platform-right",
}

// kitTopVariants are the extra top tiles a decoration kit draws where its zone's set draws its tuft, one to a kit.
var kitTopVariants = []string{"ground-top-crystals", "ground-top-moss", "ground-top-mushrooms", "ground-top-gear"}

// Variants that join in any order, the plain one weighted to show most.
var (
	topTiles  = []string{"ground-top", "ground-top", "ground-top-2", "ground-top-3", "ground-top-tuft"}
	fillTiles = []string{"ground-fill", "ground-fill", "ground-fill", "ground-fill-2", "ground-fill-3"}
)

// tileAt returns the tile drawn for the solid tile at c, r by which of its sides and corners face open air, as solid reports it, varying the plain tops and fills by place.
func tileAt(solid func(c, r int) bool, c, r int) string {
	top, bottom := !solid(c, r-1), !solid(c, r+1)
	left, right := !solid(c-1, r), !solid(c+1, r)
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
		return varyTile(topTiles, c, r)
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
	return varyTile(fillTiles, c, r)
}

// drawArtTiles draws the room's tiles in view from the zone's tile set, in one batch: the ground by its open sides and each run of ledges as a plank with two ends. It reports whether the zone has a tile set.
func (z *zoneAnim) drawArtTiles(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) bool {
	t := z.atlas(tilesOf(run), partTiles)
	// In a level, the stretches of the decoration kit's sub-biome take their ground and ledges from its tiles.
	var kit *atlasTier
	lv, biome := run.Level(), ""
	if s := z.scene(sceneOf(run)); s != nil && s.Decor != nil && lv != nil {
		kit, biome = z.atlas(s.Zone, decorPartPrefix+decorTiles), s.Decor.Biome
	}
	if t == nil {
		if kit == nil {
			return false
		}
		// A zone of a kit alone stands the kit's tiles where the placeholder ground leaves them room.
		drawTiles(d, run, camX, camY, vw, vh, func(c, r int) bool { return kitTile(run, lv, biome, c, r) })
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
		return gl == content.GlyphGround || gl == content.GlyphWater || gl == content.GlyphCrust || gl == content.GlyphHidden
	}
	runEnd := func(c, r int, glyph byte) string {
		switch l, rt := at(c-1, r) == glyph, at(c+1, r) == glyph; {
		case !l && rt:
			return "-left"
		case l && !rt:
			return "-right"
		}
		return ""
	}
	crusts := run.Crusts()
	windup := float32(run.Content().Terrain.CrustWindup.Seconds() * sim.StepRate)
	grid := run.Grid()
	ledge := func(c, r int) bool {
		return at(c, r) == content.GlyphLedge && grid.TileFlagsAt(c, r)&physics.TileOneWay != 0
	}
	// Past the room's walls and floor the ground goes on, where a margin or a lifted view shows it.
	c0, c1 := int(math.Floor(float64(camX/ts)))-1, int((camX+vw)/ts)+1
	r0, r1 := max(int(camY/ts)-1, 0), int((camY+vh)/ts)+1
	// A tile drawn for 4K covers its 60 points at two pixels a point; k makes up for a tier's rounding.
	z.sprites, z.rects = z.sprites[:0], z.rects[:0]
	z.decorSprites, z.decorRects = z.decorSprites[:0], z.decorRects[:0]
	// over are the frames laid over the tiles, the crust's cracks and its fall, drawn after them.
	var over [][3]int
	overNames := []string{"crust-crack-1", "crust-crack-2", "crust-fall-01", "crust-fall-02", "crust-fall-03"}
	add := func(name string, c, r int) bool {
		at, rects, sprites := t, &z.rects, &z.sprites
		fr, ok := sprite.Frame{}, false
		if kit != nil && biomeAt(lv, c, r) == biome {
			kns := []string{name}
			if name == "ground-top-tuft" {
				kns = kitTopVariants
			}
			if v, ok := kitStandIns[name]; ok {
				kns = append(kns, v)
			}
			for _, kn := range kns {
				if fr, ok = kit.atlas.Frames[kn+".png"]; ok {
					at, rects, sprites = kit, &z.decorRects, &z.decorSprites
					break
				}
			}
		}
		if !ok && t == nil {
			return false
		}
		if !ok {
			fr, ok = t.atlas.Frames[name+".png"]
		}
		if !ok && name == "ground-top-tuft" {
			fr, ok = t.atlas.Frames["ground-top.png"]
		}
		if !ok {
			return false
		}
		g := 1 / at.density
		k := ts / (fr.Width * g)
		*rects = append(*rects, core.Bounds{
			Origin: core.Point{X: core.Points(fr.X), Y: core.Points(fr.Y)},
			Size:   core.Size{Width: core.Points(fr.W), Height: core.Points(fr.H)},
		})
		*sprites = append(*sprites, core.RSXform{
			SCos: g * k,
			TX:   float32(c)*ts + fr.OffsetX*g*k,
			TY:   float32(r)*ts + fr.OffsetY*g*k,
		})
		return true
	}
	cols := len(rows[0])
	since := func(c, r int) int {
		if i := r*cols + c; i < len(z.ledgeSince) {
			return z.ledgeSince[i]
		}
		return 1 << 20
	}
	for r := r0; r <= r1; r++ {
		for c := c0; c <= c1; c++ {
			switch {
			case at(c, r) == content.GlyphCrust && z.addCrust(add, &over, crusts, windup, ts, c, r, runEnd(c, r, content.GlyphCrust)):
			case at(c, r) == content.GlyphWater && add(waterTile(c, runEnd(c, r, content.GlyphWater)), c, r):
			case solid(c, r):
				// A column between solid tiles stands as a fluted column where the set has one.
				if name := tileAt(solid, c, r); name != "ground-column" || !add(pillarAt(solid, c, r), c, r) {
					add(name, c, r)
				}
			case ledge(c, r):
				// A ledge growing back shows its beam, then a plank, before it is whole.
				if k := since(c, r); k < ledgeGrow && add(ledgeGrowTiles[k*len(ledgeGrowTiles)/ledgeGrow], c, r) {
					break
				}
				name := ledgeTile(at, c, r)
				switch l, rt := ledge(c-1, r), ledge(c+1, r); {
				case !l && rt:
					name = "platform-left"
				case l && !rt:
					name = "platform-right"
				}
				if !add(name, c, r) {
					// A set without the zone's variants draws the plain plank.
					add("platform", c, r)
				}
			case at(c, r) == content.GlyphLedge:
				// A broken ledge falls apart over the open air.
				if k := since(c, r); k < ledgeFall {
					add(ledgeFallTiles[k*len(ledgeFallTiles)/ledgeFall], c, r)
				}
			case at(c, r) == content.GlyphWreck:
				add(wreckTile(at, c, r), c, r)
			case at(c, r) == content.GlyphVine:
				add(vineTile(at, c, r), c, r)
			case at(c, r) == content.GlyphBridge:
				end := runEnd(c, r, content.GlyphBridge)
				add("bridge"+end, c, r)
				if at(c, r-1) == content.GlyphEmpty {
					add("bridge-rail"+end, c, r-1)
				}
			case at(c, r) == content.GlyphShaft:
				top := ""
				if at(c, r-1) != content.GlyphShaft {
					top = "-top"
				}
				switch {
				case at(c-1, r) != content.GlyphShaft:
					add("shaft"+top+"-left", c, r)
				case at(c+1, r) != content.GlyphShaft:
					add("shaft"+top+"-right", c, r)
				}
			}
		}
	}
	for _, o := range over {
		add(overNames[o[0]], o[1], o[2])
	}
	if t != nil {
		d.DrawAtlas(t.atlas.Image, z.rects, z.sprites, nil)
	}
	if len(z.decorSprites) > 0 {
		d.DrawAtlas(kit.atlas.Image, z.decorRects, z.decorSprites, nil)
	}
	return true
}

// A broken ledge falls through its frames in ledgeFall steps and one growing back shows its own for ledgeGrow, where the zone's tile set has them.
const (
	ledgeFall = 3 * 80 * sim.StepRate / 1000
	ledgeGrow = 2 * 120 * sim.StepRate / 1000
)

var (
	ledgeFallTiles = []string{"platform-fall-01", "platform-fall-02", "platform-fall-03"}
	ledgeGrowTiles = []string{"platform-grow-01", "platform-grow-02"}
)

// stepLedges counts the steps since each ledge tile of run's room broke or grew back, as its grid tells.
func (z *zoneAnim) stepLedges(run *sim.Run) {
	rows := run.Room().Rows()
	cols := len(rows[0])
	grid := run.Grid()
	fresh := len(z.ledgeGone) != len(rows)*cols
	if fresh {
		z.ledgeGone = slices.Grow(z.ledgeGone[:0], len(rows)*cols)[:len(rows)*cols]
		z.ledgeSince = slices.Grow(z.ledgeSince[:0], len(rows)*cols)[:len(rows)*cols]
	}
	for r, row := range rows {
		for c := range len(row) {
			i := r*cols + c
			if row[c] != content.GlyphLedge {
				continue
			}
			gone := grid.TileFlagsAt(c, r)&physics.TileOneWay == 0
			switch {
			case fresh:
				z.ledgeGone[i], z.ledgeSince[i] = gone, 1<<20
			case gone != z.ledgeGone[i]:
				z.ledgeGone[i], z.ledgeSince[i] = gone, 0
			default:
				z.ledgeSince[i]++
			}
		}
	}
}

// crustFall is how long a slab of crust takes to fall through its three frames, in steps.
const crustFall = 3 * 80 * sim.StepRate / 1000

// addCrust adds the crust tile at c, r, end being its place in its run: whole, gone, or whole under a crack, which over gets, as it cracks through its windup's two halves, and gone under its fall for crustFall steps after it gives way. It reports false where the zone's tile set has no crust.
func (z *zoneAnim) addCrust(add func(string, int, int) bool, over *[][3]int, crusts []sim.Crust, windup, ts float32, c, r int, end string) bool {
	x, y := (float32(c)+0.5)*ts, (float32(r)+0.5)*ts
	i := slices.IndexFunc(crusts, func(k sim.Crust) bool {
		return x >= k.Box.X && x < k.Box.Right() && y >= k.Box.Y && y < k.Box.Bottom()
	})
	if i < 0 {
		return add("crust"+end, c, r)
	}
	k := crusts[i]
	if k.Gone {
		if !add("crust-gone"+end, c, r) {
			return false
		}
		if i < len(z.fell) && z.fell[i] >= 0 && z.fell[i] < crustFall {
			*over = append(*over, [3]int{2 + z.fell[i]*3/crustFall, c, r})
		}
		return true
	}
	if !add("crust"+end, c, r) {
		return false
	}
	if k.Cracking {
		*over = append(*over, [3]int{min(int(2*float32(k.Age)/max(windup, 1)), 1), c, r})
	}
	return true
}

// waterTile returns the water tile of column c, end being its place in its pool, varying the plain water by place.
func waterTile(c int, end string) string {
	if end != "" {
		return "water" + end
	}
	if h := uint32(c) * 2654435761; h>>16%3 == 0 {
		return "water-2"
	}
	return "water"
}

// sceneHeight is the height of a scene layer's canvas, in game points.
const sceneHeight = 1080

// drawBackdrop draws the sky and the layers behind the play of run's zone, with the props this room stands on them, and reports whether the zone has a scene.
func (z *zoneAnim) drawBackdrop(d *core.Drawing, run *sim.Run, camX, camY, vw, vh float32) bool {
	s := z.scene(sceneOf(run))
	if s == nil {
		return false
	}
	t := z.atlas(s.Zone, partScene)
	props := z.atlas(s.Zone, partProps)
	if t == nil {
		drawPlaceholderBackdrop(d, run, camX, camY, vw, vh)
	} else {
		d.SetFillColor(s.sky).FillRect(0, 0, vw, vh)
	}
	rw, _ := run.Size()
	rh := run.Horizon()
	// The layers stand on the room's bottom, or a level's main path, and in a room taller than the view sink below it as the camera climbs, each at its own depth.
	bottom := rh - camY
	climb := max(0, bottom-vh)
	kit, share := z.kitScene(run, s, camX, vw)
	for _, l := range s.Layers {
		if l.Front {
			continue
		}
		top := bottom - sceneHeight - climb*(1-l.Scroll)
		p, x, ok := z.roomProp(run, s, l, rw)
		if ok && p.Behind {
			z.drawProp(d, props, p, x-camX*l.Scroll, top)
		}
		z.drawBlended(d, t, kit, share, l, camX, top, vw)
		if ok && !p.Behind {
			z.drawProp(d, props, p, x-camX*l.Scroll, top)
		}
		z.drawLandmarks(d, run, l, camX, top, vw)
	}
	return true
}

// roomProp returns the prop this room of run stands on layer l and where along the layer its middle stands, somewhere a desktop view's travel across the layer shows, or false if l has none.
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
	vw := run.Content().Camera.Width
	span := vw + max(rw-vw, 0)*l.Scroll
	return p, w/2 + float32(pick>>8%1000)/1000*max(span-w, 0), true
}

// drawProp draws prop p with the middle of its foot at x and its base below the top of its layer.
func (z *zoneAnim) drawProp(d *core.Drawing, t *atlasTier, p sceneProp, x, top float32) {
	fr := t.atlas.Frames[p.Name+".png"]
	z.drawSprite(d, t, fr, x, top+p.Base/2, fr.Width/t.density/2, fr.Height/t.density, 1, nil, false)
}

// drawForeground draws the layers of run's zone in front of the play, sunk below the room's bottom by their drop.
func (z *zoneAnim) drawForeground(d *core.Drawing, run *sim.Run, camX, camY, vw float32) {
	s := z.scene(sceneOf(run))
	if s == nil {
		return
	}
	t := z.atlas(s.Zone, partScene)
	rh := run.Horizon()
	kit, share := z.kitScene(run, s, camX, vw)
	for _, l := range s.Layers {
		if l.Front {
			z.drawBlended(d, t, kit, share, l, camX, rh-camY-sceneHeight+l.Drop/2, vw)
		}
	}
	z.drawForegroundPieces(d, run, camX, camY, vw)
}

// kitScene returns the scene of the decoration kit's sub-biome for scene s and how much of the view around camX it shows, or nil where s has no kit.
func (z *zoneAnim) kitScene(run *sim.Run, s *scene, camX, vw float32) (*atlasTier, float32) {
	if s.Decor == nil {
		return nil, 0
	}
	return z.atlas(s.Zone, decorPartPrefix+decorScene), biomeShare(run, s.Decor.Biome, camX, vw)
}

// drawBlended draws layer l of the zone's own scene t, if it has one, and over it the kit's, as much as share of the view shows the kit's sub-biome.
func (z *zoneAnim) drawBlended(d *core.Drawing, t, kit *atlasTier, share float32, l sceneLayer, camX, top, vw float32) {
	if t != nil && (kit == nil || share < 1) {
		z.drawLayer(d, t, l, camX, top, vw)
	}
	if kit != nil && share > 0 {
		d.SetAlpha(share)
		z.drawLayer(d, kit, l, camX, top, vw)
		d.SetAlpha(1)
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
