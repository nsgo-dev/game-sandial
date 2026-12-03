package main

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"

	xdraw "golang.org/x/image/draw"
)

// sources are the folders of 4K art that have tiers, by the folder each tier holds them in: Ilo's frames, the logo the title scene draws, each zone's enemies, boss, tiles, props and scene, the continent center's enhanced parts, the decoration kits wired into levels, the starting place's, each rest passage's, and the common world art and the interface's.
var sources = append(append(append(append(append([]struct{ name, dir string }{
	{"ilo", "art/characters/ilo/frames"},
	{"ui/logo", "art/ui/logo/frames"},
}, append(append(append(append(append(append(append(append(append(zoneSources("coast"), zoneSources("salt_flats")...), partSources("salt_flats/decor", "art/zones/salt_flats/decor", decorParts)...), zoneSources("canyon_city")...), partSources("canyon_city/decor", "art/zones/canyon_city/decor", decorParts)...), zoneSources("rust_forest")...), partSources("rust_forest/decor", "art/zones/rust_forest/decor", decorParts)...), zoneSources("center")...), partSources("center", "art/zones/center", []string{"enhanced"})...), partSources("center/decor", "art/zones/center/decor", decorParts)...)...), hubSources()...),
	partSources("passages", "art/passages", passages)...),
	partSources("common", "art/common", commonParts)...), partSources("ui", "art/ui", uiParts)...)

// passages are the folders of the rest passages under art/passages, one per zone boundary, each holding only its scene's layers.
var passages = []string{"coast-salt-flats", "salt-flats-canyon-city", "canyon-city-rust-forest", "rust-forest-center"}

// commonParts are the folders of art/common the game draws, and uiParts those of art/ui; the contact sheets beside them, and the logo, which has a source of its own, are not.
var (
	commonParts = []string{"projectiles", "effects", "rooms"}
	uiParts     = []string{"hud", "touch", "icons", "relics", "weapons", "tags", "route", "cards", "shop", "panel", "results", "codex", "menu"}
)

// partSources returns the sources of the parts under dir, named under name.
func partSources(name, dir string, parts []string) []struct{ name, dir string } {
	var out []struct{ name, dir string }
	for _, p := range parts {
		out = append(out, struct{ name, dir string }{name + "/" + p, dir + "/" + p})
	}
	return out
}

// hubParts are the folders of the starting place's art the game draws, each packed into an atlas of its own.
var hubParts = []string{"tiles", "props", "scene", "keeper", "ilo"}

// hubSources returns the sources of the starting place under art/hub.
func hubSources() []struct{ name, dir string } {
	var out []struct{ name, dir string }
	for _, p := range hubParts {
		out = append(out, struct{ name, dir string }{"hub/" + p, "art/hub/" + p})
	}
	return out
}

// zoneParts are the folders of a zone's art the game draws, each packed into an atlas of its own; the zone's contact sheets beside them are not.
var zoneParts = []string{"enemies", "boss", "tiles", "props", "scene"}

// zoneSources returns the sources of the zone under art/zones.
func zoneSources(zone string) []struct{ name, dir string } {
	var out []struct{ name, dir string }
	for _, p := range zoneParts {
		out = append(out, struct{ name, dir string }{zone + "/" + p, "art/zones/" + zone + "/" + p})
	}
	return out
}

// decorParts are the folders of a zone's decoration kit the game draws, each packed into an atlas of its own; the kit's contact sheet beside them is not.
var decorParts = []string{"tiles", "scene", "props", "breakables", "foreground", "landmarks"}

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
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					return err
				}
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

// pngs returns the paths of the PNG files under dir, relative to it and sorted, as the atlas packer names its frames.
func pngs(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(path string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(e.Name(), ".png") {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		names = append(names, filepath.ToSlash(rel))
		return err
	})
	slices.Sort(names)
	return names, err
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
