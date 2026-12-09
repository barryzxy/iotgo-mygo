package datetime

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// grid lays out month m's six weeks. m is read as it paints, so
// stepping the month changes the days in place instead of replacing the
// grid: the keyboard focus stays on it, and Page Down then Enter still
// picks the day it walked to. look paints a day, pick takes a clicked
// one and move walks the cursor; both are handed the day they act on.
// hovered is the caller's, as a range calendar previews with the day
// under the pointer.
func grid(m func() time.Time, cursor func() time.Time, compact bool, hovered *ui.Signal[time.Time],
	look func(time.Time) look, pick, move func(time.Time)) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	loc := locale()
	weekday := c.Region().Peek().FirstWeekday
	w, h, names := t.Space(8), t.Space(7), i18n.Weekdays(loc, i18n.Short, true)
	if compact {
		w, h, names = t.Space(6), t.Space(5.5), i18n.Weekdays(loc, i18n.Narrow, true)
	}
	g := ui.Column().Style(s.Gap(t.Space(0.5)), s.NoShrink(true)).Focusable().Role(ui.RoleTable).
		Label(func() string { return i18n.FormatDate(loc, m(), i18n.DateOptions{Skeleton: "yMMMM"}) })
	// 按键只挪游标信号：格子读同一个游标换装，视图不会为一次回车重跑。
	// 左右箭头在右到左时对调，方向在按下的那一刻读，装配期不抄一份死值。
	for _, k := range []struct {
		key  ui.Key
		days int
	}{{ui.KeyLeft, -1}, {ui.KeyRight, 1}, {ui.KeyUp, -7}, {ui.KeyDown, 7}} {
		key, days := k.key, k.days
		g.OnShortcut(0, key, func() {
			d := days
			if c.Direction() == ui.RightToLeft && (d == -1 || d == 1) {
				d = -d
			}
			move(cursor().AddDate(0, 0, d))
		})
	}
	g.OnShortcut(0, ui.KeyPageUp, func() { move(addMonths(cursor(), -1)) })
	g.OnShortcut(0, ui.KeyPageDown, func() { move(addMonths(cursor(), 1)) })
	g.OnShortcut(0, ui.KeyEnter, func() { pick(cursor()) })
	g.OnShortcut(0, ui.KeySpace, func() { pick(cursor()) })
	// 焦点要等到有键按下才来，所以把 g.Focused 本身带下去，
	// 让格子在取色时再问，别在装配期读一次假的 false。
	focus := g.Focused
	// 第一天所在的那一周：m 换月时整批格子跟着挪，月是闭包里读的。
	start := func() time.Time {
		at := m()
		return at.AddDate(0, 0, -((int(at.Weekday()) - int(weekday) + 7) % 7))
	}
	g.Children(func() {
		ui.Row().Children(func() {
			for i := range 7 {
				ui.Text(names[(int(weekday)+i)%7]).Style(s.Width(w), s.TextAlign(s.Center), s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.
					TextMuted)).Role(ui.RoleColumnHeader)
			}
		})
		weeks(start, m, w, h, cursor, focus, c.Now(), hovered, look, pick)
	})
	return g
}

// weeks lays out six rows of days from start, each read as it paints.
func weeks(start, m func() time.Time, w, h float32, cursor func() time.Time, focus func() bool, today time.Time,
	hovered *ui.Signal[time.Time], paint func(time.Time) look, pick func(time.Time)) {
	for row := range 6 {
		ui.Row().Role(ui.RoleRow).Children(func() {
			for col := range 7 {
				at := row*7 + col
				cell(func() time.Time { return start().AddDate(0, 0, at) }, m, w, h,
					func() look { return paint(start().AddDate(0, 0, at)) },
					cursor, focus, today, hovered, pick)
			}
		})
	}
}

// cell is one day of the grid, its day read as it paints as the
// month moves under it; it paints from its look and the hover, and
// picks a click.
func cell(day, m func() time.Time, w, h float32, lk func() look, cursor func() time.Time,
	focus func() bool, today time.Time, hovered *ui.Signal[time.Time], pick func(time.Time)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	loc := locale()
	atCursor := func() bool { return focus() && sameDay(day(), cursor()) }
	b := ui.Box().Style(s.Width(w), s.Height(h)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Role(ui.RoleButton).
		Label(func() string { return i18n.FormatDate(loc, day(), i18n.DateOptions{Skeleton: "yMMMMd"}) }).
		Checked(func() bool { return yes(lk().chosen) })
	bHot := kit.Hover(b)
	// 底色与字色都在闭包里读：选中、区间、悬停与换月都会在装配之后变。
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		switch {
		case yes(lk().chosen):
			return s.Palette.Accent
		case yes(lk().band):
			return s.Palette.Accent.Alpha(0.14)
		case bHot.Get() || atCursor():
			return s.Palette.SurfaceHover
		}
		return s.Palette.Accent.Alpha(0)
	}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
		if yes(lk().chosen) {
			return s.Palette.AccentText
		}
		if day().Month() != m().Month() {
			return s.Palette.TextMuted
		}
		return s.Palette.Text
	}, ui.Snappy).Get))
	// 今天的圆环让位给选中的底，两个叠在一起会糊成一团；每格都留 1px 边框，
	// 不是今天的那几格描成透明，换月时环才跟着换格子而不是钉在装配时的谁身上。
	b.Style(s.BorderWidth(1), s.BorderColor(func() s.Color {
		if !sameDay(day(), today) || yes(lk().chosen) {
			return s.Palette.Accent.Alpha(0)
		}
		return s.Palette.Accent
	}))
	b.OnHover(func(in bool) {
		if in {
			hovered.Set(day())
		} else if sameDay(hovered.Peek(), day()) {
			hovered.Set(time.Time{})
		}
	})
	b.OnClick(func() { pick(day()) })
	b.Children(func() {
		ui.Column().Style(s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return i18n.FormatDate(loc, day(), i18n.DateOptions{Skeleton: "d"}) })
			ui.Show(func() bool { return yes(lk().dot) }, func() {
				ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(func() s.Color {
					if yes(lk().chosen) {
						return s.Palette.AccentText
					}
					return s.Palette.Accent
				}))
			})
		})
	})
}

// head is a title between previous and next buttons; the title is a function
// because the month it names changes without the row being made again.
func head(title func() string, prev, next string) (back, ahead ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
		back = button.IconButton(prev, "chevron-left", button.IconButtonOptions{})
		ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1), s.TextAlign(s.Center)).ContentTransition(ui.ContentTransition{})
		ahead = button.IconButton(next, "chevron-right", button.IconButtonOptions{})
	})
	return back, ahead
}

// tile is a grid choice tinted when chosen; chosen is asked as it
// paints, as a click changes it without the tile being made again.
func tile(label string, chosen func() bool, muted bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Height(t.Space(9)), s.Grow(1), s.Basis(0), s.Radius(t.Radius))).Checked(chosen)
	bHot := kit.Hover(b)
	// 选中与悬停都在闭包里判：点一下只换信号，瓦片不必重造。
	bg := ui.AnimateColorTo(func() s.Color {
		switch {
		case chosen():
			return s.Palette.Accent
		case bHot.Get():
			return s.Palette.SurfaceHover
		}
		return s.Palette.Accent.Alpha(0)
	}, ui.Snappy)
	fg := ui.AnimateColorTo(func() s.Color {
		if chosen() {
			return s.Palette.AccentText
		}
		if muted {
			return s.Palette.TextMuted
		}
		return s.Palette.Text
	}, ui.Snappy)
	return b.Style(s.Background(bg.Get)).Style(s.TextColor(fg.Get)).Children(func() { ui.Text(label) })
}

// tiles lays labels out in rows of per.
func tiles(labels []string, per int, each func(i int, label string)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
		for r := 0; r < len(labels); r += per {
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
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(t.Radius)))
	bHot := kit.Hover(b)
	// 悬停那一点提亮也在闭包里算，黄调不必为一个指针换一次底。
	return b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		bg := s.Palette.Surface
		if solid {
			bg = s.Palette.Accent
		}
		if bHot.Get() {
			bg = bg.Mix(t.Text, 0.08)
		}
		return bg
	}, ui.Snappy).Get)).Style(s.TextColor(func() s.Color {
		if solid {
			return s.Palette.AccentText
		}
		return s.Palette.Text
	})).Children(func() { ui.Text(label).Style(s.SingleLine(true)) })
}

// ring draws frac of a circle around content; frac is a function as the arc
// fills while the view stands, and so is its colour, as a pomodoro's ring turns
// from focus to break without being made again.
func ring(frac func() float32, col func() s.Color, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	size, w := t.Space(36), t.Space(2)
	box := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
	shown := ui.AnimateTo(frac, ui.Smooth).Get
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-w/2
		var track ui.Path
		p.StrokePath(track.Circle(cx, cy, rad), w, s.Palette.Border)
		if at := shown(); at > 0 {
			p.Transform(ui.Rotation(-90).Around(cx, cy), func() {
				var arc ui.Path
				p.StrokePath(arc.Circle(cx, cy, rad).Trim(0, at), w, col())
			})
		}
	}).Children(content)
}
