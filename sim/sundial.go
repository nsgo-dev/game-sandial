package sim

import (
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
)

// Hour is an hour of the sundial's fight, which replays the day that was stopped.
type Hour uint8

const (
	// HourDawn is the first: the gnomon sweeps slowly and its long shadow moves from the left wall to the right.
	HourDawn Hour = iota
	// HourNoon is the second: the gnomon stands upright over its short shadow, light falls row by row, the marks fire outward and the dial turns its platforms.
	HourNoon
	// HourDusk is the last: the shadow covers the ground but for a few lit spots, the gnomon sweeps there and back, faster, and the dial stops time.
	HourDusk
)

// String returns "dawn", "noon" or "dusk".
func (h Hour) String() string {
	switch h {
	case HourNoon:
		return "noon"
	case HourDusk:
		return "dusk"
	}
	return "dawn"
}

// Shade names the sundial's shadow as a hazard's source, after its id, such as giant_sundial/shade.
const Shade = content.MoveShade

// tell advances the sundial by a step: its hour, which its health sets, its shadow, which drains whoever stands in it, and the moves of the hour's pattern.
func (r *Run) tell() {
	b := r.boss
	row := b.row
	b.hourAge++
	r.nextHour()
	b.shadeX += row.ShadeSpeed * float32(StepDuration.Seconds())
	r.drainShade()
	b.age++
	switch b.phase {
	case EnemyIdle:
		if b.age < b.wait {
			return
		}
		pattern := r.hourPattern()
		b.move = pattern[b.next%len(pattern)]
		b.next = (b.next + 1) % len(pattern)
		b.setPhase(EnemyWindup)
		switch b.move {
		case content.MoveGnomon:
			b.sweepsLeft = 1
			if b.hour == HourDusk {
				b.sweepsLeft = row.DuskSweeps
			}
		case content.MoveLight:
			b.rowsLeft = row.LightRows
			b.rowAt = float32(b.rng.Float64()) * float32(row.LightSpacing)
			b.spots = r.lightRow()
		case content.MoveMarks:
			b.spots = r.markLanes()
		}
	case EnemyWindup:
		if b.age < b.windup(b.move) {
			return
		}
		switch b.move {
		case content.MoveGnomon:
			r.sweepGnomon()
			b.setPhase(EnemyAttack)
		case content.MoveLight:
			for _, s := range b.spots {
				b.hazards = append(b.hazards, hazard{box: s, left: steps(row.LightTime), damage: row.LightDamage, source: b.source(content.MoveLight)})
			}
			if b.rowsLeft--; b.rowsLeft > 0 {
				// The next row lies half a gap off, so the hero moves between rows.
				b.rowAt += float32(row.LightSpacing) / 2
				b.spots = r.lightRow()
				b.setPhase(EnemyWindup)
				return
			}
			b.spots = nil
			b.setPhase(EnemyAttack)
		case content.MoveMarks:
			r.fireMarks()
			b.spots = nil
			b.volley++
			b.setPhase(EnemyAttack)
		case content.MoveStop:
			r.stopTime()
			b.rest()
		}
	case EnemyAttack:
		if r.hazardsOf(b.move) {
			b.gap = 0
			return
		}
		switch b.move {
		case content.MoveGnomon:
			if b.sweepsLeft > 0 {
				if b.gap++; b.gap >= steps(row.SweepGap) {
					r.sweepGnomon()
				}
				return
			}
		case content.MoveMarks:
			b.rest()
			return
		}
		b.sink()
		b.setPhase(EnemyRecover)
	case EnemyRecover:
		if b.age >= steps(row.HeartOpen) {
			b.raise()
			b.rest()
		}
	}
}

// hourPattern returns the moves of the sundial's hour.
func (r *Run) hourPattern() []string {
	row := r.boss.row
	switch r.boss.hour {
	case HourNoon:
		return row.NoonPattern
	case HourDusk:
		return row.DuskPattern
	}
	return row.Pattern
}

// nextHour moves the sundial on to noon or dusk once its health falls to their share, dropping the move under way, hiding its heart and starting the new hour's pattern. The dial turns its platforms only at noon.
func (r *Run) nextHour() {
	b := r.boss
	share := float64(b.core.health) / float64(b.row.Health)
	want := HourDawn
	switch {
	case share <= b.row.DuskAt:
		want = HourDusk
	case share <= b.row.NoonAt:
		want = HourNoon
	}
	if want <= b.hour {
		return
	}
	b.hour, b.hourAge, b.shadeX, b.next = want, 0, 0, 0
	b.sweepsLeft, b.rowsLeft = 0, 0
	b.raise()
	b.rest()
	if want == HourNoon {
		r.raiseDial()
	} else {
		r.dropDial()
	}
	r.events = append(r.events, Event{Kind: EventPhase, Source: b.row.ID, Target: want.String()})
}

// hazardsOf reports whether hazards of the sundial's move are still in the room.
func (r *Run) hazardsOf(move string) bool {
	src := r.boss.source(move)
	for _, h := range r.boss.hazards {
		if h.source == src {
			return true
		}
	}
	return false
}

// floorSpan returns the ground between the room's walls.
func (r *Run) floorSpan() (lo, hi float32) {
	rw, _ := r.Size()
	return r.tile, rw - r.tile
}

// sweepGnomon sweeps the gnomon along the ground from one wall toward the other, faster at dusk, and turns the way of the next sweep.
func (r *Run) sweepGnomon() {
	b := r.boss
	row := b.row
	lo, hi := r.floorSpan()
	w, h := float32(row.GnomonWidth), float32(row.GnomonHeight)
	if b.sweepDir == 0 {
		b.sweepDir = 1
	}
	x := lo
	if b.sweepDir < 0 {
		x = hi - w
	}
	speed := row.GnomonSpeed
	if b.hour == HourDusk {
		speed = row.DuskGnomonSpeed
	}
	b.hazards = append(b.hazards, hazard{box: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, dir: b.sweepDir, speed: speed, damage: row.GnomonDamage, source: b.source(content.MoveGnomon)})
	b.sweepDir = -b.sweepDir
	b.sweepsLeft--
	b.gap = 0
}

// gnomonZone returns the ground the gnomon sweeps over, from wall to wall.
func (r *Run) gnomonZone() physics.Box {
	b := r.boss
	lo, hi := r.floorSpan()
	h := float32(b.row.GnomonHeight)
	return physics.Box{X: lo, Y: b.floor - h, W: hi - lo, H: h}
}

// lightRow returns the pillars of the row of light at rowAt: LightWidth wide, LightSpacing apart, from the top of the room to the ground.
func (r *Run) lightRow() []physics.Box {
	b := r.boss
	lo, hi := r.floorSpan()
	w, gap := float32(b.row.LightWidth), float32(b.row.LightSpacing)
	var out []physics.Box
	for x := lo + mod32(b.rowAt, gap); x+w <= hi; x += gap {
		out = append(out, physics.Box{X: x, W: w, H: b.floor})
	}
	return out
}

func mod32(a, b float32) float32 {
	m := float32(math.Mod(float64(a), float64(b)))
	if m < 0 {
		m += b
	}
	return m
}

// dialMiddle returns the middle of the dial face, where the heart hangs while hidden.
func (b *boss) dialMiddle() (x, y float32) {
	return b.x, b.floor - float32(b.row.Aloft) - float32(b.row.Height)/2
}

// marks returns where the marks of the dial face fire from and the way each fires, outward and down, turned by the volleys fired before.
func (b *boss) marks() (x, y, dx, dy []float32) {
	cx, cy := b.dialMiddle()
	rad := float64(b.row.TowerWidth) / 2
	n := b.row.Marks
	turn := 0.25
	if b.volley%2 == 1 {
		turn = 0.75
	}
	for i := range n {
		a := math.Pi * (float64(i) + turn) / float64(n)
		c, s := math.Cos(a), math.Sin(a)
		x = append(x, cx+float32(c*rad))
		y = append(y, cy+float32(s*rad))
		dx = append(dx, float32(c))
		dy = append(dy, float32(s))
	}
	return x, y, dx, dy
}

// markLanes returns the ground each mark's bullet will cross at the height of the hero, skipping those that strike a wall first.
func (r *Run) markLanes() []physics.Box {
	b := r.boss
	lo, hi := r.floorSpan()
	tall := float32(r.content.Player.Height)
	half := float32(b.row.MarkSize) / 2
	xs, ys, dxs, dys := b.marks()
	var out []physics.Box
	for i := range xs {
		at := func(y float32) float32 { return xs[i] + dxs[i]/dys[i]*(y-ys[i]) }
		a, c := at(b.floor-tall), at(b.floor)
		x0, x1 := max(min(a, c)-half, lo), min(max(a, c)+half, hi)
		if x1-x0 < 2*half {
			continue
		}
		out = append(out, physics.Box{X: x0, Y: b.floor - tall, W: x1 - x0, H: tall})
	}
	return out
}

// fireMarks fires a bullet from each mark outward.
func (r *Run) fireMarks() {
	b := r.boss
	row := b.row
	size := float32(row.MarkSize)
	xs, ys, dxs, dys := b.marks()
	for i := range xs {
		b.hazards = append(b.hazards, hazard{
			box: physics.Box{X: xs[i] - size/2, Y: ys[i] - size/2, W: size, H: size},
			vx:  dxs[i] * row.MarkSpeed, vy: dys[i] * row.MarkSpeed, damage: row.MarkDamage, source: b.source(content.MoveMarks),
		})
	}
}

// stopTime holds the hero for the sundial's hold unless a dodge carries it through.
func (r *Run) stopTime() {
	src := r.boss.source(content.MoveStop)
	if r.vitals.invulnerableNow() {
		r.events = append(r.events, Event{Kind: EventDodged, Source: src})
		return
	}
	r.hold = steps(r.boss.row.Hold)
	r.swing.cancel()
	r.dash, r.hop, r.charging = -1, -1, -1
	r.body.VX, r.body.VY = 0, 0
	r.events = append(r.events, Event{Kind: EventHeld, Source: src})
}

// shade returns the ground the sundial's shadow lies on in its hour: a band moving from the left wall to the right at dawn, a short patch at the gnomon's foot at noon, and at dusk the ground but for lit spots moving the same way.
func (r *Run) shade() []physics.Box {
	b := r.boss
	row := b.row
	lo, hi := r.floorSpan()
	h := float32(row.ShadeHeight)
	box := func(x0, x1 float32) physics.Box {
		return physics.Box{X: x0, Y: b.floor - h, W: x1 - x0, H: h}
	}
	switch b.hour {
	case HourNoon:
		w := float32(row.NoonShade)
		return []physics.Box{box(b.x-w/2, b.x+w/2)}
	case HourDusk:
		return r.duskShade(lo, hi, box)
	}
	w := float32(row.ShadeWidth)
	x := lo - w + mod32(b.shadeX, hi-lo+w)
	x0, x1 := max(x, lo), min(x+w, hi)
	if x1 <= x0 {
		return nil
	}
	return []physics.Box{box(x0, x1)}
}

// duskShade returns the ground from lo to hi but for the dusk's lit spots, evenly spaced and moving with the shadow, a spot leaving one wall coming back at the other.
func (r *Run) duskShade(lo, hi float32, box func(x0, x1 float32) physics.Box) []physics.Box {
	b := r.boss
	span, w := hi-lo, float32(b.row.LitWidth)
	n := b.row.LitSpots
	type gap struct{ x0, x1 float32 }
	var lit []gap
	for i := range n {
		x := lo + mod32(b.shadeX+span*float32(i)/float32(n), span)
		lit = append(lit, gap{x, min(x+w, hi)})
		if x+w > hi {
			lit = append(lit, gap{lo, lo + x + w - hi})
		}
	}
	// Sorted by their left ends, the gaps leave the shadow between them.
	for i := 1; i < len(lit); i++ {
		for j := i; j > 0 && lit[j].x0 < lit[j-1].x0; j-- {
			lit[j], lit[j-1] = lit[j-1], lit[j]
		}
	}
	var out []physics.Box
	x := lo
	for _, g := range lit {
		if g.x0 > x {
			out = append(out, box(x, g.x0))
		}
		x = max(x, g.x1)
	}
	if x < hi {
		out = append(out, box(x, hi))
	}
	return out
}

// drainShade takes the shadow's damage, every ShadeTick, from a hero standing in it outside a dodge.
func (r *Run) drainShade() {
	b := r.boss
	if b.hourAge%max(steps(b.row.ShadeTick), 1) != 0 || r.vitals.invulnerableNow() {
		return
	}
	hero := r.body.Bounds()
	for _, s := range r.shade() {
		if overlaps(hero, s) {
			r.hurt(Attack{Damage: b.row.ShadeDamage, Source: b.source(Shade), tick: true})
			return
		}
	}
}

// raiseDial sets the platforms the dial turns at noon round its middle, evenly spaced.
func (r *Run) raiseDial() {
	b := r.boss
	w := float32(b.row.PlatformWidth)
	for i := range b.row.Platforms {
		x, y := b.dialAt(i)
		p := &physics.MovingPlatform{Body: physics.NewBoxBody(x-w/2, y, w, r.tile/4), OneWay: true}
		b.dial = append(b.dial, p)
		r.platforms = append(r.platforms, p)
	}
}

// dialAt returns where the top middle of the dial's platform i stands as the dial has turned.
func (b *boss) dialAt(i int) (x, y float32) {
	cx, cy := b.dialMiddle()
	a := b.turn + 2*math.Pi*float64(i)/float64(b.row.Platforms)
	r := float64(b.row.DialRadius)
	return cx + float32(math.Cos(a)*r), cy + float32(math.Sin(a)*r)
}

// turnDial turns the dial a step, carrying its platforms and whoever rides them.
func (r *Run) turnDial() {
	b := r.boss
	if b == nil || len(b.dial) == 0 {
		return
	}
	b.turn += 2 * math.Pi / float64(max(steps(b.row.DialTurn), 1))
	w := float32(b.row.PlatformWidth)
	for i, p := range b.dial {
		x, y := b.dialAt(i)
		now := p.Body.Bounds()
		p.Move(x-w/2-now.X, y-now.Y)
	}
}

// dropDial takes the dial's platforms away.
func (r *Run) dropDial() {
	b := r.boss
	if len(b.dial) == 0 {
		return
	}
	kept := r.platforms[:0]
	for _, p := range r.platforms {
		ours := false
		for _, d := range b.dial {
			ours = ours || p == d
		}
		if !ours {
			kept = append(kept, p)
		}
	}
	r.platforms, b.dial = kept, nil
}

// platforms returns the floors of the dial's platforms.
func (b *boss) platforms() []physics.Box {
	var out []physics.Box
	for _, p := range b.dial {
		out = append(out, p.Body.Bounds())
	}
	return out
}

// sundialSignals adds the signals of the sundial's windup: its heart's over the ground the gnomon will sweep, also between the sweeps of dusk; the dial face's over the pillars of light, the ground each bullet will cross, or the whole room for a stop of time.
func (r *Run) sundialSignals() {
	b := r.boss
	src := b.source(b.move)
	if b.move == content.MoveGnomon && b.phase == EnemyAttack && b.sweepsLeft > 0 && !r.hazardsOf(b.move) {
		r.signals = append(r.signals, Signal{Attacker: b.core.box(), Zone: r.gnomonZone(), Age: b.gap, Windup: steps(b.row.SweepGap), Source: src})
		return
	}
	if b.phase != EnemyWindup {
		return
	}
	windup := b.windup(b.move)
	switch b.move {
	case content.MoveGnomon:
		r.signals = append(r.signals, Signal{Attacker: b.core.box(), Zone: r.gnomonZone(), Age: b.age, Windup: windup, Source: src})
	case content.MoveStop:
		lo, hi := r.floorSpan()
		r.signals = append(r.signals, Signal{Attacker: b.emitter(), Zone: physics.Box{X: lo, W: hi - lo, H: b.floor}, Age: b.age, Windup: windup, Source: src})
	default:
		for _, s := range b.spots {
			r.signals = append(r.signals, Signal{Attacker: b.emitter(), Zone: s, Age: b.age, Windup: windup, Source: src})
		}
	}
}

// finale ends the run cleared, bringing back the memories of beating the last boss.
func (r *Run) finale() {
	r.remember(r.content.Economy.FinaleMemories)
	r.end(Cleared)
}

// inRoom reports whether box lies inside the room.
func (r *Run) inRoom(box physics.Box) bool {
	rw, rh := r.Size()
	return box.Right() > 0 && box.X < rw && box.Bottom() > 0 && box.Y < rh
}
