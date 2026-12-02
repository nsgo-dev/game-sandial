package main

import (
	"math"
	"testing"

	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/oneo-me/game-test-02/sim"
)

func TestAnAttackOffScreenIsMarkedAtTheEdge(t *testing.T) {
	view := physics.Box{X: 1000, Y: 360, W: 1280, H: 720}
	signals := []sim.Signal{
		// On screen: the attacker's own outline signals it.
		{Attacker: physics.Box{X: 1500, Y: 900, W: 60, H: 60}, Windup: 30},
		// Off screen, but its danger zone reaches into view.
		{Attacker: physics.Box{X: 2500, Y: 900, W: 60, H: 60}, Zone: physics.Box{X: 2200, Y: 1000, W: 200, H: 40}, Windup: 30},
		// Off screen to the right, level with the middle of the view.
		{Attacker: physics.Box{X: 2600, Y: 690, W: 60, H: 60}, Windup: 30},
		// Off screen above and to the left.
		{Attacker: physics.Box{X: 400, Y: 0, W: 60, H: 60}, Windup: 30},
	}
	ms := threatMarkers(signals, view)
	if len(ms) != 2 {
		t.Fatalf("got %d markers, want 2 for the attacks with nothing in view", len(ms))
	}
	if r := ms[0]; r.x != view.W-markerInset || r.y != 360 || r.angle != 0 {
		t.Errorf("the attack to the right is marked at %v,%v pointing %v, want the right edge's middle pointing right", r.x, r.y, r.angle)
	}
	if l := ms[1]; l.x != markerInset || l.y != markerInset || l.angle > -math.Pi/2 {
		t.Errorf("the attack up and left is marked at %v,%v pointing %v, want the top left corner pointing up and left", l.x, l.y, l.angle)
	}
}
