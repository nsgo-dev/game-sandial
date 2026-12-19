package content

import (
	"bytes"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/nsgo-game/pkg/datatable"
	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
)

func TestDefaultContentLoads(t *testing.T) {
	c := Default()
	if c.Room == nil || c.Player.Width == 0 || c.Movement.RunSpeed == 0 || c.RewardLibrary == nil {
		t.Fatalf("Default() = %+v, want every table loaded", c)
	}
	// design.md's first release: six weapons, sixty relics, twenty-one enemies and the canopy's claw besides the center's enhanced ones, five zones and their five bosses.
	if len(c.Weapons) != 6 || len(c.Relics) != 60 || c.baseEnemies != 22 || len(c.Zones) != 5 || len(c.Bosses) != 5 {
		t.Errorf("%d weapons, %d relics, %d enemies, %d zones; want 6, 60, 22 and 5", len(c.Weapons), len(c.Relics), c.baseEnemies, len(c.Zones))
	}
	initial := 0
	for _, r := range c.Relics {
		if r.Initial {
			initial++
		}
	}
	if initial != 30 {
		t.Errorf("%d initial relics, want design.md's 30", initial)
	}
}

// TestTheDefaultContentPassesTheReachChecks is where the reach checks Load leaves out refuse a room or chunk the hero cannot get around.
func TestTheDefaultContentPassesTheReachChecks(t *testing.T) {
	if err := Check(data.FS); err != nil {
		t.Fatal(err)
	}
}

// TestTheCenterSendsEveryEarlierEnemyEnhanced checks design.md's continent center: the regular enemies of the earlier zones, each enhanced, with the time-stalled figure and the gatekeeper.
func TestTheCenterSendsEveryEarlierEnemyEnhanced(t *testing.T) {
	c := Default()
	center := c.Zone("center")
	for _, z := range c.Zones {
		if z.ID == center.ID {
			continue
		}
		for _, id := range z.Enemies {
			if !slices.Contains(center.Enemies, id+EnhancedSuffix) {
				t.Errorf("the center does not send %s enhanced", id)
			}
		}
	}
	for _, id := range center.Enemies {
		e := c.Enemy(id)
		if !e.Enhanced {
			if e.Behavior != BehaviorStalled {
				t.Errorf("the center sends %s, neither enhanced nor a time-stalled figure", id)
			}
			continue
		}
		base := c.Enemy(strings.TrimSuffix(id, EnhancedSuffix))
		if e.Health <= base.Health || e.Damage <= base.Damage || e.Windup != base.Windup {
			t.Errorf("%s has health %d, damage %d and windup %v over %d, %d and %v; want more health and damage and the same windup", id, e.Health, e.Damage, e.Windup, base.Health, base.Damage, base.Windup)
		}
	}
	if !slices.Equal(center.Elites, []string{"gatekeeper"}) || c.Enemy("gatekeeper").Behavior != BehaviorCopy || center.EliteRooms != 2 {
		t.Errorf("the center's elites are %v over %d rooms, want the copying gatekeeper over 2", center.Elites, center.EliteRooms)
	}
}

func TestEveryTableInDataIsLoaded(t *testing.T) {
	loaded := []string{RoomFile, PlayerFile, WeaponsFile, EnemiesFile, EnhancedFile, RelicsFile, TagsFile, SetsFile, EconomyFile, ZonesFile, RewardsFile, DummiesFile, EncountersFile, StatusesFile, BossesFile, PalettesFile, TerrainFile, EventsFile, UnlocksFile, DifficultyFile, LessonsFile, PassagesFile, MovesFile, CameraFile, FeedbackFile, "touch.yaml", "touch.wide.yaml", "animations.yaml", "scenes.yaml"}
	files, err := fs.Glob(data.FS, "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.Contains(strings.Join(loaded, " "), f) {
			t.Errorf("data/%s is embedded but nothing loads it", f)
		}
	}
}

func TestRoomFileIsCanonical(t *testing.T) {
	raw, err := fs.ReadFile(data.FS, RoomFile)
	if err != nil {
		t.Fatal(err)
	}
	got, err := EncodeRoom(Default().Room)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, got) {
		t.Errorf("data/%s is not canonical; want:\n%s", RoomFile, got)
	}
}

func TestRewardChancesFollowTheDesign(t *testing.T) {
	lib := Default().RewardLibrary
	for _, tc := range []struct {
		table string
		want  []float64
	}{
		{RewardsCombat, []float64{0.35, 0.65}},
		{RewardsChest, []float64{0.8, 0.2}},
	} {
		if got := lib.Chances(tc.table); fmt.Sprint(got) != fmt.Sprint(tc.want) {
			t.Errorf("chances of %s = %v, want %v", tc.table, got, tc.want)
		}
	}
}

// edit is one bad change to a table, and where the error must point.
type edit struct {
	name      string
	file      string
	old, new  string
	field     string
	wantInErr string
	// errFile is the file the error names when it is not the edited one.
	errFile string
}

// TestLoadRefusesBadEdits makes one bad edit at a time to the embedded tables and checks that Load refuses it with an error naming the file, the line of the row, the field and the problem.
func TestLoadRefusesBadEdits(t *testing.T) {
	for _, tc := range []edit{
		{"a tag with seven commons", RelicsFile, "    rarity: rare\n    tags: [sand]\n    effect: slow_stacks", "    rarity: common\n    tags: [sand]\n    effect: slow_stacks", "rows[6].rarity", "more than 6 common", ""},
		{"a tag with one rare", RelicsFile, "    rarity: rare\n    tags: [rust]\n    effect: rust_cap", "    rarity: common\n    tags: [rust]\n    effect: rust_cap", "rows[14].rarity", "more than 6 common", ""},
		{"a common cross-tag relic", RelicsFile, "    rarity: common\n    tags: [wind]\n    effect: move_speed", "    rarity: common\n    tags: [wind, salt]\n    effect: move_speed", "rows[21].rarity", "cross-tag relic is common", ""},
		{"a tag missing a common", RelicsFile, "  - id: swift_sash\n    name: 疾行带\n    rarity: common\n    tags: [wind]\n    effect: move_speed\n    amount: 0.1\n    text: 移动速度 +{amount}\n", "", "rows[2].id", "wind has 5 commons and 2 rares", TagsFile},
		{"a cross-tag relic with three tags", RelicsFile, "tags: [sand, rust]", "tags: [sand, rust, wind]", "rows[48].tags", "3 tags", ""},
		{"a cross-tag relic naming one tag twice", RelicsFile, "tags: [wind, rust]", "tags: [wind, wind]", "rows[52].tags", `tag "wind" repeats`, ""},
		{"a cross-tag relic with an unknown tag", RelicsFile, "tags: [sand, salt]", "tags: [sand, sugar]", "rows[50].tags", `no tag "sugar"`, ""},
		{"an unknown effect kind", RelicsFile, "effect: glide", "effect: fly", "rows[17].effect", `unknown effect kind "fly"`, ""},
		{"an effect missing its parameter", RelicsFile, "    effect: rust_damage\n    amount: 0.3\n", "    effect: rust_damage\n", "rows[9].amount", "rust_damage needs amount", ""},
		{"an effect with a parameter it does not read", RelicsFile, "    effect: glide\n", "    effect: glide\n    chance: 0.5\n", "rows[17].chance", "glide does not read chance", ""},
		{"a fraction above one", RelicsFile, "amount: 0.08", "amount: 8", "rows[25].amount", "outside 0 to 1", ""},
		{"a misspelt field", RelicsFile, "    amount: 0.4\n", "    amonut: 0.4\n", "rows[0].amonut", "unknown field", ""},
		{"a legendary relic that does not merge", RelicsFile, "    rarity: legendary\n    tags: [rust, wind]\n    effect: merge_tags", "    rarity: legendary\n    tags: [rust, wind]\n    effect: move_speed\n    amount: 0.1", "rows[59].rarity", "must merge two tags", ""},
		{"a relic without its text", RelicsFile, "    text: 移动速度 +{amount}\n", "", "rows[21].text", "text is empty", ""},
		{"a text naming a parameter its effect does not read", RelicsFile, "text: 移动速度 +{amount}", "text: 移动速度 +{chance}", "rows[21].text", "{chance} names no parameter move_speed reads", ""},
		{"a text with an unclosed placeholder", RelicsFile, "text: 移动速度 +{amount}", "text: 移动速度 +{amount", "rows[21].text", "unclosed", ""},
		{"a set tier at three pieces", SetsFile, "  - tag: wind\n    pieces: 4", "  - tag: wind\n    pieces: 3", "rows[7].pieces", "tier at 3 pieces", ""},
		{"a status that never ticks", StatusesFile, "rustTick: 1s", "rustTick: 0s", "rows[0].rustTick", "not positive", ""},
		{"a critical hit that deals less", StatusesFile, "critDamage: 1.5", "critDamage: 0.5", "rows[0].critDamage", "below 1", ""},
		{"a shop with two heal shelves", EconomyFile, "[relic, relic, weapon_or_rare, heal]", "[relic, heal, weapon_or_rare, heal]", "rows[0].shelves", "1 relic shelves, want 2", ""},
		{"a shop with an unknown shelf", EconomyFile, "weapon_or_rare, heal]", "armor, heal]", "rows[0].shelves", `unknown shelf "armor"`, ""},
		{"a zone with an unknown enemy", ZonesFile, "[salt_lizard, survey_drone", "[salt_lizzard, survey_drone", "rows[1].enemies", `no enemy "salt_lizzard"`, ""},
		{"a zone sending an elite as a regular enemy", ZonesFile, "[swarm_mech, ambusher", "[brood_mother, ambusher", "rows[3].enemies", "brood_mother is in enemies", ""},
		{"a brood mother that walks", EnemiesFile, "    speed: 0\n    parts: 4\n    behavior: brood", "    speed: 40\n    parts: 4\n    behavior: brood", "rows[18].speed", "speed 40 is not 0", ""},
		{"a brood mother calling an elite", EnemiesFile, "summon: swarm_mech", "summon: brood_mother", "rows[18].summon", "is an elite or a caller", ""},
		{"a hold no struggle breaks", EnemiesFile, "breakFree: 6", "breakFree: 0", "rows[17].breakFree", "breakFree 0 is not positive", ""},
		{"a spore cap without its fog", EnemiesFile, "    fogDuration: 4s\n", "", "rows[16].fogDuration", "fogDuration 0 is not positive", ""},
		{"a lunge too slow to dodge", EnemiesFile, "    lungeX: 1100\n    recover: 900ms", "    lungeX: 300\n    recover: 900ms", "rows[15].lungeX", "takes 447ms to pass the hero", ""},
		{"an enhanced enemy weaker than its base", EnhancedFile, "  - id: sand_flea\n    health: 1.5", "  - id: sand_flea\n    health: 0.8", "rows[0].health", "health 0.8 is below 1", ""},
		{"an enhanced elite", EnhancedFile, "id: vine_mech", "id: brood_mother", "rows[15].id", "brood_mother is an elite", ""},
		{"an enhanced enemy no zone sends", ZonesFile, "vine_mech_enhanced, time_lagger", "time_lagger", "rows[15].id", "no zone sends vine_mech_enhanced", EnhancedFile},
		{"a time-stalled figure that walks", EnemiesFile, "    speed: 0\n    parts: 1\n    behavior: stalled", "    speed: 40\n    parts: 1\n    behavior: stalled", "rows[19].speed", "speed 40 is not 0", ""},
		{"a gatekeeper without its dash", EnemiesFile, "dashLength: 520", "dashLength: 0", "rows[20].dashLength", "dashLength 0 is not positive", ""},
		{"a copied dash too slow to dodge", EnemiesFile, "lungeX: 1200\n    lungeY: 1100", "lungeX: 400\n    lungeY: 1100", "rows[20].lungeX", "to pass the hero", ""},
		{"an enemy no zone sends", ZonesFile, ", time_lagger]", "]", "rows[19].id", "no zone sends time_lagger", EnemiesFile},
		{"an echo tier of two restrictions", DifficultyFile, "    enemyHealth: 0.15\n", "    enemyHealth: 0.15\n    damageTaken: 0.1\n", "rows[0].damageTaken", "sets both enemyHealth and damageTaken", ""},
		{"an echo tier adding nothing", DifficultyFile, "    shopPrices: 0.25\n", "", "rows[3].tier", "tier 4 adds no restriction", ""},
		{"echo tiers out of order", DifficultyFile, "tier: 2\n", "tier: 3\n", "rows[1].tier", "tier 3 is row 2", ""},
		{"an echo tier bringing attacks within their windup", DifficultyFile, "attackInterval: -0.15", "attackInterval: -0.7", "rows[4].attackInterval", "within its windup", ""},
		{"a relic two unlocks add", UnlocksFile, "[swift_sash, wind_eye", "[sand_trap, swift_sash, wind_eye", "rows[7].relics", `relic "sand_trap" is unlocked by sand_relics too`, ""},
		{"a relic no unlock adds", UnlocksFile, "[salvage_manual, rust_core", "[rust_core", "rows[13].id", `no unlock adds relic "salvage_manual"`, RelicsFile},
		{"an unlock after a milestone nothing reaches", UnlocksFile, "after: center", "after: centre", "rows[4].after", `no milestone "centre"`, ""},
		{"an unlock of the starting weapon", UnlocksFile, "weapon: pole", "weapon: dagger", "rows[0].weapon", "dagger is the starting weapon", ""},
		{"a start option two unlocks give", UnlocksFile, "start: parts", "start: relic", "rows[14].start", `start option "relic" is unlocked by start_relic too`, ""},
		{"a weapon unlock naming relics", UnlocksFile, "    weapon: longbow\n", "    weapon: longbow\n    relics: [sand_trap]\n", "rows[1].relics", "a weapon unlock sets relics", ""},
		{"a repeated id", WeaponsFile, "id: pole", "id: dagger", "rows[1].id", `id "dagger" repeats row 1`, ""},
		{"a start weapon that does not exist", PlayerFile, "startWeapon: dagger", "startWeapon: sword", "rows[0].startWeapon", `no weapon "sword"`, ""},
		{"a movement value out of range", PlayerFile, "jumpCut: 0.5", "jumpCut: 1.5", "rows[0].jumpCut", "jump_cut 1.5 is above 1", ""},
		{"a combo hit without its knockback", WeaponsFile, "knockback: [120, 120, 480]", "knockback: [120, 120]", "rows[0].knockback", "2 entries for 3 hits", ""},
		{"a hit that never recovers", WeaponsFile, "    windup: 70ms\n    active: 70ms\n", "    windup: 70ms\n    active: 200ms\n", "rows[0].attackInterval", "leaves no recovery", ""},
		{"an unknown skill kind", WeaponsFile, "skill: boomerang", "skill: lasso", "rows[0].skill", `unknown skill kind "lasso"`, ""},
		{"a boomerang without a range", WeaponsFile, "    skillRange: 560\n", "", "rows[0].skillRange", "boomerang needs a positive skillRange", ""},
		{"a hop the hero could outrun", WeaponsFile, "skillHopX: 360", "skillHopX: 500", "rows[0].skillHopX", "faster than runSpeed", ""},
		{"a blade slower than the hero", WeaponsFile, "skillSpeed: 1300", "skillSpeed: 300", "rows[0].skillSpeed", "cannot catch", ""},
		{"a vault the hero could outrun", WeaponsFile, "    skillHopX: 360\n    skillHopY: 1250", "    skillHopX: 500\n    skillHopY: 1250", "rows[1].skillHopX", "faster than runSpeed", ""},
		{"a vault without its stab", WeaponsFile, "    skillSize: 120\n", "", "rows[1].skillSize", "pole_vault needs a positive skillSize", ""},
		{"a piercing arrow that never charges", WeaponsFile, "skillCharge: 500ms", "skillCharge: 0s", "rows[2].skillCharge", "piercing_arrow needs a positive skillCharge", ""},
		{"a ground slam without a range", WeaponsFile, "    skillRange: 520\n", "", "rows[3].skillRange", "ground_slam needs a positive skillRange", ""},
		{"a flying hook without a speed", WeaponsFile, "    skillSpeed: 1600\n", "", "rows[4].skillSpeed", "flying_hook needs a positive skillSpeed", ""},
		{"an echo that never repeats", WeaponsFile, "    skillDelay: 2s\n", "", "rows[5].skillDelay", "echo needs a positive skillDelay", ""},
		{"a pull size without a pull speed", WeaponsFile, "    pullSpeed: 950\n", "", "rows[4].pullSpeed", "must be set together", ""},
		{"an arrow that does not fly", WeaponsFile, "shotSpeed: 1600", "shotSpeed: 0", "rows[2].shotSpeed", "positive shotSpeed", ""},
		{"an unknown attack kind", WeaponsFile, "attack: arrow", "attack: spear", "rows[2].attack", `unknown attack kind "spear"`, ""},
		{"a weapon with a skill but no text", WeaponsFile, "    text: 远程连射，能边走边射，朝面对的方向射。技能贯穿箭：蓄力射出一支能穿透一整排敌人的箭\n", "", "rows[2].text", "no text", ""},
		{"a boss choice of more weapons than options", EconomyFile, "bossWeapons: 1", "bossWeapons: 4", "rows[0].bossWeapons", "outside 0 to relicChoices", ""},
		{"a boss weapon chance above one", EconomyFile, "bossWeaponChance: 0.15", "bossWeaponChance: 1.5", "rows[0].bossWeaponChance", "outside [0, 1]", ""},
		{"a weapon shelf chance above one", EconomyFile, "weaponShelfChance: 0.06", "weaponShelfChance: 1.5", "rows[0].weaponShelfChance", "outside [0, 1]", ""},
		{"a slam with a windup longer than its cycle", DummiesFile, "windup: 800ms", "windup: 4s", "rows[1].windup", "does not fit", ""},
		{"a dummy without a hurtbox", DummiesFile, "    width: 56\n", "    width: 0\n", "rows[0].width", "width 0 is not positive", ""},
		{"an enemy windup longer than its interval", EnemiesFile, "windup: 450ms", "windup: 2s", "rows[0].windup", "does not fit", ""},
		{"an enemy without parts", EnemiesFile, "    parts: 1\n", "    parts: -1\n", "rows[0].parts", "negative", ""},
		{"an unknown enemy behavior", EnemiesFile, "behavior: leap", "behavior: hop", "rows[0].behavior", `unknown behavior "hop"`, ""},
		{"a leap without its height", EnemiesFile, "    lungeY: 760\n", "", "rows[0].lungeY", "not positive", ""},
		{"a guard without a shield", EnemiesFile, "    shielded: true\n    health: 60\n", "    health: 60\n", "rows[1].shielded", "no shield", ""},
		{"a placed enemy without a behavior", EnemiesFile, "    behavior: burrow\n", "", "rows[3].behavior", "has no behavior", ""},
		{"no dash", PlayerFile, "dashDistance: 88", "dashDistance: 0", "rows[0].dashDistance", "not positive", ""},
		{"a dash that outlasts its invulnerability", PlayerFile, "dashSpeed: 1100", "dashSpeed: 200", "rows[0].dashSpeed", "end vulnerable", ""},
		{"no recovery after a hit", PlayerFile, "hurtInvulnerable: 1s", "hurtInvulnerable: 0s", "rows[0].hurtInvulnerable", "not positive", ""},
		{"a bounce that does not rise", PlayerFile, "bounceSpeed: 860", "bounceSpeed: 0", "rows[0].bounceSpeed", "not positive", ""},
		{"air jumps that do not rise", PlayerFile, "airJumpSpeed: 980", "airJumpSpeed: 0", "rows[0].airJumps", "cannot rise", ""},
		{"a ledge reach below the head", PlayerFile, "ledgeReach: 40", "ledgeReach: -1", "rows[0].ledgeReach", "negative", ""},
		{"an aim the stick cannot reach", PlayerFile, "aimThreshold: 0.5", "aimThreshold: 1.5", "rows[0].aimThreshold", "out of range", ""},
		{"a weapon without an up strike", WeaponsFile, "    upDamage: 8\n", "", "rows[0].upDamage", "not positive", ""},
		{"a weapon without a down strike", WeaponsFile, "    downWidth: 70\n", "", "rows[0].downWidth", "not positive", ""},
		{"a combat room of one wave", EncountersFile, "    wave2: [sand_flea, scavenger_bird]\n", "", "rows[0].wave2", "wave2 is empty", ""},
		{"an encounter of an unknown zone", EncountersFile, "zone: coast", "zone: moon", "rows[0].zone", `no zone "moon"`, ""},
		{"an encounter on an unknown layout", EncountersFile, "layout: combat_flat", "layout: arena", "rows[0].layout", `no layout "arena"`, ""},
		{"an encounter sending another zone's enemy", EncountersFile, "wave1: [sand_ray]", "wave1: [salt_lizard]", "rows[2].wave1", "coast does not send salt_lizard", ""},
		{"a zone without a boss hint", ZonesFile, "    bossHint: 冲击波", "    bossHnt: 冲击波", "rows[0].bossHnt", "unknown field", ""},
		{"a zone with an unknown boss", ZonesFile, "boss: tide_bell", "boss: tide_gong", "rows[0].boss", `no boss "tide_gong"`, ""},
		{"a boss no zone ends with", ZonesFile, "boss: surveyor", "boss: tide_bell", "rows[1].id", "no zone ends with surveyor", BossesFile},
		{"an unknown boss behavior", BossesFile, "behavior: tide_bell", "behavior: gong", "rows[0].behavior", `unknown behavior "gong"`, ""},
		{"an unknown boss move", BossesFile, "pattern: [strike, backflow, strike, echo]", "pattern: [strike, flood]", "rows[0].pattern", `unknown move "flood"`, ""},
		{"a boss never open to hits", BossesFile, "pattern: [strike, backflow, strike, echo]", "pattern: [backflow, echo]", "rows[0].pattern", "never opens the bell", ""},
		{"an echo whose gaps grow", BossesFile, "echoShrink: 0.75", "echoShrink: 1.2", "rows[0].echoShrink", "does not shrink", ""},
		{"a shockwave too tall to jump", BossesFile, "waveHeight: 60", "waveHeight: 300", "rows[0].waveHeight", "not lower than the hero's", ""},
		{"sand that falls before the hero can run out", BossesFile, "backflowWindup: 1200ms", "backflowWindup: 100ms", "rows[0].backflowWindup", "to run out of", ""},
		{"an extra pattern never open to hits", BossesFile, "extraPattern: [strike, backflow, strike, echo, strike, peal]", "extraPattern: [backflow, peal]", "rows[0].extraPattern", "never opens the bell", ""},
		{"a high wave a jump clears", BossesFile, "highWaveHeight: 260", "highWaveHeight: 200", "rows[0].highWaveHeight", "lower than the hero's", ""},
		{"a high wave too wide to dodge through", BossesFile, "waveWidth: 44", "waveWidth: 200", "rows[0].waveWidth", "a dodge avoids hits", ""},
		{"high waves within the dodge cooldown", BossesFile, "pealGap: 900ms", "pealGap: 400ms", "rows[0].pealGap", "dodge cooldown", ""},
		{"a peal of one wave", BossesFile, "pealWaves: 4", "pealWaves: 1", "rows[0].pealWaves", "fewer than 2", ""},
		{"a surveyor never open to hits", BossesFile, "pattern: [scan, triangulate, stomp, triangulate, stomp]", "pattern: [scan, triangulate]", "rows[1].pattern", "never opens the head", ""},
		{"a surveyor move of the tide bell", BossesFile, "pattern: [scan, triangulate, stomp, triangulate, stomp]", "pattern: [stomp, echo]", "rows[1].pattern", `unknown move "echo"`, ""},
		{"a scan that outruns the hero", BossesFile, "scanSpeed: 340", "scanSpeed: 500", "rows[1].scanSpeed", "outruns", ""},
		{"a laser that falls before the hero can run out", BossesFile, "triangulateWindup: 1s", "triangulateWindup: 100ms", "rows[1].triangulateWindup", "to run out of", ""},
		{"a foot that lands before the hero can run out", BossesFile, "stompWindup: 1100ms", "stompWindup: 100ms", "rows[1].stompWindup", "to run out of", ""},
		{"a scan with no pillar to hide behind", BossesFile, "room: surveyor", "room: boss", "rows[1].room", "no pillar", ""},
		{"a cross with no two pillars to hide between", LayoutsDir + "/surveyor.yaml", "  #......I.....I.....I.....I.....#\n  #......I.....I.....I.....I.....#\n  #.P....I.....I..B..I.....I...E.#", "  #......I.......................#\n  #......I.......................#\n  #.P....I........B............E.#", "rows[1].room", "no two pillars", BossesFile},
		{"a boss in an unknown room", BossesFile, "room: surveyor", "room: arena", "rows[1].room", `no layout "arena"`, ""},
		{"a floodgate never open to hits", BossesFile, "pattern: [slam, gates, slam, summon, slam, gates]", "pattern: [gates, summon]", "rows[2].pattern", "never opens the head", ""},
		{"an arm that lands before the hero can run out", BossesFile, "slamWindup: 900ms", "slamWindup: 100ms", "rows[2].slamWindup", "to run out of", ""},
		{"a clap that lands before the hero can run out", BossesFile, "clapWindup: 1100ms", "clapWindup: 100ms", "rows[2].clapWindup", "to run out of", ""},
		{"a clap with no room between its arms", BossesFile, "clapApart: 480", "clapApart: 200", "rows[2].clapApart", "no room for", ""},
		{"gates a jump clears", BossesFile, "gateHeight: 300", "gateHeight: 200", "rows[2].gateHeight", "no taller than the hero's", ""},
		{"gates over every ledge left in the second phase", BossesFile, "gateHeight: 300", "gateHeight: 420", "rows[2].gateHeight", "no row of ledges above", ""},
		{"a floodgate calling an unknown enemy", BossesFile, "summon: city_defense_mech", "summon: city_drone", "rows[2].summon", `no enemy "city_drone"`, ""},
		{"a second phase that never starts", BossesFile, "secondPhase: 0.5", "secondPhase: 0", "rows[2].secondPhase", "outside 0 to 1", ""},
		{"a canopy never open to hits", BossesFile, "pattern: [sweep, roots, scatter, sweep, roots]", "pattern: [roots, scatter]", "rows[3].pattern", "never opens the crown", ""},
		{"a sweep too tall to jump", BossesFile, "sweepHeight: 80", "sweepHeight: 300", "rows[3].sweepHeight", "not lower than the hero's", ""},
		{"roots that stab before the hero can run out", BossesFile, "rootWindup: 1100ms", "rootWindup: 100ms", "rows[3].rootWindup", "to run out of", ""},
		{"machines that land before the hero can run out", BossesFile, "scatterWindup: 1200ms", "scatterWindup: 100ms", "rows[3].scatterWindup", "to run out of", ""},
		{"a scatter of an unknown enemy", BossesFile, "scatter: swarm_mech", "scatter: swarm_bug", "rows[3].scatter", `no enemy "swarm_bug"`, ""},
		{"claws that do not fly", BossesFile, "claw: canopy_claw", "claw: swarm_mech", "rows[3].claw", "does not fly", ""},
		{"no more claws at the echo", BossesFile, "extraClaws: 3", "extraClaws: 2", "rows[3].extraClaws", "not more than claws", ""},
		{"a sundial noon never open to hits", BossesFile, "noonPattern: [light, marks, light, marks]", "noonPattern: [marks]", "rows[4].noonPattern", "never opens the heart", ""},
		{"a sundial move of another hour", BossesFile, "duskPattern: [gnomon, stop, gnomon, stop]", "duskPattern: [gnomon, light]", "rows[4].duskPattern", `unknown move "light"`, ""},
		{"an extra dusk never open to hits", BossesFile, "extraDuskPattern: [gnomon, stop, stop, gnomon, stop, stop]", "extraDuskPattern: [stop]", "rows[4].extraDuskPattern", "never opens the heart", ""},
		{"dusk before noon", BossesFile, "duskAt: 0.34", "duskAt: 0.8", "rows[4].duskAt", "outside 0 to noonAt", ""},
		{"a gnomon too tall to jump", BossesFile, "gnomonHeight: 60", "gnomonHeight: 300", "rows[4].gnomonHeight", "not lower than the hero's", ""},
		{"a shadow that outruns the hero", BossesFile, "shadeSpeed: 140", "shadeSpeed: 500", "rows[4].shadeSpeed", "outruns the hero", ""},
		{"lit spots too narrow to stand in", BossesFile, "litWidth: 240", "litWidth: 40", "rows[4].litWidth", "cannot hold", ""},
		{"pillars of light too close together", BossesFile, "lightSpacing: 420", "lightSpacing: 160", "rows[4].lightSpacing", "no room for", ""},
		{"light that falls before the hero can run out", BossesFile, "lightWindup: 1000ms", "lightWindup: 100ms", "rows[4].lightWindup", "to run out of", ""},
		{"stopped time signalled too briefly to dodge again", BossesFile, "stopWindup: 1200ms", "stopWindup: 500ms", "rows[4].stopWindup", "dodge cooldown", ""},
		{"a sundial grade of no palette stop", BossesFile, "grades: [coast_dawn, coast_noon, center_dusk]", "grades: [coast_dawn, coast_noon, center_evening]", "rows[4].grades", `no palette stop "center_evening"`, ""},
		{"a dial turning its platforms into the ground", BossesFile, "dialRadius: 300", "dialRadius: 420", "rows[4].dialRadius", "graze the ground", ""},
		{"a palette stop of an unknown zone", PalettesFile, "zone: salt_flats", "zone: salt_flat", "rows[5].zone", `no zone "salt_flat"`, ""},
		{"a palette color that is not hex", PalettesFile, `multiply: "#E4D6E2"`, `multiply: "E4D6E2"`, "rows[0].multiply", "not #RRGGBB", ""},
		{"a negative saturation", PalettesFile, "saturation: 0.85", "saturation: -0.85", "rows[0].saturation", "negative", ""},
		{"a repeated palette stop", PalettesFile, "id: coast_morning", "id: coast_dawn", "rows[1].id", `id "coast_dawn" repeats row 1`, ""},
		{"a mirror shade without water to spawn on", EncountersFile, "    layout: salt_mirror\n    wave1: [mirror_shade]", "    layout: salt_crust\n    wave1: [mirror_shade]", "rows[6].layout", "no spawn point on water", ""},
		{"an elite room of two elites", EncountersFile, "wave1: [salt_lizard, survey_drone]\n    wave2: [salt_shell_beast]", "wave1: [salt_shell_beast]\n    wave2: [salt_shell_beast]", "rows[9].wave1", "2 elites", ""},
		{"a zone with elite rooms but no elite encounter", EncountersFile, "    wave2: [salt_shell_beast]\n", "    wave2: [salt_lizard]\n", "rows[1].eliteRooms", "no elite encounter", ZonesFile},
		{"a charge too slow to dodge", EnemiesFile, "lungeX: 1100", "lungeX: 300", "rows[4].lungeX", "to pass the hero", ""},
		{"a shell that lets every hit through", EnemiesFile, "shellLeak: 0.1", "shellLeak: 1", "rows[8].shellLeak", "outside [0, 1)", ""},
		{"a pulse that walks", EnemiesFile, "    speed: 0\n    parts: 1\n    behavior: pulse", "    speed: 50\n    parts: 1\n    behavior: pulse", "rows[6].speed", "never moves", ""},
		{"crust that never cracks", TerrainFile, "crustWindup: 700ms", "crustWindup: 0s", "rows[0].crustWindup", "not positive", ""},
		{"a basket that never moves", TerrainFile, "basketSpeed: 180", "basketSpeed: 0", "rows[0].basketSpeed", "not positive", ""},
		{"armor that stops every hit", EnemiesFile, "armor: 0.4", "armor: 1", "rows[9].armor", "outside [0, 1)", ""},
		{"a ram too slow to dodge", EnemiesFile, "lungeX: 900\n    recover: 1000ms", "lungeX: 300\n    recover: 1000ms", "rows[12].lungeX", "to pass the hero", ""},
		{"a ram without a rope", EnemiesFile, "ropeLength: 240", "ropeLength: 0", "rows[12].ropeLength", "not positive", ""},
		{"a captain calling no one", EnemiesFile, "    summon: city_defense_mech\n", "", "rows[13].summon", "calls no one", ""},
		{"a captain calling an elite", EnemiesFile, "summon: city_defense_mech", "summon: city_guard_captain", "rows[13].summon", "elite or a caller", ""},
		{"a captain calling an unknown enemy", EnemiesFile, "summon: city_defense_mech", "summon: city_drone", "rows[13].summon", `no enemy "city_drone"`, ""},
		{"an unknown reward", RewardsFile, "item: weapon", "item: gold", "tables[3].entries[1].item", `unknown reward "gold"`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(edited(t, tc.file, tc.old, tc.new))
			if err == nil {
				t.Fatal("Load accepted the edit")
			}
			le, ok := loaderr.As(err)
			if !ok {
				t.Fatalf("Load = %v, want a *loaderr.Error", err)
			}
			want := tc.file
			if tc.errFile != "" {
				want = tc.errFile
			}
			if le.File != dataPath(want) || le.Field != tc.field || le.Line == 0 || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Fatalf("Load = %v\nwant file %s, a line, field %s and %q", err, dataPath(want), tc.field, tc.wantInErr)
			}
			if !regexp.MustCompile(`^data/\w+\.yaml:\d+:\d+: `).MatchString(err.Error()) {
				t.Fatalf("Load = %v, want it to start with file:line:column", err)
			}
		})
	}
}

func TestRelicTextsFillFromTheirParameters(t *testing.T) {
	c := Default()
	for _, tc := range []struct{ id, want string }{
		{"quicksand_bell", "闪避后 1 秒内的攻击，让敌人减速 40%，持续 2 秒"},
		{"dried_fruit", "击败减速中的敌人，回复 2 点生命"},
		{"old_pocket_watch", "普攻命中时，技能冷却缩短 0.2 秒"},
		{"piggy_bank", "每进入一个新区域，获得当前零件的 10%（最多 50）"},
	} {
		if got := c.Relic(tc.id).Describe(); got != tc.want {
			t.Errorf("%s: Describe() = %q, want %q", tc.id, got, tc.want)
		}
	}
	for _, r := range c.Relics {
		if d := r.Describe(); strings.ContainsAny(d, "{}") {
			t.Errorf("%s: Describe() = %q, want every placeholder filled", r.ID, d)
		}
	}
}

func TestLoadRefusesBadVersions(t *testing.T) {
	for _, f := range []string{PlayerFile, WeaponsFile, DummiesFile, EnemiesFile, RelicsFile, TagsFile, SetsFile, EconomyFile, ZonesFile, RewardsFile, EncountersFile, StatusesFile} {
		_, err := Load(edited(t, f, "version: 1\n", "version: 2\n"))
		if err == nil || !strings.Contains(err.Error(), dataPath(f)) {
			t.Errorf("%s at version 2: Load = %v, want it refused", f, err)
		}
	}
}

func TestLoadRefusesAHeroTooBigForTheRoom(t *testing.T) {
	_, err := Load(edited(t, PlayerFile, "width: 44", "width: 60"))
	if le, ok := loaderr.As(err); !ok || le.Field != "rows[0].width" || !strings.Contains(err.Error(), "gap") {
		t.Fatalf("Load = %v, want the hero refused as too wide", err)
	}
}

// TestTablesRoundTrip checks that each table is in a form the engine's writer can write back, so tools that save tables keep every value.
func TestTablesRoundTrip(t *testing.T) {
	c := Default()
	roundTrip(t, c.Relics)
	roundTrip(t, c.Sets)
	roundTrip(t, c.Zones)
	roundTrip(t, []Economy{c.Economy})
	roundTrip(t, []Statuses{c.Statuses})
	roundTrip(t, []Player{c.Player})
	roundTrip(t, c.Weapons)
	roundTrip(t, c.Dummies)
	roundTrip(t, c.Enemies[:c.baseEnemies])
	roundTrip(t, c.Encounters)
	roundTrip(t, c.Palettes)
}

func TestLoadRefusesAZoneWithoutItsPalette(t *testing.T) {
	b, err := fs.ReadFile(data.FS, PalettesFile)
	if err != nil {
		t.Fatal(err)
	}
	center := string(b[bytes.Index(b, []byte("  - id: center_dusk")):])
	fsys := edited(t, PalettesFile, center, "").(fstest.MapFS)
	// The sundial grades its dusk by a stop of the center, which goes with it.
	fsys[BossesFile].Data = bytes.Replace(fsys[BossesFile].Data, []byte("center_dusk"), []byte("coast_dusk"), 1)
	_, err = Load(fsys)
	le, ok := loaderr.As(err)
	if !ok || le.File != dataPath(ZonesFile) || le.Field != "rows[4].id" || !strings.Contains(err.Error(), "center has 0 palette stops") {
		t.Fatalf("Load = %v, want zones.yaml's center refused for having no stops", err)
	}
}

func TestEveryZoneHasItsCard(t *testing.T) {
	c := Default()
	for _, z := range c.Zones {
		stops := c.Palette(z.ID)
		if len(stops) != 5 {
			t.Errorf("zone %s has %d palette stops, want the 5 of its card in art/style/time/", z.ID, len(stops))
		}
	}
	if got := c.Palette("coast")[0].Multiply.RGB(); got != (RGB{0xe4 / 255.0, 0xd6 / 255.0, 0xe2 / 255.0}) {
		t.Errorf("coast dawn multiplies by %v, want #E4D6E2", got)
	}
}

func TestCombatRoomsSendTwoOrThreeWaves(t *testing.T) {
	c := Default()
	for _, z := range c.Zones {
		encounters := c.ZoneEncounters(z.ID)
		if z.ID == "coast" && len(encounters) < z.CombatRooms {
			t.Errorf("%s has %d encounters for %d combat rooms", z.ID, len(encounters), z.CombatRooms)
		}
		for _, e := range encounters {
			if n := len(e.Waves()); n < 2 || n > 3 {
				t.Errorf("%s sends %d waves, want design.md's 2 to 3", e.ID, n)
			}
		}
	}
}

func TestLoadRefusesBadLayouts(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, new, want string
	}{
		{"a missing camp", LayoutsDir + "/camp.yaml", "", "", "camp.yaml: missing"},
		{"a layout on another tile size", LayoutsDir + "/shop.yaml", "tileSize: 60", "tileSize: 50", "tileSize 50 differs"},
		{"a boss room without the boss", LayoutsDir + "/boss.yaml", "B", ".", "0 boss places (B)"},
		{"a combat layout without spawn points", LayoutsDir + "/combat_flat.yaml", "x", ".", `"combat_flat" has no spawn point`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fsys := edited(t, tc.file, tc.old, tc.new).(fstest.MapFS)
			if tc.old == "" {
				delete(fsys, tc.file)
			} else {
				b := fsys[tc.file].Data
				fsys[tc.file].Data = bytes.ReplaceAll(b, []byte(tc.old), []byte(tc.new))
			}
			if _, err := Load(fsys); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestLoadRefusesBadChunks(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, new, want string
	}{
		{"a missing camp chunk", ChunksDir + "/coast_camp.yaml", "", "", "zone coast has no camp chunk"},
		{"an enemy standing in a chunk", ChunksDir + "/coast_shore.yaml", "g", "f", "mark a group (g) instead"},
		{"an entry with no floor to walk in on", ChunksDir + "/coast_shore.yaml", "entry: 15", "entry: 9", "entry row 9 has no room"},
		{"a tutorial chunk of no lesson", ChunksDir + "/coast_tutorial_skill.yaml", "lesson: skill", "lesson: swim", `no lesson "swim"`},
		{"a lesson no chunk teaches", ChunksDir + "/coast_tutorial_skill.yaml", "", "", "0 tutorial chunks teach skill"},
		{"a group with no wall for its worms", ChunksDir + "/canyon_aqueduct.yaml", "###..g", "##...g", "no wall 3 tiles thick"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fsys := edited(t, tc.file, tc.old, tc.new).(fstest.MapFS)
			if tc.old == "" {
				delete(fsys, tc.file)
			} else {
				b := fsys[tc.file].Data
				fsys[tc.file].Data = bytes.ReplaceAll(b, []byte(tc.old), []byte(tc.new))
			}
			if _, err := Load(fsys); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load = %v, want %q", err, tc.want)
			}
		})
	}
}

func TestCheckRefusesASidePathWithNoWayBackUp(t *testing.T) {
	fsys := edited(t, ChunksDir+"/coast_hollow.yaml", "", "").(fstest.MapFS)
	f := fsys[ChunksDir+"/coast_hollow.yaml"]
	f.Data = bytes.ReplaceAll(f.Data, []byte("====="), []byte("....."))
	if _, err := Load(fsys); err != nil {
		t.Fatalf("Load = %v, want the reach checks left to Check", err)
	}
	if err := Check(fsys); err == nil || !strings.Contains(err.Error(), "cannot get back up to the exit") {
		t.Fatalf("Check = %v, want the side path refused", err)
	}
}

func TestTheRoomPlacesEveryZoneOneEnemy(t *testing.T) {
	c := Default()
	for _, g := range EnemyGlyphs() {
		id, _ := EnemyFor(g)
		if !slices.Contains(c.Zones[0].Enemies, id) {
			continue
		}
		if cols, _ := c.Room.FindAll(g); len(cols) == 0 || c.Enemy(id) == nil {
			t.Errorf("the room places %d of %s, which enemies.yaml has: %v", len(cols), id, c.Enemy(id) != nil)
		}
	}
}

func TestTheRoomStandsBothKindsOfDummy(t *testing.T) {
	c := Default()
	for _, g := range []byte{GlyphDummy, GlyphSparring} {
		id, _ := DummyFor(g)
		if cols, _ := c.Room.FindAll(g); len(cols) == 0 || c.Dummy(id) == nil {
			t.Errorf("the room stands %d of %s, which dummies.yaml has: %v", len(cols), id, c.Dummy(id) != nil)
		}
	}
}

func TestLoadRefusesAMissingDummy(t *testing.T) {
	_, err := Load(edited(t, DummiesFile, "id: sparring_dummy", "id: other_dummy"))
	if le, ok := loaderr.As(err); !ok || le.File != dataPath(DummiesFile) || !strings.Contains(err.Error(), `no dummy "sparring_dummy"`) {
		t.Fatalf("Load = %v, want the missing sparring dummy refused", err)
	}
}

func roundTrip[T any](t *testing.T, rows []T) {
	t.Helper()
	b, err := datatable.MarshalYAML(rows)
	if err != nil {
		t.Fatal(err)
	}
	back, err := datatable.LoadYAML[T]("x.yaml", b)
	if err != nil || fmt.Sprint(back) != fmt.Sprint(rows) {
		t.Fatalf("%T does not read back (%v)", rows, err)
	}
}

// edited returns the embedded tables with old replaced by new once in file.
func edited(t *testing.T, file, old, new string) fs.FS {
	t.Helper()
	fsys := fstest.MapFS{}
	files, err := fs.Glob(data.FS, "*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	layouts, err := fs.Glob(data.FS, LayoutsDir+"/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	chunks, err := fs.Glob(data.FS, ChunksDir+"/*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(append(files, layouts...), chunks...) {
		b, err := fs.ReadFile(data.FS, f)
		if err != nil {
			t.Fatal(err)
		}
		if f == file && old != "" {
			if !bytes.Contains(b, []byte(old)) {
				t.Fatalf("data/%s has no %q", f, old)
			}
			b = bytes.Replace(b, []byte(old), []byte(new), 1)
		}
		fsys[f] = &fstest.MapFile{Data: b}
	}
	return fsys
}

func TestParseRoomRefusesBrokenRooms(t *testing.T) {
	const head = "version: 1\nname: Test\ntileSize: 60\ntiles: |\n"
	for name, tiles := range map[string]string{
		"no start":        "  #..E#\n  #####\n",
		"no exit":         "  #P..#\n  #####\n",
		"two starts":      "  #PPE#\n  #####\n",
		"floating start":  "  #P.E#\n  #.###\n",
		"ragged rows":     "  #P.E#\n  ####\n",
		"unknown tile":    "  #P?E#\n  #####\n",
		"floating dummy":  "  #PDE#\n  ##.##\n",
		"dry shade":       "  #PmE#\n  #####\n",
		"pillar on crust": "  #.I.#\n  #PIE#\n  ##_##\n",
		"floating pillar": "  #.I.#\n  #P.E#\n  #####\n",
		"ragged shaft":    "  #P.|E#\n  #.||.#\n  ######\n",
		"flat shaft":      "  #P.||E#\n  #######\n",
	} {
		if _, err := ParseRoom([]byte(head + tiles)); err == nil {
			t.Errorf("%s: ParseRoom accepted it", name)
		}
	}
	for _, tiles := range []string{"  #P.E#\n  #####\n", "  #PmE#\n  #_~_#\n", "  #.I.#\n  #PIE#\n  #####\n", "  #P||E#\n  #-||-#\n  ######\n"} {
		if _, err := ParseRoom([]byte(head + tiles)); err != nil {
			t.Errorf("a valid room was refused: %v", err)
		}
	}
	if _, err := ParseRoom([]byte(head + "  #P.E#\n  #####\nextra: 1\n")); err == nil {
		t.Error("ParseRoom accepted an unknown field")
	}
}

func FuzzParseRoom(f *testing.F) {
	raw, _ := fs.ReadFile(data.FS, RoomFile)
	f.Add(raw)
	f.Add([]byte("version: 1\nname: x\ntileSize: 60\ntiles: |\n  P.E\n  ###\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := ParseRoom(b)
		if err != nil {
			return
		}
		enc, err := EncodeRoom(r)
		if err != nil {
			t.Fatalf("a parsed room does not encode: %v", err)
		}
		again, err := ParseRoom(enc)
		if err != nil || *again != *r {
			t.Fatalf("the encoded room does not read back: %v", err)
		}
	})
}

func TestCheckRefusesASpawnPointOutOfReach(t *testing.T) {
	for _, tc := range []struct {
		name, file, old, new, wantFile string
	}{
		{"a spawn point on a ledge too high", LayoutsDir + "/combat_ledges.yaml",
			"tiles: |\n  #......................................#\n  #......................................#\n",
			"tiles: |\n  #.........x............................#\n  #.......=====..........................#\n",
			dataPath(LayoutsDir + "/combat_ledges.yaml")},
		{"a hero too weak to climb the ledges", PlayerFile, "jumpSpeed: 1090", "jumpSpeed: 700", dataPath(LayoutsDir + "/canyon_square.yaml")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fsys := edited(t, tc.file, tc.old, tc.new).(fstest.MapFS)
			if tc.file == PlayerFile {
				// No air jump, next to no dash and no reach above its head leave the jump alone to climb by.
				f := fsys[PlayerFile]
				for _, kv := range [][2]string{{"airJumps: 1", "airJumps: 0"}, {"ledgeReach: 40", "ledgeReach: 0"}, {"dashDistance: 88", "dashDistance: 4"}} {
					f.Data = bytes.Replace(f.Data, []byte(kv[0]), []byte(kv[1]), 1)
				}
			}
			if _, err := Load(fsys); err != nil {
				t.Fatalf("Load = %v, want the reach checks left to Check", err)
			}
			err := Check(fsys)
			le, ok := loaderr.As(err)
			if !ok || le.File != tc.wantFile || le.Field != "tiles" || le.Line == 0 || !strings.Contains(err.Error(), "cannot get to 'x'") {
				t.Fatalf("Check = %v, want %s refused for a spawn point the hero cannot get to", err, tc.wantFile)
			}
		})
	}
}

// ledgesReached counts the ledge tiles of r the hero of p can stand on.
func ledgesReached(t *testing.T, r *Room, p *Player) int {
	t.Helper()
	reached, err := r.Reach(p, p.movement())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	cols, rows := r.FindAll(GlyphLedge)
	for i := range cols {
		if reached[rows[i]-1][cols[i]] {
			n++
		}
	}
	return n
}

// lowJump is a jump that falls short of combat_ledges' lower ledges even pulling up onto them, without help.
const lowJump = 500

func TestTheDashReachesLedgesAJumpAloneCannot(t *testing.T) {
	c := Default()
	r := c.Layouts["combat_ledges"]
	p := c.Player
	p.JumpSpeed, p.AirJumps = lowJump, 0
	ledges := func() int { return ledgesReached(t, r, &p) }
	all, _ := r.FindAll(GlyphLedge)
	if n := ledges(); n != len(all) {
		t.Fatalf("a lower jump with the dash stands on %d of %d ledge tiles, want all", n, len(all))
	}
	p.DashDistance = 1
	if n := ledges(); n == len(all) {
		t.Fatal("a lower jump with next to no dash still stands on every ledge tile")
	}
}

func TestTheAirJumpReachesLedgesASingleJumpCannot(t *testing.T) {
	c := Default()
	r := c.Layouts["combat_ledges"]
	p := c.Player
	p.JumpSpeed, p.DashDistance = lowJump, 1
	ledges := func() int { return ledgesReached(t, r, &p) }
	all, _ := r.FindAll(GlyphLedge)
	if n := ledges(); n != len(all) {
		t.Fatalf("a lower jump with an air jump stands on %d of %d ledge tiles, want all", n, len(all))
	}
	p.AirJumps = 0
	if n := ledges(); n == len(all) {
		t.Fatal("a lower jump with no air jump still stands on every ledge tile")
	}
}

func TestADropReachesWhatIsUnderAOneWayFloor(t *testing.T) {
	c := Default()
	r := &Room{Version: 1, Name: "Test", TileSize: 60, Tiles: "#.......#\n#.P....E#\n#=======#\n#.....x.#\n#########\n"}
	if err := r.Validate(); err != nil {
		t.Fatal(err)
	}
	reached, err := r.Reach(&c.Player, c.Movement)
	if err != nil {
		t.Fatal(err)
	}
	if x, y, _ := r.Find(GlyphSpawn); !reached[y][x] {
		t.Fatal("the spawn point under the one-way floor is out of reach, want a drop through to it")
	}
}

func TestTheHeroCanStandOnEveryLedgeOfCombatLedges(t *testing.T) {
	c := Default()
	r := c.Layouts["combat_ledges"]
	reached, err := r.Reach(&c.Player, c.Movement)
	if err != nil {
		t.Fatal(err)
	}
	cols, rows := r.FindAll(GlyphLedge)
	for i := range cols {
		if !reached[rows[i]-1][cols[i]] {
			t.Errorf("the hero cannot stand on the ledge at row %d column %d", rows[i], cols[i])
		}
	}
}

func TestLoadRefusesMainPathChunksOffTheZonesSocketRow(t *testing.T) {
	file := ChunksDir + "/canyon_door_dwellings.yaml"
	fsys := edited(t, file, "entry: 21", "entry: 20").(fstest.MapFS)
	// The door walks in a row higher, over a step on its first column.
	fsys[file].Data = bytes.Replace(fsys[file].Data, []byte("  ...........E....\n"), []byte("  #..........E....\n"), 1)
	if _, err := Load(fsys); err == nil || !strings.Contains(err.Error(), "entry row 20 differs from row 21") {
		t.Fatalf("Load = %v, want the entry row refused", err)
	}
}
