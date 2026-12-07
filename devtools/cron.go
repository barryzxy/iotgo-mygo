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
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("calendar-clock", o.Title, func() { kit.Chip(fmt.Sprint(len(jobs)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(j.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					tile("clock", ink, t.Space(8))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(j.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(j.Schedule).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
							if j.Failed {
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(o.Failed).Style(s.FontSize(t.Rem(0.68)), s.TextColor(s.Palette.Danger), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					if j.Paused {
						kit.Chip(o.Paused, s.Palette.TextMuted)
						return
					}
					left := countdown(j.Next)
					text, tone := fmt.Sprintf(o.Next, span(left)), s.Palette.Text
					if left == 0 {
						text, tone = o.Due, s.Palette.Warning
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					n := kit.Numeric(text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					n.TextColor(n.AnimateColor("ink", tone, ui.Snappy))
				})
			}
		})
	})
	return root
}
