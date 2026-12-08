package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DayProgressOptions tune a DayProgress.
type DayProgressOptions struct {
	// Format writes the elapsed percent; "%s of the day".
	Format string
}

// DayProgress fills a bar with the day elapsed.
func DayProgress(label string, o DayProgressOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("datetime: DayProgress needs a label")
	}
	def(&o.Format, "%s of the day")
	t := ui.Untrack(c.Theme)
	loc := locale()
	// 一天走一格百分比才醒一次：进度条不必每分钟起身看一眼。
	at := waking(func(now time.Time) time.Duration {
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		length := tomorrow(now).Sub(start)
		pct := int64(now.Sub(start) * 100 / length)
		return start.Add((length*time.Duration(pct+1) + 99) / 100).Sub(now)
	})
	// 百分比与文案都在闭包里从信号算，跨过一格就自己换字。
	share := func() float64 {
		now := at.Get()
		start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		return float64(now.Sub(start)) / float64(tomorrow(now).Sub(start))
	}
	text := func() string {
		return fmt.Sprintf(o.Format, i18n.FormatNumber(loc, share(), i18n.NumberOptions{Percent: true}))
	}
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold))
			kit.Muted(text).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		feedback.Progress(label, share)
	})
}
