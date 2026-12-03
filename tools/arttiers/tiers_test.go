package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTheTiersAreUpToDate(t *testing.T) {
	const root = "../.."
	for _, src := range sources {
		t.Run(src.name, func(t *testing.T) {
			// Each source checks on its own, since re-encoding every tier takes minutes one at a time.
			t.Parallel()
			checkSource(t, root, src.name, src.dir)
		})
	}
}

func checkSource(t *testing.T, root, srcName, srcDir string) {
	src := struct{ name, dir string }{srcName, srcDir}
	{
		names, err := pngs(filepath.Join(root, src.dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, tier := range tiers {
			out := filepath.Join(root, tiersDir, tier.dir, src.name)
			have, err := pngs(out)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(have, names) {
				t.Errorf("%s holds %d frames, want the %d of %s; run go run ./tools/arttiers", out, len(have), len(names), src.dir)
				continue
			}
			for _, name := range names {
				want, err := scaled(filepath.Join(root, src.dir, name), tier.factor)
				if err != nil {
					t.Fatal(err)
				}
				got, err := os.ReadFile(filepath.Join(out, name))
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("%s is out of date; run go run ./tools/arttiers", filepath.Join(out, name))
				}
			}
		}
	}
}
