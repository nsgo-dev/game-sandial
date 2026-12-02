package content

import (
	"strings"
	"testing"
)

func TestEveryMoveThatCanHitTheHeroHasATip(t *testing.T) {
	c := Default()
	for i := range c.Enemies {
		e := &c.Enemies[i]
		for _, m := range e.Moves() {
			if row := c.Move(e.ID + "/" + m); row == nil || row.Tip == "" {
				t.Errorf("%s/%s has no tip", e.ID, m)
			}
		}
	}
	for i := range c.Bosses {
		b := &c.Bosses[i]
		for _, m := range b.HitMoves() {
			if c.Move(b.ID+"/"+m) == nil {
				t.Errorf("%s/%s has no tip", b.ID, m)
			}
		}
	}
	if c.Move("sand_flea_enhanced/leap") != c.Move("sand_flea/leap") {
		t.Error("an enhanced enemy's move reads another tip than its base's")
	}
	if c.Move(CrustAttacker+"/"+MoveCollapse) == nil {
		t.Error("the salt crust's collapse has no tip")
	}
}

func TestTheEchoBossMovesAreAmongTheBossMoves(t *testing.T) {
	c := Default()
	for i := range c.Bosses {
		b := &c.Bosses[i]
		for _, m := range append(b.ExtraPattern, b.ExtraDuskPattern...) {
			if !strings.Contains(strings.Join(b.Moves(), " "), m) {
				t.Errorf("%s's echo move %s is not among its moves %v", b.ID, m, b.Moves())
			}
		}
	}
}

func TestLoadRefusesBadMoves(t *testing.T) {
	for _, tc := range []struct{ name, old, new, want string }{
		{"a move without a row", "  - attacker: sand_flea\n    move: contact\n", "  - attacker: sand_flea\n    move: leap2\n", "sand_flea has no move \"leap2\""},
		{"a repeated row", "  - attacker: salt_crust\n    move: collapse\n", "  - attacker: tide_bell\n    move: strike\n", "repeats"},
		{"an unknown attacker", "attacker: salt_crust", "attacker: salt_cliff", "no attacker \"salt_cliff\""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Load(edited(t, MovesFile, tc.old, tc.new)); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load = %v, want %q", err, tc.want)
			}
		})
	}
	t.Run("a move left without a row", func(t *testing.T) {
		row := "  - attacker: salt_crust\n    move: collapse\n    name: 盐壳塌陷\n    tip: 盐壳裂开后很快会塌，看到裂纹就跳到别处。\n"
		if _, err := Load(edited(t, MovesFile, row, "")); err == nil || !strings.Contains(err.Error(), "no row for salt_crust/collapse") {
			t.Fatalf("Load = %v, want the crust's collapse missed", err)
		}
	})
}
