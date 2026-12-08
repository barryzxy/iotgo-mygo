package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sheet is a centered paper page; it rises in.
func Sheet(content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	page := kit.Card().Style(s.Width(s.Fill), s.MaxWidth(t.Rem(48)), s.Margin(0, s.AutoMargin), s.Gap(t.Space(3)), s.Padding(theme.InsetSection.Pad()))
	return kit.Arrive(page, s.Transform{Y: 12}, 0).Children(content)
}
