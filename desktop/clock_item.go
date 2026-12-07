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
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleStatus)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(now.Format(o.Format)).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
	})
}
