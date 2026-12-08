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
	t := ui.Untrack(c.Theme)
	each := t.Space(20)
	reveal := each * float32(len(actions))
	open := -reveal
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		open = reveal
	}
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Overflow(s.ClipX), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	drag := ui.NewSignal(ui.Point{})
	shut := ui.NewSignal(true)
	return root.Children(func() {
		ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Justify(s.End)).Children(func() {
			for i, a := range actions {
				idx := i
				label := a
				b := ui.ButtonBase().Label(label).Style(s.Width(each), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(s.Palette.SurfaceHover)), s.Background(s.Palette.Surface)).Key(idx)
				kit.Press(b).Children(func() { ui.Text(label) })
				kit.Click(b, sound.Tap, func() {
					*chosen = idx
					drag.Set(ui.Point{})
					shut.Set(true)
					root.SetChanged()
					kit.Log("SwipeActions", "chose", "index", idx)
				})
			}
		})
		front := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Background(s.Palette.Background), s.X(func() float32 { return drag.Get().X })).Label("row")
		front.Focusable().Draggable(drag, ui.DraggableOptions{
			Axis:      s.Horizontal,
			Bounds:    &ui.Rect{X: min(open, 0), W: reveal},
			Snap:      ui.Nearest(ui.Point{}, ui.Point{X: open}),
			Animation: ui.Snappy,
			OnSettle: func(at ui.Point) {
				atShut := at.X == 0
				if atShut != shut.Peek() {
					shut.Set(atShut)
					sound.Play(sound.Swipe)
					kit.Log("SwipeActions", "swiped", "open", !atShut)
				}
			},
		})
		front.Children(content)
	})
}
