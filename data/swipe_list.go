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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Role(ui.RoleList).Label(label)
	// The rows are the list's items, so a row that went away leaves
	// through the keyed row it came in as, and one the app adds
	// arrives the same way.
	rows := track(items)
	drop := func(it string, keep bool) {
		rows.Set(slices.DeleteFunc(rows.Peek(), func(s string) bool { return s == it }))
		root.SetChanged()
		if keep {
			*archived = append(*archived, it)
			sound.Play(sound.Swipe)
		} else {
			sound.Play(sound.Delete)
		}
		kit.Log("SwipeList", "removed", "archived", keep)
	}
	// A row leaves by collapsing, so the rows under it move up rather than
	// jump, and the list keeps its height.
	gone := style.Of(style.Exit(style.Collapse(true)), ui.Animate(&ui.Transition{Animation: ui.Snappy, Size: true}))
	// The width is the row's own box, read where it is needed: a drag ends
	// after layout, so the box is there to measure by then.
	width := func() float32 { return root.LayoutBounds().W }
	root.Children(func() {
		ui.For(rows, func(it string) string { return it }, func(it string) {
			drag := ui.NewSignal(ui.Point{})
			row := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.Overflow(style.Clip), style.Radius(t.Radius)).Style(gone).Key(it)
			row.Children(func() {
				ui.Row().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
					ui.Row().Style(style.Grow(1), style.Height(style.Fill), style.Align(style.Center), style.Padding(0, t.Space(4)), style.Background(style.Palette.Success)).Children(func() {
						ui.Icon(icon.Must("archive")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.AccentText))
					})
					ui.Row().Style(style.Grow(1), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.End), style.Padding(0, t.Space(4)), style.Background(style.Palette.Danger)).Children(func() {
						ui.Icon(icon.Must("trash-2")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.AccentText))
					})
				})
				front := ui.Row().Style(style.ColumnStart(1), style.RowStart(1), style.Width(style.Fill), style.Padding(theme.InsetCard.Pad()), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.
					Border), style.Radius(t.Radius)).Focusable().Label(it).
					Draggable(drag, ui.DraggableOptions{Axis: style.Horizontal, Animation: ui.Snappy,
						Snap: func(p ui.Point) ui.Point {
							w := width()
							switch {
							case w > 0 && p.X > w/2:
								return ui.Point{X: w}
							case w > 0 && p.X < -w/2:
								return ui.Point{X: -w}
							}
							return ui.Point{}
						},
						// A throw that went anywhere but back is the row's
						// answer, read as it comes to rest rather than by
						// watching the pointer every frame.
						OnSettle: func(at ui.Point) {
							w := width()
							switch {
							case w > 0 && at.X >= w/2:
								drop(it, true)
							case w > 0 && at.X <= -w/2:
								drop(it, false)
							}
						}})
				front.Children(func() { ui.Text(it).Style(style.SingleLine(true)) })
				front.OnShortcut(ui.Shift, ui.KeyDelete, func() { drop(it, true) })
				front.OnShortcut(0, ui.KeyDelete, func() { drop(it, false) })
				front.OnShortcut(0, ui.KeyBackspace, func() { drop(it, false) })
			})
		})
	})
	return root
}
