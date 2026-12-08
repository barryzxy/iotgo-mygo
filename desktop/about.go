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
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(6), t.Space(5))).Children(func() {
			icon := tile(o.Icon, s.Palette.Accent, t.Space(18)).Style(s.Radius(t.Radius*3), s.Margin(0, 0, t.Space(2), 0))
			kit.Arrive(icon, s.Transform{Scale: 0.6, Rotate: -12}, 0)
			ui.Text(app).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
			if o.Version != "" {
				ui.Textf(o.Format, o.Version).Style(s.Font("monospace"), s.FontSize(t.Rem(0.76)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
			}
			if o.Credits != "" {
				kit.Muted(o.Credits).Style(s.FontSize(t.Rem(0.78)), s.Width(s.Fill), s.MaxWidth(t.Space(80)), s.TextAlign(s.Center), s.Wrap(true), s.Margin(t.Space(2), 0, 0, 0))
			}
			if o.Copyright != "" {
				ui.Text(o.Copyright).Style(s.FontSize(t.Rem(0.68)), s.TextColor(s.Palette.TextMuted.Alpha(0.8)), s.Width(s.Fill), s.TextAlign(s.Center))
			}
		})
	})
}
