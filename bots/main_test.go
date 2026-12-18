package bots

import (
	"os"
	"runtime"
	"testing"

	"github.com/nsgo-dev/game-sandial/content"
)

// TestMain bounds the tests, which play many runs or rooms at once, to half the cores, so a test run leaves the machine usable.
func TestMain(m *testing.M) {
	runtime.GOMAXPROCS(content.HalfTheCores())
	os.Exit(m.Run())
}
