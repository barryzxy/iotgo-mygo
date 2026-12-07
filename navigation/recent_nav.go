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
func RecentNav(label string, r *ui.Router, open *bool, o RecentNavOptions) ui.Element {
	c := ui.Current()
	if label == "" || r == nil || open == nil {
		panic(fmt.Sprintf("navigation: RecentNav %q needs a router and open", label))
	}
	def(&o.Back, "Back")
	def(&o.Forward, "Forward")
	def(&o.Recent, "Recent pages")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1)), style.Align(style.Center)).FocusGroup(ui.Horizontal).Label(label)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	recent := ui.Local(root, "recent", func() []seen { return nil })
	now := seen{r.Location(), r.Title()}
	if now.title == "" {
		now.title = r.Path()
	}
	// Newest first; a page seen again moves up.
	if len(*recent) == 0 || (*recent)[0] != now {
		rest := slices.DeleteFunc(*recent, func(s seen) bool { return s.loc == now.loc })
		*recent = append([]seen{now}, rest[:min(len(rest), 7)]...)
	}
	was, list := *open, slices.Clone(*recent)
	moved := func(event string) {
		root.SetChanged()
		kit.Log("RecentNav", event)
	}
	root.Children(func() {
		back, forth := "chevron-left", "chevron-right"
		if c.Direction() == ui.RightToLeft {
			back, forth = forth, back
		}
		if arrowButton(o.Back, back, !r.CanGoBack(), sound.Tap) {
			r.Back()
			moved("back")
		}
		if arrowButton(o.Forward, forth, !r.CanGoForward(), sound.Tap) {
			r.Forward()
			moved("forward")
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(o.Recent).Style(style.Gap(t.Space(1.5)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius))).Expanded(*open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())) }, ui.Snappy).Get)).Children(func() {
			ui.Text(now.title).Style(style.FontWeight(style.Bold), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			chev := ui.Icon(icon.Must("chevron-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			chev.Style(style.Rotate(180 * chev.AnimateTo("turn", unit(*open), ui.Snappy)))
		})
		popup(trigger, open, func() {
			// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(t.Space(56)), style.Gap(t.Space(0.5))).Children(func() {
				for _, s := range list {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(s.loc)
					kit.Click(checked(s.title, s.loc == now.loc, nil), sound.Tap, func() {
						*open = false
						if s.loc != now.loc {
							r.Push(s.loc)
							moved("opened recent")
						}
					})
				}
			})
		})
	})
	reopened(root, was, *open, "RecentNav")
	return root
}
