package desktop

import (
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AboutOptions describe the app; Format words the version.
type AboutOptions struct{ Icon, Version, Format, Copyright, Credits string }

// About is an app's about window.
func About(app string, o AboutOptions) ui.Element {
	c := ui.Current()
	def(&o.Icon, "app-window")
	def(&o.Format, "Version %s")
	if strings.TrimSpace(app) == "" {
		panic("desktop: About needs an app name")
	}
	t := c.Theme()
	root := window().Role(ui.RoleGroup).Label(app)
	return root.Children(func() {
		titleBar("", true, nil)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(6), t.Space(5))).Children(func() {
			// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			icon := tile(o.Icon, s.Palette.Accent, t.Space(18)).Style(s.Radius(t.Radius*3), s.Margin(0, 0, t.Space(2), 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(icon, s.Transform{Scale: 0.6, Rotate: -12}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(app).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
			if o.Version != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf(o.Format, o.Version).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
			}
			if o.Credits != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Credits).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.MaxWidth(t.Space(80)), s.TextAlign(s.Center), s.Wrap(true), s.Margin(t.Space(2), 0, 0, 0))
			}
			if o.Copyright != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Copyright).Style(s.FontSize(t.Rem(0.68)), s.TextColor(s.Palette.TextMuted.Alpha(0.8)), s.Width(s.Fill), s.TextAlign(s.Center))
			}
		})
	})
}
