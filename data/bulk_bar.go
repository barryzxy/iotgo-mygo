package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Action 是操作文案与 Lucide 图标。
type Action struct{ Label, Icon string }

// BulkBarOptions 用于配置 BulkBar。
type BulkBarOptions struct {
	// Selected 接收 count 的格式化文案。
	Selected, Clear string
	// Chose 在用户选定操作后回调，参数为下标。
	Chose func(i int)
	// Cleared 在用户清空选中时回调；栏会先清零 count。
	Cleared func()
}

// BulkBar 在 count>0 时滑出操作；count 归宿主，
// 显示时再读。1.0 视图只装配一次，若把 count 当值
// 传入会永远显/隐错。
func BulkBar(count *int, actions []Action, chosen *int, o BulkBarOptions) ui.Element {
	c := ui.Current()
	actionsValid("BulkBar", actions)
	if count == nil || *count < 0 || chosen == nil || *chosen < -1 || *chosen >= len(actions) {
		panic("data: BulkBar needs a count and a choice")
	}
	def(&o.Selected, "%d selected")
	def(&o.Clear, "Clear selection")
	t := ui.Untrack(c.Theme)
	fill, ink := s.Palette.Inverse, s.Palette.InverseText
	if fill.A == 0 {
		fill = s.Palette.Text
	}
	if ink.A == 0 {
		ink = s.Palette.Background
	}
	n := host(count)
	root := ui.Box().Style(s.Width(s.Fill))
	root.Children(func() {
		ui.Show(func() bool { return n.Get() > 0 }, func() {
			bar := ui.Row().Key("bar").Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()), s.Radius(t.Radius*1.5), s.Background(fill), s.TextColor(ink), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(2), Blur: t.Space(6), Spread: 0, Color: kit.Shade(0.2)})).
				// count 归零时栏退出；入场由下方 Arrive 负责。
				Style(s.Exit(s.Y(t.Space(6))), ui.Animate(&ui.Transition{Animation: ui.Snappy, Pose: true}))
			kit.Arrive(bar, s.Transform{Y: t.Space(6)}, 0).Children(func() {
				kit.Numeric(func() string { return fmt.Sprintf(o.Selected, n.Get()) }).Style(s.FontWeight(s.Bold), s.Grow(1))
				for i, a := range actions {
					b := kit.Press(ui.ButtonBase().Label(a.Label).Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Key(i)
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.12 * unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Icon(icon.Must(a.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
						ui.Text(a.Label)
					})
					b.OnClick(func() {
						*chosen = i
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("BulkBar", "chose", "index", i, "count", n.Peek())
						if o.Chose != nil {
							o.Chose(i)
						}
					})
				}
				clear := kit.Press(ui.ButtonBase().Label(o.Clear).Tooltip(o.Clear).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
				clear.Children(func() { ui.Icon(icon.Must("x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
				clear.OnClick(func() {
					// count 经 signal 写入，同步写指针；
					// 栏收起并通知宿主。
					n.Set(0)
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("BulkBar", "cleared")
					if o.Cleared != nil {
						o.Cleared()
					}
				})
			})
		})
	})
	return root
}
