package main

import (
	"io/fs"

	"github.com/nsgo-dev/game/pkg/input"
	"github.com/oneo-me/game-test-02/data"
)

// touchFile is the on-screen controls' layout in data/: a stick on the left and the four buttons on the right, each driving the same action as its key and controller button.
const touchFile = "touch.yaml"

// loadTouchLayout parses data/touch.yaml, which the tests keep valid.
func loadTouchLayout() input.TouchLayout {
	raw, err := fs.ReadFile(data.FS, touchFile)
	if err != nil {
		panic(err)
	}
	l, err := input.ParseTouchLayout(raw)
	if err != nil {
		panic(err)
	}
	return l
}
