package content

import (
	"os"
	"runtime"
	"testing"
)

// TestMain bounds the tests, which play many runs or rooms at once, to half the cores, so a test run leaves the machine usable.
func TestMain(m *testing.M) {
	runtime.GOMAXPROCS(HalfTheCores())
	os.Exit(m.Run())
}
