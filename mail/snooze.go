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
	t := ui.Untrack(c.Theme)
	// theTime mirrors *at: a choice compares itself against it, and picking one
	// sets it, which writes the host's time back through ptrTime.
	theTime := ptrTime(at)
	root := card()
	root.Children(func() {
		kit.CardHead("clock", o.Title, nil)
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
				on := func() bool { return theTime.Get().Equal(choice.at) }
				b := timeChoice(choice.label, choice.mark, choice.at.Format(o.Format), on, !choice.available).Key(i)
				kit.Stagger(list, b, i)
				kit.Click(b, sound.Select, func() {
					if !choice.available || on() {
						return
					}
					theTime.Set(choice.at)
					root.SetChanged()
					kit.Log("Snooze", "selected", "choice", i)
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5))).Children(func() {
				glyph("calendar-days", 16).Style(s.TextColor(s.Palette.TextMuted))
				kit.Change(ui.DateInput(theTime).Label(o.Pick).Style(s.Grow(1)), sound.Select, func() {
					root.SetChanged()
					kit.Log("Snooze", "picked")
				})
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
