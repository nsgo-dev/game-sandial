package main

import (
	"io/fs"
	"reflect"
	"slices"

	"github.com/nsgo-dev/game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/oneo-me/game-test-02/data"
)

// touchFile is the on-screen controls' layout in data/: a stick on the left, the four buttons on the right and the pause button at the top, each driving the same action as its key and controller button.
const touchFile = "touch.yaml"

// pauseIcon is the glyph the pause button draws: two bars.
const pauseIcon = "pause"

func init() {
	input.RegisterTouchIcon(pauseIcon, func(d *core.Drawing, frame core.Bounds, color core.Color) {
		s := float32(min(frame.Size.Width, frame.Size.Height))
		cx, cy := float32(frame.Origin.X+frame.Size.Width/2), float32(frame.Origin.Y+frame.Size.Height/2)
		w, h := s*0.12, s*0.42
		d.SetFillColor(color)
		d.FillRect(cx-w*1.6, cy-h/2, w, h)
		d.FillRect(cx+w*0.6, cy-h/2, w, h)
	})
}

// baseTouch is the layout data/touch.yaml declares, before the player's edits.
var baseTouch = loadTouchLayout()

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

// touchEdit is how the player moved and sized one touch control: X and Y add to its offset from its anchor, in reference points, and Scale multiplies its size about its center.
type touchEdit struct {
	X     float64 `json:"x,omitempty"`
	Y     float64 `json:"y,omitempty"`
	Scale float64 `json:"scale,omitempty"`
}

// The sizes the editor allows, as a multiple of the size data/touch.yaml gives.
const (
	minTouchScale  = 0.6
	maxTouchScale  = 1.6
	touchScaleStep = 0.1
)

func (e *touchEdit) clamp() {
	if e.Scale == 0 {
		e.Scale = 1
	}
	e.Scale = min(max(e.Scale, minTouchScale), maxTouchScale)
}

// editedLayout returns base with the player's edits: each control moved and sized as s says, kept on a screen of the reference size, and every control mirrored for left-handed play.
func editedLayout(base input.TouchLayout, s settings) input.TouchLayout {
	l := base
	l.Mirrored = s.Mirrored
	l.Controls = slices.Clone(base.Controls)
	ref := base.Reference
	for i := range l.Controls {
		c := &l.Controls[i]
		e, ok := s.Touch[c.ID]
		if !ok {
			continue
		}
		e.clamp()
		w, h := c.Size.Width*e.Scale, c.Size.Height*e.Scale
		hs, vs := anchorSides(c.Anchor)
		ox, oy := c.Offset.X+e.X, c.Offset.Y+e.Y
		// A control anchored to a side grows about its center, which a centered one does by itself.
		if hs != 0 {
			ox += (c.Size.Width - w) / 2
		}
		if vs != 0 {
			oy += (c.Size.Height - h) / 2
		}
		c.Offset.X, c.Offset.Y = keepOn(ox, w, ref.Width, hs), keepOn(oy, h, ref.Height, vs)
		c.Size.Width, c.Size.Height = w, h
		if c.Radius > 0 {
			c.Radius *= e.Scale
		}
	}
	return l
}

// keepOn keeps an offset that places a control size long inside a screen span long: from a side when side is not 0, from the middle otherwise.
func keepOn(offset, size, span float64, side int) float64 {
	if side == 0 {
		room := max((span-size)/2, 0)
		return min(max(offset, -room), room)
	}
	return min(max(offset, 0), max(span-size, 0))
}

// anchorSides returns which side of the screen an anchor sits against: -1 for left or top, 1 for right or bottom, 0 for the middle.
func anchorSides(anchor string) (horizontal, vertical int) {
	switch anchor {
	case input.AnchorTopLeft:
		return -1, -1
	case input.AnchorTop:
		return 0, -1
	case input.AnchorTopRight:
		return 1, -1
	case input.AnchorLeft:
		return -1, 0
	case input.AnchorRight:
		return 1, 0
	case input.AnchorBottomLeft:
		return -1, 1
	case input.AnchorBottom:
		return 0, 1
	case input.AnchorBottomRight:
		return 1, 1
	}
	return 0, 0
}

// touchScale returns how many view points a reference point of l covers in a view of size with safe insets, as input.TouchControls places them.
func touchScale(l input.TouchLayout, size core.Size, safe core.Edges) float64 {
	sw := max(size.Width-safe.Left-safe.Right, 0)
	sh := max(size.Height-safe.Top-safe.Bottom, 0)
	scale := min(float64(sw)/l.Reference.Width, float64(sh)/l.Reference.Height)
	if l.MaxScale > 0 {
		scale = min(scale, l.MaxScale)
	}
	return scale
}

// placeTouch returns where each control of l stands in a view of size with safe insets, as input.TouchControls places them, for the editor, which shows the layout while the controls themselves stand down.
func placeTouch(l input.TouchLayout, size core.Size, safe core.Edges) []core.Bounds {
	x0, y0 := safe.Left, safe.Top
	sw := max(size.Width-safe.Left-safe.Right, 0)
	sh := max(size.Height-safe.Top-safe.Bottom, 0)
	scale := touchScale(l, size, safe)
	out := make([]core.Bounds, len(l.Controls))
	for i, c := range l.Controls {
		w := core.Points(max(c.Size.Width*scale, input.MinTouchTarget))
		h := core.Points(max(c.Size.Height*scale, input.MinTouchTarget))
		ox, oy := core.Points(c.Offset.X*scale), core.Points(c.Offset.Y*scale)
		hs, vs := anchorSides(c.Anchor)
		if l.Mirrored {
			hs = -hs
			if hs == 0 {
				ox = -ox
			}
		}
		var x, y core.Points
		switch hs {
		case -1:
			x = x0 + ox
		case 1:
			x = x0 + sw - w - ox
		default:
			x = x0 + (sw-w)/2 + ox
		}
		switch vs {
		case -1:
			y = y0 + oy
		case 1:
			y = y0 + sh - h - oy
		default:
			y = y0 + (sh-h)/2 + oy
		}
		x = max(min(x, x0+sw-w), x0)
		y = max(min(y, y0+sh-h), y0)
		out[i] = core.Bounds{Origin: core.Point{X: x, Y: y}, Size: core.Size{Width: w, Height: h}}
	}
	return out
}

// layTouch gives the touch controls the layout the player edited: none while a menu screen is open, and only pause at the camp, whose items take taps instead.
func (a *app) layTouch() {
	if a.touch == nil {
		return
	}
	l := editedLayout(baseTouch, a.settings)
	switch {
	case len(a.stack) > 0:
		l.Controls = nil
	case a.camp != nil:
		l.Controls = slices.DeleteFunc(l.Controls, func(c input.TouchControlSpec) bool { return c.Action != ActionPause })
	}
	if !reflect.DeepEqual(l, a.touch.Layout()) {
		_ = a.touch.SetLayout(l)
	}
}
