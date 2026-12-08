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
	t := ui.Untrack(c.Theme)
	loc := locale()
	lead := (int(from.Weekday()) - int(c.Region().Peek().FirstWeekday) + 7) % 7
	cols := (lead + len(counts) + 6) / 7
	s, g := t.Space(2.5), t.Space(0.5)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Gap(t.Space(1.5)))
	// 扫过一遍的进度与指针所在的那格都在组件级建一次：放进绘制里会从目标值重新起跳。
	sweep := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 600 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	hover := ui.NewSignal(-1)
	return root.Children(func() {
		heat := ui.Box().Style(style.Width(float32(cols)*(s+g)-g), style.Height(7*(s+g)-g)).Role(ui.RoleImage).Label(label)
		// 指针按格子换算成第几天；离开画布就没有悬停的那天。
		heat.OnPointerMove(func(x, y float32) {
			i := int(x/(s+g))*7 + int(y/(s+g)) - lead
			if i < 0 || i >= len(counts) {
				i = -1
			}
			hover.Set(i)
		})
		heat.OnHover(func(in bool) {
			if !in {
				hover.Set(-1)
			}
		})
		// 画布从这两个值取色取宽，值一动就要请一帧重画。
		ui.Effect(func() { sweep.Get(); hover.Get(); heat.Repaint() })
		heat.Draw(func(p *ui.Painter, r ui.Rect) {
			k, lit := sweep.Peek(), hover.Peek()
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
				if i == lit {
					fill = style.Palette.Text
				}
				p.Fill(ui.Rect{X: r.X + float32(col)*(s+g), Y: r.Y + float32(row)*(s+g), W: s, H: s}, fill.Alpha(a), t.Space(0.5))
			}
		})
		// 说明文字跟着悬停那格变，但画布不因它重建。
		kit.Muted(func() string {
			if i := hover.Get(); i >= 0 {
				return fmt.Sprintf(o.Caption, counts[i],
					i18n.FormatDate(loc, from.AddDate(0, 0, i), i18n.DateOptions{Skeleton: "yMMMd"}))
			}
			return ""
		}).Style(style.FontSize(t.Rem(0.85)), style.MinHeight(t.Space(5)))
	})
}
