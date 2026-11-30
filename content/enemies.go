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
}

// EnemyFor returns the id of the enemy glyph g places, or false when g places none.
func EnemyFor(g byte) (string, bool) {
	id, ok := enemyGlyphs[g]
	return id, ok
}

// EnemyGlyphs returns the enemy glyphs in a fixed order, so a run places its enemies the same way every time.
func EnemyGlyphs() []byte {
	return []byte{GlyphSandFlea, GlyphRustCrab, GlyphScavengerBird, GlyphSandRay, GlyphSaltLizard, GlyphSurveyDrone, GlyphSaltPillar, GlyphMirrorShade, GlyphSaltShellBeast}
}

// Enemy is a row of data/enemies.yaml: a kind of enemy that zones send, an elite or a regular one.
type Enemy struct {
	ID    string `table:"id"`
	Name  string `table:"name"`
	Elite bool   `table:"elite"`
	// Machine and Shielded are what relics such as the old gear and the rusted edge look for; a shielded guard blocks hits from its front.
	Machine        bool          `table:"machine"`
	Shielded       bool          `table:"shielded"`
	Health         int           `table:"health"`
	Damage         int           `table:"damage"`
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
	case BehaviorGuard:
		if !e.Shielded {
			return cellf("shielded", "set shielded: true for a guard", "a guard has no shield")
		}
		positive = append(positive, cell{"turnDelay", float32(e.TurnDelay)})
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
		return cellf("behavior", "use leap, guard, dive, burrow, charge, shoot, pulse, mirror or shell, or leave it out", "unknown behavior %q", e.Behavior)
	}
	for _, f := range positive {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number for a "+e.Behavior+" enemy", "%s %v is not positive", f.field, f.v)
		}
	}
	return nil
}
