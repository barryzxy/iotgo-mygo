package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Session is one signed-in session; Location and Icon are optional.
type Session struct {
	ID, Device, Location, Last, Icon string
	Current                          bool
}

// SessionsOptions word the card; Label takes action and device.
type SessionsOptions struct{ Title, SignOut, Current, Empty, Label string }

// Sessions signs out other sessions; cue Close.
func Sessions(sessions *[]Session, o SessionsOptions) ui.Element {
	c := ui.Current()
	if sessions == nil {
		panic("account: Sessions needs sessions")
	}
	ids := make([]string, len(*sessions))
	for i, s := range *sessions {
		if s.Device == "" || s.Last == "" {
			panic(fmt.Sprintf("account: Sessions %q needs a device and last seen", s.ID))
		}
		ids[i] = s.ID
	}
	unique("Sessions", ids)
	def(&o.Title, "Active sessions")
	def(&o.SignOut, "Sign out")
	def(&o.Current, "This device")
	def(&o.Empty, "No other sessions")
	def(&o.Label, "%s %s")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
		kit.CardHead("monitor-smartphone", o.Title, func() { kit.Chip(fmt.Sprint(len(*sessions)), style.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)), style.Padding(t.Space(1.5)))
		list.Children(func() {
			ui.DynamicOn(gen.Get, func(int) {
				if len(*sessions) == 0 {
					empty("monitor-smartphone", o.Empty)
				}
				for i, s := range *sessions {
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(2)), style.Radius(t.Radius), rowExit).Key(s.ID)
					rowHot := wireHover(row)
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						mark := s.Icon
						def(&mark, "monitor")
						ink := style.Palette.TextMuted
						if s.Current {
							ink = style.Palette.Success
						}
						tile(mark, ink, t.Space(9))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(s.Device).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
							// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
								if s.Location != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(s.Location).Style(style.FontSize(t.Rem(0.75)), style.MinWidth(0), style.SingleLine(true))
									dot()
								}
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(s.Last).Style(style.FontSize(t.Rem(0.75)), style.MinWidth(0), style.SingleLine(true))
							})
						})
						if s.Current {
							kit.Chip(o.Current, style.Palette.Success)
							return
						}
						b := outline(fmt.Sprintf(o.Label, o.SignOut, s.Device), o.SignOut, "log-out", style.Palette.Danger)
						// TODO(mygo 1.0): this handler changes remove, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
						b.OnClick(func() {
							id := s.ID
							*sessions = slices.DeleteFunc(slices.Clone(*sessions), func(x Session) bool { return x.ID == id })
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Close)
							kit.Log("Sessions", "signedOut", "count", len(*sessions))
						})
					})
				}
			})
		})
	})
	return root
}
