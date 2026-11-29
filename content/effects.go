package content

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Effect is what a relic or a set tier does: a kind, whose logic is code, and the parameters the kind reads. A row leaves out the parameters its kind does not read.
type Effect struct {
	Kind string `table:"effect"`
	// Amount is a fraction, such as 0.15 for 15%, unless the kind counts flat points, such as health.
	Amount float64 `table:"amount"`
	// Chance is the probability, from 0 to 1, that the effect fires.
	Chance float64 `table:"chance"`
	// Count is how many of something the effect gives, such as rust stacks or extra choices.
	Count int `table:"count"`
	// Limit is a cap the effect sets, such as the most stacks.
	Limit int `table:"limit"`
	// Threshold is a fraction of the player's health below which the effect holds.
	Threshold float64 `table:"threshold"`
	// Duration is how long the effect lasts once it fires, Window how long after its trigger it can fire, and Interval how often it repeats.
	Duration time.Duration `table:"duration"`
	Window   time.Duration `table:"window"`
	Interval time.Duration `table:"interval"`
	// Damage is flat damage the effect deals to each enemy it reaches, and Radius how far from its center, in game points, it reaches.
	Damage int `table:"damage"`
	Radius int `table:"radius"`
	// Speed is a speed in game points per second, such as a knockback or a fall speed.
	Speed float32 `table:"speed"`
}

// param is one parameter column of Effect.
type param uint16

const (
	pAmount param = 1 << iota
	pChance
	pCount
	pLimit
	pThreshold
	pDuration
	pWindow
	pInterval
	pDamage
	pRadius
	pSpeed
	// pFlat marks a kind whose Amount counts points rather than a fraction.
	pFlat
)

var paramNames = []struct {
	p    param
	name string
}{
	{pAmount, "amount"}, {pChance, "chance"}, {pCount, "count"}, {pLimit, "limit"},
	{pThreshold, "threshold"}, {pDuration, "duration"}, {pWindow, "window"}, {pInterval, "interval"},
	{pDamage, "damage"}, {pRadius, "radius"}, {pSpeed, "speed"},
}

// effectKinds are the effects the tables may name, with the parameters each reads. sim has the code of every kind the starting relics and the set tiers name, which its tests keep so; the kinds of the relics unlocks add get theirs with the unlocks.
var effectKinds = map[string]param{
	// Sand
	"dodge_attack_slow":      pWindow | pAmount | pDuration,
	"slowed_attack_interval": pAmount,
	"skill_dust_slow":        pAmount | pDuration | pRadius,
	"crit_vs_slowed":         pAmount,
	"heal_on_slowed_kill":    pAmount | pFlat,
	"room_sand_traps":        pCount | pDuration,
	"slow_stacks":            pLimit | pDuration,
	"skill_slow":             pAmount | pDuration,
	"attack_slow":            pAmount | pDuration,
	"damage_vs_slowed":       pAmount,
	"dodge_quicksand":        pRadius | pWindow | pDuration,
	// Rust
	"attack_rust_chance":    pChance | pCount,
	"rust_damage":           pAmount,
	"damage_vs_machines":    pAmount,
	"rust_vs_shielded":      pCount,
	"dodge_rust_burst":      pCount | pRadius,
	"parts_on_machine_kill": pCount,
	"rust_cap":              pLimit,
	"rust_pulse":            pInterval | pCount,
	"attack_rust":           pCount,
	"rust_break_armor":      pLimit,
	"rust_death_spread":     pRadius,
	// Wind
	"jump_height":          pAmount,
	"glide":                pSpeed,
	"air_attack_whirlwind": pRadius | pSpeed,
	"dodge_cooldown":       pAmount,
	"landing_impact":       pSpeed | pDamage | pRadius,
	"move_speed":           pAmount,
	"damage_after_dodge":   pWindow | pAmount,
	"air_kill_refresh":     0,
	"air_dodges":           pCount,
	"air_damage":           pAmount,
	"dodge_through_damage": pDamage,
	// Salt
	"max_health":           pAmount | pFlat,
	"damage_taken":         pAmount,
	"perfect_dodge_window": pAmount,
	"heal_on_shell_break":  pAmount | pFlat,
	"still_damage_taken":   pWindow | pAmount,
	"reflect_projectiles":  pChance,
	"shell_cap":            pLimit,
	"damage_with_shell":    pAmount,
	"room_shell":           pCount,
	"shell_shards":         pDamage | pRadius,
	"perfect_dodge_shell":  0,
	// Gnomon
	"skill_cooldown":            pAmount,
	"attack_skill_cooldown":     pDuration,
	"first_skill_damage":        pAmount,
	"damage_taken_after_skill":  pWindow | pAmount,
	"skill_multi_hit_refund":    pCount | pAmount,
	"perfect_dodge_slow_time":   pDuration,
	"skill_charges":             pLimit,
	"low_health_skill_cooldown": pThreshold | pAmount,
	"skill_slow_nearby":         pAmount | pDuration | pRadius,
	"skill_echo":                pInterval,
	// Scavenge
	"parts_gain":         pAmount,
	"reroll_cost":        pAmount,
	"reveal_branches":    0,
	"zone_interest":      pAmount | pLimit,
	"extra_branches":     pCount,
	"damage_per_relics":  pCount | pAmount,
	"chest_extra_choice": pChance | pCount,
	"run_end_memories":   pCount,
	"shop_discount":      pAmount | pCount,
	"extra_relic_choice": pCount,
	// Cross-tag
	"slowed_rust":                pCount | pInterval,
	"skill_sandstorm":            pDuration,
	"slow_attackers":             pDuration,
	"dust_trail":                 0,
	"air_attack_rust":            pCount,
	"air_dodge_shell":            pCount,
	"dodge_skill_cooldown":       pDuration,
	"shell_break_skill_cooldown": pDuration,
	"parts_on_rusted_kill":       pCount,
	"shop_shell":                 pAmount,
	// Merge: the relic's two tags count as one, at the larger of their counts.
	"merge_tags": 0,
}

// EffectKinds returns the effect kinds the tables may name, sorted.
func EffectKinds() []string {
	kinds := make([]string, 0, len(effectKinds))
	for k := range effectKinds {
		kinds = append(kinds, k)
	}
	slices.Sort(kinds)
	return kinds
}

// set reports which parameters e sets.
func (e *Effect) set() param {
	var p param
	for _, f := range []struct {
		p  param
		on bool
	}{
		{pAmount, e.Amount != 0}, {pChance, e.Chance != 0}, {pCount, e.Count != 0}, {pLimit, e.Limit != 0},
		{pThreshold, e.Threshold != 0}, {pDuration, e.Duration != 0}, {pWindow, e.Window != 0}, {pInterval, e.Interval != 0},
		{pDamage, e.Damage != 0}, {pRadius, e.Radius != 0}, {pSpeed, e.Speed != 0},
	} {
		if f.on {
			p |= f.p
		}
	}
	return p
}

func (e *Effect) validate() error {
	want, ok := effectKinds[e.Kind]
	if !ok {
		return cellf("effect", "use one of the kinds content.EffectKinds lists, or add the kind first", "unknown effect kind %q", e.Kind)
	}
	got := e.set()
	for _, n := range paramNames {
		switch {
		case want&n.p != 0 && got&n.p == 0:
			return cellf(n.name, fmt.Sprintf("set %s, which %s reads", n.name, e.Kind), "%s needs %s (it reads %s)", e.Kind, n.name, want.names())
		case want&n.p == 0 && got&n.p != 0:
			return cellf(n.name, fmt.Sprintf("remove %s, which %s does not read", n.name, e.Kind), "%s does not read %s (it reads %s)", e.Kind, n.name, want.names())
		}
	}
	switch {
	case e.Amount < 0 || (want&pFlat == 0 && e.Amount > 1):
		return cellf("amount", "write a fraction from 0 to 1, such as 0.15 for 15%", "amount %v is outside 0 to 1", e.Amount)
	case e.Chance < 0 || e.Chance > 1:
		return cellf("chance", "write a probability from 0 to 1", "chance %v is outside 0 to 1", e.Chance)
	case e.Threshold < 0 || e.Threshold > 1:
		return cellf("threshold", "write a fraction of health from 0 to 1", "threshold %v is outside 0 to 1", e.Threshold)
	case e.Count < 0:
		return cellf("count", "set it to a positive number", "count %d is negative", e.Count)
	case e.Limit < 0:
		return cellf("limit", "set it to a positive number", "limit %d is negative", e.Limit)
	case e.Duration < 0:
		return cellf("duration", "set it to a positive duration", "duration %v is negative", e.Duration)
	case e.Window < 0:
		return cellf("window", "set it to a positive duration", "window %v is negative", e.Window)
	case e.Interval < 0:
		return cellf("interval", "set it to a positive duration", "interval %v is negative", e.Interval)
	case e.Damage < 0:
		return cellf("damage", "set it to a positive number", "damage %d is negative", e.Damage)
	case e.Radius < 0:
		return cellf("radius", "set it to a positive number of game points", "radius %d is negative", e.Radius)
	case e.Speed < 0:
		return cellf("speed", "set it to a positive speed", "speed %v is negative", e.Speed)
	}
	return nil
}

func (p param) names() string {
	var out []string
	for _, n := range paramNames {
		if p&n.p != 0 {
			out = append(out, n.name)
		}
	}
	if len(out) == 0 {
		return "no parameters"
	}
	return strings.Join(out, ", ")
}

// describe fills text's placeholders, such as {amount} or {duration}, with e's parameters as a player reads them: fractions as percentages and durations in seconds. It reports a placeholder that names no parameter e's kind reads.
func (e *Effect) describe(text string) (string, error) {
	want := effectKinds[e.Kind]
	var b strings.Builder
	for {
		open := strings.IndexByte(text, '{')
		if open < 0 {
			b.WriteString(text)
			return b.String(), nil
		}
		end := strings.IndexByte(text[open:], '}')
		if end < 0 {
			return "", fmt.Errorf("an unclosed { in %q", text)
		}
		name := text[open+1 : open+end]
		v, ok := e.param(name, want)
		if !ok {
			return "", fmt.Errorf("{%s} names no parameter %s reads (it reads %s)", name, e.Kind, want.names())
		}
		b.WriteString(text[:open])
		b.WriteString(v)
		text = text[open+end+1:]
	}
}

// param returns the parameter called name as a player reads it, if want holds it.
func (e *Effect) param(name string, want param) (string, bool) {
	var p param
	for _, n := range paramNames {
		if n.name == name {
			p = n.p
		}
	}
	if p == 0 || want&p == 0 {
		return "", false
	}
	percent := func(v float64) string { return strconv.FormatFloat(v*100, 'f', -1, 64) + "%" }
	seconds := func(d time.Duration) string { return strconv.FormatFloat(d.Seconds(), 'f', -1, 64) }
	switch p {
	case pAmount:
		if want&pFlat != 0 {
			return strconv.FormatFloat(e.Amount, 'f', -1, 64), true
		}
		return percent(e.Amount), true
	case pChance:
		return percent(e.Chance), true
	case pThreshold:
		return percent(e.Threshold), true
	case pCount:
		return strconv.Itoa(e.Count), true
	case pLimit:
		return strconv.Itoa(e.Limit), true
	case pDamage:
		return strconv.Itoa(e.Damage), true
	case pRadius:
		return strconv.Itoa(e.Radius), true
	case pSpeed:
		return strconv.FormatFloat(float64(e.Speed), 'f', -1, 32), true
	case pDuration:
		return seconds(e.Duration), true
	case pWindow:
		return seconds(e.Window), true
	}
	return seconds(e.Interval), true
}
