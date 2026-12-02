package sim

import (
	"math"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/random"
	"github.com/oneo-me/game-test-02/content"
)

// Boss is what presentation and bots may see of the room's boss.
type Boss struct {
	ID, Name, Behavior string
	// Frame is what the hurtbox hangs in, the lighthouse, the tripod, the gate, the canopy's trunk or the sundial's pedestal; Emitter is where its sand, lasers, machines, light or bullets come from, the sundial's dial face, Core its hurtbox, the bell, the head, the crown or the dial's heart, and Foot the surveyor's stomping foot or the canopy's roots.
	Frame, Emitter, Core, Foot physics.Box
	// Arms are the floodgate's left and right arms, Arm the one whose turn it is to slam.
	Arms              [2]physics.Box
	Arm               int
	Health, MaxHealth int
	// Move is the move winding up or under way, empty while it rests; Phase and Age are where it stands in it.
	Move  string
	Phase EnemyPhase
	Age   int
	// Open reports the core down on the ground, open to hits: the bell sunk after a strike, the head kneeling after a stomp or dropped between the arms stuck after a slam, the crown drooping after a sweep, or the dial's heart down after a sweep of the gnomon or the last row of light.
	Open bool
	// Second reports the second phase under way.
	Second bool
	// Hour is the sundial's hour, and HourAge the steps since it began; Platforms are the floors its turning dial carries.
	Hour      Hour
	HourAge   int
	Platforms []physics.Box
	// Beaten reports the boss defeated, which opens the room's exit.
	Beaten bool
}

// Hazard is a strike a boss has set loose in the room: a shockwave or a scanning laser running along the ground, or sand or a laser falling.
type Hazard struct {
	Box physics.Box
	// VX is how fast it runs, in game points per second, negative to the left; zero for what falls, which stays put.
	VX float32
	// VY is how fast a bullet falls, in game points per second, negative as it rises; zero for all else.
	VY float32
	// Source names the boss and move, as its hit reports it.
	Source string
	// Age is how many steps it has run.
	Age int
}

// boss is the boss of a boss room, whose core is one of the room's enemies so the hero's hits and relics land on it as on any other.
type boss struct {
	row  *content.Boss
	core *enemy
	// x is the middle of the tower and floor the top of the ground it stands on.
	x, floor float32
	tower    physics.Box
	// foot is the surveyor's stomping foot, raised over where it will land during the stomp's windup.
	foot      physics.Box
	next      int
	move      string
	phase     EnemyPhase
	age, wait int
	// echoLeft is how many shockwaves of the echo or the peal are still to come, and echoGap the steps until the next.
	echoLeft int
	echoGap  float64
	spots    []physics.Box
	hazards  []hazard
	rng      *random.Stream
	beaten   bool
	// arms are the floodgate's arms, arm the one whose turn it is and slamsLeft the slams of the move still to come; fallen are the ledge tiles its slams broke, called the machines it let out last, second that its second phase is under way and dropped the row of ledges that fell for it.
	arms      [2]physics.Box
	arm       int
	slamsLeft int
	fallen    []fallen
	called    []*enemy
	second    bool
	dropped   int
	// claws are the canopy's claws its split sent off, and exposed that both are down, its trunk's weak point shown.
	claws   []*enemy
	exposed bool
	// The sundial: hour is its hour and hourAge the steps since it began; shadeX is how far its shadow has moved and shadeTick the steps to its next drain; sweepsLeft are the gnomon's sweeps still to come, sweepDir the way the next runs and gap the steps since the last ended; rowsLeft are the rows of light still to fall and rowAt where the next lies; volley counts the volleys of the marks, which turn with the dial; dial are the platforms its dial turns and turn how far it has turned.
	hour       Hour
	hourAge    int
	shadeX     float32
	shadeTick  int
	sweepsLeft int
	sweepDir   int
	gap        int
	rowsLeft   int
	rowAt      float32
	volley     int
	dial       []*physics.MovingPlatform
	turn       float64
}

// hazard is a shockwave or a scan, which runs along the ground at speed, a gate, which grows from its wall at speed until its front reaches stop, or a pour of sand or a laser, which falls for left steps. A lingering hazard strikes only outside a dodge, so a dodge cannot pass it.
type hazard struct {
	box physics.Box
	// vx and vy are a bullet's velocity in game points per second; a bullet flies until it leaves the room or meets ground.
	vx, vy  float32
	dir     int
	speed   float32
	left    int
	damage  int
	lingers bool
	grows   bool
	stop    float32
	struck  bool
	source  string
	age     int
}

// newBoss stands row's frame on the ground at col and rowIdx of the room, its core hanging aloft.
func newBoss(row *content.Boss, col, rowIdx int, tile float32, rng *random.Stream) *boss {
	floor := float32(rowIdx+1) * tile
	x := float32(col)*tile + tile/2
	tw, th := float32(row.TowerWidth), float32(row.TowerHeight)
	core := newEnemy(&content.Enemy{
		ID: row.ID, Name: row.Name, Machine: row.Machine, Health: row.Health, ContactDamage: row.ContactDamage,
		Width: row.Width, Height: row.Height, Behavior: row.Behavior,
	}, x, floor, 0)
	b := &boss{
		row: row, core: core, x: x, floor: floor,
		tower: physics.Box{X: x - tw/2, Y: floor - th, W: tw, H: th},
		phase: EnemyIdle, wait: stepsOrZero(row.Opening), rng: rng,
	}
	core.boss = true
	b.plant()
	b.restArms()
	b.raise()
	return b
}

func (b *boss) source(move string) string { return b.row.ID + "/" + move }

// emitter is where the boss's strikes from above come from: the top of the lighthouse, where the sand pours from, or the surveyor's lens under its head.
func (b *boss) emitter() physics.Box {
	if b.row.Behavior == content.BossSundial {
		// The dial face, round the heart's place.
		x, y := b.dialMiddle()
		half := float32(b.row.TowerWidth) / 2
		return physics.Box{X: x - half, Y: y - half, W: 2 * half, H: 2 * half}
	}
	if b.row.Behavior == content.BossSurveyor {
		c := b.core.box()
		return physics.Box{X: b.x - c.W/6, Y: c.Bottom() - c.W/6, W: c.W / 3, H: c.W / 3}
	}
	t := b.tower
	return physics.Box{X: t.X, Y: t.Y, W: t.W, H: t.W * 0.6}
}

// raise hangs the core aloft, out of reach; sink drops it to the ground, open to hits.
func (b *boss) raise() {
	body := b.core.body.Body
	body.Translate(0, b.floor-float32(b.row.Aloft)-body.Bounds().Bottom())
	b.core.aloft = true
}

func (b *boss) sink() {
	body := b.core.body.Body
	body.Translate(0, b.floor-body.Bounds().Bottom())
	b.core.aloft = false
}

func (b *boss) setPhase(p EnemyPhase) { b.phase, b.age = p, 0 }

// windup returns the steps of move's signal.
func (b *boss) windup(move string) int { return steps(b.row.Windup(move)) }

// stepBoss runs the boss one step: its moves, then the hazards they set loose, which strike on the step their windup ends. Beating its core opens the room's exit, gives its parts and offers its reward.
func (r *Run) stepBoss() {
	b := r.boss
	if b == nil || b.beaten {
		return
	}
	if b.core.dead {
		b.beaten, b.hazards, b.spots = true, nil, nil
		b.move = ""
		b.setPhase(EnemyIdle)
		r.exitOpen = true
		r.events = append(r.events, Event{Kind: EventClear, Target: b.row.ID})
		if b.row.Behavior == content.BossSundial {
			r.dropDial()
			r.finale()
			return
		}
		r.earnRoom(r.content.Economy.BossParts)
		r.remember(r.content.Economy.BossMemories)
		r.reward(content.RewardsBoss)
		return
	}
	switch b.row.Behavior {
	case content.BossSurveyor:
		r.survey()
	case content.BossFloodgate:
		r.stepLedges()
		r.guard()
	case content.BossCanopy:
		r.sway()
	case content.BossSundial:
		r.tell()
	default:
		r.act()
	}
	r.stepHazards()
	// The core shows the boss's windup and its sinking; between them it hangs idle.
	b.core.phase, b.core.age = EnemyIdle, b.age
	switch b.phase {
	case EnemyWindup, EnemyRecover:
		b.core.phase = b.phase
	}
}

// act advances the tide bell's moves by a step.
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
			b.spots = r.groundSpots(row.Pours, float32(row.PourWidth), float32(row.PourHeight))
		}
	case EnemyWindup:
		if b.age < b.windup(b.move) {
			return
		}
		switch b.move {
		case content.MoveStrike:
			b.sink()
			r.sendShockwave(content.MoveStrike, row.WaveHeight)
			b.setPhase(EnemyRecover)
		case content.MoveEcho:
			r.sendShockwave(content.MoveEcho, row.WaveHeight)
			b.echoLeft, b.echoGap = row.EchoWaves-1, float64(steps(row.EchoGap))
			b.setPhase(EnemyAttack)
		case content.MovePeal:
			r.sendShockwave(content.MovePeal, row.WaveHeight)
			b.echoLeft, b.echoGap = row.PealWaves-1, float64(steps(row.PealGap))
			b.setPhase(EnemyAttack)
		case content.MoveBackflow:
			for _, s := range b.spots {
				b.hazards = append(b.hazards, hazard{box: s, left: steps(row.PourTime), damage: row.PourDamage, source: b.source(content.MoveBackflow)})
			}
			b.spots = nil
			b.setPhase(EnemyAttack)
		}
	case EnemyAttack:
		switch b.move {
		case content.MoveEcho:
			if float64(b.age) < math.Round(b.echoGap) {
				return
			}
			r.sendShockwave(content.MoveEcho, row.WaveHeight)
			b.age = 0
			b.echoGap *= row.EchoShrink
			if b.echoLeft--; b.echoLeft > 0 {
				return
			}
		case content.MovePeal:
			if float64(b.age) < b.echoGap {
				return
			}
			// The waves go low and high in turn, from a low one.
			h := row.WaveHeight
			if (row.PealWaves-b.echoLeft)%2 == 1 {
				h = row.HighWaveHeight
			}
			r.sendShockwave(content.MovePeal, h)
			b.age = 0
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
	b.move, b.spots = "", nil
	b.setPhase(EnemyIdle)
	b.wait = steps(b.row.Rest)
}

// sendShockwave sends a shockwave of move, height tall, along the ground from the foot of the tower toward the hero.
func (r *Run) sendShockwave(move string, height int) {
	b := r.boss
	w, h := float32(b.row.WaveWidth), float32(height)
	hx, _ := r.body.Bounds().Center()
	dir, x := -1, b.x-float32(b.row.Width)/2-w
	if hx > b.x {
		dir, x = 1, b.x+float32(b.row.Width)/2
	}
	b.hazards = append(b.hazards, hazard{box: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, dir: dir, speed: b.row.WaveSpeed, damage: b.row.WaveDamage, source: b.source(move)})
}

// groundSpots draws n spots w wide and h tall from the boss's floor where the backflow's sand falls, the canopy's roots stab up or its machines land: one under the hero and the rest elsewhere on the floor, no two overlapping.
func (r *Run) groundSpots(n int, w, h float32) []physics.Box {
	b := r.boss
	rw, _ := r.Size()
	lo, hi := r.tile+w/2, rw-r.tile-w/2
	hx, _ := r.body.Bounds().Center()
	xs := []float32{max(lo, min(hx, hi))}
	for tries := 0; len(xs) < n && tries < 64; tries++ {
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

// stepHazards runs the shockwaves and scans along the ground until a wall or a pillar stops them and lets sand and lasers fall, each striking the hero at most once. A scan meeting a pillar hits it, and goes on only past one it shatters.
func (r *Run) stepHazards() {
	b := r.boss
	hero := r.body.Bounds()
	kept := b.hazards[:0]
	for _, h := range b.hazards {
		h.age++
		if h.vx != 0 || h.vy != 0 {
			secs := float32(StepDuration.Seconds())
			h.box = h.box.Translated(h.vx*secs, h.vy*secs)
			if !r.inRoom(h.box) || !free(r.grid, h.box) {
				continue
			}
		} else if h.grows && h.dir != 0 {
			if h.growGate() {
				// Met in the middle, it strikes this step and is gone the next.
				h.dir = 0
			}
		} else if h.dir != 0 {
			h.box = h.box.Translated(float32(h.dir)*h.speed*float32(StepDuration.Seconds()), 0)
			front := h.box.X
			if h.dir > 0 {
				front = h.box.Right()
			}
			if h.lingers {
				if p := r.pillarAt(front, h.box); p >= 0 && !r.hitPillar(p) {
					continue
				}
			}
			tw, th := r.grid.TileSize()
			col, row := int(math.Floor(float64(front/tw))), int(math.Floor(float64((b.floor-1)/th)))
			if r.grid.TileFlagsAt(col, row)&physics.TileSolid != 0 {
				continue
			}
		} else if h.left--; h.left < 0 {
			continue
		}
		// What falls strikes only as it lands; what runs strikes whoever it runs into, and a lingering one whoever it touches outside a dodge.
		if !h.struck && (h.dir != 0 || h.vx != 0 || h.vy != 0 || h.lingers || h.age == 1) && overlaps(hero, h.box) && (!h.lingers || !r.vitals.invulnerableNow()) {
			h.struck = true
			r.hurt(Attack{Damage: h.damage, Source: h.source})
		}
		kept = append(kept, h)
	}
	b.hazards = kept
}

// bossSignals adds the signals of the boss's windup: the bell's for a strike, an echo or a peal, over the ground the first shockwave leaves from; the lamp's over each spot the sand will pour on; the surveyor's lens over the ground its laser will sweep or fall on, and its foot over where it will land; the canopy's crown over the ground its sweep will run along or the spots its machines will land on, and its roots over where they will stab up.
func (r *Run) bossSignals() {
	b := r.boss
	if b == nil || b.beaten {
		return
	}
	if b.row.Behavior == content.BossSundial {
		r.sundialSignals()
		return
	}
	if b.phase != EnemyWindup {
		return
	}
	windup := b.windup(b.move)
	src := b.source(b.move)
	if b.row.Behavior == content.BossFloodgate {
		// The summon strikes no one: its doors opening are its signal.
		from := []physics.Box{b.arms[b.arm]}
		if b.move == content.MoveClap {
			from = b.arms[:]
		}
		if b.move == content.MoveGates {
			d := r.gateDoors()
			from = d[:]
		}
		for i, s := range b.spots {
			r.signals = append(r.signals, Signal{Attacker: from[i], Zone: s, Age: b.age, Windup: windup, Source: src})
		}
		return
	}
	if b.row.Behavior == content.BossCanopy {
		from, zones := b.core.box(), b.spots
		switch b.move {
		case content.MoveSweep:
			zones = r.sweepZones()
		case content.MoveRoots:
			from = b.foot
		case content.MoveScatter:
			from = b.emitter()
		}
		for _, z := range zones {
			r.signals = append(r.signals, Signal{Attacker: from, Zone: z, Age: b.age, Windup: windup, Source: src})
		}
		return
	}
	if b.move == content.MoveBackflow || b.row.Behavior == content.BossSurveyor {
		from := b.emitter()
		if b.move == content.MoveStomp {
			from = b.foot
		}
		for _, s := range b.spots {
			r.signals = append(r.signals, Signal{Attacker: from, Zone: s, Age: b.age, Windup: windup, Source: src})
		}
		return
	}
	w, h := float32(b.row.WaveWidth)*3, float32(b.row.WaveHeight)
	hx, _ := r.body.Bounds().Center()
	x := b.x - float32(b.row.Width)/2 - w
	if hx > b.x {
		x = b.x + float32(b.row.Width)/2
	}
	r.signals = append(r.signals, Signal{Attacker: b.core.box(), Zone: physics.Box{X: x, Y: b.floor - h, W: w, H: h}, Age: b.age, Windup: windup, Source: src})
}

// Boss returns what can be seen of the room's boss, and false in a room without one.
func (r *Run) Boss() (Boss, bool) {
	b := r.boss
	if b == nil {
		return Boss{}, false
	}
	return Boss{
		ID: b.row.ID, Name: b.row.Name, Behavior: b.row.Behavior,
		Frame: b.tower, Emitter: b.emitter(), Core: b.core.box(), Foot: b.foot, Arms: b.arms, Arm: b.arm,
		Health: b.core.health, MaxHealth: b.row.Health, Move: b.move, Phase: b.phase, Age: b.age,
		Open: !b.core.aloft, Second: b.second, Beaten: b.beaten,
		Hour: b.hour, HourAge: b.hourAge, Platforms: b.platforms(),
	}, true
}

// Hazards returns the boss's shockwaves, scans, gates, sweeping branches and gnomons, pours of sand, falling lasers and light, roots, bullets and the sundial's shadow in the room. The slice is new on every call.
func (r *Run) Hazards() []Hazard {
	if r.boss == nil {
		return nil
	}
	var out []Hazard
	for _, h := range r.boss.hazards {
		vx := float32(h.dir) * h.speed
		if h.vx != 0 || h.vy != 0 {
			vx = h.vx
		}
		out = append(out, Hazard{Box: h.box, VX: vx, VY: h.vy, Source: h.source, Age: h.age})
	}
	if r.boss.row.Behavior == content.BossSundial && !r.boss.beaten {
		for _, s := range r.shade() {
			out = append(out, Hazard{Box: s, Source: r.boss.source(Shade)})
		}
	}
	return out
}
