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

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
var rankSlide = ui.ElementTransition{Animation: &ui.Snappy, Position: true}

// Ranking is rows dragged or Alt-arrowed into order.
func Ranking(label string, items *[]string) ui.Element {
	c := ui.Current()
	if label == "" || items == nil {
		panic("choice: Ranking needs a label and items")
	}
	distinct("Ranking", *items)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Label(label)
	id := root.ID()
	move := func(item string, to int) {
		from := slices.Index(*items, item)
		to = min(len(*items)-1, max(0, to))
		if from == to {
			return
		}
		next := slices.Delete(slices.Clone(*items), from, from+1)
		*items = slices.Insert(next, to, item)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("Ranking", "moved", "from", from, "to", to)
	}
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, item := range *items {
			row := ui.Row().Style(s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Cursor(s.CursorGrab)).Focusable().Label(item).
				Drag(rankDrag{id, item}).Transition(rankSlide).Key(item)
			edge := s.Palette.Border
			// TODO(mygo 1.0): ui.DragOver is gone: use el.OnDragOver(func(v T, over bool) { … })
			if d, over := ui.DragOver[rankDrag](row); over && d.id == id && d.item != item {
				edge = s.Palette.Accent
			}
			// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			row.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return edge }, quick).Get)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: kit.Shade(0.06)}))
			// TODO(mygo 1.0): Dragging() is gone: use .OnDragging(func(bool) { … })
			if row.Dragging() {
				// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
				row.Style(ui.LiveOpacity(0.4))
			}
			row.Children(func() {
				ui.Icon(icon.Must("grip-vertical")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .MinWidth(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(i+1)).Style(s.TextColor(s.Palette.TextMuted), s.MinWidth(t.Space(4)))
				ui.Text(item).Style(s.Grow(1))
			})
			// TODO(mygo 1.0): ui.Drop is gone: use el.OnDrop(func(v T, at ui.Point) { … })
			if d, ok := ui.Drop[rankDrag](row); ok && d.id == id {
				move(d.item, i)
			}
			// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
			switch {
			case row.Shortcut(ui.Alt, ui.KeyUp):
				move(item, i-1)
			case row.Shortcut(ui.Alt, ui.KeyDown):
				move(item, i+1)
			}
		}
	})
}
