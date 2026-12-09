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

// RecentNavOptions tune a RecentNav.
type RecentNavOptions struct {
	Back, Forward, Recent string
}

// seen is a page RecentNav saw shown.
type seen struct{ loc, title string }

// RecentNav is back, forward and a menu of recent pages.
//
// The router's own readers track, so the trigger title and the checked row
// follow its moves without a signal of ours; the recent list is a plain
// slice kept by a watch on the location (and refreshed when the menu
// opens, so a title that arrived after its page was pushed lands on the row).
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
			// The page is already at the front: it only gained its title, which
			// the route sets when its view runs, after the move.
			recent[0] = now
			return
		}
		rest := slices.DeleteFunc(slices.Clone(recent), func(s seen) bool { return s.loc == now.loc })
		recent = append([]seen{now}, rest[:min(len(rest), 7)]...)
	}
	refresh()
	// A page pushed from elsewhere still counts as seen: the watch keeps the
	// list honest between the clicks this bar sees.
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
			// The menu is built when it opens: this is where a row sees the
			// title its page set after it was first recorded.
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
