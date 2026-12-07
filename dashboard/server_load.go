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
	t := c.Theme()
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
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetCard.Pad()))
		list.Children(func() {
			for i, row := range []struct {
				name, glyph string
				value       float64
			}{{o.CPU, "cpu", cpu}, {o.Memory, "memory-stick", memory}} {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				ink := heat(row.value)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				line := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
				kit.Stagger(list, line, i).Children(func() {
					tile(row.glyph, ink)
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(row.name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
