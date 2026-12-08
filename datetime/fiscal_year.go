package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FiscalYearOptions tune a FiscalYear.
type FiscalYearOptions struct {
	// Quarters name the four quarters.
	Quarters [4]string
}

// FiscalYear fills four quarter bars by the time elapsed.
func FiscalYear(label string, start time.Time, o FiscalYearOptions) ui.Element {
	c := ui.Current()
	if label == "" || start.IsZero() || !start.Equal(monthOf(start)) {
		panic("datetime: FiscalYear needs a label and a start at a month's first midnight")
	}
	if o.Quarters == ([4]string{}) {
		o.Quarters = [4]string{"Q1", "Q2", "Q3", "Q4"}
	}
	t := c.Theme()
	// Bars move once an hour, on the hour.
	now := c.Now().Truncate(time.Hour)
	if now.Before(addMonths(start, 12)) {
		c.After(now.Add(time.Hour).Sub(c.Now()))
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		ui.Text(label).Style(s.FontWeight(s.Bold))
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			for q, name := range o.Quarters {
				from, to := addMonths(start, 3*q), addMonths(start, 3*q+3)
				f := min(max(float64(now.Sub(from))/float64(to.Sub(from)), 0), 1)
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(t.Space(1))).Children(func() {
					feedback.Progress(name, f)
					kit.Muted(name).Style(s.FontSize(t.Rem(0.75)))
				}).Key(q)
			}
		})
	})
}
