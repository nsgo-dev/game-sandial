package bots

import (
	"github.com/nsgo-dev/nsgo-game/pkg/physics"
	"github.com/nsgo-dev/nsgo-game/pkg/random"
)

func box(x, y, w, h float32) physics.Box { return physics.Box{X: x, Y: y, W: w, H: h} }

func newStream() *random.Stream { return random.NewStreams(1).Stream("test") }

// viewW and viewH are the size of the view the hand-built observations of tests show.
const viewW, viewH = 1920, 1080
