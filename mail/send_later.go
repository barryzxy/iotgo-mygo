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
	t := ui.Untrack(c.Theme)
	// theTime mirrors *at: a choice compares itself against it, and picking one
	// sets it, which writes the host's time back through ptrTime.
	theTime := ptrTime(at)
	root := card()
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, nil)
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
				on := func() bool { return theTime.Get().Equal(choice.at) }
				b := timeChoice(choice.label, choice.mark, choice.at.Format(o.Format), on, false).Key(i)
				kit.Stagger(list, b, i)
				kit.Click(b, sound.Select, func() {
					if on() {
						return
					}
					theTime.Set(choice.at)
					root.SetChanged()
					kit.Log("SendLater", "selected", "choice", i)
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				glyph("calendar", 16).Style(s.TextColor(s.Palette.TextMuted))
				kit.Change(ui.DateInput(theTime).Label(o.Pick).Style(s.Grow(1)), sound.Select, func() {
					root.SetChanged()
					kit.Log("SendLater", "picked")
				})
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
