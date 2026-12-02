package content

import (
	"math"
	"slices"
	"testing"
)

func TestEachEchoTierAddsItsRestrictionOnTopOfThoseBefore(t *testing.T) {
	c := Default()
	if c.MaxEcho() != 9 {
		t.Fatalf("the table holds %d echo tiers, want 9", c.MaxEcho())
	}
	std, err := c.AtEcho(0)
	if err != nil {
		t.Fatal(err)
	}
	if std.Enemies[0].Health != c.Enemies[0].Health || std.Economy.CampHeal != c.Economy.CampHeal || std.Echo.DamageTaken != 1 {
		t.Errorf("standard changes the tables: %+v", std.Echo)
	}
	at := func(n int) *Content {
		t.Helper()
		e, err := c.AtEcho(n)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	base := c.Enemy("sand_flea")
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-9 }
	for _, tc := range []struct {
		tier int
		ok   func(e *Content) bool
		want string
	}{
		{1, func(e *Content) bool {
			return e.Enemy("sand_flea").Health == int(math.Round(float64(base.Health)*1.15))
		}, "enemy health +15%"},
		{2, func(e *Content) bool { return e.Economy.CampHeal == 0.2 && e.Enemy("sand_flea").Health > base.Health }, "camp heal 20%, keeping echo 1"},
		{3, func(e *Content) bool { return e.Echo.EliteRooms == 1 }, "one combat room a zone an elite room"},
		{4, func(e *Content) bool {
			return e.Economy.CommonRelicPrice == int(math.Round(float64(c.Economy.CommonRelicPrice)*1.25))
		}, "shop prices +25%"},
		{5, func(e *Content) bool {
			return e.Enemy("sand_flea").AttackInterval == base.AttackInterval*85/100 && e.Enemy("sand_flea").Windup == base.Windup
		}, "attack interval -15%, windup kept"},
		{6, func(e *Content) bool {
			return e.Echo.BossMoves && slices.Contains(e.Boss("tide_bell").Pattern, MovePeal) && slices.Contains(e.Boss("surveyor").Pattern, MoveCross) &&
				slices.Contains(e.Boss("floodgate").Pattern, MoveClap) && e.Boss("canopy").Claws == 3 &&
				slices.Equal(e.Boss("giant_sundial").DuskPattern, e.Boss("giant_sundial").ExtraDuskPattern)
		}, "each boss's extra move"},
		{7, func(e *Content) bool { return e.Economy.RelicChoices == 2 }, "relic choices of 2"},
		{8, func(e *Content) bool { return e.Echo.CombatElites > 0 }, "elites in combat rooms"},
		{9, func(e *Content) bool {
			return near(e.Echo.DamageTaken, 1.25) && e.Economy.RelicChoices == 2 && e.Echo.EliteRooms == 1
		}, "damage taken +25%, keeping every tier before"},
	} {
		if !tc.ok(at(tc.tier)) {
			t.Errorf("echo %d does not bring %s", tc.tier, tc.want)
		}
		if tc.tier > 1 && tc.ok(at(tc.tier-1)) {
			t.Errorf("echo %d already brings %s", tc.tier-1, tc.want)
		}
	}
	if c.Enemy("sand_flea").Health != base.Health || c.Economy.RelicChoices != 3 || slices.Contains(c.Boss("tide_bell").Pattern, MovePeal) || c.Boss("canopy").Claws != 2 {
		t.Error("AtEcho changed the content it was called on")
	}
	if _, err := c.AtEcho(10); err == nil {
		t.Error("echo 10, past the table, was accepted")
	}
}
