// Package bots plays sim headless through the same input a player produces, for the playtest that checks the game's numbers.
package bots

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/game-sandial/content"
	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/replay"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/gamedebug"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

// The timers and series the adapter reports, which playtest files measure.
const (
	// TimerSurvival runs from the start until the hero dies; TimerRunLength until the run is cleared.
	TimerSurvival  = "survival"
	TimerRunLength = "run_length"
	// TimerBossFight runs from entering a boss room until its boss is beaten, the last a run beat; bossTimer times each boss on its own.
	TimerBossFight = "boss_fight"
	// EventBossReached and EventBossDeath mark a run entering a boss room and dying in one; the tag is the boss, or the move that killed.
	EventBossReached = "boss_reached"
	EventBossDeath   = "boss_death"
	// SeriesBossesReached and SeriesBossKills count the runs reaching each boss and those it killed, so each boss's kill share stands out.
	SeriesBossesReached = "bosses_reached"
	SeriesBossKills     = "boss_kills"
	// EventUpStrike and EventDownStrike are the hero starting an up or down strike; the tag is the weapon.
	EventUpStrike   = "up_strike"
	EventDownStrike = "down_strike"
	// SeriesAttacksByMove counts the attacks wound up at the hero by attacker and move; SeriesHitsByMove, SeriesDeathsByMove and SeriesDeathsByRoom count hits taken by enemy and move, and deaths by killer and by zone and room.
	SeriesAttacksByMove = "attacks_by_move"
	SeriesHitsByMove    = "hits_by_move"
	SeriesDeathsByMove  = "deaths_by_move"
	SeriesDeathsByRoom  = "deaths_by_room"
	// SeriesEndsByRoom counts where runs ended, by zone and room, so rooms where runs stall until they time out stand out.
	SeriesEndsByRoom = "ends_by_room"
	// SeriesTiers counts the set tiers runs switched on, by tag and pieces such as "sand/2".
	SeriesTiers = "tiers"
	// SeriesShopIncome is the parts earned on the way to each shop since the one before, and SeriesShopSpent the parts spent in it, by zone and the shop's place among the zone's, such as "coast shop 1".
	SeriesShopIncome = "shop_income"
	SeriesShopSpent  = "shop_spent"
	// SeriesWeapons counts the weapons runs swapped to, and SeriesDefeatsByWeapon the enemies beaten by the weapon held, so each weapon's share of the fighting stands out.
	SeriesWeapons         = "weapons"
	SeriesDefeatsByWeapon = "defeats_by_weapon"
	// The series by weapon held tell each weapon's play apart in runs that swap: the runs ending and clearing with it, the time it was held, the hits taken while holding it, and the damage it dealt. Rates per minute divide by the time held.
	SeriesEndsByWeapon     = "ends_by_weapon"
	SeriesClearsByWeapon   = "clears_by_weapon"
	SeriesTimeByWeapon     = "time_by_weapon"
	SeriesMoveHitsByWeapon = "move_hits_by_weapon"
	SeriesDamageByWeapon   = "damage_by_weapon"
	// CounterPartsEarned and CounterPartsSpent count the parts a run earned and spent.
	CounterPartsEarned = "parts_earned"
	CounterPartsSpent  = "parts_spent"
	// SeriesRelicsByZone counts the relics a run took in each zone, and SeriesTierZones the runs that first filled a set tier of any tag in each zone, by pieces and zone such as "4 in coast".
	SeriesRelicsByZone = "relics_by_zone"
	SeriesTierZones    = "tier_zones"
	// CounterWeaponChances counts the chances a run had to swap its weapon.
	CounterWeaponChances = "weapon_chances"
	// SeriesZonesReached counts the runs reaching each zone, and SeriesZoneTime the seconds runs spent in each zone they reached, until they left it or ended in it, so each zone's length stands against its targetTime.
	SeriesZonesReached = "zones_reached"
	SeriesZoneTime     = "zone_time"
	// TimerEliteFight runs from entering an elite room, or an elite group of a level waking, until its enemies are beaten.
	TimerEliteFight = "elite_fight"
	// CounterTutorial is 1 for a run that opened with the tutorial rooms and got through them, and 0 otherwise.
	CounterTutorial = "tutorial_passed"
	// CounterMemories counts the memories a run earned, CounterMemoriesLost those it carried when it died or timed out, CounterHandIns its hand-ins at the memory keeper, CounterPassages the rest passages it entered and CounterPassageMemories the memories it handed in there.
	CounterMemories        = "memories"
	CounterMemoriesLost    = "memories_lost"
	CounterHandIns         = "hand_ins"
	CounterPassages        = "passages"
	CounterPassageMemories = "passage_memories"
	// CounterUnlocks is how many unlocks the profile the file's runs build up holds after the run.
	CounterUnlocks = "unlocks"
	// CounterCodex is how many codex entries the file's runs have filled in by the run, and CounterUntippedDeath 1 for a run lost to a move the death review has no tip for.
	CounterCodex         = "codex"
	CounterUntippedDeath = "untipped_death"
	// SeriesRelics counts the relics runs took, by id, and EventMergeRelic marks a run taking a merge relic; the tag is its id.
	SeriesRelics    = "relics"
	EventMergeRelic = "merge_relic"
	// EventStall marks a run still going on its last step, which the playtest ends as a timeout; the tag is its room, layout and the enemies still standing there, so a stall can be told from a slow clear. SeriesStallsByRoom counts those runs by zone and room.
	EventStall         = "stall"
	SeriesStallsByRoom = "stalls_by_room"
	// The tallies record a number for the runs of one outcome only: the relics, parts earned, parts spent per shop visited and memories of a cleared run, and the memories of a run lost in zones 2 to 3. The playtest tool averages a counter over every run but a timer over the runs that record it, so each tally is a timer whose seconds are its number.
	TallyClearRelics     = "clear_relics"
	TallyClearParts      = "clear_parts"
	TallyClearShopSpend  = "clear_shop_spend"
	TallyClearMemories   = "clear_memories"
	TallyLostMidMemories = "lost_mid_memories"
	// TallyUnlockRuns is the runs a profile took to hold every unlock, recorded on the run that completed it.
	TallyUnlockRuns = "unlock_runs"
	// TallyClearZoneTime is the tally of the seconds a cleared run spent in each zone, its rest passage aside as design.md times zones, as zoneTally names it, so deaths cutting zones short do not hide their length.
	TallyClearZoneTime = "clear_zone_time_"
	// TallyEchoClear is the tally of each echo tier's clear rate: 100 for a run of the tier that cleared and 0 for one that did not, as echoTally names it.
	TallyEchoClear = "clear_rate_echo_"
	// TallyBossKill is the tally of each boss's kill share at each echo tier: 0 for a run of the tier reaching the boss and 100 for one it killed, as killTally names it, so a tier's new boss moves show against the tier before.
	TallyBossKill = "boss_kill_share_echo_"
	// SeriesSideRooms counts side-branch rooms entered, or the places at the end of a level's side paths used, per run by type (chest, event, challenge, timed_door), and CounterSide* count each type for top-level playtest metrics, a timed door as a challenge.
	SeriesSideRooms      = "side_rooms"
	CounterSideChest     = "side_chest"
	CounterSideEvent     = "side_event"
	CounterSideChallenge = "side_challenge"
)

// The bot param unlocks sets what every run of a file has unlocked: unlocksFresh, a fresh profile's knife, starting relics and first events, by default, or unlocksAll, everything.
const (
	paramUnlocks = "unlocks"
	unlocksFresh = "fresh"
	unlocksAll   = "all"
)

// The bot param echo sets the echo tier the runs of a file play at: a tier from 0, standard, to the top of difficulty.yaml, standard by default, or echoAll, every tier in turn by seed, so one report holds each tier's clear rate.
const (
	paramEcho = "echo"
	echoAll   = "all"
)

// paramTutorial set to true opens every run of a file with the tutorial rooms, as a player's first run is.
const paramTutorial = "tutorial"

// paramWeapon names the weapon every run of a file sets out with, which the bot keeps all run: the weapon start option and the weapon's unlock join the unlocks the unlocks param sets. Without it runs set out with the knife.
const paramWeapon = "weapon"

// unlocksOf returns the unlocks cfg's bot params set for the content c.
func unlocksOf(c *content.Content, cfg *playtest.Config) (sim.Unlocks, error) {
	u := sim.Unlocks{All: cfg.Bot.Params[paramUnlocks] == unlocksAll, Tutorial: cfg.Bot.Params[paramTutorial] == true}
	id, _ := cfg.Bot.Params[paramWeapon].(string)
	if id == "" || id == c.Player.StartWeapon {
		return u, nil
	}
	for i := range c.Unlocks {
		row := &c.Unlocks[i]
		switch {
		case row.Kind == content.UnlockStart && row.Start == content.StartWeapon:
			u.Start = append(u.Start, row.ID)
		case row.Kind == content.UnlockWeapon && row.Weapon == id:
			u.Weapon = id
		default:
			continue
		}
		if !u.All && !row.Held() {
			u.IDs = append(u.IDs, row.ID)
		}
	}
	if u.Weapon == "" || len(u.Start) == 0 {
		return u, fmt.Errorf("bots: %s param %s: no weapon unlock %q or no weapon start option", Profile, paramWeapon, id)
	}
	return u, nil
}

// echoOf returns the echo tier cfg's bot param sets for the run of seed.
func echoOf(c *content.Content, cfg *playtest.Config, seed uint64) int {
	v := cfg.Bot.Params[paramEcho]
	if v == echoAll {
		return int(seed % uint64(c.MaxEcho()+1))
	}
	n, _ := number(v)
	return int(n)
}

// echoTally names the tally of echo tier n's clear rate, such as clear_rate_echo_3; standard is tier 0.
func echoTally(n int) string { return fmt.Sprintf("%s%d", TallyEchoClear, n) }

// zoneTally names the tally of a cleared run's time in zone id, such as clear_zone_time_coast.
func zoneTally(id string) string { return TallyClearZoneTime + id }

// SimFor returns the playtest.SimFactory of cfg: NewSim, with the unlocks, start weapon and echo tier its bot's params set, and a profile its runs build up in seed order.
func SimFor(cfg *playtest.Config) playtest.SimFactory {
	c := content.Default()
	u, err := unlocksOf(c, cfg)
	t := &ledger{content: c, runs: len(cfg.Runs.ResolveSeeds())}
	return func(seed uint64, src replay.ActionSource, metrics *playtest.Collector) (playtest.Sim, error) {
		if err != nil {
			return playtest.Sim{}, err
		}
		u := u
		u.Echo = echoOf(c, cfg, seed)
		return newSim(c, seed, src, metrics, u, cfg.Runs.MaxSteps(), t)
	}
}

// killTally names the tally of boss id's kill share at echo tier n, such as boss_kill_share_echo_6_surveyor.
func killTally(n int, id string) string { return fmt.Sprintf("%s%d_%s", TallyBossKill, n, id) }

// recordTally records v for the run as the timer name, whose seconds are v.
func recordTally(metrics *playtest.Collector, name string, v float64) {
	metrics.RecordTimer(name, time.Duration(v*float64(time.Second)))
}

// bossTimer names the timer of the fight with boss id, such as boss_fight_surveyor.
func bossTimer(id string) string { return TimerBossFight + "_" + id }

// tierTimer names the timer of when a run first filled a set tier of pieces, whichever tag it was: tier_2, tier_4 or tier_6.
func tierTimer(pieces string) string { return "tier_" + pieces }

// NewSim is the playtest.SimFactory for the playtest files that keep the starting relic pool: one run of the embedded content along the route of seed, played by the bot through src, reporting to metrics.
func NewSim(seed uint64, src replay.ActionSource, metrics *playtest.Collector) (playtest.Sim, error) {
	return newSim(content.Default(), seed, src, metrics, sim.Unlocks{}, 0, nil)
}

// newSim is NewSim for the content c and the unlocks u, reporting where a run stalls when it is still going after maxSteps, or never when maxSteps is 0, and adding what the run brings back to t unless it is nil. It measures the run from its first room past the warm-up or the tutorial, so the time a player chooses to practise leaves the report as it was.
func newSim(c *content.Content, seed uint64, src replay.ActionSource, metrics *playtest.Collector, u sim.Unlocks, maxSteps int, t *ledger) (playtest.Sim, error) {
	run, err := sim.StartWith(c, seed, u)
	if err != nil {
		return playtest.Sim{}, err
	}
	eyes := &observer{run: run}
	stats := &gamedebug.FrameStats{}
	started := false
	metrics.ConfigureSeries(SeriesAttacksByMove, "Attacks by enemy move", "attacks", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesHitsByMove, "Hits taken by enemy move", "hits", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesDeathsByMove, "Deaths by enemy move", "deaths", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesDeathsByRoom, "Deaths by zone and room", "deaths", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesEndsByRoom, "Run ends by zone and room", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesTiers, "Set tiers switched on by tag", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesShopIncome, "Parts earned on the way to each shop", "parts", playtest.AggMean, nil)
	metrics.ConfigureSeries(SeriesShopSpent, "Parts spent in each shop", "parts", playtest.AggMean, nil)
	metrics.ConfigureSeries(SeriesRelicsByZone, "Relics taken in each zone", "relics", playtest.AggMean, nil)
	metrics.ConfigureSeries(SeriesRelics, "Runs taking each relic", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesTierZones, "Runs filling a set tier first in each zone", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesWeapons, "Weapons swapped to", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesDefeatsByWeapon, "Enemies beaten by weapon held", "enemies", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesEndsByWeapon, "Runs ending by weapon held", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesClearsByWeapon, "Clears by weapon held", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesTimeByWeapon, "Time holding each weapon", "min", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesMoveHitsByWeapon, "Move hits taken by weapon held", "hits", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesDamageByWeapon, "Damage dealt by weapon held", "damage", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesZonesReached, "Runs reaching each zone", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesZoneTime, "Time spent in each zone reached", "s", playtest.AggMean, nil)
	metrics.ConfigureSeries(SeriesBossesReached, "Runs reaching each boss", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesBossKills, "Runs killed by each boss", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesStallsByRoom, "Runs timing out by zone and room", "runs", playtest.AggSum, nil)
	metrics.ConfigureSeries(SeriesSideRooms, "Side rooms entered by type", "rooms", playtest.AggMean, nil)
	metrics.Count(CounterWeaponChances, 0)
	metrics.Count(CounterMemories, 0)
	metrics.Count(CounterMemoriesLost, 0)
	metrics.Count(CounterHandIns, 0)
	metrics.Count(CounterPassages, 0)
	metrics.Count(CounterPassageMemories, 0)
	metrics.Count(CounterTutorial, 0)
	metrics.Count(CounterSideChest, 0)
	metrics.Count(CounterSideEvent, 0)
	metrics.Count(CounterSideChallenge, 0)
	judge := newJudge(metrics)
	judge.weapons = holdsWeapons(c, u)
	// earned is the parts earned since the last shop, shop the shop the hero is in or "", and shops how many shops each zone has opened.
	earned, shop, shops := 0, "", map[string]int{}
	// offered is that the choice or shop on screen has counted as a weapon swap chance.
	offered := false
	// at is the room the run is in, zoneAt its zone and since the elapsed time it entered it, and origin the elapsed time the run left the practice rooms, which the report measures from.
	var at, zoneAt string
	var since, origin time.Duration
	// passage is the elapsed time the run entered the rest passage of the zone it is in, or 0, and zoneSecs the seconds it spent in each zone it left, passages aside, which a clear reports.
	var passage time.Duration
	zoneSecs := map[string]float64{}
	leave := func() {
		until := metrics.Elapsed()
		if passage > since {
			until = passage
		}
		zoneSecs[zoneAt] = (until - since).Seconds()
		passage = 0
	}
	begin := func() {
		started = true
		origin, since = metrics.Elapsed(), metrics.Elapsed()
		metrics.StartTimer(TimerSurvival)
		metrics.StartTimer(TimerRunLength)
		at, zoneAt = place(run.Location()), run.Location().ZoneID
		metrics.SetSeries(SeriesEndsByRoom, at, 1)
		metrics.AddSeries(SeriesZonesReached, zoneAt, 1)
		if run.Tutorial() {
			metrics.Count(CounterTutorial, 1)
		}
	}

	// held counts the steps the run has held each weapon, which the time series takes as it ends.
	held := map[string]int{}
	order := []string{}
	end := func(cleared bool) {
		w := run.Weapon().ID
		metrics.SetSeries(SeriesEndsByWeapon, w, 1)
		if cleared {
			metrics.SetSeries(SeriesClearsByWeapon, w, 1)
		}
		for _, id := range order {
			metrics.SetSeries(SeriesTimeByWeapon, id, float64(held[id])/sim.StepRate/60)
		}
	}

	step := func(time.Duration) {
		src.Step()
		wasGrounded := run.Hero().Grounded
		run.Step(sim.ReadInput(src))
		for _, e := range run.Events() {
			if e.Kind == sim.EventStation && e.Target == sim.StationKeeper {
				metrics.Count(CounterHandIns, 1)
				t.handIn(run)
			}
		}
		if !started && run.Practising() {
			if maxSteps > 0 && metrics.Step() == maxSteps-1 {
				h := run.Hero()
				x, y := h.Box.Center()
				metrics.Event(EventStall, float64(x), float64(y), stall(run))
				metrics.AddSeries(SeriesStallsByRoom, place(run.Location()), 1)
			}
			return
		}
		if !started {
			begin()
		}
		if w := run.Weapon().ID; held[w] == 0 {
			order = append(order, w)
		}
		held[run.Weapon().ID]++
		if h := run.Hero(); wasGrounded && !h.Grounded && h.VY < 0 {
			x, y := h.Box.Center()
			metrics.Event("jump", float64(x), float64(y), "")
		}
		h := run.Hero()
		x, y := h.Box.Center()
		if h.Phase != sim.PhaseNone && h.SwingAge == 0 && h.Aim != sim.AimAhead {
			name := EventUpStrike
			if h.Aim == sim.AimDown {
				name = EventDownStrike
			}
			metrics.Event(name, float64(x), float64(y), run.Weapon().ID)
		}
		if now := place(run.Location()); now != at {
			metrics.SetSeries(SeriesEndsByRoom, at, 0)
			metrics.SetSeries(SeriesEndsByRoom, now, 1)
			at = now
			judge.entered(run.Location().Zone)
		}
		level := run.Location().Kind == sim.RoomLevel
		for _, e := range run.Events() {
			tag := e.Source
			if e.Target != "" {
				tag = e.Target
			}
			metrics.Event(e.Kind.String(), float64(x), float64(y), tag)
			// A boss room without its boss yet is a placeholder, which neither counts as reaching a boss nor times a fight.
			_, fighting := run.Boss()
			boss := run.Location().Kind == sim.RoomBoss && fighting
			elite := run.Location().Kind == sim.RoomElite
			switch {
			case e.Kind == sim.EventZone:
				metrics.SetSeries(SeriesZoneTime, zoneAt, (metrics.Elapsed() - since).Seconds())
				leave()
				zoneAt, since = e.Target, metrics.Elapsed()
				metrics.AddSeries(SeriesZonesReached, e.Target, 1)
			case e.Kind == sim.EventMemory:
				metrics.Count(CounterMemories, float64(e.Memories))
			case e.Kind == sim.EventEnter && e.Target == sim.RoomPassage.String():
				metrics.Count(CounterPassages, 1)
				passage = metrics.Elapsed()
			case e.Kind == sim.EventHandIn && run.Location().Kind == sim.RoomPassage:
				metrics.Count(CounterPassageMemories, float64(e.Memories))
			case e.Kind == sim.EventEnter && (e.Target == sim.RoomChest.String() || e.Target == sim.RoomEvent.String() || e.Target == sim.RoomChallenge.String()):
				metrics.AddSeries(SeriesSideRooms, e.Target, 1)
				metrics.Count("side_"+e.Target, 1)
			case e.Kind == sim.EventPlace && (e.Target == sim.PlaceChest.String() || e.Target == sim.PlaceEvent.String() || e.Target == sim.PlaceTimedDoor.String()):
				metrics.AddSeries(SeriesSideRooms, e.Target, 1)
				side := e.Target
				if side == sim.PlaceTimedDoor.String() {
					side = sim.RoomChallenge.String()
				}
				metrics.Count("side_"+side, 1)
			case level && e.Kind == sim.EventWake && e.Source == sim.SourceElite:
				metrics.StartTimer(TimerEliteFight)
			case level && e.Kind == sim.EventClear && e.Source == sim.SourceElite:
				metrics.StopTimer(TimerEliteFight)
			case e.Kind == sim.EventEnter && elite:
				metrics.StartTimer(TimerEliteFight)
			case e.Kind == sim.EventClear && elite:
				metrics.StopTimer(TimerEliteFight)
			case e.Kind == sim.EventEnter && boss:
				metrics.StartTimer(TimerBossFight)
				metrics.StartTimer(bossTimer(run.Zone().Boss))
				metrics.Event(EventBossReached, float64(x), float64(y), run.Zone().Boss)
				metrics.AddSeries(SeriesBossesReached, run.Zone().Boss, 1)
				recordTally(metrics, killTally(run.Echo(), run.Zone().Boss), 0)
			case e.Kind == sim.EventClear && boss:
				metrics.StopTimer(TimerBossFight)
				metrics.StopTimer(bossTimer(run.Zone().Boss))
			case e.Kind == sim.EventHurt && e.Source != "":
				metrics.AddSeries(SeriesHitsByMove, e.Source, 1)
				metrics.AddSeries(SeriesMoveHitsByWeapon, run.Weapon().ID, 1)
			case e.Kind == sim.EventHit:
				metrics.AddSeries(SeriesDamageByWeapon, run.Weapon().ID, float64(e.Damage))
			case e.Kind == sim.EventDefeat || e.Kind == sim.EventParts:
				earned += e.Parts
				metrics.Count(CounterPartsEarned, float64(e.Parts))
				if e.Kind == sim.EventDefeat {
					metrics.AddSeries(SeriesDefeatsByWeapon, run.Weapon().ID, 1)
				}
			case e.Kind == sim.EventWeapon:
				metrics.AddSeries(SeriesWeapons, e.Target, 1)
			case e.Kind == sim.EventShop:
				l := run.Location()
				shops[l.ZoneID]++
				shop = fmt.Sprintf("%s shop %d", l.ZoneID, shops[l.ZoneID])
				metrics.SetSeries(SeriesShopIncome, shop, float64(earned))
				metrics.SetSeries(SeriesShopSpent, shop, 0)
				earned = 0
			case e.Kind == sim.EventBuy || e.Kind == sim.EventReroll:
				metrics.AddSeries(SeriesShopSpent, shop, float64(e.Parts))
				metrics.Count(CounterPartsSpent, float64(e.Parts))
			case e.Kind == sim.EventRelic:
				judge.relics++
				metrics.AddSeries(SeriesRelicsByZone, run.Location().ZoneID, 1)
				metrics.SetSeries(SeriesRelics, e.Target, 1)
				if rel := c.Relic(e.Target); rel != nil && rel.Kind == content.MergeTags {
					metrics.Event(EventMergeRelic, float64(x), float64(y), e.Target)
				}
			case e.Kind == sim.EventTier:
				metrics.AddSeries(SeriesTiers, e.Target, 1)
				pieces := e.Target[strings.LastIndexByte(e.Target, '/')+1:]
				name := tierTimer(pieces)
				if _, done := metrics.Timer(name); !done {
					metrics.RecordTimer(name, metrics.Elapsed()-origin)
					metrics.AddSeries(SeriesTierZones, pieces+" in "+run.Location().ZoneID, 1)
				}
				judge.tier(pieces)
			}
		}
		ch, choosing := run.Choice()
		sh, shopping := run.Shop()
		switch {
		case !choosing && !shopping:
			offered = false
		case !offered && (slices.ContainsFunc(ch.Options, func(o sim.Option) bool {
			return o.Weapon != nil || (o.Kind == sim.OptionEvent && o.WeaponOffer && !o.Disabled)
		}) ||
			slices.ContainsFunc(sh.Shelves, func(s sim.Shelf) bool { return s.Weapon != nil && !s.Sold })):
			// A choice or a shop visit offering a weapon is one chance to swap, however often its shelves reroll.
			offered = true
			metrics.Count(CounterWeaponChances, 1)
		}
		for _, sg := range run.Signals() {
			if sg.Age == 0 {
				metrics.AddSeries(SeriesAttacksByMove, sg.Source, 1)
				metrics.Event("windup", float64(x), float64(y), sg.Source)
			}
		}
		// A fixed frame-time readout keeps repeated headless runs byte-identical.
		stats.Record(2400*time.Microsecond, 1800*time.Microsecond, 600*time.Microsecond)
		switch run.State() {
		case sim.Cleared:
			end(true)
			metrics.SetSeries(SeriesZoneTime, zoneAt, (metrics.Elapsed() - since).Seconds())
			leave()
			for z, secs := range zoneSecs {
				recordTally(metrics, zoneTally(z), secs)
			}
			t.record(run, judge)
			judge.end()
			visited := 0
			for _, n := range shops {
				visited += n
			}
			recordTally(metrics, TallyClearRelics, float64(judge.relics))
			recordTally(metrics, TallyClearParts, metrics.Counter(CounterPartsEarned))
			if visited > 0 {
				recordTally(metrics, TallyClearShopSpend, metrics.Counter(CounterPartsSpent)/float64(visited))
			}
			recordTally(metrics, TallyClearMemories, metrics.Counter(CounterMemories))
			recordTally(metrics, echoTally(run.Echo()), 100)
			metrics.StopTimer(TimerRunLength)
			metrics.Finish()
		case sim.Dead:
			end(false)
			metrics.SetSeries(SeriesZoneTime, zoneAt, (metrics.Elapsed() - since).Seconds())
			metrics.Count(CounterMemoriesLost, float64(run.Lost()))
			t.record(run, judge)
			recordTally(metrics, echoTally(run.Echo()), 0)
			if z := run.Location().Zone; z == 1 || z == 2 {
				recordTally(metrics, TallyLostMidMemories, metrics.Counter(CounterMemories))
			}
			metrics.StopTimer(TimerSurvival)
			room := place(run.Location())
			metrics.AddSeries(SeriesDeathsByMove, run.KilledBy(), 1)
			if run.Content().Move(run.KilledBy()) == nil {
				metrics.Count(CounterUntippedDeath, 1)
			}
			metrics.AddSeries(SeriesDeathsByRoom, room, 1)
			if run.Location().Kind == sim.RoomBoss {
				metrics.Event(EventBossDeath, float64(x), float64(y), run.KilledBy())
				metrics.AddSeries(SeriesBossKills, run.Zone().Boss, 1)
				recordTally(metrics, killTally(run.Echo(), run.Zone().Boss), 100)
			}
			metrics.Fail("killed by " + run.KilledBy() + " in " + room)
		}
		if !metrics.Done() && maxSteps > 0 && metrics.Step() == maxSteps-1 {
			metrics.Event(EventStall, float64(x), float64(y), stall(run))
			metrics.AddSeries(SeriesStallsByRoom, place(run.Location()), 1)
			end(false)
			metrics.Count(CounterMemoriesLost, float64(run.Lost()))
			t.record(run, judge)
			recordTally(metrics, echoTally(run.Echo()), 0)
		}
	}
	return playtest.Sim{Step: step, Observe: func() any { return eyes.observe() }, FrameStats: stats}, nil
}

// stall describes where run is stuck: its room and layout, whether the exit is open, and each enemy still standing with where it stands, such as "canyon/5 combat canyon_square: scavenger at 1830,700".
func stall(run *sim.Run) string {
	l := run.Location()
	var b strings.Builder
	b.WriteString(place(l))
	if l.Kind == sim.RoomChallenge && run.Route()[l.Room].Branch != nil && run.Route()[l.Room].Branch.Encounter != nil {
		b.WriteString(" " + run.Route()[l.Room].Branch.Encounter.Layout)
	} else if s := run.Route()[l.Room]; s.Encounter != nil {
		b.WriteString(" " + s.Encounter.Layout)
	} else if lv := run.Level(); lv != nil && l.Segment >= 0 {
		b.WriteString(" " + lv.Segments[l.Segment].Chunk)
	}
	if run.ExitOpen() {
		b.WriteString(", exit open")
	}
	b.WriteString(":")
	for i, e := range run.Enemies() {
		if i > 0 {
			b.WriteString(",")
		}
		cx, cy := e.Box.Center()
		fmt.Fprintf(&b, " %s at %.0f,%.0f", e.ID, cx, cy)
		for _, f := range []struct {
			on   bool
			name string
		}{{e.Hidden, "hidden"}, {e.Aloft, "aloft"}, {e.Reflected, "reflected"}, {e.Still, "still"}, {e.Boss, "boss"}} {
			if f.on {
				b.WriteString(" " + f.name)
			}
		}
	}
	if len(run.Enemies()) == 0 {
		b.WriteString(" none")
	}
	return b.String()
}

// place names a zone and room of the route, such as "coast/3 combat" for the third room after the start, and the segment of a level, such as "coast/1 level 4".
func place(l sim.Location) string {
	if l.Kind == sim.RoomLevel {
		return fmt.Sprintf("%s/%d %s %d", l.ZoneID, l.Room, l.Kind, l.Segment)
	}
	return fmt.Sprintf("%s/%d %s", l.ZoneID, l.Room, l.Kind)
}
