package main

import (
	"fmt"
	"math"

	"github.com/nsgo-dev/nsgo-game/pkg/input"
	"github.com/nsgo-dev/nsgo/core"
)

// touchStep is how far, in reference points, one press of left or right moves a control in the editor.
const touchStep = 8

// touchEditor moves and sizes the touch controls: dragging one moves it, and its rows pick a control, size it, move it by steps for a keyboard or controller, or put every control back.
type touchEditor struct {
	menuState
	// sel is the control edited, by its place in data/touch.yaml.
	sel int
	// dragging says a finger or the mouse holds the control, from where its edit stood when the drag began.
	dragging bool
	from     touchEdit
}

func newTouchEditor(*app) *touchEditor { return &touchEditor{} }

func (t *touchEditor) page(a *app) page {
	c := baseTouch.Controls[t.sel]
	e := a.touchEdit(c.ID)
	ids := make([]int, len(baseTouch.Controls))
	names := make([]string, len(baseTouch.Controls))
	for i, c := range baseTouch.Controls {
		ids[i], names[i] = i, tr("touch."+c.ID)
	}
	p := page{title: tr("editor.title"), top: true, back: a.closeScreen}
	p.items = []item{
		option(tr("editor.control"), ids, t.sel, names, func(i int) { t.sel = i }),
		{label: tr("editor.size"), value: fmt.Sprintf("%d%%", int(math.Round(e.Scale*100))), act: func(dir int) {
			if dir == 0 {
				dir = 1
			}
			a.editTouch(c.ID, true, func(e *touchEdit) { e.Scale += float64(dir) * touchScaleStep })
		}},
		{label: tr("editor.x"), value: "← →", act: func(dir int) { a.moveTouch(c.ID, e, float64(dir)*touchStep, 0, true) }},
		{label: tr("editor.y"), value: "↑ ↓", act: func(dir int) { a.moveTouch(c.ID, e, 0, float64(dir)*touchStep, true) }},
		{label: tr("editor.reset"), pair: true, act: func(int) {
			wide := a.stage().set.wide
			a.changeSettings(func(s *settings) { *s.edits(wide) = nil })
		}},
		{label: tr("editor.done"), pair: true, act: func(int) { a.closeScreen() }},
	}
	return p
}

// touchEdit returns the player's edit of control id in the layout the stage shows, or none.
func (a *app) touchEdit(id string) touchEdit {
	e := (*a.settings.edits(a.stage().set.wide))[id]
	e.clamp()
	return e
}

// editTouch changes the edit of control id in the layout the stage shows, keeping the settings when keep says so; a drag keeps them only once it ends.
func (a *app) editTouch(id string, keep bool, change func(*touchEdit)) {
	wide := a.stage().set.wide
	edit := func(s *settings) {
		m := s.edits(wide)
		e := (*m)[id]
		e.clamp()
		change(&e)
		e.clamp()
		if *m == nil {
			*m = map[string]touchEdit{}
		}
		(*m)[id] = e
	}
	if keep {
		a.changeSettings(edit)
		return
	}
	edit(&a.settings)
	a.layTouch()
}

// moveTouch sets the edit of control id to from moved by dx right and dy down on screen, in reference points, kept where the layout keeps the control, so dragging back past an edge moves it at once.
func (a *app) moveTouch(id string, from touchEdit, dx, dy float64, keep bool) {
	set := a.stage().set
	var c input.TouchControlSpec
	for _, s := range set.base.Controls {
		if s.ID == id {
			c = s
		}
	}
	hs, vs := anchorSides(c.Anchor)
	mx := hs
	if a.settings.Mirrored {
		mx = -mx
	}
	switch {
	case mx == 1, mx == 0 && a.settings.Mirrored:
		dx = -dx
	}
	if vs == 1 {
		dy = -dy
	}
	a.editTouch(id, keep, func(e *touchEdit) {
		*e = from
		e.clamp()
		ref := set.base.Reference
		scale := set.scaleOf(c, e.Scale)
		w, h := c.Size.Width*scale, c.Size.Height*scale
		var adjX, adjY float64
		if hs != 0 {
			adjX = (c.Size.Width - w) / 2
		}
		if vs != 0 {
			adjY = (c.Size.Height - h) / 2
		}
		e.X = keepOn(c.Offset.X+adjX+e.X+dx, w, set.spanOf(hs), hs) - c.Offset.X - adjX
		e.Y = keepOn(c.Offset.Y+adjY+e.Y+dy, h, ref.Height, vs) - c.Offset.Y - adjY
	})
}

// editedFrames returns where each control of the edited layout stands in the game view.
func (a *app) editedFrames() []core.Bounds {
	st := a.stage()
	return placeTouch(editedLayout(st.set, a.settings), a.currentViewSize(), st.safe)
}

// safeArea returns the edges of the game view that system UI covers.
func (a *app) safeArea() core.Edges {
	if a.scope == nil {
		return core.Edges{}
	}
	return core.Untracked(a.scope, a.env.SafeArea)
}

// controlAt returns the control of the edited layout under p in view points, or -1.
func (a *app) controlAt(p core.Point) int {
	frames := a.editedFrames()
	// Later controls draw over earlier ones, so they take the touch first.
	for i := len(frames) - 1; i >= 0; i-- {
		if frames[i].Contains(p) {
			return i
		}
	}
	return -1
}

// panEditor drags the control under the finger or mouse while the editor is open.
func (a *app) panEditor(ev core.PanEvent) {
	t, ok := a.top().(*touchEditor)
	if !ok {
		return
	}
	switch ev.Phase {
	case core.GestureBegan:
		// The pan begins after the finger has moved a little, so its control is under where the finger went down.
		start := core.Point{X: ev.Position.X - ev.Translation.X, Y: ev.Position.Y - ev.Translation.Y}
		i := a.controlAt(start)
		if i < 0 {
			return
		}
		t.sel, t.dragging = i, true
		t.from = a.touchEdit(baseTouch.Controls[i].ID)
		fallthrough
	case core.GestureChanged, core.GestureEnded:
		if !t.dragging {
			return
		}
		st := a.stage()
		scale := touchScale(st.set.base, a.currentViewSize(), st.safe)
		if scale <= 0 {
			return
		}
		end := ev.Phase == core.GestureEnded
		a.moveTouch(baseTouch.Controls[t.sel].ID, t.from, float64(ev.Translation.X)/scale, float64(ev.Translation.Y)/scale, end)
		if end {
			t.dragging = false
		}
	default:
		t.dragging = false
	}
}

// drawTouchEditor draws the edited layout over the game view in view points: each control as an outline with its caption, the one edited thicker in the scarf color.
func drawTouchEditor(d *core.Drawing, a *app, t *touchEditor) {
	st := a.stage()
	l := editedLayout(st.set, a.settings)
	font := core.Font{Size: 13, Weight: core.FontWeightSemibold, Language: smallFont.Language}
	d.SetTextAlign(core.TextAlignCenter).SetTextBaseline(core.BaselineMiddle)
	for i, f := range placeTouch(l, a.currentViewSize(), st.safe) {
		c := l.Controls[i]
		x, y, w, h := float32(f.Origin.X), float32(f.Origin.Y), float32(f.Size.Width), float32(f.Size.Height)
		line, width := colInk, float32(2)
		if i == t.sel {
			line, width = colScarf, 4
		}
		d.SetFillColor(core.RGBA(0xe9e4d6, 0.75)).SetStrokeColor(line).SetLineWidth(width)
		if c.Shape == input.TouchShapeRect {
			d.BeginPath().RoundRect(x, y, w, h, 8).Fill().Stroke()
		} else {
			d.BeginPath().Ellipse(x+w/2, y+h/2, w/2, h/2).Fill().Stroke()
		}
		d.SetFillColor(colInk).FillText(tr("touch."+c.ID), x+w/2, y+h/2, font)
	}
}
