package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// sources are the folders of 4K art that have tiers, by the name of their atlas.
var sources = []struct{ name, dir string }{
	{"ilo", "art/characters/ilo/frames"},
}

// tiers are the lower tiers by folder under art/tiers, with the factor each scales the 4K art by: 1080 for 1920 × 1080 screens and 540 for a quarter of 4K.
var tiers = []struct {
	dir    string
	factor float64
}{
	{"1080", 0.5},
	{"540", 0.25},
}

// tiersDir is where the tiers are written, one folder per tier holding one per source.
const tiersDir = "art/tiers"

// build writes every tier of every source under root, removing PNGs a source no longer has, and leaves files already up to date untouched.
func build(root string) error {
	for _, src := range sources {
		names, err := pngs(filepath.Join(root, src.dir))
		if err != nil {
			return err
		}
		for _, t := range tiers {
			out := filepath.Join(root, tiersDir, t.dir, src.name)
			if err := os.MkdirAll(out, 0o755); err != nil {
				return err
			}
			for _, name := range names {
				data, err := scaled(filepath.Join(root, src.dir, name), t.factor)
				if err != nil {
					return err
				}
				path := filepath.Join(out, name)
				if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
					continue
				}
				if err := os.WriteFile(path, data, 0o644); err != nil {
					return err
				}
			}
			stale, err := pngs(out)
			if err != nil {
				return err
			}
			for _, name := range stale {
				if !slices.Contains(names, name) {
					if err := os.Remove(filepath.Join(out, name)); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

// pngs returns the names of the PNG files in dir, sorted.
func pngs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".png") {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// scaled returns the PNG at path scaled by factor, its size rounded up so that no edge is lost, resampled with Catmull-Rom over premultiplied colors so transparent edges do not darken.
func scaled(path string, factor float64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	b := src.Bounds()
	pre := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(pre, pre.Bounds(), src, b.Min, draw.Src)
	w := int(math.Ceil(float64(b.Dx()) * factor))
	h := int(math.Ceil(float64(b.Dy()) * factor))
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), pre, pre.Bounds(), xdraw.Src, nil)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
