package bots

import (
	"strings"
	"time"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/random"
	"github.com/oneo-me/game-test-02/sim"
)

// How Ilo fights a boss: it waits standoff points from the boss's body for an opening, jumps the shockwaves running along the ground, runs out from under the shadows of falling strikes, dodging when it cannot, runs past the pillar a scan will stop at to hide behind it, and climbs to a ledge above gates closing along the ground.
const (
	standoff float32 = 320
	// waveLead is how many steps before a shockwave reaches the hero a well-timed jump leaves the ground, enough to rise over it.
	waveLead = 6
	// warnFor is how long a boss's windup keeps the bot ready for the shockwaves that follow it.
	warnFor = 6 * time.Second
)

// waveTrack follows one shockwave from step to step.
type waveTrack struct {
	box physics.Box
	vx  float32
	// alertAt is the step from which the bot answers it, offset how early or late its jump is timed, and answered that it has jumped or dodged.
	alertAt, offset int
	answered, seen  bool
}

// shadowTrack follows the shadow of one falling strike, a signal of no attacker the bot tracks.
type shadowTrack struct {
	zone            physics.Box
	eta             int
	alertAt, offset int
	// dir is the way the bot runs out from under it, once picked.
	dir          int
	dodged, seen bool
}

// scanTrack follows a scan or cross the bot has noticed: the ground its lasers will sweep, from its windup until the lasers are gone. Cover lies right of the pillar the laser from the left wall stops at, zone's right end, and left of the one the laser from the right wall stops at, back's left end, when a cross sends it.
type scanTrack struct {
	zone, back physics.Box
	alertAt    int
	seen       bool
}

// gateTrack follows gates the bot has noticed closing: the top of the ground they close over, from their windup until they are gone, and the node above them it climbs to.
type gateTrack struct {
	top     float32
	alertAt int
	goal    *node
}

// closes reports whether a move closes gates along the ground that no jump or dodge passes, only the ledges above them.
func closes(source string) bool { return strings.HasSuffix(source, "/gates") }

// sweeps reports whether a move sweeps a laser along the ground that no jump or dodge passes, only cover: a scan or the two lasers of a cross.
func sweeps(source string) bool {
	return strings.HasSuffix(source, "/scan") || strings.HasSuffix(source, "/cross")
}

// jumpClear is how tall a shockwave the bot has learned a full jump clears; it dodges through taller ones.
const jumpClear float32 = 200

// boss returns the track of a boss's body in sight, or nil.
func (b *Ilo) boss() *track {
	for i := range b.tracks {
		if t := &b.tracks[i]; t.enemy && t.view.Boss {
			return t
		}
	}
	return nil
}

// trackAt returns the track whose box is box, or nil.
func (b *Ilo) trackAt(box physics.Box) *track {
	for i := range b.tracks {
		if b.tracks[i].box == box {
			return &b.tracks[i]
		}
	}
	return nil
}

// watch follows the shockwaves and shadows in sight, noticing each new one after the bot's reaction time. A shockwave that follows a boss's windup the bot noticed needs no new reaction.
func (b *Ilo) watch(obs *Observation, dt time.Duration, rng *random.Stream) {
	for _, s := range obs.Signals {
		if t := b.trackAt(s.Attacker); t != nil && t.view.Boss && b.warnedAt != b.step-s.Age {
			b.warnedAt = b.step - s.Age
			b.warnDelay, _ = b.notice(dt, rng)
		}
	}
	for i := range b.waves {
		b.waves[i].seen = false
	}
	for _, h := range obs.Hazards {
		if h.VX == 0 || h.VY != 0 || sweeps(h.Source) || closes(h.Source) {
			continue
		}
		step := h.VX * float32(dt.Seconds())
		var w *waveTrack
		for i := range b.waves {
			t := &b.waves[i]
			if !t.seen && t.box.Y == h.Box.Y && abs(t.box.X+step-h.Box.X) <= abs(step)+1 {
				w = t
				break
			}
		}
		if w == nil {
			delay, offset := b.notice(dt, rng)
			at := b.step + delay
			if b.warnedAt >= 0 && b.step-b.warnedAt <= toSteps(warnFor, dt) {
				at = max(b.step, b.warnedAt+b.warnDelay)
			}
			b.waves = append(b.waves, waveTrack{alertAt: at, offset: offset})
			w = &b.waves[len(b.waves)-1]
		}
		w.box, w.vx, w.seen = h.Box, h.VX, true
	}
	kept := b.waves[:0]
	for _, w := range b.waves {
		if w.seen {
			kept = append(kept, w)
		}
	}
	b.waves = kept

	for i := range b.shadows {
		b.shadows[i].seen = false
	}
	for _, s := range obs.Signals {
		if s.Zone.Empty() || travels(s.Source) || sweeps(s.Source) || closes(s.Source) || stops(s.Source) || b.trackAt(s.Attacker) != nil {
			continue
		}
		var sh *shadowTrack
		for i := range b.shadows {
			if b.shadows[i].zone == s.Zone {
				sh = &b.shadows[i]
			}
		}
		if sh == nil {
			delay, offset := b.notice(dt, rng)
			b.shadows = append(b.shadows, shadowTrack{zone: s.Zone, alertAt: b.step + delay, offset: offset})
			sh = &b.shadows[len(b.shadows)-1]
		}
		sh.eta, sh.seen = s.Windup-s.Age, true
	}
	keptShadows := b.shadows[:0]
	for _, s := range b.shadows {
		if s.seen {
			keptShadows = append(keptShadows, s)
		}
	}
	b.shadows = keptShadows
}

// watchScan notices a scan's windup after the bot's reaction time and keeps its zone in mind until its laser is gone.
func (b *Ilo) watchScan(obs *Observation, dt time.Duration, rng *random.Stream) {
	var zone, back physics.Box
	for _, s := range obs.Signals {
		if !sweeps(s.Source) {
			continue
		}
		// The laser from the left wall sweeps from its inner face; the cross's other one ends at the right wall.
		if s.Zone.X <= tileW+1 {
			zone = s.Zone
		} else {
			back = s.Zone
		}
	}
	if !zone.Empty() {
		if b.scan.zone != zone || b.scan.back != back {
			delay, _ := b.notice(dt, rng)
			b.scan = scanTrack{zone: zone, back: back, alertAt: b.step + delay}
		}
		b.scan.seen = true
		return
	}
	for _, h := range obs.Hazards {
		if sweeps(h.Source) {
			return
		}
	}
	b.scan = scanTrack{}
}

// watchGates notices gates' windup after the bot's reaction time, plans the room as it stands then, and keeps the gates in mind until they are gone.
func (b *Ilo) watchGates(obs *Observation, dt time.Duration, rng *random.Stream) {
	top := float32(0)
	for _, s := range obs.Signals {
		if closes(s.Source) {
			top = s.Zone.Y
		}
	}
	for _, h := range obs.Hazards {
		if closes(h.Source) {
			top = h.Box.Y
		}
	}
	switch {
	case top == 0:
		b.gate = gateTrack{}
	case b.gate.top == 0:
		delay, _ := b.notice(dt, rng)
		b.gate = gateTrack{top: top, alertAt: b.step + delay}
		// Slams break ledges and the second phase drops some, so the plan is drawn anew from the room as it stands.
		b.nav = newNavMap(obs.Grid, obs.Baskets)
	}
}

// rise returns how to climb to the nearest ledge above noticed gates, and to hold still once there; ok is false while no gates threaten.
func (b *Ilo) rise(obs *Observation) (move float32, jump, ok bool) {
	g := &b.gate
	if g.top == 0 || b.step < g.alertAt || b.nav == nil || obs.Grid == nil {
		return 0, false, false
	}
	h := obs.Hero
	if !h.Grounded {
		if b.landX == 0 {
			return 0, false, true
		}
		return b.steer(h.Box), false, true
	}
	b.landX = 0
	if h.Box.Bottom() <= g.top+1 {
		return 0, false, true
	}
	m := b.nav
	from, on := m.at(h.Box)
	if !on {
		return 0, false, false
	}
	var p []edge
	if g.goal != nil {
		p = m.path(from, *g.goal)
	}
	if len(p) == 0 {
		g.goal, p = b.above(from, g.top)
	}
	if len(p) == 0 {
		return 0, false, false
	}
	b.plan = p
	move, jump, _, ok = b.take(obs, from, p)
	return move, jump, ok
}

// above returns the node whose feet stand no lower than top that the cheapest path from from reaches, and that path, or nil.
func (b *Ilo) above(from node, top float32) (*node, []edge) {
	m := b.nav
	var best *node
	var bestPath []edge
	cost := 0
	for y := range m.rows {
		if float32(y+1)*m.tile > top {
			break
		}
		for x := range m.cols {
			n := node{x, y}
			if _, ok := m.edges[n]; !ok {
				continue
			}
			p := m.path(from, n)
			if len(p) == 0 {
				continue
			}
			c := 0
			for _, e := range p {
				c += e.cost
			}
			if best == nil || c < cost {
				best, bestPath, cost = &n, p, c
			}
		}
	}
	return best, bestPath
}

// cover returns the way to run to hide from a noticed scan or cross: right, past the pillar the laser from the left stops at, while the hero stands in its way, and left, past the one the laser from the right stops at.
func (b *Ilo) cover(hero physics.Box) (move float32, ok bool) {
	if b.scan.zone.Empty() || b.step < b.scan.alertAt {
		return 0, false
	}
	// The pillar is a tile wide; the hero hides once wholly past it.
	if hero.X < b.scan.zone.Right()+tileW {
		return 1, true
	}
	if !b.scan.back.Empty() && hero.Right() > b.scan.back.X-tileW {
		return -1, true
	}
	return 0, false
}

// scanAhead reports whether moving toward dir steps back into a noticed scan's or cross's way.
func (b *Ilo) scanAhead(hero physics.Box, dir int) bool {
	if b.scan.zone.Empty() || b.step < b.scan.alertAt {
		return false
	}
	if dir > 0 {
		return !b.scan.back.Empty() && hero.Right()+24 > b.scan.back.X-tileW
	}
	return hero.X-24 < b.scan.zone.Right()+tileW
}

// tileW is the width of a room's tile, the width of a salt pillar.
const tileW = 60

// waveEta returns how many steps until w reaches the hero, running at its speed now, 0 while it does, and -1 once it has passed.
func waveEta(w *waveTrack, hero sim.Hero, dt time.Duration) int {
	box := hero.Box
	if overlaps(box, w.box) {
		return 0
	}
	gap, closing := w.box.X-box.Right(), abs(w.vx)+hero.VX
	if w.vx > 0 {
		gap, closing = box.X-w.box.Right(), abs(w.vx)-hero.VX
	}
	if gap < 0 {
		return -1
	}
	return int(gap / (max(closing, 1) * float32(dt.Seconds())))
}

// overWave reports whether to jump a shockwave about to arrive, early or late by its offset, and the way to dash through it when caught too low in the air or when it stands too tall to jump, or 0.
func (b *Ilo) overWave(obs *Observation, dt time.Duration) (jump bool, dash int) {
	h := obs.Hero
	for i := range b.waves {
		w := &b.waves[i]
		if w.answered || b.step < w.alertAt {
			continue
		}
		k := waveEta(w, h, dt)
		if k < 0 || k > waveLead+w.offset {
			continue
		}
		if w.box.H > jumpClear {
			// Too tall to jump: dash through it as it arrives, against the way it runs.
			if k <= toSteps(b.lead, dt)+w.offset && b.canDodge(obs) {
				w.answered, dash = true, -sign(w.vx)
			}
			continue
		}
		switch {
		case h.Grounded && b.jumpLeft == 0:
			// A jump still held lets go first, and the press comes a step later.
			w.answered, jump = !b.jumpHeld, true
		case h.Box.Bottom() > w.box.Y && k <= 2:
			// Too late to jump: dash through it, against the way it runs.
			w.answered, dash = true, -sign(w.vx)
		}
	}
	return jump, dash
}

// waveComing reports whether a noticed shockwave will reach the hero within the skill's hop back, which would carry the hero onto it.
func (b *Ilo) waveComing(hero sim.Hero, dt time.Duration) bool {
	for i := range b.waves {
		w := &b.waves[i]
		if k := waveEta(w, hero, dt); b.step >= w.alertAt && k >= 0 && k < 45 {
			return true
		}
	}
	return false
}

// inShadow returns the noticed shadow the hero stands in, or nil.
func (b *Ilo) inShadow(hero physics.Box) *shadowTrack {
	for i := range b.shadows {
		if s := &b.shadows[i]; b.step >= s.alertAt && overlaps(hero, s.zone) {
			return s
		}
	}
	return nil
}

// escape returns the way out from under the shadow the hero stands in: the nearer side whose floor no other shadow, wall or resting part of a boss covers.
func (b *Ilo) escape(obs *Observation) (move float32, ok bool) {
	h := obs.Hero.Box
	s := b.inShadow(h)
	if s == nil {
		return 0, false
	}
	if s.dir == 0 {
		hx, _ := h.Center()
		best := float32(-1)
		for _, dir := range []int{-1, 1} {
			x := s.zone.X - h.W/2 - 10
			if dir > 0 {
				x = s.zone.Right() + h.W/2 + 10
			}
			spot := physics.Box{X: x - h.W/2, Y: h.Y, W: h.W, H: h.H}
			if b.covered(spot, s) || blocked(obs.Grid, spot) || onPart(spot, obs.BossParts) {
				continue
			}
			if d := abs(x - hx); best < 0 || d < best {
				best, s.dir = d, dir
			}
		}
		if s.dir == 0 {
			// Hemmed in on both sides, it stays and dodges.
			return 0, true
		}
	}
	return float32(s.dir), true
}

// onPart reports whether spot touches a boss's part, such as an arm resting on the ground between claps.
func onPart(spot physics.Box, parts []physics.Box) bool {
	for _, p := range parts {
		if overlaps(spot, p) {
			return true
		}
	}
	return false
}

// covered reports whether a noticed shadow other than except covers spot.
func (b *Ilo) covered(spot physics.Box, except *shadowTrack) bool {
	for i := range b.shadows {
		if s := &b.shadows[i]; s != except && b.step >= s.alertAt && overlaps(spot, s.zone) {
			return true
		}
	}
	return false
}

// blocked reports whether a wall stands where spot is, or there is no floor under it.
func blocked(grid physics.TileGrid, spot physics.Box) bool {
	if grid == nil {
		return false
	}
	tile, _ := grid.TileSize()
	cols, _ := grid.GridSize()
	for _, x := range []float32{spot.X, spot.Right()} {
		col := int(x / tile)
		if x < 0 || col >= cols {
			return true
		}
		if grid.TileFlagsAt(col, int((spot.Bottom()-1)/tile))&physics.TileSolid != 0 {
			return true
		}
		if grid.TileFlagsAt(col, int(spot.Bottom()/tile+0.5))&(physics.TileSolid|physics.TileOneWay) == 0 {
			return true
		}
	}
	return false
}

// shadowAhead reports whether moving toward dir steps into a noticed shadow.
func (b *Ilo) shadowAhead(hero physics.Box, dir int) bool {
	return b.covered(hero.Translated(float32(dir)*24, 0), nil)
}

// shadowDodge returns the shadow the hero is still in when its strike is about to fall, early or late by its offset, for the bot to dash out of it, or nil.
func (b *Ilo) shadowDodge(obs *Observation, dt time.Duration) *shadowTrack {
	s := b.inShadow(obs.Hero.Box)
	if s == nil || s.dodged || s.eta > toSteps(b.lead, dt)+s.offset {
		return nil
	}
	s.dodged = true
	return s
}

// waitFor returns how to move to wait standoff points from the boss's body, on the hero's side of it, for it to open to hits.
func (b *Ilo) waitFor(boss *track, hero physics.Box) (move float32, dir int) {
	hx, _ := hero.Center()
	bx, _ := boss.box.Center()
	side := sign(hx - bx)
	want := bx + float32(side)*(boss.box.W/2+standoff)
	if abs(want-hx) <= 16 {
		return 0, -side
	}
	return float32(sign(want - hx)), sign(want - hx)
}
