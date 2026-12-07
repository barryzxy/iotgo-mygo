package motion

import (
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThrowableOptions tune a Throwable.
type ThrowableOptions struct {
	// Slots is how many places the tile can land; 3.
	Slots int
}

// Throwable is a tile thrown along slots, landing in one.
func Throwable(label string, slot *int, o ThrowableOptions) ui.Element {
	c := ui.Current()
	if o.Slots == 0 {
		o.Slots = 3
	}
	if label == "" || slot == nil || o.Slots < 2 || *slot < 0 || *slot >= o.Slots {
		panic("motion: Throwable needs a label, two or more Slots and a slot among them")
	}
	t := c.Theme()
	size := t.Space(16)
	step := size + t.Space(2)
	dir := float32(1)
	if c.Direction() == ui.RightToLeft {
		dir = -1
	}
	points := make([]ui.Point, o.Slots)
	for i := range points {
		points[i] = ui.Point{X: dir * step * float32(i)}
	}
	span := step * float32(o.Slots-1)
	// TODO(mygo 1.0): .Width(span + size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(size) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(span+size), s.Height(size))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drag := ui.Local(root, "drag", func() ui.Point { return points[*slot] })
	synced := ui.Local(root, "synced", func() int { return *slot })
	pitch := ui.Local(root, "pitch", func() float32 { return dir * step })
	if *slot != *synced || dir*step != *pitch {
		*synced, *pitch, *drag = *slot, dir*step, points[*slot]
	}
	return root.Children(func() {
		for i := range o.Slots {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Start(step * float32(i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Start(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(step*float32(i)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Size(size, size)
		}
		tile := ui.ButtonBase().Label(label).Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.
			Accent), s.TextColor(s.Palette.
			AccentText)).Size(size, size).
			Draggable(drag, ui.DraggableOptions{Axis: ui.Horizontal,
				Bounds: &ui.Rect{X: min(0, dir*span), W: span}, Snap: ui.Nearest(points...), Animation: ui.Snappy})
		at := int(math.Round(float64(abs(drag.X) / step)))
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch {
		case tile.Shortcut(0, ui.KeyRight):
			*drag = points[min(max(at+int(dir), 0), o.Slots-1)]
		case tile.Shortcut(0, ui.KeyLeft):
			*drag = points[min(max(at-int(dir), 0), o.Slots-1)]
		}
		kit.Press(tile).Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold)) })
		if at != *slot && kit.Resting(tile) {
			*slot, *synced = at, at
			root.SetChanged()
			sound.Play(sound.Drop)
			kit.Log("Throwable", "landed", "slot", at)
		}
	})
}
