package choice

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Wheel is a snapping picker wheel that ticks per row.
func Wheel(label string, items []string, selected *int) ui.Element {
	c := ui.Current()
	distinct("Wheel", items)
	if label == "" || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("choice: Wheel needs a label and a valid selection")
	}
	t := c.Theme()
	row, n := t.Space(8), len(items)
	at := func(y float32) int { return min(n-1, max(0, int(math.Round(float64(-y/row))))) }
	// TODO(mygo 1.0): .Height(row * 5) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Height(row*5), s.MinWidth(t.Space(30)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Focusable().Label(label).Role(ui.RoleSlider)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	off := ui.Local(root, "off", func() ui.Point { return ui.Point{Y: -float32(*selected) * row} })
	last := ui.Local(root, "last", func() int { return *selected })
	tick := ui.Local(root, "tick", func() int { return *selected })
	user := ui.Local(root, "user", func() bool { return false })
	spin := ui.Local(root, "spin", func() float32 { return 0 })
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	root.HandleInput(func(ev ui.InputEvent) bool {
		// TODO(mygo 1.0): this ui.InputKind is gone: use OnPointer (ui.PointerEvent), OnPointerMove, OnKey (ui.KeyEvent), OnScroll, OnPinch and OnTouch
		if ev.Kind != ui.InputScroll {
			return false
		}
		*spin += ev.DY
		return true
	})
	step := int(*spin / row)
	*spin -= float32(step) * row
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case root.Shortcut(0, ui.KeyDown):
		step = 1
	case root.Shortcut(0, ui.KeyUp):
		step = -1
	}
	if v := min(n-1, max(0, *selected+step)); v != *selected {
		*selected, *user = v, true
		root.SetChanged()
		kit.Log("Wheel", "keyed", "index", v)
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if was := ui.Local(root, "row", func() float32 { return row }); *selected != *last || *was != row {
		*off, *last, *was = ui.Point{Y: -float32(*selected) * row}, *selected, row
	}
	root.Range(0, float64(n-1), float64(*selected)).Step(1)
	return root.Children(func() {
		// TODO(mygo 1.0): .Top(row * 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Left(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Right(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Right(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(row) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Position(s.Absolute), s.Top(row*2), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Height(row), s.Radius(t.Radius), s.Background(s.Palette.Surface))
		// TODO(mygo 1.0): .Top(row * 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		col := ui.Column().Style(s.Position(s.Absolute), s.Top(row*2), s.Left(0), s.Right(0), s.Cursor(s.CursorGrab))
		col.Draggable(off, ui.DraggableOptions{
			Axis:      ui.Vertical,
			Bounds:    &ui.Rect{Y: -float32(n-1) * row, H: float32(n-1) * row},
			Snap:      func(p ui.Point) ui.Point { return ui.Point{Y: -float32(at(p.Y)) * row} },
			Animation: ui.Snappy,
		})
		// TODO(mygo 1.0): DragOffset is gone: .Draggable(offset, options) writes the offset, a *ui.Signal[ui.Point]
		shown := col.DragOffset().Y
		// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
		*user = *user || col.Dragging()
		if i := at(shown); i != *tick {
			*tick = i
			if *user {
				sound.Play(sound.Tick)
			}
		}
		// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
		if !col.Dragging() && shown == off.Y {
			*user = false
		}
		// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
		if i := at(off.Y); !col.Dragging() && i != *selected {
			*selected, *last = i, i
			root.SetChanged()
			kit.Log("Wheel", "dragged", "index", i)
		}
		col.Children(func() {
			for i, item := range items {
				d := float32(math.Abs(float64(float32(i)*row+shown))) / row
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Height(row) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Opacity(max(0.25, 1-0.3*d)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Text(item).Style(s.SingleLine(true), s.Height(row), s.TextAlign(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Opacity(max(0.25, 1-0.3*d))).Scale(max(0.8, 1-0.06*d), max(0.8, 1-0.06*d))
			}
		})
	})
}
