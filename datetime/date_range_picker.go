package datetime

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DateRangePickerOptions tune a DateRangePicker.
type DateRangePickerOptions struct {
	// Calendar names its month buttons.
	Calendar RangeCalendarOptions
}

// DateRangePicker is a field opening a range calendar popover.
func DateRangePicker(label string, start, end *time.Time, o DateRangePickerOptions) ui.Element {
	c := ui.Current()
	if label == "" || start == nil || end == nil {
		panic("datetime: DateRangePicker needs a label and dates")
	}
	t := c.Theme()
	loc := locale()
	shown := i18n.FormatDate(loc, *start, i18n.DateOptions{Skeleton: "yMMMd"}) + " – " +
		i18n.FormatDate(loc, *end, i18n.DateOptions{Skeleton: "yMMMd"})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	field := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(field, "open", func() bool { return false })
	border := s.Palette.Border
	if *open || field.Hovered() {
		border = s.Palette.Accent
	}
	field.Background(s.Palette.Background).Border(1, field.AnimateColor("border", border, ui.Snappy)).Expanded(*open).
		Children(func() {
			ui.Icon(icon.Must("calendar")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(shown).ContentTransition(ui.ContentTransition{})
		})
	if field.Clicked() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("DateRangePicker", "open")
		}
	}
	ui.Popover(field, open, func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if RangeCalendar(start, end, o.Calendar).Changed() {
			field.SetChanged()
		}
	})
	return field
}
