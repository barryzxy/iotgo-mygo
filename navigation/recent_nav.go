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
// In 1.0 the current page lives in a signal so the trigger title and the
// check
// follow router moves; the recent list is a plain slice rebuilt on each pop-open.
// arrowButton now takes an off binding and an onClick callback instead of
// returning whether it fired, and hover rides a signal feeding an animated bg.
func RecentNav(label string, r *ui.Router, open *bool, o RecentNavOptions) ui.Element {
	c := ui.Current()
	if label == "" || r == nil || open == nil {
		panic(fmt.Sprintf("navigation: RecentNav %q needs a router and open", label))
	}
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	def(&o.Recent, "Recent pages")
	t := c.Theme()
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1)), style.Align(style.Center)).FocusGroup(ui.Horizontal).Label(label)
	sig := ptrBool(open)
	var recent []seen
	cur := ui.NewSignal(seen{})
	refresh := func() {
		title := r.Title()
		if title == "" {
			title = r.Path()
		}
		now := seen{r.Location(), title}
		if len(recent) == 0 || recent[0] != now {
			rest := slices.DeleteFunc(slices.Clone(recent), func(s seen) bool { return s.loc == now.loc })
			recent = append([]seen{now}, rest[:min(len(rest), 7)]...)
		}
		cur.Set(now)
	}
	refresh()
	moved := func(event string) {
		refresh()
		kit.Log("RecentNav", event)
	}
	root.Children(func() {
		back, forth := "chevron-left", "chevron-right"
		if c.Direction() == ui.RightToLeft {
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
			ui.Text(func() string { return cur.Get().title }).Style(style.FontWeight(style.Bold), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			turn := ui.AnimateTo(func() float32 { return unit(sig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("chevron-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
				Style(style.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		popup(trigger, sig, func() {
			ui.Column().Style(style.Width(t.Space(56)), style.Gap(t.Space(0.5))).Children(func() {
				for _, s := range recent {
					kit.Click(checked(s.title, s.loc == cur.Peek().loc, nil).Key(s.loc), sound.Tap, func() {
						sig.Set(false)
						if s.loc != cur.Peek().loc {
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
