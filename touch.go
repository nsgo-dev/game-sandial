package main

import (
	"io/fs"
	"reflect"
	"slices"

	"github.com/nsgo-dev/game-sandial/data"
	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
)

// touchFile is the on-screen controls' layout in data/: a stick on the left, the four buttons on the right and the pause button at the top, each driving the same action as its key and controller button. wideTouchFile holds the same controls, in the same order, for the side margins of a screen wider than the game's view.
const (
	touchFile     = "touch.yaml"
	wideTouchFile = "touch.wide.yaml"
)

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

// baseTouch and wideTouch are the layouts data/ declares, before the player's edits.
var (
	baseTouch = loadTouchLayout()
	wideTouch = loadTouchFile(wideTouchFile)
)

// loadTouchLayout parses data/touch.yaml, which the tests keep valid.
func loadTouchLayout() input.TouchLayout { return loadTouchFile(touchFile) }

// loadTouchFile parses the touch layout in data/ named name.
func loadTouchFile(name string) input.TouchLayout {
	raw, err := fs.ReadFile(data.FS, name)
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

// touchSet is a layout the controls take: its base in data/, whether it is the one for the side margins, and how far, in reference points, a control anchored to a side may reach from it.
type touchSet struct {
	base input.TouchLayout
	wide bool
	span float64
}

// overWorld is the layout of the controls over the world, which reach across the whole reference screen.
var overWorld = touchSet{base: baseTouch, span: baseTouch.Reference.Width}

// layoutReach returns how far, in reference points, the controls of l reach from their sides: how wide a margin must be to hold them.
func layoutReach(l input.TouchLayout) float64 {
	reach := 0.0
	for _, c := range l.Controls {
		reach = max(reach, c.Offset.X+c.Size.Width)
	}
	return reach
}

// stage is where the game and the touch controls stand in the game view.
type stage struct {
	// box is the part of the view the game draws in, in view points: all of it, or the middle at the game's aspect with the controls in the margins beside it.
	box core.Bounds
	// set is the layout the controls take, and safe the edges of the view they keep clear of.
	set  touchSet
	safe core.Edges
	// lift says the controls stand over the world, so the camera lifts the ground above them.
	lift bool
}

// stageOf returns the stage of a view of size with safe insets, for a game of aspect width to height and touch controls when touch says so. A screen wider than the game holding the side margins' layout beside a box of the game's aspect puts the controls there, keeping only the top and bottom insets, since the controls stand beside the game rather than over it; any other screen puts them over the world.
func stageOf(size core.Size, safe core.Edges, aspect float64, touch bool) stage {
	st := stage{box: core.Bounds{Size: size}, set: overWorld, safe: safe, lift: touch}
	w := core.Points(float64(size.Height) * aspect)
	if !touch || w >= size.Width {
		return st
	}
	side := core.Edges{Top: safe.Top, Bottom: safe.Bottom}
	scale := touchScale(wideTouch, size, side)
	m := (size.Width - w) / 2
	if scale <= 0 || float64(m)/scale < layoutReach(wideTouch) {
		return st
	}
	return stage{
		box:  core.Bounds{Origin: core.Point{X: m}, Size: core.Size{Width: w, Height: size.Height}},
		set:  touchSet{base: wideTouch, wide: true, span: float64(m) / scale},
		safe: side,
	}
}

// stage returns the stage of the game view now: a touch device keeps a stage for its controls even while a keyboard or controller hides them, so the game never jumps when a tap brings them back.
func (a *app) stage() stage {
	return stageOf(a.currentViewSize(), a.safeArea(), float64(a.viewport.Width/a.viewport.Height), a.touchDevice)
}

// editedLayout returns set's layout with the player's edits of it in s: each control moved and sized as s says, kept within set's reach of its side and on a screen of the reference size, and every control mirrored for left-handed play.
func editedLayout(set touchSet, s settings) input.TouchLayout {
	base := set.base
	edits := *s.edits(set.wide)
	l := base
	l.Mirrored = s.Mirrored
	l.Controls = slices.Clone(base.Controls)
	ref := base.Reference
	for i := range l.Controls {
		c := &l.Controls[i]
		e, ok := edits[c.ID]
		if !ok {
			continue
		}
		e.clamp()
		hs, vs := anchorSides(c.Anchor)
		e.Scale = set.scaleOf(*c, e.Scale)
		w, h := c.Size.Width*e.Scale, c.Size.Height*e.Scale
		ox, oy := c.Offset.X+e.X, c.Offset.Y+e.Y
		// A control anchored to a side grows about its center, which a centered one does by itself.
		if hs != 0 {
			ox += (c.Size.Width - w) / 2
		}
		if vs != 0 {
			oy += (c.Size.Height - h) / 2
		}
		c.Offset.X, c.Offset.Y = keepOn(ox, w, set.spanOf(hs), hs), keepOn(oy, h, ref.Height, vs)
		c.Size.Width, c.Size.Height = w, h
		if c.Radius > 0 {
			c.Radius *= e.Scale
		}
	}
	return l
}

// spanOf returns the span a control at side keeps within: set's reach for one anchored to a side, and the reference width for one in the middle.
func (set touchSet) spanOf(side int) float64 {
	if side == 0 {
		return set.base.Reference.Width
	}
	return min(set.span, set.base.Reference.Width)
}

// scaleOf returns the size a player's scale gives control c in set: a control in a margin grows only as wide as the margin.
func (set touchSet) scaleOf(c input.TouchControlSpec, scale float64) float64 {
	if hs, _ := anchorSides(c.Anchor); set.wide && hs != 0 {
		return min(scale, set.span/c.Size.Width)
	}
	return scale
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

// layTouch gives the touch controls the layout the player edited for the stage, or none while a menu screen is open.
func (a *app) layTouch() {
	if a.touch == nil {
		return
	}
	st := a.stage()
	l := editedLayout(st.set, a.settings)
	switch {
	case len(a.stack) > 0:
		l.Controls = nil
	}
	if !reflect.DeepEqual(l, a.touch.Layout()) {
		_ = a.touch.SetLayout(l)
	}
	a.touch.Resize(a.currentViewSize(), st.safe)
}

// drawTouch draws the touch controls from art/ui's touch art, at the opacity the controls fade to: the stick's base where it rests or was pressed and its knob under the thumb, each button lit while held with its action's icon, and the pause button as a small panel.
func (a *app) drawTouch(d *core.Drawing) {
	t := a.touch
	if t == nil || !t.Visible() {
		return
	}
	d.Save()
	defer d.Restore()
	d.SetAlpha(t.Alpha())
	for _, c := range t.Controls() {
		f := c.Frame
		w, h := float32(f.Size.Width), float32(f.Size.Height)
		switch c.Kind {
		case "stick":
			s := t.Stick(c.ID)
			if s == nil {
				continue
			}
			base, knob := s.BasePosition(), s.KnobPosition()
			size := min(w, h)
			drawIcon(d, icon{partTouch, "stick-base"}, float32(base.X), float32(base.Y), size)
			drawIcon(d, icon{partTouch, "stick-knob"}, float32(knob.X), float32(knob.Y), size*stickKnob)
		case "button":
			b := t.Button(c.ID)
			if b == nil {
				continue
			}
			x, y := float32(f.Origin.X), float32(f.Origin.Y)
			if c.ID == ActionPause {
				name := "button"
				if b.Held() {
					name = "button-focus"
				}
				kit.panel(d, name, x, y, w, h)
				drawIcon(d, icon{partIcons, "pause"}, x+w/2, y+h/2, min(w, h)*0.8)
				continue
			}
			name := "button"
			if b.Held() {
				name = "button-pressed"
			}
			size := min(w, h)
			drawIcon(d, icon{partTouch, name}, x+w/2, y+h/2, size)
			drawIcon(d, icon{partTouch, c.ID}, x+w/2, y+h/2, size*touchIcon)
		}
	}
}

// stickKnob is the knob's size to the stick's base, and touchIcon an action icon's to its button, as the art draws them.
const (
	stickKnob = 144.0 / 440
	touchIcon = 96.0 / 152
)
