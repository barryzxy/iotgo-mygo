package mail

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SendLaterOptions word the card and choices; Format shows times.
type SendLaterOptions struct{ Title, Tomorrow, Monday, Pick, Format string }

// SendLater selects a scheduled send time; cue Select.
func SendLater(at *time.Time, o SendLaterOptions) ui.Element {
	c := ui.Current()
	if at == nil || at.IsZero() {
		panic("mail: SendLater needs a time")
	}
	def(&o.Title, "Schedule send")
	def(&o.Tomorrow, "Tomorrow morning")
	def(&o.Monday, "Monday morning")
	def(&o.Pick, "Pick date")
	def(&o.Format, "Mon, Jan 2 15:04")
	t := c.Theme()
	root := card()
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, nil)
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			now := c.Now()
			choices := []struct {
				label, mark string
				at          time.Time
			}{
				{o.Tomorrow, "sunrise", time.Date(now.Year(), now.Month(), now.Day()+1, 9, 0, 0, 0, now.Location())},
				{o.Monday, "calendar-days", mondayAfter(now)},
			}
			for i, choice := range choices {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := timeChoice(choice.label, choice.mark, choice.at.Format(o.Format), at.Equal(choice.at), false)
				kit.Stagger(list, b, i)
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !at.Equal(choice.at) {
					*at = choice.at
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("SendLater", "selected", "choice", i)
				}
			}
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				glyph("calendar", 16).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if kit.Changed(ui.DateInput(at).Label(o.Pick).Style(s.Grow(1)), sound.Select) {
					root.SetChanged()
					kit.Log("SendLater", "picked")
				}
			})
		})
	})
	return root
}

// mondayAfter is 9:00 on the first Monday after tomorrow.
func mondayAfter(now time.Time) time.Time {
	days := (8 - int(now.Weekday())) % 7
	if days <= 1 {
		days += 7
	}
	return time.Date(now.Year(), now.Month(), now.Day()+days, 9, 0, 0, 0, now.Location())
}
