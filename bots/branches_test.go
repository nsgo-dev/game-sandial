package bots

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/sim"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
	"github.com/nsgo-dev/nsgo-game/pkg/tooling/playtest"
)

func TestIloBranchDecisionRule(t *testing.T) {
	newBot := func() *Ilo {
		raw, err := NewIlo(playtest.BotConfig{})
		if err != nil {
			t.Fatal(err)
		}
		return raw.(*Ilo)
	}
	rng := random.New(1)

	cases := []struct {
		name   string
		health int
		opt    sim.Option
		want   int // 0 = main path, 1 = branch
	}{
		{"healthy takes unknown branch", 100, sim.Option{Kind: sim.OptionBranch}, 1},
		{"hurt skips unknown branch", 40, sim.Option{Kind: sim.OptionBranch}, 0},
		{"hurt takes revealed chest", 40, sim.Option{Kind: sim.OptionBranch, BranchRevealed: true, BranchKind: sim.RoomChest}, 1},
		{"hurt takes revealed event", 40, sim.Option{Kind: sim.OptionBranch, BranchRevealed: true, BranchKind: sim.RoomEvent}, 1},
		{"hurt skips revealed challenge", 40, sim.Option{Kind: sim.OptionBranch, BranchRevealed: true, BranchKind: sim.RoomChallenge}, 0},
		{"healthy takes revealed challenge", 100, sim.Option{Kind: sim.OptionBranch, BranchRevealed: true, BranchKind: sim.RoomChallenge}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newBot()
			obs := &Observation{
				Hero: sim.Hero{Health: tc.health, MaxHealth: 100},
				Choice: &sim.Choice{
					Title:   "岔口",
					Options: []sim.Option{{Kind: sim.OptionMainPath}, tc.opt},
					Cursor:  0,
					Ready:   true,
				},
			}
			b.choose(obs, rng)
			if b.pick != tc.want {
				t.Errorf("pick = %d, want %d", b.pick, tc.want)
			}
		})
	}
}

func TestIloAvoidsDisabledEventOptionsAndHealsWhenHurt(t *testing.T) {
	raw, err := NewIlo(playtest.BotConfig{})
	if err != nil {
		t.Fatal(err)
	}
	b := raw.(*Ilo)
	rng := random.New(2)

	obs := &Observation{
		Hero: sim.Hero{Health: 40, MaxHealth: 100},
		Choice: &sim.Choice{
			Title: "事件",
			Options: []sim.Option{
				{Kind: sim.OptionEvent, Label: "昂贵遗物", Parts: -40, RelicRarity: "rare", Disabled: true},
				{Kind: sim.OptionEvent, Label: "失去生命换回忆", Health: -15, Memories: 1},
				{Kind: sim.OptionEvent, Label: "喝水回血", Health: 20},
			},
			Cursor: 1,
			Ready:  true,
		},
	}
	b.choose(obs, rng)
	if b.pick != 2 {
		t.Errorf("hurt bot picked option %d, want 2 (heal)", b.pick)
	}
}
