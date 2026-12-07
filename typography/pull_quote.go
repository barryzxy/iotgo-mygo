package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PullQuote is large centered quoted text fading up.
func PullQuote(quote, attribution string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(quote).Style(s.FontSize(t.Rem(1.5)), s.TextAlign(s.Center))
		kit.Muted(attribution)
	})
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: 8}, 0)
}
