package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo/core"
)

// feedback, which may be nil to show nothing, shows how the hits of a run land, from its events alone: the screen's shake, damage numbers, crit flashes, the bursts of beaten enemies and the flash of the screen's edge when the hero is hurt. Its pools are fixed in size, so a crowded fight draws no more than they hold and allocates nothing.
type feedback struct {
	cfg *content.Feedback
	// shake is how strongly the screen shakes, and shakeAge counts the steps since it began.
	shake    float32
	shakeAge int
	numbers  [maxNumbers]damageNumber
	flashes  [maxFlashes]hitFlash
	sparks   []spark
	marks    [maxMarks]mark
	// next* are where each pool adds next, over its oldest.
	nextNumber, nextFlash, nextSpark, nextMark int
	// wasGrounded and wasDashing are the hero's the step before, to tell a landing and a dash starting, which kick up dust.
	wasGrounded, wasDashing bool
	// hurt counts the steps since a hit landed on the hero.
	hurt int
	// prev are the enemies standing the step before, where those beaten this step burst; fell marks those already burst.
	prev []sim.Enemy
	fell []bool
	used []bool
	rng  uint32
}

// maxNumbers and maxFlashes are how many damage numbers and flashes show at once.
const (
	maxNumbers = 32
	maxFlashes = 12
	maxMarks   = 16
)

// mark is a hit's spark or a puff of dust, played once from art/common's effects: dust stands on its point facing the way it was kicked.
type mark struct {
	x, y   float32
	dust   bool
	facing int
	age    int
}

// markFrames is how many frames a spark and a puff of dust play.
const markFrames = 3

type damageNumber struct {
	x, y float32
	text string
	crit bool
	age  int
}

// hitFlash is a crit's star or a beaten enemy's ring.
type hitFlash struct {
	x, y float32
	kill bool
	age  int
}

type spark struct {
	x, y, vx, vy float32
	age          int
}

// sparkDrag slows a spark each step, so a burst spreads quickly and settles.
const sparkDrag = 0.9

var (
	colCrit    = core.RGB(0xf2b33d)
	colHurt    = core.RGB(0xb5543c)
	numberFont = core.Font{Size: 30, Weight: core.FontWeightBold, Language: "zh-CN"}
	critFont   = core.Font{Size: 44, Weight: core.FontWeightBold, Language: "zh-CN"}
)

func newFeedback(cfg *content.Feedback) *feedback {
	f := &feedback{cfg: cfg, sparks: make([]spark, cfg.Sparks)}
	f.reset()
	return f
}

// reset clears what shows, as a new run does.
func (f *feedback) reset() {
	if f == nil {
		return
	}
	never := 1 << 20
	f.shake, f.shakeAge, f.hurt = 0, never, never
	for i := range f.numbers {
		f.numbers[i].age = never
	}
	for i := range f.flashes {
		f.flashes[i].age = never
	}
	for i := range f.sparks {
		f.sparks[i].age = never
	}
	for i := range f.marks {
		f.marks[i].age = never
	}
	f.wasGrounded, f.wasDashing = true, false
	f.prev = f.prev[:0]
	f.rng = 0x9e3779b9
}

// durSteps returns d in steps, as the run counts them.
func durSteps(d time.Duration) int {
	return int((d + sim.StepDuration/2) / sim.StepDuration)
}

// age moves everything showing on by a step.
func (f *feedback) age() {
	if f == nil {
		return
	}
	f.shakeAge++
	f.hurt++
	for i := range f.numbers {
		f.numbers[i].age++
	}
	for i := range f.flashes {
		f.flashes[i].age++
	}
	for i := range f.marks {
		f.marks[i].age++
	}
	life := durSteps(f.cfg.BurstLife)
	for i := range f.sparks {
		s := &f.sparks[i]
		if s.age >= life {
			continue
		}
		s.age++
		s.x += s.vx / sim.StepRate
		s.y += s.vy / sim.StepRate
		s.vx *= sparkDrag
		s.vy *= sparkDrag
	}
}

// observe reads the events of the step run just took, with strength the shake setting, and returns how many steps more than the run's own hit stop a heavy hit holds the world.
func (f *feedback) observe(run *sim.Run, strength float32) (hold int) {
	if f == nil {
		return 0
	}
	events := run.Events()
	for _, e := range events {
		if e.Kind == sim.EventEnter {
			f.prev = f.prev[:0]
		}
	}
	cur := run.Enemies()
	f.used = resetBools(f.used, len(cur))
	f.fell = resetBools(f.fell, len(f.prev))
	hit, crit := false, false
	for _, e := range events {
		switch e.Kind {
		case sim.EventHit:
			hit, crit = true, crit || e.Crit
			if x, y, ok := f.locate(run, cur, e.Target); ok {
				f.addNumber(x, y, e.Damage, e.Crit)
				f.addMark(mark{x: x, y: y + sparkDrop})
				if e.Crit {
					f.addFlash(x, y, false)
				}
			}
		case sim.EventDefeat:
			if i := f.fallen(cur, e.Target); i >= 0 {
				f.fell[i] = true
				x, y := f.prev[i].Box.Center()
				f.burst(x, y)
			}
		case sim.EventHurt:
			f.hurt = 0
			f.shakeScreen(f.cfg.HurtShake * strength)
		case sim.EventShatter, sim.EventShieldBreak:
			f.shakeScreen(f.cfg.BreakShake * strength)
		}
	}
	if hit {
		stop, heavy := run.HitStop(), max(1, durSteps(f.cfg.HeavyHitStop))
		s := f.cfg.HitShake * float32(stop) / float32(heavy)
		if crit {
			s += f.cfg.CritShake
		}
		f.shakeScreen(s * strength)
		if stop >= heavy {
			hold = durSteps(f.cfg.HeavyHold)
		}
	}
	h := run.Hero()
	if h.Grounded && !f.wasGrounded || h.Dashing && !f.wasDashing && h.Grounded {
		x, _ := h.Box.Center()
		f.addMark(mark{x: x, y: h.Box.Bottom(), dust: true, facing: -h.Facing})
	}
	f.wasGrounded, f.wasDashing = h.Grounded, h.Dashing
	f.prev = append(f.prev[:0], cur...)
	return hold
}

// sparkDrop is how far below the top of what a hit lands on its spark shows, in game points.
const sparkDrop = 40

func (f *feedback) addMark(m mark) {
	f.marks[f.nextMark] = m
	f.nextMark = (f.nextMark + 1) % maxMarks
}

func resetBools(b []bool, n int) []bool {
	b = b[:0]
	for range n {
		b = append(b, false)
	}
	return b
}

// locate returns where a hit on target shows its number: over the enemy of that id just hit, the one it beat, a dummy or the boss's core.
func (f *feedback) locate(run *sim.Run, cur []sim.Enemy, target string) (x, y float32, ok bool) {
	for pass := range 2 {
		for i, e := range cur {
			if e.ID == target && e.SinceHit == 0 && (pass == 1 || !f.used[i]) {
				f.used[i] = true
				return e.Box.X + e.Box.W/2, e.Box.Y, true
			}
		}
	}
	if i := f.fallen(cur, target); i >= 0 {
		b := f.prev[i].Box
		return b.X + b.W/2, b.Y, true
	}
	for _, d := range run.Dummies() {
		if d.ID == target && d.SinceHit == 0 {
			return d.Box.X + d.Box.W/2, d.Box.Y, true
		}
	}
	if b, ok := run.Boss(); ok && b.ID == target {
		return b.Core.X + b.Core.W/2, b.Core.Y, true
	}
	for _, e := range cur {
		if e.ID == target {
			return e.Box.X + e.Box.W/2, e.Box.Y, true
		}
	}
	return 0, 0, false
}

// fallen returns which of the enemies standing the step before with id target is no longer standing, the one farthest from every standing enemy of its id, or -1.
func (f *feedback) fallen(cur []sim.Enemy, target string) int {
	best, far := -1, float32(-1)
	for i, p := range f.prev {
		if p.ID != target || f.fell[i] {
			continue
		}
		px, py := p.Box.Center()
		near := float32(math.MaxFloat32)
		for _, c := range cur {
			if c.ID == target {
				cx, cy := c.Box.Center()
				near = min(near, (cx-px)*(cx-px)+(cy-py)*(cy-py))
			}
		}
		if near > far {
			best, far = i, near
		}
	}
	return best
}

func (f *feedback) addNumber(x, y float32, damage int, crit bool) {
	n := &f.numbers[f.nextNumber]
	f.nextNumber = (f.nextNumber + 1) % maxNumbers
	*n = damageNumber{x: x + (f.random()-0.5)*24, y: y, text: strconv.Itoa(damage), crit: crit}
}

func (f *feedback) addFlash(x, y float32, kill bool) {
	f.flashes[f.nextFlash] = hitFlash{x: x, y: y, kill: kill}
	f.nextFlash = (f.nextFlash + 1) % maxFlashes
}

// burst bursts a beaten enemy at x, y into sparks, flung up more than down, and a ring.
func (f *feedback) burst(x, y float32) {
	f.addFlash(x, y, true)
	if len(f.sparks) == 0 {
		return
	}
	for range f.cfg.BurstSparks {
		a := f.random() * 2 * math.Pi
		v := f.cfg.BurstSpeed * (0.4 + 0.6*f.random())
		f.sparks[f.nextSpark] = spark{x: x, y: y, vx: v * float32(math.Cos(float64(a))), vy: v*float32(math.Sin(float64(a))) - f.cfg.BurstSpeed*0.3}
		f.nextSpark = (f.nextSpark + 1) % len(f.sparks)
	}
}

// random returns a number in [0, 1). Presentation needs no seed, but a fixed one keeps the tests' pictures steady.
func (f *feedback) random() float32 {
	f.rng ^= f.rng << 13
	f.rng ^= f.rng >> 17
	f.rng ^= f.rng << 5
	return float32(f.rng>>8) / (1 << 24)
}

// shakeScreen starts a shake of strength in game points, unless a stronger one is still going.
func (f *feedback) shakeScreen(strength float32) {
	length := durSteps(f.cfg.Shake)
	if strength <= 0 || f.shakeAge < length && f.shake*float32(length-f.shakeAge)/float32(length) > strength {
		return
	}
	f.shake, f.shakeAge = strength, 0
}

// shakeOffset returns how far the shake moves the world this step, fading as it runs out.
func (f *feedback) shakeOffset() (x, y float32) {
	if f == nil {
		return
	}
	length := durSteps(f.cfg.Shake)
	if f.shakeAge >= length || f.shake == 0 {
		return 0, 0
	}
	fade := f.shake * float32(length-f.shakeAge) / float32(length)
	t := float64(f.shakeAge)
	return fade * float32(math.Sin(t*2.3)), fade * float32(math.Cos(t*3.1))
}

// drawWorld draws the sparks, flashes and numbers in the world's game points.
func (f *feedback) drawWorld(d *core.Drawing) {
	if f == nil {
		return
	}
	d.Save()
	defer d.Restore()
	if life := durSteps(f.cfg.BurstLife); life > 0 {
		// Every spark goes in one path, drawn twice, so a crowd of bursts costs two draws.
		drawn := false
		d.BeginPath()
		for _, s := range f.sparks {
			if s.age >= life {
				continue
			}
			k := 1 - float32(s.age)/float32(life)
			d.MoveTo(s.x, s.y).LineTo(s.x-s.vx*0.04*k, s.y-s.vy*0.04*k)
			drawn = true
		}
		if drawn {
			d.SetLineCap(core.CapRound)
			d.SetStrokeColor(colInk).SetLineWidth(9).Stroke()
			d.SetStrokeColor(colFlash).SetLineWidth(4).Stroke()
		}
	}
	sparkStep, dustStep := max(1, durSteps(f.cfg.SparkFrame)), max(1, durSteps(f.cfg.DustFrame))
	for _, m := range f.marks {
		step, name := sparkStep, "hit-spark"
		if m.dust {
			step, name = dustStep, "dust"
		}
		i := m.age / step
		if i >= markFrames {
			continue
		}
		name = fmt.Sprintf("%s-%02d", name, i+1)
		if m.dust {
			kit.standing(d, "common-effects", name, m.x, m.y, m.facing)
		} else {
			kit.centered(d, "common-effects", name, m.x, m.y, 1)
		}
	}
	critLife, burstLife := durSteps(f.cfg.CritLife), durSteps(f.cfg.BurstLife)
	for _, fl := range f.flashes {
		life := critLife
		if fl.kill {
			life = burstLife
		}
		if fl.age >= life {
			continue
		}
		t := float32(fl.age) / float32(life)
		d.SetAlpha(1 - t)
		if fl.kill {
			r := 20 + 70*t
			d.SetStrokeColor(colFlash).SetLineWidth(8*(1-t)).BeginPath().Ellipse(fl.x, fl.y, r, r).Stroke()
			continue
		}
		// A crit's star: eight rays, the long ones gold, spinning out as it fades.
		d.SetFillColor(colCrit).SetStrokeColor(colInk).SetLineWidth(3).BeginPath()
		spin := t * 0.6
		for i := range 16 {
			r := float32(14)
			if i%2 == 0 {
				r = 56 + 30*t
				if i%4 == 2 {
					r *= 0.6
				}
			}
			a := float64(spin) + float64(i)*math.Pi/8
			x, y := fl.x+r*float32(math.Cos(a)), fl.y+r*float32(math.Sin(a))
			if i == 0 {
				d.MoveTo(x, y)
			} else {
				d.LineTo(x, y)
			}
		}
		d.ClosePath().Fill().Stroke()
	}
	life := durSteps(f.cfg.NumberLife)
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineBottom).SetLineJoin(core.JoinRound)
	for _, n := range f.numbers {
		if n.age >= life {
			continue
		}
		t := float32(n.age) / float32(life)
		rise := f.cfg.NumberRise * (1 - (1-t)*(1-t))
		d.SetAlpha(min(1, 2.5*(1-t)))
		font, fill := numberFont, colCloak
		if n.crit {
			font, fill = critFont, colCrit
		}
		y := n.y - 8 - rise
		d.Save()
		d.Translate(n.x, y)
		if n.crit && n.age < 6 {
			// A crit's number lands big and settles.
			s := 1 + 0.5*float32(6-n.age)/6
			d.Scale(s, s)
		}
		d.SetStrokeColor(colInk).SetLineWidth(7).StrokeText(n.text, 0, 0, font)
		d.SetFillColor(fill).FillText(n.text, 0, 0, font)
		d.Restore()
	}
}

// drawEdge flashes the edge of the view, w by h, while a hit on the hero is fresh.
func (f *feedback) drawEdge(d *core.Drawing, w, h float32) {
	if f == nil {
		return
	}
	life := durSteps(f.cfg.HurtFlash)
	if f.hurt >= life {
		return
	}
	d.Save()
	defer d.Restore()
	fade := 1 - float32(f.hurt)/float32(life)
	band := min(w, h) * 0.035
	d.SetStrokeColor(colHurt)
	// Three bands, fainter inward, stand in for a glow.
	for i, a := range []float32{0.55, 0.3, 0.14} {
		d.SetAlpha(a * fade).SetLineWidth(band)
		inset := band * (float32(i) + 0.5)
		d.StrokeRect(inset, inset, w-2*inset, h-2*inset)
	}
}
