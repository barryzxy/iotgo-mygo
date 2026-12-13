package desktop

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem 是a command with an optional shortcut。
type MenuItem struct{ Label, Shortcut string }

// Menu 是a titled list of commands。
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuBar 是an app menu bar; opening reports; cue Open。
func MenuBar(app string, menus []Menu, chosen *string) ui.Element {
	titles, labels := make([]string, len(menus)), []string{}
	for i, m := range menus {
		if len(m.Items) == 0 {
			panic(fmt.Sprintf("desktop: MenuBar menu %q needs items", m.Title))
		}
		for _, it := range m.Items {
			labels = append(labels, it.Label)
		}
		titles[i] = m.Title
	}
	unique("MenuBar", titles)
	// chosen names a command, so labels are unique across menus.
	unique("MenuBar", labels)
	if strings.TrimSpace(app) == "" || chosen == nil {
		panic(fmt.Sprintf("desktop: MenuBar %q needs an app name and a chosen command", app))
	}
	t := theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Background(t.
		SurfaceHover), s.BorderColor(t.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleMenuBar)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	// 每张菜单一个开关信号：弹层要收起来时由 PopoverBase 写它，外观与图标都读它。
	// 开着另一张菜单时，这一张要自己收掉——视图不再每帧重建，没人替它做。
	opens := make([]*ui.Signal[bool], len(menus))
	for i := range opens {
		opens[i] = ui.NewSignal(false)
		kit.TrackOpen(opens[i])
	}
	root.Children(func() {
		ui.Text(app).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
		for i, m := range menus {
			open := opens[i]
			trigger := ui.ButtonBase().Label(m.Title).Role(ui.RoleMenuButton).Expanded(open.Get).Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Key(strconv.Quote(m.Title))
			triggerHot := kit.Hover(trigger)
			trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Border.Alpha(0.6 * max(unit(triggerHot.Get()), unit(open.Get())))
			}, ui.Snappy).Get))
			trigger.Children(func() {
				ui.Text(m.Title).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
			})
			trigger.OnClick(func() {
				if !open.Peek() {
					for j, other := range opens {
						if j != i {
							other.Set(false)
						}
					}
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("MenuBar", "opened")
				}
				open.Set(!open.Peek())
			})
			ui.PopoverBase(trigger, open, func(panel ui.Element) {
				panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(52))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(t.Background)).Style(s.BorderWidth(1), s.BorderColor(t.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0, 0))
				kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
					for _, it := range m.Items {
						item := ui.ButtonBase().Label(it.Label).Role(ui.RoleMenuItem).Style(s.Width(s.Fill), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Key(strconv.Quote(it.Label))
						itemHot := kit.Hover(item)
						item.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Accent.Alpha(unit(itemHot.Get()))
						}, ui.Snappy).Get))
						// 前景随悬停走，所以给的是取色函数而不是这一刻的颜色。
						fg := func(alpha float32) func() s.Color {
							return func() s.Color { return t.Text.Mix(t.AccentText, unit(itemHot.Get())).Alpha(alpha) }
						}
						item.Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center)).Children(func() {
								ui.Text(it.Label).Style(s.FontSize(t.Rem(0.8)), s.TextColor(fg(1)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								if it.Shortcut != "" {
									ui.Text(it.Shortcut).Style(s.FontSize(t.Rem(0.74)), s.TextColor(fg(0.6)), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
								}
							})
						})
						item.OnClick(func() {
							open.Set(false)
							*chosen = it.Label
							root.SetChanged()
							sound.Play(sound.Tap)
							kit.Log("MenuBar", "chose")
						})
					}
				})
			})
		}
	})
	return root
}
