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
	t := ui.Untrack(c.Theme)
	loc := locale()
	first := int(c.Region().Peek().FirstWeekday)
	names := i18n.Weekdays(loc, i18n.Narrow, true)
	held := dateState(day)
	// 「今天」只在午夜改口：点到明天零点再重算那颗点。
	today := waking(func(now time.Time) time.Duration { return tomorrow(now).Sub(now) })
	weekStart := func(d time.Time) time.Time {
		return d.AddDate(0, 0, -((int(d.Weekday()) - first + 7) % 7))
	}
	root := ui.Column().Style(s.AlignSelf(s.Start))
	id := root.ID()
	root.Children(func() {
		// 跨到另一周才整条重建：周内换日只换标记，标记由 Match 自己滑过去。
		ui.DynamicOn(func() int64 { return weekStart(held.Get()).UnixNano() }, func(int64) {
			start := weekStart(held.Peek())
			sel := ui.NewSignal(days(start, held.Peek()))
			ui.RadioGroup(func() {
				for i := range 7 {
					d := start.AddDate(0, 0, i)
					b := kit.Press(ui.RadioBase(sel, i).Label(i18n.FormatDate(loc, d, i18n.DateOptions{Skeleton: "yMMMEd"})).
						Style(s.Radius(t.Radius))).Key(i)
					bHot := kit.Hover(b)
					// 悬停与选中的装束都在闭包里算：换格只重画，重建会把标记的滑动打断。
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						if i != sel.Get() && bHot.Get() {
							return s.Palette.SurfaceHover
						}
						return s.Palette.Accent.Alpha(0)
					}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						if i == sel.Get() {
							return s.Palette.AccentText
						}
						return s.Palette.Text
					}, ui.Snappy).Get))
					// One cell stacks the mark under the day.
					b.Children(func() {
						ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
							ui.Show(func() bool { return i == sel.Get() }, func() {
								ui.Box().Key("mark").Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.Background(s.Palette.Accent), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: weekThumb{id}}))
							})
							ui.Column().Key("face").Style(s.ColumnStart(1), s.RowStart(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(0.5))).Style(s.Width(t.Space(10)), s.Height(t.Space(14))).
								Children(func() {
									ui.Text(names[d.Weekday()]).Style(s.FontSize(t.Rem(0.75)))
									kit.Numeric(i18n.FormatDate(loc, d, i18n.DateOptions{Skeleton: "d"})).Style(s.FontWeight(s.Bold))
									// 今天那颗点：选中时用反色，过了午夜自己换回来。
									ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(1))).Style(s.Radius(999), s.Background(ui.AnimateColorTo(func() s.Color {
										if sameDay(d, today.Get()) {
											if i == sel.Get() {
												return s.Palette.AccentText
											}
											return s.Palette.Accent
										}
										return s.Palette.Accent.Alpha(0)
									}, ui.Snappy).Get))
								})
						})
					})
					kit.Change(b, sound.Select, func() {
						held.Set(onDay(start.AddDate(0, 0, i), held.Peek()))
						root.SetChanged()
						kit.Log("WeekStrip", "picked", "index", i)
					})
				}
			}).Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)))
		})
	})
	return root
}
