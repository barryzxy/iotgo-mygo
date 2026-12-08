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
	gone := ui.ElementTransition{Animation: &ui.Snappy, Exit: &ui.Motion{Collapse: true}}
	// Rows fill the list; exiting rows must not be measured.
	w := root.LayoutBounds().W
	kit.Settle(root, []float32{w}, func() []float32 { return []float32{root.LayoutBounds().W} })
	root.Children(func() {
		for _, it := range slices.Clone(*items) {
			row := ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.Overflow(style.Clip), style.Radius(t.Radius)).Transition(gone).Key(it)
			drag := ui.NewSignal(ui.Point{})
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
