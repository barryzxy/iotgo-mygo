package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hours hold one day's opening and closing times.
type Hours struct {
	Open     bool
	From, To time.Duration
}

// BusinessHoursOptions tune a BusinessHours.
type BusinessHoursOptions struct {
	// Closed shows on closed days; From and To name inputs.
	Closed, From, To string
}

// BusinessHours sets open and close times for each weekday.
func BusinessHours(label string, week *[7]Hours, o BusinessHoursOptions) ui.Element {
	c := ui.Current()
	if label == "" || week == nil {
		panic("datetime: BusinessHours needs a label and a week")
	}
	for d, h := range week {
		if h.From < 0 || h.From >= 24*time.Hour || h.To < 0 || h.To >= 24*time.Hour {
			panic(fmt.Sprintf("datetime: BusinessHours day %d needs times within a day", d))
		}
	}
	def(&o.Closed, "Closed")
	def(&o.From, "%s opens")
	def(&o.To, "%s closes")
	t := c.Theme()
	names := i18n.Weekdays(locale(), i18n.Wide, true)
	first := int(c.Region().FirstWeekday)
	base := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	edit := func(d int, field string) {
		root.SetChanged()
		kit.Log("BusinessHours", "edited", "day", d, "field", field)
	}
	return root.Children(func() {
		for i := range 7 {
			d := (first + i) % 7
			h := &week[d]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(d)
			// TODO(mygo 1.0): .MinHeight(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(t.Space(10)), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(36)), s.NoShrink(true)).Children(func() {
					// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
					if choice.Switch(names[d], &h.Open).Changed() {
						edit(d, "open")
					}
				})
				if !h.Open {
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					kit.Muted(c.Key("closed"), o.Closed).Transition(kit.Enter)
					return
				}
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Row().Key("hours").Style(s.Gap(t.Space(2)), s.Align(s.Center)).Transition(kit.Enter).Children(func() {
					from, to := base.Add(h.From), base.Add(h.To)
					// TODO(mygo 1.0): ui.TimeInput takes a signal in 1.0, not a pointer: keep from in a *ui.Signal and pass it
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if kit.Changed(ui.TimeInput(&from).Label(fmt.Sprintf(o.From, names[d])), sound.Tick) {
						h.From = from.Sub(base)
						edit(d, "from")
					}
					kit.Muted("–")
					// TODO(mygo 1.0): ui.TimeInput takes a signal in 1.0, not a pointer: keep to in a *ui.Signal and pass it
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if kit.Changed(ui.TimeInput(&to).Label(fmt.Sprintf(o.To, names[d])), sound.Tick) {
						h.To = to.Sub(base)
						edit(d, "to")
					}
				})
			})
		}
	})
}
