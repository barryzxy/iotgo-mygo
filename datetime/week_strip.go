package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type weekThumb struct{ id uint64 }

// WeekStrip picks a day in its week; the mark slides.
func WeekStrip(label string, day *time.Time) ui.Element {
	c := ui.Current()
	if label == "" || day == nil || day.IsZero() {
		panic("datetime: WeekStrip needs a label and a day")
	}
	t := c.Theme()
	loc := locale()
	start := day.AddDate(0, 0, -((int(day.Weekday()) - int(c.Region().FirstWeekday) + 7) % 7))
	sel := days(start, *day)
	shown := sel
	names := i18n.Weekdays(loc, i18n.Narrow, true)
	today := c.Now()
	root := ui.Column().Style(s.AlignSelf(s.Start))
	id, changed := root.ID(), false
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.RadioGroup(func() {
			for i := range 7 {
				d := start.AddDate(0, 0, i)
				// TODO(mygo 1.0): ui.RadioBase takes a signal in 1.0, not a pointer: keep sel in a *ui.Signal and pass it
				b := kit.Press(ui.RadioBase(&sel, i).Label(i18n.FormatDate(loc, d, i18n.DateOptions{Skeleton: "yMMMEd"})).
					Style(s.Radius(t.Radius))).Key(i)
				bg, fg := s.Palette.Accent.Alpha(0), s.Palette.Text
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if i == shown {
					fg = s.Palette.AccentText
				} else if b.Hovered() {
					bg = s.Palette.SurfaceHover
				}
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
				// One cell stacks the mark under the day.
				b.Children(func() {
					ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if i == shown {
							// TODO(mygo 1.0): .Transition(ui.ElementTransition{Animation: &ui.Snappy, Match: weekThumb{id}}) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Transition(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Key("mark").Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.Background(s.Palette.Accent), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: weekThumb{id}}))
						}
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Key("face").Style(s.ColumnStart(1), s.RowStart(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(0.5))).Style(s.Width(t.Space(10)), s.Height(t.Space(14))).
							Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(names[d.Weekday()]).Style(s.FontSize(t.Rem(0.75)))
								kit.Numeric(i18n.FormatDate(loc, d, i18n.DateOptions{Skeleton: "d"})).Style(s.FontWeight(s.Bold))
								dot := s.Palette.Accent.Alpha(0)
								if sameDay(d, today) {
									dot = s.Palette.Accent
									if i == shown {
										dot = s.Palette.AccentText
									}
								}
								// TODO(mygo 1.0): .Background(dot) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(dot))
							})
					})
				})
				changed = kit.Changed(b, sound.Select) || changed
			}
		}).Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)))
	})
	if changed {
		*day = onDay(start.AddDate(0, 0, sel), *day)
		root.SetChanged()
		kit.Log("WeekStrip", "picked", "index", sel)
	}
	return root
}
