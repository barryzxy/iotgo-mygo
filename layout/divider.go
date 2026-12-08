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

// Divider is a hairline, labeled or not, growing from center.
func Divider(o DividerOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
		hair := func(key string) {
			line := ui.Box().Key(key).Style(s.Grow(1), s.Basis(0), s.Height(1), s.Background(s.Palette.Border))
			line.Style(growScaleX(), s.ScaleY(1))
		}
		hair("start")
		if o.Label != "" {
			kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.85)))
			hair("end")
		}
	})
}
