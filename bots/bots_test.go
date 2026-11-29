package bots

import (
	"bytes"
	"os"
	"testing"

	"github.com/nsgo-dev/game/pkg/tooling/playtest"
)

// configPath is playtest.yaml at the repository root, where go tool game playtest reads it.
const configPath = "../" + playtest.FileName

// TestPlaytest runs playtest.yaml's bot through the placeholder room; go tool game playtest runs it with its own settings.
func TestPlaytest(t *testing.T) {
	if _, err := os.Stat(configPath); err != nil && os.Getenv(playtest.EnvConfig) == "" {
		t.Skipf("playtest.yaml is not readable here: %v", err)
	}
	playtest.RunTest(t, configPath, NewSim)
}

// TestBotReportIsCanonicalAndDeterministic checks that playtest.yaml is canonical and that repeated runs on the same seeds write byte-identical reports.
func TestBotReportIsCanonicalAndDeterministic(t *testing.T) {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Skipf("playtest.yaml is not readable here: %v", err)
	}
	cfg, err := playtest.ParseConfig(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := playtest.EncodeConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(raw, encoded) {
		t.Fatalf("playtest.yaml is not canonical;\n%s", encoded)
	}
	cfg.Runs.Count = 4
	var reports [2][]byte
	for i := range reports {
		res, err := playtest.Run(cfg, NewSim, playtest.RunOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if reports[i], err = playtest.EncodeReport(res.Report); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(reports[0], reports[1]) {
		t.Fatalf("reports differ for identical seeds:\n--- 1 ---\n%s\n--- 2 ---\n%s", reports[0], reports[1])
	}
}
