package form

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RequiredLegendOptions tune a RequiredLegend.
type RequiredLegendOptions struct {
	// Text follows the mark; "Required" when empty.
	Text string
}

// RequiredLegend explains the required mark; it fades in.
func RequiredLegend(o RequiredLegendOptions) ui.Element {
	c := ui.Current()
	def(&o.Text, "Required")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Label("* " + o.Text)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(row, s.Transform{}, 0).Children(func() {
		ui.Text("*").Style(s.TextColor(s.Palette.Danger), s.FontWeight(600))
		kit.Muted(o.Text)
	})
}
