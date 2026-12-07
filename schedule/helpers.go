// Package schedule holds calendar components.
package schedule

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is one calendar event; Tint picks a color, 0-3.
type Event struct {
	ID, Title, Place string
	Start, End       time.Time
	Tint             int
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validEvent(component string, event Event) {
	if event.ID == "" || event.Title == "" || !event.End.After(event.Start) || event.Tint < 0 || event.Tint > 3 {
		panic(fmt.Sprintf("schedule: %s has an invalid event %q", component, event.ID))
	}
}

func validEvents(component string, events []Event) {
	seen := map[string]bool{}
	for _, event := range events {
		validEvent(component, event)
		if seen[event.ID] {
			panic(fmt.Sprintf("schedule: %s has a duplicate event %q", component, event.ID))
		}
		seen[event.ID] = true
	}
}

// eventText is the event's hours on loc's clock.
func eventText(event Event, loc *time.Location) string {
	return event.Start.In(loc).Format("15:04") + "–" + event.End.In(loc).Format("15:04")
}

func sameDate(a, b time.Time) bool {
	a = a.In(b.Location())
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// inks are the four calendar colors.
func inks(t *ui.Theme) []style.Color { return []style.Color{t.Accent, t.Success, t.Warning, t.Danger} }

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// pill is a choice chip tinted by ink while on.
func pill(label string, on bool, ink style.Color, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.NoShrink(true)).Checked(on))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(on))
	}, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(on)) }, ui.Snappy).Get))
	return b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(content)
	})
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// span clips an event to day's local midnight bounds.
func span(event Event, day time.Time) (from, to time.Time, ok bool) {
	lo := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	hi := lo.AddDate(0, 0, 1)
	from, to = event.Start, event.End
	if from.Before(lo) {
		from = lo
	}
	if to.After(hi) {
		to = hi
	}
	return from, to, from.Before(to)
}

// hours is v's clock hour on day; 24 past it.
func hours(v, day time.Time) float32 {
	if !sameDate(v, day) {
		return 24
	}
	l := v.In(day.Location())
	return float32(l.Hour()) + float32(l.Minute())/60 + float32(l.Second())/3600
}

// lanes packs events by clock hour; least is a minimum.
func lanes(events []Event, day time.Time, least float32) [][]Event {
	type placed struct {
		e        Event
		top, end float32
	}
	var list []placed
	for _, e := range events {
		if from, to, ok := span(e, day); ok {
			top := hours(from, day)
			list = append(list, placed{e, top, max(hours(to, day), top+least)})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].top < list[j].top })
	var out [][]Event
	var ends []float32
	for _, p := range list {
		free := -1
		for i, end := range ends {
			if end <= p.top {
				free = i
				break
			}
		}
		if free < 0 {
			out, ends = append(out, nil), append(ends, 0)
			free = len(out) - 1
		}
		out[free], ends[free] = append(out[free], p.e), p.end
	}
	return out
}

// dayColumn lays a day's events by time; block draws each.
func dayColumn(day time.Time, events []Event, now time.Time, hourH float32, block func(e Event, top, height float32)) {
	c := ui.Current()
	t := c.Theme()
	col := ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(24*hourH), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1))
	col.Draw(func(p *ui.Painter, r ui.Rect) {
		for h := 1; h < 24; h++ {
			y := r.Y + float32(h)*hourH
			p.Line(r.X, y, r.X+r.W, y, 1, style.Palette.Border.Alpha(0.6))
		}
	})
	col.Children(func() {
		ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, lane := range lanes(events, day, t.Space(5)/hourH) {
				ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
					for _, e := range lane {
						from, to, _ := span(e, day)
						c.Key(e.ID)
						block(e, hours(from, day)*hourH, max((hours(to, day)-hours(from, day))*hourH, t.Space(5)))
					}
				}).Key(i)
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if sameDate(now, day) {
			c.Key("now")
			y := hours(now.In(day.Location()), day) * hourH
			// TODO(mygo 1.0): .Top(y - t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Height(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			line := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(y-t.Space(0.75)), style.Height(t.Space(1.5)))
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				mid := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: mid - 1, W: r.W, H: 2}, style.Palette.Danger, 0)
				p.Fill(ui.Rect{X: r.X - r.H/2, Y: r.Y, W: r.H, H: r.H}, style.Palette.Danger, r.H/2)
			})
		}
	})
}

// eventBox is a tinted block with bar, title, time.
func eventBox(e Event, loc *time.Location, b ui.Element, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	ink := inks(t)[e.Tint]
	b.Style(style.Padding(t.Space(0.75), t.Space(1), t.Space(0.75), t.Space(1.5))).Style(style.Radius(t.Space(1))).Style(style.Overflow(style.Clip)).Style(style.Align(style.Stretch)).Style(style.TextColor(ink.Mix(t.Text, 0.35)))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.14).Mix(ink.Alpha(0.26), unit(on || b.Hovered())) }, ui.Snappy).Get))
	b.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: t.Space(0.75), H: r.H}, ink, 0) })
	return b.Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(e.Title).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.SingleLine(true), style.MinWidth(0))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(eventText(e, loc)).Style(style.FontSize(t.Rem(0.6)), style.SingleLine(true), style.MinWidth(0), style.Opacity(0.8))
		})
	})
}

// instant keys a time over its whole range.
func instant(v time.Time) [2]int64 { return [2]int64{v.Unix(), int64(v.Nanosecond())} }
