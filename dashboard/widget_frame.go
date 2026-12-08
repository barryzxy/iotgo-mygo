package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WidgetFrameOptions word the frame; Note sits by the title.
type WidgetFrameOptions struct{ Menu, Refresh, Icon, Note string }

// WidgetFrame frames a widget; menu refresh reloads it; cue Tap.
func WidgetFrame(title string, o WidgetFrameOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || content == nil {
		panic(fmt.Sprintf("dashboard: WidgetFrame %q needs a title and content", title))
	}
	def(&o.Menu, "Widget actions")
	def(&o.Refresh, "Refresh")
	def(&o.Icon, "layout-dashboard")
	t := ui.Untrack(c.Theme)
	root := card()
	loads := ui.NewSignal(0)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			ui.Text(title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if o.Note != "" {
				kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			}
			menu := kit.Press(ui.ButtonBase().Label(o.Menu).Tooltip(o.Menu).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key("menu")
			menuHot := kit.
				Hover(menu)

			menu.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(menuHot.Get())) }, ui.Snappy).Get))
			menu.Children(func() { ui.Icon(icon.Must("ellipsis")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			menu.Menu(func(m *ui.Menu) {
				m.Item(o.Refresh).OnClick(func() {
					// 每次刷新推一格：版本号变了，下面的 DynamicOn 才重做正文。
					loads.Set(loads.Peek() + 1)
					sound.Play(sound.Tap)
					kit.Log("WidgetFrame", "refreshed", "loads", loads.Peek())
				})
			})
		})
		ui.DynamicOn(loads.Get, func(n int) {
			body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad())).Key(n)
			kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(content)
		})
	})
	return root
}
