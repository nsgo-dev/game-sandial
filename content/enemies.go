package content

import (
	"slices"
	"time"
)

// The behaviors sim gives an enemy, by the behavior cell of data/enemies.yaml. An enemy without one is listed for its zone but cannot be placed yet.
const (
	// BehaviorLeap walks up to the hero and leaps at it in an arc, landing in its danger zone.
	BehaviorLeap = "leap"
	// BehaviorGuard walks behind a front shield, turns slowly and snaps at the ground in front of it.
	BehaviorGuard = "guard"
	// BehaviorDive hovers at its altitude and dives low across its danger zone and back up.
	BehaviorDive = "dive"
	// BehaviorBurrow swims under the ground, bulges the surface and bursts straight up out of it.
	BehaviorBurrow = "burrow"
	// BehaviorCharge walks up to the hero and charges straight along the ground across its danger zone.
	BehaviorCharge = "charge"
	// BehaviorShoot hovers at its altitude, keeping its reach from the hero, and fires at the ground the hero stood on as its windup began.
	BehaviorShoot = "shoot"
	// BehaviorPulse never moves and, whenever the hero is within its reach, sends a pulse out across the ground on both sides of it.
	BehaviorPulse = "pulse"
	// BehaviorMirror lives in the reflection of the water it stands on: it follows the hero along that water and rises to strike, and only while the hero wades in it can either reach the other.
	BehaviorMirror = "mirror"
	// BehaviorShell walks behind a thick shell that lets only shellLeak of a hit through until shellHealth of hits break it, and slams the ground in front of it.
	BehaviorShell = "shell"
	// BehaviorHeavy plods up to the hero in armor that takes armor of every hit and shrugs off knockback, and smashes the ground in front of it after a long windup.
	BehaviorHeavy = "heavy"
	// BehaviorSwoop flies to altitude above the hero, whatever level it stands on, and swoops straight through where the hero stood as its windup began.
	BehaviorSwoop = "swoop"
	// BehaviorWall lives inside the wall nearest where it arrives, creeps along it to the hero's height and bursts out of it across its danger zone.
	BehaviorWall = "wall"
	// BehaviorRam hangs ropeLength under a rope across the room, rides it after the hero and rams along it; a hit on its rope cuts it, and it falls and breaks.
	BehaviorRam = "ram"
	// BehaviorCaptain is a guard that calls summonCount of the summon enemy to its sides whenever none of its last call stand and summonInterval has passed.
	BehaviorCaptain = "captain"
	// BehaviorSwarm runs at the hero in a pack, each member holding off at its own distance, and darts across its short danger zone.
	BehaviorSwarm = "swarm"
	// BehaviorAmbush stands still disguised as wreckage, out of reach of hits, until the hero comes within its reach; then it lunges across its danger zone and fights as a charger.
	BehaviorAmbush = "ambush"
	// BehaviorSpore creeps up to the hero and puffs spores over its danger zone around it; beaten, it leaves a fog fogWidth by fogHeight for fogDuration that deals fogDamage for every fogInterval the hero stays in it.
	BehaviorSpore = "spore"
	// BehaviorGrab walks up to the hero and lashes vines over its danger zone in front of it; a hero caught is held, squeezed for squeezeDamage every squeezeInterval, until breakFree presses of dodge free it or grabHold passes.
	BehaviorGrab = "grab"
	// BehaviorBrood never moves, slams the ground around it when the hero comes within its reach, and calls summonCount of the summon enemy to its sides every summonInterval while fewer than summonCap of its brood stand.
	BehaviorBrood = "brood"
	// BehaviorStalled never moves until a hit lands on it; then, once its attack interval allows, it blinks to blinkGap behind the hero and strikes its danger zone in front of it, and stands still again where it struck.
	BehaviorStalled = "stalled"
	// BehaviorCopy copies the move the hero used last: a strike ahead becomes a slash over its danger zone, an up strike a rise riseHeight tall, a down strike a plunge onto the hero, a dodge a dash dashLength long and a skill a throw throwRange along the ground.
	BehaviorCopy = "copy"
)

// The enemy glyphs of a room and the enemies they place, by id in data/enemies.yaml.
var enemyGlyphs = map[byte]string{
	GlyphSandFlea:       "sand_flea",
	GlyphRustCrab:       "rust_crab_guard",
	GlyphScavengerBird:  "scavenger_bird",
	GlyphSandRay:        "sand_ray",
	GlyphSaltLizard:     "salt_lizard",
	GlyphSurveyDrone:    "survey_drone",
	GlyphSaltPillar:     "salt_pillar_sentinel",
	GlyphMirrorShade:    "mirror_shade",
	GlyphSaltShellBeast: "salt_shell_beast",
	GlyphAmbusher:       "ambusher",
	GlyphStalled:        "time_lagger",
}

// EnemyFor returns the id of the enemy glyph g places, or false when g places none.
func EnemyFor(g byte) (string, bool) {
	id, ok := enemyGlyphs[g]
	return id, ok
}

// EnemyGlyphs returns the enemy glyphs in a fixed order, so a run places its enemies the same way every time.
func EnemyGlyphs() []byte {
	return []byte{GlyphSandFlea, GlyphRustCrab, GlyphScavengerBird, GlyphSandRay, GlyphSaltLizard, GlyphSurveyDrone, GlyphSaltPillar, GlyphMirrorShade, GlyphSaltShellBeast, GlyphAmbusher, GlyphStalled}
}

// Enemy is a row of data/enemies.yaml: a kind of enemy that zones send, an elite or a regular one.
type Enemy struct {
	ID    string `table:"id"`
	Name  string `table:"name"`
	Elite bool   `table:"elite"`
	// Machine and Shielded are what relics such as the old gear and the rusted edge look for; a shielded guard blocks hits from its front.
	Machine  bool `table:"machine"`
	Shielded bool `table:"shielded"`
	Health   int  `table:"health"`
	Damage   int  `table:"damage"`
	// ContactDamage is what touching its body deals the hero, below Damage.
	ContactDamage  int           `table:"contactDamage"`
	AttackInterval time.Duration `table:"attackInterval"`
	// Windup is how long the attack signal shows before every attack lands.
	Windup time.Duration `table:"windup"`
	// Speed is in game points per second; zero for one that never moves.
	Speed int `table:"speed"`
	// Parts is how many parts it drops when beaten.
	Parts int `table:"parts"`

	// Behavior names the code that moves and attacks it; the cells below are its parameters, read only for an enemy with one.
	Behavior string `table:"behavior"`
	// Width and Height are its hurtbox in game points.
	Width  int `table:"width"`
	Height int `table:"height"`
	// Friction is how fast a knockback slides to a stop, in game points per second squared.
	Friction float32 `table:"friction"`
	// Reach is how near the hero, side to side, it starts an attack.
	Reach int `table:"reach"`
	// ZoneWidth and ZoneHeight are the danger zone its attack strikes, on the ground.
	ZoneWidth  int `table:"zoneWidth"`
	ZoneHeight int `table:"zoneHeight"`
	// LungeX and LungeY are the speeds of a leap, a dive or a burst, in game points per second.
	LungeX float32 `table:"lungeX"`
	LungeY float32 `table:"lungeY"`
	// Recover is how long it stays still after an attack, open to hits.
	Recover time.Duration `table:"recover"`
	// Pack is how many of it one room glyph places.
	Pack int `table:"pack"`
	// Altitude is how high above the ground a diver hovers, to its feet.
	Altitude int `table:"altitude"`
	// TurnDelay is how long a guard takes to turn its shield to a hero behind it, or a shelled enemy its front.
	TurnDelay time.Duration `table:"turnDelay"`
	// ShellHealth is how much of hits a shell takes before it breaks, and ShellLeak the share of each hit that reaches the body through it.
	ShellHealth int     `table:"shellHealth"`
	ShellLeak   float64 `table:"shellLeak"`
	// Armor is the share of each hit a heavy enemy's armor takes.
	Armor float64 `table:"armor"`
	// RopeLength is how far above a ram's basket its rope runs.
	RopeLength int `table:"ropeLength"`
	// Summon is the enemy a captain or a brood calls, SummonCount how many at a call and SummonInterval how long after the last call, or its arrival, the next may come; SummonCap is how many of a brood's calls may stand at once.
	Summon         string        `table:"summon"`
	SummonCount    int           `table:"summonCount"`
	SummonInterval time.Duration `table:"summonInterval"`
	SummonCap      int           `table:"summonCap"`
	// FogWidth and FogHeight are the fog a spore enemy leaves where it falls, FogDuration how long it hangs and FogDamage what it deals for each FogInterval the hero stays in it.
	FogWidth    int           `table:"fogWidth"`
	FogHeight   int           `table:"fogHeight"`
	FogDuration time.Duration `table:"fogDuration"`
	FogDamage   int           `table:"fogDamage"`
	FogInterval time.Duration `table:"fogInterval"`
	// GrabHold is the longest a grab holds the hero, BreakFree the presses of dodge that free it sooner, and SqueezeDamage what the hold deals every SqueezeInterval.
	GrabHold        time.Duration `table:"grabHold"`
	BreakFree       int           `table:"breakFree"`
	SqueezeDamage   int           `table:"squeezeDamage"`
	SqueezeInterval time.Duration `table:"squeezeInterval"`
	// BlinkGap is how far behind the hero, between their sides, a time-stalled figure blinks to strike back.
	BlinkGap int `table:"blinkGap"`
	// RiseHeight, DashLength and ThrowRange are the copies of the hero's up strike, dodge and skill: how tall the rise strikes, how far the dash runs and how far the throw reaches along the ground.
	RiseHeight int `table:"riseHeight"`
	DashLength int `table:"dashLength"`
	ThrowRange int `table:"throwRange"`
	// Enhanced marks an enemy enhanced.yaml makes.
	Enhanced bool `table:"-"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (e *Enemy) id() string { return e.ID }

func (e *Enemy) validate() error {
	if err := checkID(e.ID); err != nil {
		return err
	}
	if e.Name == "" {
		return cellf("name", "give the enemy a name", "name is empty")
	}
	if e.Health <= 0 {
		return cellf("health", "set it to a positive number", "health %d is not positive", e.Health)
	}
	if e.Damage <= 0 {
		return cellf("damage", "set it to a positive number", "damage %d is not positive", e.Damage)
	}
	if e.ContactDamage < 0 || e.ContactDamage >= e.Damage {
		return cellf("contactDamage", "set it to zero or more and below damage", "contactDamage %d is outside 0 to damage %d", e.ContactDamage, e.Damage)
	}
	if e.Speed < 0 {
		return cellf("speed", "set it to zero or more", "speed %d is negative", e.Speed)
	}
	if e.AttackInterval <= 0 {
		return cellf("attackInterval", "set it to a positive duration such as 2s", "attackInterval %v is not positive", e.AttackInterval)
	}
	if e.Windup <= 0 || e.Windup >= e.AttackInterval {
		return cellf("windup", "set a positive windup shorter than attackInterval", "windup %v does not fit in attackInterval %v", e.Windup, e.AttackInterval)
	}
	if e.Parts < 0 {
		return cellf("parts", "set it to zero or more", "parts %d is negative", e.Parts)
	}
	if e.Behavior == "" {
		return nil
	}
	return e.validateBehavior()
}

// cell is one numeric cell of a row, for checks that run over several.
type cell struct {
	field string
	v     float32
}

// validateBehavior checks the cells the enemy's behavior reads.
func (e *Enemy) validateBehavior() error {
	positive := []cell{
		{"width", float32(e.Width)}, {"height", float32(e.Height)}, {"friction", e.Friction}, {"reach", float32(e.Reach)},
		{"zoneWidth", float32(e.ZoneWidth)}, {"zoneHeight", float32(e.ZoneHeight)}, {"pack", float32(e.Pack)},
		{"recover", float32(e.Recover)}, {"speed", float32(e.Speed)},
	}
	switch e.Behavior {
	case BehaviorLeap:
		positive = append(positive, cell{"lungeX", e.LungeX}, cell{"lungeY", e.LungeY})
	case BehaviorGuard, BehaviorCaptain:
		if !e.Shielded {
			return cellf("shielded", "set shielded: true for a "+e.Behavior, "a %s has no shield", e.Behavior)
		}
		positive = append(positive, cell{"turnDelay", float32(e.TurnDelay)})
		if e.Behavior == BehaviorCaptain {
			if e.Summon == "" {
				return cellf("summon", "name the enemy of enemies.yaml it calls", "a captain calls no one")
			}
			positive = append(positive, cell{"summonCount", float32(e.SummonCount)}, cell{"summonInterval", float32(e.SummonInterval)})
		}
	case BehaviorSwarm, BehaviorAmbush:
		positive = append(positive, cell{"lungeX", e.LungeX})
	case BehaviorSpore:
		positive = append(positive, cell{"fogWidth", float32(e.FogWidth)}, cell{"fogHeight", float32(e.FogHeight)},
			cell{"fogDuration", float32(e.FogDuration)}, cell{"fogDamage", float32(e.FogDamage)}, cell{"fogInterval", float32(e.FogInterval)})
	case BehaviorGrab:
		positive = append(positive, cell{"grabHold", float32(e.GrabHold)}, cell{"breakFree", float32(e.BreakFree)},
			cell{"squeezeDamage", float32(e.SqueezeDamage)}, cell{"squeezeInterval", float32(e.SqueezeInterval)})
	case BehaviorBrood:
		if e.Speed != 0 {
			return cellf("speed", "set it to 0; a brood never moves", "speed %d is not 0", e.Speed)
		}
		positive = slices.DeleteFunc(positive, func(c cell) bool { return c.field == "speed" })
		if e.Summon == "" {
			return cellf("summon", "name the enemy of enemies.yaml it calls", "a brood calls no one")
		}
		positive = append(positive, cell{"summonCount", float32(e.SummonCount)}, cell{"summonInterval", float32(e.SummonInterval)}, cell{"summonCap", float32(e.SummonCap)})
	case BehaviorStalled:
		if e.Speed != 0 {
			return cellf("speed", "set it to 0; a time-stalled figure only blinks", "speed %d is not 0", e.Speed)
		}
		positive = slices.DeleteFunc(positive, func(c cell) bool { return c.field == "speed" })
		positive = append(positive, cell{"blinkGap", float32(e.BlinkGap)})
	case BehaviorCopy:
		positive = append(positive, cell{"lungeX", e.LungeX}, cell{"lungeY", e.LungeY},
			cell{"riseHeight", float32(e.RiseHeight)}, cell{"dashLength", float32(e.DashLength)}, cell{"throwRange", float32(e.ThrowRange)})
	case BehaviorHeavy:
		if e.Armor < 0 || e.Armor >= 1 {
			return cellf("armor", "write the share of a hit the armor takes, from 0 up to but not 1", "armor %v is outside [0, 1)", e.Armor)
		}
	case BehaviorSwoop:
		positive = append(positive, cell{"lungeX", e.LungeX}, cell{"altitude", float32(e.Altitude)})
	case BehaviorWall:
		positive = append(positive, cell{"lungeX", e.LungeX})
	case BehaviorRam:
		positive = append(positive, cell{"lungeX", e.LungeX}, cell{"ropeLength", float32(e.RopeLength)})
	case BehaviorDive:
		positive = append(positive, cell{"lungeX", e.LungeX}, cell{"altitude", float32(e.Altitude)})
	case BehaviorBurrow:
		positive = append(positive, cell{"lungeY", e.LungeY})
	case BehaviorCharge:
		positive = append(positive, cell{"lungeX", e.LungeX})
	case BehaviorShoot:
		positive = append(positive, cell{"altitude", float32(e.Altitude)})
	case BehaviorPulse:
		if e.Speed != 0 {
			return cellf("speed", "set it to 0; a pulse enemy never moves", "speed %d is not 0", e.Speed)
		}
		positive = slices.DeleteFunc(positive, func(c cell) bool { return c.field == "speed" })
	case BehaviorMirror:
	case BehaviorShell:
		if !e.Shielded {
			return cellf("shielded", "set shielded: true for a shelled enemy", "a shelled enemy has no shell")
		}
		if e.ShellLeak < 0 || e.ShellLeak >= 1 {
			return cellf("shellLeak", "write the share of a hit the shell lets through, from 0 up to but not 1", "shellLeak %v is outside [0, 1)", e.ShellLeak)
		}
		positive = append(positive, cell{"turnDelay", float32(e.TurnDelay)}, cell{"shellHealth", float32(e.ShellHealth)})
	default:
		return cellf("behavior", "use leap, guard, dive, burrow, charge, shoot, pulse, mirror, shell, heavy, swoop, wall, ram, captain, swarm, ambush, spore, grab, brood, stalled or copy, or leave it out", "unknown behavior %q", e.Behavior)
	}
	for _, f := range positive {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number for a "+e.Behavior+" enemy", "%s %v is not positive", f.field, f.v)
		}
	}
	return nil
}
