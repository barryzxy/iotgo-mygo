package motion

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwipeActions reveals actions when its row is dragged aside.
func SwipeActions(actions []string, chosen *int, content func()) ui.Element {
	c := ui.Current()
	if len(actions) == 0 || chosen == nil || content == nil {
		panic("motion: SwipeActions needs actions, a chosen pointer and content")
	}
	for _, a := range actions {
		if a == "" {
			panic("motion: SwipeActions actions need labels")
		}
	}
	t := c.Theme()
	each := t.Space(20)
	reveal := each * float32(len(actions))
	open := -reveal
	if c.Direction() == ui.RightToLeft {
		open = reveal
	}
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Overflow(s.ClipX), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	drag := ui.Local(root, "drag", func() ui.Point { return ui.Point{} })
	shut := ui.Local(root, "shut", func() bool { return true })
	was := ui.Local(root, "open", func() float32 { return open })
	if *was != open {
		*was = open
		if !*shut {
			*drag = ui.Point{X: open}
		}
	}
	return root.Children(func() {
		ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Justify(s.End)).Children(func() {
			for i, a := range actions {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Width(each) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(a).Style(s.Width(each), s.Align(s.Center), s.Justify(s.Center))
				bg := s.Palette.Surface
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if b.Hovered() {
					bg = s.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				kit.Press(b.Background(bg)).Children(func() { ui.Text(a) })
				if kit.Clicked(b, sound.Tap) {
					*chosen, *drag, *shut = i, ui.Point{}, true
					root.SetChanged()
					kit.Log("SwipeActions", "chose", "index", i)
				}
			}
		})
		front := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Background(s.Palette.Background)).Draggable(drag, ui.DraggableOptions{Axis: ui.Horizontal,
			Bounds: &ui.Rect{X: min(open, 0), W: reveal}, Snap: ui.Nearest(ui.Point{}, ui.Point{X: open}), Animation: ui.Snappy})
		front.Children(content)
		if at := drag.X == 0; at != *shut && kit.Resting(front) {
			*shut = at
			sound.Play(sound.Swipe)
			kit.Log("SwipeActions", "swiped", "open", !at)
		}
	})
}
