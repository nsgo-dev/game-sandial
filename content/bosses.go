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
	// BossFloodgate is zone 3's boss: a giant gatekeeper machine whose arms slam down in turn, breaking the ledges they hit, whose gates close in from both walls under the upper ledges, and which calls city defense machines; at half health the arena's highest ledges fall.
	BossFloodgate = "floodgate"
	// BossCanopy is zone 4's boss: a swarm machine of wrecks joined into one body whose branches sweep along the ground both ways, which scatters swarm machines from its crown and stabs roots up from the ground; at half health it splits into a slow trunk and its flying claws, and the trunk shows its weak point only once every claw is down.
	BossCanopy = "canopy"
	// BossSundial is zone 5's boss and the last: a giant sundial whose three hours replay the day that was stopped, each with its own moves and shadow, the last of which beaten clears the run.
	BossSundial = "sundial"
)

// The moves of the tide bell, which its pattern lists.
const (
	// MoveStrike drops the bell to the ground, sending one shockwave along it, and leaves the bell sunk and open to hits.
	MoveStrike = "strike"
	// MoveEcho rings the bell aloft, sending shockwaves one after another at shrinking gaps.
	MoveEcho = "echo"
	// MovePeal rings the bell aloft, sending shockwaves one after another at a steady gap, low and high in turn: the low ones to jump and the high ones, too tall to jump, to dodge through.
	MovePeal = "peal"
	// MoveBackflow pours sand from the lighthouse top onto spots marked by shadows during its windup.
	MoveBackflow = "backflow"
)

// The moves of the surveyor, which its pattern lists.
const (
	// MoveScan sweeps a laser along the ground from the room's left wall to its right; a salt pillar it cannot shatter stops it, so only the ground behind one is safe. Without a pillar standing the surveyor skips it.
	MoveScan = "scan"
	// MoveTriangulate marks a triangle where the hero stands and drops a laser on it, shattering a pillar it falls on.
	MoveTriangulate = "triangulate"
	// MoveCross sweeps two lasers along the ground at once, one from each wall, each stopped as the scan's is by the first salt pillar from its wall it cannot shatter, so only the ground between those two pillars is safe. Without two such pillars standing the surveyor skips it.
	MoveCross = "cross"
	// MoveStomp brings a foot down where the hero stands, cracking the crust about it, then kneels the head to the ground, open to hits.
	MoveStomp = "stomp"
)

// The moves of the floodgate, which its pattern lists.
const (
	// MoveSlam brings its arms down one after the other where the hero stands, each a column from the top of the room to the ground that breaks the ledges in it; after the last both arms stay stuck in the ground and the head drops to the ground, open to hits.
	MoveSlam = "slam"
	// MoveGates closes two gates in from the walls along the ground, meeting in the middle; only the ledges above them are safe, and no dodge passes them.
	MoveGates = "gates"
	// MoveClap brings both arms down at once, one where the hero stands and the other ClapApart across the room from it, toward its middle, Claps times; after the last the arms stay stuck and the head drops, as after a slam.
	MoveClap = "clap"
	// MoveSummon opens the doors by the walls and lets out city defense machines, skipped while its last call still stands.
	MoveSummon = "summon"
)

// The moves of the canopy, which its pattern lists.
const (
	// MoveSweep lashes a branch along the ground from the trunk toward each wall, low enough to jump; after it the crown droops to the ground, open to hits, unless claws of the split still fly.
	MoveSweep = "sweep"
	// MoveRoots stabs roots up from the ground at spots marked by shadows during its windup, one under the hero.
	MoveRoots = "roots"
	// MoveScatter drops swarm machines from the crown onto spots marked by shadows, one over the hero, skipped while machines of its last scatter still stand.
	MoveScatter = "scatter"
)

// The moves of the sundial: its pattern lists those of dawn, noonPattern those of noon and duskPattern those of dusk.
const (
	// MoveGnomon sweeps the gnomon low along the ground from one wall to the other, low enough to jump, the way after each sweep reversed; at dusk it sweeps there and back. After it the dial's heart is open to hits.
	MoveGnomon = "gnomon"
	// MoveLight drops pillars of light row by row, each row marked by shadows on the ground during its windup and laid half a gap off the one before; after the last the dial's heart is open to hits.
	MoveLight = "light"
	// MoveMarks fires a bullet outward and down from each mark of the dial face, the ground each will cross marked during its windup; the marks turn with the dial between volleys.
	MoveMarks = "marks"
	// MoveStop stops time: a hero not dodging when its windup ends is held where it stands.
	MoveStop = "stop"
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
	// ContactDamage is what touching the hurtbox deals while it is down within reach, FootContactDamage touching the surveyor's foot at rest and ArmContactDamage touching one of the floodgate's arms slammed down on the ground; each stays below every move's damage.
	ContactDamage     int `table:"contactDamage"`
	FootContactDamage int `table:"footContactDamage"`
	ArmContactDamage  int `table:"armContactDamage"`
	// TowerWidth and TowerHeight are the frame the hurtbox hangs in, the lighthouse or the tripod, standing on the ground.
	TowerWidth  int `table:"towerWidth"`
	TowerHeight int `table:"towerHeight"`
	// Pattern lists the moves in the order it repeats them.
	Pattern []string `table:"pattern"`
	// ExtraPattern and ExtraDuskPattern replace Pattern and DuskPattern, and ExtraClaws Claws, in runs of an echo tier with bossMoves, bringing in the boss's extra move.
	ExtraPattern     []string `table:"extraPattern"`
	ExtraDuskPattern []string `table:"extraDuskPattern"`
	ExtraClaws       int      `table:"extraClaws"`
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
	// PealWaves is how many shockwaves the peal sends, PealGap apart, from a low one on; the high ones are HighWaveHeight tall.
	PealWindup     time.Duration `table:"pealWindup"`
	PealWaves      int           `table:"pealWaves"`
	PealGap        time.Duration `table:"pealGap"`
	HighWaveHeight int           `table:"highWaveHeight"`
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
	// CrossWindup is the signal of the cross, whose two lasers are the scan's.
	CrossWindup time.Duration `table:"crossWindup"`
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
	// Slams is how many times the arms come down in a slam, taking turns, each SlamWidth wide and signalled for SlamWindup; then the arms stay stuck and the head down for Stuck, open to hits. A ledge a slam breaks grows back after Rebuild once nothing stands where it was.
	SlamWindup time.Duration `table:"slamWindup"`
	SlamDamage int           `table:"slamDamage"`
	SlamWidth  int           `table:"slamWidth"`
	Slams      int           `table:"slams"`
	Stuck      time.Duration `table:"stuck"`
	Rebuild    time.Duration `table:"rebuild"`
	// ClapWindup is the signal of each of the clap's Claps, and ClapApart how far apart the middles of its two arms come down.
	ClapWindup time.Duration `table:"clapWindup"`
	Claps      int           `table:"claps"`
	ClapApart  int           `table:"clapApart"`
	// The gates close GateHeight tall from the ground at GateSpeed in game points per second, each from its wall to the middle, and strike whoever they touch outside a dodge.
	GateWindup time.Duration `table:"gateWindup"`
	GateDamage int           `table:"gateDamage"`
	GateSpeed  float32       `table:"gateSpeed"`
	GateHeight int           `table:"gateHeight"`
	// Summon names the enemy of data/enemies.yaml the summon lets out, SummonCount of them, one by each wall's door.
	SummonWindup time.Duration `table:"summonWindup"`
	Summon       string        `table:"summon"`
	SummonCount  int           `table:"summonCount"`
	// SecondPhase is the share of its health below which the second phase starts: the floodgate's highest ledges fall for good, and the canopy splits.
	SecondPhase float64 `table:"secondPhase"`
	// The sweep's branches run SweepWidth wide and SweepHeight tall along the ground at SweepSpeed in game points per second; after them the crown droops for Droop, open to hits.
	SweepWindup time.Duration `table:"sweepWindup"`
	SweepDamage int           `table:"sweepDamage"`
	SweepSpeed  float32       `table:"sweepSpeed"`
	SweepWidth  int           `table:"sweepWidth"`
	SweepHeight int           `table:"sweepHeight"`
	Droop       time.Duration `table:"droop"`
	// Roots is how many spots the roots stab up at, each RootWidth wide and RootHeight tall from the ground, standing for RootTime.
	RootWindup time.Duration `table:"rootWindup"`
	Roots      int           `table:"roots"`
	RootDamage int           `table:"rootDamage"`
	RootWidth  int           `table:"rootWidth"`
	RootHeight int           `table:"rootHeight"`
	RootTime   time.Duration `table:"rootTime"`
	// Scatter names the enemy of data/enemies.yaml the scatter drops, ScatterCount of them, each landing ScatterWidth wide.
	ScatterWindup time.Duration `table:"scatterWindup"`
	Scatter       string        `table:"scatter"`
	ScatterCount  int           `table:"scatterCount"`
	ScatterDamage int           `table:"scatterDamage"`
	ScatterWidth  int           `table:"scatterWidth"`
	// Claw names the flying enemy of data/enemies.yaml the split sends off as each of its Claws claws, and TrunkSpeed how fast the trunk then walks after the hero, in game points per second.
	Claw       string  `table:"claw"`
	Claws      int     `table:"claws"`
	TrunkSpeed float32 `table:"trunkSpeed"`
	// NoonAt and DuskAt are the shares of the sundial's health at which noon and dusk start, and Grades the palette stops of data/palettes.yaml grading the screen at dawn, noon and dusk.
	NoonAt      float64  `table:"noonAt"`
	DuskAt      float64  `table:"duskAt"`
	Grades      []string `table:"grades"`
	NoonPattern []string `table:"noonPattern"`
	DuskPattern []string `table:"duskPattern"`
	// HeartOpen is how long the dial's heart stays down on the ground, open to hits, after a sweep of the gnomon or the last row of light.
	HeartOpen time.Duration `table:"heartOpen"`
	// The gnomon sweeps GnomonWidth wide and GnomonHeight tall along the ground at GnomonSpeed in game points per second at dawn; at dusk at DuskGnomonSpeed, DuskSweeps times, SweepGap apart.
	GnomonWindup    time.Duration `table:"gnomonWindup"`
	GnomonDamage    int           `table:"gnomonDamage"`
	GnomonSpeed     float32       `table:"gnomonSpeed"`
	GnomonWidth     int           `table:"gnomonWidth"`
	GnomonHeight    int           `table:"gnomonHeight"`
	DuskGnomonSpeed float32       `table:"duskGnomonSpeed"`
	DuskSweeps      int           `table:"duskSweeps"`
	SweepGap        time.Duration `table:"sweepGap"`
	// The gnomon's shadow lies ShadeHeight tall on the ground and takes ShadeDamage from whoever stands in it outside a dodge every ShadeTick. At dawn it is a band ShadeWidth wide moving from the left wall to the right at ShadeSpeed, over and over; at noon it is NoonShade wide at the gnomon's foot; at dusk it covers the ground but for LitSpots spots LitWidth wide, moving at ShadeSpeed as well.
	ShadeDamage int           `table:"shadeDamage"`
	ShadeTick   time.Duration `table:"shadeTick"`
	ShadeHeight int           `table:"shadeHeight"`
	ShadeWidth  int           `table:"shadeWidth"`
	ShadeSpeed  float32       `table:"shadeSpeed"`
	NoonShade   int           `table:"noonShade"`
	LitSpots    int           `table:"litSpots"`
	LitWidth    int           `table:"litWidth"`
	// The light falls LightRows rows, each of pillars LightWidth wide LightSpacing apart, from the top of the room, burning for LightTime.
	LightWindup  time.Duration `table:"lightWindup"`
	LightDamage  int           `table:"lightDamage"`
	LightRows    int           `table:"lightRows"`
	LightWidth   int           `table:"lightWidth"`
	LightSpacing int           `table:"lightSpacing"`
	LightTime    time.Duration `table:"lightTime"`
	// The marks fire Marks bullets MarkSize across at MarkSpeed in game points per second.
	MarksWindup time.Duration `table:"marksWindup"`
	MarkDamage  int           `table:"markDamage"`
	Marks       int           `table:"marks"`
	MarkSize    int           `table:"markSize"`
	MarkSpeed   float32       `table:"markSpeed"`
	// At noon the dial turns, carrying Platforms platforms PlatformWidth wide round the dial's middle DialRadius away, once every DialTurn.
	Platforms     int           `table:"platforms"`
	PlatformWidth int           `table:"platformWidth"`
	DialRadius    int           `table:"dialRadius"`
	DialTurn      time.Duration `table:"dialTurn"`
	// Stopping time is signalled for StopWindup and holds a hero it catches for Hold.
	StopWindup time.Duration `table:"stopWindup"`
	Hold       time.Duration `table:"hold"`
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
	case MovePeal:
		return b.PealWindup
	case MoveBackflow:
		return b.BackflowWindup
	case MoveScan:
		return b.ScanWindup
	case MoveCross:
		return b.CrossWindup
	case MoveTriangulate:
		return b.TriangulateWindup
	case MoveStomp:
		return b.StompWindup
	case MoveSlam:
		return b.SlamWindup
	case MoveClap:
		return b.ClapWindup
	case MoveGates:
		return b.GateWindup
	case MoveSummon:
		return b.SummonWindup
	case MoveSweep:
		return b.SweepWindup
	case MoveRoots:
		return b.RootWindup
	case MoveScatter:
		return b.ScatterWindup
	case MoveGnomon:
		return b.GnomonWindup
	case MoveLight:
		return b.LightWindup
	case MoveMarks:
		return b.MarksWindup
	case MoveStop:
		return b.StopWindup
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
	case BossTideBell, BossSurveyor, BossFloodgate, BossCanopy, BossSundial:
	default:
		return cellf("behavior", "use tide_bell, surveyor, floodgate, canopy or sundial, or leave it out", "unknown behavior %q", b.Behavior)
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
	if err := b.checkContact(); err != nil {
		return err
	}
	if b.TowerWidth < b.Width || b.TowerHeight < b.Aloft+b.Height {
		return cellf("towerHeight", "make the tower wide and tall enough to hang the bell in", "a %d × %d tower cannot hold a %d × %d bell %d up", b.TowerWidth, b.TowerHeight, b.Width, b.Height, b.Aloft)
	}
	switch b.Behavior {
	case BossSurveyor:
		return b.validateSurveyor()
	case BossFloodgate:
		return b.validateFloodgate()
	case BossCanopy:
		return b.validateCanopy()
	case BossSundial:
		return b.validateSundial()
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
	if b.Uses(MovePeal) {
		if err := positive([]cell{{"pealWindup", float32(b.PealWindup)}, {"pealWaves", float32(b.PealWaves)}, {"pealGap", float32(b.PealGap)}}); err != nil {
			return err
		}
		if b.PealWaves < 2 {
			return cellf("pealWaves", "send two or more, so a high wave follows a low one", "pealWaves %d is fewer than 2", b.PealWaves)
		}
	}
	// The design gives every boss a fixed window to strike in, which the tide bell opens only by sinking after a strike.
	return b.checkPatterns([]string{MoveStrike, MoveEcho, MovePeal, MoveBackflow}, MoveStrike, "include strike, after which the bell sinks open to hits", "the bell")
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
	if b.Uses(MoveCross) && b.CrossWindup <= 0 {
		return cellf("crossWindup", "set it to a positive duration", "crossWindup %v is not positive", b.CrossWindup)
	}
	// The head kneels open to hits only after a stomp, the surveyor's fixed window.
	return b.checkPatterns([]string{MoveScan, MoveCross, MoveTriangulate, MoveStomp}, MoveStomp, "include stomp, after which the head kneels open to hits", "the head")
}

func (b *Boss) validateFloodgate() error {
	if err := positive([]cell{
		{"slamWindup", float32(b.SlamWindup)}, {"slamDamage", float32(b.SlamDamage)}, {"slamWidth", float32(b.SlamWidth)},
		{"slams", float32(b.Slams)}, {"stuck", float32(b.Stuck)}, {"rebuild", float32(b.Rebuild)},
		{"gateWindup", float32(b.GateWindup)}, {"gateDamage", float32(b.GateDamage)}, {"gateSpeed", b.GateSpeed}, {"gateHeight", float32(b.GateHeight)},
		{"summonWindup", float32(b.SummonWindup)}, {"summonCount", float32(b.SummonCount)},
	}); err != nil {
		return err
	}
	if b.Summon == "" {
		return cellf("summon", "name the enemy the summon lets out", "summon is empty")
	}
	if b.SecondPhase <= 0 || b.SecondPhase >= 1 {
		return cellf("secondPhase", "set it between 0 and 1, such as 0.5 for half health", "secondPhase %v is outside 0 to 1", b.SecondPhase)
	}
	if b.Uses(MoveClap) {
		if err := positive([]cell{{"clapWindup", float32(b.ClapWindup)}, {"claps", float32(b.Claps)}, {"clapApart", float32(b.ClapApart)}}); err != nil {
			return err
		}
	}
	// The arms stay stuck and the head down only after a slam, the floodgate's fixed window.
	return b.checkPatterns([]string{MoveSlam, MoveClap, MoveGates, MoveSummon}, MoveSlam, "include slam, after which the head drops open to hits", "the head")
}

func (b *Boss) validateCanopy() error {
	if err := positive([]cell{
		{"sweepWindup", float32(b.SweepWindup)}, {"sweepDamage", float32(b.SweepDamage)}, {"sweepSpeed", b.SweepSpeed},
		{"sweepWidth", float32(b.SweepWidth)}, {"sweepHeight", float32(b.SweepHeight)}, {"droop", float32(b.Droop)},
		{"rootWindup", float32(b.RootWindup)}, {"roots", float32(b.Roots)}, {"rootDamage", float32(b.RootDamage)},
		{"rootWidth", float32(b.RootWidth)}, {"rootHeight", float32(b.RootHeight)}, {"rootTime", float32(b.RootTime)},
		{"scatterWindup", float32(b.ScatterWindup)}, {"scatterCount", float32(b.ScatterCount)}, {"scatterDamage", float32(b.ScatterDamage)},
		{"scatterWidth", float32(b.ScatterWidth)}, {"trunkSpeed", b.TrunkSpeed}, {"claws", float32(b.Claws)},
	}); err != nil {
		return err
	}
	if b.ExtraClaws != 0 && b.ExtraClaws <= b.Claws {
		return cellf("extraClaws", "send more claws than claws, or leave it out", "extraClaws %d is not more than claws %d", b.ExtraClaws, b.Claws)
	}
	if b.Scatter == "" {
		return cellf("scatter", "name the enemy the scatter drops", "scatter is empty")
	}
	if b.Claw == "" {
		return cellf("claw", "name the flying enemy the split sends off as its claws", "claw is empty")
	}
	if b.SecondPhase <= 0 || b.SecondPhase >= 1 {
		return cellf("secondPhase", "set it between 0 and 1, such as 0.5 for half health", "secondPhase %v is outside 0 to 1", b.SecondPhase)
	}
	// The crown droops open to hits only after a sweep, the canopy's fixed window.
	return b.checkPatterns([]string{MoveSweep, MoveRoots, MoveScatter}, MoveSweep, "include sweep, after which the crown droops open to hits", "the crown")
}

func (b *Boss) validateSundial() error {
	if err := positive([]cell{
		{"heartOpen", float32(b.HeartOpen)},
		{"gnomonWindup", float32(b.GnomonWindup)}, {"gnomonDamage", float32(b.GnomonDamage)}, {"gnomonSpeed", b.GnomonSpeed},
		{"gnomonWidth", float32(b.GnomonWidth)}, {"gnomonHeight", float32(b.GnomonHeight)}, {"duskGnomonSpeed", b.DuskGnomonSpeed},
		{"duskSweeps", float32(b.DuskSweeps)}, {"sweepGap", float32(b.SweepGap)},
		{"shadeDamage", float32(b.ShadeDamage)}, {"shadeTick", float32(b.ShadeTick)}, {"shadeHeight", float32(b.ShadeHeight)},
		{"shadeWidth", float32(b.ShadeWidth)}, {"shadeSpeed", b.ShadeSpeed}, {"noonShade", float32(b.NoonShade)},
		{"litSpots", float32(b.LitSpots)}, {"litWidth", float32(b.LitWidth)},
		{"lightWindup", float32(b.LightWindup)}, {"lightDamage", float32(b.LightDamage)}, {"lightRows", float32(b.LightRows)},
		{"lightWidth", float32(b.LightWidth)}, {"lightSpacing", float32(b.LightSpacing)}, {"lightTime", float32(b.LightTime)},
		{"marksWindup", float32(b.MarksWindup)}, {"markDamage", float32(b.MarkDamage)}, {"marks", float32(b.Marks)},
		{"markSize", float32(b.MarkSize)}, {"markSpeed", b.MarkSpeed},
		{"platforms", float32(b.Platforms)}, {"platformWidth", float32(b.PlatformWidth)}, {"dialRadius", float32(b.DialRadius)}, {"dialTurn", float32(b.DialTurn)},
		{"stopWindup", float32(b.StopWindup)}, {"hold", float32(b.Hold)},
	}); err != nil {
		return err
	}
	if b.NoonAt <= 0 || b.NoonAt >= 1 {
		return cellf("noonAt", "set it between 0 and 1, such as 0.67 for two thirds of its health", "noonAt %v is outside 0 to 1", b.NoonAt)
	}
	if b.DuskAt <= 0 || b.DuskAt >= b.NoonAt {
		return cellf("duskAt", "set it above 0 and below noonAt, so dusk follows noon", "duskAt %v is outside 0 to noonAt %v", b.DuskAt, b.NoonAt)
	}
	if len(b.ExtraPattern) > 0 {
		return cellf("extraPattern", "give the sundial its extra moves in extraDuskPattern", "the sundial plays only extraDuskPattern")
	}
	if len(b.Grades) != 3 {
		return cellf("grades", "name three palette stops: dawn, noon and dusk", "%d grades", len(b.Grades))
	}
	// Each hour opens the heart to hits only after its anchor move, the sundial's fixed window.
	for _, h := range []struct {
		field         string
		pattern       []string
		moves         []string
		anchor, after string
	}{
		{"pattern", b.Pattern, []string{MoveGnomon}, MoveGnomon, "a sweep"},
		{"noonPattern", b.NoonPattern, []string{MoveLight, MoveMarks}, MoveLight, "the light"},
		{"duskPattern", b.DuskPattern, []string{MoveGnomon, MoveStop}, MoveGnomon, "a sweep"},
		{"extraDuskPattern", b.ExtraDuskPattern, []string{MoveGnomon, MoveStop}, MoveGnomon, "a sweep"},
	} {
		if h.field == "extraDuskPattern" && len(h.pattern) == 0 {
			continue
		}
		if err := checkMoves(h.field, h.pattern, h.moves); err != nil {
			return err
		}
		if !slices.Contains(h.pattern, h.anchor) {
			return cellf(h.field, "include "+h.anchor+", after which the heart is open to hits", "the hour never opens the heart to hits after %s", h.after)
		}
	}
	return nil
}

// checkContact refuses contact damage that is negative or not below the damage of every move of the boss, the shadow's drain aside.
func (b *Boss) checkContact() error {
	var moves []int
	switch b.Behavior {
	case BossTideBell:
		moves = []int{b.WaveDamage, b.PourDamage}
	case BossSurveyor:
		moves = []int{b.ScanDamage, b.TriangulateDamage, b.StompDamage}
	case BossFloodgate:
		moves = []int{b.SlamDamage, b.GateDamage}
	case BossCanopy:
		moves = []int{b.SweepDamage, b.RootDamage, b.ScatterDamage}
	case BossSundial:
		moves = []int{b.GnomonDamage, b.LightDamage, b.MarkDamage}
	}
	least := slices.Min(moves)
	for _, c := range []struct {
		field string
		v     int
	}{{"contactDamage", b.ContactDamage}, {"footContactDamage", b.FootContactDamage}, {"armContactDamage", b.ArmContactDamage}} {
		if c.v < 0 {
			return cellf(c.field, "set it to zero or more", "%s %d is negative", c.field, c.v)
		}
		if least > 0 && c.v >= least {
			return cellf(c.field, "keep it below the damage of every move", "%s %d is not below the weakest move's %d", c.field, c.v, least)
		}
	}
	return nil
}

// checkPatterns refuses an empty pattern, a pattern or extra pattern naming a move outside moves, and one never playing anchor, the move after which the boss opens core to hits.
func (b *Boss) checkPatterns(moves []string, anchor, fix, core string) error {
	for _, p := range []struct {
		field   string
		pattern []string
	}{{"pattern", b.Pattern}, {"extraPattern", b.ExtraPattern}} {
		if p.field == "extraPattern" && len(p.pattern) == 0 {
			continue
		}
		if err := checkMoves(p.field, p.pattern, moves); err != nil {
			return err
		}
		if !slices.Contains(p.pattern, anchor) {
			return cellf(p.field, fix, "the %s never opens %s to hits", p.field, core)
		}
	}
	return nil
}

// Uses reports whether the boss plays move in any of its patterns, standard or extra.
func (b *Boss) Uses(move string) bool {
	for _, p := range [][]string{b.Pattern, b.ExtraPattern, b.NoonPattern, b.DuskPattern, b.ExtraDuskPattern} {
		if slices.Contains(p, move) {
			return true
		}
	}
	return false
}

// withExtra makes the boss fight with its extra move, as an echo tier with bossMoves plays it.
func (b *Boss) withExtra() {
	if len(b.ExtraPattern) > 0 {
		b.Pattern = b.ExtraPattern
	}
	if len(b.ExtraDuskPattern) > 0 {
		b.DuskPattern = b.ExtraDuskPattern
	}
	if b.ExtraClaws > 0 {
		b.Claws = b.ExtraClaws
	}
}

// checkMoves refuses an empty pattern in field or one naming a move outside moves.
func checkMoves(field string, pattern, moves []string) error {
	if len(pattern) == 0 {
		return cellf(field, "list the moves it repeats", "%s is empty", field)
	}
	for _, m := range pattern {
		if !slices.Contains(moves, m) {
			return cellf(field, "use the moves of its behavior: "+joinMoves(moves), "unknown move %q", m)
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
