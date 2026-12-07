package chart

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DonutOptions tune a Donut.
type DonutOptions struct {
	Size float32
	// Format prints values; Total names the sum.
	Format, Total string
}

// Donut is a ring with the total in its center.
func Donut(label string, names []string, vs []float64, at *int, o DonutOptions) ui.Element {
	c := ui.Current()
	def(&o.Format, "%g")
	def(&o.Total, "Total")
	sum := 0.0
	for _, v := range vs {
		sum += v
	}
	t := c.Theme()
	return pies(label, names, vs, at, o.Size, 0.62, o.Format, "Donut", func() {
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(fmt.Sprintf(o.Format, sum)).Style(s.FontSize(t.Rem(1.4)), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Total).Style(s.FontSize(t.Rem(0.8)))
		})
	})
}
