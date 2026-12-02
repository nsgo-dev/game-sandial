package sim

// The names of the actions and axes of the input map in game.yaml, which players and bots both press.
const (
	AxisMoveX    = "move"
	AxisMoveY    = "move_y"
	ActionJump   = "jump"
	ActionAttack = "attack"
	ActionDodge  = "dodge"
	ActionSkill  = "skill"
)

// Input is what a player or a bot holds during one step: the stick, positive right and up, and the four buttons.
type Input struct {
	MoveX  float32 `json:"moveX,omitempty"`
	MoveY  float32 `json:"moveY,omitempty"`
	Jump   bool    `json:"jump,omitempty"`
	Attack bool    `json:"attack,omitempty"`
	Dodge  bool    `json:"dodge,omitempty"`
	Skill  bool    `json:"skill,omitempty"`
}

// Source is anything that reads held actions and axes by name, such as the game's input.Actions or a playtest bot's replay.ActionSource.
type Source interface {
	Pressed(name string) bool
	Axis(name string) float64
}

// ReadInput samples src into an Input.
func ReadInput(src Source) Input {
	return Input{
		MoveX:  float32(src.Axis(AxisMoveX)),
		MoveY:  float32(src.Axis(AxisMoveY)),
		Jump:   src.Pressed(ActionJump),
		Attack: src.Pressed(ActionAttack),
		Dodge:  src.Pressed(ActionDodge),
		Skill:  src.Pressed(ActionSkill),
	}
}
