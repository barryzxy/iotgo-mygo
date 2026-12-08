package devtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CronJob is one scheduled job; Failed marks its last run.
type CronJob struct {
	Name, Schedule string
	Next           time.Time
	Paused, Failed bool
}

// CronOptions word the panel; Next takes a time left.
type CronOptions struct{ Title, Next, Due, Paused, Failed string }

// Cron lists scheduled jobs counting down to their next run.
func Cron(jobs []CronJob, o CronOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Scheduled jobs")
	if len(jobs) == 0 {
		panic(fmt.Sprintf("devtools: Cron %q needs jobs", o.Title))
	}
	names := make([]string, len(jobs))
	for i, j := range jobs {
		if strings.TrimSpace(j.Schedule) == "" || !j.Paused && j.Next.IsZero() {
			panic(fmt.Sprintf("devtools: Cron %q needs a schedule, and a next run unless paused", j.Name))
		}
		names[i] = j.Name
	}
	unique("Cron", names)
	def(&o.Next, "in %s")
	def(&o.Due, "Due now")
	def(&o.Paused, "Paused")
	def(&o.Failed, "Last run failed")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() { kit.Chip(fmt.Sprint(len(jobs)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, j := range jobs {
				ink := s.Palette.Accent
				switch {
				case j.Paused:
					ink = s.Palette.TextMuted
				case j.Failed:
					ink = s.Palette.Danger
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(j.Name)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					tile("clock", ink, t.Space(8))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(j.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							kit.Muted(j.Schedule).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
							if j.Failed {
								dot()
								ui.Text(o.Failed).Style(s.FontSize(t.Rem(0.68)), s.TextColor(s.Palette.Danger), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					if j.Paused {
						kit.Chip(o.Paused, s.Palette.TextMuted)
						return
					}
					left := countdown(j.Next)
					// 倒数每秒换一格字：读数在信号里，这一颗字跟着重建。
					ui.Dynamic(func() {
						n := left.Get()
						text, tone := fmt.Sprintf(o.Next, span(n)), s.Palette.Text
						if n == 0 {
							text, tone = o.Due, s.Palette.Warning
						}
						kit.Numeric(text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.TextColor(tone)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
				})
			}
		})
	})
	return root
}
