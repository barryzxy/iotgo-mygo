// Package datetime holds date, time and clock components.
package datetime

import (
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// locale is the locale MyGo's own calendar formats with.
func locale() string { c := ui.Current(); return c.Region().FormatLocale(c.Locale()) }

// sameDay reports whether a and b share a calendar day.
func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// monthOf is the first day of t's month, at midnight.
func monthOf(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

// onDay keeps clock's time of day on day's date.
func onDay(day, clock time.Time) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), clock.Second(),
		clock.Nanosecond(), clock.Location())
}

// addMonths moves t n months, clamping to the last day.
func addMonths(t time.Time, n int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(n), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := first.AddDate(0, 1, -1).Day()
	return first.AddDate(0, 0, min(t.Day(), last)-1)
}

// look is how one day cell shows.
type look struct{ chosen, band, dot bool }

// grid lays out month m's six weeks; style styles days.
func grid(m time.Time, cursor *time.Time, compact bool, style func(time.Time) look) (picked, hovered time.Time) {
	c := ui.Current()
	t := c.Theme()
	loc := locale()
	first := c.Region().FirstWeekday
	w, h, names := t.Space(8), t.Space(7), i18n.Weekdays(loc, i18n.Short, true)
	if compact {
		w, h, names = t.Space(6), t.Space(5.5), i18n.Weekdays(loc, i18n.Narrow, true)
	}
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	g := ui.Column().Style(s.Gap(t.Space(0.5)), s.NoShrink(true)).Focusable().Role(ui.RoleTable).
		Label(i18n.FormatDate(loc, m, i18n.DateOptions{Skeleton: "yMMMM"}))
	back, forth := ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth = forth, back
	}
	cur := *cursor
	for _, k := range []struct {
		key ui.Key
		to  time.Time
	}{{back, cur.AddDate(0, 0, -1)}, {forth, cur.AddDate(0, 0, 1)}, {ui.KeyUp, cur.AddDate(0, 0, -7)},
		{ui.KeyDown, cur.AddDate(0, 0, 7)}, {ui.KeyPageUp, addMonths(cur, -1)}, {ui.KeyPageDown, addMonths(cur, 1)}} {
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if g.Shortcut(0, k.key) {
			*cursor = k.to
		}
	}
	if g.Shortcut(0, ui.KeyEnter) || g.Shortcut(0, ui.KeySpace) {
		picked = cur
	}
	focused := g.Focused()
	g.Children(func() {
		ui.Row().Children(func() {
			for i := range 7 {
				// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(names[(int(first)+i)%7]).Style(s.Width(w), s.TextAlign(s.Center), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.
					TextMuted)).Role(ui.RoleColumnHeader)
			}
		})
		start := m.AddDate(0, 0, -((int(m.Weekday()) - int(first) + 7) % 7))
		today := c.Now()
		kit.Slide(monthIndex(m), func() { weeks(start, m, w, h, cursor, focused, today, style, &picked, &hovered) })
	})
	return picked, hovered
}

// weeks lays out six rows of days from start.
func weeks(start, m time.Time, w, h float32, cursor *time.Time, focused bool, today time.Time,
	style func(time.Time) look, picked, hovered *time.Time) {
	cur := *cursor
	for row := range 6 {
		ui.Row().Role(ui.RoleRow).Children(func() {
			for col := range 7 {
				day := start.AddDate(0, 0, row*7+col)
				if d, over := cell(day, m, w, h, style(day), focused && sameDay(day, cur), sameDay(day, today)); d {
					*picked, *cursor = day, day
				} else if over {
					*hovered = day
				}
			}
		})
	}
}

// cell is one day, reporting a click and a hover.
func cell(day, m time.Time, w, h float32, lk look, atCursor, today bool) (clicked, hovered bool) {
	c := ui.Current()
	t := c.Theme()
	loc := locale()
	b := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Role(ui.RoleButton).
		Label(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "yMMMMd"})).Checked(lk.chosen)
	bg, fg := s.Palette.Accent.Alpha(0), s.Palette.Text
	if day.Month() != m.Month() {
		fg = s.Palette.TextMuted
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case lk.chosen:
		bg, fg = s.Palette.Accent, s.Palette.AccentText
	case lk.band:
		bg = s.Palette.Accent.Alpha(0.14)
	case b.Hovered() || atCursor:
		bg = s.Palette.SurfaceHover
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
	if today && !lk.chosen {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		b.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
	}
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			ui.Text(i18n.FormatDate(loc, day, i18n.DateOptions{Skeleton: "d"}))
			if lk.dot {
				dot := s.Palette.Accent
				if lk.chosen {
					dot = s.Palette.AccentText
				}
				ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(dot))
			}
		})
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	return b.Clicked(), b.Hovered()
}

// head is a title between previous and next buttons.
func head(title, prev, next string) (back, ahead ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
		back = button.IconButton(prev, "chevron-left", button.IconButtonOptions{})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1), s.TextAlign(s.Center)).ContentTransition(ui.ContentTransition{})
		ahead = button.IconButton(next, "chevron-right", button.IconButtonOptions{})
	})
	return back, ahead
}

// monthIndex numbers months so later months sort higher.
func monthIndex(t time.Time) int { return t.Year()*12 + int(t.Month()) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// def sets an empty copy field to its English default.
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// dayBefore reports whether a's day comes before b's.
func dayBefore(a, b time.Time) bool { return !sameDay(a, b) && a.Before(b) }

// withYearMonth moves t to y and mo, clamping the day.
func withYearMonth(t time.Time, y int, mo time.Month) time.Time {
	first := time.Date(y, mo, 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	return first.AddDate(0, 0, min(t.Day(), first.AddDate(0, 1, -1).Day())-1)
}

// tile is a grid choice tinted when chosen.
func tile(label string, chosen, muted bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Height(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Height(t.Space(9)), s.Grow(1), s.Basis(0), s.Radius(t.Radius))).Checked(chosen)
	bg, fg := s.Palette.Accent.Alpha(0), s.Palette.Text
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	switch {
	case chosen:
		bg, fg = s.Palette.Accent, s.Palette.AccentText
	case b.Hovered():
		bg = s.Palette.SurfaceHover
	case muted:
		fg = s.Palette.TextMuted
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
		Children(func() { ui.Text(label) })
}

// tiles lays labels out in rows of per.
func tiles(labels []string, per int, each func(i int, label string)) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
		for r := 0; r < len(labels); r += per {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
				for i := r; i < min(r+per, len(labels)); i++ {
					each(i, labels[i])
				}
			})
		}
	})
}

// segment strokes a straight line at any angle.
func segment(p *ui.Painter, x0, y0, x1, y1, width float32, col s.Color) {
	var l ui.Path
	p.StrokePath(l.MoveTo(x0, y0).LineTo(x1, y1), width, col)
}

// act is a button whose cue its component plays.
func act(label string, solid bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(t.Radius)))
	bg, fg := s.Palette.Surface, s.Palette.Text
	if solid {
		bg, fg = s.Palette.Accent, s.Palette.AccentText
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		bg = bg.Mix(t.Text, 0.08)
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(fg)).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// ring draws frac of a circle around content.
func ring(frac float32, col s.Color, content func()) ui.Element {
	c := ui.Current()
	t := c.Theme()
	size, w := t.Space(36), t.Space(2)
	box := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shown := ui.AnimateTo(func() float32 { return frac }, ui.Smooth).Get()
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		var track ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if shown > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
				var arc ui.Path
				p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, shown), w, col)
			})
		}
	}).Children(content)
}

// days counts calendar days from a to b.
func days(a, b time.Time) int {
	ay, am, ad := a.Date()
	by, bm, bd := b.In(a.Location()).Date()
	return int(time.Date(by, bm, bd, 0, 0, 0, 0, time.UTC).Sub(time.Date(ay, am, ad, 0, 0, 0, 0, time.UTC)) / (24 * time.Hour))
}

// tomorrow is the midnight after t.
func tomorrow(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
}

// daysIn counts the days of t's month.
func daysIn(t time.Time) int { return monthOf(t).AddDate(0, 1, -1).Day() }

// numbers writes from through to, counting either way.
func numbers(from, to int) []string {
	step := 1
	if to < from {
		step = -1
	}
	var out []string
	for n := from; n != to+step; n += step {
		out = append(out, strconv.Itoa(n))
	}
	return out
}

// twelve reports whether times here use AM and PM.
func twelve() bool {
	c := ui.Current()
	if hc := c.Region().HourCycle; hc != 0 {
		return hc == 12
	}
	return i18n.HourCycle(locale()) == 12
}
