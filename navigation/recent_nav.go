package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentNavOptions 调整 RecentNav。
type RecentNavOptions struct {
	Back, Forward, Recent string
}

// 看到的是显示的RecentNav 页面。
type seen struct{ loc, title string }

// RecentNav 是back, forward and a menu of recent pages。
//
// 路由器自己的阅读器跟踪，因此触发标题和检查的行
// 在没有我们信号的情况下跟随它的行动；最近的清单很简单
// 切片由手表保存在该位置（并在菜单打开时刷新）
// 打开，因此页面被推送后到达的标题会落在该行上）。
func RecentNav(label string, r *ui.Router, open *bool, o RecentNavOptions) ui.Element {
	c := ui.Current()
	if label == "" || r == nil || open == nil {
		panic(fmt.Sprintf("navigation: RecentNav %q needs a router and open", label))
	}
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	def(&o.Recent, "Recent pages")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1)), style.Align(style.Center)).FocusGroup(ui.Horizontal).Label(label)
	sig := ptrBool(open)
	var recent []seen
	refresh := func() {
		// 三处读数取快照：路由变了由下面那条 Watch 交付，refresh 自己不该挂订阅。
		title := ui.Untrack(r.Title)
		if title == "" {
			title = ui.Untrack(r.Path)
		}
		now := seen{ui.Untrack(r.Location), title}
		if len(recent) > 0 && recent[0].loc == now.loc {
			// 该页面已经在前面：它只获得了标题，这
			// 路径在移动后运行其视图时设置。
			recent[0] = now
			return
		}
		rest := slices.DeleteFunc(slices.Clone(recent), func(s seen) bool { return s.loc == now.loc })
		recent = append([]seen{now}, rest[:min(len(rest), 7)]...)
	}
	refresh()
	// 从其他地方推送的页面仍然算作所看到的：手表保留
	// 诚实地列出该栏看到的点击次数。
	ui.Watch(func() string { return r.Location() }, func(_, _ string) { refresh() })
	moved := func(event string) { kit.Log("RecentNav", event) }
	root.Children(func() {
		back, forth := "chevron-left", "chevron-right"
		if ui.Untrack(c.Direction) == ui.RightToLeft {
			back, forth = forth, back
		}
		arrowButton(o.Back, back, func() bool { return !r.CanGoBack() }, sound.Tap, func() { r.Back(); moved("back") })
		arrowButton(o.Forward, forth, func() bool { return !r.CanGoForward() }, sound.Tap, func() { r.Forward(); moved("forward") })
		hot := ui.NewSignal(false)
		trigger := kit.Press(ui.ButtonBase().Label(o.Recent).Style(style.Gap(t.Space(1.5)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius),
			style.Background(func() style.Color {
				return style.Palette.SurfaceHover.Alpha(unit(sig.Get()) + (1-unit(sig.Get()))*unit(hot.Get()))
			}),
			ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Expanded(sig)
		trigger.OnHover(hot.Set)
		trigger.Children(func() {
			ui.Text(func() string {
				if title := r.Title(); title != "" {
					return title
				}
				return r.Path()
			}).Style(style.FontWeight(style.Bold), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			turn := ui.AnimateTo(func() float32 { return unit(sig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("chevron-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
				Style(style.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		popup(trigger, sig, func() {
			// 菜单在打开时构建：这是一行看到的位置
			// 首次记录后为其页面设置标题。
			refresh()
			at := ui.Untrack(r.Location)
			ui.Column().Style(style.Width(t.Space(56)), style.Gap(t.Space(0.5))).Children(func() {
				for _, s := range recent {
					kit.Click(checked(s.title, s.loc == at, nil).Key(s.loc), sound.Tap, func() {
						sig.Set(false)
						if s.loc != at {
							r.Push(s.loc)
							moved("opened recent")
						}
					})
				}
			})
		})
	})
	return root
}
