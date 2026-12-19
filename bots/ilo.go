package bots

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// Profile is the bot profile playtest files name to play as Ilo: run and jump through the room, fight what stands in sight, dodge the attacks whose signals it reads, and build from the relics offered and on the shelves.
const Profile = "ilo"

func init() { playtest.RegisterBot(Profile, NewIlo) }

// Ilo plays a run from its Observation as a player would. Its skill comes from the playtest file: reactionMin and reactionMax bound how long it takes to notice an attack, and the params set how well it times the dodge.
type Ilo struct {
	reactionMin, reactionMax time.Duration
	// accuracy is the share of attacks whose dodge it times right; lead is how long before the hit a right dodge starts, and mistime how far off a wrong one may be.
	accuracy      float64
	lead, mistime time.Duration
	// invulnerable is how long a dodge avoids hits, which the bot waits out before planning another.
	invulnerable time.Duration

	step   int
	tracks []track
	// The buttons held on the last step, to press each anew.
	jumpHeld, attackHeld, dodgeHeld, skillHeld bool
	jumpLeft, dodgeLock                        int
	// airborne is that the hero has left the ground since the jump held began, so landing lets the button go for the next jump.
	airborne bool
	// build is how it picks relics, buildFocus or buildRandom; pick is the option it settled on for the choice on screen, titled pickOf, or -1 before it has. pushed is that the stick was pushed on the last step, to step a cursor once per push.
	build  string
	pick   int
	pickOf string
	pushed bool
	// keep is that it keeps the weapon its file sets out with, passing up every weapon offered.
	keep bool
	// mashes is that it presses attack whenever it would strike, even during a hit, as a novice does.
	mashes bool
	// read is how long it looks over a reward, event or shop before acting on it, as a player reads the options; readAt is the step the screen on show opened, or -1 off one.
	read   time.Duration
	readAt int
	// fullJump holds the next jump to its full height, as over a shockwave.
	fullJump bool
	// descend is the end of the ledge it walks to, to step off toward what it fights below, or 0.
	descend int
	// mash is how many times a second it presses dodge against a hold; held is that it knows the hero is held, and mashWait the steps until its next press.
	mash     float64
	held     bool
	mashWait int
	// dir is the way the bot last moved, and patrol the way it walks a closed room looking for what is left to fight.
	dir, patrol int
	lastX       float32
	stuck       int
	// waves and shadows are a boss's shockwaves and falling strikes in sight; warnedAt is the step the last windup of a boss's body started, which the bot noticed warnDelay steps later.
	waves               []waveTrack
	shadows             []shadowTrack
	warnedAt, warnDelay int
	scan                scanTrack
	gate                gateTrack
	// stop is the sundial's stop of time in sight.
	stop stopTrack
	// nav is the plan of the tall room the bot climbs; goal is the far node it walks to while looking around, explored the ones it has been to, chase where it last saw what it climbs after and linger the step until which it waits there, landX where the jump or drop under way lands and plan the path it follows.
	nav      *navMap
	goal     *node
	chase    *node
	linger   int
	explored []node
	landX    float32
	plan     []edge
	// landY is the floor the planned jump under way lands on, or 0; airPress is that the bot jumps again in the air this step, and through that it drops through the one-way floor it stands on.
	landY             float32
	airPress, through bool
	// handed is one past the room of the route where the bot last pushed up at the memory keeper, 0 before it has, and upHeld that it pushed up at the keeper on the last step.
	handed int
	upHeld bool
	// heading is the node the bot last headed for, headingLeft the fewest edges it has had left to it and headingAt the step it last got nearer.
	heading                node
	headingLeft, headingAt int
	// heads is the place of the level the bot heads for, or -1, skipped the places it gave up on, and gates the gates it saw open when it planned the level, whose opening it plans again for.
	heads   int
	skipped map[int]bool
	gates   int
}

// track follows one dummy or enemy in sight from step to step, so the bot can tell how it moves and when it started to threaten the hero.
type track struct {
	id    string
	enemy bool
	view  sim.Enemy
	box   physics.Box
	prev  physics.Box
	seen  bool
	// alertAt is the step from which the bot reacts to its current threat, or -1 when it threatens nothing; offset is how many steps early, or late when negative, this threat's dodge is timed, and dodged that the dodge was pressed.
	alertAt int
	offset  int
	dodged  bool
	calm    int
	// engaged counts the steps the bot has chased it without landing a hit, and ignoreUntil the step until which it leaves it be.
	engaged     int
	ignoreUntil int
}

// NewIlo builds the bot from a playtest file's bot section. Params: build, how it picks relics, buildFocus by default; unlocks and echo, which SimFor reads for the runs; weapon, the weapon SimFor sets runs out with, which the bot keeps; attack, attackTimed or attackMashed; dodgeAccuracy, from 0 to 1; dodgeLeadMs, how long before a hit a well-timed dodge starts; mistimeMs, the most a badly timed one is off; invulnerableMs, the dodge's invulnerable time the bot has learned; mashPerSecond, how fast it presses dodge to break a hold, 8 by default; and readMs, how long it reads a reward, event or shop before acting, none by default.
func NewIlo(cfg playtest.BotConfig) (playtest.Bot, error) {
	b := &Ilo{
		reactionMin:  cfg.ReactionMin,
		reactionMax:  max(cfg.ReactionMin, cfg.ReactionMax),
		accuracy:     1,
		lead:         60 * time.Millisecond,
		mistime:      300 * time.Millisecond,
		invulnerable: 300 * time.Millisecond,
		dir:          1,
		patrol:       1,
		warnedAt:     -1,
		build:        buildFocus,
		pick:         -1,
		mash:         8,
		readAt:       -1,
		heads:        -1,
	}
	for name, v := range cfg.Params {
		if name == paramUnlocks {
			if v != unlocksFresh && v != unlocksAll {
				return nil, fmt.Errorf("bots: %s param %s must be %s or %s", Profile, paramUnlocks, unlocksFresh, unlocksAll)
			}
			continue
		}
		if name == paramEcho {
			top := content.Default().MaxEcho()
			if n, ok := number(v); v != echoAll && (!ok || n < 0 || n > float64(top) || n != math.Trunc(n)) {
				return nil, fmt.Errorf("bots: %s param %s must be %s or a tier from 0 to %d", Profile, paramEcho, echoAll, top)
			}
			continue
		}
		if name == paramTutorial {
			if _, ok := v.(bool); !ok {
				return nil, fmt.Errorf("bots: %s param %s must be true or false", Profile, paramTutorial)
			}
			continue
		}
		if name == paramWeapon {
			id, ok := v.(string)
			if !ok || id == "" {
				return nil, fmt.Errorf("bots: %s param %s must name a weapon", Profile, paramWeapon)
			}
			b.keep = true
			continue
		}
		if name == paramAttack {
			if v != attackTimed && v != attackMashed {
				return nil, fmt.Errorf("bots: %s param %s must be %s or %s", Profile, paramAttack, attackTimed, attackMashed)
			}
			b.mashes = v == attackMashed
			continue
		}
		if name == "build" {
			if v != buildFocus && v != buildRandom {
				return nil, fmt.Errorf("bots: %s param build must be %s or %s", Profile, buildFocus, buildRandom)
			}
			b.build = v.(string)
			continue
		}
		n, ok := number(v)
		if !ok || n < 0 {
			return nil, fmt.Errorf("bots: %s param %s must be a number of 0 or more", Profile, name)
		}
		ms := time.Duration(n * float64(time.Millisecond))
		switch name {
		case "dodgeAccuracy":
			if n > 1 {
				return nil, fmt.Errorf("bots: %s param dodgeAccuracy must be from 0 to 1", Profile)
			}
			b.accuracy = n
		case "dodgeLeadMs":
			b.lead = ms
		case "mistimeMs":
			b.mistime = ms
		case "invulnerableMs":
			b.invulnerable = ms
		case "readMs":
			b.read = ms
		case "mashPerSecond":
			if n == 0 {
				return nil, fmt.Errorf("bots: %s param mashPerSecond must be above 0", Profile)
			}
			b.mash = n
		default:
			return nil, fmt.Errorf("bots: %s has no param %s", Profile, name)
		}
	}
	return b, nil
}

// The param attack sets how the bot presses attack: attackTimed, by default, only between hits, so each strikes where it aims then, and attackMashed whenever it would strike, which queues hits as a novice does; a masher also jumps at what flies above only with a thin strike.
const (
	paramAttack  = "attack"
	attackTimed  = "timed"
	attackMashed = "mashed"
)

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case uint64:
		return float64(n), true
	case float64:
		return n, !math.IsNaN(n) && !math.IsInf(n, 0)
	}
	return 0, false
}

// Channels names the actions and axes the bot drives, which every replay records.
func (b *Ilo) Channels() (actions, axes []string) {
	return []string{sim.ActionJump, sim.ActionAttack, sim.ActionDodge, sim.ActionSkill}, []string{sim.AxisMoveX, sim.AxisMoveY}
}

// Decide picks the inputs of one step from what is on screen.
func (b *Ilo) Decide(step int, dt time.Duration, raw any, rng *random.Stream) playtest.InputState {
	obs, ok := raw.(*Observation)
	if !ok || obs == nil {
		return playtest.InputState{}
	}
	b.step = step
	if obs.Choice != nil || obs.Shop != nil {
		if b.reading(obs, dt) {
			return playtest.InputState{}
		}
	} else {
		b.readAt = -1
	}
	if obs.Choice != nil {
		return b.choose(obs, rng)
	}
	b.pick = -1
	if obs.Shop != nil {
		return b.shop(obs)
	}
	if obs.Hero.Grabbed {
		return b.struggle(dt, rng)
	}
	b.held = false
	b.follow(obs)
	b.assess(obs, dt, rng)
	b.watch(obs, dt, rng)
	b.watchScan(obs, dt, rng)
	b.watchGates(obs, dt, rng)
	b.watchStop(obs, dt, rng)

	var move, aim float32
	var jump, attack, dodge, skill bool
	var dash int
	dodge, dash = b.wantDodge(obs, dt)
	b.through = false
	move, aim, jump, attack, skill = b.fight(obs)
	through := b.through
	if m, a, ok := b.handIn(obs); ok {
		move, aim, jump, attack, skill = m, a, false, false, false
		through = false
	} else if m, a, j, at, s, ok := b.practise(obs); ok {
		move, aim, jump, attack, skill = m, a, j, at, s
		through = false
	} else if m, j, ok := b.rise(obs); ok {
		move, aim, jump, attack, skill = m, 0, j, false, false
		through = b.through
	} else if m, ok := b.cover(obs.Hero.Box); ok {
		move, aim, attack, skill = m, 0, false, false
		jump, through = b.hurdle(obs, sign(m)), false
	} else if m, ok := b.escape(obs); ok {
		move, aim, attack, skill, through = m, 0, false, false, false
	} else if m, ok := b.fogOut(obs); ok {
		move, aim, attack, skill, through = m, 0, false, false, false
	} else if m, ok := b.shadeOut(obs); ok {
		move, aim, attack, skill, through = m, 0, false, false, false
	} else if move != 0 && (b.shadowAhead(obs.Hero.Box, sign(move)) || b.scanAhead(obs.Hero.Box, sign(move)) || fogAhead(obs, sign(move)) || b.shadeAhead(obs, sign(move))) {
		move = 0
	}
	if through && jump && obs.Hero.Grounded {
		// Down with the jump drops through the one-way floor underfoot.
		aim, attack, skill = -1, false, false
	}
	if obs.Hero.Phase != sim.PhaseNone && !b.mashes {
		// A press during a hit queues the next one, which then strikes where the stick points when this one ends rather than where the bot aims now.
		attack = false
	}
	if skill && b.waveComing(obs.Hero, dt) {
		skill = false
	}
	if j, d := b.overWave(obs, dt); j || b.wallSweep(obs) {
		jump, b.fullJump = true, true
	} else if d != 0 && !dodge && b.canDodge(obs) {
		dodge, dash = true, d
	}
	if !dodge && b.canDodge(obs) {
		if s := b.shadowDodge(obs, dt); s != nil {
			dodge, dash = true, s.dir
		} else if b.stopDodge(dt) || b.bulletDodge(obs, dt) {
			dodge, dash = true, b.dir
		}
	}
	if dodge {
		b.dodgeLock = max(b.dodgeLock, toSteps(b.invulnerable, dt))
	}

	if b.dodgeLock > 0 {
		b.dodgeLock--
	}
	dodge = press(&b.dodgeHeld, dodge)
	if dodge {
		// The dash goes where the stick points, or where the hero faces with it at rest.
		move, aim = float32(dash), 0
	}
	in := playtest.InputState{
		Actions: map[string]bool{
			sim.ActionJump:   b.holdJump(jump, obs.Hero.Grounded),
			sim.ActionAttack: press(&b.attackHeld, attack),
			sim.ActionDodge:  dodge,
			sim.ActionSkill:  press(&b.skillHeld, skill),
		},
		Axes: map[string]float64{sim.AxisMoveX: float64(move), sim.AxisMoveY: float64(aim)},
	}
	return in
}

// press turns wanting a button into presses: it lets the button go every other step so each want is a new press.
func press(held *bool, want bool) bool {
	*held = want && !*held
	return *held
}

// holdJump starts a jump when asked and holds it, a short while or to its full height over a shockwave, then lets go for a step before the next. A jump that lands before its hold runs out lets go then, or the held button would swallow the jump that comes next.
func (b *Ilo) holdJump(want, grounded bool) bool {
	// In the air a press jumps again, which the bot makes only when it means to: a jump still held lets go first, and the press comes a step later.
	air := b.airPress
	b.airPress = false
	if !grounded && want && !air {
		want = false
	}
	if air && b.jumpHeld {
		b.jumpLeft, b.jumpHeld = 0, false
		return false
	}
	if b.jumpLeft > 0 && !grounded {
		b.airborne = true
	}
	if b.jumpLeft > 0 && grounded && b.airborne {
		b.jumpLeft = 0
	}
	switch {
	case b.jumpLeft > 0:
		b.jumpLeft--
		b.jumpHeld = true
	case want && !b.jumpHeld:
		b.airborne = false
		b.jumpLeft = 15
		if b.fullJump {
			b.jumpLeft = 40
		}
		b.jumpHeld = true
	default:
		b.jumpHeld = false
	}
	b.fullJump = false
	return b.jumpHeld
}

// follow matches the dummies and enemies in sight to the tracks of the last step.
func (b *Ilo) follow(obs *Observation) {
	for i := range b.tracks {
		b.tracks[i].seen = false
	}
	see := func(id string, box physics.Box, e *sim.Enemy) {
		cx, cy := box.Center()
		best, at := float32(240*240), -1
		for i := range b.tracks {
			t := &b.tracks[i]
			if t.seen || t.id != id {
				continue
			}
			tx, ty := t.box.Center()
			if d := (tx-cx)*(tx-cx) + (ty-cy)*(ty-cy); d < best {
				best, at = d, i
			}
		}
		if at < 0 {
			b.tracks = append(b.tracks, track{id: id, box: box, alertAt: -1})
			at = len(b.tracks) - 1
		}
		t := &b.tracks[at]
		t.prev, t.box, t.seen = t.box, box, true
		if t.enemy = e != nil; t.enemy {
			t.view = *e
		}
	}
	for _, d := range obs.Dummies {
		if !d.Broken {
			see(d.ID, d.Box, nil)
		}
	}
	for i := range obs.Enemies {
		see(obs.Enemies[i].ID, obs.Enemies[i].Box, &obs.Enemies[i])
	}
	kept := b.tracks[:0]
	for _, t := range b.tracks {
		if t.seen {
			kept = append(kept, t)
		}
	}
	b.tracks = kept
}

// travels reports whether a move strikes by flying into the hero rather than where its windup ends, such as a leap, a dive, a charge, a swoop, a ram, a dart, a lunge or a gatekeeper's copied dash or plunge.
func travels(source string) bool {
	for _, move := range []string{"/leap", "/dive", "/charge", "/swoop", "/ram", "/dart", "/lunge", "/" + sim.CopyDash, "/" + sim.CopyPlunge} {
		if strings.HasSuffix(source, move) {
			return true
		}
	}
	return false
}

// eta returns how many steps until t's attack reaches the hero, and whether t threatens the hero at all; a threat whose timing cannot be read yet returns -1.
func (b *Ilo) eta(t *track, obs *Observation) (steps int, threat bool) {
	hero := grow(obs.Hero.Box, 6)
	for _, s := range obs.Signals {
		if s.Attacker != t.box {
			continue
		}
		zone := s.Zone
		if zone.Empty() {
			zone = grow(s.Attacker, 30)
		}
		if !overlaps(hero, zone) {
			return -1, false
		}
		if travels(s.Source) || t.view.Boss {
			// A boss's body strikes through the hazards it sets loose, which the bot answers on their own.
			return -1, true
		}
		return max(0, s.Windup-s.Age), true
	}
	if !t.enemy || t.view.Phase != sim.EnemyAttack {
		return -1, false
	}
	// An attack in flight reaches the hero where its path, as it moves now, first meets the hero.
	vx, vy := t.box.X-t.prev.X, t.box.Y-t.prev.Y
	for k := 0; k <= 45; k++ {
		if overlaps(hero, t.box.Translated(vx*float32(k), vy*float32(k))) {
			return k, true
		}
	}
	return -1, t.alertAt >= 0
}

// assess notices each new threat after the bot's reaction time and decides then how well it will time the dodge.
func (b *Ilo) assess(obs *Observation, dt time.Duration, rng *random.Stream) {
	for i := range b.tracks {
		t := &b.tracks[i]
		if _, threat := b.eta(t, obs); !threat {
			if t.calm++; t.calm > 6 {
				t.alertAt, t.dodged = -1, false
			}
			continue
		}
		t.calm = 0
		if t.alertAt >= 0 {
			continue
		}
		delay, offset := b.notice(dt, rng)
		t.alertAt, t.offset = b.step+delay, offset
	}
}

// notice draws how many steps the bot takes to notice a new threat, and how many steps early, or late when negative, it will time its answer.
func (b *Ilo) notice(dt time.Duration, rng *random.Stream) (delay, offset int) {
	delay = toSteps(b.reactionMin+time.Duration(rng.Float64()*float64(b.reactionMax-b.reactionMin)), dt)
	if rng.Float64() >= b.accuracy {
		// A badly timed answer is off by a third of mistime up to all of it, early or late.
		off := toSteps(b.mistime, dt)
		offset = off/3 + rng.Intn(max(1, off-off/3+1))
		if rng.Bool() {
			offset = -offset
		}
	}
	return delay, offset
}

// canDodge reports whether a dodge would start now and the bot is not waiting out the last.
func (b *Ilo) canDodge(obs *Observation) bool {
	return b.dodgeLock == 0 && obs.Hero.DodgeReady && !obs.Hero.Invulnerable
}

// wantDodge reports whether to dodge now, when a noticed attack is about to land, early or late by its offset, and the way to dash.
func (b *Ilo) wantDodge(obs *Observation, dt time.Duration) (bool, int) {
	if !b.canDodge(obs) {
		return false, 0
	}
	lead := toSteps(b.lead, dt)
	for i := range b.tracks {
		t := &b.tracks[i]
		if t.alertAt < 0 || t.dodged || b.step < t.alertAt {
			continue
		}
		if k, _ := b.eta(t, obs); k >= 0 && k <= lead+t.offset {
			for j := range b.tracks {
				// One dodge answers every attack about to land with it.
				if k2, _ := b.eta(&b.tracks[j], obs); k2 >= 0 && k2 <= lead+toSteps(b.invulnerable, dt)/2 && b.step >= b.tracks[j].alertAt {
					b.tracks[j].dodged = true
				}
			}
			t.dodged = true
			b.dodgeLock = toSteps(b.invulnerable, dt)
			return true, b.dashWay(t, obs)
		}
	}
	return false, 0
}

// dashLen is how far the bot has learned a dash carries the hero.
const dashLen = 88

// dashWay picks the way to dash from t's attack: through a leap or dive, which lands behind the hero, out of a danger zone by its nearer end, and otherwise away, unless a wall stands that way within a dash.
func (b *Ilo) dashWay(t *track, obs *Observation) int {
	h := obs.Hero.Box
	hx, _ := h.Center()
	tx, _ := t.box.Center()
	toward := sign(tx - hx)
	way := -toward
	for _, s := range obs.Signals {
		if s.Attacker != t.box {
			continue
		}
		switch {
		case travels(s.Source):
			way = toward
		case !s.Zone.Empty():
			// Out by the zone's nearer end, which may lie through the attacker.
			way = -1
			if s.Zone.Right()-h.X < h.Right()-s.Zone.X {
				way = 1
			}
		}
	}
	if obs.Grid != nil && blocked(obs.Grid, h.Translated(float32(way)*dashLen, 0)) {
		way = -way
	}
	return way
}

// strikeHigh is how far above the hero's head what it fights may stand for a jump to carry the strike to it.
const strikeHigh float32 = 120

// fight picks movement, jump, attack and skill: chase and strike the nearest enemy it can reach, or else wait by a boss out of reach, run for an open exit, or walk a closed room from wall to wall until its waves show up.
func (b *Ilo) fight(obs *Observation) (move, aim float32, jump, attack, skill bool) {
	h := obs.Hero
	hx, hy := h.Box.Center()
	var target *track
	for i := range b.tracks {
		t := &b.tracks[i]
		// What flies comes to the hero, but not asleep: the bot goes on and wakes it.
		if !t.enemy || t.view.Hidden || t.view.Aloft || t.view.Asleep && flies(t.view) || b.step < t.ignoreUntil {
			continue
		}
		// What flies higher than a jump carries the strike, or an up shot flies, waits until it comes down.
		high := strikeHigh
		if obs.Weapon != nil && obs.Weapon.Attack == content.AttackArrow {
			high = float32(obs.Weapon.UpReach)
		}
		if t.box.Bottom() < h.Box.Top()-high {
			continue
		}
		if target == nil || dist(t.box, hx)-pull(t) < dist(target.box, hx)-pull(target) {
			target = t
		}
	}

	dir := b.dir
	// descend is the end of the ledge the bot steps off toward what is below, kept while it walks there.
	descend := b.descend
	b.descend = 0
	boss := b.boss()
	ranged := obs.Weapon != nil && obs.Weapon.Attack == content.AttackArrow
	// thin is a strike under half the hero's height, which must line up with what it strikes, and drop is stepping off a ledge, which jumping at the edge would carry back over the ledge, out of line with what is below.
	thin := obs.Weapon != nil && float32(obs.Weapon.HitHeight) < h.Box.H/2
	drop := false
	climbed := false
	if tall(obs) || b.perched(obs, target) {
		var m float32
		if m, jump, drop, climbed = b.climb(obs, target); climbed && m != 0 {
			move, dir = m, sign(m)
		}
	}
	switch {
	case climbed:
	case target == nil && boss != nil && !obs.ExitOpen:
		move, dir = b.waitFor(boss, h.Box)
		if move == 0 {
			b.dir = dir
			return 0, 0, false, false, false
		}
	case target == nil && obs.ExitOpen:
		to, _ := b.waypoint(obs)
		ex, _ := to.Center()
		dir = sign(ex - hx)
		if h.Grounded && obs.Grid != nil && to.Y >= h.Box.Bottom() {
			// Standing on a ledge over the exit, it drops through a one-way one, or else steps off the ledge's nearer end.
			if content.OnOneWay(obs.Grid, h.Box) {
				jump, drop, b.through = true, true, true
			} else if d := dropSide(obs.Grid, h.Box); d != 0 {
				dir, drop = d, true
			}
		}
		move = float32(dir)
	case target == nil:
		// The view meets the room's wall only near its end.
		if (b.patrol < 0 && hx < obs.View.X+120) || (b.patrol > 0 && hx > obs.View.Right()-120) || h.OnWall == b.patrol || fogAhead(obs, b.patrol) {
			b.patrol = -b.patrol
		}
		dir = b.patrol
		move = float32(dir)
	default:
		ex, ey := target.box.Center()
		dir = sign(ex - hx)
		gap := abs(ex-hx) - (target.box.W+h.Box.W)/2
		// A shield faces the hero: strike from above it, or jump over to its back, unless the held weapon breaks shields. An archer closes in to jump it as a striker does.
		breaks := obs.Weapon != nil && obs.Weapon.BreaksShield()
		shield := !breaks && (target.view.Shielded && target.view.Facing == -dir || ranged && b.shieldBetween(h.Box, ex, dir))
		reach := obs.Reach
		if ranged {
			reach = kiteGap
		}
		dx := abs(ex - hx)
		switch {
		case target.view.Reflected:
			// A mirror shade is out of reach until the hero wades into its water: walk in.
			move = float32(dir)
		case strikesUp(obs.Weapon, h.Box, target.box, dx):
			attack, aim = true, 1
		case !h.Grounded && strikesDown(obs.Weapon, h.Box, target.box, dx, h.VY):
			// From above it also strikes past a shield, and drifts over the target to land the next down strike after the bounce.
			attack, aim = true, -1
			if dx > abs(h.Box.W-target.box.W)/2+4 {
				move = float32(dir)
			}
		case !h.Grounded && obs.Weapon != nil && target.box.Y >= h.Box.Bottom()-h.Box.H/4 && dx <= (float32(obs.Weapon.DownWidth)+target.box.W)/2:
			// Falling toward it from above, out of the down strike's reach yet: hold the attack for the down strike, which a strike ahead would hold up.
			if dx > abs(h.Box.W-target.box.W)/2+4 {
				move = float32(dir)
			}
		case target.box.Bottom() < h.Box.Y && !level(obs.Weapon, hy, target.box) && (ranged || target.view.Behavior == content.BehaviorShoot || target.view.Behavior == content.BehaviorSwoop):
			// The bow shoots straight up, and an up strike reaches a drone hovering low: get under what flies above.
			move = float32(dir)
		case h.Grounded && target.box.Top() >= h.Box.Bottom() && obs.Grid != nil && content.OnOneWay(obs.Grid, h.Box):
			// It stands on a one-way ledge above the target: drop through toward it.
			move, jump, drop, b.through = float32(dir), true, true, true
		case h.Grounded && target.box.Top() >= h.Box.Bottom() && obs.Grid != nil && dropSide(obs.Grid, h.Box) != 0:
			// It stands on a ledge above the target: step off the end toward the target, or else the nearer end, rather than strike the air over it. It keeps to the end it chose, which a target under the ledge's middle would flip as the hero passes over it.
			if descend == 0 || !edgeToward(obs.Grid, h.Box, descend) {
				descend = dir
				if !edgeToward(obs.Grid, h.Box, dir) {
					descend = dropSide(obs.Grid, h.Box)
				}
			}
			dir, b.descend = descend, descend
			move = float32(dir)
			drop = true
		case shield && gap < reach && obs.Grid != nil && h.Grounded && overhead(obs.Grid, h.Box, target.box):
			// A ledge over the shield would catch the jump: back off and let it follow into the open.
			move = float32(-dir)
		case shield && gap < reach && h.Grounded && gap < jumpGap:
			// Too close to clear its body on the way up: back off for room to jump.
			move = float32(-dir)
		case shield && gap < reach:
			// Jump onto it and strike down once over it, which gets past the shield and bounces off it.
			move = float32(dir)
			jump = h.Grounded
		case shield && ranged, ranged && obs.Grid != nil && !clearShot(obs.Grid, hx, hy, ex, ey):
			// Ground in the way stops arrows: close in, which jumps what stands in the way.
			move = float32(dir)
		case gap > obs.Reach*0.75:
			move = float32(dir)
		case ranged && gap < kiteGap && h.OnWall != -dir && target.view.Behavior != content.BehaviorMirror:
			// The bow shoots on the move: back off from what comes close.
			move, attack = float32(-dir), true
		case !ranged && (!b.mashes || thin) && h.Grounded && target.box.Bottom() < hy && !level(obs.Weapon, hy, target.box):
			// A strike ahead passes under what flies above it: jump to strike it level. A masher only learns to with a strike too thin to hit anything otherwise.
			jump = true
		default:
			attack = true
		}
		skill = h.SkillReady && !shield && skillFits(obs.Weapon, dx, gap, abs(ey-hy), target.box.W)
		if skill && obs.Weapon.Skill == content.SkillPoleVault && blocked(obs.Grid, h.Box.Translated(float32(dir)*dx, 0)) {
			// The vault comes down by the target: not into a wall it bursts from, nor over a drop.
			skill = false
		}
		if obs.Weapon != nil && obs.Weapon.Skill == content.SkillFlyingHook && h.SkillReady && !shield {
			// The hook flies up or up and ahead at what flies above, carrying the hero up to strike it in the air.
			if side, ok := hookUp(obs.Weapon, abs(ex-hx), hy-ey, target.box); ok && (obs.Grid == nil || clearShot(obs.Grid, hx, hy, ex, ey)) {
				skill, attack, aim, move = true, false, 1, 0
				if side {
					move = float32(dir)
				}
			}
		}
		if (attack && aim == 0 || skill && (obs.Weapon == nil || obs.Weapon.Skill != content.SkillGroundSlam && obs.Weapon.Skill != content.SkillEcho)) && h.Facing != dir && h.Phase == sim.PhaseNone && !h.Hopping && !h.Charging && !h.Slamming && !h.Hooking {
			// Attacks and skills go where the hero faces: turn to the target first with a nudge of the stick.
			move, attack, skill = float32(dir)*turnNudge, false, false
		}
		if target.view.SinceHit == 0 {
			target.engaged = 0
		} else if target.engaged++; target.engaged > 8*sim.StepRate {
			// After eight seconds without landing a hit it gives up on that enemy for a while.
			target.engaged, target.ignoreUntil = 0, b.step+4*sim.StepRate
		}
	}
	b.dir = dir

	if move != 0 && h.Grounded && obs.Grid != nil {
		if !drop && !climbed && b.hurdle(obs, dir) {
			jump = true
		}
		if abs(hx-b.lastX) < 1 {
			if b.stuck++; b.stuck > 20 {
				jump, b.stuck = true, 0
			}
		} else {
			b.stuck = 0
		}
	}
	b.lastX = hx
	return move, aim, jump, attack, skill
}

// jumpGap is how far from a shield the bot must start a jump to clear the body behind it.
const jumpGap = 40

// hurdle reports whether a wall or a gap stands ahead of the grounded hero running toward dir, to jump.
func (b *Ilo) hurdle(obs *Observation, dir int) bool {
	h := obs.Hero
	if !h.Grounded || obs.Grid == nil {
		return false
	}
	hx, hy := h.Box.Center()
	tile, _ := obs.Grid.TileSize()
	probe := playtest.ObservePlatformerGrid(obs.Grid, h.Box, h.VX, h.VY, h.Grounded, h.OnWall, hx+float32(dir)*1000, hy, nil, tile*1.5)
	return probe.WallAhead || probe.GapAhead
}

// edgeToward reports whether the floor under hero ends toward dir before a wall, so the hero can step off that way.
func edgeToward(grid physics.TileGrid, hero physics.Box, dir int) bool {
	tile, _ := grid.TileSize()
	cols, _ := grid.GridSize()
	col, row := int(hero.X+hero.W/2)/int(tile), int(hero.Bottom()/tile+0.5)
	if grid.TileFlagsAt(col, row)&(physics.TileSolid|physics.TileOneWay) == 0 {
		// Its middle already hangs past an end of the floor: the end it hangs toward.
		edge := hero.X
		if dir > 0 {
			edge = hero.Right()
		}
		return grid.TileFlagsAt(int(edge/tile), row)&(physics.TileSolid|physics.TileOneWay) == 0
	}
	for c := col + dir; c >= 0 && c < cols; c += dir {
		if grid.TileFlagsAt(c, row-1)&physics.TileSolid != 0 {
			return false
		}
		if grid.TileFlagsAt(c, row)&(physics.TileSolid|physics.TileOneWay) == 0 {
			return true
		}
	}
	return false
}

// turnNudge is how far the bot pushes the stick to turn the hero without walking off.
const turnNudge = 0.3

// strikesUp reports whether w's up strike from hero would meet target, dx across from it.
func strikesUp(w *content.Weapon, hero, target physics.Box, dx float32) bool {
	return w != nil && target.Bottom() <= hero.Y+hero.H/4 && target.Bottom() >= hero.Y-float32(w.UpReach) && dx <= (float32(w.UpWidth)+target.W)/2
}

// strikesDown reports whether w's down strike from hero, falling at vy, would meet target, dx across from it, once its windup has run.
func strikesDown(w *content.Weapon, hero, target physics.Box, dx, vy float32) bool {
	if w == nil {
		return false
	}
	// It starts early enough for the strike to come out before the hero falls onto what it strikes, allowing a few steps for the press.
	fall := max(vy, 0) * float32((w.Windup + 3*sim.StepDuration).Seconds())
	return target.Y >= hero.Bottom()-hero.H/4 && target.Y <= hero.Bottom()+float32(w.DownReach)+fall && dx <= (float32(w.DownWidth)+target.W)/2
}

// clearShot reports whether an arrow from x0, y0 to x1, y1 meets no solid ground on the way.
func clearShot(grid physics.TileGrid, x0, y0, x1, y1 float32) bool {
	tile, _ := grid.TileSize()
	n := int(max(abs(x1-x0), abs(y1-y0))/(tile/4)) + 1
	for i := range n + 1 {
		f := float32(i) / float32(n)
		x, y := x0+(x1-x0)*f, y0+(y1-y0)*f
		if grid.TileFlagsAt(int(x/tile), int(y/tile))&physics.TileSolid != 0 {
			return false
		}
	}
	return true
}

// shieldBetween reports whether a shield facing the hero stands between it and x, across its row, where it would stop arrows shot that way.
func (b *Ilo) shieldBetween(hero physics.Box, x float32, dir int) bool {
	hx, _ := hero.Center()
	for i := range b.tracks {
		t := &b.tracks[i]
		cx, _ := t.box.Center()
		if t.enemy && t.view.Shielded && t.view.Facing == -dir && (cx-hx)*float32(dir) > 0 && (x-cx)*float32(dir) > 0 && t.box.Y < hero.Bottom() && hero.Y < t.box.Bottom() {
			return true
		}
	}
	return false
}

// level reports whether a strike of w from the hero's middle at hy would meet box.
func level(w *content.Weapon, hy float32, box physics.Box) bool {
	if w == nil {
		return true
	}
	half := float32(w.HitHeight) / 2
	return box.Y < hy+half && hy-half < box.Bottom()
}

// kiteGap is how close the bot lets an enemy come before it backs off shooting with a bow.
const kiteGap = 220

// skillFits reports whether w's skill would land on an enemy tw wide, dx across and dy apart from the hero, gap between them: the boomerang, piercing arrow, ground slam and flying hook along the hero's row, the vault where it comes down, and the echo's afterimage on an enemy within the reach of the hits it will repeat.
func skillFits(w *content.Weapon, dx, gap, dy, tw float32) bool {
	if w == nil || dy >= 60 {
		return false
	}
	switch w.Skill {
	case content.SkillPoleVault:
		// It comes down short of the target, whose body it would land on, with the target inside the stab.
		short := dx - vaultSpan(w) - (tw+heroW)/2
		return short > vaultClear && short < float32(w.SkillRange)/2-heroW/2
	case content.SkillPiercingArrow:
		return gap > 80 && dx < float32(w.SkillRange)/2
	case content.SkillGroundSlam:
		return dx < float32(w.SkillRange)*0.85
	case content.SkillFlyingHook:
		// Along the ground it would pull the hero into the body of what it fights, within the chain's reach anyway: hookUp aims it.
		return false
	case content.SkillEcho:
		return gap < float32(w.Reach)
	}
	return dx < 480
}

// hookUp reports whether w's hook, cast up or, when side, up and ahead, would catch target, dx across and up above the hero.
func hookUp(w *content.Weapon, dx, up float32, target physics.Box) (side, ok bool) {
	if up < 60 {
		return false, false
	}
	reach := float32(w.SkillRange) * 0.85
	half := (float32(w.SkillSize) + min(target.W, target.H)) / 2
	if dx <= half && up <= reach {
		return false, true
	}
	return true, abs(dx-up)/math.Sqrt2 <= half && (dx+up)/math.Sqrt2 <= reach
}

// vaultSpan is how far w's vault carries the hero across, landing as high as it set out from, and vaultClear how far short of a target's body the bot lands it.
func vaultSpan(w *content.Weapon) float32 {
	return w.SkillHopX * 2 * w.SkillHopY / gravity
}

const vaultClear = 16

// gravity and heroW are the hero's fall and width, which a player learns by playing.
var gravity, heroW = func() (float32, float32) {
	p := content.Default().Player
	return p.Gravity, float32(p.Width)
}()

// overhead reports whether a ledge or ground hangs within a jump above the floor from hero across to target, where it would catch a jump over target.
func overhead(grid physics.TileGrid, hero, target physics.Box) bool {
	tile, _ := grid.TileSize()
	left, right := min(hero.X, target.X), max(hero.Right(), target.Right())
	top := int((hero.Bottom() - 4*tile) / tile)
	for row := max(0, top); float32(row)*tile < hero.Top(); row++ {
		for col := int(left / tile); float32(col)*tile < right; col++ {
			if grid.TileFlagsAt(col, row)&(physics.TileSolid|physics.TileOneWay) != 0 {
				return true
			}
		}
	}
	return false
}

// dropSide returns the side of the floor under hero whose end is nearer, -1 for left and 1 for right, or 0 when it runs from wall to wall.
func dropSide(grid physics.TileGrid, hero physics.Box) int {
	tile, _ := grid.TileSize()
	cols, _ := grid.GridSize()
	col, row := int(hero.X+hero.W/2)/int(tile), int(hero.Bottom()/tile+0.5)
	floor := func(c int) bool { return grid.TileFlagsAt(c, row)&(physics.TileSolid|physics.TileOneWay) != 0 }
	if !floor(col) {
		// Its middle already hangs past the end it stands on.
		if floor(int(hero.X / tile)) {
			return 1
		}
		return -1
	}
	// A wall ends the search that way: down in a pit, no end of the floor lies past it.
	wall := func(c int) bool { return grid.TileFlagsAt(c, row-1)&physics.TileSolid != 0 }
	left, right := true, true
	for d := 1; d < cols && (left || right); d++ {
		left = left && col-d >= 0 && !wall(col-d)
		right = right && col+d < cols && !wall(col+d)
		if left && !floor(col-d) {
			return -1
		}
		if right && !floor(col+d) {
			return 1
		}
	}
	return 0
}

func dist(b physics.Box, x float32) float32 {
	cx, _ := b.Center()
	return abs(cx - x)
}

func sign(v float32) int {
	if v < 0 {
		return -1
	}
	return 1
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func toSteps(d, dt time.Duration) int {
	if d <= 0 || dt <= 0 {
		return 0
	}
	return int(math.Round(d.Seconds() / dt.Seconds()))
}

// handIn walks to the memory keeper of a room that has one, the starting place or a rest passage, and pushes up at it once, handing in what the run carries and spending it before going on, as a player who knows a death loses it would. It reports false once it has, or in a room without a keeper.
func (b *Ilo) handIn(obs *Observation) (move, aim float32, ok bool) {
	for _, s := range obs.Stations {
		if s.Kind != sim.StationKeeper || b.handed == obs.Room+1 {
			continue
		}
		h := obs.Hero
		if b.upHeld {
			b.upHeld, b.handed = false, obs.Room+1
			return 0, 0, true
		}
		if !overlaps(h.Box, s.Box) {
			hx, _ := h.Box.Center()
			sx, _ := s.Box.Center()
			return float32(sign(sx - hx)), 0, true
		}
		if !h.Grounded {
			return 0, 0, true
		}
		b.upHeld = true
		return 0, 1, true
	}
	return 0, 0, false
}
