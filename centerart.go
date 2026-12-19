package main

import (
	"math"
	"strings"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo/core"
)

// The continent center draws from art/zones/center as its README lays it out: the parts enhanced enemies wear over their own frames, the stalled figures' blinks, the gatekeeper's disc, and the still fountain and fluted columns among its tiles.
const centerZone = "center"

// partEnhanced is the center's atlas of the parts enhanced enemies wear.
const partEnhanced = "enhanced"

var enhancedParts = []string{
	"halo-small", "halo-medium", "halo-large", "halo-broken",
	"spines-small", "spines-medium", "spines-large",
}

// centerTiles are the center's tiles beyond every zone's set, and centerProps its props that stand in the room rather than on a layer.
var (
	centerTiles = []string{"pillar-top", "pillar", "pillar-2", "pillar-3", "pillar-foot", "water-left", "water", "water-2", "water-3", "water-right"}
	centerProps = []string{"fountain"}
)

const (
	// A halo floats haloGap 4K pixels over the top of the enemy's frame; the spines' collar sits spinesSink of the hurtbox's height into its back, behindShare of its width toward its tail.
	haloGap     = 24
	spinesSink  = 0.2
	behindShare = 0.15
	// An enemy up to smallParts 4K pixels wide wears the small parts and one from largeParts the large.
	smallParts = 160
	largeParts = 360
	// haloBurst is how many steps a dying enemy's halo bursts for, growing by haloGrow.
	haloBurst = 200 * sim.StepRate / 1000
	haloGrow  = 0.35
	// discSpeed is how fast a gatekeeper's disc flies, in game points per second, and discFrame how many steps each of its frames shows; it leaves the hand discHand game points ahead and discHeight up.
	discSpeed  = 1800
	discFrame  = 60 * sim.StepRate / 1000
	discHand   = 60
	discHeight = 78
	// fountainSink is how far below the pool's surface the fountain's foot stands, in 4K pixels.
	fountainSink = 40
)

// framesOf returns the frames enemy id draws: its own, or for an enhanced enemy those of the enemy it enhances.
func (art *zoneArt) framesOf(id string) *enemyFrames {
	if f := art.enemies[id]; f != nil {
		return f
	}
	return art.enemies[strings.TrimSuffix(id, content.EnhancedSuffix)]
}

// enhancedArt returns the tier drawn of the parts enhanced enemies wear, or nil before they are wired.
func (z *zoneAnim) enhancedArt() *atlasTier { return z.atlas(centerZone, partEnhanced) }

// partsSize returns the size of the parts an enemy wears, by how wide its frames are or, without frames, its hurtbox.
func partsSize(f *enemyFrames, box physics.Box) string {
	w := box.W * 2
	if f != nil {
		w = f.clips[clipMove].Canvas[0]
	}
	switch {
	case w <= smallParts:
		return "small"
	case w >= largeParts:
		return "large"
	}
	return "medium"
}

// haloAt returns where the bottom middle of an enemy's halo floats: over the top of its frame, or of its hurtbox without frames.
func haloAt(f *enemyFrames, box physics.Box) (x, y float32) {
	top := box.Y
	if f != nil {
		top = box.Bottom() - f.clips[clipMove].Pivot[1]/2
	}
	return box.X + box.W/2, top - haloGap/2
}

// drawEnhanced draws the parts an enhanced enemy e wears, a following it if it has frames: the spines behind it, or the halo over it. It reports false where the parts are not wired.
func (z *zoneAnim) drawEnhanced(d *core.Drawing, a *enemyAnim, e sim.Enemy, behind bool) bool {
	t := z.enhancedArt()
	if t == nil {
		return false
	}
	if !e.Enhanced || e.Hidden {
		return true
	}
	var f *enemyFrames
	facing := e.Facing
	if a != nil {
		f, facing = a.frames, a.facing
	}
	size := partsSize(f, e.Box)
	if behind {
		fr := t.atlas.Frames["spines-"+size+".png"]
		x := e.Box.X + e.Box.W/2 - float32(facing)*e.Box.W*behindShare
		z.drawSprite(d, t, fr, x, e.Box.Y+e.Box.H*spinesSink, fr.Width/t.density/2, fr.Height/t.density, facing, nil, false)
		return true
	}
	fr := t.atlas.Frames["halo-"+size+".png"]
	x, y := haloAt(f, e.Box)
	z.drawSprite(d, t, fr, x, y, fr.Width/t.density/2, fr.Height/t.density, facing, nil, false)
	return true
}

// halo is the halo of an enhanced enemy bursting as it dies: where its bottom middle floated, how wide it was in 4K pixels and the steps since.
type halo struct {
	x, y, w float32
	age     int
}

// burstHalo bursts the halo of a, which just fell, if it wore one.
func (z *zoneAnim) burstHalo(a *enemyAnim) {
	t := z.enhancedArt()
	if t == nil || !a.enhanced {
		return
	}
	x, y := haloAt(a.frames, a.box)
	w := t.atlas.Frames["halo-"+partsSize(a.frames, a.box)+".png"].Width / t.density
	z.halos = append(z.halos, halo{x: x, y: y, w: w})
}

// shard is a stalled figure breaking into shards where it blinked from, playing the first half of its move.
type shard struct {
	anim enemyAnim
	age  int
}

// blinkHalf returns the steps of the first half of a stalled figure's blink, m, which breaks it apart; the second half gathers it again.
func blinkHalf(m *clip) int {
	ms := 0
	for _, v := range m.MS[:len(m.MS)/2] {
		ms += v
	}
	return (ms*sim.StepRate + 999) / 1000
}

// stepCenter moves the shards and the bursting halos on a step, dropping those played out.
func (z *zoneAnim) stepCenter() {
	shards := z.shards[:0]
	for _, s := range z.shards {
		if s.age++; s.age < blinkHalf(s.anim.frames.clips[clipMove]) {
			shards = append(shards, s)
		}
	}
	z.shards = shards
	halos := z.halos[:0]
	for _, h := range z.halos {
		if h.age++; h.age < haloBurst {
			halos = append(halos, h)
		}
	}
	z.halos = halos
}

// drawCenterEffects draws the shards of the stalled figures that blinked and the halos bursting.
func (z *zoneAnim) drawCenterEffects(d *core.Drawing) {
	for i := range z.shards {
		s := &z.shards[i]
		m := s.anim.frames.clips[clipMove]
		frame, _ := m.frameCued(s.age, nil)
		z.drawEnemyFrame(d, &s.anim, s.anim.box, false, m, frame, nil, false)
	}
	t := z.enhancedArt()
	if t == nil {
		return
	}
	fr := t.atlas.Frames["halo-broken.png"]
	for _, h := range z.halos {
		k := float32(h.age) / haloBurst
		s := h.w / (fr.Width / t.density) * (1 + haloGrow*k)
		hh := fr.Height / t.density * s
		d.Save()
		d.SetAlpha(1 - k*k)
		d.Translate(h.x, h.y-hh/2).Scale(s, s)
		z.drawSprite(d, t, fr, 0, 0, fr.Width/t.density/2, fr.Height/t.density/2, 1, nil, false)
		d.Restore()
	}
}

// aimDisc keeps how far ahead a gatekeeper's disc will fly, from the zone of the throw it winds up.
func (z *zoneAnim) aimDisc(a *enemyAnim, e sim.Enemy, signals []sim.Signal) {
	if a.frames == nil || !a.frames.Copies || e.Move != sim.CopyThrow || e.Phase != sim.EnemyWindup {
		return
	}
	if sg := signalOf(signals, e.Box); sg != nil {
		cx := e.Box.X + e.Box.W/2
		a.reach = max(abs(sg.Zone.X-cx), abs(sg.Zone.Right()-cx)) - discHand
	}
}

// drawDisc draws the brass disc a gatekeeper throws, spinning from its hand across the zone of its throw as the attack plays.
func (z *zoneAnim) drawDisc(d *core.Drawing, a *enemyAnim, e sim.Enemy) {
	f := a.frames
	if !f.Copies || a.move != sim.CopyThrow || a.playing() != clipAttack || len(f.Parts) == 0 || a.reach <= 0 {
		return
	}
	c := a.clip
	thrown := a.age - c.MS[0]*sim.StepRate/1000
	flight := int(a.reach / discSpeed * sim.StepRate)
	if thrown < 0 || thrown >= flight {
		return
	}
	t := z.atlas(f.Zone, partEnemies)
	fr := t.atlas.Frames[f.Dir+"/"+f.Parts[thrown/max(discFrame, 1)%len(f.Parts)]+".png"]
	x := e.Box.X + e.Box.W/2 + float32(a.facing)*(discHand+a.reach*float32(thrown)/float32(flight))
	z.drawSprite(d, t, fr, x, e.Box.Bottom()-discHeight, fr.Width/t.density/2, fr.Height/t.density/2, a.facing, nil, false)
}

// pillarAt returns the column tile at c, r, a column one tile wide between solid tiles above and below, as solid reports them: its top under the wider ground it carries, its foot on the wider ground it stands on, and its shaft between, varied by place.
func pillarAt(solid func(c, r int) bool, c, r int) string {
	wide := func(c, r int) bool { return solid(c, r) && (solid(c-1, r) || solid(c+1, r)) }
	switch {
	case wide(c, r-1):
		return "pillar-top"
	case wide(c, r+1):
		return "pillar-foot"
	}
	h := uint32(r)*2654435761 ^ uint32(c)*40503
	return []string{"pillar", "pillar", "pillar-2", "pillar-3"}[h>>7%4]
}

// fountain is where the still fountain of a pool stands: the middle of its foot, in game points.
type fountain struct{ x, y float32 }

// drawFountains draws the still fountain in the middle of each pool of run's room behind the play, where the zone's props have it.
func (z *zoneAnim) drawFountains(d *core.Drawing, run *sim.Run) {
	if z == nil {
		return
	}
	t := z.atlas(run.Zone().ID, partProps)
	if t == nil {
		return
	}
	fr, ok := t.atlas.Frames["fountain.png"]
	if !ok {
		return
	}
	for _, f := range z.roomFountains(run.Room()) {
		z.drawSprite(d, t, fr, f.x, f.y, fr.Width/t.density/2, fr.Height/t.density, 1, nil, false)
	}
}

// roomFountains returns the fountains of room, one in the middle of each run of water, found once per room.
func (z *zoneAnim) roomFountains(room *content.Room) []fountain {
	if z.fountainsOf == room {
		return z.fountains
	}
	z.fountainsOf, z.fountains = room, z.fountains[:0]
	ts := float32(room.TileSize)
	for r, row := range room.Rows() {
		for c := 0; c < len(row); c++ {
			if row[c] != content.GlyphWater {
				continue
			}
			end := c
			for end+1 < len(row) && row[end+1] == content.GlyphWater {
				end++
			}
			z.fountains = append(z.fountains, fountain{x: float32(c+end+1) / 2 * ts, y: float32(r)*ts + fountainSink/2})
			c = end
		}
	}
	return z.fountains
}

// turn returns the angle in radians of a vector, for parts that turn to the way they fly.
func turn(dx, dy float32) float32 { return float32(math.Atan2(float64(dy), float64(dx))) }
