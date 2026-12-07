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
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if *open || field.Hovered() {
		border = s.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	field.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get)).Expanded(*open).
		Children(func() {
			ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(shown).ContentTransition(ui.ContentTransition{})
		})
	// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	field.OnClick(func() {
		if *open = !*open; *open {
			sound.Play(sound.Open)
			kit.Log("DateRangePicker", "open")
		}
	})
	ui.Popover(field, open, func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		RangeCalendar(start, end, o.Calendar).OnChange(func() {
			field.SetChanged()
		})
	})
	return field
}
