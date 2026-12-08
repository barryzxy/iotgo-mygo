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
	// One mirror for the whole month: the forty-two cells each draw a chip, and a
	// chip that reports itself chosen asks the same signal, so picking one dims
	// the one it replaced rather than only repainting the cell that was clicked.
	sel := ptrString(selected)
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
				cell := ui.Column().Style(s.MinWidth(0), s.Height(t.Space(19)), s.Gap(t.Space(0.5)), s.Padding(t.Space(1)), s.Overflow(s.Clip), s.BorderColor(s.Palette.
					Border), s.BorderWidth(1, 0, 0, 0)).Key(i)
				hovered := hover(cell)
				cell.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(0.6 * unit(hovered()))
				}, ui.Snappy).Get))
				kit.Stagger(grid, cell, i/7).Children(func() {
					today := sameDate(now, day)
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(unit(today))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					num := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(unit(today))))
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
						monthChip(e, sel)
					}
				})
			}
		})
	})
	return root
}

// monthChip is one selectable event line in a cell.
//
// sel is the mirror of the host's selection made by MonthView: the chip is built
// once, so being the chosen one is something it asks on every frame, and a
// click
// writes the answer the other forty-one chips will read.
func monthChip(e Event, sel *ui.Signal[string]) {
	c := ui.Current()
	t := c.Theme()
	ink := inks(t)[e.Tint]
	on := func() bool { return sel.Get() == e.ID }
	b := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(t.Space(0.25), t.Space(1)), s.Radius(t.Space(1))).Checked(on)).Key(e.ID)
	hovered := hover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.1).Mix(ink.Alpha(0.24), unit(on() || hovered())) }, ui.Snappy).Get))
	b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(ink.Mix(t.Text, 0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.Title).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.TextColor(ink.Mix(t.Text, 0.35)), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		})
	})
	b.OnClick(func() {
		if sel.Get() != e.ID {
			sel.Set(e.ID)
			sound.Play(sound.Select)
			kit.Log("MonthView", "selected", "event", e.ID)
		}
	})
}
