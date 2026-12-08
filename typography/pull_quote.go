package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PullQuote is large centered quoted text fading up.
func PullQuote(quote, attribution string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		ui.Text(quote).Style(s.FontSize(t.Rem(1.5)), s.TextAlign(s.Center))
		kit.Muted(attribution)
	})
	return kit.Arrive(root, s.Transform{Y: 8}, 0)
}
