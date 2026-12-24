package navigation

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/theme"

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

// seen 是 RecentNav 见过、且被显示过的一页。
type seen struct{ loc, title string }

// RecentNav 是后退、前进，外加一叠近期页面的菜单。
//
// 路由器自己就有读数会跟住它，所以触发器的标题与被勾选的那一行不用我们再起一支
// 信号也能跟着它动；近期列表是一片普通切片，由一支盯着 location 的 watch 维护
// （并在菜单打开时再刷新一次，好让页面推完之后才到的标题也能落到行上）。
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
			// 这一页已经排在最前：它只是刚补齐了标题，而标题是路由在它的
			// 视图跑起来之后才设上的。
			recent[0] = now
			return
		}
		rest := slices.DeleteFunc(slices.Clone(recent), func(s seen) bool { return s.loc == now.loc })
		recent = append([]seen{now}, rest[:min(len(rest), 7)]...)
	}
	refresh()
	// 在别处推上去的页面同样算「见过」：这一栏看不见那些跳转，
	// 全靠这支 watch 把列表维持成如实的。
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
