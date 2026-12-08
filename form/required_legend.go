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
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Label("* " + o.Text)
	return kit.Arrive(row, s.Transform{}, 0).Children(func() {
		ui.Text("*").Style(s.TextColor(s.Palette.Danger), s.FontWeight(600))
		kit.Muted(o.Text)
	})
}
