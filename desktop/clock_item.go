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
	def(&o.Format, "Mon Jan 2  15:04")
	t := theme()
	at := clock()
	root := ui.Row().Style(s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Role(ui.RoleStatus)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	return root.Children(func() {
		// 钟面绑到分钟信号上：装配期读一次 now 的话，它永远停在那一刻。
		kit.Numeric(tick(at, o.Format)).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
	})
}
