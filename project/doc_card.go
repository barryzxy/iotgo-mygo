package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocCardOptions word the edit line; Author and Preview are optional.
type DocCardOptions struct{ LastEdit, By, Author, Preview, Icon string }

// DocCard shows a document with icon and last edit.
func DocCard(title, lastEdit string, o DocCardOptions) ui.Element {
	c := ui.Current()
	if title == "" || lastEdit == "" {
		panic(fmt.Sprintf("project: DocCard %q needs a title and edit time", title))
	}
	def(&o.LastEdit, "Edited %s")
	def(&o.By, "Edited %s by %s")
	def(&o.Icon, "file-text")
	t := ui.Untrack(c.Theme)
	meta := fmt.Sprintf(o.LastEdit, lastEdit)
	if o.Author != "" {
		meta = fmt.Sprintf(o.By, lastEdit, o.Author)
	}
	root := kit.Lift(card().Style(s.Gap(t.Space(2.5)), s.Padding(t.Space(3))))
	rootHot := kit.
		Hover(root)

	// 角标的透明度与位移共用一条随悬停走的动画值：1.0 里元素不再自己持有
	// 动画名字，值先建好，样式再以 Get 方法值接进去。
	hint := ui.AnimateTo(func() float32 { return unit(rootHot.Get()) }, ui.Snappy)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			tile(o.Icon, s.Palette.Accent)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.75))).Children(func() {
				ui.Text(title).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					if o.Author != "" {
						display.Avatar(o.Author, nil).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.FontSize(t.Rem(0.5)))
					}
					kit.Muted(meta).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
			})
			// 透明度与位移都读同一条动画值，悬停时角标淡入并向左上收一格。
			glyph("arrow-up-right", 16).Style(s.TextColor(s.Palette.Accent), s.Opacity(hint.Get), s.X(func() float32 { return t.Space(1) * (1 - hint.Get()) }))
		})
		if o.Preview != "" {
			kit.Muted(o.Preview).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.SurfaceHover.Alpha(0.6)))
		}
	})
	return root
}
