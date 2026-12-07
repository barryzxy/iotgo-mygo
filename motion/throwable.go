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
	Slots int
}

// Throwable is a tile thrown along slots, landing in one.
func Throwable(label string, slot *ui.Signal[int], o ThrowableOptions) ui.Element {
	c := ui.Current()
	if o.Slots == 0 {
		o.Slots = 3
	}
	if label == "" || slot == nil || o.Slots < 2 {
		panic("motion: Throwable needs a label, two or more Slots and a slot signal")
	}
	if v := slot.Peek(); v < 0 || v >= o.Slots {
		panic("motion: Throwable needs a slot among its slots")
	}
	root := ui.Box()
	drag := ui.NewSignal(ui.Point{})
	// 一格多大、隔多远都跟着主题走：算成函数，改间距才重排得动。
	cell := func() float32 { return c.Theme().Space(16) }
	step := func() float32 { return cell() + c.Theme().Space(2) }
	span := func() float32 { return step() * float32(o.Slots-1) }
	dir := func() float32 {
		if c.Direction() == ui.RightToLeft {
			return -1
		}
		return 1
	}
	points := func() []ui.Point {
		out := make([]ui.Point, o.Slots)
		for i := range out {
			out[i] = ui.Point{X: dir() * step() * float32(i)}
		}
		return out
	}
	root.Style(s.Width(func() float32 { return span() + cell() }), s.Height(func() float32 { return cell() }))
	return root.Children(func() {
		ui.DynamicOn(func() float32 { return c.Theme().Spacing }, func(_ float32) {
			// 每一格在哪、snap 到哪儿，都按当下的间距算一遍。
			ps := points()
			// 把手停在哪一格：槽位或间距一变就写过去，写在 apply 里。
			ui.Watch(func() ui.Point {
				return ps[min(max(slot.Get(), 0), o.Slots-1)]
			}, func(at, _ ui.Point) {
				drag.Set(at)
			})
			for i := range o.Slots {
				ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(step()*float32(i)), s.Radius(c.Theme().Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Width(cell()), s.Height(cell())).Key(i)
			}
			t := c.Theme()
			tile := ui.ButtonBase().Label(label).Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.Radius(t.Radius), s.Align(s.Center), s.Justify(s.Center), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Style(s.Width(cell()), s.Height(cell())).
				Focusable()
			at := func() int { return int(math.Round(float64(abs(drag.Peek().X) / step()))) }
			tile.Draggable(drag, ui.DraggableOptions{
				Axis:      s.Horizontal,
				Bounds:    &ui.Rect{X: min(0, dir()*span()), W: span()},
				Snap:      ui.Nearest(ps...),
				Animation: ui.Snappy,
				OnSettle: func(p ui.Point) {
					land := int(math.Round(float64(abs(p.X) / step())))
					if land != slot.Peek() {
						slot.Set(land)
						sound.Play(sound.Drop)
						kit.Log("Throwable", "landed", "slot", land)
					}
				},
			})
			landAt := func(i int) {
				i = min(max(i, 0), o.Slots-1)
				if i != slot.Peek() {
					slot.Set(i)
					sound.Play(sound.Drop)
				}
			}
			tile.OnShortcut(0, ui.KeyRight, func() { landAt(at() + int(dir())) })
			tile.OnShortcut(0, ui.KeyLeft, func() { landAt(at() - int(dir())) })
			kit.Press(tile).Children(func() { ui.Text(label).Style(s.FontWeight(s.Bold)) })
		})
	})
}
