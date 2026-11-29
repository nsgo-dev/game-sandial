package content

import (
	"strings"
	"time"

	"github.com/nsgo-dev/game/pkg/loaderr"
	"github.com/nsgo-dev/game/pkg/platformer"
)

// Player is the protagonist's one-row table, data/player.yaml: base stats, which no unlock raises, and how the body moves.
type Player struct {
	Health int `table:"health"`
	// DodgeInvulnerable is how long a dodge ignores hits, and PerfectDodgeWindow how close before a hit a dodge counts as perfect.
	DodgeCooldown      time.Duration `table:"dodgeCooldown"`
	DodgeInvulnerable  time.Duration `table:"dodgeInvulnerable"`
	PerfectDodgeWindow time.Duration `table:"perfectDodgeWindow"`
	// AutoFaceRange is how near an enemy must be, in game points, for an attack to turn the player toward it.
	AutoFaceRange int `table:"autoFaceRange"`
	// StartWeapon is the id of the weapon every run starts with.
	StartWeapon string `table:"startWeapon"`
	// Width and Height are the collision box in game points.
	Width  int `table:"width"`
	Height int `table:"height"`

	// The rest are the platformer controller's tunables, as platformer.Config documents them.
	CoyoteTime      time.Duration `table:"coyoteTime"`
	JumpBuffer      time.Duration `table:"jumpBuffer"`
	JumpSpeed       float32       `table:"jumpSpeed"`
	JumpCut         float32       `table:"jumpCut"`
	JumpCutMinSpeed float32       `table:"jumpCutMinSpeed"`
	Gravity         float32       `table:"gravity"`
	MaxFallSpeed    float32       `table:"maxFallSpeed"`
	RunSpeed        float32       `table:"runSpeed"`
	GroundAccel     float32       `table:"groundAccel"`
	GroundDecel     float32       `table:"groundDecel"`
	AirAccel        float32       `table:"airAccel"`
	WallSlideSpeed  float32       `table:"wallSlideSpeed"`
	WallCoyoteTime  time.Duration `table:"wallCoyoteTime"`
	WallJumpSpeedX  float32       `table:"wallJumpSpeedX"`
	WallJumpSpeedY  float32       `table:"wallJumpSpeedY"`
	WallJumpLock    time.Duration `table:"wallJumpLock"`
}

func (p *Player) movement() platformer.Config {
	return platformer.Config{
		Version:         platformer.CurrentVersion,
		CoyoteTime:      p.CoyoteTime,
		JumpBuffer:      p.JumpBuffer,
		JumpSpeed:       p.JumpSpeed,
		JumpCut:         p.JumpCut,
		JumpCutMinSpeed: p.JumpCutMinSpeed,
		Gravity:         p.Gravity,
		MaxFallSpeed:    p.MaxFallSpeed,
		RunSpeed:        p.RunSpeed,
		GroundAccel:     p.GroundAccel,
		GroundDecel:     p.GroundDecel,
		AirAccel:        p.AirAccel,
		WallSlideSpeed:  p.WallSlideSpeed,
		WallCoyoteTime:  p.WallCoyoteTime,
		WallJumpSpeedX:  p.WallJumpSpeedX,
		WallJumpSpeedY:  p.WallJumpSpeedY,
		WallJumpLock:    p.WallJumpLock,
	}
}

func (p *Player) validate() error {
	if p.Health <= 0 {
		return cellf("health", "set health to a positive number", "health %d is not positive", p.Health)
	}
	for _, d := range []struct {
		field string
		v     time.Duration
	}{{"dodgeCooldown", p.DodgeCooldown}, {"dodgeInvulnerable", p.DodgeInvulnerable}, {"perfectDodgeWindow", p.PerfectDodgeWindow}} {
		if d.v <= 0 {
			return cellf(d.field, "set it to a positive duration such as 300ms", "%s %v is not positive", d.field, d.v)
		}
	}
	if p.DodgeInvulnerable > p.DodgeCooldown {
		return cellf("dodgeInvulnerable", "keep it within dodgeCooldown", "dodgeInvulnerable %v outlasts dodgeCooldown %v, so the player could stay invulnerable", p.DodgeInvulnerable, p.DodgeCooldown)
	}
	if p.AutoFaceRange <= 0 {
		return cellf("autoFaceRange", "set it to a positive number of game points", "autoFaceRange %d is not positive", p.AutoFaceRange)
	}
	if p.StartWeapon == "" {
		return cellf("startWeapon", "name a weapon of weapons.yaml", "startWeapon is empty")
	}
	if p.Width <= 0 || p.Height <= 0 {
		return cellf("width", "set width and height to positive numbers", "size %dx%d is not positive", p.Width, p.Height)
	}
	if err := p.movement().Validate(); err != nil {
		// The controller names its tunables in snake_case; the table spells them in camelCase.
		if le, ok := loaderr.As(err); ok && le.Field != "" {
			return cellf(camel(le.Field), le.Fix, "%s", le.Problem)
		}
		return err
	}
	return nil
}

// camel turns snake_case into camelCase: wall_jump_speed_x becomes wallJumpSpeedX.
func camel(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}
