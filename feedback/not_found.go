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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.AlignSelf(s.Center), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(theme.InsetSection.Pad())).
		Role(ui.RoleStatus).Label(o.Title)
	kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0)
	root.Children(func() {
		code := ui.Text(o.Code).Style(s.FontSize(t.Rem(4)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent.Alpha(0.85)))
		kit.Arrive(code, s.Transform{Scale: 0.8}, 0)
		ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.15)))
		kit.Muted(o.Text).Style(s.TextAlign(s.Center))
		home = button(o.Home, true).Style(s.Margin(t.Space(2), 0, 0, 0))
		kit.Click(home, sound.Tap, func() {
			kit.Log("NotFound", "home")
		})
	})
	return root, home
}
