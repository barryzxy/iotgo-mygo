package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TrayItem 是a tray command。
type TrayItem struct{ Label, Icon, Shortcut string }

// TrayMenuOptions name the tray icon.
type TrayMenuOptions struct{ Label, Icon string }

// TrayMenu 是a tray command menu; opening reports; cue Open。
func TrayMenu(items []TrayItem, chosen *string, o TrayMenuOptions) ui.Element {
	def(&o.Label, "Tray")
	def(&o.Icon, "app-window")
	labels := make([]string, len(items))
	for i, it := range items {
		labels[i] = it.Label
	}
	unique("TrayMenu", labels)
	if len(items) == 0 || chosen == nil {
		panic(fmt.Sprintf("desktop: TrayMenu %q needs items and a chosen command", o.Label))
	}
	t := theme()
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Role(ui.RoleMenuButton).Expanded(open.Get).Style(s.Padding(t.Space(1.5)), s.Radius(t.Radius)))
		triggerHot := kit.
			Hover(trigger)

		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0.6 * max(unit(triggerHot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
		trigger.Children(func() { glyph(o.Icon, 16) })
		trigger.OnClick(func() {
			open.Set(!open.Peek())
			if open.Peek() {
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("TrayMenu", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(56))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(t.Background)).Style(s.BorderWidth(1), s.BorderColor(t.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for _, it := range items {
					item := ui.ButtonBase().Label(it.Label).Role(ui.RoleMenuItem).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Key(strconv.Quote(it.Label))
					itemHot := kit.Hover(
						item)

					item.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Accent.Alpha(unit(itemHot.Get()))
					}, ui.Snappy).Get))
					// 悬停变色交给取色函数：装配时读一次的话，颜色就停在初始值上。
					fg := func() s.Color { return t.Text.Mix(t.AccentText, unit(itemHot.Get())) }
					item.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							if it.Icon != "" {
								glyph(it.Icon, 14).Style(s.TextColor(fg))
							}
							ui.Text(it.Label).Style(s.FontSize(t.Rem(0.8)), s.TextColor(fg), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if it.Shortcut != "" {
								ui.Text(it.Shortcut).Style(s.FontSize(t.Rem(0.74)), s.TextColor(func() s.Color { return fg().Alpha(0.6) }), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
							}
						})
					})
					item.OnClick(func() {
						open.Set(false)
						*chosen = it.Label
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("TrayMenu", "chose")
					})
				}
			})
		})
	})
	return root
}
