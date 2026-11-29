package bots

import (
	"github.com/nsgo-dev/game/pkg/physics"
	"github.com/nsgo-dev/game/pkg/random"
)

func box(x, y, w, h float32) physics.Box { return physics.Box{X: x, Y: y, W: w, H: h} }

func newStream() *random.Stream { return random.NewStreams(1).Stream("test") }
