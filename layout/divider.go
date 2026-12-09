package layout

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DividerOptions tune a Divider.
type DividerOptions struct {
	// Label sits on the line's center when set.
	Label string
}

// Divider is a hairline, labeled or not. Like Section's rule it does not grow
// in: 见 section.go，那条注释记的就是这段进场被反复重播的回归。
func Divider(o DividerOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		hair := func(key string) {
			ui.Box().Key(key).Style(s.Grow(1), s.Basis(0), s.Height(1), s.Background(s.Palette.Border))
		}
		hair("start")
		if o.Label != "" {
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)))
			hair("end")
		}
	})
}
