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
			// TODO(mygo 1.0): 行列表按 *from 一次性生成，点了之后要重排就得把两侧列表
			// 放进 ui.NewSignalFunc(…, 切片相等判断) 再用 ui.For 跟随重建；
			// root.SetChanged() 只触发 OnChange，不会重绘。
			for _, item := range *from {
				row := ui.ButtonBase().Label(item).Style(style.Justify(style.Start), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: transferMatch{id, item}})).Key(item)
				bg := style.Palette.Background
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if row.Hovered() {
					bg = style.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Style(style.Background(ui.AnimateColorTo(func() style.Color { return bg }, quick).Get)).Children(func() {
					ui.Text(item).Style(style.SingleLine(true), style.Grow(1))
					// TODO(mygo 1.0): .Opacity(row.AnimateTo("hint", unit(row.Hovered()), quick)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					ui.Icon(icon.Must(arrow)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.TextMuted), style.Opacity(ui.AnimateTo(func() float32 { return unit(row.Hovered()) }, quick).Get))
				})
				// 搬运在点击那一刻就地做完：0.11 是「本轮 build 里赋值 moved，循环
				// 结束后同一次调用里改切片」，1.0 的回调要到点击时才跑，那个读取早已
				// 过去，所以把切片改写搬进回调，不再经过中间变量。
				kit.Click(row, sound.Drop, func() {
					*from = slices.DeleteFunc(slices.Clone(*from), func(s string) bool { return s == item })
					*to = append(slices.Clone(*to), item)
					root.SetChanged()
					kit.Log("Transfer", "moved", "left", len(*left), "right", len(*right))
				})
			}
		})
	}
	return root.Children(func() {
		list(o.LeftTitle, left, right, "arrow-right")
		list(o.RightTitle, right, left, "arrow-left")
	})
}
