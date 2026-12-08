package dashboard

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServerLoadOptions word the card; Host names the machine.
type ServerLoadOptions struct{ Title, CPU, Memory, Host string }

// ServerLoad shows CPU and memory bars that warm with load.
func ServerLoad(cpu, memory float64, o ServerLoadOptions) ui.Element {
	c := ui.Current()
	if cpu < 0 || cpu > 100 || memory < 0 || memory > 100 || !finite(cpu) || !finite(memory) {
		panic("dashboard: ServerLoad needs CPU and memory in [0,100]")
	}
	def(&o.Title, "Server load")
	def(&o.CPU, "CPU")
	def(&o.Memory, "Memory")
	t := ui.Untrack(c.Theme)
	heat := func(v float64) s.Color {
		switch {
		case v >= 90:
			return s.Palette.Danger
		case v >= 70:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	root := card()
	root.Children(func() {
		kit.CardHead("server", o.Title, func() {
			if o.Host != "" {
				kit.Chip(o.Host, s.Palette.TextMuted)
			}
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, row := range []struct {
				name, glyph string
				value       float64
			}{{o.CPU, "cpu", cpu}, {o.Memory, "memory-stick", memory}} {

				ink := heat(row.value)
				line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Key(i)

				kit.Stagger(list, line, i).Children(func() {
					tile(row.glyph, ink)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
							ui.Text(row.name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							kit.Numeric(fmt.Sprintf("%.0f%%", row.value)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.TextColor(ink), s.NoShrink(true)).
								ContentTransition(ui.ContentTransition{Numeric: true})
						})
						progress(row.value/100, ink)
					})
				})
			}
		})
	})
	return root
}
