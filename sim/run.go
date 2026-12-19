// Package sim is one run of the game, stepped at a fixed rate from its content and the player's input. It never reads a device, a clock or anything it draws with, so a run replays exactly from its inputs.
package sim

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/nsgo-game/pkg/loot"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/platformer"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

// StepRate is how many fixed steps a run plays per second, the rate content checks the hero's reach at.
const StepRate = content.StepRate

// StepDuration is the game time of one step.
const StepDuration = content.StepDuration

// State is where a run stands.
type State uint8

const (
	// Playing means the hero is still on the route.
	Playing State = iota
	// Cleared means the hero left the last room of the route, past its beaten boss.
	Cleared
	// Dead means the hero's health ran out, which ends the run.
	Dead
)

// String returns "playing", "cleared" or "dead".
func (s State) String() string {
	switch s {
	case Cleared:
		return "cleared"
	case Dead:
		return "dead"
	}
	return "playing"
}

// Hero is what presentation and bots may see of the hero.
type Hero struct {
	// Box is the hero's collision box in game points.
	Box physics.Box
	// VX and VY are its velocity in game points per second, VY positive down.
	VX, VY float32
	// Grounded reports that it stands on ground or a ledge.
	Grounded bool
	// OnWall is -1 against a wall on its left, 1 on its right and 0 otherwise.
	OnWall int
	// Facing is -1 when it last moved left and 1 when right.
	Facing int
	// Health and MaxHealth are what the health bar shows.
	Health, MaxHealth int
	// Invulnerable reports that a dodge is avoiding hits, DodgeReady that a dodge would start now, and Dashing that the dodge's dash is carrying the hero.
	Invulnerable, DodgeReady, Dashing bool
	// Recover counts down the steps the hero still ignores hits after the last one landed.
	Recover int
	// Hit is the hit of the basic combo under way, counting from 1, or 0 between hits; Phase and SwingAge are where it stands and how many steps it has run.
	Hit      int
	Phase    Phase
	SwingAge int
	// Aim is where the hit strikes: AimAhead, AimUp or AimDown. Strike is the box it strikes while it is active, and empty otherwise.
	Aim    int
	Strike physics.Box
	// SkillReady reports that the skill would start now, and SkillCharge how far its cooldown has run, from 0 to 1.
	SkillReady  bool
	SkillCharge float32
	// Hopping reports the skill's hop back or vault, Charging the charge of the piercing arrow, Slamming a ground slam falling to the floor and Hooking a flying hook pulling the hero.
	Hopping, Charging, Slamming, Hooking bool
	// Shells is the salt shells the hero holds, each of which stops one hit.
	Shells int
	// Grabbed reports the hero held by a vine mech, Struggle the presses of dodge made against the hold so far, and BreakFree the presses that free it.
	Grabbed             bool
	Struggle, BreakFree int
	// Held reports the hero held where it stands by the sundial's stop of time.
	Held bool
	// AirJumps is how many jumps the hero has left in the air before it lands, and Climbing reports it pulling up onto a ledge.
	AirJumps int
	Climbing bool
}

// Run is one run: the hero running, jumping, dodging and fighting from room to room along its route.
type Run struct {
	content *content.Content
	unlocks Unlocks
	// locked are the weapons, relics and events of the unlocks not held, which the run never offers.
	locked map[string]bool
	// seed is the seed the route was built from, and saved the run as it stood when the hero entered the room it is in, which a resumed run starts again from; it stays nil for a run of one room, which has no route to resume along.
	seed  uint64
	saved *Save
	route []Stop
	// at is the room of the route the hero is in, and side is the side-branch room branched off from route[at] when inside one.
	at   int
	side *Stop
	// exitOpen reports that touching the exit leaves the room; a combat room opens it once its waves are beaten.
	exitOpen bool
	// waves are what the room's encounter sends, wave the number sent so far, and nextWave counts down the steps until the next is sent, or is -1 while a wave fights. waveGap is the encounter's gap in steps.
	waves          [][]string
	wave, nextWave int
	waveGap        int
	spawnX, spawnY []int
	// waveRNG draws which spawn points each wave arrives at.
	waveRNG *random.Stream
	room    *content.Room
	tile    float32
	cols    int
	rows    int
	grid    *physics.Grid
	body    *physics.Body
	ctrl    *platformer.Controller
	exit    physics.Box
	facing  int
	steps   int
	state   State
	// held is the input of the step before, to tell a press from a hold, and buffered the presses made during hit stop, which act once it ends.
	held, buffered Input
	vitals         vitals
	// attacks land on the hero during the next step, after its dodge.
	attacks []Attack
	events  []Event

	weapon     weapon
	swing      swing
	blades     []blade
	arrows     []arrow
	shockwaves []shockwave
	hook       hook
	echoHooks  []hook
	// afterimages are the gnomon blade's afterimages repeating the hero's hits.
	afterimages []afterimage
	// aimThreshold is how far the stick must be held up or down for a hit to strike that way.
	aimThreshold float32
	// dash counts the steps of the dodge's dash toward dashX, dashY, or is -1 when not dashing.
	dash         int
	dashX, dashY float32
	// skillAge counts the steps of cooldown run since the skill was last used, banking up to one cooldown for each charge the relics store, or is -1 while every charge is ready; skillClock gathers the fractions of steps a faster cooldown runs.
	skillAge   int
	skillClock float64
	// hop counts the steps of the skill's hop, or is -1 when not hopping; hopDir is the way it carries the hero, and vaulting reports a vault, which stabs where it lands with vaultBoost.
	hop        int
	hopDir     int
	vaulting   bool
	vaultBoost float64
	// charging counts the steps of the piercing arrow's charge toward chargeDir, or is -1 when not charging.
	charging, chargeDir int
	// slamming reports a ground slam plunging from the air, which sends its shockwaves with slamBoost on landing.
	slamming  bool
	slamBoost float64
	// stop is the longest hit stop of the strikes landed this step outside strikeFoes, which adds it.
	stop int
	// freeze counts down the steps of hit stop, during which the run holds still.
	freeze     int
	dummies    []*dummy
	signals    []Signal
	gravity    float32
	maxFall    float32
	runSpeed   float32
	dummyViews []Dummy
	enemies    []*enemy
	enemyViews []Enemy
	// killedBy is the source of the hit that ended the run, and parts the parts held; partsExact keeps the fractions relics add to what drops.
	killedBy   string
	parts      int
	partsExact float64
	// seen is what the run has seen for the codex.
	seen Codex

	// build is the relics held and what they switch on, choice the reward on offer, which holds the run until the player picks, and shop the shop open, which holds it until the player leaves.
	build  build
	choice *choice
	shop   *shop
	// rewards rolls the rewards of beaten rooms, relicRNG draws the relics a choice offers, shopRNG those shops stock, and procs the chances of relics.
	rewards  *loot.Roller
	relicRNG *random.Stream
	shopRNG  *random.Stream
	procs    *random.Stream
	// movement is the controller's config after the relics that change it.
	movement platformer.Config
	// shells are the salt shells held; still counts the steps the hero has stood still, and sinceSkill those since the skill was used, or -1 before.
	shells, still, sinceSkill int
	// roomSkills counts the skills used in the room.
	roomSkills int
	// airDodges is how many dodges the hero may make in the air past the cooldown, airLeft how many remain before it lands, and spareDodges those a dodge through enemies gave back.
	airDodges, airLeft, spareDodges int
	// passed marks the enemies the current dodge has passed through, and passRestored that it has given back a dodge.
	passed       []bool
	passRestored bool
	pools        []pool
	echoes       []echo
	// boss is the boss of a boss room, and nil elsewhere; bossRNG draws where its moves land.
	boss    *boss
	bossRNG *random.Stream
	// slabs are the room's salt crust, waters its water and pillars its salt pillars.
	slabs   []slab
	waters  []water
	pillars []pillar
	// baskets are the room's hanging baskets, and platforms their floors, which the hero rides.
	baskets   []basket
	platforms []*physics.MovingPlatform
	// pulse counts the steps toward the next pulse of rust, and roomAirShells the shells air dodges grew in the room.
	pulse, roomAirShells int
	// airJump is a jump in the air a kill in the air gave back, and airDodge a dodge in the air a down strike's bounce gave back, each until the hero lands; airJumps counts the hero's own jumps in the air left before it lands.
	airJump, airDodge bool
	airJumps          int
	// climb counts the steps of pulling up onto a ledge from climbFrom to climbTo, or is -1 when not climbing.
	climb              int
	climbFrom, climbTo [2]float32
	// dropFrom is the top of the one-way floor the hero drops through, or -1 when not dropping, and jumped that the hero has jumped since it last stood, which only lets it catch a ledge.
	dropFrom float32
	jumped   bool
	// bounceSpeed is how fast a bounce sends the hero up, and bounceShotReach how far below where a down shot was loosed it still bounces the hero.
	bounceSpeed, bounceShotReach float32
	// storms are the sandstorms skills left and the dust the hero trails, and trailX where the hero dropped its last dust.
	storms []storm
	trailX float32
	// memories are what the run carries, which a death loses, handed those handed in to the memory keeper, banked those of handed the profile has already taken, and zoneSteps the steps since the hero entered the zone it is in.
	memories  int
	handed    int
	banked    int
	zoneSteps int
	// stations are the room's stations.
	stations []Station
	// fogs are the spore fog hanging in the room, and grip the vine mech's hold on the hero, or nil while it is free.
	fogs []fog
	grip *grip
	// lastMove is the move of the hero's a gatekeeper copies, the last it made in the room, or "" before its first.
	lastMove string
	// hold counts the steps the sundial's stop of time still holds the hero.
	hold int
	// goals counts how often the hero must still do each goal of the tutorial segment's lesson before its gate opens.
	goals map[string]int
	// branchRNG draws challenge conditions and side-branch events; challenge is the active challenge room's condition, and seenEvents tracks events already shown in this run.
	branchRNG  *random.Stream
	challenge  *challenge
	seenEvents map[string]bool
	// lvl is the level the hero is in, or nil in a room, and lesson the lesson of the tutorial segment it does, or nil.
	lvl    *levelState
	lesson *content.Lesson
}

// New starts a run of the one room c.Room, which ends once the hero reaches its exit; tests and the playtest bot play it.
func New(c *content.Content) (*Run, error) {
	return newRun(c, 0, []Stop{{Kind: RoomStart, Layout: c.Room}})
}

// Start starts a run of seed along its Route, which ends once the hero leaves the last room.
func Start(c *content.Content, seed uint64) (*Run, error) {
	return StartWith(c, seed, Unlocks{})
}

// StartWith starts a run of seed as Start does, with what u adds to its pools and the start options u picks.
func StartWith(c *content.Content, seed uint64, u Unlocks) (*Run, error) {
	c, err := c.AtEcho(u.Echo)
	if err != nil {
		return nil, err
	}
	route, err := RouteFor(c, seed, u.Tutorial)
	if err != nil {
		return nil, err
	}
	r, err := blank(c, seed, route)
	if err != nil {
		return nil, err
	}
	if err := r.unlock(u); err != nil {
		return nil, err
	}
	r.saved = &Save{}
	r.startWith()
	return r, r.begin()
}

// blank returns a run of seed along route that has not entered a room yet, holding the starting weapon and no relics.
func blank(c *content.Content, seed uint64, route []Stop) (*Run, error) {
	rng := random.New(seed)
	r := &Run{
		content:         c,
		seed:            seed,
		route:           route,
		waveRNG:         rng.Fork("waves"),
		rewards:         loot.NewRoller(c.RewardLibrary, rng.Fork("rewards")),
		relicRNG:        rng.Fork("relics"),
		shopRNG:         rng.Fork("shop"),
		procs:           rng.Fork("procs"),
		bossRNG:         rng.Fork("boss"),
		branchRNG:       rng.Fork("branches"),
		seenEvents:      map[string]bool{},
		locked:          locked(c, Unlocks{}),
		build:           newBuild(c, nil),
		movement:        c.Movement,
		sinceSkill:      -1,
		facing:          1,
		aimThreshold:    c.Player.AimThreshold,
		bounceSpeed:     c.Player.BounceSpeed,
		bounceShotReach: float32(c.Player.BounceShotReach),
		dash:            -1,
		skillAge:        -1,
		hop:             -1,
		charging:        -1,
		gravity:         c.Movement.Gravity,
		maxFall:         c.Movement.MaxFallSpeed,
		runSpeed:        c.Movement.RunSpeed,
		vitals: vitals{
			health:       c.Player.Health,
			maxHealth:    c.Player.Health,
			cooldown:     steps(c.Player.DodgeCooldown),
			invulnerable: steps(c.Player.DodgeInvulnerable),
			perfect:      steps(c.Player.PerfectDodgeWindow),
			dodgeAge:     -1,
			recover:      steps(c.Player.HurtInvulnerable),
			taken:        c.Echo.DamageTaken,
		},
	}
	w := c.Weapon(c.Player.StartWeapon)
	if w == nil {
		return nil, fmt.Errorf("sim: no weapon %q", c.Player.StartWeapon)
	}
	r.weapon = newWeapon(w)
	return r, nil
}

// newRun returns a run of seed along route with the hero in its first room.
func newRun(c *content.Content, seed uint64, route []Stop) (*Run, error) {
	r, err := blank(c, seed, route)
	if err != nil {
		return nil, err
	}
	return r, r.begin()
}

// begin puts the hero in the first room of the route, with none of the events of entering it.
func (r *Run) begin() error {
	if err := r.enter(0); err != nil {
		return err
	}
	r.events = r.events[:0]
	return nil
}

// enter puts the hero at the start of room i of the route, with the room's dummies, enemies and first wave in place. The hero keeps its health, weapon and cooldowns; what was under way in the room before is dropped.
func (r *Run) enter(i int) error {
	newZone := i > 0 && r.route[i-1].Zone != r.route[i].Zone
	if i > 0 && r.route[i-1].Kind == RoomStart {
		// What the warm-up took the run sets out without.
		r.vitals.health = r.vitals.maxHealth
	}
	r.at, r.side = i, nil
	return r.enterStop(r.route[i], newZone)
}

// enterSide puts the hero into the side-branch room s branched off from route[r.at].
func (r *Run) enterSide(s *Stop) error {
	r.side = s
	return r.enterStop(*s, false)
}

// currentStop returns the side-branch room when inside one, or the current main-path room.
func (r *Run) currentStop() Stop {
	if r.side != nil {
		return *r.side
	}
	return r.route[r.at]
}

func (r *Run) enterStop(stop Stop, newZone bool) error {
	c := r.content
	r.lvl, r.lesson = nil, nil
	if r.saved != nil {
		*r.saved = r.snapshot(newZone)
	}
	room := stop.Layout
	rows := room.Rows()
	r.room = room
	r.tile, r.cols, r.rows = float32(room.TileSize), len(rows[0]), len(rows)
	r.swing.cancel()
	r.blades, r.arrows, r.shockwaves, r.echoHooks, r.echoes, r.pools, r.passed, r.choice, r.shop, r.storms = nil, nil, nil, nil, nil, nil, nil, nil, nil, nil
	r.hook, r.afterimages = hook{}, nil
	r.fogs, r.grip, r.lastMove, r.hold, r.challenge = nil, nil, "", 0, nil
	r.roomSkills, r.roomAirShells, r.pulse = 0, 0, 0
	r.hop, r.freeze, r.charging, r.vaulting, r.slamming, r.stop, r.dash = -1, 0, -1, false, false, 0, -1
	r.attacks, r.dummies, r.enemies, r.boss = r.attacks[:0], nil, nil, nil
	r.grid = room.Grid()
	r.buildTerrain(room)
	r.buildBaskets(room)
	r.buildStations(room)
	for _, g := range []byte{content.GlyphDummy, content.GlyphSparring} {
		id, _ := content.DummyFor(g)
		row := c.Dummy(id)
		cols, ys := room.FindAll(g)
		if row == nil && len(cols) > 0 {
			return fmt.Errorf("sim: no dummy %q", id)
		}
		for i := range cols {
			r.dummies = append(r.dummies, newDummy(row, cols[i], ys[i], r.tile))
		}
	}
	for _, g := range content.EnemyGlyphs() {
		id, _ := content.EnemyFor(g)
		row := c.Enemy(id)
		cols, ys := room.FindAll(g)
		if row == nil && len(cols) > 0 {
			return fmt.Errorf("sim: no enemy %q", id)
		}
		for i := range cols {
			r.placeEnemies(row, cols[i], ys[i])
		}
	}
	if row := c.Boss(c.Zones[stop.Zone].Boss); stop.Kind == RoomBoss && row != nil && row.Behavior != "" {
		bx, by, _ := room.Find(content.GlyphBoss)
		r.boss = newBoss(row, bx, by, r.tile, r.bossRNG)
		r.enemies = append(r.enemies, r.boss.core)
	}
	r.swing.struck = make([]bool, r.foes())

	ex, ey, _ := room.Find(content.GlyphExit)
	r.exit = physics.Box{X: float32(ex) * r.tile, Y: float32(ey-1) * r.tile, W: r.tile, H: 2 * r.tile}
	r.exitOpen = r.boss == nil
	r.vitals.floor = 0
	if r.saved != nil && stop.Kind == RoomStart {
		r.vitals.floor = 1
	}
	r.goals, r.lesson = nil, nil
	r.wave, r.waves, r.waveGap, r.nextWave = 0, nil, 0, -1
	if e := stop.Encounter; e != nil {
		r.waves, r.waveGap, r.exitOpen = e.Waves(), steps(e.WaveGap), false
		r.spawnX, r.spawnY = room.FindAll(content.GlyphSpawn)
	}

	sx, sy, _ := room.Find(content.GlyphStart)
	pw, ph := float32(c.Player.Width), float32(c.Player.Height)
	r.body = physics.NewBoxBody(float32(sx)*r.tile+(r.tile-pw)/2, float32(sy+1)*r.tile-ph, pw, ph)
	ctrl, err := platformer.NewController(physics.NewCharacterBody(r.body), r.movement)
	if err != nil {
		return err
	}
	r.ctrl = ctrl
	r.airJumps, r.climb, r.dropFrom, r.jumped = c.Player.AirJumps, -1, -1, false
	r.enterLevel(stop.Level)
	r.reflect()
	r.events = append(r.events, Event{Kind: EventEnter, Target: stop.Kind.String()})
	if newZone {
		r.zoneSteps = 0
		r.events = append(r.events, Event{Kind: EventZone, Target: c.Zones[stop.Zone].ID})
	}
	r.trailX = r.body.Bounds().X
	// A rest passage holds no fight for the relics that start one to fire at.
	r.enteredRoom(newZone, r.lvl == nil && stop.Kind != RoomPassage)
	if r.side == nil && r.at == r.setOut() {
		r.offerStartRelics()
	}
	switch stop.Kind {
	case RoomCamp:
		r.events = append(r.events, Event{Kind: EventHeal, Heal: r.vitals.heal(c.Economy.CampHeal)})
	case RoomShop:
		r.gainShell(len(r.build.all("shop_shell")))
		r.openShop()
	case RoomChest:
		r.reward(content.RewardsChest)
	case RoomEvent:
		r.openEvent()
	case RoomChallenge:
		r.startChallenge()
	}
	if stop.Encounter != nil {
		return r.sendWave()
	}
	return nil
}

// Step advances the run by one fixed step with in. A cleared or lost run no longer moves; during hit stop it holds still and keeps the presses for when it ends.
func (r *Run) Step(in Input) {
	r.steps++
	r.zoneSteps++
	r.events = r.events[:0]
	press := Input{
		Jump:   in.Jump && !r.held.Jump,
		Attack: in.Attack && !r.held.Attack,
		Dodge:  in.Dodge && !r.held.Dodge,
		Skill:  in.Skill && !r.held.Skill,
	}
	prev := r.held
	r.held = in
	if r.state != Playing {
		return
	}
	if r.choice != nil {
		r.stepChoice(in, prev, press)
		r.collectSignals()
		return
	}
	if r.shop != nil {
		r.stepShop(in, prev, press)
		r.collectSignals()
		return
	}
	press.Jump, press.Attack = press.Jump || r.buffered.Jump, press.Attack || r.buffered.Attack
	press.Dodge, press.Skill = press.Dodge || r.buffered.Dodge, press.Skill || r.buffered.Skill
	if r.freeze > 0 {
		r.freeze--
		r.buffered = press
		r.collectSignals()
		return
	}
	r.buffered = Input{}

	if r.hold > 0 {
		// Time stopped holds the hero where it stands; its cooldowns and the world run on.
		r.hold--
		r.events, _ = r.vitals.step(false, r.events)
		r.tickSkill()
		if r.sinceSkill >= 0 {
			r.sinceSkill++
		}
		r.stepBaskets()
	} else if r.grip != nil {
		// Held, the hero only struggles; its cooldowns run on.
		r.events, _ = r.vitals.step(false, r.events)
		r.tickSkill()
		if r.sinceSkill >= 0 {
			r.sinceSkill++
		}
		r.stepBaskets()
		r.stepGrip(press.Dodge)
	} else {
		r.control(in, press)
		r.stepStations(in, prev)
	}

	r.stepBlades()
	r.stepArrows()
	r.stepShockwaves()
	r.stepHook()
	r.stepAfterimages()
	r.stepTerrain()
	r.stepDummies()
	r.stepEnemies()
	r.stepBoss()
	r.stepDodgeEffects()
	r.stepStorms()
	r.stepFogs()
	r.freeze = r.strikeFoes()
	for _, a := range r.attacks {
		r.hurt(a)
	}
	r.attacks = r.attacks[:0]
	for _, e := range r.events {
		if e.Kind == EventDeath {
			r.killedBy = e.Source
		}
	}
	r.stepChallenge()
	r.stepLesson()
	r.stepWaves()
	r.stepLevel()
	r.collectSignals()
	switch {
	case r.vitals.health <= 0:
		r.end(Dead)
	case r.exitOpen && r.choice == nil && r.shop == nil && overlaps(r.body.Bounds(), r.exit):
		if r.side != nil {
			_ = r.enter(r.at + 1)
			r.collectSignals()
			return
		}
		if stop := r.route[r.at]; stop.Branch != nil && stop.BranchRank <= r.content.Zones[stop.Zone].Branches+r.ExtraBranches() {
			r.openFork(stop.Branch)
			return
		}
		if r.at+1 == len(r.route) {
			r.end(Cleared)
			return
		}
		// The content was checked when the run started, so entering a room cannot fail.
		_ = r.enter(r.at + 1)
		r.collectSignals()
	}
}

// dodgeReady reports whether a dodge pressed now would start: off cooldown, or else outside a dodge from one given back or, in the air, from a bounce or the extra air dodges.
func (r *Run) dodgeReady() bool {
	if r.vitals.dodgeReady() {
		return true
	}
	if r.vitals.invulnerableNow() {
		return false
	}
	return r.spareDodges > 0 || !r.body.Grounded && (r.airDodge || r.airLeft > 0)
}

// control moves, dodges and strikes the hero by in, whose new presses are press.
func (r *Run) control(in, press Input) {
	var dodged bool
	grounded := r.body.Grounded
	if grounded {
		r.airLeft, r.airJump, r.airDodge, r.airJumps = r.airDodges, false, false, r.content.Player.AirJumps
	}
	r.events, dodged = r.vitals.step(press.Dodge, r.events)
	if !dodged && press.Dodge && !r.vitals.invulnerableNow() {
		// A dodge on cooldown may still start from a dodge given back, or in the air from the extra air dodges.
		switch {
		case r.spareDodges > 0:
			r.spareDodges--
			dodged = true
		case !grounded && r.airDodge:
			r.airDodge = false
			dodged = true
		case !grounded && r.airLeft > 0:
			r.airLeft--
			dodged = true
		}
		if dodged {
			r.vitals.dodgeAge = 0
			r.events = append(r.events, Event{Kind: EventDodge})
		}
	}
	if dodged {
		r.swing.cancel()
		r.charging = -1
		r.lastMove = CopyDash
		r.startDash(in)
		r.dodged()
	}
	r.tickSkill()
	if r.sinceSkill >= 0 {
		r.sinceSkill++
	}
	r.stepCharge()
	if press.Skill {
		r.useSkill()
	}
	r.stepEchoes()
	r.stepSwing(press.Attack && r.hop < 0 && r.charging < 0 && !r.slamming && !(r.hook.live && r.hook.latched))

	move, jump := in.MoveX, press.Jump
	switch phase := r.swing.phase(&r.weapon); {
	case r.hop >= 0:
		// The hop holds its speed and ignores the stick and jump until it lands.
		move, jump = float32(r.hopDir)*r.weapon.row.SkillHopX/r.runSpeed, false
	case r.charging >= 0 || r.slamming || (r.hook.live && r.hook.latched):
		move, jump = 0, false
	case (phase == PhaseWindup || phase == PhaseActive) && r.body.Grounded && r.weapon.row.Attack != content.AttackArrow:
		// A strike in front roots the hero; arrows fly while it moves.
		move = 0
	}
	if r.climb >= 0 {
		move, jump = 0, false
	}
	if jump && r.body.Grounded && in.MoveY < -r.aimThreshold && r.onOneWay() {
		// Down and jump on a one-way floor drops through it.
		jump, r.dropFrom = false, r.body.Bounds().Bottom()
		r.body.OneWayDrop = true
		r.events = append(r.events, Event{Kind: EventDrop})
	}
	r.stepBaskets()
	fall, wasGrounded := r.body.VY, r.body.Grounded
	switch {
	case r.dash >= 0:
		r.stepDash()
	case r.hook.live && r.hook.latched:
		r.stepHookPull()
	case r.climb >= 0:
		r.stepClimb()
	default:
		if r.slamming {
			r.body.VY = r.maxFall
		}
		res := r.ctrl.Step(platformer.Input{Move: move, JumpPressed: jump, JumpHeld: in.Jump && r.hop < 0 && !r.slamming}, r.grid, nil, r.platforms, StepDuration)
		if res.Jump != platformer.JumpNone {
			r.jumped = true
		} else if jump && !wasGrounded && r.hop < 0 && !r.slamming {
			r.jumpInAir()
		}
		if g := r.glideSpeed(); g > 0 && in.Jump && !r.body.Grounded && r.hop < 0 && !r.slamming && r.body.VY > g {
			r.body.VY = g
		}
		if r.jumped && !r.body.Grounded && r.body.VY >= 0 && r.hop < 0 && !r.slamming {
			r.catchLedge(move)
		}
	}
	if r.dropFrom >= 0 && (r.body.Bounds().Bottom() > r.dropFrom+1 || r.body.VY < 0) {
		r.dropFrom, r.body.OneWayDrop = -1, false
	}
	if r.body.Grounded {
		r.jumped = false
	}
	if r.body.Grounded && !wasGrounded {
		r.airJumps = r.content.Player.AirJumps
		r.landed(fall)
	}
	if wasGrounded && !r.body.Grounded && r.body.VY < 0 && r.hop < 0 && r.dash < 0 {
		r.practise(content.GoalJump)
	}
	if r.body.Grounded && in.MoveX == 0 && abs(r.body.VX) < 1 {
		r.still++
	} else {
		r.still = 0
	}
	if r.slamming && r.body.Grounded {
		r.landSlam()
	}
	if r.hop >= 0 {
		if r.hop++; r.hop > 1 && r.body.Grounded {
			r.hop = -1
			if r.vaulting {
				r.landVault()
			}
		}
	}
	if r.hop < 0 && r.swing.age < 0 && r.charging < 0 && r.dash < 0 && !r.slamming && !(r.hook.live && r.hook.latched) {
		switch {
		case in.MoveX < -0.1:
			r.facing = -1
		case in.MoveX > 0.1:
			r.facing = 1
		}
	}
}

// jumpInAir jumps in the air on a press the controller left unused, from the hero's own air jumps and then one a kill gave back. The controller forgets the press, so landing soon after does not jump again.
func (r *Run) jumpInAir() {
	switch {
	case r.airJumps > 0:
		r.airJumps--
	case r.airJump:
		r.airJump = false
	default:
		return
	}
	// A higher jump raises the air jump alike.
	r.body.VY = -r.content.Player.AirJumpSpeed * r.movement.JumpSpeed / r.content.Movement.JumpSpeed
	r.ctrl.Reset()
	r.jumped = true
	r.events = append(r.events, Event{Kind: EventAirJump})
}

// catchLedge starts pulling the hero, falling from a jump, up onto a ledge in front of it, pushing toward it with move.
func (r *Run) catchLedge(move float32) {
	dir := 0
	switch {
	case move > 0.1:
		dir = 1
	case move < -0.1:
		dir = -1
	}
	b := r.body.Bounds()
	x, y, ok := r.content.Player.Ledge(r.grid, b, dir)
	if !ok {
		return
	}
	r.climb, r.climbFrom, r.climbTo = 0, [2]float32{b.X, b.Y}, [2]float32{x, y}
	r.body.VX, r.body.VY = 0, 0
	r.facing = dir
	r.events = append(r.events, Event{Kind: EventLedge})
}

// stepClimb carries the hero a step of its pull up: up its own column, then over onto the ledge, standing there when it ends.
func (r *Run) stepClimb() {
	n := max(1, steps(r.content.Player.LedgeClimb))
	r.climb++
	t := min(1, float32(r.climb)/float32(n))
	from, to := r.climbFrom, r.climbTo
	// The first part of the climb rises, the rest steps over.
	x, y := from[0], to[1]
	if rise := float32(0.6); t < rise {
		y = from[1] + (to[1]-from[1])*t/rise
	} else {
		x = from[0] + (to[0]-from[0])*(t-rise)/(1-rise)
	}
	b := r.body.Bounds()
	r.body.Translate(x-b.X, y-b.Y)
	r.body.VX, r.body.VY = 0, 0
	if t >= 1 {
		r.climb = -1
		r.ctrl.Reset()
		r.ctrl.Step(platformer.Input{}, r.grid, nil, r.platforms, StepDuration)
	}
}

// onOneWay reports whether the hero stands on one-way floor alone: a ledge or bridge, or a basket's.
func (r *Run) onOneWay() bool {
	if p := r.ctrl.Body.Riding; p != nil {
		return p.OneWay
	}
	return content.OnOneWay(r.grid, r.body.Bounds())
}

// startDash sets the dodge's dash off toward the stick held in in, or where the hero faces with the stick at rest; on the ground it does not dash down. A dash ends the skill's hop.
func (r *Run) startDash(in Input) {
	dx, dy := in.MoveX, -in.MoveY
	if r.body.Grounded {
		dy = min(dy, 0)
	}
	l := float32(math.Hypot(float64(dx), float64(dy)))
	if l == 0 {
		dx, dy, l = float32(r.facing), 0, 1
	}
	r.dash, r.dashX, r.dashY = 0, dx/l, dy/l
	r.climb = -1
	r.hop, r.vaulting, r.slamming, r.hook.live = -1, false, false, false
	if r.dashX != 0 {
		r.facing = sideOf(r.dashX)
	}
}

// stepDash carries the hero a step of its dash.
func (r *Run) stepDash() {
	n, _ := r.content.Player.Dash()
	if p := r.ctrl.Body.Riding; p != nil {
		// A dash along a basket's floor rides on with it.
		r.body.Translate(0, p.DeltaY)
	}
	r.content.Player.DashStep(r.ctrl.Body, r.grid, r.dashX, r.dashY, r.dash, r.runSpeed)
	if r.dash++; r.dash >= n {
		r.dash = -1
	}
}

// end ends the run as s, handing in the memories of the relics that bring more back, which even a death keeps. Parts are spent within a run, so what is left of them is lost.
func (r *Run) end(s State) {
	r.state = s
	if n := r.build.count("run_end_memories"); n > 0 {
		r.handed += n
		r.events = append(r.events, Event{Kind: EventMemory, Memories: n})
	}
	r.parts, r.partsExact = 0, 0
}

// strike queues a to land on the hero during the next step, after that step's dodge input; enemies strike through it.
func (r *Run) strike(a Attack) { r.attacks = append(r.attacks, a) }

// Events returns what happened during the last step. The slice is reused by the next step.
func (r *Run) Events() []Event { return r.events }

func overlaps(a, b physics.Box) bool {
	return a.X < b.Right() && b.X < a.Right() && a.Y < b.Bottom() && b.Y < a.Bottom()
}

// Hero returns what can be seen of the hero.
func (r *Run) Hero() Hero {
	h := Hero{
		Box: r.body.Bounds(), VX: r.body.VX, VY: r.body.VY, Grounded: r.body.Grounded, Facing: r.facing,
		Health: r.vitals.health, MaxHealth: r.vitals.maxHealth,
		Invulnerable: r.vitals.invulnerableNow(), DodgeReady: r.dodgeReady(), Dashing: r.dash >= 0, Recover: r.vitals.recoverLeft,
		Phase: r.swing.phase(&r.weapon), SkillReady: r.skillReady() && r.weapon.row.Skill != "" && r.charging < 0 && !r.slamming && !r.hook.live, SkillCharge: 1,
		Hopping: r.hop >= 0, Charging: r.charging >= 0, Slamming: r.slamming, Hooking: r.hook.live && r.hook.latched,
		Shells: r.shells,
	}
	if h.Phase != PhaseNone {
		h.Hit, h.SwingAge, h.Aim = r.swing.hit+1, r.swing.age, r.swing.aim
	}
	if h.Phase == PhaseActive && r.weapon.row.Attack != content.AttackArrow {
		h.Strike = r.hitbox()
	}
	if !r.skillReady() {
		h.SkillCharge = float32(r.skillAge) / float32(r.weapon.cooldown)
	}
	if g := r.grip; g != nil {
		h.Grabbed, h.Struggle, h.BreakFree = true, g.struggle, g.by.row.BreakFree
	}
	h.Held = r.hold > 0
	h.AirJumps, h.Climbing = r.airJumps, r.climb >= 0
	if r.airJump {
		h.AirJumps++
	}
	switch {
	case r.body.OnLeftWall:
		h.OnWall = -1
	case r.body.OnRightWall:
		h.OnWall = 1
	}
	return h
}

// Dummies returns what can be seen of the room's dummies. The slice is reused by the next call.
func (r *Run) Dummies() []Dummy {
	r.dummyViews = r.dummyViews[:0]
	for _, d := range r.dummies {
		r.dummyViews = append(r.dummyViews, d.view())
	}
	return r.dummyViews
}

// Enemies returns what can be seen of the room's enemies still standing. The slice is reused by the next call.
func (r *Run) Enemies() []Enemy {
	r.enemyViews = r.enemyViews[:0]
	for _, e := range r.enemies {
		if !e.dead {
			r.enemyViews = append(r.enemyViews, e.view())
		}
	}
	return r.enemyViews
}

// KilledBy returns the enemy and move whose hit ended the run, such as "sand_flea/leap", or "" while the hero lives.
func (r *Run) KilledBy() string { return r.killedBy }

// Parts returns the parts held to spend in shops, which the end of the run takes away.
func (r *Run) Parts() int { return r.parts }

// Signals returns the attack signals of every attacker winding up a strike. The slice is reused by the next step.
func (r *Run) Signals() []Signal { return r.signals }

// Blades returns the thrown blades in flight: the hero's and those of its afterimages. The slice is new on every call.
func (r *Run) Blades() []Blade {
	var out []Blade
	for i := range r.blades {
		b := &r.blades[i]
		out = append(out, Blade{Box: b.box(float32(r.weapon.row.SkillSize)), Returning: b.back, Age: b.age, Echo: b.echo})
	}
	return out
}

// Quicksand returns the quicksand that dodges have left in the room and the sand traps still buried.
func (r *Run) Quicksand() []physics.Box {
	var out []physics.Box
	for _, p := range r.pools {
		out = append(out, p.box)
	}
	return out
}

// Sandstorms returns the sandstorms skills left and the dust the hero trails, which slow the enemies in them.
func (r *Run) Sandstorms() []physics.Box {
	var out []physics.Box
	for _, s := range r.storms {
		out = append(out, s.box)
	}
	return out
}

// HitStop returns how many steps of hit stop remain.
func (r *Run) HitStop() int { return r.freeze }

// Weapon returns the weapon the hero holds.
func (r *Run) Weapon() *content.Weapon { return r.weapon.row }

// Content returns the content the run is built from.
func (r *Run) Content() *content.Content { return r.content }

// Echo returns the echo tier the run plays at, 0 for standard.
func (r *Run) Echo() int { return r.content.Echo.Tier }

// Room returns the room being played.
func (r *Run) Room() *content.Room { return r.room }

// Grid returns the room's collision tiles, for bots to probe.
func (r *Run) Grid() physics.TileGrid { return r.grid }

// Size returns the room's width and height in game points.
func (r *Run) Size() (w, h float32) { return float32(r.cols) * r.tile, float32(r.rows) * r.tile }

// Exit returns the box the hero must touch to leave the room, once ExitOpen.
func (r *Run) Exit() physics.Box { return r.exit }

// ExitOpen reports that touching the exit leaves the room: in a combat room once its last wave is beaten, in a boss room once its boss is, and always elsewhere.
func (r *Run) ExitOpen() bool { return r.exitOpen }

// Route returns the rooms of the run, in order. The slice is the run's own and must not be changed.
func (r *Run) Route() []Stop { return r.route }

// Location returns where on the route the hero is.
func (r *Run) Location() Location {
	s := r.currentStop()
	z := &r.content.Zones[s.Zone]
	loc := Location{Zone: s.Zone, ZoneID: z.ID, Room: r.at, Rooms: len(r.route), Kind: s.Kind, ZoneSteps: r.zoneSteps, Segment: -1}
	if r.lvl != nil {
		cx, cy := r.body.Bounds().Center()
		loc.Segment = r.lvl.lv.segmentAt(int(cx/r.tile), int(cy/r.tile))
	}
	return loc
}

// Zone returns the zone the hero is in.
func (r *Run) Zone() *content.Zone { return &r.content.Zones[r.currentStop().Zone] }

// Wave returns the wave of the room's encounter fighting or last beaten, counting from 1, and how many the room sends; both are 0 outside combat rooms.
func (r *Run) Wave() (wave, waves int) { return r.wave, len(r.waves) }

// State returns where the run stands.
func (r *Run) State() State { return r.state }

// Memories returns the memories the run carries, earned and not yet handed in, which a clear brings back and a death loses.
func (r *Run) Memories() int { return r.memories }

// Handed returns the memories the run has handed in to the memory keeper, which it keeps however it ends.
func (r *Run) Handed() int { return r.handed }

// Lost returns the memories a run loses when it ends without a clear, died or given up: those it still carries. A clear loses none.
func (r *Run) Lost() int {
	if r.state == Cleared {
		return 0
	}
	return r.memories
}

// Steps returns how many steps the run has played.
func (r *Run) Steps() int { return r.steps }
