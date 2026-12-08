package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DatePill shows a weekday and day; changes cross-fade.
func DatePill(day time.Time) ui.Element {
	c := ui.Current()
	if day.IsZero() {
		panic("datetime: DatePill needs a day")
	}
	t := c.Theme()
	loc := locale()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1.5)), s.Padding(t.Space(1), t.Space(3)), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleText).
		Label(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "yMMMEd"}))
	return root.Children(func() {
		ui.Text(i18n.Weekdays(loc, i18n.Abbreviated, true)[day.Weekday()]).Style(s.TextColor(s.Palette.TextMuted)).
			ContentTransition(ui.ContentTransition{})
		kit.Numeric(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "d"})).Style(s.FontWeight(s.Bold)).
			ContentTransition(ui.ContentTransition{})
	})
}
