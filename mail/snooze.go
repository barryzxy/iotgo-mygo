package mail

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SnoozeOptions word the card and its choices; Format shows times.
type SnoozeOptions struct{ Title, Later, Tomorrow, Pick, Format string }

// Snooze selects a later reading time; cue Select.
func Snooze(at *time.Time, o SnoozeOptions) ui.Element {
	c := ui.Current()
	if at == nil || at.IsZero() {
		panic("mail: Snooze needs a time")
	}
	def(&o.Title, "Snooze until")
	def(&o.Later, "Later today")
	def(&o.Tomorrow, "Tomorrow")
	def(&o.Pick, "Pick date")
	def(&o.Format, "Mon 15:04")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("clock", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			now := c.Now()
			later, available := laterToday(now)
			tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 9, 0, 0, 0, now.Location())
			choices := []struct {
				label, mark string
				at          time.Time
				available   bool
			}{{o.Later, "sunset", later, available}, {o.Tomorrow, "sunrise", tomorrow, true}}
			for i, choice := range choices {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := timeChoice(choice.label, choice.mark, choice.at.Format(o.Format), at.Equal(choice.at), !choice.available)
				kit.Stagger(list, b, i)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && choice.available && !at.Equal(choice.at) {
					*at = choice.at
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Snooze", "selected", "choice", i)
				}
			}
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				glyph("calendar-days", 16).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if kit.Changed(ui.DateInput(at).Label(o.Pick).Style(s.Grow(1)), sound.Select) {
					root.SetChanged()
					kit.Log("Snooze", "picked")
				}
			})
		})
	})
	return root
}

// laterToday is three hours on, on the local hour.
func laterToday(now time.Time) (time.Time, bool) {
	h := now.Add(3 * time.Hour)
	later := h.Add(-time.Duration(h.Minute())*time.Minute - time.Duration(h.Second())*time.Second - time.Duration(h.Nanosecond()))
	return later, later.Year() == now.Year() && later.YearDay() == now.YearDay()
}
