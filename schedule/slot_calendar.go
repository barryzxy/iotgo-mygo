package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlotDay is one date and available count.
type SlotDay struct {
	Date      string
	Available int
}

// SlotCalendarOptions word the counts.
type SlotCalendarOptions struct{ Full, Left, One string }

// SlotCalendar picks a date with free slots; cue Select.
func SlotCalendar(days []SlotDay, picked *int, o SlotCalendarOptions) ui.Element {
	c := ui.Current()
	if len(days) == 0 || picked == nil || *picked < -1 || *picked >= len(days) {
		panic("schedule: SlotCalendar needs days and a pick")
	}
	def(&o.Full, "Full")
	def(&o.Left, "%d left")
	def(&o.One, "1 left")
	seen := map[string]bool{}
	for _, day := range days {
		if day.Date == "" || day.Available < 0 || seen[day.Date] {
			panic(fmt.Sprintf("schedule: SlotCalendar has an invalid or repeated day %q", day.Date))
		}
		seen[day.Date] = true
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, day := range days {
			text, ink := fmt.Sprintf(o.Left, day.Available), s.Palette.Success
			switch {
			case day.Available == 0:
				text, ink = o.Full, s.Palette.TextMuted
			case day.Available == 1:
				text, ink = o.One, s.Palette.Warning
			case day.Available == 2:
				ink = s.Palette.Warning
			}
			on := *picked == i
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(day.Date)
			// TODO(mygo 1.0): .Height(t.Space(15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Radius(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(day.Date).Style(s.Height(t.Space(15)), s.Align(s.Stretch), s.Padding(t.Space(1.5)), s.Radius(t.Space(1.5))).Checked(on).Disabled(day.Available == 0))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(on)), ui.Snappy))
			kit.Stagger(root, b, i/7).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(day.Date).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						ui.Box().Size(t.Space(1.5), t.Space(1.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(text).Style(s.FontSize(t.Rem(0.6)), s.TextColor(ink), s.SingleLine(true), s.MinWidth(0))
					})
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if b.Clicked() && !on && day.Available > 0 {
				*picked = i
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("SlotCalendar", "picked", "index", i)
			}
		}
	})
	return root
}
