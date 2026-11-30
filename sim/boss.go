package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/random"
	"github.com/oneo-me/game-test-02/content"
)

// Boss is what presentation and bots may see of the room's boss.
type Boss struct {
	ID, Name string
	// Tower is the lighthouse, Lamp its top that pours sand, and Bell the bell's hurtbox.
	Tower, Lamp, Bell physics.Box
	Health, MaxHealth int
	// Move is the move winding up or under way, empty while it rests; Phase and Age are where it stands in it.
	Move  string
	Phase EnemyPhase
	Age   int
	// Sunk reports the bell down on the ground after a strike, open to hits.
	Sunk bool
	// Beaten reports the boss defeated, which opens the room's exit.
	Beaten bool
}

// Hazard is a strike a boss has set loose in the room: a shockwave running along the ground, or sand pouring down.
type Hazard struct {
	Box physics.Box
	// VX is how fast it runs, in game points per second, negative to the left; zero for sand, which stays put.
	VX float32
	// Source names the boss and move, as its hit reports it.
	Source string
	// Age is how many steps it has run.
	Age int
}

// boss is the boss of a boss room: the tide bell, whose bell is one of the room's enemies so the hero's hits and relics land on it as on any other.
type boss struct {
	row  *content.Boss
	bell *enemy
	// x is the middle of the tower and floor the top of the ground it stands on.
	x, floor  float32
	tower     physics.Box
	next      int
	move      string
	phase     EnemyPhase
	age, wait int
	// echoLeft is how many shockwaves of the echo are still to come, and gap the steps until the next.
	echoLeft int
	gap      float64
	spots    []physics.Box
	hazards  []hazard
	rng      *random.Stream
	beaten   bool
}

// hazard is a shockwave, which runs along the ground, or a pour of sand, which falls for left steps.
type hazard struct {
	box    physics.Box
	dir    int
	left   int
	struck bool
	source string
	age    int
}

// newBoss stands row's lighthouse on the ground at col and rowIdx of the room, its bell hanging aloft.
func newBoss(row *content.Boss, col, rowIdx int, tile float32, rng *random.Stream) *boss {
	floor := float32(rowIdx+1) * tile
	x := float32(col)*tile + tile/2
	tw, th := float32(row.TowerWidth), float32(row.TowerHeight)
	bell := newEnemy(&content.Enemy{
		ID: row.ID, Name: row.Name, Machine: row.Machine, Health: row.Health,
		Width: row.Width, Height: row.Height, Behavior: row.Behavior,
	}, x, floor, 0)
	b := &boss{
		row: row, bell: bell, x: x, floor: floor,
		tower: physics.Box{X: x - tw/2, Y: floor - th, W: tw, H: th},
		phase: EnemyIdle, wait: stepsOrZero(row.Opening), rng: rng,
	}
	bell.boss = true
	b.raise()
	return b
}

func (b *boss) source(move string) string { return b.row.ID + "/" + move }

// lamp is the top of the tower, where the sand pours from.
func (b *boss) lamp() physics.Box {
	t := b.tower
	return physics.Box{X: t.X, Y: t.Y, W: t.W, H: t.W * 0.6}
}

// raise hangs the bell aloft, out of reach; sink drops it to the ground, open to hits.
func (b *boss) raise() {
	body := b.bell.body.Body
	body.Translate(0, b.floor-float32(b.row.Aloft)-body.Bounds().Bottom())
	b.bell.aloft = true
}

func (b *boss) sink() {
	body := b.bell.body.Body
	body.Translate(0, b.floor-body.Bounds().Bottom())
	b.bell.aloft = false
}

func (b *boss) setPhase(p EnemyPhase) { b.phase, b.age = p, 0 }

// windup returns the steps of move's signal.
func (b *boss) windup(move string) int { return steps(b.row.Windup(move)) }

// stepBoss runs the boss one step: its moves, then the hazards they set loose, which strike on the step their windup ends. Beating its bell opens the room's exit, gives its parts and offers its reward.
func (r *Run) stepBoss() {
	b := r.boss
	if b == nil || b.beaten {
		return
	}
	if b.bell.dead {
		b.beaten, b.hazards, b.spots = true, nil, nil
		b.move = ""
		b.setPhase(EnemyIdle)
		r.exitOpen = true
		r.events = append(r.events, Event{Kind: EventClear, Target: b.row.ID})
		r.earnRoom(r.content.Economy.BossParts)
		r.remember(r.content.Economy.BossMemories)
		r.reward(content.RewardsBoss)
		return
	}
	r.act()
	r.stepHazards()
	// The bell shows the boss's windup and its sinking; between them it hangs idle.
	b.bell.phase, b.bell.age = EnemyIdle, b.age
	switch b.phase {
	case EnemyWindup, EnemyRecover:
		b.bell.phase = b.phase
	}
}

// act advances the boss's moves by a step.
func (r *Run) act() {
	b := r.boss
	b.age++
	row := b.row
	switch b.phase {
	case EnemyIdle:
		if b.age < b.wait {
			return
		}
		b.move = row.Pattern[b.next]
		b.next = (b.next + 1) % len(row.Pattern)
		b.setPhase(EnemyWindup)
		if b.move == content.MoveBackflow {
			b.spots = r.pourSpots()
		}
	case EnemyWindup:
		if b.age < b.windup(b.move) {
			return
		}
		switch b.move {
		case content.MoveStrike:
			b.sink()
			r.sendShockwave(content.MoveStrike)
			b.setPhase(EnemyRecover)
		case content.MoveEcho:
			r.sendShockwave(content.MoveEcho)
			b.echoLeft, b.gap = row.EchoWaves-1, float64(steps(row.EchoGap))
			b.setPhase(EnemyAttack)
		case content.MoveBackflow:
			for _, s := range b.spots {
				b.hazards = append(b.hazards, hazard{box: s, left: steps(row.PourTime), source: b.source(content.MoveBackflow)})
			}
			b.spots = nil
			b.setPhase(EnemyAttack)
		}
	case EnemyAttack:
		switch b.move {
		case content.MoveEcho:
			if float64(b.age) < math.Round(b.gap) {
				return
			}
			r.sendShockwave(content.MoveEcho)
			b.age = 0
			b.gap *= row.EchoShrink
			if b.echoLeft--; b.echoLeft > 0 {
				return
			}
		case content.MoveBackflow:
			for _, h := range b.hazards {
				if h.dir == 0 {
					return
				}
			}
		}
		b.rest()
	case EnemyRecover:
		if b.age >= steps(row.Sink) {
			b.raise()
			b.rest()
		}
	}
}

func (b *boss) rest() {
	b.move = ""
	b.setPhase(EnemyIdle)
	b.wait = steps(b.row.Rest)
}

// sendShockwave sends a shockwave of move along the ground from the foot of the tower toward the hero.
func (r *Run) sendShockwave(move string) {
	b := r.boss
	w, h := float32(b.row.WaveWidth), float32(b.row.WaveHeight)
	hx, _ := r.body.Bounds().Center()
	dir, x := -1, b.x-float32(b.row.Width)/2-w
	if hx > b.x {
		dir, x = 1, b.x+float32(b.row.Width)/2
	}
	b.hazards = append(b.hazards, hazard{box: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, dir: dir, source: b.source(move)})
}

// pourSpots draws where the backflow's sand falls: one spot under the hero and the rest elsewhere on the room's floor, no two overlapping.
func (r *Run) pourSpots() []physics.Box {
	b := r.boss
	w, h := float32(b.row.PourWidth), float32(b.row.PourHeight)
	rw, _ := r.Size()
	lo, hi := r.tile+w/2, rw-r.tile-w/2
	hx, _ := r.body.Bounds().Center()
	xs := []float32{max(lo, min(hx, hi))}
	for tries := 0; len(xs) < b.row.Pours && tries < 64; tries++ {
		x := lo + float32(b.rng.Float64())*(hi-lo)
		clear := true
		for _, o := range xs {
			if abs(o-x) < w*1.25 {
				clear = false
			}
		}
		if clear {
			xs = append(xs, x)
		}
	}
	spots := make([]physics.Box, len(xs))
	for i, x := range xs {
		spots[i] = physics.Box{X: x - w/2, Y: b.floor - h, W: w, H: h}
	}
	return spots
}

// stepHazards runs the shockwaves along the ground until a wall stops them and lets the sand fall, each striking the hero at most once.
func (r *Run) stepHazards() {
	b := r.boss
	hero := r.body.Bounds()
	speed := b.row.WaveSpeed * float32(StepDuration.Seconds())
	kept := b.hazards[:0]
	for _, h := range b.hazards {
		h.age++
		dmg := b.row.PourDamage
		if h.dir != 0 {
			dmg = b.row.WaveDamage
			h.box = h.box.Translated(float32(h.dir)*speed, 0)
			front := h.box.X
			if h.dir > 0 {
				front = h.box.Right()
			}
			tw, th := r.grid.TileSize()
			col, row := int(math.Floor(float64(front/tw))), int(math.Floor(float64((b.floor-1)/th)))
			if r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 {
				continue
			}
		} else if h.left--; h.left < 0 {
			continue
		}
		// Sand strikes only as it lands; a shockwave strikes whoever it runs into.
		if !h.struck && (h.dir != 0 || h.age == 1) && overlaps(hero, h.box) {
			h.struck = true
			r.hurt(Attack{Damage: dmg, Source: h.source})
		}
		kept = append(kept, h)
	}
	b.hazards = kept
}

// bossSignals adds the signals of the boss's windup: the bell's for a strike or an echo, over the ground the first shockwave leaves from, and the lamp's over each spot the sand will pour on.
func (r *Run) bossSignals() {
	b := r.boss
	if b == nil || b.beaten || b.phase != EnemyWindup {
		return
	}
	windup := b.windup(b.move)
	src := b.source(b.move)
	if b.move == content.MoveBackflow {
		for _, s := range b.spots {
			r.signals = append(r.signals, Signal{Attacker: b.lamp(), Zone: s, Age: b.age, Windup: windup, Source: src})
		}
		return
	}
	w, h := float32(b.row.WaveWidth)*3, float32(b.row.WaveHeight)
	hx, _ := r.body.Bounds().Center()
	x := b.x - float32(b.row.Width)/2 - w
	if hx > b.x {
		x = b.x + float32(b.row.Width)/2
	}
	r.signals = append(r.signals, Signal{Attacker: b.bell.box(), Zone: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, Age: b.age, Windup: windup, Source: src})
}

// Boss returns what can be seen of the room's boss, and false in a room without one.
func (r *Run) Boss() (Boss, bool) {
	b := r.boss
	if b == nil {
		return Boss{}, false
	}
	return Boss{
		ID: b.row.ID, Name: b.row.Name, Tower: b.tower, Lamp: b.lamp(), Bell: b.bell.box(),
		Health: b.bell.health, MaxHealth: b.row.Health, Move: b.move, Phase: b.phase, Age: b.age,
		Sunk: !b.bell.aloft, Beaten: b.beaten,
	}, true
}

// Hazards returns the boss's shockwaves and pours of sand in the room. The slice is new on every call.
func (r *Run) Hazards() []Hazard {
	if r.boss == nil {
		return nil
	}
	speed := r.boss.row.WaveSpeed
	var out []Hazard
	for _, h := range r.boss.hazards {
		out = append(out, Hazard{Box: h.box, VX: float32(h.dir) * speed, Source: h.source, Age: h.age})
	}
	return out
}
