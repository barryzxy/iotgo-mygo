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
	t := ui.Untrack(c.Theme)
	loc := locale()
	lo, hi := dateState(start), dateState(end)
	// 摘要与边线都读信号：挑完一段只换字换色，场子不必重造。
	shown := func() string {
		return i18n.FormatDate(loc, lo.Get(), i18n.DateOptions{Skeleton: "yMMMd"}) + " – " +
			i18n.FormatDate(loc, hi.Get(), i18n.DateOptions{Skeleton: "yMMMd"})
	}
	field := kit.Press(ui.ButtonBase().Label(label).Style(s.Gap(t.Space(2)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
	fieldHot := kit.
		Hover(field)

	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	field.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
		if open.Get() || fieldHot.Get() {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}, ui.Snappy).Get)).Expanded(open).
		Children(func() {
			ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(shown).ContentTransition(ui.ContentTransition{})
		})
	field.OnClick(func() {
		open.Set(!open.Peek())
		if open.Peek() {
			sound.Play(sound.Open)
			kit.Log("DateRangePicker", "open")
		}
	})
	ui.Popover(field, open, func(panel ui.Element) {
		RangeCalendar(start, end, o.Calendar).OnChange(func() { field.SetChanged() })
	})
	return field
}
