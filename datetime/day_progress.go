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
	t := c.Theme()
	now := c.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	length := tomorrow(now).Sub(start)
	pct := int64(now.Sub(start) * 100 / length)
	c.After(start.Add((length*time.Duration(pct+1) + 99) / 100).Sub(now))
	text := fmt.Sprintf(o.Format, i18n.FormatNumber(locale(), float64(pct)/100, i18n.NumberOptions{Percent: true}))
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold))
			kit.Muted(text).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		feedback.Progress(label, float64(pct)/100)
	})
}
