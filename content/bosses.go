package content

import (
	"slices"
	"time"
)

// The behaviors of the bosses built so far.
const (
	// BossTideBell is zone 1's boss: a stranded lighthouse whose bell strikes shockwaves along the ground and whose top pours sand.
	BossTideBell = "tide_bell"
	// BossSurveyor is zone 2's boss: a giant survey tripod whose lens sweeps and drops lasers and whose feet collapse the crust; its head kneels open to hits after each stomp.
	BossSurveyor = "surveyor"
)

// The moves of the tide bell, which its pattern lists.
const (
	// MoveStrike drops the bell to the ground, sending one shockwave along it, and leaves the bell sunk and open to hits.
	MoveStrike = "strike"
	// MoveEcho rings the bell aloft, sending shockwaves one after another at shrinking gaps.
	MoveEcho = "echo"
	// MoveBackflow pours sand from the lighthouse top onto spots marked by shadows during its windup.
	MoveBackflow = "backflow"
)

// The moves of the surveyor, which its pattern lists.
const (
	// MoveScan sweeps a laser along the ground from the room's left wall to its right; a salt pillar it cannot shatter stops it, so only the ground behind one is safe. Without a pillar standing the surveyor skips it.
	MoveScan = "scan"
	// MoveTriangulate marks a triangle where the hero stands and drops a laser on it, shattering a pillar it falls on.
	MoveTriangulate = "triangulate"
	// MoveStomp brings a foot down where the hero stands, cracking the crust about it, then kneels the head to the ground, open to hits.
	MoveStomp = "stomp"
)

// Boss is a row of data/bosses.yaml: the boss at the end of a zone. A boss without a behavior is named for its zone but cannot be fought yet.
type Boss struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Behavior names the code that moves and attacks it; the cells below are its parameters, read only for a boss with one, each behavior reading its own.
	Behavior string `table:"behavior"`
	// Room names the layout of data/rooms/ it is fought in, the shared boss room when empty.
	Room    string `table:"room"`
	Machine bool   `table:"machine"`
	Health  int    `table:"health"`
	// Width and Height are the hurtbox, the bell or the surveyor's head, and Aloft how high above the ground its bottom hangs while out of reach.
	Width  int `table:"width"`
	Height int `table:"height"`
	Aloft  int `table:"aloft"`
	// TowerWidth and TowerHeight are the frame the hurtbox hangs in, the lighthouse or the tripod, standing on the ground.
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
	// The scan's laser: ScanWidth wide and ScanHeight tall from the ground, sweeping at ScanSpeed in game points per second. It strikes whoever it touches outside a dodge, so being wide it is no dodge's to pass.
	ScanWindup time.Duration `table:"scanWindup"`
	ScanDamage int           `table:"scanDamage"`
	ScanSpeed  float32       `table:"scanSpeed"`
	ScanWidth  int           `table:"scanWidth"`
	ScanHeight int           `table:"scanHeight"`
	// The triangulation's laser falls TriangulateWidth wide from the top of the room and burns for LaserTime.
	TriangulateWindup time.Duration `table:"triangulateWindup"`
	TriangulateDamage int           `table:"triangulateDamage"`
	TriangulateWidth  int           `table:"triangulateWidth"`
	LaserTime         time.Duration `table:"laserTime"`
	// The stomp's foot lands StompWidth wide and StompHeight tall from the ground, cracks the crust within Collapse of its middle, and the head then kneels for Kneel, open to hits.
	StompWindup time.Duration `table:"stompWindup"`
	StompDamage int           `table:"stompDamage"`
	StompWidth  int           `table:"stompWidth"`
	StompHeight int           `table:"stompHeight"`
	Collapse    int           `table:"collapse"`
	Kneel       time.Duration `table:"kneel"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (b *Boss) id() string { return b.ID }

// Layout returns the name of the layout the boss is fought in.
func (b *Boss) Layout() string {
	if b.Room == "" {
		return LayoutBoss
	}
	return b.Room
}

// Windup returns how long the signal of move shows before it strikes.
func (b *Boss) Windup(move string) time.Duration {
	switch move {
	case MoveStrike:
		return b.StrikeWindup
	case MoveEcho:
		return b.EchoWindup
	case MoveBackflow:
		return b.BackflowWindup
	case MoveScan:
		return b.ScanWindup
	case MoveTriangulate:
		return b.TriangulateWindup
	case MoveStomp:
		return b.StompWindup
	}
	return 0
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
	case BossTideBell, BossSurveyor:
	default:
		return cellf("behavior", "use tide_bell or surveyor, or leave it out", "unknown behavior %q", b.Behavior)
	}
	if err := positive([]cell{
		{"health", float32(b.Health)}, {"width", float32(b.Width)}, {"height", float32(b.Height)}, {"aloft", float32(b.Aloft)},
		{"towerWidth", float32(b.TowerWidth)}, {"towerHeight", float32(b.TowerHeight)}, {"rest", float32(b.Rest)},
	}); err != nil {
		return err
	}
	if b.Opening < 0 {
		return cellf("opening", "set it to zero or a positive duration such as 2s", "opening %v is negative", b.Opening)
	}
	if b.TowerWidth < b.Width || b.TowerHeight < b.Aloft+b.Height {
		return cellf("towerHeight", "make the tower wide and tall enough to hang the bell in", "a %d × %d tower cannot hold a %d × %d bell %d up", b.TowerWidth, b.TowerHeight, b.Width, b.Height, b.Aloft)
	}
	if b.Behavior == BossSurveyor {
		return b.validateSurveyor()
	}
	if err := positive([]cell{
		{"strikeWindup", float32(b.StrikeWindup)}, {"sink", float32(b.Sink)},
		{"waveDamage", float32(b.WaveDamage)}, {"waveSpeed", b.WaveSpeed}, {"waveWidth", float32(b.WaveWidth)}, {"waveHeight", float32(b.WaveHeight)},
		{"echoWindup", float32(b.EchoWindup)}, {"echoGap", float32(b.EchoGap)}, {"echoShrink", float32(b.EchoShrink)},
		{"backflowWindup", float32(b.BackflowWindup)}, {"pours", float32(b.Pours)}, {"pourDamage", float32(b.PourDamage)},
		{"pourWidth", float32(b.PourWidth)}, {"pourHeight", float32(b.PourHeight)}, {"pourTime", float32(b.PourTime)},
	}); err != nil {
		return err
	}
	if b.EchoWaves < 2 {
		return cellf("echoWaves", "send two or more; the echo is waves at shrinking gaps", "echoWaves %d is fewer than 2", b.EchoWaves)
	}
	if b.EchoShrink >= 1 {
		return cellf("echoShrink", "set it below 1 so each gap is shorter than the one before", "echoShrink %v does not shrink the gaps", b.EchoShrink)
	}
	if err := b.checkPattern([]string{MoveStrike, MoveEcho, MoveBackflow}); err != nil {
		return err
	}
	// The design gives every boss a fixed window to strike in, which the tide bell opens only by sinking after a strike.
	if !slices.Contains(b.Pattern, MoveStrike) {
		return cellf("pattern", "include strike, after which the bell sinks open to hits", "the pattern never opens the bell to hits")
	}
	return nil
}

func (b *Boss) validateSurveyor() error {
	if err := positive([]cell{
		{"scanWindup", float32(b.ScanWindup)}, {"scanDamage", float32(b.ScanDamage)}, {"scanSpeed", b.ScanSpeed},
		{"scanWidth", float32(b.ScanWidth)}, {"scanHeight", float32(b.ScanHeight)},
		{"triangulateWindup", float32(b.TriangulateWindup)}, {"triangulateDamage", float32(b.TriangulateDamage)},
		{"triangulateWidth", float32(b.TriangulateWidth)}, {"laserTime", float32(b.LaserTime)},
		{"stompWindup", float32(b.StompWindup)}, {"stompDamage", float32(b.StompDamage)}, {"stompWidth", float32(b.StompWidth)},
		{"stompHeight", float32(b.StompHeight)}, {"collapse", float32(b.Collapse)}, {"kneel", float32(b.Kneel)},
	}); err != nil {
		return err
	}
	if err := b.checkPattern([]string{MoveScan, MoveTriangulate, MoveStomp}); err != nil {
		return err
	}
	// The head kneels open to hits only after a stomp, the surveyor's fixed window.
	if !slices.Contains(b.Pattern, MoveStomp) {
		return cellf("pattern", "include stomp, after which the head kneels open to hits", "the pattern never opens the head to hits")
	}
	return nil
}

// checkPattern refuses an empty pattern or one naming a move outside moves.
func (b *Boss) checkPattern(moves []string) error {
	if len(b.Pattern) == 0 {
		return cellf("pattern", "list the moves it repeats", "pattern is empty")
	}
	for _, m := range b.Pattern {
		if !slices.Contains(moves, m) {
			return cellf("pattern", "use the moves of its behavior: "+joinMoves(moves), "unknown move %q", m)
		}
	}
	return nil
}

func joinMoves(moves []string) string {
	s := ""
	for i, m := range moves {
		switch {
		case i == 0:
		case i == len(moves)-1:
			s += " or "
		default:
			s += ", "
		}
		s += m
	}
	return s
}

// positive refuses the first cell that is not positive.
func positive(cells []cell) error {
	for _, f := range cells {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %v is not positive", f.field, f.v)
		}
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
