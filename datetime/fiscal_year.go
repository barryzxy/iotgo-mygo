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
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(now.Add(time.Hour).Sub(c.Now()))
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		ui.Text(label).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			for q, name := range o.Quarters {
				from, to := addMonths(start, 3*q), addMonths(start, 3*q+3)
				f := min(max(float64(now.Sub(from))/float64(to.Sub(from)), 0), 1)
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(q)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Gap(t.Space(1))).Children(func() {
					feedback.Progress(name, f)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(name).Style(s.FontSize(t.Rem(0.75)))
				})
			}
		})
	})
}
