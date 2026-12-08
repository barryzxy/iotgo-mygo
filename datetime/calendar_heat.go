package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CalendarHeatOptions tune a CalendarHeat.
type CalendarHeatOptions struct {
	// Caption formats a hovered day's count and date.
	Caption string
}

// CalendarHeat shades day cells by count, one column per week.
func CalendarHeat(label string, from time.Time, counts []int, o CalendarHeatOptions) ui.Element {
	c := ui.Current()
	if label == "" || from.IsZero() || len(counts) == 0 {
		panic("datetime: CalendarHeat needs a label, a first day and counts")
	}
	top := 0
	for i, n := range counts {
		if n < 0 {
			panic(fmt.Sprintf("datetime: CalendarHeat count %d is %d", i, n))
		}
		top = max(top, n)
	}
	def(&o.Caption, "%d on %s")
	t := c.Theme()
	lead := (int(from.Weekday()) - int(c.Region().FirstWeekday) + 7) % 7
	cols := (lead + len(counts) + 6) / 7
	s, g := t.Space(2.5), t.Space(0.5)
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1.5)))
	return root.Children(func() {
		heat := ui.Box().Style(style.Width(float32(cols)*(s+g)-g), style.Height(7*(s+g)-g)).Role(ui.RoleImage).Label(label)
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		k := heat.Keyframes("crychic.sweep", []ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		hover := -1
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		if x, y, over := heat.PointerPosition(); over {
			if i := int(x/(s+g))*7 + int(y/(s+g)) - lead; i >= 0 && i < len(counts) {
				hover = i
			}
		}
		heat.Draw(func(p *ui.Painter, r ui.Rect) {
			for i, n := range counts {
				col, row := (lead+i)/7, (lead+i)%7
				a := min(1, max(0, k*float32(cols)-float32(col)))
				if a == 0 {
					continue
				}
				fill := style.Palette.Border
				if n > 0 {
					fill = style.Palette.Accent.Alpha(0.25 + 0.75*float32(n)/float32(top))
				}
				if i == hover {
					fill = style.Palette.Text
				}
				p.Fill(ui.Rect{X: r.X + float32(col)*(s+g), Y: r.Y + float32(row)*(s+g), W: s, H: s}, fill.Alpha(a), t.Space(0.5))
			}
		})
		caption := ""
		if hover >= 0 {
			caption = fmt.Sprintf(o.Caption, counts[hover],
				i18n.FormatDate(locale(), from.AddDate(0, 0, hover), i18n.DateOptions{Skeleton: "yMMMd"}))
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MinHeight(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(caption).Style(style.FontSize(t.Rem(0.85)), style.MinHeight(t.Space(5)))
	})
}
