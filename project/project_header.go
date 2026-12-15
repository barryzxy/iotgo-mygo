package project

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProjectHeaderOptions set the icon; Subtitle is optional.
type ProjectHeaderOptions struct{ Icon, Subtitle string }

// ProjectHeader 显示图标、名称与标签页；提示音是 Select。
func ProjectHeader(name string, tab *string, tabs []string, o ProjectHeaderOptions) ui.Element {
	c := ui.Current()
	if name == "" || tab == nil || len(tabs) == 0 {
		panic(fmt.Sprintf("project: ProjectHeader %q needs tabs and state", name))
	}
	unique("ProjectHeader", tabs)
	if !slices.Contains(tabs, *tab) {
		panic(fmt.Sprintf("project: ProjectHeader %q has no tab %q", name, *tab))
	}
	def(&o.Icon, "folder-kanban")
	t := ui.Untrack(c.Theme)
	// 当前页映成一条信号：文字色、下划线与无障碍的 Checked 都读它，点哪页哪页亮，
	// 而不是把 on 定在装配那一轮（同 Comments 的 draft）。
	tabSig := ptrString(tab)
	root := card()
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(3), t.Space(2), t.Space(3))).Children(func() {
			tile(o.Icon, s.Palette.Accent)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill))
				if o.Subtitle != "" {
					kit.Muted(o.Subtitle).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
				}
			})
		})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Padding(0, t.Space(1.5))).Children(func() {
				for _, item := range tabs {
					on := func() bool { return tabSig.Get() == item }
					b := kit.Press(ui.ButtonBase().Label(item).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.NoShrink(true)).Checked(on)).Key(item)
					bHot := kit.Hover(

						b)

					b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(bHot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Text(item).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(2), t.Space(2.5)))
						// 下划线也念着 on，所以补间是真的会动：切页时亮线自己从旧页滑到新页。
						ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.5)), s.Radius(999), s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0).Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
					})
					b.OnClick(func() {
						if tabSig.Peek() != item {
							tabSig.Set(item)
							sound.Play(sound.Select)
							kit.Log("ProjectHeader", "tab", "tab", tabSig.Peek())
						}
					})
				}
			})
		})
	})
	return root
}
