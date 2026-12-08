package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InfoCard is a card with title, body and footer slots.
func InfoCard(title, body string, footer func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(theme.InsetCard.Pad()))
	kit.Lift(root).Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold))
		ui.Text(body).Style(s.TextColor(s.Palette.TextMuted))
		if footer != nil {
			ui.Row().Style(s.Padding(t.Space(2), 0, 0, 0)).Children(footer)
		}
	})
	return root
}
