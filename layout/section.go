package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Section is a muted heading, growing divider and body.
func Section(title string, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Column().Style(s.Gap(t.Space(2))).Children(func() {
		kit.Muted(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)))
		line := ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border)).Style(s.Origin(0, 0.5))
		line.Style(growScaleX(), s.ScaleY(1))
		ui.Column().Style(s.Gap(t.Space(2))).Children(content)
	})
}
