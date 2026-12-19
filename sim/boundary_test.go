package sim

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// allowedImports are the only modules sim and the content it reads may import: the engine's simulation, random-stream and table packages, the game's own tables and YAML. Drawing, sound, devices and the NSGo UI stay out.
var allowedImports = []string{
	"github.com/nsgo-dev/nsgo-game/pkg/datatable",
	"github.com/nsgo-dev/nsgo-game/pkg/loaderr",
	"github.com/nsgo-dev/nsgo-game/pkg/loot",
	"github.com/nsgo-dev/nsgo-game/pkg/physics",
	"github.com/nsgo-dev/nsgo-game/pkg/platformer",
	"github.com/nsgo-dev/nsgo-game/pkg/random",
	"github.com/nsgo-dev/game-sandial/content",
	"github.com/nsgo-dev/game-sandial/data",
	"go.yaml.in/yaml/v3",
}

// forbiddenStd are standard packages that read devices, the clock's wall time aside, or draw.
var forbiddenStd = []string{"os", "net", "image", "syscall", "math/rand", "crypto/rand"}

// TestSimImportsNoDrawingSoundOrDevices checks the source of sim and content, which sim reads, against the boundary in ARCHITECTURE.md. It reads the source from the package directory, so it is skipped where the test does not run in it, as on a phone or the web.
func TestSimImportsNoDrawingSoundOrDevices(t *testing.T) {
	for _, dir := range []string{".", "../content", "../data"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil || len(files) == 0 {
			if _, statErr := os.Stat(dir); statErr != nil {
				t.Skipf("the source is not readable here: %v", statErr)
			}
			t.Fatalf("no Go files in %s: %v", dir, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				path, _ := strconv.Unquote(spec.Path.Value)
				if !allowed(path) {
					t.Errorf("%s imports %s, which sim may not depend on", f, path)
				}
			}
		}
	}
}

func allowed(path string) bool {
	for _, p := range allowedImports {
		if path == p {
			return true
		}
	}
	if strings.Contains(strings.Split(path, "/")[0], ".") {
		return false
	}
	for _, p := range forbiddenStd {
		if path == p || strings.HasPrefix(path, p+"/") {
			return false
		}
	}
	return true
}
