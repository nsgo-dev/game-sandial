package content

import (
	"slices"
	"time"
)

// BossTideBell is the behavior of zone 1's boss: a stranded lighthouse whose bell strikes shockwaves along the ground and whose top pours sand.
const BossTideBell = "tide_bell"

// The moves of the tide bell, which its pattern lists.
const (
	// MoveStrike drops the bell to the ground, sending one shockwave along it, and leaves the bell sunk and open to hits.
	MoveStrike = "strike"
	// MoveEcho rings the bell aloft, sending shockwaves one after another at shrinking gaps.
	MoveEcho = "echo"
	// MoveBackflow pours sand from the lighthouse top onto spots marked by shadows during its windup.
	MoveBackflow = "backflow"
)

// Boss is a row of data/bosses.yaml: the boss at the end of a zone. A boss without a behavior is named for its zone but cannot be fought yet.
type Boss struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Behavior names the code that moves and attacks it; the cells below are its parameters, read only for a boss with one.
	Behavior string `table:"behavior"`
	Machine  bool   `table:"machine"`
	Health   int    `table:"health"`
	// Width and Height are the bell's hurtbox, and Aloft how high above the ground its bottom hangs between strikes, out of reach.
	Width  int `table:"width"`
	Height int `table:"height"`
	Aloft  int `table:"aloft"`
	// TowerWidth and TowerHeight are the lighthouse the bell hangs in, standing on the ground about it.
	TowerWidth  int `table:"towerWidth"`
	TowerHeight int `table:"towerHeight"`
	// Pattern lists the moves in the order it repeats them.
	Pattern []string `table:"pattern"`
	// Opening is how long after the hero enters the first move starts, and Rest how long it waits between moves.
	Opening time.Duration `table:"opening"`
	Rest    time.Duration `table:"rest"`
	// StrikeWindup is the strike's signal, and Sink how long the bell stays sunk after it, open to hits.
	StrikeWindup time.Duration `table:"strikeWindup"`
	Sink         time.Duration `table:"sink"`
	// The shockwaves of the strike and the echo: their damage, speed in game points per second and size on the ground.
	WaveDamage int     `table:"waveDamage"`
	WaveSpeed  float32 `table:"waveSpeed"`
	WaveWidth  int     `table:"waveWidth"`
	WaveHeight int     `table:"waveHeight"`
	// EchoWaves is how many shockwaves the echo sends, the first EchoGap after the second and each later gap EchoShrink of the one before.
	EchoWindup time.Duration `table:"echoWindup"`
	EchoWaves  int           `table:"echoWaves"`
	EchoGap    time.Duration `table:"echoGap"`
	EchoShrink float64       `table:"echoShrink"`
	// Pours is how many spots the backflow covers, one under the hero; each is PourWidth wide and PourHeight tall from the ground, and its sand falls for PourTime.
	BackflowWindup time.Duration `table:"backflowWindup"`
	Pours          int           `table:"pours"`
	PourDamage     int           `table:"pourDamage"`
	PourWidth      int           `table:"pourWidth"`
	PourHeight     int           `table:"pourHeight"`
	PourTime       time.Duration `table:"pourTime"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (b *Boss) id() string { return b.ID }

// Windup returns how long the signal of move shows before it strikes.
func (b *Boss) Windup(move string) time.Duration {
	switch move {
	case MoveStrike:
		return b.StrikeWindup
	case MoveEcho:
		return b.EchoWindup
	}
	return b.BackflowWindup
}

func (b *Boss) validate() error {
	if err := checkID(b.ID); err != nil {
		return err
	}
	if b.Name == "" {
		return cellf("name", "give the boss a name", "name is empty")
	}
	switch b.Behavior {
	case "":
		return nil
	case BossTideBell:
	default:
		return cellf("behavior", "use tide_bell, or leave it out", "unknown behavior %q", b.Behavior)
	}
	for _, f := range []cell{
		{"health", float32(b.Health)}, {"width", float32(b.Width)}, {"height", float32(b.Height)}, {"aloft", float32(b.Aloft)},
		{"towerWidth", float32(b.TowerWidth)}, {"towerHeight", float32(b.TowerHeight)},
		{"rest", float32(b.Rest)}, {"strikeWindup", float32(b.StrikeWindup)}, {"sink", float32(b.Sink)},
		{"waveDamage", float32(b.WaveDamage)}, {"waveSpeed", b.WaveSpeed}, {"waveWidth", float32(b.WaveWidth)}, {"waveHeight", float32(b.WaveHeight)},
		{"echoWindup", float32(b.EchoWindup)}, {"echoGap", float32(b.EchoGap)}, {"echoShrink", float32(b.EchoShrink)},
		{"backflowWindup", float32(b.BackflowWindup)}, {"pours", float32(b.Pours)}, {"pourDamage", float32(b.PourDamage)},
		{"pourWidth", float32(b.PourWidth)}, {"pourHeight", float32(b.PourHeight)}, {"pourTime", float32(b.PourTime)},
	} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %v is not positive", f.field, f.v)
		}
	}
	if b.Opening < 0 {
		return cellf("opening", "set it to zero or a positive duration such as 2s", "opening %v is negative", b.Opening)
	}
	if b.TowerWidth < b.Width || b.TowerHeight < b.Aloft+b.Height {
		return cellf("towerHeight", "make the tower wide and tall enough to hang the bell in", "a %d × %d tower cannot hold a %d × %d bell %d up", b.TowerWidth, b.TowerHeight, b.Width, b.Height, b.Aloft)
	}
	if b.EchoWaves < 2 {
		return cellf("echoWaves", "send two or more; the echo is waves at shrinking gaps", "echoWaves %d is fewer than 2", b.EchoWaves)
	}
	if b.EchoShrink >= 1 {
		return cellf("echoShrink", "set it below 1 so each gap is shorter than the one before", "echoShrink %v does not shrink the gaps", b.EchoShrink)
	}
	if len(b.Pattern) == 0 {
		return cellf("pattern", "list the moves it repeats: strike, echo or backflow", "pattern is empty")
	}
	for _, m := range b.Pattern {
		if m != MoveStrike && m != MoveEcho && m != MoveBackflow {
			return cellf("pattern", "use strike, echo or backflow", "unknown move %q", m)
		}
	}
	// The design gives every boss a fixed window to strike in, which the tide bell opens only by sinking after a strike.
	if !slices.Contains(b.Pattern, MoveStrike) {
		return cellf("pattern", "include strike, after which the bell sinks open to hits", "the pattern never opens the bell to hits")
	}
	return nil
}

// Boss returns the boss of id, or nil.
func (c *Content) Boss(id string) *Boss {
	for i := range c.Bosses {
		if c.Bosses[i].ID == id {
			return &c.Bosses[i]
		}
	}
	return nil
}
