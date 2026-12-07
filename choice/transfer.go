package choice

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TransferOptions tune a Transfer; empty titles read Available, Chosen.
type TransferOptions struct {
	// LeftTitle and RightTitle head the lists.
	LeftTitle, RightTitle string
}

type transferMatch struct {
	id   uint64
	item string
}

// Transfer is two lists whose items fly across when clicked.
func Transfer(left, right *[]string, o TransferOptions) ui.Element {
	c := ui.Current()
	if left == nil || right == nil {
		panic("choice: Transfer needs both lists")
	}
	distinct("Transfer", append(slices.Clone(*left), *right...))
	if o.LeftTitle == "" {
		o.LeftTitle = "Available"
	}
	if o.RightTitle == "" {
		o.RightTitle = "Chosen"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch))
	id := root.ID()
	list := func(title string, from, to *[]string, arrow string) {
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Card().Style(style.Grow(1), style.Basis(0), style.Padding(t.Space(1)), style.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				ui.Text(title).Style(style.FontWeight(style.Bold), style.Grow(1))
				kit.Numeric(strconv.Itoa(len(*from))).Style(style.TextColor(style.Palette.TextMuted))
			})
			moved := ""
			for _, item := range *from {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(item)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: transferMatch{id, item}}) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Transition(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.ButtonBase().Label(item).Style(style.Justify(style.Start), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: transferMatch{id, item}}))
				bg := style.Palette.Background
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if row.Hovered() {
					bg = style.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Background(row.AnimateColor("bg", bg, quick)).Children(func() {
					ui.Text(item).Style(style.SingleLine(true), style.Grow(1))
					// TODO(mygo 1.0): .Opacity(row.AnimateTo("hint", unit(row.Hovered()), quick)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					ui.Icon(icon.Must(arrow)).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.TextMuted), style.Opacity(row.AnimateTo("hint", unit(row.Hovered()), quick)))
				})
				if kit.Clicked(row, sound.Drop) {
					moved = item
				}
			}
			if moved != "" {
				*from = slices.DeleteFunc(slices.Clone(*from), func(s string) bool { return s == moved })
				*to = append(slices.Clone(*to), moved)
				root.SetChanged()
				kit.Log("Transfer", "moved", "left", len(*left), "right", len(*right))
			}
		})
	}
	return root.Children(func() {
		list(o.LeftTitle, left, right, "arrow-right")
		list(o.RightTitle, right, left, "arrow-left")
	})
}
