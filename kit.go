package main

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo-game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
)

// The parts of art/common and art/ui the game draws, each packed into an atlas of its own per tier, as tools/arttiers and game.yaml list them.
var (
	commonParts = []string{"projectiles", "effects", "rooms"}
	uiParts     = []string{"hud", "touch", "icons", "relics", "weapons", "tags", "route", "cards", "shop", "panel", "results", "codex", "menu"}
)

// kitArt is the art no zone owns and the interface's, by atlas name such as common-effects or ui-hud. The world's parts draw from the tier the world's zoom picks and the interface's from the one its scale picks.
type kitArt struct {
	atlases     map[string][]atlasTier
	world, face int
}

// kit is the game's common and interface art, which the drawing functions share, as they share the fonts.
var kit = mustLoadKit()

func mustLoadKit() *kitArt {
	k, err := loadKit()
	if err != nil {
		// The tests load the embedded atlases, so this only happens after an edit they would have caught.
		panic(err)
	}
	return k
}

// loadKit reads the atlases of every common and interface part.
func loadKit() (*kitArt, error) {
	k := &kitArt{atlases: map[string][]atlasTier{}}
	for _, set := range []struct {
		name  string
		parts []string
	}{{"common", commonParts}, {"ui", uiParts}} {
		for _, p := range set.parts {
			name := set.name + "-" + p
			tiers, err := loadTiers(name)
			if err != nil {
				return nil, err
			}
			k.atlases[name] = tiers
		}
	}
	return k, nil
}

// frame returns the tier drawn of part and its frame name, false when it has none.
func (k *kitArt) frame(part, name string) (*atlasTier, sprite.Frame, bool) {
	tiers := k.atlases[part]
	if len(tiers) == 0 {
		return nil, sprite.Frame{}, false
	}
	i := k.world
	if strings.HasPrefix(part, "ui-") {
		i = k.face
	}
	t := &tiers[min(i, len(tiers)-1)]
	f, ok := t.atlas.Frames[name+".png"]
	return t, f, ok && f.Width > 0 && f.Height > 0
}

// has reports whether part has a frame name.
func (k *kitArt) has(part, name string) bool {
	_, _, ok := k.frame(part, name)
	return ok
}

// size returns the 4K pixels of frame name of part, untrimmed.
func (k *kitArt) size(part, name string) (w, h float32) {
	t, f, ok := k.frame(part, name)
	if !ok {
		return 0, 0
	}
	return f.Width * 2 / t.density, f.Height * 2 / t.density
}

// draw draws frame name of part with its point px, py, in 4K pixels from its top left, at x, y, scaled by sx and sy from its game size of two pixels a point; a negative sx mirrors it. It reports false when part has no such frame.
func (k *kitArt) draw(d *core.Drawing, part, name string, x, y, px, py, sx, sy float32) bool {
	t, f, ok := k.frame(part, name)
	if !ok {
		return false
	}
	// k4 takes a tier's pixels back to 4K ones.
	k4 := 2 / t.density
	d.Save()
	d.Translate(x, y).Scale(sx*0.5, sy*0.5)
	d.DrawImageFrom(t.atlas.Image, f.X, f.Y, f.W, f.H, f.OffsetX*k4-px, f.OffsetY*k4-py, f.W*k4, f.H*k4)
	d.Restore()
	return true
}

// centered draws frame name of part centred on x, y at scale s.
func (k *kitArt) centered(d *core.Drawing, part, name string, x, y, s float32) bool {
	w, h := k.size(part, name)
	return k.draw(d, part, name, x, y, w/2, h/2, s, s)
}

// standing draws frame name of part standing on its bottom edge with its middle at x, y, mirrored when facing is negative.
func (k *kitArt) standing(d *core.Drawing, part, name string, x, y float32, facing int) bool {
	w, h := k.size(part, name)
	sx := float32(1)
	if facing < 0 {
		sx = -1
	}
	return k.draw(d, part, name, x, y, w/2, h, sx, 1)
}

// boxed draws frame name of part stretched over the box x, y, w, h in points.
func (k *kitArt) boxed(d *core.Drawing, part, name string, x, y, w, h float32) bool {
	fw, fh := k.size(part, name)
	if fw == 0 || fh == 0 {
		return false
	}
	return k.draw(d, part, name, x, y, 0, 0, 2*w/fw, 2*h/fh)
}

// panel draws the nine-slice frame name of ui-panel over the box x, y, w, h in points: its corners, corner 4K pixels square, as drawn, and its edges and middle stretched. The panels are packed untrimmed, so each slice is a plain part of the frame.
func (k *kitArt) panel(d *core.Drawing, name string, x, y, w, h float32) bool {
	t, f, ok := k.frame("ui-panel", name)
	if !ok {
		return false
	}
	k4 := 2 / t.density
	corner := float32(34)
	if strings.HasPrefix(name, "panel") {
		corner = 40
	}
	// c is a corner in the tier's pixels, and cp in points, never more than half the box.
	c := corner / k4
	cp := min(corner/2, w/2, h/2)
	srcX := [4]float32{f.X, f.X + c, f.X + f.W - c, f.X + f.W}
	srcY := [4]float32{f.Y, f.Y + c, f.Y + f.H - c, f.Y + f.H}
	dstX := [4]float32{x, x + cp, x + w - cp, x + w}
	dstY := [4]float32{y, y + cp, y + h - cp, y + h}
	for i := range 3 {
		for j := range 3 {
			sw, sh := srcX[j+1]-srcX[j], srcY[i+1]-srcY[i]
			dw, dh := dstX[j+1]-dstX[j], dstY[i+1]-dstY[i]
			if sw <= 0 || sh <= 0 || dw <= 0 || dh <= 0 {
				continue
			}
			d.DrawImageFrom(t.atlas.Image, srcX[j], srcY[i], sw, sh, dstX[j], dstY[i], dw, dh)
		}
	}
	return true
}

// checkKit reports a frame the code draws that some tier of its part lacks.
func checkKit(k *kitArt, frames map[string][]string) error {
	for part, names := range frames {
		tiers, ok := k.atlases[part]
		if !ok {
			return fmt.Errorf("no atlas %s", part)
		}
		for _, t := range tiers {
			for _, n := range names {
				if _, ok := t.atlas.Frames[n+".png"]; !ok {
					return fmt.Errorf("the %s atlases have no frame %s", part, n)
				}
			}
		}
	}
	return nil
}
