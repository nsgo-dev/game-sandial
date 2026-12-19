package content

import (
	"math"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-game/pkg/loaderr"
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/platformer"
)

// Player is the protagonist's one-row table, data/player.yaml: base stats, which no unlock raises, and how the body moves.
type Player struct {
	Health int `table:"health"`
	// DodgeInvulnerable is how long a dodge ignores hits, and PerfectDodgeWindow how close before a hit a dodge counts as perfect.
	DodgeCooldown      time.Duration `table:"dodgeCooldown"`
	DodgeInvulnerable  time.Duration `table:"dodgeInvulnerable"`
	PerfectDodgeWindow time.Duration `table:"perfectDodgeWindow"`
	// The dodge dashes DashDistance game points at DashSpeed, in game points per second, all within its invulnerable time.
	DashDistance int     `table:"dashDistance"`
	DashSpeed    float32 `table:"dashSpeed"`
	// HurtInvulnerable is how long the hero ignores hits after one lands.
	HurtInvulnerable time.Duration `table:"hurtInvulnerable"`
	// BounceSpeed is how fast, in game points per second, a down strike landing on something sends the hero up, and BounceShotReach how far below the hero's middle a down shot must land to bounce it.
	BounceSpeed     float32 `table:"bounceSpeed"`
	BounceShotReach int     `table:"bounceShotReach"`
	// AimThreshold is how far up or down, from 0 to 1, the stick must be held for an attack to strike up or down.
	AimThreshold float32 `table:"aimThreshold"`
	// StartWeapon is the id of the weapon every run starts with.
	StartWeapon string `table:"startWeapon"`
	// Width and Height are the collision box in game points.
	Width  int `table:"width"`
	Height int `table:"height"`
	// AirJumps is how many jumps the hero makes in the air before it lands, each rising at AirJumpSpeed.
	AirJumps     int     `table:"airJumps"`
	AirJumpSpeed float32 `table:"airJumpSpeed"`
	// LedgeReach is how far above its head the airborne hero catches the top of a ledge in front of it, and LedgeClimb how long pulling up onto it takes.
	LedgeReach int           `table:"ledgeReach"`
	LedgeClimb time.Duration `table:"ledgeClimb"`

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
	}{{"dodgeCooldown", p.DodgeCooldown}, {"dodgeInvulnerable", p.DodgeInvulnerable}, {"perfectDodgeWindow", p.PerfectDodgeWindow}, {"hurtInvulnerable", p.HurtInvulnerable}} {
		if d.v <= 0 {
			return cellf(d.field, "set it to a positive duration such as 300ms", "%s %v is not positive", d.field, d.v)
		}
	}
	if p.DodgeInvulnerable > p.DodgeCooldown {
		return cellf("dodgeInvulnerable", "keep it within dodgeCooldown", "dodgeInvulnerable %v outlasts dodgeCooldown %v, so the player could stay invulnerable", p.DodgeInvulnerable, p.DodgeCooldown)
	}
	if p.DashDistance <= 0 || p.DashSpeed <= 0 {
		return cellf("dashDistance", "set dashDistance and dashSpeed to positive numbers", "dash of %d points at %v is not positive", p.DashDistance, p.DashSpeed)
	}
	if n, _ := p.Dash(); time.Duration(n)*StepDuration > p.DodgeInvulnerable {
		return cellf("dashSpeed", "raise it or shorten dashDistance", "the dash lasts %v, past dodgeInvulnerable %v, so it would end vulnerable", time.Duration(n)*StepDuration, p.DodgeInvulnerable)
	}
	if p.BounceSpeed <= 0 || p.BounceShotReach <= 0 {
		return cellf("bounceSpeed", "set bounceSpeed and bounceShotReach to positive numbers", "bounce of %v within %d points is not positive", p.BounceSpeed, p.BounceShotReach)
	}
	if p.AimThreshold <= 0 || p.AimThreshold > 1 {
		return cellf("aimThreshold", "set it above 0 and at most 1, such as 0.5", "aimThreshold %v is out of range", p.AimThreshold)
	}
	if p.StartWeapon == "" {
		return cellf("startWeapon", "name a weapon of weapons.yaml", "startWeapon is empty")
	}
	if p.Width <= 0 || p.Height <= 0 {
		return cellf("width", "set width and height to positive numbers", "size %dx%d is not positive", p.Width, p.Height)
	}
	if p.AirJumps < 0 || p.AirJumps > 0 && p.AirJumpSpeed <= 0 {
		return cellf("airJumps", "set airJumps to zero or more, and airJumpSpeed to a positive number", "%d air jumps at %v cannot rise", p.AirJumps, p.AirJumpSpeed)
	}
	if p.LedgeReach < 0 || p.LedgeClimb < 0 {
		return cellf("ledgeReach", "set ledgeReach and ledgeClimb to zero or more", "ledge reach %d over %v is negative", p.LedgeReach, p.LedgeClimb)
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

// Dash returns how many fixed steps a dash lasts and how far it carries the hero each step: DashDistance at DashSpeed, rounded to whole steps.
func (p *Player) Dash() (steps int, perStep float32) {
	steps = max(1, int(math.Round(float64(p.DashDistance)/float64(p.DashSpeed)*StepRate)))
	return steps, float32(p.DashDistance) / float32(steps)
}

// DashStep moves ch through step i of a dash toward the unit direction dx, dy, dy positive down, ignoring gravity. Its last step leaves the hero running at runSpeed along dx, and still falling only after a dash down.
func (p *Player) DashStep(ch *physics.CharacterBody, grid physics.TileGrid, dx, dy float32, i int, runSpeed float32) {
	n, per := p.Dash()
	b := ch.Body
	b.VX, b.VY = dx*per*StepRate, dy*per*StepRate
	ch.Move(grid, nil, nil, StepDuration)
	if i == n-1 {
		b.VX, b.VY = dx*runSpeed, max(0, dy)*runSpeed
	}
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
