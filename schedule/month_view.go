package schedule

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MonthViewOptions word the month; Now overrides the clock.
type MonthViewOptions struct {
	Format, More string
	Weekdays     [7]string
	Now          time.Time
}

// MonthView shows month cells with event chips; cue Select.
func MonthView(month time.Time, events []Event, selected *string, o MonthViewOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("schedule: MonthView needs selection")
	}
	validEvents("MonthView", events)
	def(&o.Format, "January 2006")
	def(&o.More, "+%d more")
	if o.Weekdays == [7]string{} {
		o.Weekdays = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	}
	now := o.Now
	if now.IsZero() {
		now = c.Now()
	}
	t := c.Theme()
	first := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, month.Location())
	start := first.AddDate(0, 0, -int(first.Weekday()))
	root := card()
	root.Children(func() {
		kit.CardHead("calendar", month.Format(o.Format), nil)
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), 0, t.Space(2))).Children(func() {
			for _, name := range o.Weekdays {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(name).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.Padding(0, t.Space(1)))
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(2), t.Space(2)))
		grid.Children(func() {
			for i := range 42 {
				day := start.AddDate(0, 0, i)
				inside := day.Month() == month.Month()
				var list []Event
				for _, lane := range lanes(events, day, 0) {
					list = append(list, lane...)
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Height(t.Space(19)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := ui.Column().Style(s.MinWidth(0), s.Height(t.Space(19)), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Overflow(s.Clip), s.BorderColor(s.Palette.
					Border), s.BorderWidth(1, 0, 0, 0))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				cell.Background(cell.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(0.6*unit(cell.Hovered())), ui.Snappy))
				kit.Stagger(grid, cell, i/7).Children(func() {
					today := sameDate(now, day)
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(unit(today))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					num := ui.Box().Size(t.Space(5), t.Space(5)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(unit(today))))
					num.Children(func() {
						ink := s.Palette.Text
						if !inside {
							ink = s.Palette.TextMuted.Alpha(0.6)
						}
						if today {
							ink = s.Palette.AccentText
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(fmt.Sprint(day.Day())).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink))
					})
					for k, e := range list {
						if k == 2 && len(list) > 3 {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.More, len(list)-2)).Style(s.FontSize(t.Rem(0.6)), s.Padding(0, t.Space(1)))
							break
						}
						monthChip(root, e, selected)
					}
				})
			}
		})
	})
	return root
}

// monthChip is one selectable event line in a cell.
func monthChip(root ui.Element, e Event, selected *string) {
	c := ui.Current()
	t := c.Theme()
	ink := inks(t)[e.Tint]
	on := *selected == e.ID
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(e.ID)
	// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(0.25), t.Space(1)), s.Radius(t.Space(1))).Checked(on))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Background(b.AnimateColor("bg", ink.Alpha(0.1).Mix(ink.Alpha(0.24), unit(on || b.Hovered())), ui.Snappy))
	b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(t.Space(1.5), t.Space(1.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.Title).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(ink.Mix(t.Text, 0.35)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		})
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if b.Clicked() && *selected != e.ID {
		*selected = e.ID
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("MonthView", "selected", "event", e.ID)
	}
}
