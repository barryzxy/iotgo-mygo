package choice

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type rankDrag struct {
	id   uint64
	item string
}

var rankSlide = ui.Animate(&ui.Transition{Position: true, Animation: ui.Snappy})

// Ranking is rows dragged or Alt-arrowed into order.
func Ranking(label string, items *[]string) ui.Element {
	c := ui.Current()
	if label == "" || items == nil {
		panic("choice: Ranking needs a label and items")
	}
	distinct("Ranking", *items)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Label(label)
	id := root.ID()
	rev := ui.NewSignal(0)
	move := func(item string, to int) {
		from := slices.Index(*items, item)
		to = min(len(*items)-1, max(0, to))
		if from == to {
			return
		}
		next := slices.Delete(slices.Clone(*items), from, from+1)
		*items = slices.Insert(next, to, item)
		rev.Set(rev.Get() + 1)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Ranking", "moved", "from", from, "to", to)
	}
	return root.Children(func() {
		ui.For(func() []string { rev.Get(); return *items }, func(item string) string { return item }, func(item string) {
			i := slices.Index(*items, item)
			over := ui.NewSignal(false)
			dragging := ui.NewSignal(false)
			row := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Cursor(s.CursorGrab), rankSlide).
				Focusable().Label(item).Drag(rankDrag{id, item}).Key(item)
			row.Style(s.Dynamic(func() s.Attr {
				edge := s.Palette.Border
				if over.Get() {
					edge = s.Palette.Accent
				}
				opacity := float32(1)
				if dragging.Get() {
					opacity = 0.4
				}
				return s.Of(
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(edge),
					s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}),
					s.Opacity(opacity),
				)
			}), ui.Animate(&ui.Transition{Colors: true, Opacity: true, Animation: quick}))
			row.OnDragOver(func(d rankDrag, in bool) {
				over.Set(in && d.id == id && d.item != item)
			})
			row.OnDragging(dragging.Set)
			row.OnDrop(func(d rankDrag, _ ui.Point) {
				if d.id == id {
					move(d.item, i)
				}
			})
			row.OnShortcut(ui.Alt, ui.KeyUp, func() {
				move(item, slices.Index(*items, item)-1)
			})
			row.OnShortcut(ui.Alt, ui.KeyDown, func() {
				move(item, slices.Index(*items, item)+1)
			})
			row.OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerPress {
					row.Focus()
				}
			})
			row.Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				kit.Numeric(func() string { rev.Get(); return strconv.Itoa(slices.Index(*items, item) + 1) }).Style(s.TextColor(s.Palette.TextMuted), s.MinWidth(t.Space(4)))
				ui.Text(item).Style(s.Grow(1))
			})
		})
	})
}
