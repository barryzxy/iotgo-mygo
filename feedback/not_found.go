package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NotFoundOptions tune a NotFound.
type NotFoundOptions struct {
	// Code, Title, Text and Home default to English 404 copy.
	Code, Title, Text, Home string
}

// NotFound is a code, message and home action rising in.
func NotFound(o NotFoundOptions) (root, home ui.Element) {
	c := ui.Current()
	if o.Code == "" {
		o.Code = "404"
	}
	if o.Title == "" {
		o.Title = "Page not found"
	}
	if o.Text == "" {
		o.Text = "The page you asked for is not here."
	}
	if o.Home == "" {
		o.Home = "Go home"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetSection.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(theme.InsetSection.Pad())).
		Role(ui.RoleStatus).Label(o.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(s.Palette.Accent.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		code := ui.Text(o.Code).Style(s.FontSize(t.Rem(4)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent.Alpha(0.85)))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(code, s.Transform{Scale: 0.8}, 0)
		// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
		kit.Muted(o.Text).Style(s.TextAlign(s.Center))
		// TODO(mygo 1.0): .Margin(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		home = button(o.Home, true).Style(s.Margin(t.Space(2), 0, 0, 0))
		kit.Click(home, sound.Tap, func() {
			kit.Log("NotFound", "home")
		})
	})
	return root, home
}
