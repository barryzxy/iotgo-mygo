package content

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocSection is a titled group of pages.
type DocSection struct {
	Title, Icon string
	Pages       []string
}

// DocSidebar is a doc tree; folds report too; cue Select.
func DocSidebar(sections []DocSection, current *string) ui.Element {
	c := ui.Current()
	titles, pages := make([]string, len(sections)), []string{}
	for i, s := range sections {
		if s.Icon == "" || len(s.Pages) == 0 {
			panic(fmt.Sprintf("content: DocSidebar section %q needs an icon and pages", s.Title))
		}
		titles[i] = s.Title
		pages = append(pages, s.Pages...)
	}
	unique("DocSidebar", titles)
	unique("DocSidebar", pages)
	if len(sections) == 0 || current == nil || !slices.Contains(pages, *current) {
		panic("content: DocSidebar needs sections and a current page among them")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Role(ui.RoleTree)
	kit.Arrive(root, style.Transform{X: -t.Space(2)}, 0)
	// 视图只装配一次：当前页与各节的展开都落在信号上，按钮、转角与折叠读信号换装。
	cur := ptrString(current)
	opened := make([]*ui.Signal[bool], len(sections))
	for i, s := range sections {
		opened[i] = ui.NewSignal(slices.Contains(s.Pages, *current))
	}
	root.Children(func() {
		for i, s := range sections {
			ui.Column().Style(style.Width(style.Fill)).Children(func() {
				shown := func() bool { return opened[i].Get() }
				h := kit.Press(ui.ButtonBase().Label(s.Title).Style(style.Width(style.Fill), style.Padding(t.Space(1.5), t.Space(2)), style.Radius(t.Radius)).Expanded(shown))
				hHot := kit.
					Hover(h)

				h.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(hHot.Get())) }, ui.Snappy).Get))
				h.Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
						glyph(s.Icon, 16).Style(style.TextColor(style.Palette.TextMuted))
						ui.Text(s.Title).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						// 转角是样式属性，绑在「这一节开着」的读数上，展开与收起各转一次。
						glyph("chevron-right", 14).Style(style.TextColor(style.Palette.TextMuted),
							style.Rotate(ui.AnimateTo(func() float32 { return 90 * unit(shown()) }, ui.Snappy).Get))
					})
				})
				h.OnClick(func() {
					opened[i].Set(!shown())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("DocSidebar", "section", "open", shown())
				})
				layout.Collapse(shown, func() {
					list := ui.Column().Style(style.Width(style.Fill), style.Margin(0, 0, 0, t.Space(4)), style.Padding(t.Space(0.5), 0, t.Space(0.5), t.Space(2)), style.BorderColor(style.Palette.
						Border), style.BorderWidth(0, 0, 0, 1))
					list.Children(func() {
						for i, page := range s.Pages {
							on := func() bool { return cur.Get() == page }
							b := ui.ButtonBase().Label(page).Style(style.Width(style.Fill), style.Padding(t.Space(1.25), t.Space(2)), style.Radius(t.Radius), style.Align(style.Center), style.Justify(style.Start)).Checked(on)
							bHot := kit.Hover(
								b)

							b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
								return t.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent.Alpha(0.1), unit(on()))
							}, ui.Snappy).Get)).Key(strconv.Quote(page))

							b.Children(func() {
								// 字重只能整段重建：1.0 的字重不是可绑定的属性，选中切换时让 ui.Dynamic 重画这一颗字。
								ui.Dynamic(func() {
									txt := ui.Text(page).Style(style.FontSize(t.Rem(0.8)), style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
									if on() {
										txt.Style(style.FontWeight(style.Bold))
									}
								})
							})
							b.OnClick(func() {
								if !on() {
									cur.Set(page)
									root.SetChanged()
									sound.Play(sound.Select)
									kit.Log("DocSidebar", "page", "index", i)
								}
							})
						}
					})
				})
			}).Key(strconv.Quote(s.Title))
		}
	})
	return root
}
