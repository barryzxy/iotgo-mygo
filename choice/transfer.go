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
	rev := ui.NewSignal(0)
	list := func(title string, from, to *[]string, arrow string) {
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Card().Style(style.Grow(1), style.Basis(0), style.Padding(t.Space(1)), style.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				ui.Text(title).Style(style.FontWeight(style.Bold), style.Grow(1))
				kit.Numeric(func() string { rev.Get(); return strconv.Itoa(len(*from)) }).Style(style.TextColor(style.Palette.TextMuted))
			})
			ui.For(func() []string { rev.Get(); return *from }, func(item string) string { return item }, func(item string) {
				it := item
				row := ui.ButtonBase().Label(it).Style(style.Justify(style.Start), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: transferMatch{id, it}})).Key(it)
				rowHot := wireHover(row)
				row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					if rowHot.Get() {
						return style.Palette.SurfaceHover
					}
					return style.Palette.Background
				}, quick).Get)).Children(func() {
					ui.Text(it).Style(style.SingleLine(true), style.Grow(1))
					hint := ui.AnimateTo(func() float32 { return unit(rowHot.Get()) }, quick)
					ui.Icon(icon.Must(arrow)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted), style.Opacity(func() float32 { return hint.Get() }))
				})
				kit.Click(row, sound.Drop, func() {
					*from = slices.DeleteFunc(slices.Clone(*from), func(s string) bool { return s == it })
					*to = append(slices.Clone(*to), it)
					rev.Set(rev.Get() + 1)
					root.SetChanged()
					kit.Log("Transfer", "moved", "left", len(*left), "right", len(*right))
				})
			})
		})
	}
	return root.Children(func() {
		list(o.LeftTitle, left, right, "arrow-right")
		list(o.RightTitle, right, left, "arrow-left")
	})
}
