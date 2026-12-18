package sim

import (
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// The test rooms of up and down strikes: the hero under a dummy on a ledge, and a dummy on the floor for the hero to drop on.
const (
	dummyOverhead = "#.........#\n#...D.....#\n#...=.....#\n#...P....E#\n###########\n"
	dummyBelow    = "#.........#\n#.........#\n#.........#\n#.P..D...E#\n###########\n"
)

// aloftOver lifts the hero into the air over the room's first dummy, its feet gap above the dummy's head.
func aloftOver(r *Run, gap float32) {
	d := r.Dummies()[0].Box
	h := r.body.Bounds()
	dx, _ := d.Center()
	r.body.Translate(dx-h.W/2-h.X, d.Y-gap-h.Bottom())
	r.body.VX, r.body.VY = 0, 0
	r.body.Grounded, r.ctrl.Body.Grounded = false, false
}

// strikeAimed attacks once with the stick held up or down and returns the hits landed and the aim and strike box the hero showed while the hit was active, or the first arrow loosed.
func strikeAimed(r *Run, moveY float32) (hits []Event, h Hero, arrow Arrow) {
	for i := range StepRate {
		r.Step(Input{MoveY: moveY, Attack: i == 0})
		for _, e := range r.Events() {
			if e.Kind == EventHit {
				hits = append(hits, e)
			}
		}
		if v := r.Hero(); v.Phase == PhaseActive && h.Phase != PhaseActive {
			h = v
		}
		if as := r.Arrows(); len(as) > 0 && arrow.Box.Empty() {
			arrow = as[0]
		}
	}
	return hits, h, arrow
}

func TestEveryWeaponStrikesUpAndDown(t *testing.T) {
	for _, w := range content.Default().Weapons {
		t.Run(w.ID+"/up", func(t *testing.T) {
			r := armed(t, w.ID, dummyOverhead)
			hero := r.Hero().Box
			hits, h, arrow := strikeAimed(r, 1)
			if len(hits) != 1 || hits[0].Damage != w.UpDamage || hits[0].Source != w.ID {
				t.Fatalf("an up strike landed %+v on the dummy overhead, want one %s hit of %d", hits, w.ID, w.UpDamage)
			}
			if h.Aim != AimUp {
				t.Fatalf("the hero showed aim %d, want up", h.Aim)
			}
			if w.Attack == content.AttackArrow {
				if arrow.VX != 0 || arrow.VY >= 0 {
					t.Fatalf("the up shot flew at %v, %v, want straight up", arrow.VX, arrow.VY)
				}
				return
			}
			_, cy := hero.Center()
			if s := h.Strike; s.Bottom() != cy || s.Y != hero.Y-float32(w.UpReach) || s.W != float32(w.UpWidth) {
				t.Fatalf("the up strike struck %+v from the hero at %+v, want %d wide up to %d over its head", s, hero, w.UpWidth, w.UpReach)
			}
		})
		t.Run(w.ID+"/down", func(t *testing.T) {
			r := armed(t, w.ID, dummyBelow)
			// An arrow flies a while before it lands, for its flight to show.
			gap := float32(20)
			if w.Attack == content.AttackArrow {
				gap = 200
			}
			aloftOver(r, gap)
			hits, h, arrow := strikeAimed(r, -1)
			if len(hits) != 1 || hits[0].Damage != w.DownDamage || hits[0].Source != w.ID {
				t.Fatalf("a down strike landed %+v on the dummy below, want one %s hit of %d", hits, w.ID, w.DownDamage)
			}
			if h.Aim != AimDown {
				t.Fatalf("the hero showed aim %d, want down", h.Aim)
			}
			if w.Attack == content.AttackArrow {
				if arrow.VX != 0 || arrow.VY <= 0 {
					t.Fatalf("the down shot flew at %v, %v, want straight down", arrow.VX, arrow.VY)
				}
				return
			}
			_, cy := h.Box.Center()
			if s := h.Strike; s.Y != cy || s.Bottom() != h.Box.Bottom()+float32(w.DownReach) || s.W != float32(w.DownWidth) {
				t.Fatalf("the down strike struck %+v from the hero at %+v, want %d wide down to %d under its feet", s, h.Box, w.DownWidth, w.DownReach)
			}
		})
	}
}

func TestHoldingDownOnTheGroundStrikesAhead(t *testing.T) {
	r := testRun(t, dummyInReach)
	hits, h, _ := strikeAimed(r, -1)
	if h.Aim != AimAhead || len(hits) != 1 || hits[0].Damage != knife().Damage[0] {
		t.Fatalf("attacking with down held on the ground aimed %d and landed %+v, want the first hit of the combo ahead", h.Aim, hits)
	}
}

func TestAnUpStrikeStandsApartFromTheCombo(t *testing.T) {
	r := testRun(t, emptyFloor)
	_, h, _ := strikeAimed(r, 1)
	if h.Hit != 1 {
		t.Fatalf("the up strike showed hit %d, want 1", h.Hit)
	}
	_, h, _ = strikeAimed(r, 0)
	if h.Hit != 1 || h.Aim != AimAhead {
		t.Fatalf("the attack after an up strike was hit %d aimed %d, want the combo's first hit ahead", h.Hit, h.Aim)
	}
}
