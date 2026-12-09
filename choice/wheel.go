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
	t := ui.Untrack(c.Theme)
	row, n := t.Space(8), len(items)
	at := func(y float32) int { return min(n-1, max(0, int(math.Round(float64(-y/row))))) }
	root := ui.Box().Style(s.Height(row*5), s.MinWidth(t.Space(30)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Focusable().Label(label).Role(ui.RoleSlider)
	off := ui.NewSignal(ui.Point{Y: -float32(*selected) * row})
	tick := ui.NewSignal(*selected)
	user := ui.NewSignal(false)
	spin := ui.NewSignal(float32(0))
	dragging := ui.NewSignal(false)
	key := func(step int) {
		if v := min(n-1, max(0, *selected+step)); v != *selected {
			*selected = v
			off.Set(ui.Point{Y: -float32(v) * row})
			user.Set(true)
			root.SetChanged()
			kit.Log("Wheel", "keyed", "index", v)
		}
	}
	root.OnScroll(func(ev ui.ScrollEvent) bool {
		spin.Set(spin.Get() + ev.DY)
		st := int(spin.Get() / row)
		spin.Set(spin.Get() - float32(st)*row)
		if st != 0 {
			key(st)
		}
		return true
	})
	root.OnShortcut(0, ui.KeyDown, func() { key(1) })
	root.OnShortcut(0, ui.KeyUp, func() { key(-1) })
	root.Range(0, float64(n-1), float64(*selected)).Step(1)
	return root.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Top(row*2), s.Left(t.Space(1)), s.Right(t.Space(1)), s.Height(row), s.Radius(t.Radius), s.Background(s.Palette.Surface))
		// shown 只是拖拽的起点：给个初值就行，往后的跟随交给 Draggable。
		shown := ui.NewSignal(off.Peek())
		col := ui.Column().Style(s.Position(s.Absolute), s.Top(row*2), s.Left(0), s.Right(0), s.Cursor(s.CursorGrab))
		col.Draggable(off, ui.DraggableOptions{
			Axis:      s.Vertical,
			Bounds:    &ui.Rect{Y: -float32(n-1) * row, H: float32(n-1) * row},
			Snap:      func(p ui.Point) ui.Point { return ui.Point{Y: -float32(at(p.Y)) * row} },
			Animation: ui.Snappy,
			Dragging:  dragging,
			Shown:     shown,
			OnSettle: func(p ui.Point) {
				if i := at(p.Y); i != *selected {
					*selected = i
					root.SetChanged()
					kit.Log("Wheel", "dragged", "index", i)
				}
				user.Set(false)
			},
		})
		shownY := func() float32 { return shown.Get().Y }
		// shown 与 tick 都按 *selected 播种，装配那一趟量不出差别；比上一趟是为了宿主
		// 重装配整页时，不把同一次落格再报成刚跨过一格。
		kit.WhenMoved(shown.Get, func(_, _ ui.Point) {
			if dragging.Get() {
				user.Set(true)
			}
			if i := at(shownY()); i != tick.Peek() {
				tick.Set(i)
				if user.Get() {
					sound.Play(sound.Tick)
				}
			}
		})
		col.Children(func() {
			for i, item := range items {
				// 远近算的是「这一刻离中线多远」：写成绑定，行才跟着滚，而不是建件时定死。
				d := func() float32 { return float32(math.Abs(float64(float32(i)*row+shownY()))) / row }
				ui.Text(item).Style(s.SingleLine(true), s.Height(row), s.TextAlign(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Opacity(func() float32 { return max(0.25, 1-0.3*d()) }), s.ScaleX(func() float32 { return max(0.8, 1-0.06*d()) }), s.ScaleY(func() float32 { return max(0.8, 1-0.06*d()) })).Key(i)
			}
		})
	})
}
