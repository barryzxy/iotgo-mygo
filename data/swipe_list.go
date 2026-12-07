package data

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwipeList rows swipe right to archive, left to delete.
func SwipeList(label string, items, archived *[]string) ui.Element {
	c := ui.Current()
	if label == "" || items == nil || archived == nil {
		panic(fmt.Sprintf("data: SwipeList %q needs items and an archive", label))
	}
	unique("SwipeList", label, *items)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Role(ui.RoleList).Label(label)
	drop := func(it string, keep bool) {
		*items = slices.DeleteFunc(slices.Clone(*items), func(s string) bool { return s == it })
		root.SetChanged()
		if keep {
			*archived = append(*archived, it)
			sound.Play(sound.Swipe)
		} else {
			sound.Play(sound.Delete)
		}
		kit.Log("SwipeList", "removed", "archived", keep)
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	gone := ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{Collapse: true}}
	// Rows fill the list; exiting rows must not be measured.
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, it := range slices.Clone(*items) {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(it)
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			row := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.Overflow(style.Clip), style.Radius(t.Radius)).Transition(gone)
			// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
			drag := ui.Local(row, "drag", func() ui.Point { return ui.Point{} })
			row.Children(func() {
				ui.Row().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Grow(1), style.Height(style.Fill), style.Align(style.Center), style.Padding(0, t.Space(4)), style.Background(style.Palette.Success)).Children(func() {
						ui.Icon(icon.Must("archive")).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.AccentText))
					})
					// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(style.Grow(1), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.End), style.Padding(0, t.Space(4)), style.Background(style.Palette.Danger)).Children(func() {
						ui.Icon(icon.Must("trash-2")).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.AccentText))
					})
				})
				// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				front := ui.Row().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Padding(theme.InsetCard.Pad()), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Radius(t.Radius)).Focusable().Label(it).
					Draggable(drag, ui.DraggableOptions{Axis: ui.Horizontal, Animation: ui.Snappy,
						Snap: func(p ui.Point) ui.Point {
							switch {
							case w > 0 && p.X > w/2:
								return ui.Point{X: w}
							case w > 0 && p.X < -w/2:
								return ui.Point{X: -w}
							}
							return ui.Point{}
						}})
				front.Children(func() { ui.Text(it).Style(style.SingleLine(true)) })
				// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
				switch {
				case front.Shortcut(ui.Shift, ui.KeyDelete):
					drop(it, true)
				case front.Shortcut(0, ui.KeyDelete), front.Shortcut(0, ui.KeyBackspace):
					drop(it, false)
				case w > 0 && kit.Resting(front) && drag.X >= w:
					drop(it, true)
				case w > 0 && kit.Resting(front) && drag.X <= -w:
					drop(it, false)
				}
			})
		}
	})
	return root
}
