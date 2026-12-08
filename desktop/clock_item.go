package desktop

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClockItemOptions set the time layout.
type ClockItemOptions struct{ Format string }

// ClockItem is a menu bar clock; it turns each minute.
func ClockItem(o ClockItemOptions) ui.Element {
	c := ui.Current()
	def(&o.Format, "Mon Jan 2  15:04")
	t := c.Theme()
	now := minute()
	root := ui.Row().Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleStatus)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	return root.Children(func() {
		kit.Numeric(now.Format(o.Format)).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
	})
}
