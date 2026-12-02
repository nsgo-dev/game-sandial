package content

import (
	"fmt"
	"time"
)

// The skill kinds sim implements; a weapon whose skill is empty has none yet.
const (
	// SkillBoomerang is the salvage knife's skill: hop back while throwing a blade that flies out and returns.
	SkillBoomerang = "boomerang"
	// SkillPoleVault is the survey pole's skill: leap high forward and stab the ground on landing.
	SkillPoleVault = "pole_vault"
	// SkillPiercingArrow is the longbow's skill: charge, then loose an arrow through every foe in its row.
	SkillPiercingArrow = "piercing_arrow"
	// SkillGroundSlam is the wreck hammer's skill: slam the ground and send shockwaves both left and right.
	SkillGroundSlam = "ground_slam"
	// SkillFlyingHook is the hook chain's skill: throw a hook to a wall or an enemy and pull the hero to it.
	SkillFlyingHook = "flying_hook"
	// SkillEcho is the gnomon blade's skill: leave an afterimage where the hero stands, which repeats the basic attacks the hero makes next a little later.
	SkillEcho = "echo"
)

var skillKinds = map[string]bool{
	SkillBoomerang: true, SkillPoleVault: true, SkillPiercingArrow: true,
	SkillGroundSlam: true, SkillFlyingHook: true, SkillEcho: true,
}

// AttackArrow is the kind of basic attack that looses an arrow where the hero faces instead of striking in front, and lets the hero move while it shoots. A weapon whose attack is empty strikes in front.
const AttackArrow = "arrow"

// Weapon is a row of data/weapons.yaml: one of the weapons a run holds one of at a time, with its own skill.
type Weapon struct {
	ID   string `table:"id"`
	Name string `table:"name"`
	// Text is what choices and shops say the weapon does; every weapon with a skill, which runs may offer, needs one.
	Text string `table:"text"`
	// Attack names the kind of the basic attack.
	Attack string `table:"attack"`
	// Damage, Knockback and HitStop hold one entry for each hit of the basic combo, in order. Knockback is the speed a hit sends its target off at, in game points per second.
	Damage    []int           `table:"damage"`
	Knockback []float32       `table:"knockback"`
	HitStop   []time.Duration `table:"hitStop"`
	// AttackInterval is one hit from its start to when the next can start: Windup, then Active, when its hitbox strikes, then recovery.
	AttackInterval time.Duration `table:"attackInterval"`
	Windup         time.Duration `table:"windup"`
	Active         time.Duration `table:"active"`
	// ComboWindow is how long after a hit an attack press still continues the combo, and ComboEndLag the extra recovery after its last hit.
	ComboWindow time.Duration `table:"comboWindow"`
	ComboEndLag time.Duration `table:"comboEndLag"`
	// Reach is how far in front of the player the hitbox extends, and HitHeight how tall it is, in game points. An arrow flies Reach before it falls, is HitHeight on a side and flies at ShotSpeed, in game points per second.
	Reach     int     `table:"reach"`
	HitHeight int     `table:"hitHeight"`
	ShotSpeed float32 `table:"shotSpeed"`
	// The up strike, attacking with the stick held up, and the down strike, with it held down in the air, are single hits of the basic attack's timing and first hit stop. Each strikes Reach beyond the hero's top or bottom, Width wide about its middle; an arrow weapon shoots an arrow Width on a side that flies Reach up or down.
	UpDamage      int     `table:"upDamage"`
	UpKnockback   float32 `table:"upKnockback"`
	UpReach       int     `table:"upReach"`
	UpWidth       int     `table:"upWidth"`
	DownDamage    int     `table:"downDamage"`
	DownKnockback float32 `table:"downKnockback"`
	DownReach     int     `table:"downReach"`
	DownWidth     int     `table:"downWidth"`

	// Skill names the kind of the weapon's skill; the skill columns hold its parameters.
	Skill          string        `table:"skill"`
	SkillDamage    int           `table:"skillDamage"`
	SkillCooldown  time.Duration `table:"skillCooldown"`
	SkillKnockback float32       `table:"skillKnockback"`
	SkillHitStop   time.Duration `table:"skillHitStop"`
	// SkillHopX and SkillHopY are the speeds of the boomerang's hop back or the vault's leap forward, in game points per second.
	SkillHopX float32 `table:"skillHopX"`
	SkillHopY float32 `table:"skillHopY"`
	// SkillSpeed is how fast the thrown blade or the piercing arrow flies, SkillRange how far it goes and SkillSize the side of its square hitbox. The vault's stab strikes SkillRange wide and SkillSize tall about where the hero lands.
	SkillSpeed float32 `table:"skillSpeed"`
	SkillRange int     `table:"skillRange"`
	SkillSize  int     `table:"skillSize"`
	// SkillCharge is how long the piercing arrow charges, the hero standing still, before it flies.
	SkillCharge time.Duration `table:"skillCharge"`
	// SkillRecord is how long after the echo is left the afterimage takes in the hero's basic attacks, and SkillDelay how long after the hero it repeats each, with the hit's numbers and SkillHitStop.
	SkillRecord time.Duration `table:"skillRecord"`
	SkillDelay  time.Duration `table:"skillDelay"`
	// PullMaxSize is the largest enemy width and height, in game points, the basic attack pulls toward the hero at up to PullSpeed, in game points per second; both are zero for a weapon that knocks back.
	PullMaxSize int     `table:"pullMaxSize"`
	PullSpeed   float32 `table:"pullSpeed"`
	// ShellBreak multiplies what its hits deal to a shell, such as the salt shell beast's, for a weapon that breaks shields; a weapon without one deals its damage.
	ShellBreak float64 `table:"shellBreak"`
	// Placeholder marks numbers design.md leaves open, kept until bots tune them.
	Placeholder bool `table:"placeholder"`
}

func (w *Weapon) id() string { return w.ID }

// Hits returns how many hits the basic combo has.
func (w *Weapon) Hits() int { return len(w.Damage) }

func (w *Weapon) validate() error {
	if err := checkID(w.ID); err != nil {
		return err
	}
	if w.Name == "" {
		return cellf("name", "give the weapon a name", "name is empty")
	}
	if len(w.Damage) == 0 {
		return cellf("damage", "list the damage of each hit of the combo, such as [10, 10, 16]", "damage is empty")
	}
	for i, d := range w.Damage {
		if d <= 0 {
			return cellf("damage", "set every hit to a positive number", "hit %d deals %d", i+1, d)
		}
	}
	for _, f := range []struct {
		field string
		n     int
	}{{"knockback", len(w.Knockback)}, {"hitStop", len(w.HitStop)}} {
		if f.n != len(w.Damage) {
			return cellf(f.field, "give one entry for each hit listed in damage", "%s has %d entries for %d hits", f.field, f.n, len(w.Damage))
		}
	}
	if w.ShellBreak < 0 {
		return cellf("shellBreak", "set it to zero or more, such as 4 for a weapon that breaks shields", "shellBreak %v is negative", w.ShellBreak)
	}
	if w.PullMaxSize < 0 || w.PullSpeed < 0 {
		return cellf("pullMaxSize", "set pullMaxSize and pullSpeed to zero or more", "pullMaxSize %d or pullSpeed %v is negative", w.PullMaxSize, w.PullSpeed)
	}
	if (w.PullMaxSize > 0) != (w.PullSpeed > 0) {
		return cellf("pullSpeed", "set both pullMaxSize and pullSpeed to positive numbers, or leave both zero", "pullMaxSize %d and pullSpeed %v must be set together", w.PullMaxSize, w.PullSpeed)
	}
	for i := range w.Damage {
		if w.Knockback[i] < 0 {
			return cellf("knockback", "set it to zero or more", "hit %d knockback %v is negative", i+1, w.Knockback[i])
		}
		if w.HitStop[i] < 0 {
			return cellf("hitStop", "set it to zero or more", "hit %d hit stop %v is negative", i+1, w.HitStop[i])
		}
	}
	for _, f := range []struct {
		field string
		v     int
	}{{"reach", w.Reach}, {"hitHeight", w.HitHeight}, {"upDamage", w.UpDamage}, {"upReach", w.UpReach}, {"upWidth", w.UpWidth}, {"downDamage", w.DownDamage}, {"downReach", w.DownReach}, {"downWidth", w.DownWidth}} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive number", "%s %d is not positive", f.field, f.v)
		}
	}
	for _, f := range []struct {
		field string
		v     time.Duration
	}{{"attackInterval", w.AttackInterval}, {"windup", w.Windup}, {"active", w.Active}, {"skillCooldown", w.SkillCooldown}} {
		if f.v <= 0 {
			return cellf(f.field, "set it to a positive duration such as 250ms", "%s %v is not positive", f.field, f.v)
		}
	}
	if w.ComboWindow < 0 || w.ComboEndLag < 0 {
		return cellf("comboWindow", "set comboWindow and comboEndLag to zero or more", "comboWindow %v or comboEndLag %v is negative", w.ComboWindow, w.ComboEndLag)
	}
	if w.Windup+w.Active >= w.AttackInterval {
		return cellf("attackInterval", "make it longer than windup plus active", "attackInterval %v leaves no recovery after windup %v and active %v", w.AttackInterval, w.Windup, w.Active)
	}
	if w.UpKnockback < 0 || w.DownKnockback < 0 {
		return cellf("upKnockback", "set upKnockback and downKnockback to zero or more", "upKnockback %v or downKnockback %v is negative", w.UpKnockback, w.DownKnockback)
	}
	if w.SkillDamage < 0 || w.SkillKnockback < 0 || w.SkillHitStop < 0 {
		return cellf("skillDamage", "set skillDamage, skillKnockback and skillHitStop to zero or more", "a skill number is negative")
	}
	if w.Attack != "" && w.Attack != AttackArrow {
		return cellf("attack", fmt.Sprintf("use %s or leave it empty for a strike in front", AttackArrow), "unknown attack kind %q", w.Attack)
	}
	if w.Attack == AttackArrow && w.ShotSpeed <= 0 {
		return cellf("shotSpeed", "set it to a positive number", "an %s attack needs a positive shotSpeed, not %v", AttackArrow, w.ShotSpeed)
	}
	if w.Skill != "" && !skillKinds[w.Skill] {
		return cellf("skill", fmt.Sprintf("use a skill sim implements, such as %s, or leave it empty", SkillBoomerang), "unknown skill kind %q", w.Skill)
	}
	if w.Skill != "" && w.Text == "" {
		return cellf("text", "say what the weapon and its skill do", "a weapon with a skill has no text")
	}
	for _, f := range []struct {
		field string
		v     time.Duration
	}{{"skillCharge", w.SkillCharge}, {"skillRecord", w.SkillRecord}, {"skillDelay", w.SkillDelay}} {
		if f.v < 0 {
			return cellf(f.field, "set it to zero or a positive duration", "%s %v is negative", f.field, f.v)
		}
	}
	need := map[string][]string{
		SkillBoomerang:     {"skillHopX", "skillHopY", "skillSpeed", "skillRange", "skillSize"},
		SkillPoleVault:     {"skillHopX", "skillHopY", "skillRange", "skillSize"},
		SkillPiercingArrow: {"skillSpeed", "skillRange", "skillSize", "skillCharge"},
		SkillGroundSlam:    {"skillSpeed", "skillRange", "skillSize"},
		SkillFlyingHook:    {"skillSpeed", "skillRange", "skillSize"},
		SkillEcho:          {"skillRecord", "skillDelay"},
	}[w.Skill]
	values := map[string]float64{
		"skillHopX": float64(w.SkillHopX), "skillHopY": float64(w.SkillHopY), "skillSpeed": float64(w.SkillSpeed),
		"skillRange": float64(w.SkillRange), "skillSize": float64(w.SkillSize), "skillCharge": w.SkillCharge.Seconds(),
		"skillRecord": w.SkillRecord.Seconds(), "skillDelay": w.SkillDelay.Seconds(),
	}
	for _, field := range need {
		if values[field] <= 0 {
			return cellf(field, "set it to a positive number", "%s needs a positive %s, not %v", w.Skill, field, values[field])
		}
	}
	return nil
}

// Offered reports whether runs may offer the weapon in rewards and shops: every weapon whose skill sim implements, until unlocks gate them.
func (w *Weapon) Offered() bool { return w.Skill != "" }

// BreaksShield reports whether the weapon's hits break front shields and wear shells down faster.
func (w *Weapon) BreaksShield() bool { return w.ShellBreak > 0 }

// ShellFactor returns how many times its damage the weapon's hits deal to a shell.
func (w *Weapon) ShellFactor() float64 {
	if w.ShellBreak > 0 {
		return w.ShellBreak
	}
	return 1
}
